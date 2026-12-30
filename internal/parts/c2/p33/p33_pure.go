//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p32"
	"unsafe"
)

func Fn3706(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, mW, b, mX, mY, mZ, W, m0, m1, m2, m3, eI, m4, m5, m6, m7 int32
	var eJ, eK, m8, eL, eM, m9, eN, na, eO, eP, eQ, nb, db, nc, bE, eR int32
	var eS, nd, ne, nf, eT, aj, ng, eU, nh, eV, ni, nj, aO, cm, eW, eX int32
	var eY, nk, dc, nl, bF, eZ, e0, nm, nn, no, e1, ak, np, e2, nq, e3 int32
	var nr, ns, aP, e4, e5, G, e6, e7, e8, e9, fa, nt, nu, cn, fb, bG int32
	var bH, bI, Y, O, fc, dd, nv, nw, fd, fe, bJ, f, aQ, ff, nx, au int32
	var fg, ny, nz, P, fh, fi, fj, fk, fl, nA, av, fm, nB, nC, X, fn int32
	var fo, fp, fq, Z, de, fr, nD, df, nE, bK, fs, ft, nF, nG, nH, co int32
	var dg, dh, aR, nI, fu, nJ, fv, nK, nL, aa, di, fw, fx, bL, fy, fz int32
	var nM, nN, cp, dj, fA, fB, fC, fD, fE, bh, fF, fG, nO, bM, fH, fI int32
	var nP, cq, fJ, fK, dk, fL, fM, dl, fN, fO, fP, fQ, fR, cr, fS, fT int32
	var g, h, aw, nQ, nR, nS, fU, nT, dm, nU, bN, fV, fW, nV, nW, nX int32
	var fX, aS, nY, nZ, fY, fZ, f0, n0, f1, n1, n2, n3, n4, f2, f3, f4 int32
	var n5, f5, f6, n6, f7, n7, f8, f9, ga, n8, dn, n9, bO, gb, gc, oa int32
	var ob, oc, gd, al, od, ge, oe, gf, of, og, aT, cs, gg, gh, gi, oh int32
	var do, oi, bP, gj, gk, oj, ok, ol, gl, am, om, gm, on, gn, oo, op int32
	var aU, gp, gq, gr, gs, gt, gu, gv, gw, oq, or, ct, gx, gy, Q, gz int32
	var dp, os, ot, gA, gB, bQ, z, an, gC, ou, ax, gD, ov, ow, A, gE int32
	var gF, gG, gH, gI, ox, oy, gJ, gK, gL, dq, gM, oz, gN, dr, cu, gO int32
	var ab, B, C, ay, oA, oB, gP, oC, ds, gQ, dt, gR, gS, du, cv, dv int32
	var gT, oD, oE, oF, gU, gV, D, bR, gW, oG, oH, gX, gY, dw, gZ, oI int32
	var g0, dx, g1, g2, bS, oJ, oK, oL, oM, dy, g3, g4, g5, oN, oO, oP int32
	var dz, g6, dA, g7, g8, dB, dC, g9, ha, oQ, R, cw, hb, hc, dD, oR int32
	var dE, cx, dF, hd, he, hf, cy, oS, hg, oT, oU, hh, hi, aV, aW, hj int32
	var hk, hl, hm, hn, bT, oV, dG, aX, oW, ho, dH, hp, dI, hq, oX, bi int32
	var hr, oY, dJ, oZ, bU, hs, ht, o0, o1, o2, dK, az, o3, hu, o4, hv int32
	var o5, o6, ac, hw, hx, o7, o8, cz, dL, hy, hz, hA, hB, bV, hC, ad int32
	var hD, o9, aA, hE, hF, hG, hH, hI, hJ, hK, hL, hM, dM, hN, hO, hP int32
	var cA, hQ, hR, hS, cB, hT, hU, hV, hW, hX, hY, hZ, h0, cC, h1, h2 int32
	var h3, h4, cD, h5, h6, h7, cE, h8, h9, ia, ib, pa, cF, aY, aB, pb int32
	var ic, pc, pd, pe, pf, pg, dN, id, ie, dO, ph, ig, dP, ih, pi, pj int32
	var dQ, ii, E, ij, pk, ik, pl, il, pm, pn, i, aZ, im, in, po, dR int32
	var pp, bW, io, ip, pq, pr, ps, iq, ir, is, pt, pu, pv, a0, it, iu int32
	var iv, iw, pw, dS, px, bX, ix, iy, py, pz, pA, iz, a1, iA, iB, iC int32
	var iD, pB, dT, pC, bY, iE, iF, pD, pE, pF, iG, a2, iH, iI, iJ, iK int32
	var pG, dU, pH, bZ, iL, iM, pI, pJ, pK, iN, a3, iO, iP, iQ, iR, pL int32
	var dV, pM, b0, iS, iT, pN, pO, pP, iU, a4, iV, iW, iX, iY, iZ, pQ int32
	var pR, pS, b1, aC, aD, aE, cG, bj, i0, i1, pT, pU, pV, pW, pX, pY int32
	var bk, b2, i2, cH, pZ, cI, cJ, i3, i4, i5, i6, i7, i8, i9, cK, ja int32
	var jb, jc, jd, cL, je, jf, jg, jh, ji, cM, jj, jk, jl, cN, p0, jm int32
	var cO, cP, jn, jo, jp, jq, jr, js, w, x, y, cQ, p1, p2, p3, p4 int32
	var jt, p5, dW, p6, p7, p8, p9, qa, ju, jv, jw, jx, jy, qb, dX, qc int32
	var b3, jz, jA, qd, qe, qf, jB, dY, a5, qg, jC, qh, jD, qi, qj, a6 int32
	var b4, jE, jF, jG, qk, dZ, ql, b5, jH, jI, qm, qn, qo, jJ, d0, a7 int32
	var qp, jK, qq, jL, qr, qs, a8, jM, jN, d1, jO, jP, jQ, jR, jS, qt int32
	var qu, cR, jT, S, jU, d2, qv, qw, jV, jW, b6, T, cS, jX, qx, aF int32
	var jY, qy, qz, bl, jZ, j0, j1, j2, j3, j4, j5, d3, a9, qA, d4, ba int32
	var qB, j6, d5, j7, d6, j8, qC, d7, j9, ka, qD, d8, qE, b7, kb, kc int32
	var qF, qG, qH, kd, d9, ke, ae, qI, kf, qJ, kg, qK, qL, af, kh, ki int32
	var qM, qN, cT, cU, kj, kk, kl, km, bb, kn, ko, kp, qO, aG, kq, b8 int32
	var kr, ks, kt, ku, ea, kv, kw, eb, kx, ky, cV, qP, qQ, ec, kz, kA int32
	var bc, kB, cW, kC, kD, kE, kF, kG, ed, ee, qR, aH, ag, qS, kH, qT int32
	var qU, qV, qW, qX, kI, ef, kJ, eg, eh, kK, kL, ei, kM, qY, b9, kN int32
	var qZ, ej, kO, kP, cX, kQ, kR, q0, q1, q2, U, kS, q3, q4, q5, kT int32
	var q6, ek, q7, ca, kU, kV, q8, q9, ra, el, em, rb, kW, rc, rd, re int32
	var cb, rf, rg, kX, kY, kZ, rh, k0, ri, rj, rk, rl, k1, k2, k3, rm int32
	var en, rn, k4, k5, ro, rp, aI, cc, rq, k6, rr, k7, rs, rt, bd, k8 int32
	var k9, ru, rv, aJ, rw, la, rx, lb, ry, rz, be, lc, ld, eo, le, lf int32
	var lg, lh, li, rA, rB, cY, lj, cd, ce, cf, cg, ch, V, lk, ep, rC int32
	var rD, ll, lm, ci, aK, ln, rE, aL, lo, rF, rG, bm, lp, lq, lr, ls int32
	var lt, eq, cj, rH, rI, aM, rJ, lu, rK, lv, rL, rM, ah, lw, lx, rN int32
	var rO, cZ, c0, ly, lz, lA, lB, lC, er, lD, lE, rP, aN, lF, ck, lG int32
	var lH, es, lI, lJ, lK, lL, lM, c1, rQ, rR, rS, bn, rT, rU, rV, rW int32
	var rX, rY, lN, H, lO, rZ, lP, r0, lQ, r1, r2, F, cl, r3, r4, bo int32
	var lR, lS, lT, r5, r6, bp, lU, lV, lW, lX, lY, et, r7, r8, r9, eu int32
	var c2, c3, ev, ew, ex, c4, bf, lZ, l3, sa, sb, sc, sd, se, sf, bq int32
	var l4, sg, sh, si, l5, l6, l7, l8, sj, ey, sk, sl, sm, sn, c5, l9 int32
	var ma, mb, I, J, K, L, N, ez, eA, eB, eC, eD, eE, eF, br, mc int32
	var md, me, bg, c6, mf, mg, mh, mi, mj, mk, ml, ao, ap, aq, ar, as int32
	var at, bs, mm, mn, mo, ai, d, j, k, e, l, n, o, p, q, r int32
	var s, t, u, v, c7, mp, mq, mr, ms, c8, mt, mu, c9, mv, mw, da int32
	var mx, my, mz, eG, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, eH int32
	var mA, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, mV int32
	_, _, _ = oM, oP, pv
	c = 0
	mW = m.G0
	b = mW - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[0])))
	mZ = m.Env.PyObject_HasAttrWithError(m, l0, mY)
	a = m.M
	switch mZ + 1 {
	case 0:
		d = b
		j = c
		k = 764
		e = c
		l = c
		n = c
		o = c
		p = c
		q = c
		r = c
		s = c
		t = c
		u = c
		v = c
		goto a
	case 1:
		goto cs
	default:
	}
	W = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	m2 = m.Env.PyObject_HasAttrWithError(m, l0, m1)
	a = m.M
	switch m2 + 1 {
	case 0:
		d = b
		j = c
		k = 765
		e = W
		l = W
		n = W
		o = W
		p = W
		q = W
		r = W
		s = W
		t = W
		u = W
		v = W
		goto a
	case 1:
		goto ct
	default:
	}
	m4 = m.G18
	if l2 == m4 {
		goto at
	}
	m5 = m.G17
	if l2 == m5 {
		goto at
	}
	m6 = m.G5
	if l2 != m6 {
		goto cu
	}
at:
	m7 = m.G18
	eO = base.B2i32(l2 == m7)
cv:
	if eO == 0 {
		goto cw
	}
	eP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eP {
		O = l2
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eP + 1
	O = l2
au:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fc = m.G18
	dd = base.B2i32(O == fc)
	if O == fc {
		bJ = dd
		f = O
		goto g
	}
	nv = m.G17
	if O == nv {
		bJ = dd
		f = O
		goto g
	}
	nw = m.G5
	if O == nw {
		bJ = dd
		f = O
		goto g
	}
	fd = 0
	fe = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if fd <= fe {
		bJ = fe
		f = O
		goto g
	}
	mm = 767
	mn = fd
	mo = O
cx:
	ai = 0
	d = b
	j = ai
	k = mm
	e = mn
	l = ai
	n = ai
	o = ai
	p = ai
	q = ai
	r = ai
	s = ai
	t = ai
	u = ai
	v = mo
a:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+124))
	if c7 == 0 {
		goto z
	}
	mp = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < mp {
		goto z
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mq
	if mq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	mr = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mr {
		goto A
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ms
	if ms != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if c8 == 0 {
		goto B
	}
	mt = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mt {
		goto B
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = mu
	if mu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
B:
	c9 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	if c9 == 0 {
		goto C
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < mv {
		goto C
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = mw
	if mw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
C:
	da = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if da == 0 {
		goto D
	}
	mx = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mx {
		goto D
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = my
	if my != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
D:
	mz = m.G1
	Fn3457(m, mz+46387, k, mz+4472)
	a = m.M
	eG = d
	bt = j
	bu = l
	bv = n
	bw = o
	bx = p
	by = q
	bz = r
	bA = s
	bB = t
	bC = u
	bD = v
	eH = 0
av:
	if bD == 0 {
		goto E
	}
	mA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < mA {
		goto E
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = mB
	if mB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
E:
	if bC == 0 {
		goto F
	}
	mC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < mC {
		goto F
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = mD
	if mD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
F:
	if bB == 0 {
		goto G
	}
	mE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < mE {
		goto G
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = mF
	if mF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
G:
	if bA == 0 {
		goto H
	}
	mG = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < mG {
		goto H
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = mH
	if mH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
H:
	if bz == 0 {
		goto I
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < mI {
		goto I
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = mJ
	if mJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
I:
	if by == 0 {
		goto J
	}
	mK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mK {
		goto J
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mL
	if mL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
J:
	if bx == 0 {
		goto K
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mM {
		goto K
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = mN
	if mN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
K:
	if bw == 0 {
		goto L
	}
	mO = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < mO {
		goto L
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = mP
	if mP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
L:
	if bv == 0 {
		goto M
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mQ {
		goto M
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mR
	if mR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
M:
	if bu == 0 {
		goto N
	}
	mS = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < mS {
		goto N
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = mT
	if mT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
N:
	if bt == 0 {
		goto O
	}
	mU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < mU {
		goto O
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = mV
	if mV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
O:
	m.G0 = eG + 128
	return eH
g:
	aQ = 0
	if bJ == aQ {
		g = aQ
		h = aQ
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	ff = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ff {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ff + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	nx = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	if au == 0 {
		goto cz
	}
	fg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fg {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fg + 1
cA:
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[0])))
	P = m.Env.PyObject_VectorcallMethod(m, nz, b+48, int32(-2147483647), au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = P
	fh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fh {
		goto ax
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fi
	if fi != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fj {
		goto ay
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fk
	if fk != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if P != 0 {
		goto cB
	}
cz:
	mm = 768
	mn = 0
	mo = f
	goto cx
h:
	Y = 0
	d = b
	j = bG
	k = bH
	e = bI
	l = Y
	n = Y
	o = Y
	p = Y
	q = Y
	r = Y
	s = Y
	t = Y
	u = Y
	v = Y
	goto a
P:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eN
	na = m.G17
	bJ = eN
	f = na
	goto g
az:
	m9 = m.G17
	*(*int32)(unsafe.Add(a, uint32(m9))) = eM + 1
	goto P
cs:
	m8 = m.G17
	eL = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741824 <= eL {
		goto P
	}
	eM = eL
	goto az
ct:
	m3 = m.G17
	eI = *(*int32)(unsafe.Add(a, uint32(m3)))
	if eI < 1073741824 {
		eM = eI
		goto az
	}
	goto P
cu:
	eJ = 0
	eK = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if eJ <= eK {
		eO = eK
		goto cv
	}
	bG = 0
	bH = 766
	bI = eJ
	goto h
cw:
	eQ = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[3])))
	db = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[4])))
	nc = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, nb, db, nc)
	a = m.M
	if bE == 0 {
		goto cC
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eR {
		aj = bE
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eR + 1
	aj = bE
aA:
	ng = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[5])))
	nh = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if eV == 0 {
		goto cD
	}
	ni = m.T0[eV].(func(*base.Module, int32, int32) int32)(m, aj, eU)
	a = m.M
	aO = ni
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	cm = 766
	if aO == 0 {
		bG = c
		bH = cm
		bI = aj
		goto h
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eW {
		goto aB
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eX
	if eX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	eY = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[3])))
	dc = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[4])))
	nl = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, nk, dc, nl)
	a = m.M
	if bF == 0 {
		goto cF
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < eZ {
		ak = bF
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = eZ + 1
	ak = bF
aC:
	np = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[6])))
	nq = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if e3 == 0 {
		goto cG
	}
	nr = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, ak, e2)
	a = m.M
	aP = nr
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	if aP == 0 {
		bG = c
		bH = cm
		bI = ak
		goto h
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e4 {
		goto aD
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = e5
	if e5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aD:
	G = 0
	e6 = m.Env.PySequence_Contains(m, aP, aO)
	a = m.M
	if e6 < G {
		d = b
		j = G
		k = cm
		e = G
		l = G
		n = G
		o = G
		p = G
		q = G
		r = G
		s = G
		t = G
		u = G
		v = G
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < e7 {
		goto aE
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = e8
	if e8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e9 {
		goto aF
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fa
	if fa != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aF:
	nt = m.G17
	nu = m.G18
	if e6 == 1 {
		goto cI
	}
	cn = nt
cJ:
	fb = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fb {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fb + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	O = cn
	goto au
aG:
	bG = c
	bH = 766
	bI = 0
	goto h
cC:
	eS = m.Env.PyErr_Occurred(m)
	a = m.M
	if eS == 0 {
		goto cL
	}
	nd = m.G22
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_GivenExceptionMatches(m, eS, ne)
	a = m.M
	if nf == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	eT = Fn3476(m, db)
	a = m.M
	if eT == 0 {
		goto aG
	}
	aj = eT
	goto aA
cD:
	nj = m.Env.PyObject_GetAttr(m, aj, eU)
	a = m.M
	aO = nj
	goto cE
aH:
	bG = c
	bH = cm
	bI = 0
	goto h
cF:
	e0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e0 == 0 {
		goto cM
	}
	nm = m.G22
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, e0, nn)
	a = m.M
	if no == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	e1 = Fn3476(m, dc)
	a = m.M
	if e1 == 0 {
		goto aH
	}
	ak = e1
	goto aC
cG:
	ns = m.Env.PyObject_GetAttr(m, ak, e2)
	a = m.M
	aP = ns
	goto cH
cI:
	cn = nu
	goto cJ
d:
	bs = 0
	d = b
	j = ao
	k = ap
	e = aq
	l = ar
	n = bs
	o = bs
	p = bs
	q = bs
	r = bs
	s = bs
	t = as
	u = at
	v = f
	goto a
aI:
	ao = 0
	ap = di
	aq = ml
	ar = 0
	as = X
	at = P
	goto d
aJ:
	mk = 0
	ao = mk
	ap = mg
	aq = mh
	ar = mk
	as = mi
	at = mj
	goto d
aw:
	aw = 0
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[7])))
	nS = m.Env.PyObject_HasAttrWithError(m, l0, nR)
	a = m.M
	switch nS + 1 {
	case 0:
		d = b
		j = aQ
		k = 775
		e = aw
		l = aw
		n = aw
		o = aw
		p = aw
		q = aw
		r = aw
		s = aw
		t = g
		u = h
		v = f
		goto a
	case 1:
		goto cN
	default:
	}
	fU = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[3])))
	dm = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[4])))
	nU = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, nT, dm, nU)
	a = m.M
	if bN == 0 {
		goto cO
	}
	fV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fV {
		aS = bN
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = fV + 1
	aS = bN
aK:
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[8])))
	fY = m.Env.PyObject_HasAttrWithError(m, aS, nZ)
	a = m.M
	if fY != -1 {
		goto cP
	}
	ao = aQ
	ap = 776
	aq = aS
	ar = 0
	as = g
	at = h
	goto d
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	fl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fl {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fl + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	nA = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = av
	if av == 0 {
		goto cR
	}
	fm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fm {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fm + 1
cS:
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[1])))
	X = m.Env.PyObject_VectorcallMethod(m, nC, b+48, int32(-2147483647), av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	fn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fn {
		goto aL
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fo
	if fo != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fp {
		goto aM
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fq
	if fq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if X != 0 {
		goto cT
	}
cR:
	Z = 0
	d = b
	j = Z
	k = 769
	e = Z
	l = Z
	n = Z
	o = Z
	p = Z
	q = Z
	r = Z
	s = Z
	t = Z
	u = P
	v = f
	goto a
cT:
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = de
	fr = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[3])))
	df = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[4])))
	nE = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, nD, df, nE)
	a = m.M
	if bK == de {
		goto cU
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fs {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = fs + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	aR = bK
cW:
	nI = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[5])))
	nJ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if fv == 0 {
		goto cX
	}
	nK = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, aR, fu)
	a = m.M
	aa = nK
cY:
	di = 770
	if aa != 0 {
		goto cZ
	}
	ml = 0
	goto aI
cU:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto aN
	}
	nF = m.G22
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, ft, nG)
	a = m.M
	if nH != 0 {
		goto c0
	}
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	ao = co
	ap = 770
	aq = co
	ar = co
	as = X
	at = P
	goto d
aN:
	dg = Fn3476(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dg
	if dg != 0 {
		aR = dg
		goto cW
	}
	dh = 0
	ao = dh
	ap = 770
	aq = dh
	ar = dh
	as = X
	at = P
	goto d
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cX:
	nL = m.Env.PyObject_GetAttr(m, aR, fu)
	a = m.M
	aa = nL
	goto cY
cZ:
	fw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fw {
		goto aO
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = fx
	if fx != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aO:
	bL = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bL
	if bL == 0 {
		ml = aa
		goto aI
	}
	fy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fy {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fy + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = P
	fz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fz {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = fz + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(bL)+20)) = X
	nM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	nN = m.G12
	if nM == nN {
		goto c3
	}
	fE = 0
	bh = aa
	fF = b + 48 | 4
	fG = -2147483647
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fE
	nO = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	if bM != 0 {
		goto c5
	}
	fH = 0
	ao = fH
	ap = di
	aq = bh
	ar = fH
	as = X
	at = P
	goto d
c3:
	cp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cp
	dj = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fA {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fA + 1
c6:
	fB = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fB {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fB + 1
c7:
	fC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fC {
		goto aP
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fD
	if fD != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aP:
	fE = cp
	bh = dj
	fF = b + 48
	fG = 2
	goto c4
c5:
	fI = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fI {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fI + 1
c8:
	nP = m.Env.PyObject_Vectorcall(m, bh, fF, fG, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = nP
	cq = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cq == 0 {
		goto Q
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fJ {
		goto Q
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fK
	if fK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(b)+120))
	fL = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < fL {
		goto aQ
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = fM
	if fM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dl = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fN = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fN {
		goto aR
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = fO
	if fO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aR:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fQ {
		goto aS
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fR
	if fR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aS:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cr == 0 {
		mg = di
		mh = fP
		mi = X
		mj = P
		goto aJ
	}
	fS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < fS {
		goto aT
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = fT
	if fT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	g = X
	h = P
	goto aw
p:
	mf = 0
	ao = aQ
	ap = c6
	aq = mf
	ar = mf
	as = g
	at = h
	goto d
aU:
	c6 = 776
	goto p
aV:
	bg = 0
	d = b
	j = bg
	k = mc
	e = md
	l = bg
	n = bg
	o = bg
	p = bg
	q = bg
	r = bg
	s = me
	t = g
	u = h
	v = f
	goto a
i:
	an = 0
	if bQ == an {
		w = an
		x = an
		y = an
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0
	gC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gC {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gC + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	ou = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	if ax == 0 {
		goto da
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gD {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = gD + 1
db:
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[7])))
	A = m.Env.PyObject_VectorcallMethod(m, ow, b+48, int32(-2147483647), ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	gE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gE {
		goto aX
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gF
	if gF != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gG {
		goto aY
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gH
	if gH != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if A != 0 {
		goto dc
	}
da:
	mc = 779
	md = 0
	me = z
	goto aV
aZ:
	if f8 == 0 {
		goto dd
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f9 {
		Q = l2
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f9 + 1
	Q = l2
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gz = m.G18
	dp = base.B2i32(Q == gz)
	if Q == gz {
		bQ = dp
		z = Q
		goto i
	}
	os = m.G17
	if Q == os {
		bQ = dp
		z = Q
		goto i
	}
	ot = m.G5
	if Q == ot {
		bQ = dp
		z = Q
		goto i
	}
	gA = 0
	gB = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if gA <= gB {
		bQ = gB
		z = Q
		goto i
	}
	mc = 778
	md = gA
	me = Q
	goto aV
R:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f7
	n7 = m.G17
	bQ = f7
	z = n7
	goto i
a1:
	n6 = m.G17
	*(*int32)(unsafe.Add(a, uint32(n6))) = f6 + 1
	goto R
cN:
	n5 = m.G17
	f5 = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741824 <= f5 {
		goto R
	}
	f6 = f5
	goto a1
cO:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto de
	}
	nV = m.G22
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_GivenExceptionMatches(m, fW, nW)
	a = m.M
	if nX == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	fX = Fn3476(m, dm)
	a = m.M
	if fX == 0 {
		goto aU
	}
	aS = fX
	goto aK
cP:
	fZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fZ {
		goto a2
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f0
	if f0 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a2:
	if fY != 0 {
		goto df
	}
	n0 = m.G17
	f1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	if f1 < 1073741824 {
		f6 = f1
		goto a1
	}
	goto R
df:
	n1 = m.G18
	if l2 == n1 {
		goto a3
	}
	n2 = m.G17
	if l2 == n2 {
		goto a3
	}
	n3 = m.G5
	if l2 != n3 {
		goto dg
	}
a3:
	n4 = m.G18
	f8 = base.B2i32(l2 == n4)
	goto aZ
dg:
	f2 = 0
	f3 = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if f2 <= f3 {
		f8 = f3
		goto aZ
	}
	f4 = 0
	ao = f4
	ap = 777
	aq = f2
	ar = f4
	as = g
	at = h
	goto d
dd:
	ga = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[3])))
	dn = *(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[4])))
	n9 = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, n8, dn, n9)
	a = m.M
	if bO == 0 {
		goto dh
	}
	gb = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gb {
		al = bO
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gb + 1
	al = bO
a4:
	od = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[8])))
	oe = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if gf == 0 {
		goto di
	}
	of = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, al, ge)
	a = m.M
	aT = of
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	cs = 777
	if aT == 0 {
		gy = al
		goto a5
	}
	gg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gg {
		goto a6
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gh
	if gh != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
a6:
	gi = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[3])))
	do = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[4])))
	oi = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, oh, do, oi)
	a = m.M
	if bP == 0 {
		goto dk
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gj {
		am = bP
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = gj + 1
	am = bP
a7:
	om = m.G1
	gm = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[6])))
	on = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if gn == 0 {
		goto dl
	}
	oo = m.T0[gn].(func(*base.Module, int32, int32) int32)(m, am, gm)
	a = m.M
	aU = oo
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aU
	if aU == 0 {
		gy = am
		goto a5
	}
	gp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gp {
		goto a8
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gq
	if gq != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a8:
	gr = 0
	gs = m.Env.PySequence_Contains(m, aU, aT)
	a = m.M
	if gs < gr {
		mg = cs
		mh = gr
		mi = g
		mj = h
		goto aJ
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gt {
		goto a9
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = gu
	if gu != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gv {
		goto ba
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gw
	if gw != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ba:
	oq = m.G17
	or = m.G18
	if gs == 1 {
		goto dn
	}
	ct = oq
do:
	gx = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < gx {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = gx + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	Q = ct
	goto a0
bb:
	c6 = 777
	goto p
dh:
	gc = m.Env.PyErr_Occurred(m)
	a = m.M
	if gc == 0 {
		goto dq
	}
	oa = m.G22
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_GivenExceptionMatches(m, gc, ob)
	a = m.M
	if oc == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	gd = Fn3476(m, dn)
	a = m.M
	if gd == 0 {
		goto bb
	}
	al = gd
	goto a4
di:
	og = m.Env.PyObject_GetAttr(m, al, ge)
	a = m.M
	aT = og
	goto dj
a5:
	ao = aQ
	ap = cs
	aq = gy
	ar = 0
	as = g
	at = h
	goto d
dk:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto dr
	}
	oj = m.G22
	ok = *(*int32)(unsafe.Add(a, uint32(oj)))
	ol = m.Env.PyErr_GivenExceptionMatches(m, gk, ok)
	a = m.M
	if ol == 0 {
		c6 = cs
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	gl = Fn3476(m, do)
	a = m.M
	if gl == 0 {
		c6 = cs
		goto p
	}
	am = gl
	goto a7
dl:
	op = m.Env.PyObject_GetAttr(m, am, gm)
	a = m.M
	aU = op
	goto dm
dn:
	ct = or
	goto do
bc:
	br = 0
	d = b
	j = gM
	k = 780
	e = br
	l = br
	n = br
	o = br
	p = br
	q = br
	r = A
	s = z
	t = g
	u = h
	v = f
	goto a
S:
	eF = 0
	d = b
	j = ez
	k = eA
	e = eB
	l = eF
	n = eF
	o = eF
	p = eC
	q = eD
	r = eE
	s = z
	t = g
	u = h
	v = f
	goto a
b:
	ez = 0
	eA = I
	eB = J
	eC = K
	eD = L
	eE = N
	goto S
bd:
	I = 780
	J = 0
	K = B
	L = C
	N = A
	goto b
aW:
	cQ = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[10])))
	p3 = m.Env.PyObject_HasAttrWithError(m, l0, p2)
	a = m.M
	switch p3 + 1 {
	case 0:
		d = b
		j = cQ
		k = 788
		e = an
		l = cQ
		n = cQ
		o = cQ
		p = w
		q = x
		r = y
		s = z
		t = g
		u = h
		v = f
		goto a
	case 1:
		goto ds
	default:
	}
	p7 = m.G18
	if l2 == p7 {
		goto be
	}
	p8 = m.G17
	if l2 == p8 {
		goto be
	}
	p9 = m.G5
	if l2 != p9 {
		goto dt
	}
be:
	qa = m.G18
	jw = base.B2i32(l2 == qa)
du:
	if jw == 0 {
		goto dv
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < jx {
		S = l2
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = jx + 1
	S = l2
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	jU = m.G18
	d2 = base.B2i32(S == jU)
	if S == jU {
		b6 = d2
		T = S
		goto j
	}
	qv = m.G17
	if S == qv {
		b6 = d2
		T = S
		goto j
	}
	qw = m.G5
	if S == qw {
		b6 = d2
		T = S
		goto j
	}
	jV = 0
	jW = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if jV <= jW {
		b6 = jW
		T = S
		goto j
	}
	j3 = 790
	j4 = jV
	j5 = S
dw:
	d3 = 0
	d = b
	j = d3
	k = j3
	e = j4
	l = d3
	n = d3
	o = j5
	p = w
	q = x
	r = y
	s = z
	t = g
	u = h
	v = f
	goto a
dc:
	gI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ox = m.G14
	if gI == ox {
		goto dx
	}
	oy = m.G13
	if gI != oy {
		goto dy
	}
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	gJ = 0
	gK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gK {
		dr = gJ
		cu = gJ
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gK + 1
	gL = 0
	dr = gL
	cu = gL
bg:
	gO = 0
	ab = dr
	B = gO
	C = gO
q:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cu != 0 {
		goto dz
	}
	oA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	oB = m.G14
	gP = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if oA != oB {
		goto dA
	}
	if gP <= ab {
		goto r
	}
	oC = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(oC+ab<<2)))
	gQ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if gQ < 1073741824 {
		gS = gQ
		du = ds
		goto bh
	}
	cv = ds
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cv
	D = cv
	bR = ab + 1
dB:
	gW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	oG = m.G13
	if gW == oG {
		goto dC
	}
	oH = m.G14
	if gW != oH {
		goto dD
	}
	gX = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if gX != 2 {
		bS = gX
		goto bj
	}
	gY = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(gY)))
	gZ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < gZ {
		g0 = gY
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = gZ + 1
	oI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	g0 = oI
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if g1 <= 1073741823 {
		g8 = g1
		dB = dx
		goto bk
	}
	dC = dx
bl:
	g9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g9 {
		goto bm
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ha
	if ha != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aV = dC
	aW = oQ
dF:
	if C == 0 {
		goto T
	}
	hj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hj {
		goto T
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hk
	if hk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
T:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = hl
	if B == hl {
		goto U
	}
	hm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hm {
		goto U
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hn
	if hn != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
U:
	bT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	dG = oV
dG:
	aX = *(*int32)(unsafe.Add(a, uint32(dG)))
	if aX == 0 {
		goto dH
	}
	oW = m.G5
	if aX != oW {
		goto dI
	}
dH:
	ho = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	if ho != 0 {
		dG = ho
		goto dG
	}
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dH
	bi = dH
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bi
	hr = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[3])))
	dJ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[4])))
	oZ = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, oY, dJ, oZ)
	a = m.M
	if bU == 0 {
		goto dK
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hs {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hs + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	az = bU
dM:
	o3 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[8])))
	o4 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(o4)+72))
	if hv == 0 {
		goto dN
	}
	o5 = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, az, hu)
	a = m.M
	ac = o5
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ac
	if ac == 0 {
		cC = az
		goto bn
	}
	hw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hw {
		goto bo
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hx
	if hx != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bo:
	o7 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	o8 = m.G12
	if o7 == o8 {
		goto dP
	}
	bV = ac
	hC = b + 48 | 4
	ad = 0
	hD = -2147483645
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ad
	o9 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aA
	if aA == 0 {
		goto dR
	}
	hE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hE {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = hE + 1
dS:
	hF = m.Env.PyObject_Vectorcall(m, bV, hC, hD, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hF
	if ad == 0 {
		goto V
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hG {
		goto V
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hH
	if hH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
V:
	hI = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hI {
		goto bp
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hJ
	if hJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hK = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hK {
		goto bq
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hL
	if hL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bq:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hM
	if hF == hM {
		goto dT
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	hN = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hN {
		goto br
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = hO
	if hO != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
br:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hP
	cA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cA == hP {
		goto W
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < hQ {
		goto W
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = hR
	if hR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
W:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hS
	cB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cB == hS {
		goto X
	}
	hT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < hT {
		goto X
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = hU
	if hU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
X:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hV
	if bi == hV {
		goto Y
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hW {
		goto Y
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hX
	if hX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
dU:
	ab = bR
	B = aV
	C = aW
	goto q
dy:
	dq = m.Env.PyObject_GetIter(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dq
	gM = 0
	if dq == gM {
		goto bc
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(oz)+112))
	if gN == 0 {
		goto bc
	}
	dr = -1
	cu = gN
	goto bg
r:
	gU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gU {
		goto bs
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gV
	if gV != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	w = B
	x = C
	y = A
	goto aW
dz:
	dv = m.T0[cu].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dv
	if dv != 0 {
		D = dv
		bR = ab
		goto dB
	}
	gT = m.Env.PyErr_Occurred(m)
	a = m.M
	if gT == 0 {
		goto r
	}
	oD = m.G25
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = Fn3495(m, gT, oE)
	a = m.M
	if oF == 0 {
		goto bd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
bh:
	*(*int32)(unsafe.Add(a, uint32(du))) = gS + 1
	cv = du
	goto bi
dA:
	if gP <= ab {
		goto r
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ay+ab<<2+16)))
	gR = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gR {
		cv = dt
		goto bi
	}
	gS = gR
	du = dt
	goto bh
s:
	jc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jc {
		goto bt
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jd
	if jd != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bt:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cL == 0 {
		goto Z
	}
	je = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < je {
		goto Z
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jf
	if jf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	jg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jg {
		goto bu
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jh
	if jh != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bu:
	ji = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ji
	cM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cM == ji {
		goto aa
	}
	jj = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jj {
		goto aa
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jk
	if jk != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aa:
	jl = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(jl)))
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(jl))) = p0
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jm
	cO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cN == jm {
		goto ab
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jn {
		goto ab
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jo
	if jo != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ab:
	if cP == 0 {
		goto ac
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jp {
		goto ac
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jq
	if jq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ac:
	if cO == 0 {
		ab = bR
		B = aV
		C = aW
		goto q
	}
	jr = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jr {
		ab = bR
		B = aV
		C = aW
		goto q
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = js
	if js != 0 {
		ab = bR
		B = aV
		C = aW
		goto q
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	goto dU
t:
	ja = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ja {
		goto s
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jb
	if jb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto s
k:
	i2 = *(*int32)(unsafe.Add(a, uint32(bT)+92))
	cH = *(*int32)(unsafe.Add(a, uint32(i2)))
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(i2))) = pZ
	cI = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cH == 0 {
		goto ad
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < i3 {
		goto ad
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = i4
	if i4 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
ad:
	if cJ == 0 {
		goto ae
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < i5 {
		goto ae
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = i6
	if i6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ae:
	i7 = 0
	if cI == i7 {
		goto af
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < i8 {
		goto af
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = i9
	if i9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
af:
	cK = 0
	d = b
	j = cK
	k = b2
	e = i7
	l = cK
	n = cK
	o = cK
	p = aV
	q = aW
	r = A
	s = z
	t = g
	u = h
	v = f
	goto a
f:
	cG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	Fn3438(m, aD)
	a = m.M
	Fn3438(m, aE)
	a = m.M
	Fn3700(m, cG, b+84, b+80, b+76)
	a = m.M
	Fn3458(m, cG, b+96, b+92, b+88)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < i0 {
		goto bv
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = i1
	if i1 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bv:
	pT = *(*int32)(unsafe.Add(a, uint32(b)+84))
	pU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	pV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3459(m, cG, pT, pU, pV)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	pX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	pY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn3496(m, cG, pW, pX, pY)
	a = m.M
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	b2 = aC
	goto k
ag:
	iV = Fn3699(m, i, a4)
	a = m.M
	if iV < 0 {
		aC = aZ
		aD = a4
		aE = i
		goto f
	}
	iW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < iW {
		goto bw
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = iX
	if iX != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bw:
	iY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iY {
		goto bx
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iZ
	if iZ != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bx:
	if iV == 0 {
		goto s
	}
	pQ = m.Env.PyThreadState_Get(m)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	pS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn3496(m, pQ, pR, E, pS)
	a = m.M
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b1
	aC = 785
	aD = b1
	aE = b1
	goto f
c:
	aC = aZ
	aD = 0
	aE = i
	goto f
ah:
	it = Fn3699(m, i, a0)
	a = m.M
	if it < 0 {
		aC = aZ
		aD = a0
		aE = i
		goto f
	}
	iu = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iu {
		goto by
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iv
	if iv != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
by:
	if it == 0 {
		goto t
	}
	iw = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[3])))
	dS = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[11])))
	px = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, pw, dS, px)
	a = m.M
	if bX == 0 {
		goto dV
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ix {
		a1 = bX
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ix + 1
	a1 = bX
bz:
	iA = Fn3699(m, i, a1)
	a = m.M
	if iA < 0 {
		aC = aZ
		aD = a1
		aE = i
		goto f
	}
	iB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iB {
		goto bA
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iC
	if iC != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bA:
	if iA == 0 {
		goto t
	}
	iD = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[3])))
	dT = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[12])))
	pC = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, pB, dT, pC)
	a = m.M
	if bY == 0 {
		goto dW
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iE {
		a2 = bY
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iE + 1
	a2 = bY
bB:
	iH = Fn3699(m, i, a2)
	a = m.M
	if iH < 0 {
		aC = aZ
		aD = a2
		aE = i
		goto f
	}
	iI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iI {
		goto bC
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iJ
	if iJ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bC:
	if iH == 0 {
		goto t
	}
	iK = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[3])))
	dU = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[13])))
	pH = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, pG, dU, pH)
	a = m.M
	if bZ == 0 {
		goto dX
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iL {
		a3 = bZ
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iL + 1
	a3 = bZ
bD:
	iO = Fn3699(m, i, a3)
	a = m.M
	if iO < 0 {
		aC = aZ
		aD = a3
		aE = i
		goto f
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iP {
		goto bE
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iQ
	if iQ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bE:
	if iO == 0 {
		goto t
	}
	iR = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[3])))
	dV = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[14])))
	pM = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, pL, dV, pM)
	a = m.M
	if b0 == 0 {
		goto dY
	}
	iS = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iS {
		a4 = b0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iS + 1
	a4 = b0
	goto ag
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = hd
	ir = m.G1
	if cx != 0 {
		goto d0
	}
	is = 27635
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ir + is
	pt = m.G9
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = m.Env.PyErr_Format(m, pu, ir+53039, b+32)
	a = m.M
	I = cw
	J = cy
	K = B
	L = C
	N = A
	goto b
dD:
	R = m.Env.PyObject_GetIter(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	cw = 780
	if R != 0 {
		goto d2
	}
	I = cw
	J = 0
	K = B
	L = C
	N = A
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(dB))) = g8 + 1
	dC = dB
	goto bl
d3:
	dz = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dz
	g6 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < g6 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = g6 + 1
d4:
	dA = *(*int32)(unsafe.Add(a, uint32(D)+20))
	g7 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741824 <= g7 {
		dC = dA
		goto bl
	}
	g8 = g7
	dB = dA
	goto bk
bj:
	if bS < 3 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oJ = m.G1
	oK = m.G9
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_Format(m, oL, oJ+124945, b)
	a = m.M
	goto bd
dC:
	g2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if g2 == 2 {
		goto d3
	}
	bS = g2
	goto bj
d5:
	dy = 0
	g3 = 780
	if bS < dy {
		I = g3
		J = dy
		K = B
		L = C
		N = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bS
	g4 = m.G1
	if bS == 1 {
		goto d6
	}
	g5 = 27635
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g4 + g5
	oN = m.G9
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_Format(m, oO, g4+53039, b+16)
	a = m.M
	I = g3
	J = dy
	K = B
	L = C
	N = A
	goto b
d6:
	g5 = 125320
	goto d7
d2:
	hb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hb {
		goto bF
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hc
	if hc != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bF:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dD
	oR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(oR)+112))
	cx = m.T0[dE].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cx
	if cx == dD {
		hd = dD
		goto d8
	}
	dF = m.T0[dE].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	if dF != 0 {
		goto d9
	}
	hd = 1
d8:
	he = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < he {
		goto bG
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hf
	if hf != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bG:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cy
	oS = Fn3653(m)
	a = m.M
	if oS == cy {
		goto dZ
	}
	I = cw
	J = cy
	K = B
	L = C
	N = A
	goto b
d9:
	hg = 0
	oT = m.T0[dE].(func(*base.Module, int32) int32)(m, R)
	a = m.M
	oU = Fn3652(m, oT, 2)
	a = m.M
	if !(hg <= oU) {
		ez = hg
		eA = cw
		eB = dF
		eC = B
		eD = C
		eE = A
		goto S
	}
	hh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hh {
		goto bH
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hi
	if hi != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	aV = dF
	aW = cx
	goto dF
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
	hp = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hp {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = hp + 1
ea:
	dI = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dI
	hq = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < hq {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = hq + 1
eb:
	oX = m.Env.PyException_GetTraceback(m, aX)
	a = m.M
	bi = oX
	goto dJ
e:
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h4
	cD = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cD == h4 {
		goto ai
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < h5 {
		goto ai
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = h6
	if h6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
ai:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h7
	cE = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cE == h7 {
		goto aj
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < h8 {
		goto aj
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = h9
	if h9 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aj:
	ia = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(bT)+88))
	pa = m.G42
	cF = 782
	if ib == ia {
		b2 = cF
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(pa)))
	if aY == aB {
		goto ak
	}
	pb = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(pb)+84))
	if ic&67108864 == 0 {
		goto ec
	}
	pc = Fn3474(m, aY, aB)
	a = m.M
	dQ = pc
bI:
	if dQ == 0 {
		b2 = cF
		goto k
	}
ak:
	ii = m.G1
	Fn3457(m, ii+46387, 782, ii+4472)
	a = m.M
	Fn3458(m, bT, b+112, b+116, b+120)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ij = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ij {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ij + 1
ed:
	pk = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[15])))
	pl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	il = *(*int32)(unsafe.Add(a, uint32(pl)+72))
	if il == 0 {
		goto ee
	}
	pm = m.T0[il].(func(*base.Module, int32, int32) int32)(m, E, ik)
	a = m.M
	i = pm
ef:
	aZ = 784
	if i != 0 {
		goto eg
	}
	im = 0
	aC = aZ
	aD = im
	aE = im
	goto f
dK:
	ht = m.Env.PyErr_Occurred(m)
	a = m.M
	if ht == 0 {
		goto eh
	}
	o0 = m.G22
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = m.Env.PyErr_GivenExceptionMatches(m, ht, o1)
	a = m.M
	if o2 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eh:
	dK = Fn3476(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dK
	if dK == 0 {
		goto e
	}
	az = dK
	goto dM
dN:
	o6 = m.Env.PyObject_GetAttr(m, az, hu)
	a = m.M
	ac = o6
	goto dO
bJ:
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
	goto e
bn:
	h1 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < h1 {
		goto e
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = h2
	if h2 != 0 {
		goto e
	}
	h3 = cC
	goto bJ
dP:
	cz = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < hy {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = hy + 1
ei:
	hz = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hz {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = hz + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cz
	hA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hA {
		goto bK
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hB
	if hB != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bK:
	bV = cz
	hC = b + 48
	ad = dL
	hD = 4
	goto dQ
dT:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if h0 == 0 {
		goto e
	}
	cC = h0
	goto bn
dR:
	if ad == 0 {
		goto e
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hY {
		goto e
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hZ
	if hZ == 0 {
		h3 = ad
		goto bJ
	}
	goto e
ec:
	pd = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+84))
	if -1 < pe {
		goto u
	}
	if -1 < ic {
		goto u
	}
	pf = *(*int32)(unsafe.Add(a, uint32(aY)+84))
	if pf&1073741824 == 0 {
		goto u
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+87)))
	if pg&64 == 0 {
		goto u
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aY)+172))
	if dN == 0 {
		goto ek
	}
	id = *(*int32)(unsafe.Add(a, uint32(dN)+8))
	if id < 1 {
		b2 = cF
		goto k
	}
	ie = id
	dO = dN + 16
el:
	ph = *(*int32)(unsafe.Add(a, uint32(dO)))
	if ph == aB {
		goto ak
	}
	ig = ie + -1
	if ig == 0 {
		b2 = cF
		goto k
	}
	ie = ig
	dO = dO + 4
	goto el
u:
	pj = m.Env.PyErr_GivenExceptionMatches(m, aY, aB)
	a = m.M
	dQ = pj
	goto bI
ek:
	dP = aY
em:
	if dP == 0 {
		goto en
	}
	ih = *(*int32)(unsafe.Add(a, uint32(dP)+128))
	if ih != aB {
		dP = ih
		goto em
	}
	goto ak
en:
	pi = m.G24
	dQ = base.B2i32(aB == pi)
	goto bI
ee:
	pn = m.Env.PyObject_GetAttr(m, E, ik)
	a = m.M
	i = pn
	goto ef
eg:
	in = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[3])))
	dR = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[16])))
	pp = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, po, dR, pp)
	a = m.M
	if bW == 0 {
		goto eo
	}
	io = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < io {
		a0 = bW
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = io + 1
	a0 = bW
	goto ah
eo:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip == 0 {
		goto ep
	}
	pq = m.G22
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, ip, pr)
	a = m.M
	if ps == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	iq = Fn3476(m, dR)
	a = m.M
	if iq != 0 {
		a0 = iq
		goto ah
	}
	goto c
d0:
	is = 125320
	goto d1
dV:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto eq
	}
	py = m.G22
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_GivenExceptionMatches(m, iy, pz)
	a = m.M
	if pA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eq:
	iz = Fn3476(m, dS)
	a = m.M
	if iz == 0 {
		goto c
	}
	a1 = iz
	goto bz
dW:
	iF = m.Env.PyErr_Occurred(m)
	a = m.M
	if iF == 0 {
		goto er
	}
	pD = m.G22
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_GivenExceptionMatches(m, iF, pE)
	a = m.M
	if pF == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
er:
	iG = Fn3476(m, dT)
	a = m.M
	if iG == 0 {
		goto c
	}
	a2 = iG
	goto bB
dX:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM == 0 {
		goto es
	}
	pI = m.G22
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = m.Env.PyErr_GivenExceptionMatches(m, iM, pJ)
	a = m.M
	if pK == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
es:
	iN = Fn3476(m, dU)
	a = m.M
	if iN == 0 {
		goto c
	}
	a3 = iN
	goto bD
dY:
	iT = m.Env.PyErr_Occurred(m)
	a = m.M
	if iT == 0 {
		goto et
	}
	pN = m.G22
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = m.Env.PyErr_GivenExceptionMatches(m, iT, pO)
	a = m.M
	if pP == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	iU = Fn3476(m, dV)
	a = m.M
	if iU != 0 {
		a4 = iU
		goto ag
	}
	goto c
l:
	if ci != 0 {
		goto eu
	}
	c5 = 0
bL:
	l9 = m.G5
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < ma {
		eG = b
		bt = c5
		bu = aK
		bv = U
		bw = T
		bx = w
		by = x
		bz = y
		bA = z
		bB = g
		bC = h
		bD = f
		eH = l9
		goto av
	}
	mb = m.G5
	*(*int32)(unsafe.Add(a, uint32(mb))) = ma + 1
	eG = b
	bt = c5
	bu = aK
	bv = U
	bw = T
	bx = w
	by = x
	bz = y
	bA = z
	bB = g
	bC = h
	bD = f
	eH = mb
	goto av
al:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	lk = m.G18
	ep = base.B2i32(V == lk)
	if V == lk {
		ci = ep
		aK = V
		goto l
	}
	rC = m.G17
	if V == rC {
		ci = ep
		aK = V
		goto l
	}
	rD = m.G5
	if V == rD {
		ci = ep
		aK = V
		goto l
	}
	ll = 0
	lm = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if ll <= lm {
		ci = lm
		aK = V
		goto l
	}
	d = b
	j = 0
	k = 811
	e = ll
	l = V
	n = U
	o = T
	p = w
	q = x
	r = y
	s = z
	t = g
	u = h
	v = f
	goto a
m:
	d = b
	j = ce
	k = cf
	e = cg
	l = 0
	n = ch
	o = T
	p = w
	q = x
	r = y
	s = z
	t = g
	u = h
	v = f
	goto a
bM:
	if k4 == 0 {
		goto ev
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k5 {
		V = l2
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k5 + 1
	V = l2
	goto al
am:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = en
	rn = m.G17
	ci = en
	aK = rn
	goto l
bN:
	rm = m.G17
	*(*int32)(unsafe.Add(a, uint32(rm))) = k3 + 1
	goto am
ew:
	ri = m.G18
	if l2 == ri {
		goto bO
	}
	rj = m.G17
	if l2 == rj {
		goto bO
	}
	rk = m.G5
	if l2 != rk {
		goto ex
	}
bO:
	rl = m.G18
	k4 = base.B2i32(l2 == rl)
	goto bM
bP:
	ce = 0
	cf = 809
	cg = cS
	ch = U
	goto m
bQ:
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[17])))
	kX = m.Env.PyObject_HasAttrWithError(m, cb, rg)
	a = m.M
	if kX == -1 {
		goto bP
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kY {
		goto bR
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kZ
	if kZ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if kX != 0 {
		goto ew
	}
	rh = m.G17
	k0 = *(*int32)(unsafe.Add(a, uint32(rh)))
	if k0 < 1073741824 {
		k3 = k0
		goto bN
	}
	goto am
bS:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	rd = *(*int32)(unsafe.Add(a, uint32(b)+104))
	re = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn3459(m, a9, rc, rd, re)
	a = m.M
	ce = ed
	cf = 793
	cg = 0
	ch = bl
	goto m
an:
	kS = 0
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[18])))
	q5 = m.Env.PyObject_HasAttrWithError(m, l0, q4)
	a = m.M
	switch q5 + 1 {
	case 0:
		d = b
		j = kS
		k = 808
		e = cS
		l = kS
		n = U
		o = T
		p = w
		q = x
		r = y
		s = z
		t = g
		u = h
		v = f
		goto a
	case 1:
		goto ey
	default:
	}
	kT = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[3])))
	ek = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[4])))
	q7 = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, q6, ek, q7)
	a = m.M
	if ca == 0 {
		goto ez
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kU {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = kU + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ca
	cb = ca
	goto bQ
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	a9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qA = *(*int32)(unsafe.Add(a, uint32(a9)+92))
	d4 = qA
eC:
	ba = *(*int32)(unsafe.Add(a, uint32(d4)))
	if ba == 0 {
		goto eD
	}
	qB = m.G5
	if ba != qB {
		goto eE
	}
eD:
	j6 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if j6 != 0 {
		d4 = j6
		goto eC
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d5
	d7 = d5
eF:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j9
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d7
	ka = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[3])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[4])))
	qE = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, qD, d8, qE)
	a = m.M
	if b7 == j9 {
		goto eG
	}
	kb = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kb {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kb + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	ae = b7
eI:
	qI = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[19])))
	qJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(qJ)+72))
	if kg == 0 {
		goto eJ
	}
	qK = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, ae, kf)
	a = m.M
	af = qK
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	if af == 0 {
		goto eL
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kh {
		goto bT
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ki
	if ki != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bT:
	qM = *(*int32)(unsafe.Add(a, uint32(af)+4))
	qN = m.G12
	if qM == qN {
		goto eM
	}
	bb = 0
	kn = b + 48 | 4
	ko = af
	kp = -2147483646
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bb
	qO = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	if aG == 0 {
		bc = bb
		goto v
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kq {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = kq + 1
eO:
	b8 = m.Env.PyObject_Vectorcall(m, ko, kn, kp, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b8
	if bb == 0 {
		goto ao
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kr {
		goto ao
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = ks
	if ks != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	kt = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kt {
		goto bU
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ku
	if ku != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kv = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < kv {
		goto bV
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = kw
	if kw != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bV:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	if b8 == eb {
		bc = eb
		goto v
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kx {
		goto bW
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ky
	if ky != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bW:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cV
	qP = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn3438(m, qP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3438(m, qQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	Fn3438(m, d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cV
	U = bl
	goto an
j:
	cS = 0
	if b6 == cS {
		U = cS
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0
	jX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jX {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jX + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	qx = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	if aF == 0 {
		goto eQ
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jY {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = jY + 1
eR:
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[10])))
	bl = m.Env.PyObject_VectorcallMethod(m, qz, b+48, int32(-2147483647), aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bl
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jZ {
		goto bX
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j0
	if j0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < j1 {
		goto bY
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = j2
	if j2 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bl != 0 {
		goto eB
	}
eQ:
	j3 = 791
	j4 = 0
	j5 = T
	goto dw
ds:
	p4 = m.G17
	jt = *(*int32)(unsafe.Add(a, uint32(p4)))
	if 1073741823 < jt {
		goto eS
	}
	p5 = m.G17
	*(*int32)(unsafe.Add(a, uint32(p5))) = jt + 1
eS:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	p6 = m.G17
	b6 = dW
	T = p6
	goto j
dt:
	ju = 0
	jv = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if ju <= jv {
		jw = jv
		goto du
	}
	ez = ju
	eA = 789
	eB = 0
	eC = w
	eD = x
	eE = y
	goto S
dv:
	jy = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[3])))
	dX = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[4])))
	qc = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, qb, dX, qc)
	a = m.M
	if b3 == 0 {
		goto eT
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jz {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = jz + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b3
	a5 = b3
eV:
	qg = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[19])))
	qh = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(qh)+72))
	if jD == 0 {
		goto eW
	}
	qi = m.T0[jD].(func(*base.Module, int32, int32) int32)(m, a5, jC)
	a = m.M
	a6 = qi
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	b4 = 789
	if a6 == 0 {
		I = b4
		J = an
		K = w
		L = x
		N = y
		goto b
	}
	jE = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jE {
		goto bZ
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jF
	if jF != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bZ:
	jG = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[3])))
	dZ = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[4])))
	ql = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, qk, dZ, ql)
	a = m.M
	if b5 == 0 {
		goto eY
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jH {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = jH + 1
eZ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b5
	a7 = b5
e0:
	qp = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[6])))
	qq = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(qq)+72))
	if jL == 0 {
		goto e1
	}
	qr = m.T0[jL].(func(*base.Module, int32, int32) int32)(m, a7, jK)
	a = m.M
	a8 = qr
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	if a8 == 0 {
		I = b4
		J = an
		K = w
		L = x
		N = y
		goto b
	}
	jM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jM {
		goto b0
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = jN
	if jN != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
b0:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d1
	jO = m.Env.PySequence_Contains(m, a8, a6)
	a = m.M
	if jO < d1 {
		I = b4
		J = d1
		K = w
		L = x
		N = y
		goto b
	}
	jP = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jP {
		goto b1
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jQ
	if jQ != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jR {
		goto b2
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jS
	if jS != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
b2:
	qt = m.G17
	qu = m.G18
	if jO == 1 {
		goto e3
	}
	cR = qt
e4:
	jT = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jT {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = jT + 1
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	S = cR
	goto bf
eT:
	jA = m.Env.PyErr_Occurred(m)
	a = m.M
	if jA == 0 {
		goto b3
	}
	qd = m.G22
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_GivenExceptionMatches(m, jA, qe)
	a = m.M
	if qf != 0 {
		goto e6
	}
	jB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jB
	I = 789
	J = jB
	K = w
	L = x
	N = y
	goto b
b3:
	dY = Fn3476(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dY
	if dY != 0 {
		a5 = dY
		goto eV
	}
	I = 789
	J = an
	K = w
	L = x
	N = y
	goto b
e6:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b3
eW:
	qj = m.Env.PyObject_GetAttr(m, a5, jC)
	a = m.M
	a6 = qj
	goto eX
eY:
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI == 0 {
		goto b4
	}
	qm = m.G22
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = m.Env.PyErr_GivenExceptionMatches(m, jI, qn)
	a = m.M
	if qo != 0 {
		goto e7
	}
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jJ
	I = b4
	J = jJ
	K = w
	L = x
	N = y
	goto b
b4:
	d0 = Fn3476(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d0
	if d0 == 0 {
		I = b4
		J = an
		K = w
		L = x
		N = y
		goto b
	}
	a7 = d0
	goto e0
e7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
e1:
	qs = m.Env.PyObject_GetAttr(m, a7, jK)
	a = m.M
	a8 = qs
	goto e2
e3:
	cR = qu
	goto e4
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	j7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < j7 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = j7 + 1
e8:
	d6 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d6
	j8 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < j8 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = j8 + 1
e9:
	qC = m.Env.PyException_GetTraceback(m, ba)
	a = m.M
	d7 = qC
	goto eF
w:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	qR = m.G44
	if ee == ed {
		goto bS
	}
	aH = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(qR)))
	if aH != ag {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = 0
	cX = ee
fb:
	kQ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kQ {
		goto ap
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kR
	if kR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ap:
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn3459(m, a9, q0, q1, q2)
	a = m.M
	U = bl
	goto an
v:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kB
	cW = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cW == kB {
		goto aq
	}
	kC = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kC {
		goto aq
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kD
	if kD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aq:
	kE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kE
	if bc == kE {
		goto ar
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kF {
		goto ar
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kG
	if kG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto w
eG:
	kc = m.Env.PyErr_Occurred(m)
	a = m.M
	if kc == 0 {
		goto b5
	}
	qF = m.G22
	qG = *(*int32)(unsafe.Add(a, uint32(qF)))
	qH = m.Env.PyErr_GivenExceptionMatches(m, kc, qG)
	a = m.M
	if qH != 0 {
		goto fc
	}
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kd
	bc = kd
	goto v
b5:
	d9 = Fn3476(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d9
	ke = 0
	if d9 == ke {
		bc = ke
		goto v
	}
	ae = d9
	goto eI
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b5
eJ:
	qL = m.Env.PyObject_GetAttr(m, ae, kf)
	a = m.M
	af = qL
	goto eK
eL:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ec
	kz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kz {
		goto w
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kA
	if kA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto w
eM:
	cT = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(af)+8))
	kj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kj {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = kj + 1
fd:
	kk = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < kk {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = kk + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cU
	kl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kl {
		goto b6
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = km
	if km != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b6:
	bb = cT
	kn = b + 48
	ko = cU
	kp = 3
	goto eN
fa:
	qS = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(qS)+84))
	if kH&67108864 == 0 {
		goto ff
	}
	qT = Fn3474(m, aH, ag)
	a = m.M
	ej = qT
b7:
	if ej == 0 {
		goto bS
	}
	kO = *(*int32)(unsafe.Add(a, uint32(a9)+88))
	kP = 0
	*(*int32)(unsafe.Add(a, uint32(a9)+88)) = kP
	if kO == kP {
		goto ap
	}
	cX = kO
	goto fb
ff:
	qU = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+84))
	if -1 < qV {
		goto x
	}
	if -1 < kH {
		goto x
	}
	qW = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if qW&1073741824 == 0 {
		goto x
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if qX&64 == 0 {
		goto x
	}
	kI = 1
	if aH == ag {
		b9 = kI
		goto n
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aH)+172))
	if ef == 0 {
		goto fg
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(ef)+8))
	if 1 <= kJ {
		goto fh
	}
	kN = 0
fi:
	ej = kN
	goto b7
x:
	qZ = m.Env.PyErr_GivenExceptionMatches(m, aH, ag)
	a = m.M
	ej = qZ
	goto b7
n:
	kN = b9
	goto fi
fg:
	ei = aH
fj:
	if ei == 0 {
		goto fk
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ei)+128))
	if kM != ag {
		ei = kM
		goto fj
	}
	b9 = kI
	goto n
fh:
	eg = ef + 16
	eh = kJ + -1
fl:
	kK = *(*int32)(unsafe.Add(a, uint32(eg)))
	kL = base.B2i32(kK == ag)
	if kK == ag {
		b9 = kL
		goto n
	}
	if eh != 0 {
		eg = eg + 4
		eh = eh + -1
		goto fl
	}
	b9 = kL
	goto n
fk:
	qY = m.G24
	b9 = base.B2i32(ag == qY)
	goto n
ey:
	rb = m.G17
	kW = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741824 <= kW {
		goto am
	}
	k3 = kW
	goto bN
ez:
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV == 0 {
		goto b8
	}
	q8 = m.G22
	q9 = *(*int32)(unsafe.Add(a, uint32(q8)))
	ra = m.Env.PyErr_GivenExceptionMatches(m, kV, q9)
	a = m.M
	if ra != 0 {
		goto fm
	}
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = el
	ce = el
	cf = 809
	cg = el
	ch = U
	goto m
b8:
	em = Fn3476(m, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = em
	if em != 0 {
		cb = em
		goto bQ
	}
	goto bP
fm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b8
ex:
	k1 = 0
	k2 = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if k1 <= k2 {
		k4 = k2
		goto bM
	}
	ce = 0
	cf = 810
	cg = k1
	ch = U
	goto m
ev:
	ro = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[4])))
	aI = Fn3465(m, rp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	cc = 0
	if aI == cc {
		cd = cc
		goto o
	}
	rq = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[17])))
	rr = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	k7 = *(*int32)(unsafe.Add(a, uint32(rr)+72))
	if k7 == 0 {
		goto fn
	}
	rs = m.T0[k7].(func(*base.Module, int32, int32) int32)(m, aI, k6)
	a = m.M
	bd = rs
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	if bd == 0 {
		cd = cc
		goto o
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < k8 {
		goto b9
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = k9
	if k9 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
b9:
	ru = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[4])))
	aJ = Fn3465(m, rv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	if aJ == 0 {
		cd = cc
		goto o
	}
	rw = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[6])))
	rx = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(rx)+72))
	if lb == 0 {
		goto fp
	}
	ry = m.T0[lb].(func(*base.Module, int32, int32) int32)(m, aJ, la)
	a = m.M
	be = ry
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = be
	if be == 0 {
		cd = cc
		goto o
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < lc {
		goto ca
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ld
	if ld != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ca:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eo
	le = m.Env.PySequence_Contains(m, be, bd)
	a = m.M
	if le < eo {
		cd = eo
		goto o
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lf {
		goto cb
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lg
	if lg != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < lh {
		goto cc
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = li
	if li != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
cc:
	rA = m.G17
	rB = m.G18
	if le == 1 {
		goto fr
	}
	cY = rA
fs:
	lj = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lj {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = lj + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	V = cY
	goto al
o:
	ce = 0
	cf = 810
	cg = cd
	ch = U
	goto m
fn:
	rt = m.Env.PyObject_GetAttr(m, aI, k6)
	a = m.M
	bd = rt
	goto fo
fp:
	rz = m.Env.PyObject_GetAttr(m, aJ, la)
	a = m.M
	be = rz
	goto fq
fr:
	cY = rB
	goto fs
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	ln = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ln {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ln + 1
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	rE = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	if aL == 0 {
		goto fv
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lo {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = lo + 1
fw:
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[18])))
	bm = m.Env.PyObject_VectorcallMethod(m, rG, b+48, int32(-2147483647), aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	lp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < lp {
		goto cd
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = lq
	if lq != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	lr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lr {
		goto ce
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ls
	if ls != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	if bm != 0 {
		goto fx
	}
fv:
	lt = 0
	d = b
	j = lt
	k = 812
	e = lt
	l = aK
	n = U
	o = T
	p = w
	q = x
	r = y
	s = z
	t = g
	u = h
	v = f
	goto a
fx:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eq
	cj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3455(m, cj, b+108, b+104, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eq
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[4])))
	aM = Fn3465(m, rI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	if aM == eq {
		goto y
	}
	rJ = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[17])))
	rK = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(rK)+72))
	if lv == 0 {
		goto fy
	}
	rL = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, aM, lu)
	a = m.M
	ah = rL
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	if ah == 0 {
		goto y
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lw {
		goto cf
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lx
	if lx != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cf:
	rN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	rO = m.G12
	if rN == rO {
		goto fA
	}
	lC = -2147483646
	er = 0
	lD = ah
	lE = b + 48 | 4
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	rP = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aN
	if aN == 0 {
		goto y
	}
	lF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lF {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = lF + 1
fC:
	ck = m.Env.PyObject_Vectorcall(m, lD, lE, lC, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ck
	Fn3438(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	lG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < lG {
		goto cg
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = lH
	if lH != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(b)+120))
	lI = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < lI {
		goto ch
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = lJ
	if lJ != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
ch:
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lK
	if ck == lK {
		goto y
	}
	lL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lL {
		goto ci
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lM
	if lM != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ci:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c1
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn3438(m, rQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	rR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn3438(m, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c1
	rS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn3438(m, rS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	c5 = bm
	goto bL
y:
	bn = 0
	Fn3438(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
	Fn3438(m, bn)
	a = m.M
	rT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn3438(m, rT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	rU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3438(m, rU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	rV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn3438(m, rV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	rW = m.G42
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = Fn3456(m, cj, rX)
	a = m.M
	if rY != 0 {
		goto fD
	}
	l4 = 814
fE:
	sg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	si = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn3459(m, cj, sg, sh, si)
	a = m.M
	d = b
	j = bm
	k = l4
	e = 0
	l = aK
	n = U
	o = T
	p = w
	q = x
	r = y
	s = z
	t = g
	u = h
	v = f
	goto a
fy:
	rM = m.Env.PyObject_GetAttr(m, aM, lu)
	a = m.M
	ah = rM
	goto fz
fA:
	cZ = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ly = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ly {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ly + 1
fF:
	lz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lz {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = lz + 1
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c0
	lA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < lA {
		goto cj
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = lB
	if lB != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cj:
	lC = 3
	er = cZ
	lD = c0
	lE = b + 48
	goto fB
ck:
	l7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < l7 {
		goto cl
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = l8
	if l8 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cl:
	sj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn3438(m, sj)
	a = m.M
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ey
	Fn3438(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ey
	sk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3438(m, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ey
	sl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	sn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn3459(m, cj, sl, sm, sn)
	a = m.M
	c5 = bm
	goto bL
fH:
	l5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < l5 {
		goto cm
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = l6
	if l6 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	goto ck
fD:
	lN = m.G1
	Fn3457(m, lN+46387, 814, lN+4472)
	a = m.M
	Fn3458(m, cj, b+124, b+120, b+116)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	lO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lO {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = lO + 1
fI:
	rZ = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[15])))
	r0 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(r0)+72))
	if lQ == 0 {
		goto fJ
	}
	r1 = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, H, lP)
	a = m.M
	F = r1
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F
	cl = 816
	if F != 0 {
		goto fL
	}
	c2 = cl
	c3 = 0
as:
	ev = 0
	ew = c2
	ex = c3
cn:
	c4 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	Fn3438(m, ev)
	a = m.M
	Fn3438(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	Fn3700(m, c4, b+88, b+92, b+96)
	a = m.M
	Fn3458(m, c4, b+76, b+80, b+84)
	a = m.M
	lZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lZ {
		goto co
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = l3
	if l3 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
co:
	sa = *(*int32)(unsafe.Add(a, uint32(b)+88))
	sb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	sc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn3459(m, c4, sa, sb, sc)
	a = m.M
	sd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	se = *(*int32)(unsafe.Add(a, uint32(b)+80))
	sf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn3496(m, c4, sd, se, sf)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	l4 = ew
	goto fE
fJ:
	r2 = m.Env.PyObject_GetAttr(m, H, lP)
	a = m.M
	F = r2
	goto fK
fL:
	r3 = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[20])))
	bo = Fn3465(m, r4)
	a = m.M
	if bo == 0 {
		c2 = cl
		c3 = F
		goto as
	}
	lR = Fn3699(m, F, bo)
	a = m.M
	if lR < 0 {
		ev = bo
		ew = cl
		ex = F
		goto cn
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < lS {
		goto cp
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = lT
	if lT != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cp:
	if lR == 0 {
		goto fH
	}
	r5 = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[11])))
	bp = Fn3465(m, r6)
	a = m.M
	if bp == 0 {
		c2 = cl
		c3 = F
		goto as
	}
	lU = Fn3699(m, F, bp)
	a = m.M
	if lU < 0 {
		ev = bp
		ew = cl
		ex = F
		goto cn
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < lV {
		goto cq
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = lW
	if lW != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cq:
	lX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lX {
		goto cr
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lY
	if lY != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cr:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = et
	if lU == et {
		goto ck
	}
	r7 = m.Env.PyThreadState_Get(m)
	a = m.M
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn3496(m, r7, r8, H, r9)
	a = m.M
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eu
	c2 = 817
	c3 = et
	goto as
}
func Fn3891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, mW, b, aA, I, mX, cY, ag, mY, ek, cZ, el, c0, em, mZ, J int32
	var f, g, en, eo, m0, m1, B, ep, eq, er, es, m2, m3, k, et, eu int32
	var a5, m4, c1, ah, m5, ev, c2, ew, c3, ex, m6, ai, o, p, ey, m7 int32
	var c4, m8, a6, ez, eA, m9, na, nb, c5, C, nc, nd, ne, nf, eB, eC int32
	var eD, eE, eF, aB, ng, c6, aj, nh, eG, c7, eH, c8, eI, ni, aC, eJ int32
	var eK, nj, c9, nk, a7, eL, eM, nl, nm, nn, da, K, no, np, bJ, bK int32
	var eN, eO, eP, eQ, eR, a8, aD, eS, a9, eT, eU, eV, eW, eX, eY, eZ int32
	var nq, e0, nr, e1, bL, ns, bM, e2, e3, e4, e5, e6, e7, e8, bN, e9 int32
	var fa, fb, bO, fc, fd, fe, ff, nt, bP, ak, L, nu, fg, nv, nw, nx int32
	var ny, nz, db, fh, fi, dc, nA, fj, dd, fk, nB, nC, de, fl, h, fm int32
	var nD, fn, nE, fo, nF, nG, c, u, fp, nH, df, nI, ba, fq, fr, nJ int32
	var nK, nL, fs, al, ft, fu, fv, fw, nM, dg, nN, bb, fx, fy, nO, nP int32
	var nQ, fz, am, fA, fB, fC, fD, nR, dh, nS, bc, fE, fF, nT, nU, nV int32
	var fG, an, fH, fI, fJ, nW, nX, aE, fK, fL, fM, fN, fO, bQ, fP, fQ int32
	var v, w, x, bR, aF, fR, fS, nY, nZ, n0, n1, n2, n3, aG, N, fT int32
	var bS, n4, bT, bU, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, bV, f4 int32
	var f5, f6, f7, f8, bW, f9, ga, gb, bX, n5, gc, bY, bZ, gd, ge, gf int32
	var gg, gh, gi, gj, n6, di, n7, bd, gk, gl, n8, n9, oa, dj, D, ob int32
	var oc, od, oe, gm, gn, gp, gq, gr, aH, of, dk, ao, og, gs, dl, gt int32
	var dm, gu, oh, gv, gw, gx, oi, dn, oj, be, gy, gz, ok, ol, om, do int32
	var O, on, oo, b0, b1, gA, gB, gC, gD, gE, gF, bf, aI, bg, gG, gH int32
	var gI, gJ, gK, gL, gM, op, gN, oq, gO, b2, or, b3, b4, gP, gQ, gR int32
	var gS, gT, gU, b5, gV, gW, dp, b6, gX, gY, gZ, g0, os, b7, ap, P int32
	var ot, g1, ou, ov, ow, ox, oy, dq, g2, g3, dr, oz, g4, ds, g5, oA int32
	var oB, dt, g6, i, g7, oC, g8, oD, g9, oE, oF, q, b8, ha, hb, oG int32
	var du, oH, bh, hc, hd, oI, oJ, oK, he, aq, hf, hg, hh, hi, oL, dv int32
	var oM, bi, hj, hk, oN, oO, oP, hl, hm, hn, ar, ho, hp, hq, hr, hs int32
	var bj, bk, bl, bm, b9, aJ, ht, hu, oQ, oR, oS, oT, oU, oV, aK, Q int32
	var hv, ca, oW, cb, cc, hw, hx, hy, hz, hA, hB, hC, hD, cd, hE, hF int32
	var hG, hH, hI, ce, hJ, hK, hL, cf, oX, hM, cg, ch, hN, hO, hP, hQ int32
	var hR, hS, hT, oY, dw, oZ, bn, hU, hV, o0, o1, o2, dx, E, o3, o4 int32
	var o5, o6, hW, hX, hY, hZ, h0, aL, o7, dy, as, o8, h1, dz, h2, dA int32
	var h3, o9, h4, h5, h6, pa, dB, pb, bo, h7, h8, pc, pd, pe, dC, R int32
	var pf, pg, ci, cj, h9, ia, ib, ic, id, ie, bp, aM, bq, ig, ih, ii int32
	var ij, ik, il, im, ph, in, pi, io, ck, pj, cl, cm, ip, iq, ir, is int32
	var it, iu, cn, iv, iw, ix, co, iy, iz, dD, iA, pk, iB, S, z, pl int32
	var iC, pm, pn, po, pp, pq, iD, dE, iE, dF, dG, iF, iG, dH, iH, pr int32
	var br, iI, ps, dI, iJ, r, iK, pt, iL, pu, iM, pv, pw, l, bs, px int32
	var py, aN, iN, iO, iP, pz, pA, aO, iQ, iR, iS, iT, iU, cp, iV, iW int32
	var bt, bu, bv, cq, aP, iX, iY, pB, pC, pD, pE, pF, pG, aQ, dJ, pH int32
	var pI, pJ, iZ, i0, i1, i2, pK, i3, pL, pM, pN, pO, i4, pP, dK, pQ int32
	var bw, i5, i6, pR, pS, pT, dL, F, pU, pV, pW, pX, i7, i8, i9, ja int32
	var jb, aR, pY, dM, at, pZ, jc, dN, jd, dO, je, p0, jf, jg, jh, p1 int32
	var dP, p2, bx, ji, jj, p3, p4, p5, dQ, T, p6, p7, cr, cs, jk, jl int32
	var jm, jn, jo, jp, by, aS, bz, jq, jr, js, jt, p8, p9, ju, jv, qa int32
	var jw, qb, jx, ct, qc, cu, cv, jy, jz, jA, jB, jC, jD, jE, jF, jG int32
	var cw, qd, qe, qf, jH, s, jI, qg, jJ, qh, jK, qi, qj, U, dR, qk int32
	var ql, aT, jL, jM, jN, jO, jP, cx, jQ, jR, dS, dT, dU, cy, aU, jS int32
	var jT, qm, qn, qo, qp, qq, qr, aV, jU, qs, qt, qu, jV, jW, qv, dV int32
	var qw, qx, qy, qz, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int32
	var cz, j9, cA, ka, kb, kc, kd, ke, kf, kg, cB, kh, ki, kj, kk, kl int32
	var qA, km, qB, kn, qC, qD, cC, ko, d, cD, kp, kq, A, kr, cE, ks int32
	var kt, ku, cF, kv, kw, kx, ky, qE, au, V, qF, kz, qG, qH, qI, qJ int32
	var qK, dW, kA, kB, dX, qL, kC, dY, kD, qM, qN, dZ, kE, y, kF, qO int32
	var kG, qP, kH, qQ, qR, W, kI, qS, kJ, qT, kK, qU, qV, kL, kM, kN int32
	var qW, kO, qX, kP, qY, qZ, X, kQ, q0, kR, q1, kS, q2, q3, kT, kU int32
	var kV, cG, Y, bA, bB, av, kW, kX, kY, G, q4, q5, kZ, k0, k1, d0 int32
	var k2, bC, k3, d1, k4, aW, aX, d2, k5, k6, k7, cH, k8, k9, la, lb int32
	var lc, ld, aY, cI, cJ, q6, q7, cK, le, lf, lg, lh, li, lj, aZ, Z int32
	var lk, cL, ll, lm, ln, lo, lp, lq, bD, aw, d3, q8, ax, aa, q9, lr int32
	var ra, rb, rc, rd, re, d4, ls, d5, lt, rf, lu, d6, lv, rg, rh, d7 int32
	var lw, lx, cM, ly, lz, lA, cN, lB, lC, lD, lE, d8, lF, lG, d9, ab int32
	var ac, lH, cO, lI, lJ, lK, lL, lM, lN, ea, ri, lO, H, rj, lP, rk int32
	var lQ, rl, rm, j, rn, lR, ro, lS, rp, rq, n, ad, lT, rr, rs, bE int32
	var bF, lU, lV, eb, ec, lW, lX, ay, cP, cQ, ae, rt, ru, e, lY, lZ int32
	var l2, l3, l4, l5, l6, l7, rv, rw, rx, ry, l8, l9, ma, mb, mc, rz int32
	var rA, bG, bH, md, me, ed, ee, mf, mg, az, cR, af, cS, cT, mh, mi int32
	var mj, mk, cU, ef, eg, ml, mm, mn, eh, mo, mp, mq, mr, bI, ms, mt int32
	var mu, mv, mw, mx, my, mz, mA, mB, cV, mC, mD, mE, mF, mG, cW, mH int32
	var mI, cX, mJ, mK, mL, a0, ei, a1, a2, a3, ej, a4, mM, mN, mO, mP int32
	var mQ, mR, mS, mT, mU, mV int32
	_ = q7
	t = 0
	mW = m.G0
	b = mW - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	aA = b + 8
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(I)+92))
	cY = mX
cj:
	ag = *(*int32)(unsafe.Add(a, uint32(cY)))
	if ag == 0 {
		goto ck
	}
	mY = m.G5
	if ag != mY {
		goto cl
	}
ck:
	ek = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if ek != 0 {
		cY = ek
		goto cj
	}
	cZ = 0
	J = cZ
	f = cZ
	g = cZ
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	en = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < en {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = en + 1
cn:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	B = m.Env.PyObject_VectorcallMethod(m, m1, b+4, int32(-2147483647), eo)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ep {
		goto aZ
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eq
	if eq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aZ:
	if B != 0 {
		goto co
	}
	bD = 118
cp:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	d3 = *(*int32)(unsafe.Add(a, uint32(I)+88))
	q8 = m.G22
	if d3 == aw {
		ab = bD
		ac = aw
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(q8)))
	if ax != aa {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = 0
	cM = d3
cr:
	ly = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ly {
		goto B
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lz
	if lz != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
B:
	lA = *(*int32)(unsafe.Add(a, uint32(I)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = J
	if cN == 0 {
		goto C
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lB {
		goto C
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lC
	if lC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
C:
	if f == 0 {
		goto D
	}
	lD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lD {
		goto D
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lE
	if lE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	d8 = 0
	if g == d8 {
		H = d8
		goto e
	}
	lF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lF {
		H = d8
		goto e
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lG
	d9 = 0
	if lG == d9 {
		lO = d9
		goto a0
	}
	H = d9
e:
	rj = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[22])))
	rk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(rk)+72))
	if lQ == 0 {
		goto cs
	}
	rl = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, l0, lP)
	a = m.M
	j = rl
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	if j != 0 {
		goto cu
	}
	mz = 0
	mA = 162
cv:
	mB = 0
	cV = b
	mC = 0
	mD = mz
	mE = B
	mF = mA
	mG = H
cw:
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+56))
	if cW == 0 {
		goto E
	}
	mH = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < mH {
		goto E
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = mI
	if mI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
E:
	cX = *(*int32)(unsafe.Add(a, uint32(cV)+40))
	if cX == 0 {
		goto F
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < mJ {
		goto F
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = mK
	if mK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
F:
	mL = m.G1
	Fn3790(m, mL+53108, mF, mL+1905)
	a = m.M
	a0 = mB
	ei = cV
	a1 = mC
	a2 = mD
	a3 = mE
	ej = 0
	a4 = mG
a1:
	if a3 == 0 {
		goto G
	}
	mM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mM {
		goto G
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mN
	if mN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
G:
	if a4 == 0 {
		goto H
	}
	mO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mO {
		goto H
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mP
	if mP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
H:
	if a2 == 0 {
		goto I
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < mQ {
		goto I
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = mR
	if mR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
I:
	if a0 == 0 {
		goto J
	}
	mS = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mS {
		goto J
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mT
	if mT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
J:
	if a1 == 0 {
		goto K
	}
	mU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < mU {
		goto K
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = mV
	if mV != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
K:
	m.G0 = ei + 64
	return ej
cl:
	el = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < el {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = el + 1
cx:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	em = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < em {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = em + 1
cy:
	mZ = m.Env.PyException_GetTraceback(m, ag)
	a = m.M
	J = ag
	f = c0
	g = mZ
	goto cm
a2:
	if bI == 0 {
		goto L
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mx {
		goto L
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = my
	if my != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
L:
	mB = mw
	cV = b
	mC = ms
	mD = mt
	mE = B
	mF = mu
	mG = mv
	goto cw
a0:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	H = lO
	goto e
d:
	lH = *(*int32)(unsafe.Add(a, uint32(I)+92))
	cO = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lH))) = J
	if cO == 0 {
		goto M
	}
	lI = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lI {
		goto M
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lJ
	if lJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	lK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lK {
		goto N
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lL
	if lL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if g == 0 {
		goto O
	}
	lM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < lM {
		goto O
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = lN
	if lN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	ea = 0
	ri = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bI = ri
	ms = ea
	mt = ea
	mu = ab
	mv = ac
	mw = ea
	goto a2
co:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < er {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = er + 1
cz:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = es
	m2 = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	k = m.Env.PyObject_VectorcallMethod(m, m3, b+4, int32(-2147483647), es)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < et {
		goto a3
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = eu
	if eu != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	if k == 0 {
		bD = 119
		goto cp
	}
	a5 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	c1 = m4
cA:
	ah = *(*int32)(unsafe.Add(a, uint32(c1)))
	if ah == 0 {
		goto cB
	}
	m5 = m.G5
	if ah != m5 {
		goto cC
	}
cB:
	ev = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if ev != 0 {
		c1 = ev
		goto cA
	}
	c2 = 0
	ai = c2
	o = c2
	p = c2
cD:
	ey = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[23])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[24])))
	m8 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, m7, c4, m8)
	a = m.M
	if a6 == 0 {
		goto cE
	}
	ez = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ez {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ez + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	C = a6
cG:
	nc = m.G18
	if C == nc {
		goto a4
	}
	nd = m.G17
	if C == nd {
		goto a4
	}
	ne = m.G5
	if C != ne {
		goto cH
	}
a4:
	nf = m.G18
	eC = base.B2i32(C == nf)
cI:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto a5
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a5:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eF
	if eC == eF {
		goto i
	}
	aB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	c6 = ng
cJ:
	aj = *(*int32)(unsafe.Add(a, uint32(c6)))
	if aj == 0 {
		goto cK
	}
	nh = m.G5
	if aj != nh {
		goto cL
	}
cK:
	eG = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	if eG != 0 {
		c6 = eG
		goto cJ
	}
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c7
	aC = c7
cM:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	eK = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[23])))
	c9 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[24])))
	nk = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, nj, c9, nk)
	a = m.M
	if a7 == eJ {
		goto cN
	}
	eL = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eL {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = eL + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	K = a7
cP:
	no = *(*int32)(unsafe.Add(a, uint32(K)+4))
	np = m.G12
	if no == np {
		goto cQ
	}
	eR = aA
	a8 = K
	aD = 0
	eS = -2147483646
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	a9 = Fn3820(m, a8, eR, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	if aD == 0 {
		goto P
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eT {
		goto P
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eU
	if eU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	eV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eV {
		goto a6
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eW
	if eW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a6:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eX
	if a9 == eX {
		goto cS
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eY {
		goto a7
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eZ
	if eZ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	nq = m.G5
	e0 = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < e0 {
		goto cT
	}
	nr = m.G5
	*(*int32)(unsafe.Add(a, uint32(nr))) = e0 + 1
cT:
	e1 = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bL = *(*int32)(unsafe.Add(a, uint32(e1)))
	ns = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(e1))) = ns
	bM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bL == 0 {
		goto Q
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < e2 {
		goto Q
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = e3
	if e3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
Q:
	if bM == 0 {
		goto R
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < e4 {
		goto R
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = e5
	if e5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
R:
	if aC == 0 {
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < e6 {
		goto b
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = e7
	if e7 != 0 {
		goto b
	}
	cz = aC
S:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
b:
	j9 = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	cA = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = ai
	if cA == 0 {
		goto T
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ka {
		goto T
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kb
	if kb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
T:
	if o == 0 {
		goto U
	}
	kc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kc {
		goto U
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kd
	if kd != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	if p == 0 {
		goto V
	}
	ke = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ke {
		goto V
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kf
	if kf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	kg = *(*int32)(unsafe.Add(a, uint32(I)+92))
	cB = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kg))) = J
	if cB == 0 {
		goto W
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kh {
		goto W
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ki
	if ki != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
W:
	if f == 0 {
		goto X
	}
	kj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < kj {
		goto X
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = kk
	if kk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	kl = 0
	qA = m.G5
	if g == kl {
		cC = qA
		goto Y
	}
	km = *(*int32)(unsafe.Add(a, uint32(g)))
	qB = m.G5
	if 1073741823 < km {
		cC = qB
		goto Y
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kn
	qC = m.G5
	if kn != 0 {
		cC = qC
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	qD = m.G5
	cC = qD
Y:
	ko = 0
	a0 = ko
	ei = b
	a1 = kl
	a2 = ko
	a3 = B
	ej = cC
	a4 = k
	goto a1
cC:
	ew = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ew {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ew + 1
cU:
	c3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ex {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ex + 1
cV:
	m6 = m.Env.PyException_GetTraceback(m, ah)
	a = m.M
	ai = ah
	o = c3
	p = m6
	goto cD
f:
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kr
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cE == kr {
		goto Z
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ks {
		goto Z
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = kt
	if kt != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
Z:
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ku
	cF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cF == ku {
		goto aa
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kv {
		goto aa
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kw
	if kw != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aa:
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	qE = m.G42
	if ky == kx {
		Z = A
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(ky)+4))
	V = *(*int32)(unsafe.Add(a, uint32(qE)))
	if au == V {
		goto ab
	}
	qF = *(*int32)(unsafe.Add(a, uint32(V)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(qF)+84))
	if kz&67108864 == 0 {
		goto cW
	}
	qG = Fn3796(m, au, V)
	a = m.M
	dZ = qG
a8:
	if dZ == 0 {
		Z = A
		goto m
	}
ab:
	kE = m.G1
	Fn3790(m, kE+53108, A, kE+1905)
	a = m.M
	Fn3791(m, a5, b+56, b+40, b+60)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kF {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = kF + 1
cX:
	qO = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[25])))
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kH = *(*int32)(unsafe.Add(a, uint32(qP)+72))
	if kH == 0 {
		goto cY
	}
	qQ = m.T0[kH].(func(*base.Module, int32, int32) int32)(m, l0, kG)
	a = m.M
	W = qQ
cZ:
	kI = 157
	if W != 0 {
		goto c0
	}
	Y = 0
	bA = kI
n:
	bB = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = av
	if Y == av {
		goto ac
	}
	kW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kW {
		goto ac
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kX
	if kX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ac:
	kY = *(*int32)(unsafe.Add(a, uint32(bB)+92))
	G = *(*int32)(unsafe.Add(a, uint32(kY)))
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(kY))) = q4
	if G == 0 {
		goto c1
	}
	q5 = m.G5
	if G != q5 {
		goto c2
	}
c1:
	kZ = 0
	if G == kZ {
		goto ad
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < k0 {
		goto ad
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = k1
	if k1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ad:
	k4 = 0
	aW = k4
	aX = k4
	d2 = kZ
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW
	Fn3791(m, bB, b+52, b+48, b+44)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k5 {
		goto a9
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = k6
	if k6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a9:
	k7 = *(*int32)(unsafe.Add(a, uint32(bB)+92))
	cH = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = d2
	if cH == 0 {
		goto ae
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k8 {
		goto ae
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = k9
	if k9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
ae:
	if aX == 0 {
		goto af
	}
	la = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < la {
		goto af
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lb
	if lb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
af:
	if aW == 0 {
		goto ag
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lc {
		goto ag
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ld
	if ld != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ag:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cJ == 0 {
		goto ba
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(cJ)+20))
	if q6 == aY {
		goto ba
	}
	q7 = m.Env.PyException_SetTraceback(m, cJ, aY)
	a = m.M
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(bB)+88))
	*(*int32)(unsafe.Add(a, uint32(bB)+88)) = cJ
	if cK == 0 {
		goto ah
	}
	le = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < le {
		goto ah
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lf
	if lf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ah:
	if cI == 0 {
		goto ai
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lg {
		goto ai
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lh
	if lh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ai:
	if aY == 0 {
		goto aj
	}
	li = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < li {
		goto aj
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lj
	if lj != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aj:
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aZ
	Z = bA
m:
	lk = *(*int32)(unsafe.Add(a, uint32(a5)+92))
	cL = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = ai
	if cL == 0 {
		goto ak
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ll {
		goto ak
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lm
	if lm != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
ak:
	if o == 0 {
		goto al
	}
	ln = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ln {
		goto al
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lo
	if lo != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
al:
	if p == 0 {
		ab = Z
		ac = k
		goto d
	}
	lp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lp {
		ab = Z
		ac = k
		goto d
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lq
	if lq != 0 {
		ab = Z
		ac = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	ab = Z
	ac = k
	goto d
a:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cD == 0 {
		A = d
		goto f
	}
	kp = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kp {
		A = d
		goto f
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = kq
	if kq != 0 {
		A = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	A = d
	goto f
am:
	d = 125
	goto a
cE:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto bb
	}
	m9 = m.G22
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = m.Env.PyErr_GivenExceptionMatches(m, eA, na)
	a = m.M
	if nb != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	goto am
bb:
	c5 = Fn3802(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c5
	if c5 == 0 {
		goto am
	}
	C = c5
	goto cG
c4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
cH:
	eB = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if 0 <= eB {
		eC = eB
		goto cI
	}
	goto am
i:
	gj = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[23])))
	di = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[26])))
	n7 = *(*int32)(unsafe.Add(a, uint32(di)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, n6, di, n7)
	a = m.M
	if bd == 0 {
		goto c5
	}
	gk = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gk {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gk + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bd
	D = bd
c7:
	ob = m.G18
	if D == ob {
		goto bc
	}
	oc = m.G17
	if D == oc {
		goto bc
	}
	od = m.G5
	if D != od {
		goto c8
	}
bc:
	oe = m.G18
	gn = base.B2i32(D == oe)
c9:
	gp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gp {
		goto bd
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gq
	if gq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bd:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gr
	if gn == gr {
		goto j
	}
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	dk = of
da:
	ao = *(*int32)(unsafe.Add(a, uint32(dk)))
	if ao == 0 {
		goto db
	}
	og = m.G5
	if ao != og {
		goto dc
	}
db:
	gs = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	if gs != 0 {
		dk = gs
		goto da
	}
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dl
	gv = dl
dd:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gv
	gx = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[23])))
	dn = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[26])))
	oj = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, oi, dn, oj)
	a = m.M
	if be == gw {
		goto de
	}
	gy = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gy {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gy + 1
df:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	O = be
dg:
	on = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oo = m.G12
	if on == oo {
		goto dh
	}
	gE = -2147483646
	gF = aA
	bf = O
	aI = 0
di:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	bg = Fn3820(m, bf, gF, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bg
	if aI == 0 {
		goto an
	}
	gG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gG {
		goto an
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gH
	if gH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gI {
		goto be
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gJ
	if gJ != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
be:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gK
	if bg == gK {
		goto dj
	}
	gL = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gL {
		goto bf
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gM
	if gM != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	op = m.G5
	gN = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < gN {
		goto dk
	}
	oq = m.G5
	*(*int32)(unsafe.Add(a, uint32(oq))) = gN + 1
dk:
	gO = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	b2 = *(*int32)(unsafe.Add(a, uint32(gO)))
	or = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gO))) = or
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if b2 == 0 {
		goto ao
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gP {
		goto ao
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gQ
	if gQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ao:
	if b4 == 0 {
		goto ap
	}
	gR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gR {
		goto ap
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gS
	if gS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
ap:
	if b3 == 0 {
		goto b
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gT {
		goto b
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = gU
	if gU == 0 {
		cz = b3
		goto S
	}
	goto b
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	eH = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eH {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eH + 1
dl:
	c8 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c8
	eI = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eI {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eI + 1
dm:
	ni = m.Env.PyException_GetTraceback(m, aj)
	a = m.M
	aC = ni
	goto cM
k:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fb
	bO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bO == fb {
		goto aq
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fc {
		goto aq
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fd
	if fd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aq:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(aB)+88))
	nt = m.G42
	bP = 127
	if ff == fe {
		N = bP
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	L = *(*int32)(unsafe.Add(a, uint32(nt)))
	if ak == L {
		goto ar
	}
	nu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(nu)+84))
	if fg&67108864 == 0 {
		goto dn
	}
	nv = Fn3796(m, ak, L)
	a = m.M
	de = nv
bg:
	if de == 0 {
		N = bP
		goto o
	}
ar:
	fl = m.G1
	Fn3790(m, fl+53108, 127, fl+1905)
	a = m.M
	Fn3791(m, aB, b+60, b+40, b+56)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	fm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fm {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = fm + 1
do:
	nD = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[27])))
	nE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(nE)+72))
	if fo == 0 {
		goto dp
	}
	nF = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, h, fn)
	a = m.M
	c = nF
dq:
	u = 130
	if c != 0 {
		goto dr
	}
	fP = 0
	fQ = u
ds:
	v = fP
	w = fQ
	x = 0
c:
	bR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aF
	Fn3777(m, x)
	a = m.M
	Fn3777(m, v)
	a = m.M
	Fn3893(m, bR, b+24, b+20, b+16)
	a = m.M
	Fn3791(m, bR, b+36, b+32, b+28)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fR {
		goto bh
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fS
	if fS != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bh:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3792(m, bR, nY, nZ, n0)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3818(m, bR, n1, n2, n3)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aG
	N = w
o:
	fT = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(fT)))
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(fT))) = n4
	bT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bS == 0 {
		goto as
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fU {
		goto as
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fV
	if fV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
as:
	if bU == 0 {
		goto at
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fW {
		goto at
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = fX
	if fX != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
at:
	if bT == 0 {
		d = N
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fY {
		d = N
		goto a
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fZ
	if fZ != 0 {
		d = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	d = N
	goto a
cS:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e8
	bN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bN == e8 {
		goto k
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < e9 {
		goto k
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fa
	if fa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
	goto k
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto k
cN:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto dt
	}
	nl = m.G22
	nm = *(*int32)(unsafe.Add(a, uint32(nl)))
	nn = m.Env.PyErr_GivenExceptionMatches(m, eM, nm)
	a = m.M
	if nn == 0 {
		goto bi
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	da = Fn3802(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = da
	if da == 0 {
		goto bi
	}
	K = da
	goto cP
cQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eN {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eN + 1
du:
	eO = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eO {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = eO + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bK
	eP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eP {
		goto bj
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eQ
	if eQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bj:
	eR = b + 4
	a8 = bK
	aD = bJ
	eS = 3
	goto cR
p:
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto bk
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bk:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bV == 0 {
		goto au
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f4 {
		goto au
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = f5
	if f5 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f6 {
		goto bl
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f7
	if f7 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bl:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f8
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bW == f8 {
		goto av
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < f9 {
		goto av
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ga
	if ga != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
av:
	gb = *(*int32)(unsafe.Add(a, uint32(aB)+92))
	bX = *(*int32)(unsafe.Add(a, uint32(gb)))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(gb))) = n5
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gc
	bY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bX == gc {
		goto aw
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gd {
		goto aw
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ge
	if ge != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aw:
	if bZ == 0 {
		goto ax
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gf {
		goto ax
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gg
	if gg != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ax:
	if bY == 0 {
		goto i
	}
	gh = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gh {
		goto i
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gi
	if gi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	goto i
ay:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f0 {
		goto p
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f1
	if f1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto p
dn:
	nw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+84))
	if -1 < nx {
		goto q
	}
	if -1 < fg {
		goto q
	}
	ny = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	if ny&1073741824 == 0 {
		goto q
	}
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if nz&64 == 0 {
		goto q
	}
	db = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if db == 0 {
		goto dw
	}
	fh = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if fh < 1 {
		N = bP
		goto o
	}
	fi = fh
	dc = db + 16
dx:
	nA = *(*int32)(unsafe.Add(a, uint32(dc)))
	if nA == L {
		goto ar
	}
	fj = fi + -1
	if fj == 0 {
		N = bP
		goto o
	}
	fi = fj
	dc = dc + 4
	goto dx
q:
	nC = m.Env.PyErr_GivenExceptionMatches(m, ak, L)
	a = m.M
	de = nC
	goto bg
dw:
	dd = ak
dy:
	if dd == 0 {
		goto dz
	}
	fk = *(*int32)(unsafe.Add(a, uint32(dd)+128))
	if fk != L {
		dd = fk
		goto dy
	}
	goto ar
dz:
	nB = m.G24
	de = base.B2i32(L == nB)
	goto bg
dp:
	nG = m.Env.PyObject_GetAttr(m, h, fn)
	a = m.M
	c = nG
	goto dq
dr:
	fp = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[23])))
	df = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[28])))
	nI = *(*int32)(unsafe.Add(a, uint32(df)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, nH, df, nI)
	a = m.M
	if ba == 0 {
		goto dA
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fq {
		al = ba
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fq + 1
	al = ba
bm:
	ft = Fn3892(m, c, al)
	a = m.M
	if ft < 0 {
		v = al
		w = u
		x = c
		goto c
	}
	fu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fu {
		goto bn
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fv
	if fv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bn:
	if ft == 0 {
		goto ay
	}
	fw = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[23])))
	dg = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[29])))
	nN = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, nM, dg, nN)
	a = m.M
	if bb == 0 {
		goto dB
	}
	fx = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fx {
		am = bb
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fx + 1
	am = bb
bo:
	fA = Fn3892(m, c, am)
	a = m.M
	if fA < 0 {
		v = am
		w = u
		x = c
		goto c
	}
	fB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fB {
		goto bp
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fC
	if fC != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bp:
	if fA == 0 {
		goto ay
	}
	fD = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[23])))
	dh = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[30])))
	nS = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	bc = m.Env.X_PyDict_GetItem_KnownHash(m, nR, dh, nS)
	a = m.M
	if bc == 0 {
		goto dC
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fE {
		an = bc
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fE + 1
	an = bc
bq:
	fH = Fn3892(m, c, an)
	a = m.M
	if fH < 0 {
		v = an
		w = u
		x = c
		goto c
	}
	fI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fI {
		goto br
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fJ
	if fJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
br:
	if fH == 0 {
		goto ay
	}
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[31])))
	aE = Fn3794(m, nX)
	a = m.M
	if aE != 0 {
		goto dD
	}
	v = 0
	w = u
	x = c
	goto c
dA:
	fr = m.Env.PyErr_Occurred(m)
	a = m.M
	if fr == 0 {
		goto bs
	}
	nJ = m.G22
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_GivenExceptionMatches(m, fr, nK)
	a = m.M
	if nL != 0 {
		goto dE
	}
	v = 0
	w = u
	x = c
	goto c
bs:
	fs = Fn3802(m, df)
	a = m.M
	if fs != 0 {
		al = fs
		goto bm
	}
	v = 0
	w = u
	x = c
	goto c
dE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
dB:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto bt
	}
	nO = m.G22
	nP = *(*int32)(unsafe.Add(a, uint32(nO)))
	nQ = m.Env.PyErr_GivenExceptionMatches(m, fy, nP)
	a = m.M
	if nQ != 0 {
		goto dF
	}
	v = 0
	w = u
	x = c
	goto c
bt:
	fz = Fn3802(m, dg)
	a = m.M
	if fz != 0 {
		am = fz
		goto bo
	}
	v = 0
	w = u
	x = c
	goto c
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
dC:
	fF = m.Env.PyErr_Occurred(m)
	a = m.M
	if fF == 0 {
		goto bu
	}
	nT = m.G22
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_GivenExceptionMatches(m, fF, nU)
	a = m.M
	if nV != 0 {
		goto dG
	}
	v = 0
	w = u
	x = c
	goto c
bu:
	fG = Fn3802(m, dh)
	a = m.M
	if fG != 0 {
		an = fG
		goto bq
	}
	v = 0
	w = u
	x = c
	goto c
dG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dD:
	fK = Fn3892(m, c, aE)
	a = m.M
	if fK < 0 {
		v = aE
		w = u
		x = c
		goto c
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fL {
		goto bv
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fM
	if fM != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bv:
	fN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fN {
		goto bw
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fO
	if fO != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bw:
	if fK == 0 {
		goto p
	}
	bQ = 0
	Fn3828(m, h, bQ, bQ, bQ)
	a = m.M
	fP = bQ
	fQ = 131
	goto ds
c5:
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto bx
	}
	n8 = m.G22
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_GivenExceptionMatches(m, gl, n9)
	a = m.M
	if oa != 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	d = 134
	goto a
bx:
	dj = Fn3802(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dj
	if dj != 0 {
		D = dj
		goto c7
	}
	d = 134
	goto a
dH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
c8:
	gm = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if 0 <= gm {
		gn = gm
		goto c9
	}
	d = 134
	goto a
j:
	hT = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[23])))
	dw = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[32])))
	oZ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, oY, dw, oZ)
	a = m.M
	if bn == 0 {
		goto dI
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hU {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = hU + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bn
	E = bn
dK:
	o3 = m.G18
	if E == o3 {
		goto by
	}
	o4 = m.G17
	if E == o4 {
		goto by
	}
	o5 = m.G5
	if E != o5 {
		goto dL
	}
by:
	o6 = m.G18
	hX = base.B2i32(E == o6)
dM:
	hY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hY {
		goto bz
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hZ
	if hZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bz:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h0
	if hX == h0 {
		goto bA
	}
	aL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	dy = o7
dN:
	as = *(*int32)(unsafe.Add(a, uint32(dy)))
	if as == 0 {
		goto dO
	}
	o8 = m.G5
	if as != o8 {
		goto dP
	}
dO:
	h1 = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if h1 != 0 {
		dy = h1
		goto dN
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dz
	h4 = dz
dQ:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h4
	h6 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[23])))
	dB = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[32])))
	pb = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, pa, dB, pb)
	a = m.M
	if bo == h5 {
		goto dR
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < h7 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = h7 + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bo
	R = bo
dT:
	pf = *(*int32)(unsafe.Add(a, uint32(R)+4))
	pg = m.G12
	if pf == pg {
		goto dU
	}
	id = -2147483646
	ie = aA
	bp = R
	aM = 0
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	bq = Fn3820(m, bp, ie, id)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	if aM == 0 {
		goto az
	}
	ig = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ig {
		goto az
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ih
	if ih != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ii {
		goto bB
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ij
	if ij != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bB:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ik
	if bq == ik {
		goto dW
	}
	il = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < il {
		goto bC
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = im
	if im != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ph = m.G5
	in = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < in {
		goto dX
	}
	pi = m.G5
	*(*int32)(unsafe.Add(a, uint32(pi))) = in + 1
dX:
	io = *(*int32)(unsafe.Add(a, uint32(aL)+92))
	ck = *(*int32)(unsafe.Add(a, uint32(io)))
	pj = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(io))) = pj
	cl = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ck == 0 {
		goto aA
	}
	ip = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ip {
		goto aA
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iq
	if iq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aA:
	if cm == 0 {
		goto aB
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ir {
		goto aB
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = is
	if is != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aB:
	if cl == 0 {
		goto b
	}
	it = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < it {
		goto b
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iu
	if iu == 0 {
		cz = cl
		goto S
	}
	goto b
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao
	gt = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gt {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gt + 1
dY:
	dm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dm
	gu = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gu {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = gu + 1
dZ:
	oh = m.Env.PyException_GetTraceback(m, ao)
	a = m.M
	gv = oh
	goto dd
g:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dp
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b6 == dp {
		goto aC
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gX {
		goto aC
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gY
	if gY != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aC:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(aH)+88))
	os = m.G42
	b7 = 136
	if g0 == gZ {
		Q = b7
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(os)))
	if ap == P {
		goto aD
	}
	ot = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(ot)+84))
	if g1&67108864 == 0 {
		goto d0
	}
	ou = Fn3796(m, ap, P)
	a = m.M
	dt = ou
bD:
	if dt == 0 {
		Q = b7
		goto r
	}
aD:
	g6 = m.G1
	Fn3790(m, g6+53108, 136, g6+1905)
	a = m.M
	Fn3791(m, aH, b+56, b+60, b+40)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g7 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g7 + 1
d1:
	oC = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[27])))
	oD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if g9 == 0 {
		goto d2
	}
	oE = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, i, g8)
	a = m.M
	q = oE
d3:
	b8 = 139
	if q != 0 {
		goto d4
	}
	ha = 0
	bk = ha
	bl = ha
	bm = b8
s:
	b9 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aJ
	Fn3777(m, bk)
	a = m.M
	Fn3777(m, bl)
	a = m.M
	Fn3893(m, b9, b+28, b+32, b+36)
	a = m.M
	Fn3791(m, b9, b+16, b+20, b+24)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ht {
		goto bE
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hu
	if hu != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bE:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+28))
	oR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3792(m, b9, oQ, oR, oS)
	a = m.M
	oT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3818(m, b9, oT, oU, oV)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK
	Q = bm
r:
	hv = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(hv)))
	oW = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(hv))) = oW
	cb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ca == 0 {
		goto aE
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hw {
		goto aE
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = hx
	if hx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
aE:
	if cc == 0 {
		goto aF
	}
	hy = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hy {
		goto aF
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hz
	if hz != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aF:
	if cb == 0 {
		d = Q
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hA {
		d = Q
		goto a
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = hB
	if hB != 0 {
		d = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	d = Q
	goto a
de:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto d5
	}
	ok = m.G22
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_GivenExceptionMatches(m, gz, ol)
	a = m.M
	if om == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	do = Fn3802(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = do
	if do == 0 {
		goto g
	}
	O = do
	goto dg
dh:
	b0 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gA {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gA + 1
d6:
	gB = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gB {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = gB + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	gC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gC {
		goto bF
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gD
	if gD != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bF:
	gE = 3
	gF = b + 4
	bf = b1
	aI = b0
	goto di
dj:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b5 == 0 {
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gV {
		goto g
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = gW
	if gW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto g
t:
	hC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hC {
		goto bG
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hD
	if hD != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bG:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cd == 0 {
		goto aG
	}
	hE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hE {
		goto aG
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hF
	if hF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hG {
		goto bH
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hH
	if hH != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bH:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hI
	ce = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ce == hI {
		goto aH
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hJ {
		goto aH
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hK
	if hK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aH:
	hL = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	cf = *(*int32)(unsafe.Add(a, uint32(hL)))
	oX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(hL))) = oX
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hM
	cg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cf == hM {
		goto aI
	}
	hN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hN {
		goto aI
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hO
	if hO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aI:
	if ch == 0 {
		goto aJ
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hP {
		goto aJ
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hQ
	if hQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aJ:
	if cg == 0 {
		goto j
	}
	hR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < hR {
		goto j
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = hS
	if hS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	goto j
d0:
	ov = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+84))
	if -1 < ow {
		goto u
	}
	if -1 < g1 {
		goto u
	}
	ox = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if ox&1073741824 == 0 {
		goto u
	}
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if oy&64 == 0 {
		goto u
	}
	dq = *(*int32)(unsafe.Add(a, uint32(ap)+172))
	if dq == 0 {
		goto d8
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	if g2 < 1 {
		Q = b7
		goto r
	}
	g3 = g2
	dr = dq + 16
d9:
	oz = *(*int32)(unsafe.Add(a, uint32(dr)))
	if oz == P {
		goto aD
	}
	g4 = g3 + -1
	if g4 == 0 {
		Q = b7
		goto r
	}
	g3 = g4
	dr = dr + 4
	goto d9
u:
	oB = m.Env.PyErr_GivenExceptionMatches(m, ap, P)
	a = m.M
	dt = oB
	goto bD
d8:
	ds = ap
ea:
	if ds == 0 {
		goto eb
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ds)+128))
	if g5 != P {
		ds = g5
		goto ea
	}
	goto aD
eb:
	oA = m.G24
	dt = base.B2i32(P == oA)
	goto bD
d2:
	oF = m.Env.PyObject_GetAttr(m, i, g8)
	a = m.M
	q = oF
	goto d3
d4:
	hb = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[23])))
	du = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[33])))
	oH = *(*int32)(unsafe.Add(a, uint32(du)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, oG, du, oH)
	a = m.M
	if bh == 0 {
		goto ec
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hc {
		aq = bh
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hc + 1
	aq = bh
bI:
	hf = Fn3892(m, q, aq)
	a = m.M
	if hf < 0 {
		bk = q
		bl = aq
		bm = b8
		goto s
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hg {
		goto bJ
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hh
	if hh != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bJ:
	if hf == 0 {
		goto ed
	}
	hi = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[23])))
	dv = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[34])))
	oM = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, oL, dv, oM)
	a = m.M
	if bi == 0 {
		goto ee
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hj {
		ar = bi
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hj + 1
	ar = bi
bK:
	ho = Fn3892(m, q, ar)
	a = m.M
	if ho < 0 {
		bk = q
		bl = ar
		bm = b8
		goto s
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hp {
		goto bL
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hq
	if hq != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bL:
	hr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hr {
		goto bM
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hs
	if hs != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bM:
	if ho == 0 {
		goto t
	}
	bj = 0
	Fn3828(m, i, bj, bj, bj)
	a = m.M
	bk = bj
	bl = bj
	bm = 140
	goto s
v:
	bk = q
	bl = 0
	bm = b8
	goto s
ec:
	hd = m.Env.PyErr_Occurred(m)
	a = m.M
	if hd == 0 {
		goto ef
	}
	oI = m.G22
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_GivenExceptionMatches(m, hd, oJ)
	a = m.M
	if oK == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	he = Fn3802(m, du)
	a = m.M
	if he == 0 {
		goto v
	}
	aq = he
	goto bI
ed:
	hm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hm {
		goto t
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hn
	if hn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto t
ee:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto eg
	}
	oN = m.G22
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_GivenExceptionMatches(m, hk, oO)
	a = m.M
	if oP == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	hl = Fn3802(m, dv)
	a = m.M
	if hl != 0 {
		ar = hl
		goto bK
	}
	goto v
dI:
	hV = m.Env.PyErr_Occurred(m)
	a = m.M
	if hV == 0 {
		goto bN
	}
	o0 = m.G22
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = m.Env.PyErr_GivenExceptionMatches(m, hV, o1)
	a = m.M
	if o2 != 0 {
		goto eh
	}
	A = 141
	goto f
bN:
	dx = Fn3802(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dx
	if dx != 0 {
		E = dx
		goto dK
	}
	A = 141
	goto f
eh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bN
dL:
	hW = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if 0 <= hW {
		hX = hW
		goto dM
	}
	d = 141
	goto a
bA:
	i4 = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[23])))
	dK = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[35])))
	pQ = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, pP, dK, pQ)
	a = m.M
	if bw == 0 {
		goto ei
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < i5 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = i5 + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bw
	F = bw
ek:
	pU = m.G18
	if F == pU {
		goto bO
	}
	pV = m.G17
	if F == pV {
		goto bO
	}
	pW = m.G5
	if F != pW {
		goto el
	}
bO:
	pX = m.G18
	i8 = base.B2i32(F == pX)
em:
	i9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i9 {
		goto bP
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ja
	if ja != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bP:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jb
	if i8 == jb {
		goto bQ
	}
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pY = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	dM = pY
en:
	at = *(*int32)(unsafe.Add(a, uint32(dM)))
	if at == 0 {
		goto eo
	}
	pZ = m.G5
	if at != pZ {
		goto ep
	}
eo:
	jc = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if jc != 0 {
		dM = jc
		goto en
	}
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dN
	jf = dN
eq:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jg
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jf
	jh = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[23])))
	dP = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[35])))
	p2 = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, p1, dP, p2)
	a = m.M
	if bx == jg {
		goto er
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ji {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ji + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bx
	T = bx
et:
	p6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p7 = m.G12
	if p6 == p7 {
		goto eu
	}
	jo = -2147483646
	jp = aA
	by = T
	aS = 0
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	bz = Fn3820(m, by, jp, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	if aS == 0 {
		goto aK
	}
	jq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jq {
		goto aK
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jr
	if jr != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	js = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < js {
		goto bR
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jt
	if jt != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if bz != 0 {
		goto ew
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	jF = p8
	jG = p9
ex:
	cw = 0
	Fn3777(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cw
	Fn3777(m, jG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cw
	Fn3777(m, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cw
	qd = m.G42
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = Fn3789(m, aR, qe)
	a = m.M
	if qf != 0 {
		goto ey
	}
	jU = 150
ez:
	qs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qt = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3792(m, aR, qs, qt, qu)
	a = m.M
	d = jU
	goto a
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	h2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h2 {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = h2 + 1
eA:
	dA = *(*int32)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dA
	h3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < h3 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = h3 + 1
eB:
	o9 = m.Env.PyException_GetTraceback(m, as)
	a = m.M
	h4 = o9
	goto dQ
h:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ix
	co = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if co == ix {
		goto aL
	}
	iy = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iy {
		goto aL
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iz
	if iz != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aL:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	iA = *(*int32)(unsafe.Add(a, uint32(aL)+88))
	pk = m.G42
	iB = 143
	if iA == dD {
		dJ = iB
		goto bS
	}
	S = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	z = *(*int32)(unsafe.Add(a, uint32(pk)))
	if S == z {
		goto eC
	}
	pl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(pl)+84))
	if iC&67108864 == 0 {
		goto eD
	}
	pm = Fn3796(m, S, z)
	a = m.M
	dI = pm
bT:
	if dI == 0 {
		dJ = iB
		goto bS
	}
eC:
	iJ = m.G1
	Fn3790(m, iJ+53108, 143, iJ+1905)
	a = m.M
	Fn3791(m, aL, b+40, b+56, b+60)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	iK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iK {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iK + 1
eE:
	pt = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[27])))
	pu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if iM == 0 {
		goto eF
	}
	pv = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, r, iL)
	a = m.M
	l = pv
eG:
	bs = 146
	if l != 0 {
		goto eH
	}
	iV = 0
	iW = bs
eI:
	bt = iV
	bu = 0
	bv = iW
w:
	cq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aP
	Fn3777(m, bu)
	a = m.M
	Fn3777(m, bt)
	a = m.M
	Fn3893(m, cq, b+24, b+20, b+16)
	a = m.M
	Fn3791(m, cq, b+36, b+32, b+28)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iX {
		goto bU
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iY
	if iY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bU:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	pC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	pD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3792(m, cq, pB, pC, pD)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	pF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	pG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3818(m, cq, pE, pF, pG)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aQ
	dJ = bv
bS:
	pH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3792(m, aL, pH, pI, pJ)
	a = m.M
	d = dJ
	goto a
dR:
	h8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h8 == 0 {
		goto eJ
	}
	pc = m.G22
	pd = *(*int32)(unsafe.Add(a, uint32(pc)))
	pe = m.Env.PyErr_GivenExceptionMatches(m, h8, pd)
	a = m.M
	if pe == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eJ:
	dC = Fn3802(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dC
	if dC == 0 {
		goto h
	}
	R = dC
	goto dT
dU:
	ci = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < h9 {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = h9 + 1
eK:
	ia = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ia {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ia + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	ib = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ib {
		goto bV
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ic
	if ic != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bV:
	id = 3
	ie = b + 4
	bp = cj
	aM = ci
	goto dV
dW:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cn == 0 {
		goto h
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iv {
		goto h
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iw
	if iw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto h
x:
	i1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < i1 {
		goto bW
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i2
	if i2 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bW:
	pK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3777(m, pK)
	a = m.M
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i3
	Fn3777(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i3
	pL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3777(m, pL)
	a = m.M
	pM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	pO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3792(m, aL, pM, pN, pO)
	a = m.M
	goto bA
eM:
	iZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iZ {
		goto x
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i0
	if i0 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto x
eD:
	pn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	po = *(*int32)(unsafe.Add(a, uint32(pn)+84))
	if -1 < po {
		goto y
	}
	if -1 < iC {
		goto y
	}
	pp = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if pp&1073741824 == 0 {
		goto y
	}
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if pq&64 == 0 {
		goto y
	}
	iD = 1
	if S == z {
		br = iD
		goto l
	}
	dE = *(*int32)(unsafe.Add(a, uint32(S)+172))
	if dE == 0 {
		goto eN
	}
	iE = *(*int32)(unsafe.Add(a, uint32(dE)+8))
	if 1 <= iE {
		goto eO
	}
	iI = 0
eP:
	dI = iI
	goto bT
y:
	ps = m.Env.PyErr_GivenExceptionMatches(m, S, z)
	a = m.M
	dI = ps
	goto bT
l:
	iI = br
	goto eP
eN:
	dH = S
eQ:
	if dH == 0 {
		goto eR
	}
	iH = *(*int32)(unsafe.Add(a, uint32(dH)+128))
	if iH != z {
		dH = iH
		goto eQ
	}
	br = iD
	goto l
eO:
	dF = dE + 16
	dG = iE + -1
eS:
	iF = *(*int32)(unsafe.Add(a, uint32(dF)))
	iG = base.B2i32(iF == z)
	if iF == z {
		br = iG
		goto l
	}
	if dG != 0 {
		dF = dF + 4
		dG = dG + -1
		goto eS
	}
	br = iG
	goto l
eR:
	pr = m.G24
	br = base.B2i32(z == pr)
	goto l
eF:
	pw = m.Env.PyObject_GetAttr(m, r, iL)
	a = m.M
	l = pw
	goto eG
eH:
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[30])))
	aN = Fn3794(m, py)
	a = m.M
	if aN == 0 {
		bt = 0
		bu = l
		bv = bs
		goto w
	}
	iN = Fn3892(m, l, aN)
	a = m.M
	if iN < 0 {
		bt = aN
		bu = l
		bv = bs
		goto w
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iO {
		goto bX
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iP
	if iP != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bX:
	if iN == 0 {
		goto eM
	}
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[31])))
	aO = Fn3794(m, pA)
	a = m.M
	if aO == 0 {
		bt = 0
		bu = l
		bv = bs
		goto w
	}
	iQ = Fn3892(m, l, aO)
	a = m.M
	if iQ < 0 {
		bt = aO
		bu = l
		bv = bs
		goto w
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iR {
		goto bY
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iS
	if iS != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bY:
	iT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iT {
		goto bZ
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iU
	if iU != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bZ:
	if iQ == 0 {
		goto x
	}
	cp = 0
	Fn3828(m, r, cp, cp, cp)
	a = m.M
	iV = cp
	iW = 147
	goto eI
ei:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto b0
	}
	pR = m.G22
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_GivenExceptionMatches(m, i6, pS)
	a = m.M
	if pT != 0 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	d = 148
	goto a
b0:
	dL = Fn3802(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dL
	if dL != 0 {
		F = dL
		goto ek
	}
	d = 148
	goto a
eT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
el:
	i7 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= i7 {
		i8 = i7
		goto em
	}
	d = 148
	goto a
bQ:
	if o == 0 {
		goto aM
	}
	jX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jX {
		goto aM
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jY
	if jY != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	if ai == 0 {
		goto aN
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jZ {
		goto aN
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = j0
	if j0 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aN:
	if p == 0 {
		goto aO
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < j1 {
		goto aO
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = j2
	if j2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	if f == 0 {
		goto aP
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j3 {
		goto aP
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = j4
	if j4 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aP:
	if J == 0 {
		goto aQ
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j5 {
		goto aQ
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j6
	if j6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aQ:
	if g == 0 {
		H = k
		goto e
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j7 {
		H = k
		goto e
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = j8
	if j8 != 0 {
		H = k
		goto e
	}
	lO = k
	goto a0
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	jd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jd {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = jd + 1
eU:
	dO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dO
	je = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < je {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = je + 1
eV:
	p0 = m.Env.PyException_GetTraceback(m, at)
	a = m.M
	jf = p0
	goto eq
b1:
	jE = 0
	jF = jE
	jG = jE
	goto ex
er:
	jj = m.Env.PyErr_Occurred(m)
	a = m.M
	if jj == 0 {
		goto eW
	}
	p3 = m.G22
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = m.Env.PyErr_GivenExceptionMatches(m, jj, p4)
	a = m.M
	if p5 == 0 {
		goto b1
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eW:
	dQ = Fn3802(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dQ
	if dQ == 0 {
		goto b1
	}
	T = dQ
	goto et
eu:
	cr = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(T)+8))
	jk = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jk {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jk + 1
eX:
	jl = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jl {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = jl + 1
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cs
	jm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jm {
		goto b2
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jn
	if jn != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b2:
	jo = 3
	jp = b + 4
	by = cs
	aS = cr
	goto ev
ew:
	ju = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ju {
		goto b3
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = jv
	if jv != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	qa = m.G5
	jw = *(*int32)(unsafe.Add(a, uint32(qa)))
	if 1073741823 < jw {
		goto eZ
	}
	qb = m.G5
	*(*int32)(unsafe.Add(a, uint32(qb))) = jw + 1
eZ:
	jx = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	ct = *(*int32)(unsafe.Add(a, uint32(jx)))
	qc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(jx))) = qc
	cu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ct == 0 {
		goto aR
	}
	jy = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jy {
		goto aR
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jz
	if jz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aR:
	if cv == 0 {
		goto aS
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jA {
		goto aS
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jB
	if jB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aS:
	if cu == 0 {
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jC {
		goto b
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jD
	if jD == 0 {
		cz = cu
		goto S
	}
	goto b
e0:
	jV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jV {
		goto b4
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jW
	if jW != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b4:
	qv = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3777(m, qv)
	a = m.M
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dV
	Fn3777(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dV
	qw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3777(m, qw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dV
	qx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	qy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3792(m, aR, qx, qy, qz)
	a = m.M
	goto bQ
ey:
	jH = m.G1
	Fn3790(m, jH+53108, 150, jH+1905)
	a = m.M
	Fn3791(m, aR, b+60, b+40, b+56)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jI {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = jI + 1
e1:
	qg = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[27])))
	qh = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(qh)+72))
	if jK == 0 {
		goto e2
	}
	qi = m.T0[jK].(func(*base.Module, int32, int32) int32)(m, s, jJ)
	a = m.M
	U = qi
e3:
	dR = 153
	if U != 0 {
		goto e4
	}
	jQ = 0
	jR = dR
e5:
	dS = 0
	dT = jQ
	dU = jR
b5:
	cy = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU
	Fn3777(m, dS)
	a = m.M
	Fn3777(m, dT)
	a = m.M
	Fn3893(m, cy, b+28, b+32, b+36)
	a = m.M
	Fn3791(m, cy, b+16, b+20, b+24)
	a = m.M
	jS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jS {
		goto b6
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jT
	if jT != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
b6:
	qm = *(*int32)(unsafe.Add(a, uint32(b)+28))
	qn = *(*int32)(unsafe.Add(a, uint32(b)+32))
	qo = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3792(m, cy, qm, qn, qo)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3818(m, cy, qp, qq, qr)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	jU = dU
	goto ez
e2:
	qj = m.Env.PyObject_GetAttr(m, s, jJ)
	a = m.M
	U = qj
	goto e3
e4:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[36])))
	aT = Fn3794(m, ql)
	a = m.M
	if aT == 0 {
		dS = U
		dT = 0
		dU = dR
		goto b5
	}
	jL = Fn3892(m, U, aT)
	a = m.M
	if jL < 0 {
		dS = U
		dT = aT
		dU = dR
		goto b5
	}
	jM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jM {
		goto b7
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jN
	if jN != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b7:
	jO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jO {
		goto b8
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jP
	if jP != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
b8:
	if jL == 0 {
		goto e0
	}
	cx = 0
	Fn3828(m, s, cx, cx, cx)
	a = m.M
	jQ = cx
	jR = 154
	goto e5
cW:
	qH = *(*int32)(unsafe.Add(a, uint32(au)+4))
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+84))
	if -1 < qI {
		goto z
	}
	if -1 < kz {
		goto z
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if qJ&1073741824 == 0 {
		goto z
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if qK&64 == 0 {
		goto z
	}
	dW = *(*int32)(unsafe.Add(a, uint32(au)+172))
	if dW == 0 {
		goto e6
	}
	kA = *(*int32)(unsafe.Add(a, uint32(dW)+8))
	if kA < 1 {
		Z = A
		goto m
	}
	kB = kA
	dX = dW + 16
e7:
	qL = *(*int32)(unsafe.Add(a, uint32(dX)))
	if qL == V {
		goto ab
	}
	kC = kB + -1
	if kC == 0 {
		Z = A
		goto m
	}
	kB = kC
	dX = dX + 4
	goto e7
z:
	qN = m.Env.PyErr_GivenExceptionMatches(m, au, V)
	a = m.M
	dZ = qN
	goto a8
e6:
	dY = au
e8:
	if dY == 0 {
		goto e9
	}
	kD = *(*int32)(unsafe.Add(a, uint32(dY)+128))
	if kD != V {
		dY = kD
		goto e8
	}
	goto ab
e9:
	qM = m.G24
	dZ = base.B2i32(V == qM)
	goto a8
cY:
	qR = m.Env.PyObject_GetAttr(m, l0, kG)
	a = m.M
	W = qR
	goto cZ
c0:
	qS = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[37])))
	qT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	kK = *(*int32)(unsafe.Add(a, uint32(qT)+76))
	if kK == 0 {
		goto fa
	}
	qU = m.T0[kK].(func(*base.Module, int32, int32, int32) int32)(m, y, kJ, W)
	a = m.M
	kL = qU
fb:
	if kL < 0 {
		Y = W
		bA = kI
		goto n
	}
	kM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kM {
		goto b9
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kN
	if kN != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b9:
	qW = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[25])))
	qX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if kP == 0 {
		goto fc
	}
	qY = m.T0[kP].(func(*base.Module, int32, int32) int32)(m, l1, kO)
	a = m.M
	X = qY
fd:
	kQ = 158
	if X != 0 {
		goto fe
	}
	Y = 0
	bA = kQ
	goto n
fa:
	qV = m.Env.PyObject_SetAttr(m, y, kJ, W)
	a = m.M
	kL = qV
	goto fb
fc:
	qZ = m.Env.PyObject_GetAttr(m, l1, kO)
	a = m.M
	X = qZ
	goto fd
fe:
	q0 = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[38])))
	q1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(q1)+76))
	if kS == 0 {
		goto ff
	}
	q2 = m.T0[kS].(func(*base.Module, int32, int32, int32) int32)(m, y, kR, X)
	a = m.M
	kT = q2
fg:
	if kT < 0 {
		Y = X
		bA = kQ
		goto n
	}
	kU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kU {
		goto ca
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kV
	if kV != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ca:
	cG = 0
	Fn3828(m, y, cG, cG, cG)
	a = m.M
	Y = cG
	bA = 159
	goto n
ff:
	q3 = m.Env.PyObject_SetAttr(m, y, kR, X)
	a = m.M
	kT = q3
	goto fg
c2:
	d0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k2 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < k2 {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = k2 + 1
fh:
	bC = *(*int32)(unsafe.Add(a, uint32(G)+20))
	if bC != 0 {
		goto fi
	}
	d1 = 0
cb:
	aW = d1
	aX = d0
	d2 = G
	goto c3
fi:
	k3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < k3 {
		d1 = bC
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = k3 + 1
	d1 = bC
	goto cb
cq:
	q9 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(q9)+84))
	if lr&67108864 == 0 {
		goto fj
	}
	ra = Fn3796(m, ax, aa)
	a = m.M
	d7 = ra
cc:
	if d7 == 0 {
		ab = bD
		ac = aw
		goto d
	}
cd:
	lw = *(*int32)(unsafe.Add(a, uint32(I)+88))
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = lx
	if lw == lx {
		goto B
	}
	cM = lw
	goto cr
fj:
	rb = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+84))
	if -1 < rc {
		goto A
	}
	if -1 < lr {
		goto A
	}
	rd = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	if rd&1073741824 == 0 {
		goto A
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+87)))
	if re&64 == 0 {
		goto A
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ax)+172))
	if d4 == 0 {
		goto fk
	}
	ls = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if ls < 1 {
		ab = bD
		ac = aw
		goto d
	}
	d5 = d4 + 16
	lt = ls
fl:
	rf = *(*int32)(unsafe.Add(a, uint32(d5)))
	if rf == aa {
		goto cd
	}
	lu = lt + -1
	if lu == 0 {
		ab = bD
		ac = aw
		goto d
	}
	d5 = d5 + 4
	lt = lu
	goto fl
A:
	rh = m.Env.PyErr_GivenExceptionMatches(m, ax, aa)
	a = m.M
	d7 = rh
	goto cc
fk:
	d6 = ax
fm:
	if d6 == 0 {
		goto fn
	}
	lv = *(*int32)(unsafe.Add(a, uint32(d6)+128))
	if lv != aa {
		d6 = lv
		goto fm
	}
	goto cd
fn:
	rg = m.G24
	d7 = base.B2i32(aa == rg)
	goto cc
cs:
	rm = m.Env.PyObject_GetAttr(m, l0, lP)
	a = m.M
	j = rm
	goto ct
cu:
	rn = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[39])))
	ro = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if lS == 0 {
		goto fo
	}
	rp = m.T0[lS].(func(*base.Module, int32, int32) int32)(m, l1, lR)
	a = m.M
	n = rp
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	if n != 0 {
		goto fq
	}
	mz = j
	mA = 163
	goto cv
fo:
	rq = m.Env.PyObject_GetAttr(m, l1, lR)
	a = m.M
	n = rq
	goto fp
fq:
	ad = 0
aT:
	lT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lT {
		goto fr
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = lT + 1
fr:
	rr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rs = m.G12
	if rr == rs {
		goto fs
	}
	ay = j
	cP = aA
	cQ = -2147483647
	ae = 0
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	rt = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ru
	e = Fn3820(m, ay, cP, cQ)
	a = m.M
	if ae == 0 {
		goto aV
	}
	lY = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lY {
		goto aV
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lZ
	if lZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aV:
	l2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < l2 {
		goto ce
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = l3
	if l3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ce:
	l4 = 164
	if e != 0 {
		goto ft
	}
	cU = 0
	ef = ad
	eg = l4
cf:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ml
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ml
	bI = cU
	ms = ef
	mt = j
	mu = eg
	mv = H
	mw = n
	goto a2
fu:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eh
	mo = m.G5
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	if 1073741823 < mp {
		mr = mo
		goto fv
	}
	mq = m.G5
	*(*int32)(unsafe.Add(a, uint32(mq))) = mp + 1
	mr = mq
fv:
	a0 = n
	ei = b
	a1 = e
	a2 = j
	a3 = B
	ej = mr
	a4 = H
	goto a1
fs:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < lU {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = lU + 1
fw:
	lV = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lV {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = lV + 1
fx:
	eb = 2
	ec = b + 4
	lW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lW {
		ay = bE
		cP = ec
		cQ = eb
		ae = bF
		goto aU
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lX
	if lX != 0 {
		ay = bE
		cP = ec
		cQ = eb
		ae = bF
		goto aU
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ay = bE
	cP = ec
	cQ = eb
	ae = bF
	goto aU
fy:
	mm = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mm {
		ad = e
		goto aT
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mn
	if mn != 0 {
		ad = e
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	ad = e
	goto aT
ft:
	l5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l5 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l5 + 1
fz:
	if ad == 0 {
		goto aW
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < l6 {
		goto aW
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = l7
	if l7 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aW:
	rv = m.G18
	if e == rv {
		goto cg
	}
	rw = m.G17
	if e == rw {
		goto cg
	}
	rx = m.G5
	if e != rx {
		goto fA
	}
cg:
	ry = m.G18
	l9 = base.B2i32(e == ry)
fB:
	ma = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ma {
		goto ch
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mb
	if mb != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ch:
	if l9 == 0 {
		goto fu
	}
	mc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mc {
		goto fC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = mc + 1
fC:
	rz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	rA = m.G12
	if rz == rA {
		goto fD
	}
	az = n
	cR = aA
	af = 0
	cS = -2147483647
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	cT = Fn3820(m, az, cR, cS)
	a = m.M
	if af == 0 {
		goto aY
	}
	mh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mh {
		goto aY
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mi
	if mi != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	mj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < mj {
		goto ci
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mk
	if mk != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ci:
	if cT != 0 {
		goto fy
	}
	cU = 0
	ef = e
	eg = 165
	goto cf
fA:
	l8 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= l8 {
		l9 = l8
		goto fB
	}
	cU = e
	ef = e
	eg = l4
	goto cf
fD:
	bG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(n)+12))
	md = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < md {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = md + 1
fE:
	me = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < me {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = me + 1
fF:
	ed = 2
	ee = b + 4
	mf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mf {
		az = bG
		cR = ee
		af = bH
		cS = ed
		goto aX
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mg
	if mg != 0 {
		az = bG
		cR = ee
		af = bH
		cS = ed
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	az = bG
	cR = ee
	af = bH
	cS = ed
	goto aX
}
func Fn4315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, nU, b, nV, nW, nX, nY, fl, fm, fn, nZ, fo, n0, fp, n1, n2 int32
	var E, fq, n3, n4, n5, n6, J, fr, fs, ft, fu, fv, fw, fx, n7, dF int32
	var n8, bF, fy, fz, n9, oa, ob, fA, dG, fB, fC, oc, dH, od, bG, fD int32
	var fE, oe, of, og, fF, dI, fG, dJ, fH, cu, oh, oi, K, oj, ok, e int32
	var ol, fI, om, fJ, on, oo, d, am, op, fK, oq, fL, or, os, f, av int32
	var fM, ot, ou, aV, ov, bH, dK, fN, dL, fO, fP, fQ, fR, bI, fS, dM int32
	var dN, dO, ow, ox, dP, fT, oy, fU, fV, oz, oA, bJ, fW, cv, fX, oB int32
	var fY, oC, fZ, oD, oE, aw, f0, dQ, dR, oF, oG, f1, f2, f3, oH, dS int32
	var f4, oI, oJ, f5, f6, oK, oL, f7, f8, f9, ga, cw, gb, gc, oM, gd int32
	var oN, ge, oO, gf, oP, oQ, c, dT, gg, gh, gi, oR, dU, oS, bK, gj int32
	var gk, oT, oU, oV, gl, dV, gm, gn, oW, oX, aW, bL, gp, gq, dW, dX int32
	var gr, gs, ax, cx, cy, cz, oY, cA, gt, gu, dY, gv, gw, gx, gy, dZ int32
	var cB, gz, gA, oZ, d0, gB, o0, o1, gC, gD, o2, o3, gE, gF, gG, gH int32
	var cC, o4, gI, Z, aa, ab, ac, d1, C, d2, cD, cE, gJ, k, l, L int32
	var o5, o6, gK, o7, d3, gL, d4, gM, gN, d5, cF, d6, gO, o8, o9, pa int32
	var gP, gQ, gR, d7, gS, gT, d8, pb, pc, aX, gU, gV, gW, gX, gY, gZ int32
	var bM, pd, pe, aY, g0, aZ, g1, g2, cG, a0, g3, g4, cH, pf, pg, w int32
	var g5, g6, g7, ph, g8, pi, g9, pj, pk, F, ha, pl, pm, pn, po, hb int32
	var hc, hd, he, pp, pq, bN, pr, ps, a1, a2, hf, hg, d9, ea, hh, hi int32
	var ay, cI, bO, cJ, bP, hj, hk, hl, hm, eb, hn, ho, hp, ec, pt, pu int32
	var bQ, hq, hr, ed, hs, ht, hu, hv, hw, hx, hy, hz, pv, pw, a3, ee int32
	var hA, ef, hB, hC, px, py, a4, bR, hD, hE, eg, eh, hF, hG, cK, az int32
	var cL, cM, pz, pA, ei, hH, hI, hJ, hK, hL, cN, hM, hN, hO, pB, pC int32
	var a5, ej, bS, pD, pE, a6, a7, hP, hQ, hR, hS, hT, a8, hU, hV, pF int32
	var pG, a9, bT, hW, hX, ek, el, hY, hZ, cO, bU, aA, cP, bV, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, em, ba, bb, ib, aB, bW, ic int32
	var id, i, ie, ig, ih, ii, pH, pI, bc, en, ij, ik, il, pJ, pK, pL int32
	var pM, pN, pO, pP, pQ, im, in, pR, aC, eo, io, ip, cQ, pS, ep, aD int32
	var pT, iq, eq, ir, er, is, pU, bd, ad, ae, it, pV, pW, be, bf, iu int32
	var iv, es, et, iw, ix, aE, an, cR, cS, bX, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, cT, iM, iN, eu, cU, iO, iP, iQ int32
	var iR, pX, cV, aF, ao, pY, iS, pZ, p0, p1, p2, p3, ev, iT, ew, iU int32
	var p4, iV, ex, iW, p5, p6, ey, iX, v, cW, iY, p7, ez, p8, bY, iZ int32
	var i0, p9, qa, qb, i1, aG, i2, cX, y, i3, i4, eA, qc, i5, i6, qd int32
	var qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, cY, qo, cZ, eB, i7, G int32
	var eC, qp, i8, qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, c0, af int32
	var i9, qB, qC, ja, qD, qE, jb, jc, jd, je, jf, bZ, jg, jh, ji, jj int32
	var qF, qG, c1, jk, jl, jm, jn, jo, jp, jq, c2, qH, bg, qI, c3, jr int32
	var js, jt, ju, jv, jw, c4, jx, jy, jz, jA, jB, jC, aH, aI, aJ, c5 int32
	var b0, aK, jD, jE, jF, jG, jH, jI, jJ, ag, qJ, qK, jK, jL, jM, eD int32
	var jN, b1, jO, eE, jP, bh, eF, bi, jQ, jR, jS, c6, jT, jU, jV, jW int32
	var jX, jY, bj, c7, c8, qL, qM, c9, jZ, j0, j1, j2, j3, j4, bk, ap int32
	var j5, da, j6, j7, j8, j9, b2, ka, kb, b3, b4, D, eG, db, kc, z int32
	var A, N, qN, qO, kd, qP, eH, ke, eI, kf, kg, eJ, dc, eK, kh, qQ int32
	var qR, qS, ki, kj, eL, kk, kl, eM, qT, qU, bl, km, kn, ko, kp, kq int32
	var dd, b5, qV, qW, bm, de, bn, kr, ks, df, bo, kt, ku, eN, qX, qY int32
	var aq, kv, kw, kx, eO, ky, kz, qZ, q0, bp, bq, kA, kB, eP, b6, kC int32
	var kD, dg, q1, q2, b7, kE, kF, kG, kH, q3, q4, br, eQ, eR, bs, kI int32
	var kJ, eS, q5, q6, b8, kK, kL, kM, kN, kO, kP, eT, q7, q8, b9, kQ int32
	var kR, kS, kT, kU, bt, eU, kV, kW, kX, ca, cb, eV, kY, cc, cd, eW int32
	var eX, eY, kZ, aL, ce, k0, k1, j, k2, k3, k4, k5, q9, ra, bu, eZ int32
	var k6, k7, k8, rb, rc, rd, re, rf, rg, rh, ri, k9, la, rj, aM, e0 int32
	var lb, lc, dh, rk, e1, aN, rl, ld, e2, le, e3, lf, rm, bv, ah, ai int32
	var lg, rn, ro, bw, bx, lh, li, e4, e5, lj, lk, aO, ar, di, dj, cf int32
	var ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw, lx, ly, dk, lz int32
	var rp, dl, aP, as, rq, lA, rr, rs, rt, ru, rv, e6, lB, e7, lC, rw int32
	var lD, e8, lE, rx, ry, e9, lF, x, dm, lG, rz, fa, rA, cg, lH, lI int32
	var rB, rC, rD, lJ, aQ, lK, dn, B, lL, lM, fb, rE, lN, lO, rF, rG int32
	var rH, rI, rJ, rK, rL, rM, rN, rO, rP, do, rQ, dp, fc, lP, H, fd int32
	var rR, lQ, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, dq, aj, lR int32
	var r3, r4, lS, r5, r6, lT, lU, lV, lW, lX, ch, lY, lZ, l2, l3, r7 int32
	var r8, dr, l4, l5, l6, l7, l8, l9, ma, ds, r9, by, sa, dt, mb, mc int32
	var md, me, mf, mg, du, mh, mi, mj, mk, ml, mm, aR, aS, aT, dv, ci int32
	var aU, mn, mo, mp, mq, mr, ms, mt, ak, sb, sc, mu, mv, mw, fe, mx int32
	var cj, my, ff, mz, bz, bA, fg, mA, mB, mC, dw, mD, mE, mF, mG, mH int32
	var mI, bB, dx, dy, sd, se, dz, mJ, mK, mL, mM, mN, mO, bC, at, mP int32
	var dA, mQ, mR, mS, mT, ck, mU, mV, cl, cm, mW, cn, mX, sf, fh, sg int32
	var co, mY, mZ, sh, si, sj, m0, fi, cp, fj, m1, cq, m2, m3, m4, m5 int32
	var m6, sk, sl, cr, m7, m8, m9, na, nb, al, nc, nd, cs, sm, sn, ct int32
	var ne, nf, ng, nh, fk, ni, nj, nk, nl, nm, nn, no, O, P, au, n int32
	var g, o, p, h, q, r, s, t, u, dB, np, nq, dC, nr, ns, dD int32
	var nt, nu, dE, nv, nw, nx, ny, nz, nA, nB, Q, R, S, T, U, V int32
	var W, X, Y, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO int32
	var nP, bD, bE int32
	var so, sp, nQ, nR, sq, sr, nS, nT int64
	var ss, st float64
	_, _, _, _ = qI, qM, sa, se
	I = 0
	nU = m.G0
	b = nU - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	nV = m.G18
	if l1 == nV {
		goto aT
	}
	nW = m.G17
	if l1 == nW {
		goto aT
	}
	nX = m.G5
	if l1 != nX {
		goto cG
	}
aT:
	nY = m.G18
	fn = base.B2i32(l1 == nY)
cH:
	if fn != 0 {
		goto cI
	}
	nZ = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[41])))
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if fp == 0 {
		goto cJ
	}
	n1 = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, l0, fo)
	a = m.M
	E = n1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	fq = 961
	if E != 0 {
		goto cL
	}
	O = 0
	P = fq
b:
	au = 0
	n = au
	g = O
	o = P
	p = au
	h = au
	q = au
	r = au
	s = au
	t = au
	u = au
a:
	dB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dB == 0 {
		goto x
	}
	np = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < np {
		goto x
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = nq
	if nq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
x:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if dC == 0 {
		goto y
	}
	nr = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < nr {
		goto y
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = ns
	if ns != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
y:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if dD == 0 {
		goto z
	}
	nt = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < nt {
		goto z
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nu
	if nu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
z:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dE == 0 {
		goto A
	}
	nv = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nv {
		goto A
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nw
	if nw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
A:
	if h == 0 {
		goto B
	}
	nx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nx {
		goto B
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ny
	if ny != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if g == 0 {
		goto C
	}
	nz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nz {
		goto C
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nA
	if nA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	nB = m.G1
	Fn4121(m, nB+65012, o, nB+3506)
	a = m.M
	Q = b
	R = n
	S = p
	T = 0
	U = q
	V = r
	W = s
	X = t
	Y = u
d:
	if Y == 0 {
		goto D
	}
	nC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nC {
		goto D
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = nD
	if nD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if X == 0 {
		goto E
	}
	nE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < nE {
		goto E
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = nF
	if nF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
E:
	if W == 0 {
		goto F
	}
	nG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < nG {
		goto F
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = nH
	if nH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	if S == 0 {
		goto G
	}
	nI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < nI {
		goto G
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = nJ
	if nJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	if R == 0 {
		goto H
	}
	nK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < nK {
		goto H
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = nL
	if nL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
H:
	if V == 0 {
		goto I
	}
	nM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < nM {
		goto I
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = nN
	if nN != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
I:
	if U == 0 {
		bD = Q
		bE = T
		goto f
	}
	nO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < nO {
		bD = Q
		bE = T
		goto f
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = nP
	if nP != 0 {
		bD = Q
		bE = T
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	bD = Q
	bE = T
f:
	m.G0 = bD + 64
	return bE
cG:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if fl <= fm {
		fn = fm
		goto cH
	}
	O = fl
	P = 960
	goto b
g:
	nm = m.G5
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < nn {
		bD = b
		bE = nm
		goto f
	}
	no = m.G5
	*(*int32)(unsafe.Add(a, uint32(no))) = nn + 1
	bD = b
	bE = no
	goto f
aU:
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
	goto g
aV:
	O = nk
	P = 962
	goto b
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cs
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	ct = m.Env.PyObject_VectorcallMethod(m, sn, b+32, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ct
	ne = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ne {
		goto aX
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = nf
	if nf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ng = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ng {
		goto aY
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = nh
	if nh != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aY:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fk
	if ct == fk {
		nk = fk
		goto aV
	}
	ni = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ni {
		goto g
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nj
	if nj == 0 {
		nl = ct
		goto aU
	}
	goto g
aZ:
	O = 0
	P = 964
	goto b
a0:
	mX = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[43])))
	fh = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[44])))
	sg = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, sf, fh, sg)
	a = m.M
	if co == 0 {
		goto cM
	}
	mY = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < mY {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = mY + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = co
	cp = co
cO:
	fj = 0
	m1 = 964
	cq = Fn4233(m, cn, cp, fj)
	a = m.M
	if cq == fj {
		O = fj
		P = m1
		goto b
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < m2 {
		goto a1
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = m3
	if m3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	m4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < m4 {
		goto a2
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = m5
	if m5 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
a2:
	m6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	cr = m.Env.PyObject_VectorcallMethod(m, sl, b+32, int32(-2147483646), m6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cr
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < m7 {
		goto a3
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = m8
	if m8 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a3:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < na {
		goto a4
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = nb
	if nb != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
a4:
	al = 0
	if cr == al {
		n = al
		g = m9
		o = m1
		p = al
		h = al
		q = al
		r = al
		s = al
		t = al
		u = al
		goto a
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < nc {
		goto g
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nd
	if nd != 0 {
		goto g
	}
	nl = cr
	goto aU
cI:
	fG = 0
	dJ = 967
	fH = m.Env.PyObject_Size(m, l1)
	a = m.M
	if fH == -1 {
		O = fG
		P = dJ
		goto b
	}
	cu = m.Env.PyLong_FromSsize_t(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cu
	if cu == 0 {
		O = fG
		P = dJ
		goto b
	}
	oh = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	oi = m.G26
	if oh == oi {
		e = cu
		goto cP
	}
	K = 0
	oj = Fn4306(m, b+60)
	a = m.M
	if oj < K {
		n = K
		g = K
		o = dJ
		p = K
		h = K
		q = K
		r = K
		s = K
		t = K
		u = K
		goto a
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = ok
cP:
	ol = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[45])))
	om = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if fJ == 0 {
		goto cQ
	}
	on = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, l0, fI)
	a = m.M
	d = on
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	if d != 0 {
		goto cS
	}
	am = 0
	n = am
	g = am
	o = 968
	p = am
	h = am
	q = am
	r = am
	s = am
	t = am
	u = e
	goto a
cJ:
	n2 = m.Env.PyObject_GetAttr(m, l0, fo)
	a = m.M
	E = n2
	goto cK
cL:
	n3 = m.G18
	if E == n3 {
		goto a5
	}
	n4 = m.G17
	if E == n4 {
		goto a5
	}
	n5 = m.G5
	if E != n5 {
		goto cT
	}
a5:
	n6 = m.G18
	fs = base.B2i32(E == n6)
cU:
	ft = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ft {
		goto a6
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fu
	if fu != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a6:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fv
	if fs == fv {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	fw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fw {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fw + 1
cW:
	fx = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[43])))
	dF = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[46])))
	n8 = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, n7, dF, n8)
	a = m.M
	if bF == 0 {
		goto cX
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < fy {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = fy + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	cs = bF
	goto aW
cT:
	J = 0
	fr = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if fr < J {
		n = J
		g = J
		o = fq
		p = J
		h = J
		q = J
		r = J
		s = J
		t = J
		u = J
		goto a
	}
	fs = fr
	goto cU
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	fB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fB {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fB + 1
cZ:
	fC = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[43])))
	dH = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[47])))
	od = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, oc, dH, od)
	a = m.M
	if bG == 0 {
		goto c0
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fD {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fD + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	cn = bG
	goto a0
cX:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto a7
	}
	n9 = m.G22
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_GivenExceptionMatches(m, fz, oa)
	a = m.M
	if ob != 0 {
		goto c2
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fA
	O = fA
	P = 962
	goto b
a7:
	dG = Fn4134(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dG
	if dG != 0 {
		cs = dG
		goto aW
	}
	nk = 0
	goto aV
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a7
c0:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto a8
	}
	oe = m.G22
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_GivenExceptionMatches(m, fE, of)
	a = m.M
	if og != 0 {
		goto c3
	}
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fF
	O = fF
	P = 964
	goto b
a8:
	dI = Fn4134(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dI
	if dI != 0 {
		cn = dI
		goto a0
	}
	goto aZ
c3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
cQ:
	oo = m.Env.PyObject_GetAttr(m, l0, fI)
	a = m.M
	d = oo
	goto cR
cS:
	op = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[48])))
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if fL == 0 {
		goto c4
	}
	or = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, l0, fK)
	a = m.M
	f = or
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	if f != 0 {
		goto c6
	}
	av = 0
	n = av
	g = av
	o = 969
	p = av
	h = av
	q = av
	r = av
	s = av
	t = d
	u = e
	goto a
c4:
	os = m.Env.PyObject_GetAttr(m, l0, fK)
	a = m.M
	f = os
	goto c5
c6:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fM
	ot = m.G5
	ou = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[49])))
	if e == ot {
		goto a9
	}
	ov = m.G5
	if aV == ov {
		goto a9
	}
	if e == aV {
		goto J
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if bH != dK {
		goto c7
	}
	bI = int32(uint32(bH) >> 3)
c8:
	if bI == 0 {
		goto J
	}
	if bI == 1 {
		goto c9
	}
	fS = bI<<2 + 8
	dM = bI
	dN = e + fS
	dO = aV + fS
da:
	ow = *(*int32)(unsafe.Add(a, uint32(dN)))
	ox = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = ow - ox
	if uint32(dM) < 2 {
		bJ = dP
		goto ba
	}
	fT = -4
	if dP == 0 {
		dM = dM + -1
		dN = dN + fT
		dO = dO + fT
		goto da
	}
	bJ = dP
ba:
	if bJ == 0 {
		goto J
	}
	if bH&2 != 0 {
		goto db
	}
	fW = bJ
dc:
	cv = fW
K:
	fX = base.B2i32(cv < 1)
dd:
	if fX == 0 {
		goto bb
	}
J:
	oB = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[50])))
	oC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if fZ == 0 {
		goto de
	}
	oD = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, l0, fY)
	a = m.M
	aw = oD
df:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	f0 = 970
	if aw != 0 {
		goto dg
	}
	dQ = 0
	Z = dQ
	aa = f0
	ab = dQ
	ac = dQ
c:
	d1 = 0
	n = d1
	g = Z
	o = aa
	p = d1
	h = ab
	q = ac
	r = d1
	s = f
	t = d
	u = e
	goto a
L:
	kc = 0
	z = kc
	A = kc
	N = eG
p:
	if db != 0 {
		goto dh
	}
	qN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	qO = m.G14
	kd = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if qN != qO {
		goto di
	}
	if kd <= N {
		goto q
	}
	qP = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eH = *(*int32)(unsafe.Add(a, uint32(qP+N<<2)))
	ke = *(*int32)(unsafe.Add(a, uint32(eH)))
	if ke < 1073741824 {
		kg = ke
		eJ = eH
		goto bc
	}
	dc = eH
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dc
	aL = dc
	ce = N + 1
dj:
	if z == 0 {
		goto M
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < k0 {
		goto M
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = k1
	if k1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
M:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k2 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = k2 + 1
dk:
	if A == 0 {
		goto N
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < k3 {
		goto N
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = k4
	if k4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	k5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	q9 = m.G26
	ra = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[51])))
	if k5 != q9 {
		goto dl
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eZ&1 == 0 {
		goto dm
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < k6 {
		e0 = bu
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = k6 + 1
	e0 = bu
be:
	lb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lb {
		goto bf
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = lc
	if lc != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e0
	dh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	rk = *(*int32)(unsafe.Add(a, uint32(dh)+92))
	e1 = rk
dn:
	aN = *(*int32)(unsafe.Add(a, uint32(e1)))
	if aN == 0 {
		goto do
	}
	rl = m.G5
	if aN != rl {
		goto dp
	}
do:
	ld = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	if ld != 0 {
		e1 = ld
		goto dn
	}
	e2 = 0
	bv = e2
	ah = e2
	ai = e2
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	lg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lg {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lg + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	rn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ro = m.G12
	if rn == ro {
		goto ds
	}
	aO = d
	ar = 0
	di = -2147483647
	dj = b + 36
O:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar
	cf = Fn4130(m, aO, dj, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cf
	if ar == 0 {
		goto P
	}
	ll = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ll {
		goto P
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = lm
	if lm != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ln = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ln {
		goto bg
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lo
	if lo != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bg:
	lp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lp
	if cf == lp {
		goto dt
	}
	lq = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < lq {
		goto bh
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = lr
	if lr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bh:
	ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ls
	if ah == ls {
		goto Q
	}
	lt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < lt {
		goto Q
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = lu
	if lu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Q:
	if bv == 0 {
		goto R
	}
	lv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lv {
		goto R
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = lw
	if lw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
R:
	if ai == 0 {
		z = aL
		A = j
		N = ce
		goto p
	}
	lx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lx {
		z = aL
		A = j
		N = ce
		goto p
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ly
	if ly != 0 {
		z = aL
		A = j
		N = ce
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	z = aL
	A = j
	N = ce
	goto p
S:
	cE = b + 36
	gJ = 0
	k = gJ
	l = gJ
	L = d2
r:
	if cD != 0 {
		goto du
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	o6 = m.G14
	gK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if o5 != o6 {
		goto dv
	}
	if gK <= L {
		goto s
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(o7+L<<2)))
	gL = *(*int32)(unsafe.Add(a, uint32(d3)))
	if gL < 1073741824 {
		gN = gL
		d5 = d3
		goto bi
	}
	cF = d3
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cF
	aB = cF
	bW = L + 1
dw:
	if k == 0 {
		goto T
	}
	ic = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ic {
		goto T
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = id
	if id != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
T:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ie = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ie {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ie + 1
dx:
	if l == 0 {
		goto U
	}
	ig = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ig {
		goto U
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ih
	if ih != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	ii = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pH = m.G26
	pI = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[51])))
	if ii != pH {
		goto dy
	}
	en = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if en&1 == 0 {
		goto dz
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ij {
		eo = bc
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ij + 1
	eo = bc
bk:
	io = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < io {
		goto bl
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ip
	if ip != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eo
	cQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pS = *(*int32)(unsafe.Add(a, uint32(cQ)+92))
	ep = pS
dA:
	aD = *(*int32)(unsafe.Add(a, uint32(ep)))
	if aD == 0 {
		goto dB
	}
	pT = m.G5
	if aD != pT {
		goto dC
	}
dB:
	iq = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	if iq != 0 {
		ep = iq
		goto dA
	}
	eq = 0
	bd = eq
	ad = eq
	ae = eq
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < it {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = it + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	pV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pW = m.G12
	if pV == pW {
		goto dF
	}
	aE = d
	an = 0
	cR = -2147483647
	cS = cE
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	bX = Fn4130(m, aE, cS, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bX
	if an == 0 {
		goto W
	}
	iy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iy {
		goto W
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iz
	if iz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iA {
		goto bm
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iB
	if iB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bm:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iC
	if bX == iC {
		goto dG
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iD {
		goto bn
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iE
	if iE != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bn:
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iF
	if ad == iF {
		goto X
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iG {
		goto X
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iH
	if iH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
X:
	if bd == 0 {
		goto Y
	}
	iI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < iI {
		goto Y
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = iJ
	if iJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
Y:
	if ae == 0 {
		k = aB
		l = i
		L = bW
		goto r
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iK {
		k = aB
		l = i
		L = bW
		goto r
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iL
	if iL != 0 {
		k = aB
		l = i
		L = bW
		goto r
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	k = aB
	l = i
	L = bW
	goto r
bb:
	oN = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[42])))
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if gf == 0 {
		goto dH
	}
	oP = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, l0, ge)
	a = m.M
	c = oP
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	if c != 0 {
		goto dJ
	}
	dT = 0
	Z = dT
	aa = 988
	ab = dT
	ac = dT
	goto c
c9:
	oz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	oA = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	bJ = oz - oA
	goto ba
a9:
	oy = m.Env.PyObject_RichCompare(m, e, aV, int32(1))
	a = m.M
	fU = Fn4224(m, oy)
	a = m.M
	if 0 <= fU {
		fX = fU
		goto dd
	}
	fV = 0
	Z = fM
	aa = 970
	ab = fV
	ac = fV
	goto c
c7:
	fN = 3
	dL = bH & fN
	fO = dK & fN
	if !(uint32(dL) <= uint32(fO)) {
		cv = -1
		goto K
	}
	if !(uint32(fO) <= uint32(dL)) {
		cv = 1
		goto K
	}
	fP = 3
	fQ = int32(uint32(bH) >> (uint(fP) % 32))
	fR = (fQ - int32(uint32(dK)>>(uint(fP)%32))) * (1 - dL)
	if fR != 0 {
		cv = fR
		goto K
	}
	bI = fQ
	goto c8
db:
	fW = 0 - bJ
	goto dc
de:
	oE = m.Env.PyObject_GetAttr(m, l0, fY)
	a = m.M
	aw = oE
	goto df
dg:
	dR = 0
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[52])))
	f1 = Fn4293(m, aw, oG)
	a = m.M
	if f1 < dR {
		gb = f0
		goto bo
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < f2 {
		goto bp
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = f3
	if f3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bp:
	if f1 == 0 {
		goto bb
	}
	oH = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[53])))
	f4 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < f4 {
		f5 = dS
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = f4 + 1
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[53])))
	f5 = oJ
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oK = m.G14
	if f6 == oK {
		goto dL
	}
	oL = m.G13
	if f6 != oL {
		goto dM
	}
dL:
	f7 = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f8 {
		D = l1
		eG = f7
		db = f7
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f8 + 1
	f9 = 0
	D = l1
	eG = f9
	db = f9
	goto L
dN:
	oM = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(oM)+112))
	if gd != 0 {
		D = cw
		eG = -1
		db = gd
		goto L
	}
	Z = dR
	aa = ga
	ab = cw
	ac = 0
	goto c
bo:
	gc = 0
	Z = dR
	aa = gb
	ab = gc
	ac = gc
	goto c
dM:
	ga = 971
	cw = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if cw != 0 {
		goto dN
	}
	gb = ga
	goto bo
dH:
	oQ = m.Env.PyObject_GetAttr(m, l0, ge)
	a = m.M
	c = oQ
	goto dI
dJ:
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gh + 1
dO:
	gi = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[43])))
	dU = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[47])))
	oS = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, oR, dU, oS)
	a = m.M
	if bK == 0 {
		goto dP
	}
	gj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gj {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gj + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK
	gn = bK
dR:
	oW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oX = m.G12
	if oW == oX {
		goto dS
	}
	ax = c
	cx = -2147483647
	cy = 0
	cz = b + 36
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy
	oY = Fn4130(m, ax, cz, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = oY
	cA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cA == 0 {
		goto aa
	}
	gt = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gt {
		goto aa
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gu
	if gu != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	dY = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gv = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < gv {
		goto bq
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = gw
	if gw != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gx {
		goto br
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gy
	if gy != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
br:
	dZ = 0
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cB != 0 {
		goto dT
	}
	Z = dZ
	aa = 989
	ab = 0
	ac = c
	goto c
dP:
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk == 0 {
		goto bs
	}
	oT = m.G22
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	oV = m.Env.PyErr_GivenExceptionMatches(m, gk, oU)
	a = m.M
	if oV != 0 {
		goto dU
	}
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gl
	gm = gl
dV:
	Z = gm
	aa = 989
	ab = c
	ac = c
	goto c
bs:
	dV = Fn4134(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dV
	if dV != 0 {
		gn = dV
		goto dR
	}
	gm = 0
	goto dV
dU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bs
dS:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < gp {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = gp + 1
dW:
	gq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gq {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = gq + 1
dX:
	dW = 2
	dX = b + 32
	gr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gr {
		ax = bL
		cx = dW
		cy = aW
		cz = dX
		goto Z
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gs
	if gs != 0 {
		ax = bL
		cx = dW
		cy = aW
		cz = dX
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ax = bL
	cx = dW
	cy = aW
	cz = dX
	goto Z
dT:
	gz = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gz {
		goto bt
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = gA
	if gA != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bt:
	oZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[53])))
	gB = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gB {
		gC = d0
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = gB + 1
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[53])))
	gC = o1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o2 = m.G14
	if gD == o2 {
		goto dZ
	}
	o3 = m.G13
	if gD != o3 {
		goto d0
	}
dZ:
	gE = 0
	gF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gF {
		C = l1
		d2 = gE
		cD = gE
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gF + 1
	gG = 0
	C = l1
	d2 = gG
	cD = gG
	goto S
d0:
	gH = 990
	cC = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if cC == 0 {
		Z = dZ
		aa = gH
		ab = 0
		ac = c
		goto c
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(o4)+112))
	if gI != 0 {
		C = cC
		d2 = -1
		cD = gI
		goto S
	}
	Z = dZ
	aa = gH
	ab = cC
	ac = c
	goto c
h:
	n = aB
	g = b3
	o = b4
	p = i
	h = C
	q = c
	r = 0
	s = f
	t = d
	u = e
	goto a
dG:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cT == 0 {
		goto ab
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < iM {
		goto ab
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = iN
	if iN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
ab:
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eu
	cU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cU == eu {
		goto ac
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < iO {
		goto ac
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = iP
	if iP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ac:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(cQ)+88))
	pX = m.G58
	cV = 992
	if iR == iQ {
		ap = cV
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(iR)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(pX)))
	if aF == ao {
		goto ad
	}
	pY = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(pY)+84))
	if iS&67108864 == 0 {
		goto d1
	}
	pZ = Fn4135(m, aF, ao)
	a = m.M
	ey = pZ
bu:
	if ey == 0 {
		ap = cV
		goto t
	}
ad:
	iX = m.G1
	Fn4121(m, iX+65012, 992, iX+3506)
	a = m.M
	Fn4122(m, cQ, b+48, b+52, b+56)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cW {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cW + 1
	if cW == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cW + 2
bv:
	iY = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[43])))
	ez = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[54])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, p7, ez, p8)
	a = m.M
	if bY == 0 {
		goto d2
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iZ {
		aG = bY
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = iZ + 1
	aG = bY
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i2
	cX = 994
	y = Fn4130(m, aG, b+36, -2147483647)
	a = m.M
	if y == i2 {
		jz = aG
		goto bx
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < i3 {
		goto by
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = i4
	if i4 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
by:
	eA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	qc = m.G27
	if eA != qc {
		goto d3
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if i5 <= 1073741823 {
		goto d4
	}
	G = y
ae:
	eC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qp = m.G27
	if eC != qp {
		goto d5
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i8 {
		af = i
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = i8 + 1
	af = i
bz:
	i9 = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = qC
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
	ja = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af
	qD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	qE = *(*int32)(unsafe.Add(a, uint32(af)+8))
	jb = *(*int32)(unsafe.Add(a, uint32(af)+16))
	jc = 25
	jd = 31
	je = 2
	jf = 7
	bZ = Fn4261(m, b+32, 4, qD+qE+23, jb<<(uint(jc)%32)>>(uint(jd)%32)+int32(uint32(jb)>>(uint(je)%32))&jf|(ja<<(uint(jc)%32)>>(uint(jd)%32)+int32(uint32(ja)>>(uint(je)%32))&jf))
	a = m.M
	if bZ != 0 {
		goto d6
	}
	aH = v
	aI = af
	aJ = G
	c5 = cX
af:
	b0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aK
	if aJ == aK {
		goto ag
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jD {
		goto ag
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jE
	if jE != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ag:
	if aI == 0 {
		goto ah
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jF {
		goto ah
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jG
	if jG != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ah:
	if aH == 0 {
		goto ai
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jH {
		goto ai
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jI
	if jI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ai:
	jJ = *(*int32)(unsafe.Add(a, uint32(b0)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(jJ)))
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = qJ
	if ag == 0 {
		goto d7
	}
	qK = m.G5
	if ag != qK {
		goto d8
	}
d7:
	jK = 0
	if ag == jK {
		goto aj
	}
	jL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jL {
		goto aj
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jM
	if jM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aj:
	jP = 0
	bh = jP
	eF = jK
	bi = jP
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eF
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bi
	Fn4122(m, b0, b+8, b+12, b+16)
	a = m.M
	jQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jQ {
		goto bA
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jR
	if jR != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bA:
	jS = *(*int32)(unsafe.Add(a, uint32(b0)+92))
	c6 = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = eF
	if c6 == 0 {
		goto ak
	}
	jT = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < jT {
		goto ak
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = jU
	if jU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ak:
	if bh == 0 {
		goto al
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jV {
		goto al
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jW
	if jW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
al:
	if bi == 0 {
		goto am
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jX {
		goto am
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jY
	if jY != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
am:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c8 == 0 {
		goto bB
	}
	qL = *(*int32)(unsafe.Add(a, uint32(c8)+20))
	if qL == bj {
		goto bB
	}
	qM = m.Env.PyException_SetTraceback(m, c8, bj)
	a = m.M
bB:
	c9 = *(*int32)(unsafe.Add(a, uint32(b0)+88))
	*(*int32)(unsafe.Add(a, uint32(b0)+88)) = c8
	if c9 == 0 {
		goto an
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < jZ {
		goto an
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = j0
	if j0 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
an:
	if c7 == 0 {
		goto ao
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < j1 {
		goto ao
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = j2
	if j2 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ao:
	if bj == 0 {
		goto ap
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < j3 {
		goto ap
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = j4
	if j4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ap:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk
	ap = c5
t:
	j5 = *(*int32)(unsafe.Add(a, uint32(cQ)+92))
	da = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j5))) = bd
	if da == 0 {
		goto aq
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < j6 {
		goto aq
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = j7
	if j7 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
aq:
	if ad == 0 {
		goto ar
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < j8 {
		goto ar
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = j9
	if j9 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ar:
	b2 = 0
	if ae == b2 {
		b3 = b2
		b4 = ap
		goto h
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ka {
		b3 = b2
		b4 = ap
		goto h
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kb
	if kb != 0 {
		b3 = b2
		b4 = ap
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	b3 = b2
	b4 = ap
	goto h
s:
	gQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gQ {
		goto bC
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gR
	if gR != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bC:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gS = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < gS {
		goto bD
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = gT
	if gT != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d8
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[57])))
	aX = Fn4130(m, pc, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aX
	gU = 997
	if aX == d8 {
		ba = d8
		bb = gU
		goto e
	}
	gV = 0
	gW = m.Env.PySequence_Contains(m, f, aX)
	a = m.M
	if gW < gV {
		ba = gV
		bb = gU
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gX {
		goto bE
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gY
	if gY != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if gW != 1 {
		goto ea
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gZ {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gZ + 1
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bM
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[57])))
	aY = Fn4130(m, pe, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	g0 = 1005
	if aY == bM {
		em = bM
		goto as
	}
	aZ = Fn4266(m, f, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	if aZ == 0 {
		em = bM
		goto as
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < g1 {
		goto bF
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = g2
	if g2 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bF:
	cG = 0
	a0 = Fn4131(m, aZ, cG, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	if a0 == cG {
		em = cG
		goto as
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < g3 {
		goto bG
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g4
	if g4 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bG:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	w = m.Env.PyObject_VectorcallMethod(m, pg, b+32, int32(-2147483646), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	Fn4106(m, l0)
	a = m.M
	g5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < g5 {
		goto bH
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = g6
	if g6 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bH:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g7
	if w == g7 {
		ba = cH
		bb = g0
		goto e
	}
	ph = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[41])))
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if g9 == 0 {
		goto ec
	}
	pj = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, l0, g8)
	a = m.M
	F = pj
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	ha = 1006
	if F != 0 {
		goto ee
	}
	n = k
	g = cH
	o = ha
	p = l
	h = 0
	q = c
	r = w
	s = f
	t = d
	u = e
	goto a
du:
	d6 = m.T0[cD].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d6
	if d6 != 0 {
		aB = d6
		bW = L
		goto dw
	}
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto s
	}
	o8 = m.G25
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = Fn4159(m, gO, o9)
	a = m.M
	if pa != 0 {
		goto ef
	}
	gP = 0
	n = k
	g = gP
	o = 990
	p = l
	h = C
	q = c
	r = gP
	s = f
	t = d
	u = e
	goto a
bi:
	*(*int32)(unsafe.Add(a, uint32(d5))) = gN + 1
	cF = d5
	goto bj
dv:
	if gK <= L {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(C+16+L<<2)))
	gM = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < gM {
		cF = d4
		goto bj
	}
	gN = gM
	d5 = d4
	goto bi
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
e:
	ib = 0
	n = k
	g = ba
	o = bb
	p = l
	h = ib
	q = c
	r = ib
	s = f
	t = d
	u = e
	goto a
as:
	n = k
	g = em
	o = g0
	p = l
	h = l0
	q = c
	r = 0
	s = f
	t = d
	u = e
	goto a
bI:
	hw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hw {
		goto bJ
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hx
	if hx != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bJ:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hy
	if hv == hy {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	hz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hz {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hz + 1
eh:
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[59])))
	a3 = Fn4118(m, pw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	ee = 1007
	hA = 0
	if a3 != 0 {
		goto ei
	}
	n = k
	g = hA
	o = ee
	p = l
	h = c
	q = c
	r = w
	s = f
	t = d
	u = e
	goto a
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hd {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hd + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	he = 1013
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[44])))
	bN = Fn4118(m, pq)
	a = m.M
	if bN != 0 {
		goto ek
	}
	ba = 0
	bb = he
	goto e
ec:
	pk = m.Env.PyObject_GetAttr(m, l0, g8)
	a = m.M
	F = pk
	goto ed
ee:
	pl = m.G18
	if F == pl {
		goto bK
	}
	pm = m.G17
	if F == pm {
		goto bK
	}
	pn = m.G5
	if F != pn {
		goto el
	}
bK:
	po = m.G18
	hv = base.B2i32(F == po)
	goto bI
el:
	hb = 0
	hc = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if hb <= hc {
		hv = hc
		goto bI
	}
	n = k
	g = hb
	o = ha
	p = l
	h = 0
	q = c
	r = w
	s = f
	t = d
	u = e
	goto a
ek:
	pr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ps = m.G12
	if pr == ps {
		goto em
	}
	ay = c
	cI = -2147483647
	bO = 0
	cJ = cE
at:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	bP = Fn4130(m, ay, cJ, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	Fn4106(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hj {
		goto bL
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hk
	if hk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bL:
	hl = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hl {
		goto bM
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hm
	if hm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bM:
	eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	if bP == eb {
		ba = eb
		bb = he
		goto e
	}
	hn = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hn {
		goto bN
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ho
	if ho != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bN:
	hp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hp {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hp + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	ec = 0
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[60])))
	bQ = m.Env.PyObject_VectorcallMethod(m, pu, b+32, int32(-2147483646), ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bQ
	Fn4106(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ec
	if bQ != 0 {
		goto eo
	}
	ba = ec
	bb = 1014
	goto e
em:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hf {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hf + 1
ep:
	hg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hg {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = hg + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	d9 = 2
	ea = b + 32
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hh {
		ay = a2
		cI = d9
		bO = a1
		cJ = ea
		goto at
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hi
	if hi != 0 {
		ay = a2
		cI = d9
		bO = a1
		cJ = ea
		goto at
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ay = a2
	cI = d9
	bO = a1
	cJ = ea
	goto at
eo:
	hq = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hq {
		goto bO
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hr
	if hr != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bO:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ed
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		Q = b
		R = k
		S = l
		T = hs
		U = c
		V = ed
		W = f
		X = d
		Y = e
		goto d
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	Q = b
	R = k
	S = l
	T = hu
	U = c
	V = ed
	W = f
	X = d
	Y = e
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	h8 = m.G5
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < h9 {
		Q = b
		R = k
		S = l
		T = h8
		U = c
		V = w
		W = f
		X = d
		Y = e
		goto d
	}
	ia = m.G5
	*(*int32)(unsafe.Add(a, uint32(ia))) = h9 + 1
	Q = b
	R = k
	S = l
	T = ia
	U = c
	V = w
	W = f
	X = d
	Y = e
	goto d
bP:
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
	goto i
eg:
	hO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hO {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hO + 1
er:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[61])))
	a5 = Fn4118(m, pC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	ej = 0
	bS = 1009
	if a5 != 0 {
		goto es
	}
	n = k
	g = ej
	o = bS
	p = l
	h = 0
	q = c
	r = w
	s = f
	t = d
	u = e
	goto a
ei:
	ef = Fn4233(m, a3, w, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ef
	if ef == 0 {
		n = k
		g = hA
		o = ee
		p = l
		h = c
		q = c
		r = w
		s = f
		t = d
		u = e
		goto a
	}
	hB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hB {
		goto bQ
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hC
	if hC != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	px = *(*int32)(unsafe.Add(a, uint32(c)+4))
	py = m.G12
	if px == py {
		goto et
	}
	cK = -2147483647
	az = c
	cL = 0
	cM = cE
au:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cL
	pz = Fn4130(m, az, cM, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4106(m, pA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hH = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hH {
		goto bR
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = hI
	if hI != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bR:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < hK {
		goto bS
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = hL
	if hL != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bS:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cN != 0 {
		goto eu
	}
	n = k
	g = hJ
	o = ee
	p = l
	h = 0
	q = c
	r = w
	s = f
	t = d
	u = e
	goto a
et:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hD {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = hD + 1
ev:
	hE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hE {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hE + 1
ew:
	eg = 2
	eh = b + 32
	hF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hF {
		cK = eg
		az = bR
		cL = a4
		cM = eh
		goto au
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hG
	if hG != 0 {
		cK = eg
		az = bR
		cL = a4
		cM = eh
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cK = eg
	az = bR
	cL = a4
	cM = eh
	goto au
eu:
	hM = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hM {
		goto i
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = hN
	if hN == 0 {
		h7 = cN
		goto bP
	}
	goto i
es:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[51])))
	a6 = Fn4271(m, e, pE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	if a6 == 0 {
		n = k
		g = ej
		o = bS
		p = l
		h = 0
		q = c
		r = w
		s = f
		t = d
		u = e
		goto a
	}
	a7 = Fn4316(m, a5, a6)
	a = m.M
	if a7 == 0 {
		n = k
		g = ej
		o = bS
		p = l
		h = 0
		q = c
		r = w
		s = f
		t = d
		u = e
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hP {
		goto bT
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hQ
	if hQ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bT:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hS {
		goto bU
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hT
	if hT != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bU:
	a8 = Fn4233(m, a7, w, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a8
	if a8 == 0 {
		n = k
		g = a7
		o = bS
		p = l
		h = hR
		q = c
		r = w
		s = f
		t = d
		u = e
		goto a
	}
	hU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hU {
		goto bV
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hV
	if hV != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bV:
	pF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pG = m.G12
	if pF == pG {
		goto ex
	}
	cO = -2147483647
	bU = 0
	aA = c
	cP = cE
av:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	bV = Fn4130(m, aA, cP, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV
	Fn4106(m, bU)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < h0 {
		goto bW
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = h1
	if h1 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bW:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h3 {
		goto bX
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h4
	if h4 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	if bV != 0 {
		goto ey
	}
	n = k
	g = h2
	o = bS
	p = l
	h = 0
	q = c
	r = w
	s = f
	t = d
	u = e
	goto a
ex:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hW {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = hW + 1
ez:
	hX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hX {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hX + 1
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	ek = 2
	el = b + 32
	hY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hY {
		cO = ek
		bU = bT
		aA = a9
		cP = el
		goto av
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hZ
	if hZ != 0 {
		cO = ek
		bU = bT
		aA = a9
		cP = el
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	cO = ek
	bU = bT
	aA = a9
	cP = el
	goto av
ey:
	h5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h5 {
		goto i
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h6
	if h6 != 0 {
		goto i
	}
	h7 = bV
	goto bP
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aC
	if aC != 0 {
		eo = aC
		goto bk
	}
	b3 = 0
	b4 = 990
	goto h
eB:
	im = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ik != 0 {
		goto eC
	}
	in = im
eD:
	pR = m.Env.PyLong_FromLong(m, in+1)
	a = m.M
	aC = pR
	goto j
dy:
	pO = m.G10
	if ii != pO {
		goto eE
	}
	ss = *(*float64)(unsafe.Add(a, uint32(i)+8))
	pP = m.Env.PyFloat_FromDouble(m, base.F64_add(ss, float64(1)))
	a = m.M
	aC = pP
	goto j
dz:
	ik = en & 2
	il = int32(uint32(en) >> 3)
	if il == 1 {
		goto eB
	}
	if il != 2 {
		goto eF
	}
	so = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	sp = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	nQ = so<<30 | sp
	if ik != 0 {
		goto eG
	}
	nR = nQ
eH:
	pJ = m.Env.PyLong_FromLongLong(m, nR+1)
	a = m.M
	aC = pJ
	goto j
eF:
	pK = m.G26
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+48))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)))
	pN = m.T0[pM].(func(*base.Module, int32, int32) int32)(m, i, bc)
	a = m.M
	aC = pN
	goto j
eG:
	nR = 0 - nQ
	goto eH
eE:
	pQ = m.Env.PyNumber_Add(m, i, bc)
	a = m.M
	aC = pQ
	goto j
eC:
	in = 0 - im
	goto eD
dC:
	ir = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ir {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ir + 1
eI:
	er = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	is = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < is {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = is + 1
eJ:
	pU = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	bd = aD
	ad = er
	ae = pU
	goto dD
dF:
	be = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iu {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = iu + 1
eK:
	iv = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iv {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = iv + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	es = 2
	et = b + 32
	iw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iw {
		aE = bf
		an = be
		cR = es
		cS = et
		goto V
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ix
	if ix != 0 {
		aE = bf
		an = be
		cR = es
		cS = et
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aE = bf
	an = be
	cR = es
	cS = et
	goto V
d1:
	p0 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+84))
	if -1 < p1 {
		goto u
	}
	if -1 < iS {
		goto u
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(aF)+84))
	if p2&1073741824 == 0 {
		goto u
	}
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if p3&64 == 0 {
		goto u
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aF)+172))
	if ev == 0 {
		goto eM
	}
	iT = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if iT < 1 {
		ap = cV
		goto t
	}
	ew = ev + 16
	iU = iT
eN:
	p4 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if p4 == ao {
		goto ad
	}
	iV = iU + -1
	if iV == 0 {
		ap = cV
		goto t
	}
	ew = ew + 4
	iU = iV
	goto eN
u:
	p6 = m.Env.PyErr_GivenExceptionMatches(m, aF, ao)
	a = m.M
	ey = p6
	goto bu
eM:
	ex = aF
eO:
	if ex == 0 {
		goto eP
	}
	iW = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if iW != ao {
		ex = iW
		goto eO
	}
	goto ad
eP:
	p5 = m.G24
	ey = base.B2i32(ao == p5)
	goto bu
bY:
	aH = jA
	aI = jB
	aJ = 0
	c5 = jC
	goto af
bZ:
	jA = v
	jB = 0
	jC = 994
	goto bY
d2:
	i0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i0 == 0 {
		goto eQ
	}
	p9 = m.G22
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_GivenExceptionMatches(m, i0, qa)
	a = m.M
	if qb == 0 {
		goto bZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eQ:
	i1 = Fn4134(m, ez)
	a = m.M
	if i1 == 0 {
		goto bZ
	}
	aG = i1
	goto bw
bx:
	aH = v
	aI = 0
	aJ = jz
	c5 = cX
	goto af
b0:
	if 1073741823 < eB {
		G = cZ
		goto ae
	}
	i7 = eB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i7
	if i7 != 0 {
		G = cZ
		goto ae
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	G = cZ
	goto ae
d3:
	qd = m.G26
	if eA != qd {
		goto eR
	}
	qe = m.G26
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+44))
	qg = m.T0[qf].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	cY = qg
b1:
	if cY != 0 {
		goto eS
	}
	aH = v
	aI = y
	aJ = 0
	c5 = cX
	goto af
d4:
	i6 = i5 + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = i6
	cZ = y
	eB = i6
	goto b0
eR:
	qh = m.G10
	if eA == qh {
		qi = m.G10
		qj = *(*int32)(unsafe.Add(a, uint32(qi)+44))
		qk = m.T0[qj].(func(*base.Module, int32) int32)(m, y)
		a = m.M
		cY = qk
		goto b1
	}
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[62])))
	qn = m.Env.PyObject_Format(m, y, qm)
	a = m.M
	cY = qn
	goto b1
eS:
	qo = *(*int32)(unsafe.Add(a, uint32(y)))
	cZ = cY
	eB = qo
	goto b0
d5:
	qq = m.G26
	if eC != qq {
		goto eT
	}
	qr = m.G26
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+44))
	qt = m.T0[qs].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	c0 = qt
b2:
	if c0 == 0 {
		jz = G
		goto bx
	}
	af = c0
	goto bz
eT:
	qu = m.G10
	if eC == qu {
		qv = m.G10
		qw = *(*int32)(unsafe.Add(a, uint32(qv)+44))
		qx = m.T0[qw].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		c0 = qx
		goto b2
	}
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[62])))
	qA = m.Env.PyObject_Format(m, i, qz)
	a = m.M
	c0 = qA
	goto b2
d6:
	jg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jg {
		goto b3
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jh
	if jh != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b3:
	ji = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ji {
		goto b4
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jj
	if jj != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	qF = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	c1 = m.Env.PyObject_VectorcallMethod(m, qG, b, int32(-2147483646), int32(0))
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jk {
		goto b5
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jl
	if jl != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
b5:
	jm = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jm {
		goto b6
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jn
	if jn != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
b6:
	if c1 != 0 {
		goto eU
	}
	jx = 0
	jy = cX
eV:
	jA = jx
	jB = 0
	jC = jy
	goto bY
eU:
	jo = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < jo {
		goto b7
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = jp
	if jp != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
b7:
	jq = m.Env.PyThreadState_Get(m)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	qH = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if qH == bg {
		goto eW
	}
	qI = m.Env.PyException_SetTraceback(m, v, bg)
	a = m.M
eW:
	c3 = *(*int32)(unsafe.Add(a, uint32(jq)+88))
	*(*int32)(unsafe.Add(a, uint32(jq)+88)) = v
	if c3 == 0 {
		goto aw
	}
	jr = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jr {
		goto aw
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = js
	if js != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aw:
	if c2 == 0 {
		goto ax
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < jt {
		goto ax
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = ju
	if ju != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
ax:
	if bg == 0 {
		goto ay
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jv {
		goto ay
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jw
	if jw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ay:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c4
	jx = c4
	jy = 995
	goto eV
d8:
	eD = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < jN {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = jN + 1
eX:
	b1 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if b1 != 0 {
		goto eY
	}
	eE = 0
b8:
	bh = eD
	eF = ag
	bi = eE
	goto d9
eY:
	jO = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jO {
		eE = b1
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = jO + 1
	eE = b1
	goto b8
k:
	mW = 0
	n = aL
	g = cl
	o = cm
	p = j
	h = D
	q = mW
	r = mW
	s = f
	t = d
	u = e
	goto a
dt:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dk
	lz = *(*int32)(unsafe.Add(a, uint32(dh)+88))
	rp = m.G58
	dl = 973
	if lz == dk {
		at = dl
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(lz)+4))
	as = *(*int32)(unsafe.Add(a, uint32(rp)))
	if aP == as {
		goto az
	}
	rq = *(*int32)(unsafe.Add(a, uint32(as)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(rq)+84))
	if lA&67108864 == 0 {
		goto eZ
	}
	rr = Fn4135(m, aP, as)
	a = m.M
	e9 = rr
b9:
	if e9 == 0 {
		at = dl
		goto v
	}
az:
	lF = m.G1
	Fn4121(m, lF+65012, 973, lF+3506)
	a = m.M
	Fn4122(m, dh, b+52, b+56, b+48)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dm {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dm + 1
	if dm == 1073741823 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = dm + 2
ca:
	lG = m.G1
	rz = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[43])))
	fa = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[54])))
	rA = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, rz, fa, rA)
	a = m.M
	if cg == 0 {
		goto e0
	}
	lH = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < lH {
		aQ = cg
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = lH + 1
	aQ = cg
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	lK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lK
	dn = 975
	B = Fn4130(m, aQ, b+36, -2147483647)
	a = m.M
	if B == lK {
		mk = aQ
		goto cc
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lL {
		goto cd
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lM
	if lM != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
cd:
	fb = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rE = m.G27
	if fb != rE {
		goto e1
	}
	lN = *(*int32)(unsafe.Add(a, uint32(B)))
	if lN <= 1073741823 {
		goto e2
	}
	H = B
aA:
	fd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rR = m.G27
	if fd != rR {
		goto e3
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < lQ {
		aj = j
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = lQ + 1
	aj = j
ce:
	lR = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	lS = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj
	r5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	r6 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	lT = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	lU = 25
	lV = 31
	lW = 2
	lX = 7
	ch = Fn4261(m, b+32, 4, r5+r6+23, lT<<(uint(lU)%32)>>(uint(lV)%32)+int32(uint32(lT)>>(uint(lW)%32))&lX|(lS<<(uint(lU)%32)>>(uint(lV)%32)+int32(uint32(lS)>>(uint(lW)%32))&lX))
	a = m.M
	if ch != 0 {
		goto e4
	}
	aR = x
	aS = aj
	aT = H
	dv = dn
aB:
	ci = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	if aR == aU {
		goto aC
	}
	mn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mn {
		goto aC
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = mo
	if mo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aC:
	if aT == 0 {
		goto aD
	}
	mp = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < mp {
		goto aD
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = mq
	if mq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aD:
	if aS == 0 {
		goto aE
	}
	mr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < mr {
		goto aE
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ms
	if ms != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aE:
	mt = *(*int32)(unsafe.Add(a, uint32(ci)+92))
	ak = *(*int32)(unsafe.Add(a, uint32(mt)))
	sb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(mt))) = sb
	if ak == 0 {
		goto e5
	}
	sc = m.G5
	if ak != sc {
		goto e6
	}
e5:
	mu = 0
	if ak == mu {
		goto aF
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < mv {
		goto aF
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = mw
	if mw != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aF:
	mz = 0
	bz = mz
	bA = mz
	fg = mu
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	Fn4122(m, ci, b+28, b+24, b+20)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mA {
		goto cf
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mB
	if mB != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cf:
	mC = *(*int32)(unsafe.Add(a, uint32(ci)+92))
	dw = *(*int32)(unsafe.Add(a, uint32(mC)))
	*(*int32)(unsafe.Add(a, uint32(mC))) = fg
	if dw == 0 {
		goto aG
	}
	mD = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mD {
		goto aG
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = mE
	if mE != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aG:
	if bz == 0 {
		goto aH
	}
	mF = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < mF {
		goto aH
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = mG
	if mG != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aH:
	if bA == 0 {
		goto aI
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < mH {
		goto aI
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = mI
	if mI != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
aI:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dy = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dy == 0 {
		goto cg
	}
	sd = *(*int32)(unsafe.Add(a, uint32(dy)+20))
	if sd == bB {
		goto cg
	}
	se = m.Env.PyException_SetTraceback(m, dy, bB)
	a = m.M
cg:
	dz = *(*int32)(unsafe.Add(a, uint32(ci)+88))
	*(*int32)(unsafe.Add(a, uint32(ci)+88)) = dy
	if dz == 0 {
		goto aJ
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < mJ {
		goto aJ
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = mK
	if mK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
aJ:
	if dx == 0 {
		goto aK
	}
	mL = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mL {
		goto aK
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mM
	if mM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aK:
	if bB == 0 {
		goto aL
	}
	mN = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < mN {
		goto aL
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = mO
	if mO != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aL:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	at = dv
v:
	mP = *(*int32)(unsafe.Add(a, uint32(dh)+92))
	dA = *(*int32)(unsafe.Add(a, uint32(mP)))
	*(*int32)(unsafe.Add(a, uint32(mP))) = bv
	if dA == 0 {
		goto aM
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < mQ {
		goto aM
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = mR
	if mR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
aM:
	if ah == 0 {
		goto aN
	}
	mS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < mS {
		goto aN
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = mT
	if mT != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aN:
	ck = 0
	if ai == ck {
		cl = ck
		cm = at
		goto k
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < mU {
		cl = ck
		cm = at
		goto k
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = mV
	if mV != 0 {
		cl = ck
		cm = at
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	cl = ck
	cm = at
	goto k
aO:
	kZ = 0
	n = z
	g = eW
	o = eX
	p = A
	h = eY
	q = kZ
	r = kZ
	s = f
	t = d
	u = e
	goto a
q:
	ki = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ki {
		goto ch
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = kj
	if kj != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ch:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kk = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < kk {
		goto ci
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = kl
	if kl != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eM
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[57])))
	bl = Fn4130(m, qU, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bl
	km = 978
	if bl == eM {
		cc = eM
		cd = km
		goto l
	}
	kn = 0
	ko = m.Env.PySequence_Contains(m, f, bl)
	a = m.M
	if ko < kn {
		cc = kn
		cd = km
		goto l
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kp {
		goto cj
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kq
	if kq != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ko != 1 {
		goto e8
	}
	if 1073741823 < dd {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dd + 1
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b5
	qV = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[57])))
	bm = Fn4130(m, qW, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	de = 979
	if bm == b5 {
		ca = b5
		cb = de
		goto m
	}
	bn = Fn4266(m, f, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bn
	if bn == 0 {
		ca = b5
		cb = de
		goto m
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kr {
		goto ck
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ks
	if ks != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ck:
	df = 0
	bo = Fn4131(m, bn, df, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	if bo == df {
		ca = df
		cb = de
		goto m
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kt {
		goto cl
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = ku
	if ku != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cl:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eN
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo
	aq = m.Env.PyObject_VectorcallMethod(m, qY, b+32, int32(-2147483646), eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	Fn4106(m, l0)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kv {
		goto cm
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kw
	if kw != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cm:
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kx
	if aq == kx {
		cc = eN
		cd = de
		goto l
	}
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	ky = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ky {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ky + 1
fa:
	kz = 980
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[61])))
	bp = Fn4118(m, q0)
	a = m.M
	if bp == 0 {
		eV = eO
		goto aP
	}
	bq = Fn4316(m, bp, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	if bq != 0 {
		goto fb
	}
	n = z
	g = eO
	o = kz
	p = A
	h = bp
	q = 0
	r = aq
	s = f
	t = d
	u = e
	goto a
dh:
	eK = m.T0[db].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eK
	if eK != 0 {
		aL = eK
		ce = N
		goto dj
	}
	kh = m.Env.PyErr_Occurred(m)
	a = m.M
	if kh == 0 {
		goto q
	}
	qQ = m.G25
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = Fn4159(m, kh, qR)
	a = m.M
	if qS != 0 {
		goto fc
	}
	eW = 0
	eX = 971
	eY = D
	goto aO
bc:
	*(*int32)(unsafe.Add(a, uint32(eJ))) = kg + 1
	dc = eJ
	goto bd
di:
	if kd <= N {
		goto q
	}
	eI = *(*int32)(unsafe.Add(a, uint32(D+16+N<<2)))
	kf = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < kf {
		dc = eI
		goto bd
	}
	kg = kf
	eJ = eI
	goto bc
fc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
l:
	eW = cc
	eX = cd
	eY = 0
	goto aO
aP:
	kY = 0
	n = z
	g = eV
	o = kz
	p = A
	h = kY
	q = kY
	r = aq
	s = f
	t = d
	u = e
	goto a
m:
	eW = ca
	eX = cb
	eY = l0
	goto aO
n:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eU
	kV = m.G5
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < kW {
		Q = b
		R = z
		S = A
		T = kV
		U = eU
		V = bt
		W = f
		X = d
		Y = e
		goto d
	}
	kX = m.G5
	*(*int32)(unsafe.Add(a, uint32(kX))) = kW + 1
	Q = b
	R = z
	S = A
	T = kX
	U = eU
	V = bt
	W = f
	X = d
	Y = e
	goto d
cn:
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
	bt = kU
	goto n
e8:
	if 1073741823 < dd {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dd + 1
fd:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[64])))
	br = Fn4118(m, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	eQ = 0
	eR = 982
	if br == eQ {
		ca = eQ
		cb = eR
		goto m
	}
	bs = Fn4266(m, br, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bs
	if bs == 0 {
		ca = eQ
		cb = eR
		goto m
	}
	kI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < kI {
		goto co
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = kJ
	if kJ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
co:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eS
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs
	b8 = m.Env.PyObject_VectorcallMethod(m, q6, b+32, int32(-2147483646), eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	Fn4106(m, l0)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kK {
		goto cp
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = kL
	if kL != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cp:
	kM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kM
	if b8 == kM {
		cc = eS
		cd = eR
		goto l
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kN {
		goto cq
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kO
	if kO != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cq:
	kP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kP {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kP + 1
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	eT = 0
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[60])))
	b9 = m.Env.PyObject_VectorcallMethod(m, q8, b+32, int32(-2147483646), eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	Fn4106(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eT
	if b9 != 0 {
		goto ff
	}
	cc = eT
	cd = 983
	goto l
fb:
	kA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kA {
		goto cr
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = kB
	if kB != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cr:
	eP = 0
	b6 = Fn4233(m, bq, aq, eP)
	a = m.M
	if b6 == eP {
		eV = eP
		goto aP
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < kC {
		goto cs
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = kD
	if kD != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
cs:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b6
	b7 = m.Env.PyObject_VectorcallMethod(m, q2, b+32, int32(-2147483646), dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	Fn4106(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dg
	kE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kE {
		goto ct
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = kF
	if kF != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ct:
	if b7 == 0 {
		eV = dg
		goto aP
	}
	kG = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kG {
		bt = aq
		goto n
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = kH
	if kH == 0 {
		kT = b7
		kU = aq
		goto cn
	}
	bt = aq
	goto n
ff:
	kQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kQ {
		bt = 0
		goto n
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = kR
	kS = 0
	if kR != 0 {
		bt = kS
		goto n
	}
	kT = b9
	kU = kS
	goto cn
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aM
	if aM != 0 {
		e0 = aM
		goto be
	}
	cl = 0
	cm = 971
	goto k
fg:
	k9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if k7 != 0 {
		goto fh
	}
	la = k9
fi:
	rj = m.Env.PyLong_FromLong(m, la+1)
	a = m.M
	aM = rj
	goto o
dl:
	rg = m.G10
	if k5 != rg {
		goto fj
	}
	st = *(*float64)(unsafe.Add(a, uint32(j)+8))
	rh = m.Env.PyFloat_FromDouble(m, base.F64_add(st, float64(1)))
	a = m.M
	aM = rh
	goto o
dm:
	k7 = eZ & 2
	k8 = int32(uint32(eZ) >> 3)
	if k8 == 1 {
		goto fg
	}
	if k8 != 2 {
		goto fk
	}
	sq = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	sr = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	nS = sq<<30 | sr
	if k7 != 0 {
		goto fl
	}
	nT = nS
fm:
	rb = m.Env.PyLong_FromLongLong(m, nT+1)
	a = m.M
	aM = rb
	goto o
fk:
	rc = m.G26
	rd = *(*int32)(unsafe.Add(a, uint32(rc)+48))
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	rf = m.T0[re].(func(*base.Module, int32, int32) int32)(m, j, bu)
	a = m.M
	aM = rf
	goto o
fl:
	nT = 0 - nS
	goto fm
fj:
	ri = m.Env.PyNumber_Add(m, j, bu)
	a = m.M
	aM = ri
	goto o
fh:
	la = 0 - k9
	goto fi
dp:
	le = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < le {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = le + 1
fn:
	e3 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < lf {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = lf + 1
fo:
	rm = m.Env.PyException_GetTraceback(m, aN)
	a = m.M
	bv = aN
	ah = e3
	ai = rm
	goto dq
ds:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(d)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lh {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = lh + 1
fp:
	li = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < li {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = li + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bx
	e4 = 2
	e5 = b + 32
	lj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lj {
		aO = bx
		ar = bw
		di = e4
		dj = e5
		goto O
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lk
	if lk != 0 {
		aO = bx
		ar = bw
		di = e4
		dj = e5
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aO = bx
	ar = bw
	di = e4
	dj = e5
	goto O
eZ:
	rs = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	rt = *(*int32)(unsafe.Add(a, uint32(rs)+84))
	if -1 < rt {
		goto w
	}
	if -1 < lA {
		goto w
	}
	ru = *(*int32)(unsafe.Add(a, uint32(aP)+84))
	if ru&1073741824 == 0 {
		goto w
	}
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(as)+87)))
	if rv&64 == 0 {
		goto w
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aP)+172))
	if e6 == 0 {
		goto fr
	}
	lB = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	if lB < 1 {
		at = dl
		goto v
	}
	e7 = e6 + 16
	lC = lB
fs:
	rw = *(*int32)(unsafe.Add(a, uint32(e7)))
	if rw == as {
		goto az
	}
	lD = lC + -1
	if lD == 0 {
		at = dl
		goto v
	}
	e7 = e7 + 4
	lC = lD
	goto fs
w:
	ry = m.Env.PyErr_GivenExceptionMatches(m, aP, as)
	a = m.M
	e9 = ry
	goto b9
fr:
	e8 = aP
ft:
	if e8 == 0 {
		goto fu
	}
	lE = *(*int32)(unsafe.Add(a, uint32(e8)+128))
	if lE != as {
		e8 = lE
		goto ft
	}
	goto az
fu:
	rx = m.G24
	e9 = base.B2i32(as == rx)
	goto b9
cu:
	aR = x
	aS = ml
	aT = 0
	dv = mm
	goto aB
cv:
	ml = 0
	mm = 975
	goto cu
e0:
	lI = m.Env.PyErr_Occurred(m)
	a = m.M
	if lI == 0 {
		goto fv
	}
	rB = m.G22
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_GivenExceptionMatches(m, lI, rC)
	a = m.M
	if rD == 0 {
		goto cv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fv:
	lJ = Fn4134(m, fa)
	a = m.M
	if lJ == 0 {
		goto cv
	}
	aQ = lJ
	goto cb
cc:
	aR = x
	aS = 0
	aT = mk
	dv = dn
	goto aB
cw:
	if 1073741823 < fc {
		H = dp
		goto aA
	}
	lP = fc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lP
	if lP != 0 {
		H = dp
		goto aA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	H = dp
	goto aA
e1:
	rF = m.G26
	if fb != rF {
		goto fw
	}
	rG = m.G26
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+44))
	rI = m.T0[rH].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	do = rI
cx:
	if do == 0 {
		ml = B
		mm = dn
		goto cu
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(B)))
	dp = do
	fc = rQ
	goto cw
e2:
	lO = lN + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = lO
	dp = B
	fc = lO
	goto cw
fw:
	rJ = m.G10
	if fb == rJ {
		rK = m.G10
		rL = *(*int32)(unsafe.Add(a, uint32(rK)+44))
		rM = m.T0[rL].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		do = rM
		goto cx
	}
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[62])))
	rP = m.Env.PyObject_Format(m, B, rO)
	a = m.M
	do = rP
	goto cx
e3:
	rS = m.G26
	if fd != rS {
		goto fx
	}
	rT = m.G26
	rU = *(*int32)(unsafe.Add(a, uint32(rT)+44))
	rV = m.T0[rU].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	dq = rV
cy:
	if dq == 0 {
		mk = H
		goto cc
	}
	aj = dq
	goto ce
fx:
	rW = m.G10
	if fd == rW {
		rX = m.G10
		rY = *(*int32)(unsafe.Add(a, uint32(rX)+44))
		rZ = m.T0[rY].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		dq = rZ
		goto cy
	}
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[62])))
	r2 = m.Env.PyObject_Format(m, j, r1)
	a = m.M
	dq = r2
	goto cy
e4:
	lY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lY {
		goto cz
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lZ
	if lZ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cz:
	l2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < l2 {
		goto cA
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = l3
	if l3 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ch
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	dr = m.Env.PyObject_VectorcallMethod(m, r8, b, int32(-2147483646), int32(0))
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < l4 {
		goto cB
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = l5
	if l5 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cB:
	l6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < l6 {
		goto cC
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = l7
	if l7 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
cC:
	if dr != 0 {
		goto fy
	}
	mh = 0
	mi = dn
fz:
	mj = 0
	aR = mj
	aS = mh
	aT = mj
	dv = mi
	goto aB
fy:
	l8 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < l8 {
		goto cD
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = l9
	if l9 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cD:
	ma = m.Env.PyThreadState_Get(m)
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	r9 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	by = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if r9 == by {
		goto fA
	}
	sa = m.Env.PyException_SetTraceback(m, x, by)
	a = m.M
fA:
	dt = *(*int32)(unsafe.Add(a, uint32(ma)+88))
	*(*int32)(unsafe.Add(a, uint32(ma)+88)) = x
	if dt == 0 {
		goto aQ
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < mb {
		goto aQ
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = mc
	if mc != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
aQ:
	if ds == 0 {
		goto aR
	}
	md = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < md {
		goto aR
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = me
	if me != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aR:
	if by == 0 {
		goto aS
	}
	mf = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < mf {
		goto aS
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = mg
	if mg != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aS:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du
	mh = du
	mi = 976
	goto fz
e6:
	fe = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < mx {
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = mx + 1
fB:
	cj = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	if cj != 0 {
		goto fC
	}
	ff = 0
cE:
	bz = fe
	bA = ff
	fg = ak
	goto e7
fC:
	my = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < my {
		ff = cj
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = my + 1
	ff = cj
	goto cE
cM:
	mZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if mZ == 0 {
		goto cF
	}
	sh = m.G22
	si = *(*int32)(unsafe.Add(a, uint32(sh)))
	sj = m.Env.PyErr_GivenExceptionMatches(m, mZ, si)
	a = m.M
	if sj != 0 {
		goto fD
	}
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m0
	O = m0
	P = 964
	goto b
cF:
	fi = Fn4134(m, fh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fi
	if fi == 0 {
		goto aZ
	}
	cp = fi
	goto cO
fD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cF
}
func Fn8474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aS, lj, b, ed, lk, cO, ll, bl, cP, ee, ef, lm, ln, lo, eg, bV int32
	var lp, bm, bW, eh, ei, bX, lq, lr, af, ls, lt, bY, cQ, ej, ek, el int32
	var em, en, aT, eo, cR, cS, lu, lv, ag, ep, aU, eq, er, es, et, cT int32
	var eu, ev, ew, cU, aw, lw, cV, ax, lx, ex, cW, ey, cX, ez, ly, aV int32
	var Y, Z, eA, lz, cY, lA, bn, eB, eC, lB, lC, lD, cZ, ah, lE, lF int32
	var bZ, c0, eD, eE, eF, eG, bo, U, eH, eI, eJ, lG, ai, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, d, eT, eU, eV, eW, eX, eY, eZ, lH, e0 int32
	var lI, e1, lJ, e2, e3, e4, b0, e5, e6, e7, e8, e9, b1, fa, fb, aj int32
	var c1, fc, aW, fd, aX, fe, h, aa, ff, lK, c2, lL, bp, fg, fh, lM int32
	var lN, lO, fi, lP, ay, c3, fj, lQ, c4, lR, bq, fk, fl, lS, lT, lU int32
	var c5, br, fm, fn, fo, fp, fq, lV, c6, lW, bs, fr, fs, lX, lY, lZ int32
	var l3, l4, ft, l5, fu, l6, l7, bt, i, fv, l8, fw, l9, fx, ma, mb int32
	var az, b2, mc, md, c7, fy, O, fz, fA, me, mf, n, fB, mg, fC, mh int32
	var fD, mi, mj, f, V, mk, fE, ml, c8, mm, fF, mn, mo, mp, mq, g int32
	var fG, mr, ms, fH, mt, mu, aA, mv, mw, mx, my, fI, fJ, mz, fK, fL int32
	var mA, c9, mB, bu, fM, fN, mC, mD, mE, fO, mF, da, mG, db, dc, bv int32
	var fP, mH, fQ, dd, fR, fS, fT, mI, de, mJ, bw, df, fU, fV, mK, mL int32
	var mM, fW, mN, b3, mO, mP, b4, bx, mQ, fX, fY, dg, mR, mS, I, fZ int32
	var f0, mT, f1, mU, f2, mV, f3, mW, mX, J, mY, f4, mZ, m0, by, f5 int32
	var dh, f6, f7, f8, f9, m1, ga, gb, b5, gc, gd, m2, ge, b6, aB, aC int32
	var gf, m3, m4, bz, di, gg, gh, gi, dj, gj, gk, gl, m5, m6, b7, gm int32
	var gn, gp, gq, m7, m8, gr, m9, dk, na, bA, gs, gt, nb, nc, nd, gu int32
	var ne, dl, nf, bB, gv, ng, gw, gx, gy, gz, b8, nh, ni, r, gA, gB int32
	var nj, gC, nk, gD, nl, gE, nm, nn, aY, no, dm, np, gF, nq, gG, nr int32
	var dn, aD, gH, ns, gI, nt, gJ, nu, nv, gK, b9, gL, gM, aE, gN, gO int32
	var nw, ca, gP, gQ, gR, gS, nx, gT, ny, gU, nz, nA, aF, gV, gW, nB int32
	var nC, gX, gY, gZ, g0, g1, nD, nE, nF, nG, g2, nH, do, nI, bC, g3 int32
	var g4, nJ, nK, nL, g5, nM, dp, nN, aG, nO, g6, nP, g7, nQ, nR, aH int32
	var nS, g8, g9, ha, hb, hc, nT, hd, he, dq, hf, hg, nU, dr, nV, bD int32
	var hh, hi, nW, nX, nY, hj, nZ, ds, n0, n1, n2, n3, hk, cb, aI, n4 int32
	var hl, n5, hm, n6, n7, ab, n8, hn, ho, hp, n9, oa, aZ, bE, hq, hr int32
	var dt, du, hs, ht, cc, cd, aJ, ce, hu, ob, cf, hv, hw, dv, hx, hy int32
	var G, oc, od, hz, oe, hA, of, og, a0, oh, dw, oi, hB, oj, hC, ok int32
	var dx, aK, hD, ol, hE, om, hF, on, oo, hG, cg, hH, hI, aL, hJ, hK int32
	var op, dy, hL, hM, hN, hO, oq, hP, or, hQ, os, ot, aM, hR, hS, hT int32
	var ou, ov, hU, hV, hW, hX, ow, ox, oy, oz, hY, oA, oB, oC, K, bF int32
	var oD, oE, oF, hZ, oG, oH, oI, oJ, oK, oL, P, bG, h0, h1, h2, h3 int32
	var oM, oN, oO, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, a1, h4 int32
	var h5, h6, h7, e, Q, c, R, S, T, h8, h9, oP, dz, oQ, bH, ia int32
	var ib, oR, oS, oT, ic, dA, aN, oU, id, oV, ie, oW, oX, dB, ig, ih int32
	var ii, oY, ij, oZ, cs, o0, ik, o1, il, o2, im, in, o3, io, o4, o5 int32
	var ip, iq, ir, is, it, o6, iu, o7, iv, o8, iw, o9, pa, pb, pc, pd int32
	var pe, pf, pg, ph, pi, dC, pj, ix, pk, iy, iz, iA, pl, iB, iC, iD int32
	var pm, iE, pn, iF, iG, iH, po, iI, pp, iJ, iK, pq, iL, iM, iN, pr int32
	var iO, ps, iP, pt, iQ, pu, pv, pw, px, py, pz, pA, pB, pC, pD, aO int32
	var iR, dD, j, bI, aP, pE, pF, pG, ct, cu, iS, iT, iU, iV, a2, iW int32
	var iX, iY, H, iZ, i0, i1, i2, i3, i4, dE, i5, i6, cv, pH, i7, pI int32
	var i8, pJ, pK, ak, i9, pL, ja, pM, jb, pN, pO, jc, jd, je, jf, pP int32
	var jg, pQ, jh, pR, pS, pT, pU, ji, jj, jk, dF, dG, dH, dI, dJ, dK int32
	var dL, dM, dN, jl, dO, dP, a3, cw, cx, a4, jm, dQ, o, p, q, cy int32
	var al, am, an, ao, ap, aq, ar, as, dR, jn, jo, at, jp, cz, L, l int32
	var pV, pW, pX, pY, jq, pZ, jr, dS, js, dT, dU, jt, ju, dV, jv, p0 int32
	var bJ, jw, dW, dX, jx, p1, jy, dY, a5, p2, p3, p4, cA, dZ, jz, d0 int32
	var jA, p5, jB, d1, jC, p6, jD, bK, d2, p7, cB, jE, jF, p8, p9, cC int32
	var jG, jH, jI, jJ, jK, jL, d3, jM, au, jN, jO, qa, d4, qb, bL, jP int32
	var jQ, qc, qd, qe, jR, W, qf, jS, qg, jT, qh, qi, a6, qj, qk, bM int32
	var bN, jU, jV, d5, d6, jW, jX, av, aQ, cD, cE, jY, bO, jZ, j0, j1 int32
	var j2, j3, j4, bP, j5, j6, j7, X, bQ, cF, j8, j9, ka, ac, kb, ql int32
	var kc, kd, ke, d7, kf, bR, kg, d8, kh, bS, bT, ki, kj, kk, kl, cG int32
	var km, kn, ko, kp, kq, kr, a7, cH, cI, qm, qn, cJ, ks, kt, ku, kv int32
	var kw, kx, d9, aR, ky, cK, kz, kA, kB, kC, bU, kD, kE, ad, ae, kF int32
	var kG, kH, N, s, t, u, v, k, w, x, y, z, A, B, C, D int32
	var E, F, cL, kI, kJ, cM, kK, kL, kM, kN, cN, kO, kP, kQ, a8, a9 int32
	var ba, ea, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, kR, kS, kT, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la int32
	var lb, lc, ld, le, lf, lg int32
	var qo, qp, lh, eb, qq, li, ec, qr float64
	_, _, _, _ = ph, pC, p9, qn
	aS = 0
	lj = m.G0
	b = lj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aS
	ed = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[65])))
	cO = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[66])))
	ll = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, lk, cO, ll)
	a = m.M
	if bl == aS {
		goto bS
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cP {
		bm = bl
		bW = cP
		goto aF
	}
	ee = cP + 1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ee
	bm = bl
	bW = ee
aF:
	if 1073741823 < bW {
		goto aG
	}
	eh = bW + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = eh
	if eh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if l0 != l1 {
		goto aH
	}
	if l0 == bm {
		goto aH
	}
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ei
	bX = 579
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[67])))
	af = Fn8299(m, lr)
	a = m.M
	if af != 0 {
		goto bT
	}
	kF = bX
	kG = 0
	kH = ei
bU:
	N = 0
	s = kF
	t = N
	u = N
	v = N
	k = kG
	w = kH
	x = N
	y = N
	z = N
	A = N
	B = N
	C = N
	D = N
	E = N
	F = N
c:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cL == 0 {
		goto t
	}
	kI = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kI {
		goto t
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kJ
	if kJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
t:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cM == 0 {
		goto u
	}
	kK = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kK {
		goto u
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kL
	if kL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
u:
	if k == 0 {
		goto v
	}
	kM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kM {
		goto v
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kN
	if kN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cN == 0 {
		goto w
	}
	kO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kO {
		goto w
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kP
	if kP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
w:
	kQ = m.G1
	Fn8325(m, kQ+59692, s, kQ+2515)
	a = m.M
	a8 = t
	a9 = u
	ba = v
	ea = 0
	bb = w
	bc = x
	bd = y
	be = z
	bf = A
	bg = B
	bh = C
	bi = D
	bj = E
	bk = F
aI:
	if ba == 0 {
		goto x
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kR {
		goto x
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kS
	if kS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
x:
	if bc == 0 {
		goto y
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < kT {
		goto y
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = kU
	if kU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
y:
	if bh == 0 {
		goto z
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kV {
		goto z
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kW
	if kW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
z:
	if a9 == 0 {
		goto A
	}
	kX = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < kX {
		goto A
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kY
	if kY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
A:
	if bd == 0 {
		goto B
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < kZ {
		goto B
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = k0
	if k0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
B:
	if bj == 0 {
		goto C
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < k1 {
		goto C
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = k2
	if k2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
C:
	if be == 0 {
		goto D
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < k3 {
		goto D
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = k4
	if k4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
D:
	if bg == 0 {
		goto E
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < k5 {
		goto E
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = k6
	if k6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
E:
	if a8 == 0 {
		goto F
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < k7 {
		goto F
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = k8
	if k8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
F:
	if bi == 0 {
		goto G
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < k9 {
		goto G
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = la
	if la != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
G:
	if bk == 0 {
		goto H
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lb {
		goto H
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lc
	if lc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
H:
	if bf == 0 {
		goto I
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ld {
		goto I
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = le
	if le != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
I:
	if bb == 0 {
		goto J
	}
	lf = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lf {
		goto J
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lg
	if lg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
J:
	m.G0 = b + 80
	return ea
e:
	kF = ad
	kG = ae
	kH = 0
	goto bU
bS:
	ef = m.Env.PyErr_Occurred(m)
	a = m.M
	if ef == 0 {
		goto aJ
	}
	lm = m.G22
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_GivenExceptionMatches(m, ef, ln)
	a = m.M
	if lo != 0 {
		goto bV
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eg
	ad = 578
	ae = eg
	goto e
aJ:
	bV = Fn8328(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	if bV != 0 {
		goto bW
	}
	ad = 578
	ae = 0
	goto e
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
bW:
	lp = *(*int32)(unsafe.Add(a, uint32(bV)))
	bm = bV
	bW = lp
	goto aF
aH:
	cU = b + 36
	aw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	cV = lw
bX:
	ax = *(*int32)(unsafe.Add(a, uint32(cV)))
	if ax == 0 {
		goto bY
	}
	lx = m.G5
	if ax != lx {
		goto bZ
	}
bY:
	ex = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if ex != 0 {
		cV = ex
		goto bX
	}
	cW = 0
	aV = cW
	Y = cW
	Z = cW
b0:
	eA = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[65])))
	cY = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[68])))
	lA = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, lz, cY, lA)
	a = m.M
	if bn == 0 {
		goto b1
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eB {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eB + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bn
	ah = bn
b3:
	lE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	lF = m.G12
	if lE == lF {
		goto b4
	}
	bo = ah
	U = 0
	eH = b + 32 | 4
	eI = -2147483647
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	eJ = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lG
	ai = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if ai == 0 {
		goto b6
	}
	eK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eK {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eK + 1
b7:
	eL = m.Env.PyObject_Vectorcall(m, bo, eH, eI, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eL
	if U == 0 {
		goto K
	}
	eM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eM {
		goto K
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eN
	if eN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	eO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eO {
		goto aK
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eP
	if eP != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eQ {
		goto aL
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eR
	if eR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aL:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eS
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eL == eS {
		goto b8
	}
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eT
	if Y == eT {
		goto L
	}
	eU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eU {
		goto L
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eV
	if eV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
L:
	if aV == 0 {
		goto M
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto M
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
M:
	if Z == 0 {
		goto N
	}
	eY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eY {
		goto N
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eZ
	if eZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
N:
	lH = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[71])))
	lI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(lI)+72))
	if e1 == 0 {
		goto b9
	}
	lJ = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, d, e0)
	a = m.M
	ay = lJ
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	c3 = 0
	if ay == c3 {
		cz = c3
		goto n
	}
	fj = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[65])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[72])))
	lR = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, lQ, c4, lR)
	a = m.M
	if bq == 0 {
		goto cb
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fk {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fk + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	br = bq
cd:
	fm = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fm {
		goto aM
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = fn
	if fn != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fo = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fo {
		goto aN
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fp
	if fp != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aN:
	if ay != br {
		goto ce
	}
	fq = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[65])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[73])))
	lW = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bs = m.Env.X_PyDict_GetItem_KnownHash(m, lV, c6, lW)
	a = m.M
	if bs == 0 {
		goto cf
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fr {
		i = bs
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = fr + 1
	i = bs
aO:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fv
	l8 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[74])))
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(l9)+72))
	if fx == fv {
		goto cg
	}
	ma = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, d, fw)
	a = m.M
	az = ma
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if az != 0 {
		goto ci
	}
	fy = 0
cj:
	O = 0
	s = 599
	t = O
	u = O
	v = d
	k = fy
	w = O
	x = i
	y = O
	z = O
	A = O
	B = O
	C = O
	D = O
	E = O
	F = O
	goto c
bT:
	ls = *(*int32)(unsafe.Add(a, uint32(af)+4))
	lt = m.G12
	if ls == lt {
		goto ck
	}
	en = b + 36
	aT = af
	eo = -2147483647
	cR = 0
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cR
	cS = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lv
	ag = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	if ag == 0 {
		ad = bX
		ae = aT
		goto e
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ep {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ep + 1
cm:
	aU = m.Env.PyObject_Vectorcall(m, aT, en, eo, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	Fn8281(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eq {
		goto aP
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = er
	if er != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < es {
		goto aQ
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = et
	if et != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aQ:
	cT = 0
	if aU == cT {
		ad = bX
		ae = cT
		goto e
	}
	eu = 0
	Fn8359(m, aU, eu, eu)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ev {
		goto aR
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ew
	if ew != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ad = bX
	ae = cT
	goto e
ck:
	bY = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ej {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ej + 1
cn:
	ek = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ek {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ek + 1
co:
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < el {
		goto aS
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = em
	if em != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aS:
	en = b + 32
	aT = cQ
	eo = 2
	cR = bY
	goto cl
bZ:
	ey = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ey {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ey + 1
cp:
	cX = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ez {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ez + 1
cq:
	ly = m.Env.PyException_GetTraceback(m, ax)
	a = m.M
	aV = ax
	Y = cX
	Z = ly
	goto b0
o:
	ky = *(*int32)(unsafe.Add(a, uint32(aw)+92))
	cK = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = aV
	if cK == 0 {
		goto O
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kz {
		goto O
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kA
	if kA != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
O:
	if Y == 0 {
		goto P
	}
	kB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kB {
		goto P
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kC
	if kC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	bU = 0
	if Z == bU {
		ad = aR
		ae = bU
		goto e
	}
	kD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kD {
		ad = aR
		ae = bU
		goto e
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kE
	if kE != 0 {
		ad = aR
		ae = bU
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	ad = aR
	ae = bU
	goto e
Q:
	if h == l {
		cB = 1
		goto R
	}
	pV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+84))
	if -1 < pW {
		goto S
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if pX&64 == 0 {
		goto S
	}
	pY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(pY)+84))
	if -1 < jq {
		goto aT
	}
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if pZ&64 == 0 {
		goto aT
	}
	jr = 1
	if h == l {
		bJ = jr
		goto k
	}
	dS = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if dS == 0 {
		goto cr
	}
	js = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	if 1 <= js {
		goto cs
	}
	jw = 0
ct:
	cB = jw
R:
	jE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jE {
		goto aU
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jF
	if jF != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aU:
	if aj == 0 {
		goto aV
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if p8 == aa {
		goto aV
	}
	p9 = m.Env.PyException_SetTraceback(m, aj, aa)
	a = m.M
aV:
	cC = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	*(*int32)(unsafe.Add(a, uint32(aw)+88)) = aj
	if cC == 0 {
		goto T
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jG {
		goto T
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jH
	if jH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
T:
	if h == 0 {
		goto U
	}
	jI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jI {
		goto U
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jJ
	if jJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
U:
	if aa == 0 {
		goto V
	}
	jK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jK {
		goto V
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jL
	if jL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d3
	if cB != 0 {
		goto cu
	}
	aR = 586
	goto o
b9:
	lP = m.Env.PyObject_GetAttr(m, d, e0)
	a = m.M
	ay = lP
	goto ca
f:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b1 == 0 {
		goto W
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fa {
		goto W
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = fb
	if fb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
W:
	aj = *(*int32)(unsafe.Add(a, uint32(aw)+88))
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+88)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	if aj != 0 {
		goto cv
	}
	fc = 0
	h = fc
	aa = fc
X:
	ff = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[65])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[78])))
	lL = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, lK, c2, lL)
	a = m.M
	if bp == 0 {
		goto cw
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fg {
		l = bp
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = fg + 1
	l = bp
	goto Q
aW:
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	goto f
b6:
	if U == 0 {
		goto f
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e7 {
		goto f
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e8
	if e8 != 0 {
		goto f
	}
	e9 = U
	goto aW
h:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e4
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b0 == e4 {
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < e5 {
		goto f
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = e6
	if e6 == 0 {
		e9 = b0
		goto aW
	}
	goto f
b1:
	eC = m.Env.PyErr_Occurred(m)
	a = m.M
	if eC == 0 {
		goto aX
	}
	lB = m.G22
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_GivenExceptionMatches(m, eC, lC)
	a = m.M
	if lD != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto h
aX:
	cZ = Fn8328(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	if cZ == 0 {
		goto h
	}
	ah = cZ
	goto b3
cx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
b4:
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eD {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eD + 1
cy:
	eE = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eE {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eE + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	eF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eF {
		goto aY
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eG
	if eG != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aY:
	bo = bZ
	U = c0
	eH = b + 32
	eI = 2
	goto b5
b8:
	if d == 0 {
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e2 {
		goto h
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = e3
	if e3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto h
cv:
	aW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	fd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fd {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fd + 1
cA:
	aX = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aX
	if aX == 0 {
		h = aW
		aa = 0
		goto X
	}
	fe = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fe {
		h = aW
		aa = aX
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fe + 1
	h = aW
	aa = aX
	goto X
cw:
	fh = m.Env.PyErr_Occurred(m)
	a = m.M
	if fh == 0 {
		goto aZ
	}
	lM = m.G22
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_GivenExceptionMatches(m, fh, lN)
	a = m.M
	if lO != 0 {
		goto cB
	}
	aR = 591
	goto o
aZ:
	fi = Fn8328(m, c2)
	a = m.M
	if fi != 0 {
		l = fi
		goto Q
	}
	aR = 591
	goto o
cB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
n:
	L = 0
	s = 598
	t = L
	u = L
	v = d
	k = cz
	w = L
	x = L
	y = L
	z = L
	A = L
	B = L
	C = L
	D = L
	E = L
	F = L
	goto c
a0:
	jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jp
	cz = jp
	goto n
cb:
	fl = m.Env.PyErr_Occurred(m)
	a = m.M
	if fl == 0 {
		goto cC
	}
	lS = m.G22
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, fl, lT)
	a = m.M
	if lU == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	c5 = Fn8328(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c5
	if c5 == 0 {
		cz = c3
		goto n
	}
	br = c5
	goto cd
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	if bt != 0 {
		i = bt
		goto aO
	}
	cz = 0
	goto n
ce:
	l4 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[71])))
	l5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fu == 0 {
		goto cD
	}
	l6 = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, d, ft)
	a = m.M
	bt = l6
	goto Y
cf:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto cE
	}
	lX = m.G22
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, fs, lY)
	a = m.M
	if lZ == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	l3 = Fn8328(m, c6)
	a = m.M
	bt = l3
	goto Y
cD:
	l7 = m.Env.PyObject_GetAttr(m, d, ft)
	a = m.M
	bt = l7
	goto Y
cg:
	mb = m.Env.PyObject_GetAttr(m, d, fw)
	a = m.M
	az = mb
	goto ch
cF:
	fz = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < fz {
		goto a1
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fA
	if fA != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
a1:
	me = m.G17
	mf = m.G18
	if c7 == 1 {
		goto cG
	}
	n = me
cH:
	fB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fB {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = fB + 1
cI:
	mg = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[79])))
	mh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(mh)+72))
	if fD == 0 {
		goto cJ
	}
	mi = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, d, fC)
	a = m.M
	f = mi
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	if f != 0 {
		goto cL
	}
	V = 0
	s = 600
	t = V
	u = V
	v = d
	k = b2
	w = V
	x = i
	y = V
	z = V
	A = V
	B = V
	C = n
	D = V
	E = V
	F = V
	goto c
ci:
	b2 = 0
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[80])))
	c7 = m.Env.PySequence_Contains(m, az, md)
	a = m.M
	if b2 <= c7 {
		goto cF
	}
	fy = b2
	goto cj
cG:
	n = mf
	goto cH
cJ:
	mj = m.Env.PyObject_GetAttr(m, d, fC)
	a = m.M
	f = mj
	goto cK
cL:
	mk = m.G5
	fE = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < fE {
		goto cM
	}
	ml = m.G5
	*(*int32)(unsafe.Add(a, uint32(ml))) = fE + 1
cM:
	c8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c8
	mm = m.G5
	if c8 == 0 {
		jn = b2
		jo = mm
		goto a2
	}
	fF = 0
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[81])))
	mp = m.Env.PyDict_SetItem(m, c8, mo, i)
	a = m.M
	mq = m.G5
	if mp < fF {
		jn = fF
		jo = mq
		goto a2
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fG
	if c7 != 1 {
		goto a3
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[82])))
	fH = m.G18
	mt = m.Env.PyDict_SetItem(m, g, ms, fH)
	a = m.M
	mu = m.G5
	if 0 <= mt {
		goto a3
	}
	aA = 0
	s = 608
	t = aA
	u = f
	v = d
	k = fG
	w = aA
	x = i
	y = mu
	z = aA
	A = aA
	B = aA
	C = fH
	D = aA
	E = g
	F = aA
	goto c
a2:
	at = 0
	s = 606
	t = at
	u = f
	v = d
	k = jn
	w = at
	x = i
	y = jo
	z = at
	A = at
	B = at
	C = n
	D = at
	E = at
	F = at
	goto c
a3:
	mv = m.G18
	if f == mv {
		goto a4
	}
	mw = m.G17
	if f == mw {
		goto a4
	}
	mx = m.G5
	if f != mx {
		goto cN
	}
a4:
	my = m.G18
	fK = base.B2i32(f == my)
cO:
	if fK != 0 {
		goto Z
	}
	fL = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[65])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[83])))
	mB = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, mA, c9, mB)
	a = m.M
	if bu == 0 {
		goto cP
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fM {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fM + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	bv = bu
cR:
	fP = m.Env.PyObject_IsInstance(m, l1, bv)
	a = m.M
	mH = m.G5
	fQ = 0
	dd = 613
	if fP == -1 {
		o = dd
		p = fQ
		q = mH
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fR {
		goto a5
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fS
	if fS != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
a5:
	if fP == 0 {
		goto Z
	}
	fT = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[65])))
	de = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[83])))
	mJ = *(*int32)(unsafe.Add(a, uint32(de)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, mI, de, mJ)
	a = m.M
	if bw == 0 {
		goto cS
	}
	df = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < df {
		b4 = df
		bx = bw
		goto a6
	}
	fU = df + 1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fU
	b4 = fU
	bx = bw
a6:
	mQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1073741823 < b4 {
		goto a7
	}
	fX = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = fX
	if fX != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a7:
	if mQ == bx {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	fY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fY {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fY + 1
cT:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dg
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	I = m.Env.PyObject_VectorcallMethod(m, mS, b+32, int32(-2147483647), dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	fZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fZ {
		goto a8
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f0
	if f0 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mT = m.G5
	if I != 0 {
		goto cU
	}
	o = 614
	p = dg
	q = mT
a:
	cy = 0
	al = o
	am = f
	an = p
	ao = cy
	ap = q
	aq = cy
	ar = cy
	as = cy
g:
	dR = 0
	s = al
	t = dR
	u = am
	v = d
	k = an
	w = ao
	x = i
	y = ap
	z = dR
	A = aq
	B = dR
	C = n
	D = ar
	E = g
	F = as
	goto c
a9:
	dQ = 0
	a8 = aB
	a9 = f
	ba = d
	ea = I
	bb = gp
	bc = i
	bd = jm
	be = I
	bf = dQ
	bg = aC
	bh = n
	bi = dQ
	bj = g
	bk = dQ
	goto aI
p:
	a4 = 0
	s = cw
	t = a4
	u = f
	v = d
	k = cx
	w = a4
	x = i
	y = aY
	z = a4
	A = a4
	B = a4
	C = n
	D = r
	E = g
	F = a4
	goto c
aa:
	a3 = 0
	s = dO
	t = a3
	u = ca
	v = d
	k = dP
	w = a3
	x = i
	y = aY
	z = a3
	A = a3
	B = a3
	C = n
	D = r
	E = g
	F = a3
	goto c
b:
	al = 645
	am = e
	an = 0
	ao = Q
	ap = c
	aq = R
	ar = S
	as = T
	goto g
ab:
	jl = 0
	s = dF
	t = jl
	u = dG
	v = d
	k = dH
	w = dI
	x = i
	y = dJ
	z = dK
	A = dL
	B = jl
	C = n
	D = dM
	E = g
	F = dN
	goto c
Z:
	gr = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[65])))
	dk = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[83])))
	na = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, m9, dk, na)
	a = m.M
	if bA == 0 {
		goto cV
	}
	gs = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gs {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gs + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bA
	bB = bA
cX:
	gv = m.Env.PyObject_IsInstance(m, l1, bB)
	a = m.M
	ng = m.G5
	if gv == -1 {
		gC = ng
		goto ba
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gw {
		goto bb
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gx
	if gx != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bb:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gy
	if gv == gy {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l1
	gz = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gz {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gz + 1
cZ:
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b8
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	r = m.Env.PyObject_VectorcallMethod(m, ni, b+32, int32(-2147483647), b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	gA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gA {
		goto bc
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = gB
	if gB != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	nj = m.G5
	if r != 0 {
		goto c0
	}
	o = 621
	p = b8
	q = nj
	goto a
ac:
	o = 613
	p = db
	q = dc
	goto a
cN:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	mz = m.G5
	if fJ < fI {
		db = fI
		dc = mz
		goto ac
	}
	fK = fJ
	goto cO
cP:
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		goto bd
	}
	mC = m.G22
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, fN, mD)
	a = m.M
	if mE != 0 {
		goto c1
	}
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fO
	mF = m.G5
	db = fO
	dc = mF
	goto ac
bd:
	da = Fn8328(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = da
	mG = m.G5
	if da != 0 {
		bv = da
		goto cR
	}
	db = 0
	dc = mG
	goto ac
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
cS:
	fV = m.Env.PyErr_Occurred(m)
	a = m.M
	if fV == 0 {
		goto be
	}
	mK = m.G22
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	mM = m.Env.PyErr_GivenExceptionMatches(m, fV, mL)
	a = m.M
	if mM != 0 {
		goto c2
	}
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fW
	mN = m.G5
	o = dd
	p = fW
	q = mN
	goto a
be:
	b3 = Fn8328(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b3
	mO = m.G5
	if b3 == 0 {
		o = dd
		p = fQ
		q = mO
		goto a
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = mP
	bx = b3
	goto a6
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto be
cU:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f1
	mU = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[85])))
	mV = *(*int32)(unsafe.Add(a, uint32(I)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if f3 == f1 {
		goto c3
	}
	mW = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, I, f2)
	a = m.M
	J = mW
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	mY = m.G5
	if J != 0 {
		goto c5
	}
	ga = 0
	gb = mY
c6:
	b5 = 0
	dF = 615
	dG = f
	dH = ga
	dI = b5
	dJ = gb
	dK = I
	dL = b5
	dM = b5
	dN = b5
	goto ab
c3:
	mX = m.Env.PyObject_GetAttr(m, I, f2)
	a = m.M
	J = mX
	goto c4
c7:
	gc = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gc {
		goto bf
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gd
	if gd != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	m2 = m.Env.PyDict_Size(m, g)
	a = m.M
	ge = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ge {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ge + 1
c8:
	b6 = 0
	Fn8281(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	aB = b6
	aC = b6
c9:
	gf = 1
	m3 = Fn8457(m, g, m2, b+32, b+68, b+72, gf)
	a = m.M
	m4 = m.G5
	bz = 0
	switch m3 + gf {
	case 0:
		s = 616
		t = aB
		u = f
		v = d
		k = bz
		w = bz
		x = i
		y = m4
		z = I
		A = bz
		B = aC
		C = n
		D = bz
		E = g
		F = bz
		goto c
	case 1:
		goto da
	default:
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC == 0 {
		goto ad
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gg {
		goto ad
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = gh
	if gh != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ad:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gi
	dj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB == gi {
		goto ae
	}
	gj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gj {
		goto ae
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gk
	if gk != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ae:
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gl
	m5 = m.Env.PyObject_SetAttr(m, I, di, dj)
	a = m.M
	m6 = m.G5
	if m5 != -1 {
		aB = dj
		aC = di
		goto c9
	}
	b7 = 0
	s = 617
	t = dj
	u = f
	v = d
	k = gl
	w = b7
	x = i
	y = m6
	z = I
	A = b7
	B = di
	C = n
	D = b7
	E = g
	F = b7
	goto c
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	f4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f4 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = f4 + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	by = m.Env.PyObject_VectorcallMethod(m, m0, b+32, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = by
	f5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if f5 < 1073741824 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
af:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f9
	m1 = m.G5
	if by != 0 {
		goto c7
	}
	ga = f9
	gb = m1
	goto c6
dc:
	dh = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dh
	if dh == 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f7 = dh
de:
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f8
	if f8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto af
dd:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f6 {
		goto af
	}
	f7 = f6
	goto de
da:
	gm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gm {
		goto bg
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gn
	if gn != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bg:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(I)))
	m7 = m.G5
	if 1073741823 < gq {
		jm = m7
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = gq + 1
	m8 = m.G5
	jm = m8
	goto a9
ag:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h8
	h9 = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[65])))
	dz = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[83])))
	oQ = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, oP, dz, oQ)
	a = m.M
	if bH == h8 {
		goto df
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ia {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ia + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	aN = bH
dh:
	oU = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[87])))
	oV = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(oV)+72))
	if ie == 0 {
		goto di
	}
	oW = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, aN, id)
	a = m.M
	dB = oW
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	ig = 644
	if dB != 0 {
		goto dk
	}
	al = ig
	am = e
	an = 0
	ao = Q
	ap = c
	aq = R
	ar = S
	as = T
	goto g
bh:
	h7 = 0
	e = ca
	Q = h6
	c = aY
	R = h7
	S = r
	T = h7
	goto ag
cY:
	g2 = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[65])))
	do = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[88])))
	nI = *(*int32)(unsafe.Add(a, uint32(do)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, nH, do, nI)
	a = m.M
	if bC == 0 {
		goto dl
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < g3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = g3 + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	aG = bC
dn:
	nO = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[89])))
	nP = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(nP)+72))
	if g7 == 0 {
		goto do
	}
	nQ = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, aG, g6)
	a = m.M
	aH = nQ
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	nS = m.G5
	g8 = 629
	if aH == 0 {
		h4 = g8
		h5 = nS
		goto bi
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g9 {
		goto bj
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ha
	if ha != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bj:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hb
	hc = m.Env.PyObject_IsInstance(m, l1, aH)
	a = m.M
	nT = m.G5
	if hc == -1 {
		o = g8
		p = hb
		q = nT
		goto a
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hd {
		goto bk
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = he
	if he != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bk:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dq
	if hc == dq {
		goto dq
	}
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hf
	hg = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[65])))
	dr = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[83])))
	nV = *(*int32)(unsafe.Add(a, uint32(dr)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, nU, dr, nV)
	a = m.M
	if bD == hf {
		goto dr
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hh {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hh + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	aI = bD
dt:
	n4 = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[90])))
	n5 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if hm == 0 {
		goto du
	}
	n6 = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, aI, hl)
	a = m.M
	ab = n6
dv:
	n8 = m.G5
	hn = 630
	if ab == 0 {
		h4 = hn
		h5 = n8
		goto bi
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ho {
		goto bl
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hp
	if hp != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	oa = m.G12
	if n9 == oa {
		goto dw
	}
	cc = 0
	cd = cU
	aJ = ab
	ce = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cc
	hu = 0
	ob = Fn8310(m, aJ, cd, ce, hu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ob
	cf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cf == hu {
		goto ai
	}
	hv = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < hv {
		goto ai
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = hw
	if hw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
ai:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dv
	hx = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hx {
		goto bm
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hy
	if hy != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bm:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oc = m.G5
	if G == 0 {
		o = hn
		p = dv
		q = oc
		goto a
	}
	od = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[79])))
	oe = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(oe)+72))
	if hA == 0 {
		goto dx
	}
	of = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, G, hz)
	a = m.M
	a0 = of
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	oh = m.G5
	if a0 != 0 {
		goto dz
	}
	dw = 0
	al = 631
	am = f
	an = dv
	ao = dw
	ap = oh
	aq = dw
	ar = dw
	as = G
	goto g
c0:
	nk = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[79])))
	nl = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if gE == 0 {
		goto dA
	}
	nm = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, r, gD)
	a = m.M
	aY = nm
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	no = m.G5
	if aY != 0 {
		goto dC
	}
	dm = 0
	al = 622
	am = f
	an = b8
	ao = dm
	ap = no
	aq = dm
	ar = r
	as = dm
	goto g
ba:
	o = 620
	p = 0
	q = gC
	goto a
cV:
	gt = m.Env.PyErr_Occurred(m)
	a = m.M
	if gt == 0 {
		goto bn
	}
	nb = m.G22
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, gt, nc)
	a = m.M
	if nd != 0 {
		goto dD
	}
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gu
	ne = m.G5
	o = 620
	p = gu
	q = ne
	goto a
bn:
	dl = Fn8328(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dl
	nf = m.G5
	if dl == 0 {
		gC = nf
		goto ba
	}
	bB = dl
	goto cX
dD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
dA:
	nn = m.Env.PyObject_GetAttr(m, r, gD)
	a = m.M
	aY = nn
	goto dB
dC:
	np = m.G5
	gF = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < gF {
		goto bo
	}
	nq = m.G5
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = gG
	if gG != 0 {
		goto bo
	}
	nr = m.G5
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
bo:
	dn = 0
	aD = m.Env.PyList_New(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	gH = 623
	if aD == dn {
		cw = gH
		cx = dn
		goto p
	}
	ns = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[79])))
	nt = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if gJ == 0 {
		goto dE
	}
	nu = m.T0[gJ].(func(*base.Module, int32, int32, int32) int32)(m, r, gI, aD)
	a = m.M
	gK = nu
dF:
	b9 = 0
	if gK < b9 {
		cw = gH
		cx = b9
		goto p
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gL {
		goto bp
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gM
	if gM != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bp:
	aE = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	gN = 624
	if aE == 0 {
		cw = gN
		cx = b9
		goto p
	}
	gO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gO {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = gO + 1
dG:
	nw = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(nw))) = r
	ca = m.Env.PyNumber_Add(m, f, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ca
	if ca == 0 {
		cw = gN
		cx = b9
		goto p
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gP {
		goto bq
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gQ
	if gQ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gR {
		goto br
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gS
	if gS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
br:
	nx = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[74])))
	ny = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if gU == 0 {
		goto dH
	}
	nz = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, d, gT)
	a = m.M
	aF = nz
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	gV = 625
	if aF != 0 {
		goto dJ
	}
	dO = gV
	dP = 0
	goto aa
dE:
	nv = m.Env.PyObject_SetAttr(m, r, gI, aD)
	a = m.M
	gK = nv
	goto dF
dH:
	nA = m.Env.PyObject_GetAttr(m, d, gT)
	a = m.M
	aF = nA
	goto dI
dJ:
	gW = 0
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[91])))
	gX = m.Env.PySequence_Contains(m, aF, nC)
	a = m.M
	if gX < gW {
		dO = gV
		dP = gW
		goto aa
	}
	gY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gY {
		goto bs
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gZ
	if gZ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bs:
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g0
	if gX != 1 {
		h6 = g0
		goto bh
	}
	g1 = 0
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[91])))
	nF = m.G18
	nG = m.Env.PyDict_SetItem(m, g, nE, nF)
	a = m.M
	if !(nG < g1) {
		h6 = 0
		goto bh
	}
	dO = 628
	dP = g1
	goto aa
dl:
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto bt
	}
	nJ = m.G22
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)))
	nL = m.Env.PyErr_GivenExceptionMatches(m, g4, nK)
	a = m.M
	if nL != 0 {
		goto dK
	}
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g5
	nM = m.G5
	o = 629
	p = g5
	q = nM
	goto a
bt:
	dp = Fn8328(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dp
	nN = m.G5
	if dp != 0 {
		aG = dp
		goto dn
	}
	o = 629
	p = 0
	q = nN
	goto a
dK:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bt
do:
	nR = m.Env.PyObject_GetAttr(m, aG, g6)
	a = m.M
	aH = nR
	goto dp
bi:
	o = h4
	p = 0
	q = h5
	goto a
dq:
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[92])))
	n3 = m.Env.PyDict_SetItem(m, g, n2, l1)
	a = m.M
	hk = m.G5
	if n3 < 0 {
		goto dL
	}
	cb = 0
	e = f
	Q = cb
	c = hk
	R = cb
	S = cb
	T = cb
	goto ag
dr:
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi == 0 {
		goto bu
	}
	nW = m.G22
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	nY = m.Env.PyErr_GivenExceptionMatches(m, hi, nX)
	a = m.M
	if nY != 0 {
		goto dM
	}
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hj
	nZ = m.G5
	o = 630
	p = hj
	q = nZ
	goto a
bu:
	ds = Fn8328(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ds
	n0 = m.G5
	if ds != 0 {
		aI = ds
		goto dt
	}
	o = 630
	p = 0
	q = n0
	goto a
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dL:
	o = 642
	p = dq
	q = hk
	goto a
du:
	n7 = m.Env.PyObject_GetAttr(m, aI, hl)
	a = m.M
	ab = n7
	goto dv
dw:
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aZ
	bE = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hq {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hq + 1
dN:
	hr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hr {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = hr + 1
dO:
	dt = 2
	du = b + 32
	hs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hs {
		cc = aZ
		cd = du
		aJ = bE
		ce = dt
		goto ah
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ht
	if ht != 0 {
		cc = aZ
		cd = du
		aJ = bE
		ce = dt
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	cc = aZ
	cd = du
	aJ = bE
	ce = dt
	goto ah
dx:
	og = m.Env.PyObject_GetAttr(m, G, hz)
	a = m.M
	a0 = og
	goto dy
dz:
	oi = m.G5
	hB = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < hB {
		goto bv
	}
	oj = m.G5
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(oj))) = hC
	if hC != 0 {
		goto bv
	}
	ok = m.G5
	m.Env.X_Py_Dealloc(m, ok)
	a = m.M
bv:
	dx = 0
	aK = m.Env.PyList_New(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	hD = 632
	if aK == dx {
		cq = hD
		cr = dx
		goto q
	}
	ol = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[79])))
	om = *(*int32)(unsafe.Add(a, uint32(G)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(om)+76))
	if hF == 0 {
		goto dP
	}
	on = m.T0[hF].(func(*base.Module, int32, int32, int32) int32)(m, G, hE, aK)
	a = m.M
	hG = on
dQ:
	cg = 0
	if hG < cg {
		cq = hD
		cr = cg
		goto q
	}
	hH = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hH {
		goto bw
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hI
	if hI != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bw:
	aL = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	hJ = 633
	if aL == 0 {
		cq = hJ
		cr = cg
		goto q
	}
	hK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hK {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hK + 1
dR:
	op = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	*(*int32)(unsafe.Add(a, uint32(op))) = G
	dy = m.Env.PyNumber_Add(m, f, aL)
	a = m.M
	if dy == 0 {
		cq = hJ
		cr = cg
		goto q
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hL {
		goto bx
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hM
	if hM != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hN {
		goto by
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hO
	if hO != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
by:
	oq = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[74])))
	or = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hQ = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if hQ == 0 {
		goto dS
	}
	os = m.T0[hQ].(func(*base.Module, int32, int32) int32)(m, d, hP)
	a = m.M
	aM = os
dT:
	hR = 634
	if aM != 0 {
		goto dU
	}
	hS = 0
	ci = hR
	cj = hS
	ck = hS
aj:
	cl = ci
	cm = cj
	cn = ck
	co = 0
ak:
	cp = 0
	s = cl
	t = cp
	u = dy
	v = d
	k = cm
	w = cn
	x = i
	y = a0
	z = cp
	A = co
	B = cp
	C = n
	D = cp
	E = g
	F = G
	goto c
q:
	a1 = 0
	s = cq
	t = a1
	u = f
	v = d
	k = cr
	w = a1
	x = i
	y = a0
	z = a1
	A = a1
	B = a1
	C = n
	D = a1
	E = g
	F = G
	goto c
dP:
	oo = m.Env.PyObject_SetAttr(m, G, hE, aK)
	a = m.M
	hG = oo
	goto dQ
dS:
	ot = m.Env.PyObject_GetAttr(m, d, hP)
	a = m.M
	aM = ot
	goto dT
dU:
	hT = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[91])))
	hU = m.Env.PySequence_Contains(m, aM, ov)
	a = m.M
	if hU < hT {
		ci = hR
		cj = aM
		ck = hT
		goto aj
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hV {
		goto bz
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hW
	if hW != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bz:
	if hU != 1 {
		goto dV
	}
	hX = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[91])))
	oy = m.G18
	oz = m.Env.PyDict_SetItem(m, g, ox, oy)
	a = m.M
	if !(hX <= oz) {
		ci = 635
		cj = hX
		ck = 0
		goto aj
	}
dV:
	hY = 0
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[93])))
	oC = m.G5
	K = Fn8456(m, l1, oB, oC)
	a = m.M
	if K == 0 {
		ci = 636
		cj = hY
		ck = 0
		goto aj
	}
	bF = *(*int32)(unsafe.Add(a, uint32(K)))
	if bF < 1073741824 {
		goto dW
	}
	oD = m.G5
	if K != oD {
		goto al
	}
am:
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[94])))
	oL = m.G5
	P = Fn8456(m, l1, oK, oL)
	a = m.M
	if P != 0 {
		goto dX
	}
	cl = 638
	cm = hY
	cn = 0
	co = K
	goto ak
al:
	hZ = 0
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[93])))
	oI = m.Env.PyDict_SetItem(m, g, oH, K)
	a = m.M
	if hZ <= oI {
		goto am
	}
	cl = 637
	cm = 0
	cn = hZ
	co = K
	goto ak
dW:
	*(*int32)(unsafe.Add(a, uint32(K))) = bF + 1
	if bF == 1073741823 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bF
	if bF != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	oE = m.G5
	if K == oE {
		goto am
	}
	goto al
bA:
	oF = m.G5
	if K == oF {
		goto am
	}
	goto al
dX:
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if bG < 1073741824 {
		goto dY
	}
	h0 = m.G5
	if P != h0 {
		goto an
	}
	ch = h0
ao:
	e = dy
	Q = ch
	c = a0
	R = K
	S = 0
	T = G
	goto ag
an:
	h3 = 0
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[94])))
	oO = m.Env.PyDict_SetItem(m, g, oN, P)
	a = m.M
	if oO < h3 {
		goto dZ
	}
	ch = P
	goto ao
dY:
	*(*int32)(unsafe.Add(a, uint32(P))) = bG + 1
	if bG == 1073741823 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	h1 = m.G5
	if P == h1 {
		ch = h1
		goto ao
	}
	goto an
bB:
	h2 = m.G5
	if P == h2 {
		ch = h2
		goto ao
	}
	goto an
dZ:
	cl = 639
	cm = h3
	cn = P
	co = K
	goto ak
df:
	ib = m.Env.PyErr_Occurred(m)
	a = m.M
	if ib == 0 {
		goto bC
	}
	oR = m.G22
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	oT = m.Env.PyErr_GivenExceptionMatches(m, ib, oS)
	a = m.M
	if oT != 0 {
		goto d0
	}
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ic
	al = 644
	am = e
	an = ic
	ao = Q
	ap = c
	aq = R
	ar = S
	as = T
	goto g
bC:
	dA = Fn8328(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dA
	if dA != 0 {
		aN = dA
		goto dh
	}
	al = 644
	am = e
	an = 0
	ao = Q
	ap = c
	aq = R
	ar = S
	as = T
	goto g
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bC
di:
	oX = m.Env.PyObject_GetAttr(m, aN, id)
	a = m.M
	dB = oX
	goto dj
dk:
	ih = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ih {
		goto bD
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ii
	if ii != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	oY = m.G5
	if c == oY {
		goto d1
	}
	ij = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oZ = m.G10
	if ij != oZ {
		goto d2
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o0 = m.G10
	if cs != o0 {
		goto d3
	}
	qo = *(*float64)(unsafe.Add(a, uint32(e)+8))
	qp = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ik = m.Env.PyFloat_FromDouble(m, base.F64_add(qo, qp))
	a = m.M
	if ik == 0 {
		goto b
	}
	j = ik
d:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	bI = m.Env.PyDict_Copy(m, g)
	a = m.M
	if bI == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	pE = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	pF = m.G12
	if pE == pF {
		goto d4
	}
	pG = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a2 = pG
	iW = aP
	iX = cU
	iY = -2147483647
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	H = m.Env.PyObject_VectorcallDict(m, iW, iX, iY, bI)
	a = m.M
	if a2 == 0 {
		goto ap
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iZ {
		goto ap
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = i0
	if i0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	i1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < i1 {
		goto bE
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = i2
	if i2 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	i3 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < i3 {
		goto bF
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = i4
	if i4 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bF:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	i5 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < i5 {
		goto bG
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = i6
	if i6 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bG:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	if H == cv {
		al = ig
		am = e
		an = cv
		ao = Q
		ap = c
		aq = R
		ar = S
		as = T
		goto g
	}
	pH = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[74])))
	pI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(pI)+72))
	if i8 == 0 {
		goto d6
	}
	pJ = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, d, i7)
	a = m.M
	ak = pJ
d7:
	i9 = 647
	if ak == 0 {
		dF = i9
		dG = e
		dH = cv
		dI = Q
		dJ = c
		dK = H
		dL = R
		dM = S
		dN = T
		goto ab
	}
	pL = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[95])))
	pM = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(pM)+76))
	if jb == 0 {
		goto d8
	}
	pN = m.T0[jb].(func(*base.Module, int32, int32, int32) int32)(m, H, ja, ak)
	a = m.M
	jc = pN
d9:
	jd = 0
	if jd <= jc {
		goto ea
	}
	s = i9
	t = jd
	u = e
	v = d
	k = ak
	w = Q
	x = i
	y = c
	z = H
	A = R
	B = 0
	C = n
	D = S
	E = g
	F = T
	goto c
aq:
	*(*int32)(unsafe.Add(a, uint32(e))) = dD + 1
	j = e
	goto d
d1:
	iR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iR {
		j = e
		goto d
	}
	dD = iR
	goto aq
i:
	if aO == 0 {
		goto b
	}
	j = aO
	goto d
d2:
	pi = m.G26
	if ij != pi {
		goto eb
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pj = m.G26
	if dC != pj {
		goto ec
	}
	ix = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ix) {
		goto ed
	}
	pk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iy = pk * (1 - ix&3)
	if iy != 0 {
		goto ee
	}
	iz = *(*int32)(unsafe.Add(a, uint32(e)))
	if iz < 1073741824 {
		dD = iz
		goto aq
	}
	j = e
	goto d
d3:
	o1 = m.G26
	if cs != o1 {
		goto ef
	}
	il = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(il) {
		goto eg
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	im = o2 * (1 - il&3)
	if im != 0 {
		goto eh
	}
	in = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < in {
		aO = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = in + 1
	if c == 0 {
		goto b
	}
	j = c
	goto d
ef:
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+87)))
	if o4&1 == 0 {
		goto ar
	}
	o5 = m.G10
	ip = *(*int32)(unsafe.Add(a, uint32(o5)+48))
	if ip == 0 {
		goto ar
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	if iq == 0 {
		goto ar
	}
	ir = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if ir == 0 {
		goto b
	}
	j = ir
	goto d
as:
	qq = *(*float64)(unsafe.Add(a, uint32(c)+8))
	io = m.Env.PyFloat_FromDouble(m, base.F64_add(eb, qq))
	a = m.M
	if io == 0 {
		goto b
	}
	j = io
	goto d
eh:
	eb = base.F64_convert_i32_s(im)
	goto as
eg:
	lh = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(lh, float64(-1)) != 0 {
		eb = lh
		goto as
	}
	o3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o3 == 0 {
		eb = float64(-1)
		goto as
	}
	goto b
ar:
	is = *(*int32)(unsafe.Add(a, uint32(cs)+48))
	if is == 0 {
		goto r
	}
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	if it == 0 {
		goto r
	}
	o6 = m.G33
	iu = m.T0[it].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if o6 != iu {
		aO = iu
		goto i
	}
	o7 = m.G33
	iv = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < iv {
		goto r
	}
	o8 = m.G33
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(o8))) = iw
	if iw != 0 {
		goto r
	}
	o9 = m.G33
	m.Env.X_Py_Dealloc(m, o9)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 43
	pa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(pa)+12))
	pc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pd
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pb
	pe = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 32
	pf = m.G15
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = m.Env.PyErr_Format(m, pg, pe+125165, b)
	a = m.M
	goto b
eb:
	pD = m.Env.PyNumber_Add(m, c, e)
	a = m.M
	aO = pD
	goto i
at:
	iM = *(*int32)(unsafe.Add(a, uint32(dC)+48))
	if iM == 0 {
		goto s
	}
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	if iN == 0 {
		goto s
	}
	pr = m.G33
	iO = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if pr != iO {
		aO = iO
		goto i
	}
	ps = m.G33
	iP = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < iP {
		goto s
	}
	pt = m.G33
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(pt))) = iQ
	if iQ != 0 {
		goto s
	}
	pu = m.G33
	m.Env.X_Py_Dealloc(m, pu)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 43
	pv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+12))
	px = *(*int32)(unsafe.Add(a, uint32(c)+4))
	py = *(*int32)(unsafe.Add(a, uint32(px)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = py
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pw
	pz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	pA = m.G15
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_Format(m, pB, pz+125165, b+16)
	a = m.M
	goto b
ec:
	po = m.G10
	if dC != po {
		goto at
	}
	iI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(iI) {
		goto ei
	}
	pp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	iJ = pp * (1 - iI&3)
	if iJ != 0 {
		goto ej
	}
	iK = *(*int32)(unsafe.Add(a, uint32(e)))
	if iK < 1073741824 {
		dD = iK
		goto aq
	}
	j = e
	goto d
bH:
	pn = m.G26
	iF = *(*int32)(unsafe.Add(a, uint32(pn)+48))
	if iF == 0 {
		goto at
	}
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if iG == 0 {
		goto at
	}
	iH = m.T0[iG].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if iH == 0 {
		goto b
	}
	j = iH
	goto d
ed:
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if pm&1 == 0 {
		goto bH
	}
	iE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iE {
		aO = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iE + 1
	if c == 0 {
		goto b
	}
	j = c
	goto d
ee:
	iA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(iA) {
		goto bH
	}
	pl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	iB = pl * (1 - iA&3)
	if iB != 0 {
		goto ek
	}
	iC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iC {
		aO = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iC + 1
	if c == 0 {
		goto b
	}
	j = c
	goto d
ek:
	iD = m.Env.PyLong_FromSsize_t(m, iB+iy)
	a = m.M
	if iD == 0 {
		goto b
	}
	j = iD
	goto d
au:
	qr = *(*float64)(unsafe.Add(a, uint32(e)+8))
	iL = m.Env.PyFloat_FromDouble(m, base.F64_add(ec, qr))
	a = m.M
	if iL == 0 {
		goto b
	}
	j = iL
	goto d
ej:
	ec = base.F64_convert_i32_s(iJ)
	goto au
ei:
	li = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(li, float64(-1)) != 0 {
		ec = li
		goto au
	}
	pq = m.Env.PyErr_Occurred(m)
	a = m.M
	if pq != 0 {
		goto b
	}
	ec = float64(-1)
	goto au
d4:
	ct = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iS {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = iS + 1
el:
	iT = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iT {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = iT + 1
em:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	iU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iU {
		goto bI
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iV
	if iV != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bI:
	a2 = ct
	iW = cu
	iX = b + 32
	iY = 2
	goto d5
d6:
	pK = m.Env.PyObject_GetAttr(m, d, i7)
	a = m.M
	ak = pK
	goto d7
d8:
	pO = m.Env.PyObject_SetAttr(m, H, ja, ak)
	a = m.M
	jc = pO
	goto d9
ea:
	je = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < je {
		goto bJ
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jf
	if jf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bJ:
	pP = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[96])))
	pQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(pQ)+76))
	if jh == 0 {
		goto en
	}
	pR = m.G18
	pS = m.T0[jh].(func(*base.Module, int32, int32, int32) int32)(m, H, jg, pR)
	a = m.M
	ji = pS
eo:
	jj = 0
	if jj <= ji {
		goto ep
	}
	dF = 648
	dG = e
	dH = jj
	dI = Q
	dJ = c
	dK = H
	dL = R
	dM = S
	dN = T
	goto ab
en:
	pT = m.G18
	pU = m.Env.PyObject_SetAttr(m, H, jg, pT)
	a = m.M
	ji = pU
	goto eo
ep:
	jk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jk {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = jk + 1
eq:
	a8 = 0
	a9 = e
	ba = d
	ea = H
	bb = Q
	bc = i
	bd = c
	be = H
	bf = R
	bg = 0
	bh = n
	bi = S
	bj = g
	bk = T
	goto aI
S:
	p7 = m.Env.PyErr_GivenExceptionMatches(m, h, l)
	a = m.M
	cB = p7
	goto R
aT:
	if jq&67108864 == 0 {
		goto S
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= dW {
		goto er
	}
	d2 = 0
bK:
	cB = d2
	goto R
k:
	jw = bJ
	goto ct
cr:
	dV = h
es:
	if dV == 0 {
		goto et
	}
	jv = *(*int32)(unsafe.Add(a, uint32(dV)+128))
	if jv != l {
		dV = jv
		goto es
	}
	bJ = jr
	goto k
cs:
	dT = dS + 16
	dU = js + -1
eu:
	jt = *(*int32)(unsafe.Add(a, uint32(dT)))
	ju = base.B2i32(jt == l)
	if jt == l {
		bJ = ju
		goto k
	}
	if dU != 0 {
		dT = dT + 4
		dU = dU + -1
		goto eu
	}
	bJ = ju
	goto k
et:
	p0 = m.G24
	bJ = base.B2i32(l == p0)
	goto k
er:
	dX = l + 16
	jx = dW
ev:
	p1 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if h == p1 {
		goto ew
	}
	jy = jx + -1
	if jy != 0 {
		dX = dX + 4
		jx = jy
		goto ev
	}
	dY = 0
ex:
	a5 = *(*int32)(unsafe.Add(a, uint32(l+16+dY<<2)))
	p2 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+84))
	if -1 < p3 {
		goto l
	}
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+87)))
	if p4&64 == 0 {
		goto l
	}
	cA = 1
	if h == a5 {
		bK = cA
		goto m
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if dZ == 0 {
		goto ey
	}
	jz = *(*int32)(unsafe.Add(a, uint32(dZ)+8))
	if jz < 1 {
		goto l
	}
	d0 = dZ + 16
	jA = jz
ez:
	p5 = *(*int32)(unsafe.Add(a, uint32(d0)))
	if p5 == a5 {
		bK = cA
		goto m
	}
	jB = jA + -1
	if jB == 0 {
		goto l
	}
	d0 = d0 + 4
	jA = jB
	goto ez
ew:
	d2 = 1
	goto bK
m:
	d2 = bK
	goto bK
eA:
	bK = 0
	goto m
l:
	jD = dY + 1
	if jD != dW {
		dY = jD
		goto ex
	}
	goto eA
ey:
	d1 = h
eB:
	if d1 == 0 {
		goto eC
	}
	jC = *(*int32)(unsafe.Add(a, uint32(d1)+128))
	if jC != a5 {
		d1 = jC
		goto eB
	}
	bK = cA
	goto m
eC:
	p6 = m.G24
	if a5 == p6 {
		bK = cA
		goto m
	}
	goto l
cu:
	jM = m.G1
	Fn8325(m, jM+59692, 586, jM+2515)
	a = m.M
	Fn8471(m, aw, b+72, b+68, b+76)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jN {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = jN + 1
eD:
	jO = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[65])))
	d4 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[97])))
	qb = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, qa, d4, qb)
	a = m.M
	if bL == 0 {
		goto eE
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jP {
		W = bL
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = jP + 1
	W = bL
bL:
	qf = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[98])))
	qg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	jT = *(*int32)(unsafe.Add(a, uint32(qg)+72))
	if jT == 0 {
		goto eF
	}
	qh = m.T0[jT].(func(*base.Module, int32, int32) int32)(m, au, jS)
	a = m.M
	a6 = qh
eG:
	if a6 == 0 {
		X = W
		goto j
	}
	qj = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qk = m.G12
	if qj == qk {
		goto eH
	}
	av = 0
	aQ = W
	cD = cU
	cE = -2147483646
av:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av
	jY = 0
	bO = Fn8310(m, aQ, cD, cE, jY)
	a = m.M
	if av == jY {
		goto aw
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < jZ {
		goto aw
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = j0
	if j0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aw:
	j1 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < j1 {
		goto bM
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = j2
	if j2 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bM:
	j3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j3 {
		goto bN
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j4
	if j4 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bN:
	bP = 0
	if bO == bP {
		X = bP
		goto j
	}
	j5 = 0
	Fn8359(m, bO, j5, j5)
	a = m.M
	j6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < j6 {
		X = bP
		goto j
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = j7
	if j7 != 0 {
		X = bP
		goto j
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	X = bP
j:
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if X == cF {
		goto ax
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < j8 {
		goto ax
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = j9
	if j9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ax:
	ka = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(ka))) = kb
	if ac == kb {
		goto eI
	}
	ql = m.G5
	if ac != ql {
		goto eJ
	}
eI:
	kc = 0
	if ac == kc {
		goto ay
	}
	kd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < kd {
		goto ay
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ke
	if ke != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	kh = 0
	bS = kh
	bT = kh
	ki = kc
eK:
	Fn8471(m, bQ, b+64, b+60, b+56)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < kj {
		goto bO
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = kk
	if kk != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bO:
	kl = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	cG = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kl))) = ki
	if cG == 0 {
		goto az
	}
	km = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < km {
		goto az
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kn
	if kn != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
az:
	if bT == 0 {
		goto aA
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ko {
		goto aA
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kp
	if kp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aA:
	if bS == 0 {
		goto aB
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kq {
		goto aB
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kr
	if kr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cI == 0 {
		goto bP
	}
	qm = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	if qm == a7 {
		goto bP
	}
	qn = m.Env.PyException_SetTraceback(m, cI, a7)
	a = m.M
bP:
	cJ = *(*int32)(unsafe.Add(a, uint32(bQ)+88))
	*(*int32)(unsafe.Add(a, uint32(bQ)+88)) = cI
	if cJ == 0 {
		goto aC
	}
	ks = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < ks {
		goto aC
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kt
	if kt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aC:
	if cH == 0 {
		goto aD
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ku {
		goto aD
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kv
	if kv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aD:
	if a7 == 0 {
		goto aE
	}
	kw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kw {
		goto aE
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kx
	if kx != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aE:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d9
	aR = 592
	goto o
eE:
	jQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jQ == 0 {
		goto bQ
	}
	qc = m.G22
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_GivenExceptionMatches(m, jQ, qd)
	a = m.M
	if qe != 0 {
		goto eL
	}
	X = 0
	goto j
bQ:
	jR = Fn8328(m, d4)
	a = m.M
	if jR != 0 {
		W = jR
		goto bL
	}
	X = 0
	goto j
eL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bQ
eF:
	qi = m.Env.PyObject_GetAttr(m, au, jS)
	a = m.M
	a6 = qi
	goto eG
eH:
	bM = *(*int32)(unsafe.Add(a, uint32(W)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(W)+12))
	jU = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < jU {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = jU + 1
eM:
	jV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jV {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = jV + 1
eN:
	d5 = 3
	d6 = b + 32
	jW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jW {
		av = bN
		aQ = bM
		cD = d6
		cE = d5
		goto av
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jX
	if jX != 0 {
		av = bN
		aQ = bM
		cD = d6
		cE = d5
		goto av
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	av = bN
	aQ = bM
	cD = d6
	cE = d5
	goto av
eJ:
	d7 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < kf {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = kf + 1
eO:
	bR = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	if bR != 0 {
		goto eP
	}
	d8 = 0
bR:
	bS = d8
	bT = d7
	ki = ac
	goto eK
eP:
	kg = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kg {
		d8 = bR
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = kg + 1
	d8 = bR
	goto bR
}
