//go:build !arm64 && !amd64

package p33

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p32"
	"unsafe"
)

func Fn2957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m4 = m.G22
	if l2 == m4 {
		goto at
	}
	m5 = m.G21
	if l2 == m5 {
		goto at
	}
	m6 = m.G5
	if l2 != m6 {
		goto cu
	}
at:
	m7 = m.G22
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
	fc = m.G22
	dd = base.B2i32(O == fc)
	if O == fc {
		bJ = dd
		f = O
		goto g
	}
	nv = m.G21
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
	Fn2709(m, mz+45830, k, mz+4148)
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
	na = m.G21
	bJ = eN
	f = na
	goto g
az:
	m9 = m.G21
	*(*int32)(unsafe.Add(a, uint32(m9))) = eM + 1
	goto P
cs:
	m8 = m.G21
	eL = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741824 <= eL {
		goto P
	}
	eM = eL
	goto az
ct:
	m3 = m.G21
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
	nt = m.G21
	nu = m.G22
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
	nd = m.G13
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_GivenExceptionMatches(m, eS, ne)
	a = m.M
	if nf == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	eT = Fn2728(m, db)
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
	nm = m.G13
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, e0, nn)
	a = m.M
	if no == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	e1 = Fn2728(m, dc)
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
	nF = m.G13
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
	dg = Fn2728(m, df)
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
	nN = m.G27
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
	gz = m.G22
	dp = base.B2i32(Q == gz)
	if Q == gz {
		bQ = dp
		z = Q
		goto i
	}
	os = m.G21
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
	n7 = m.G21
	bQ = f7
	z = n7
	goto i
a1:
	n6 = m.G21
	*(*int32)(unsafe.Add(a, uint32(n6))) = f6 + 1
	goto R
cN:
	n5 = m.G21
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
	nV = m.G13
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_GivenExceptionMatches(m, fW, nW)
	a = m.M
	if nX == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	fX = Fn2728(m, dm)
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
	n0 = m.G21
	f1 = *(*int32)(unsafe.Add(a, uint32(n0)))
	if f1 < 1073741824 {
		f6 = f1
		goto a1
	}
	goto R
df:
	n1 = m.G22
	if l2 == n1 {
		goto a3
	}
	n2 = m.G21
	if l2 == n2 {
		goto a3
	}
	n3 = m.G5
	if l2 != n3 {
		goto dg
	}
a3:
	n4 = m.G22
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
	oq = m.G21
	or = m.G22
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
	oa = m.G13
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_GivenExceptionMatches(m, gc, ob)
	a = m.M
	if oc == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	gd = Fn2728(m, dn)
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
	oj = m.G13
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
	gl = Fn2728(m, do)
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
	p7 = m.G22
	if l2 == p7 {
		goto be
	}
	p8 = m.G21
	if l2 == p8 {
		goto be
	}
	p9 = m.G5
	if l2 != p9 {
		goto dt
	}
be:
	qa = m.G22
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
	jU = m.G22
	d2 = base.B2i32(S == jU)
	if S == jU {
		b6 = d2
		T = S
		goto j
	}
	qv = m.G21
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
	ox = m.G28
	if gI == ox {
		goto dx
	}
	oy = m.G29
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
	oB = m.G28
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
	oG = m.G29
	if gW == oG {
		goto dC
	}
	oH = m.G28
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
	o8 = m.G27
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
	oD = m.G18
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = Fn2747(m, gT, oE)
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
	Fn2690(m, aD)
	a = m.M
	Fn2690(m, aE)
	a = m.M
	Fn2951(m, cG, b+84, b+80, b+76)
	a = m.M
	Fn2710(m, cG, b+96, b+92, b+88)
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
	Fn2711(m, cG, pT, pU, pV)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	pX = *(*int32)(unsafe.Add(a, uint32(b)+92))
	pY = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2748(m, cG, pW, pX, pY)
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
	iV = Fn2950(m, i, a4)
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
	Fn2748(m, pQ, pR, E, pS)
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
	it = Fn2950(m, i, a0)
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
	iA = Fn2950(m, i, a1)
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
	iH = Fn2950(m, i, a2)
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
	iO = Fn2950(m, i, a3)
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
	is = 27185
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ir + is
	pt = m.G17
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = m.Env.PyErr_Format(m, pu, ir+52540, b+32)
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
	oK = m.G17
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_Format(m, oL, oJ+122329, b)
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
	g5 = 27185
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g4 + g5
	oN = m.G17
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_Format(m, oO, g4+52540, b+16)
	a = m.M
	I = g3
	J = dy
	K = B
	L = C
	N = A
	goto b
d6:
	g5 = 122704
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
	oS = Fn2904(m)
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
	oU = Fn2903(m, oT, 2)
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
	pa = m.G51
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
	pc = Fn2726(m, aY, aB)
	a = m.M
	dQ = pc
bI:
	if dQ == 0 {
		b2 = cF
		goto k
	}
ak:
	ii = m.G1
	Fn2709(m, ii+45830, 782, ii+4148)
	a = m.M
	Fn2710(m, bT, b+112, b+116, b+120)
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
	o0 = m.G13
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	o2 = m.Env.PyErr_GivenExceptionMatches(m, ht, o1)
	a = m.M
	if o2 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eh:
	dK = Fn2728(m, dJ)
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
	pi = m.G15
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
	pq = m.G13
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, ip, pr)
	a = m.M
	if ps == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	iq = Fn2728(m, dR)
	a = m.M
	if iq != 0 {
		a0 = iq
		goto ah
	}
	goto c
d0:
	is = 122704
	goto d1
dV:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy == 0 {
		goto eq
	}
	py = m.G13
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = m.Env.PyErr_GivenExceptionMatches(m, iy, pz)
	a = m.M
	if pA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eq:
	iz = Fn2728(m, dS)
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
	pD = m.G13
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_GivenExceptionMatches(m, iF, pE)
	a = m.M
	if pF == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
er:
	iG = Fn2728(m, dT)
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
	pI = m.G13
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)))
	pK = m.Env.PyErr_GivenExceptionMatches(m, iM, pJ)
	a = m.M
	if pK == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
es:
	iN = Fn2728(m, dU)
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
	pN = m.G13
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = m.Env.PyErr_GivenExceptionMatches(m, iT, pO)
	a = m.M
	if pP == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	iU = Fn2728(m, dV)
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
	lk = m.G22
	ep = base.B2i32(V == lk)
	if V == lk {
		ci = ep
		aK = V
		goto l
	}
	rC = m.G21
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
	rn = m.G21
	ci = en
	aK = rn
	goto l
bN:
	rm = m.G21
	*(*int32)(unsafe.Add(a, uint32(rm))) = k3 + 1
	goto am
ew:
	ri = m.G22
	if l2 == ri {
		goto bO
	}
	rj = m.G21
	if l2 == rj {
		goto bO
	}
	rk = m.G5
	if l2 != rk {
		goto ex
	}
bO:
	rl = m.G22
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
	rh = m.G21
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
	Fn2711(m, a9, rc, rd, re)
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
	qN = m.G27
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
	Fn2690(m, qP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cV
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2690(m, qQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cV
	Fn2690(m, d7)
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
	p4 = m.G21
	jt = *(*int32)(unsafe.Add(a, uint32(p4)))
	if 1073741823 < jt {
		goto eS
	}
	p5 = m.G21
	*(*int32)(unsafe.Add(a, uint32(p5))) = jt + 1
eS:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dW
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dW
	p6 = m.G21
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
	qt = m.G21
	qu = m.G22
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
	qd = m.G13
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
	dY = Fn2728(m, dX)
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
	qm = m.G13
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
	d0 = Fn2728(m, dZ)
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
	qR = m.G48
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
	Fn2711(m, a9, q0, q1, q2)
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
	qF = m.G13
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
	d9 = Fn2728(m, d8)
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
	qT = Fn2726(m, aH, ag)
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
	qY = m.G15
	b9 = base.B2i32(ag == qY)
	goto n
ey:
	rb = m.G21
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
	q8 = m.G13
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
	em = Fn2728(m, ek)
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
	aI = Fn2717(m, rp)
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
	aJ = Fn2717(m, rv)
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
	rA = m.G21
	rB = m.G22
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
	Fn2707(m, cj, b+108, b+104, b+100)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eq
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[4])))
	aM = Fn2717(m, rI)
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
	rO = m.G27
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
	Fn2690(m, er)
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
	Fn2690(m, rQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	rR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2690(m, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c1
	rS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2690(m, rS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c1
	c5 = bm
	goto bL
y:
	bn = 0
	Fn2690(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bn
	Fn2690(m, bn)
	a = m.M
	rT = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn2690(m, rT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bn
	rU = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2690(m, rU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
	rV = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn2690(m, rV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bn
	rW = m.G51
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	rY = Fn2708(m, cj, rX)
	a = m.M
	if rY != 0 {
		goto fD
	}
	l4 = 814
fE:
	sg = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sh = *(*int32)(unsafe.Add(a, uint32(b)+104))
	si = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2711(m, cj, sg, sh, si)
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
	Fn2690(m, sj)
	a = m.M
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ey
	Fn2690(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ey
	sk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2690(m, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ey
	sl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	sm = *(*int32)(unsafe.Add(a, uint32(b)+104))
	sn = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn2711(m, cj, sl, sm, sn)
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
	Fn2709(m, lN+45830, 814, lN+4148)
	a = m.M
	Fn2710(m, cj, b+124, b+120, b+116)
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
	Fn2690(m, ev)
	a = m.M
	Fn2690(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	Fn2951(m, c4, b+88, b+92, b+96)
	a = m.M
	Fn2710(m, c4, b+76, b+80, b+84)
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
	Fn2711(m, c4, sa, sb, sc)
	a = m.M
	sd = *(*int32)(unsafe.Add(a, uint32(b)+76))
	se = *(*int32)(unsafe.Add(a, uint32(b)+80))
	sf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2748(m, c4, sd, se, sf)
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
	bo = Fn2717(m, r4)
	a = m.M
	if bo == 0 {
		c2 = cl
		c3 = F
		goto as
	}
	lR = Fn2950(m, F, bo)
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
	bp = Fn2717(m, r6)
	a = m.M
	if bp == 0 {
		c2 = cl
		c3 = F
		goto as
	}
	lU = Fn2950(m, F, bp)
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
	Fn2748(m, r7, r8, H, r9)
	a = m.M
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eu
	c2 = 817
	c3 = et
	goto as
}
func Fn3563(m *base.Module, l0 int32, l1 int32) int32 {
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
	nV = m.G22
	if l1 == nV {
		goto aT
	}
	nW = m.G21
	if l1 == nW {
		goto aT
	}
	nX = m.G5
	if l1 != nX {
		goto cG
	}
aT:
	nY = m.G22
	fn = base.B2i32(l1 == nY)
cH:
	if fn != 0 {
		goto cI
	}
	nZ = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[21])))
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
	Fn3370(m, nB+63955, o, nB+3301)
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
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[22])))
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
	sf = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[23])))
	fh = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[24])))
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
	cq = Fn3481(m, cn, cp, fj)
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
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[22])))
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
	oi = m.G24
	if oh == oi {
		e = cu
		goto cP
	}
	K = 0
	oj = Fn3554(m, b+60)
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
	fI = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[25])))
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
	n3 = m.G22
	if E == n3 {
		goto a5
	}
	n4 = m.G21
	if E == n4 {
		goto a5
	}
	n5 = m.G5
	if E != n5 {
		goto cT
	}
a5:
	n6 = m.G22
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
	n7 = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[23])))
	dF = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[26])))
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
	oc = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[23])))
	dH = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[27])))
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
	n9 = m.G13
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
	dG = Fn3383(m, dF)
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
	oe = m.G13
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
	dI = Fn3383(m, dH)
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
	fK = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[28])))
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
	aV = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[29])))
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
	fY = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[30])))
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
	qO = m.G28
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
	q9 = m.G24
	ra = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[31])))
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
	ro = m.G27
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
	cf = Fn3379(m, aO, dj, di)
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
	o6 = m.G28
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
	pH = m.G24
	pI = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[31])))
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
	pW = m.G27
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
	bX = Fn3379(m, aE, cS, cR)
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
	ge = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[22])))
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
	fU = Fn3472(m, oy)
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
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[32])))
	f1 = Fn3541(m, aw, oG)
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
	dS = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[33])))
	f4 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < f4 {
		f5 = dS
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = f4 + 1
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[33])))
	f5 = oJ
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oK = m.G28
	if f6 == oK {
		goto dL
	}
	oL = m.G29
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
	oR = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[23])))
	dU = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[27])))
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
	oX = m.G27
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
	oY = Fn3379(m, ax, cz, cx)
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
	oT = m.G13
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
	dV = Fn3383(m, dU)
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
	d0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[33])))
	gB = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gB {
		gC = d0
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = gB + 1
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[33])))
	gC = o1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o2 = m.G28
	if gD == o2 {
		goto dZ
	}
	o3 = m.G29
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
	pX = m.G56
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
	pZ = Fn3384(m, aF, ao)
	a = m.M
	ey = pZ
bu:
	if ey == 0 {
		ap = cV
		goto t
	}
ad:
	iX = m.G1
	Fn3370(m, iX+63955, 992, iX+3301)
	a = m.M
	Fn3371(m, cQ, b+48, b+52, b+56)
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
	p7 = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[23])))
	ez = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[34])))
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
	y = Fn3379(m, aG, b+36, -2147483647)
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
	qc = m.G26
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
	qp = m.G26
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
	qB = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[36])))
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
	bZ = Fn3509(m, b+32, 4, qD+qE+23, jb<<(uint(jc)%32)>>(uint(jd)%32)+int32(uint32(jb)>>(uint(je)%32))&jf|(ja<<(uint(jc)%32)>>(uint(jd)%32)+int32(uint32(ja)>>(uint(je)%32))&jf))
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
	Fn3371(m, b0, b+8, b+12, b+16)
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
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[37])))
	aX = Fn3379(m, pc, b+36, -2147483647)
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
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[37])))
	aY = Fn3379(m, pe, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aY
	g0 = 1005
	if aY == bM {
		em = bM
		goto as
	}
	aZ = Fn3514(m, f, aY)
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
	a0 = Fn3380(m, aZ, cG, cG)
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
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a0
	w = m.Env.PyObject_VectorcallMethod(m, pg, b+32, int32(-2147483646), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	Fn3355(m, l0)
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
	g8 = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[21])))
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
	o8 = m.G18
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = Fn3408(m, gO, o9)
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
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[39])))
	a3 = Fn3367(m, pw)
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
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[24])))
	bN = Fn3367(m, pq)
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
	pl = m.G22
	if F == pl {
		goto bK
	}
	pm = m.G21
	if F == pm {
		goto bK
	}
	pn = m.G5
	if F != pn {
		goto el
	}
bK:
	po = m.G22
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
	ps = m.G27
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
	bP = Fn3379(m, ay, cJ, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bP
	Fn3355(m, bO)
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
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[40])))
	bQ = m.Env.PyObject_VectorcallMethod(m, pu, b+32, int32(-2147483646), ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bQ
	Fn3355(m, l0)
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
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[41])))
	a5 = Fn3367(m, pC)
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
	ef = Fn3481(m, a3, w, 0)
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
	py = m.G27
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
	pz = Fn3379(m, az, cM, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3355(m, pA)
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
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[31])))
	a6 = Fn3519(m, e, pE)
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
	a7 = Fn3564(m, a5, a6)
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
	a8 = Fn3481(m, a7, w, 0)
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
	pG = m.G27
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
	bV = Fn3379(m, aA, cP, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bV
	Fn3355(m, bU)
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
	pO = m.G25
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
	pK = m.G24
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
	p5 = m.G15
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
	p9 = m.G13
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	qb = m.Env.PyErr_GivenExceptionMatches(m, i0, qa)
	a = m.M
	if qb == 0 {
		goto bZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eQ:
	i1 = Fn3383(m, ez)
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
	qd = m.G24
	if eA != qd {
		goto eR
	}
	qe = m.G24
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
	qh = m.G25
	if eA == qh {
		qi = m.G25
		qj = *(*int32)(unsafe.Add(a, uint32(qi)+44))
		qk = m.T0[qj].(func(*base.Module, int32) int32)(m, y)
		a = m.M
		cY = qk
		goto b1
	}
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[42])))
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
	qq = m.G24
	if eC != qq {
		goto eT
	}
	qr = m.G24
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
	qu = m.G25
	if eC == qu {
		qv = m.G25
		qw = *(*int32)(unsafe.Add(a, uint32(qv)+44))
		qx = m.T0[qw].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		c0 = qx
		goto b2
	}
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[42])))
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
	qG = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[43])))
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
	rp = m.G56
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
	rr = Fn3384(m, aP, as)
	a = m.M
	e9 = rr
b9:
	if e9 == 0 {
		at = dl
		goto v
	}
az:
	lF = m.G1
	Fn3370(m, lF+63955, 973, lF+3301)
	a = m.M
	Fn3371(m, dh, b+52, b+56, b+48)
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
	rz = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[23])))
	fa = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[34])))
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
	B = Fn3379(m, aQ, b+36, -2147483647)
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
	rE = m.G26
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
	rR = m.G26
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
	r3 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r3
	r4 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[36])))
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
	ch = Fn3509(m, b+32, 4, r5+r6+23, lT<<(uint(lU)%32)>>(uint(lV)%32)+int32(uint32(lT)>>(uint(lW)%32))&lX|(lS<<(uint(lU)%32)>>(uint(lV)%32)+int32(uint32(lS)>>(uint(lW)%32))&lX))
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
	Fn3371(m, ci, b+28, b+24, b+20)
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
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[37])))
	bl = Fn3379(m, qU, b+36, -2147483647)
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
	qW = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[37])))
	bm = Fn3379(m, qW, b+36, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bm
	de = 979
	if bm == b5 {
		ca = b5
		cb = de
		goto m
	}
	bn = Fn3514(m, f, bm)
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
	bo = Fn3380(m, bn, df, df)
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
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo
	aq = m.Env.PyObject_VectorcallMethod(m, qY, b+32, int32(-2147483646), eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	Fn3355(m, l0)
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
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[41])))
	bp = Fn3367(m, q0)
	a = m.M
	if bp == 0 {
		eV = eO
		goto aP
	}
	bq = Fn3564(m, bp, e)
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
	qQ = m.G18
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qS = Fn3408(m, kh, qR)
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
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[44])))
	br = Fn3367(m, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = br
	eQ = 0
	eR = 982
	if br == eQ {
		ca = eQ
		cb = eR
		goto m
	}
	bs = Fn3514(m, br, e)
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
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bs
	b8 = m.Env.PyObject_VectorcallMethod(m, q6, b+32, int32(-2147483646), eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b8
	Fn3355(m, l0)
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
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[40])))
	b9 = m.Env.PyObject_VectorcallMethod(m, q8, b+32, int32(-2147483646), eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	Fn3355(m, l0)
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
	b6 = Fn3481(m, bq, aq, eP)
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
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b6
	b7 = m.Env.PyObject_VectorcallMethod(m, q2, b+32, int32(-2147483646), dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b7
	Fn3355(m, l0)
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
	rg = m.G25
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
	rc = m.G24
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
	rx = m.G15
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
	rB = m.G13
	rC = *(*int32)(unsafe.Add(a, uint32(rB)))
	rD = m.Env.PyErr_GivenExceptionMatches(m, lI, rC)
	a = m.M
	if rD == 0 {
		goto cv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fv:
	lJ = Fn3383(m, fa)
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
	rF = m.G24
	if fb != rF {
		goto fw
	}
	rG = m.G24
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
	rJ = m.G25
	if fb == rJ {
		rK = m.G25
		rL = *(*int32)(unsafe.Add(a, uint32(rK)+44))
		rM = m.T0[rL].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		do = rM
		goto cx
	}
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[42])))
	rP = m.Env.PyObject_Format(m, B, rO)
	a = m.M
	do = rP
	goto cx
e3:
	rS = m.G24
	if fd != rS {
		goto fx
	}
	rT = m.G24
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
	rW = m.G25
	if fd == rW {
		rX = m.G25
		rY = *(*int32)(unsafe.Add(a, uint32(rX)+44))
		rZ = m.T0[rY].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		dq = rZ
		goto cy
	}
	r0 = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[42])))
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
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[43])))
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
	sh = m.G13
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
	fi = Fn3383(m, fh)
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
func Fn3574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ui, b, kG, uj, kH, uk, kI, ul, um, c, t, un, uo, up, uq, ur int32
	var hw, us, kJ, kK, ut, kL, uu, uv, uw, hx, hy, ux, kM, uy, uz, uA int32
	var kN, uB, kO, uC, uD, hz, uE, uF, kP, uG, kQ, uH, q, kR, uI, uJ int32
	var kS, kT, kU, kV, uK, uL, kW, v, kX, kY, uM, hA, kZ, uN, uO, hB int32
	var k0, uP, uQ, k1, k2, k3, e0, uR, k4, k5, bh, e1, hC, w, k6, L int32
	var al, i, am, S, an, o, ao, uS, uT, k7, uU, hD, k8, hE, k9, hF int32
	var la, hG, lb, lc, uV, uW, uX, cg, ld, le, lf, lg, uY, uZ, lh, li int32
	var lj, l, ch, lk, ll, lm, ln, lo, lp, u0, u1, bi, hH, lq, lr, ls int32
	var u2, u3, u4, u5, u6, u7, u8, u9, lt, lu, va, bj, e2, N, lv, lw int32
	var vb, vc, vd, ve, lx, ly, lz, lA, lB, vf, vg, T, lC, lD, hI, aw int32
	var vh, vi, vj, vk, lE, lF, lG, lH, lI, lJ, lK, vl, vm, U, lL, lM int32
	var vn, vo, vp, vq, lN, lO, lP, lQ, lR, lS, vr, vs, vt, lT, lU, lV int32
	var vu, vv, s, lW, lX, lY, lZ, vw, vx, vy, vz, l3, l4, l5, vA, l6 int32
	var vB, l7, vC, vD, J, bk, vE, l8, vF, l9, vG, vH, ma, vI, vJ, vK int32
	var vL, mb, mc, y, md, me, hJ, vM, mf, mg, vN, vO, vP, vQ, vR, vS int32
	var vT, vU, vV, vW, vX, e3, e4, vY, hK, e5, mh, O, hL, vZ, mi, v0 int32
	var v1, v2, v3, v4, v5, v6, v7, v8, v9, wa, e6, ap, wb, wc, mj, wd int32
	var we, mk, ml, mm, mn, mo, bl, hM, mp, mq, mr, ms, mt, wf, ci, mu int32
	var mv, V, mw, mx, my, e, d, g, h, mz, wg, hN, wh, cj, mA, mB int32
	var wi, wj, wk, mC, aq, wl, wm, hO, hP, mD, mE, mF, mG, ck, mH, mI int32
	var bm, f, mJ, mK, mL, mM, mN, wn, mO, wo, mP, wp, wq, aH, mQ, wr int32
	var ws, mR, mS, mT, mU, wt, hQ, wu, cl, mV, mW, wv, ww, wx, mX, ar int32
	var wy, mY, wz, mZ, wA, wB, P, e7, m0, m1, ax, aI, m2, m3, m4, wC int32
	var hR, wD, cm, m5, m6, wE, wF, wG, m7, bn, wH, wI, hS, hT, m8, m9 int32
	var na, nb, nc, nd, bo, cn, k, ne, nf, ng, nh, ni, nj, nk, nl, nm int32
	var nn, wJ, hU, wK, co, no, np, nq, wL, wM, wN, hV, wO, cp, hW, nr int32
	var hX, wP, wQ, ns, nt, wR, hY, wS, cq, nu, nv, wT, wU, wV, nw, as int32
	var wW, wX, hZ, h0, nx, ny, nz, nA, cr, nB, nC, bp, wY, wZ, r, nD int32
	var nE, nF, nG, nH, nI, w0, aJ, w1, w2, h1, w3, w4, w5, h2, w6, w7 int32
	var w8, nJ, w9, nK, xa, xb, nL, e8, xc, xd, aK, cs, xe, xf, ay, xg int32
	var xh, h3, h4, nM, nN, nO, nP, ct, nQ, nR, h5, xi, xj, bq, nS, nT int32
	var nU, cu, nV, nW, nX, nY, nZ, xk, xl, cv, cw, n0, n1, h6, h7, n2 int32
	var n3, e9, cx, fa, aL, fb, n4, n5, n6, n7, n8, n9, h8, xm, xn, aM int32
	var h9, xo, xp, az, xq, xr, ia, ib, oa, ob, oc, od, cy, oe, of, ic int32
	var xs, xt, br, og, oh, oi, cz, oj, ok, ol, om, on, xu, xv, cA, cB int32
	var oo, op, id, ie, oq, or, fc, cC, fd, aN, fe, os, ot, ou, ov, ow int32
	var ox, oy, cD, oz, oA, oB, oC, oD, oE, oF, ig, bs, oG, at, xw, xx int32
	var xy, xz, xA, ih, oH, oI, oJ, ii, xB, xC, oK, xD, xE, cE, ff, oL int32
	var oM, oN, fg, oO, oP, xF, ij, xG, cF, oQ, oR, xH, xI, xJ, oS, aO int32
	var oT, cG, cH, oU, oV, xK, xL, cI, cJ, oW, oX, ik, il, oY, oZ, fh int32
	var fi, aA, aP, fj, o0, o1, o2, o3, o4, o5, o6, o7, im, in, aQ, o8 int32
	var o9, pa, pb, cK, io, pc, pd, pe, pf, pg, ph, cL, p, xM, pi, xN int32
	var pj, xO, xP, aR, pk, xQ, xR, pl, pm, pn, po, pp, pq, pr, ps, xS int32
	var xT, pt, fk, pu, pv, pw, px, py, xU, xV, pz, fl, pA, pB, pC, pD int32
	var pE, pF, xW, ip, xX, cM, pG, pH, xY, xZ, x0, pI, bt, x1, x2, cN int32
	var cO, pJ, pK, iq, ir, pL, pM, fm, aB, fn, aS, fo, pN, pO, pP, pQ int32
	var pR, pS, pT, pU, cP, pV, x3, x4, pW, pX, pY, x5, x6, fp, n, pZ int32
	var p0, p1, p2, x7, x8, x9, is, ya, yb, yc, yd, ye, yf, yg, u, p3 int32
	var p4, yh, p5, yi, p6, yj, yk, j, p7, yl, ym, p8, p9, qa, fq, yn int32
	var qb, qc, yo, yp, qd, fr, qe, qf, qg, qh, fs, z, ft, it, bu, W int32
	var K, yq, yr, qi, ys, iu, qj, iv, qk, ql, iw, ix, qm, qn, yt, yu int32
	var yv, qo, qp, qq, qr, yw, yx, fu, qs, qt, qu, yy, yz, qv, qw, qx int32
	var fv, yA, qy, x, fw, iy, Q, au, yB, yC, qz, yD, iz, qA, iA, qB int32
	var iB, qC, iC, qD, qE, yE, yF, yG, qF, qG, R, fx, qH, qI, qJ, yH int32
	var yI, cQ, cR, qK, qL, iD, iE, qM, qN, fy, fz, aC, aT, fA, qO, qP int32
	var qQ, qR, qS, qT, qU, yJ, qV, yK, qW, yL, yM, aU, qX, qY, yN, yO int32
	var qZ, fB, q0, q1, fC, q2, yP, iF, yQ, cS, q3, q4, yR, yS, yT, q5 int32
	var bv, yU, yV, cT, cU, q6, q7, iG, iH, q8, q9, aV, fD, aD, fE, fF int32
	var ra, rb, rc, rd, re, rf, rg, rh, ri, yW, yX, cV, cW, yY, yZ, cX int32
	var cY, rj, rk, iI, iJ, rl, rm, fG, cZ, aW, fH, fI, rn, ro, rp, rq int32
	var rr, rs, rt, ru, rv, y0, iK, y1, c0, rw, rx, y2, y3, y4, ry, bw int32
	var y5, y6, c1, c2, rz, rA, iL, iM, rB, rC, aE, fJ, fK, aX, fL, rD int32
	var rE, rF, rG, rH, rI, rJ, rK, rL, iN, fM, fN, rM, rN, rO, rP, rQ int32
	var rR, c3, aY, rS, rT, rU, rV, y7, rW, y8, c4, y9, za, zb, zc, zd int32
	var ze, zf, c5, c6, rX, rY, iO, iP, rZ, r0, fO, fP, aF, aZ, fQ, r1 int32
	var r2, r3, r4, r5, r6, r7, r8, r9, zg, sa, zh, sb, zi, zj, a0, sc int32
	var sd, zk, zl, se, sf, sg, sh, si, zm, iQ, zn, c7, sj, sk, zo, zp int32
	var zq, sl, bx, zr, zs, c8, c9, sm, sn, iR, iS, so, sp, fR, fS, aG int32
	var a1, fT, sq, sr, ss, st, su, sv, sw, sx, iT, iU, iV, iW, iX, iY int32
	var iZ, i0, i1, i2, sy, sz, sA, sB, sC, fU, sD, sE, sF, a2, a3, a4 int32
	var a5, sG, zt, zu, sH, fV, sI, sJ, sK, sL, sM, sN, sO, sP, fW, sQ int32
	var sR, sS, sT, sU, sV, sW, fX, fY, by, bz, bA, bB, bC, bD, fZ, sX int32
	var sY, sZ, s0, s1, s2, s3, s4, s5, s6, s7, s8, f0, f1, i3, i4, i5 int32
	var s9, ta, tb, tc, td, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk int32
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, te, tf, tg, th, ti int32
	var tj, tk, tl, tm, tn, to, jM, jN, dm, jO, jP, jQ, jR, jS, jT, jU int32
	var jV, jW, av, dn, a6, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, tp, tq, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, tr, ts int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge int32
	var gf, gg, gh, gi, gj, gk, tt, tu, dW, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, tv, tw, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC int32
	var tx, ty, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ int32
	var gR, gS, tz, tA, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, gT, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g4, g5 int32
	var g6, g7, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO int32
	var tP, tQ, tR, kh, ki, kj, kk, kl, g8, km, kn, ko, kp, kq, kr, ks int32
	var g9, ha, hb, hc, hd, he, hf, hg, A, B, C, D, E, F, G, H int32
	var I, tS, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var tT, kt, ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, hh, hi int32
	var hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, tU, tV, a7, hu, a8 int32
	var hv, a9, ba, bb, bc, bd, be, bf, bg, tW, tX, tY, tZ, t0, t1, t2 int32
	var t3, t4, t5, t6, t7, t8, t9, ua, ub, uc, ud, ue, uf int32
	var zv, zw, ug, uh int64
	var zx float64
	_, _, _ = vt, y8, zd
	ui = m.G0
	b = ui - 48
	m.G0 = b
	kG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kG {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kG + 1
cQ:
	uj = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[22])))
	uk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(uk)+72))
	if kI == 0 {
		goto cR
	}
	ul = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, l0, kH)
	a = m.M
	c = ul
cS:
	t = 0
	if c != 0 {
		goto cT
	}
	kh = l2
	ki = 1165
aB:
	kj = kh
	kk = ki
	kl = 0
aC:
	g8 = 0
	km = kj
	kn = g8
	ko = kk
	kp = kl
	kq = g8
	kr = g8
	ks = g8
aD:
	g9 = km
	ha = kn
	hb = ko
	hc = kp
	hd = kq
	he = 0
	hf = kr
	hg = ks
C:
	A = g9
	B = ha
	C = hb
	D = hc
	E = hd
	F = 0
	G = he
	H = hf
	I = hg
a:
	tS = 0
	X = A
	Y = b
	Z = B
	aa = c
	ab = t
	ac = C
	ad = D
	ae = E
	af = F
	ag = tS
	ah = tS
	ai = G
	aj = H
	ak = I
b:
	tT = m.G1
	Fn3370(m, tT+51894, ac, tT+3301)
	a = m.M
	kt = X
	ku = Y
	kv = Z
	kw = aa
	kx = ab
	ky = ad
	kz = ae
	kA = af
	kB = ag
	kC = ah
	kD = ai
	kE = aj
	kF = ak
cU:
	if kw == 0 {
		a7 = kt
		hu = ku
		a8 = kv
		hv = kx
		a9 = ky
		ba = kz
		bb = kA
		bc = kB
		bd = kC
		be = kD
		bf = kE
		bg = kF
		goto D
	}
	hh = kt
	hi = ku
	hj = kv
	hk = kw
	hl = kx
	hm = ky
	hn = kz
	ho = kA
	hp = kB
	hq = kC
	hr = kD
	hs = kE
	ht = kF
cV:
	tU = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < tU {
		a7 = hh
		hu = hi
		a8 = hj
		hv = hl
		a9 = hm
		ba = hn
		bb = ho
		bc = hp
		bd = hq
		be = hr
		bf = hs
		bg = ht
		goto D
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = tV
	if tV != 0 {
		a7 = hh
		hu = hi
		a8 = hj
		hv = hl
		a9 = hm
		ba = hn
		bb = ho
		bc = hp
		bd = hq
		be = hr
		bf = hs
		bg = ht
		goto D
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
	a7 = hh
	hu = hi
	a8 = hj
	hv = hl
	a9 = hm
	ba = hn
	bb = ho
	bc = hp
	bd = hq
	be = hr
	bf = hs
	bg = ht
D:
	if a9 == 0 {
		goto E
	}
	tW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < tW {
		goto E
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = tX
	if tX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
E:
	if ba == 0 {
		goto F
	}
	tY = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < tY {
		goto F
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = tZ
	if tZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
F:
	if a8 == 0 {
		goto G
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < t0 {
		goto G
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = t1
	if t1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
G:
	if bg == 0 {
		goto H
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < t2 {
		goto H
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = t3
	if t3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
H:
	if bf == 0 {
		goto I
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < t4 {
		goto I
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = t5
	if t5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
I:
	if be == 0 {
		goto J
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < t6 {
		goto J
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = t7
	if t7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
J:
	if bb == 0 {
		goto K
	}
	t8 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < t8 {
		goto K
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = t9
	if t9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
K:
	if bd == 0 {
		goto L
	}
	ua = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ua {
		goto L
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ub
	if ub != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
L:
	if bc == 0 {
		goto M
	}
	uc = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < uc {
		goto M
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ud
	if ud != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
M:
	if a7 == 0 {
		goto N
	}
	ue = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ue {
		goto N
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = uf
	if uf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
N:
	m.G0 = hu + 48
	return hv
cR:
	um = m.Env.PyObject_GetAttr(m, l0, kH)
	a = m.M
	c = um
	goto cS
cT:
	un = m.G5
	if l2 != un {
		q = l2
		goto O
	}
	uo = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(uo)+uint32(_consts[45])))
	uq = m.Env.PyObject_GetOptionalAttr(m, l1, up, b+36)
	a = m.M
	if uq != 0 {
		goto cW
	}
	ur = m.G5
	hw = *(*int32)(unsafe.Add(a, uint32(ur)))
	if 1073741823 < hw {
		kK = hw
		goto cX
	}
	us = m.G5
	kJ = hw + 1
	*(*int32)(unsafe.Add(a, uint32(us))) = kJ
	kK = kJ
cX:
	ut = m.G5
	hx = ut
	hy = kK
cY:
	if 1073741823 < hy {
		goto aE
	}
	ux = m.G5
	kM = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ux))) = kM
	if kM != 0 {
		goto aE
	}
	uy = m.G5
	m.Env.X_Py_Dealloc(m, uy)
	a = m.M
aE:
	uz = m.G5
	if hx != uz {
		q = hx
		goto O
	}
	uA = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[46])))
	uB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if kO == 0 {
		goto cZ
	}
	uC = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, l1, kN)
	a = m.M
	hz = uC
c0:
	uE = m.G5
	if hz != 0 {
		goto c1
	}
	kh = uE
	ki = 1170
	goto aB
O:
	kR = 0
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[47])))
	kS = m.Env.PySequence_Contains(m, q, uJ)
	a = m.M
	if kR <= kS {
		goto c2
	}
	kj = q
	kk = 1172
	kl = kR
	goto aC
cW:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+36))
	uu = m.G5
	if kL == 0 {
		kh = uu
		ki = 1168
		goto aB
	}
	uv = m.G5
	uw = *(*int32)(unsafe.Add(a, uint32(uv)))
	hx = kL
	hy = uw
	goto cY
cZ:
	uD = m.Env.PyObject_GetAttr(m, l1, kN)
	a = m.M
	hz = uD
	goto c0
c1:
	uF = m.G5
	kP = *(*int32)(unsafe.Add(a, uint32(uF)))
	if 1073741823 < kP {
		goto aF
	}
	uG = m.G5
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(uG))) = kQ
	if kQ != 0 {
		goto aF
	}
	uH = m.G5
	m.Env.X_Py_Dealloc(m, uH)
	a = m.M
aF:
	q = hz
	goto O
c2:
	if kS == 1 {
		goto c3
	}
	kT = 0
	e = q
	d = 0
	g = kT
	h = kT
c4:
	mz = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[23])))
	hN = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[48])))
	wh = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	cj = m.Env.X_PyDict_GetItem_KnownHash(m, wg, hN, wh)
	a = m.M
	if cj == 0 {
		goto c5
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < mA {
		aq = cj
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = mA + 1
	aq = cj
aG:
	wl = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	wm = m.G27
	if wl == wm {
		goto c6
	}
	ck = aq
	mH = -2147483646
	mI = b + 28
	bm = 0
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bm
	f = Fn3379(m, ck, mI, mH)
	a = m.M
	if bm == 0 {
		goto P
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < mJ {
		goto P
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = mK
	if mK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
P:
	mL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mL {
		goto aH
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = mM
	if mM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aH:
	mN = 0
	if f != 0 {
		goto c8
	}
	g9 = e
	ha = d
	hb = 1183
	hc = g
	hd = h
	he = mN
	hf = 0
	hg = d
	goto C
aI:
	m.Env.X_Py_Dealloc(m, tD)
	a = m.M
	X = tE
	Y = tF
	Z = tG
	aa = tH
	ab = tI
	ac = tJ
	ad = tK
	ae = tL
	af = tM
	ag = tR
	ah = tN
	ai = tO
	aj = tP
	ak = tQ
	goto b
aJ:
	tB = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < tB {
		X = gU
		Y = gV
		Z = gW
		aa = gX
		ab = gY
		ac = gZ
		ad = g0
		ae = g1
		af = g2
		ag = g3
		ah = g4
		ai = g5
		aj = g6
		ak = g7
		goto b
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = tC
	if tC != 0 {
		X = gU
		Y = gV
		Z = gW
		aa = gX
		ab = gY
		ac = gZ
		ad = g0
		ae = g1
		af = g2
		ag = g3
		ah = g4
		ai = g5
		aj = g6
		ak = g7
		goto b
	}
	tD = gT
	tE = gU
	tF = gV
	tG = gW
	tH = gX
	tI = gY
	tJ = gZ
	tK = g0
	tL = g1
	tM = g2
	tN = g4
	tO = g5
	tP = g6
	tQ = g7
	tR = g3
	goto aI
l:
	if eL == 0 {
		X = eM
		Y = eN
		Z = eO
		aa = eP
		ab = eQ
		ac = eR
		ad = eS
		ae = eT
		af = eU
		ag = eV
		ah = eW
		ai = eX
		aj = eY
		ak = eZ
		goto b
	}
	gT = eL
	gU = eM
	gV = eN
	gW = eO
	gX = eP
	gY = eQ
	gZ = eR
	g0 = eS
	g1 = eT
	g2 = eU
	g3 = eV
	g4 = eW
	g5 = eX
	g6 = eY
	g7 = eZ
	goto aJ
aK:
	tz = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < tz {
		eL = gD
		eM = gE
		eN = gF
		eO = gG
		eP = gH
		eQ = gI
		eR = gJ
		eS = gK
		eT = gL
		eU = gM
		eV = gN
		eW = gP
		eX = gQ
		eY = gR
		eZ = gS
		goto l
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = tA
	if tA != 0 {
		eL = gD
		eM = gE
		eN = gF
		eO = gG
		eP = gH
		eQ = gI
		eR = gJ
		eS = gK
		eT = gL
		eU = gM
		eV = gN
		eW = gP
		eX = gQ
		eY = gR
		eZ = gS
		goto l
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	eL = gD
	eM = gE
	eN = gF
	eO = gG
	eP = gH
	eQ = gI
	eR = gJ
	eS = gK
	eT = gL
	eU = gM
	eV = gN
	eW = gP
	eX = gQ
	eY = gR
	eZ = gS
	goto l
m:
	if eG == 0 {
		eL = ev
		eM = ew
		eN = ex
		eO = ey
		eP = ez
		eQ = eA
		eR = eB
		eS = eC
		eT = eD
		eU = eE
		eV = eF
		eW = eH
		eX = eI
		eY = eJ
		eZ = eK
		goto l
	}
	gD = ev
	gE = ew
	gF = ex
	gG = ey
	gH = ez
	gI = eA
	gJ = eB
	gK = eC
	gL = eD
	gM = eE
	gN = eF
	gO = eG
	gP = eH
	gQ = eI
	gR = eJ
	gS = eK
	goto aK
aL:
	tx = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < tx {
		ev = gl
		ew = gm
		ex = gn
		ey = gp
		ez = gq
		eA = gr
		eB = gs
		eC = gt
		eD = gu
		eE = gw
		eF = gx
		eG = gy
		eH = gz
		eI = gA
		eJ = gB
		eK = gC
		goto m
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = ty
	if ty != 0 {
		ev = gl
		ew = gm
		ex = gn
		ey = gp
		ez = gq
		eA = gr
		eB = gs
		eC = gt
		eD = gu
		eE = gw
		eF = gx
		eG = gy
		eH = gz
		eI = gA
		eJ = gB
		eK = gC
		goto m
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
	ev = gl
	ew = gm
	ex = gn
	ey = gp
	ez = gq
	eA = gr
	eB = gs
	eC = gt
	eD = gu
	eE = gw
	eF = gx
	eG = gy
	eH = gz
	eI = gA
	eJ = gB
	eK = gC
	goto m
n:
	if en == 0 {
		ev = ee
		ew = ef
		ex = eg
		ey = eh
		ez = ei
		eA = ej
		eB = ek
		eC = el
		eD = em
		eE = eo
		eF = ep
		eG = eq
		eH = er
		eI = es
		eJ = et
		eK = eu
		goto m
	}
	gl = ee
	gm = ef
	gn = eg
	gp = eh
	gq = ei
	gr = ej
	gs = ek
	gt = el
	gu = em
	gv = en
	gw = eo
	gx = ep
	gy = eq
	gz = er
	gA = es
	gB = et
	gC = eu
	goto aL
o:
	tv = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < tv {
		ee = bY
		ef = bZ
		eg = b0
		eh = b1
		ei = b2
		ej = b3
		ek = b4
		el = b5
		em = b6
		en = b7
		eo = b8
		ep = b9
		eq = ca
		er = cb
		es = cc
		et = cd
		eu = ce
		goto n
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = tw
	if tw != 0 {
		ee = bY
		ef = bZ
		eg = b0
		eh = b1
		ei = b2
		ej = b3
		ek = b4
		el = b5
		em = b6
		en = b7
		eo = b8
		ep = b9
		eq = ca
		er = cb
		es = cc
		et = cd
		eu = ce
		goto n
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	ee = bY
	ef = bZ
	eg = b0
	eh = b1
	ei = b2
	ej = b3
	ek = b4
	el = b5
	em = b6
	en = b7
	eo = b8
	ep = b9
	eq = ca
	er = cb
	es = cc
	et = cd
	eu = ce
	goto n
p:
	if ed == 0 {
		ee = dW
		ef = dX
		eg = dY
		eh = dZ
		ei = d0
		ej = d1
		ek = d2
		el = d3
		em = d4
		en = d5
		eo = d6
		ep = d7
		eq = d8
		er = d9
		es = ea
		et = eb
		eu = ec
		goto n
	}
	bY = dW
	bZ = dX
	b0 = dY
	b1 = dZ
	b2 = d0
	b3 = d1
	b4 = d2
	b5 = d3
	b6 = d4
	b7 = d5
	b8 = d6
	b9 = d7
	ca = d8
	cb = d9
	cc = ea
	cd = eb
	ce = ec
	cf = ed
	goto o
aM:
	tt = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < tt {
		dW = f2
		dX = f3
		dY = f4
		dZ = f5
		d0 = f6
		d1 = f7
		d2 = f8
		d3 = f9
		d4 = ga
		d5 = gb
		d6 = gc
		d7 = gd
		d8 = ge
		d9 = gf
		ea = gg
		eb = gh
		ec = gi
		ed = gk
		goto p
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = tu
	if tu != 0 {
		dW = f2
		dX = f3
		dY = f4
		dZ = f5
		d0 = f6
		d1 = f7
		d2 = f8
		d3 = f9
		d4 = ga
		d5 = gb
		d6 = gc
		d7 = gd
		d8 = ge
		d9 = gf
		ea = gg
		eb = gh
		ec = gi
		ed = gk
		goto p
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
	dW = f2
	dX = f3
	dY = f4
	dZ = f5
	d0 = f6
	d1 = f7
	d2 = f8
	d3 = f9
	d4 = ga
	d5 = gb
	d6 = gc
	d7 = gd
	d8 = ge
	d9 = gf
	ea = gg
	eb = gh
	ec = gi
	ed = gk
	goto p
q:
	if dU == 0 {
		dW = dD
		dX = dE
		dY = dF
		dZ = dG
		d0 = dH
		d1 = dI
		d2 = dJ
		d3 = dK
		d4 = dL
		d5 = dM
		d6 = dN
		d7 = dO
		d8 = dP
		d9 = dQ
		ea = dR
		eb = dS
		ec = dT
		ed = dV
		goto p
	}
	f2 = dD
	f3 = dE
	f4 = dF
	f5 = dG
	f6 = dH
	f7 = dI
	f8 = dJ
	f9 = dK
	ga = dL
	gb = dM
	gc = dN
	gd = dO
	ge = dP
	gf = dQ
	gg = dR
	gh = dS
	gi = dT
	gj = dU
	gk = dV
	goto aM
r:
	tr = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < tr {
		dD = bE
		dE = bF
		dF = bG
		dG = bH
		dH = bI
		dI = bJ
		dJ = bK
		dK = bL
		dL = bM
		dM = bN
		dN = bO
		dO = bP
		dP = bR
		dQ = bS
		dR = bT
		dS = bU
		dT = bV
		dU = bW
		dV = bX
		goto q
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ts
	if ts != 0 {
		dD = bE
		dE = bF
		dF = bG
		dG = bH
		dH = bI
		dI = bJ
		dJ = bK
		dK = bL
		dL = bM
		dM = bN
		dN = bO
		dO = bP
		dP = bR
		dQ = bS
		dR = bT
		dS = bU
		dT = bV
		dU = bW
		dV = bX
		goto q
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	dD = bE
	dE = bF
	dF = bG
	dG = bH
	dH = bI
	dI = bJ
	dJ = bK
	dK = bL
	dL = bM
	dM = bN
	dN = bO
	dO = bP
	dP = bR
	dQ = bS
	dR = bT
	dS = bU
	dT = bV
	dU = bW
	dV = bX
	goto q
aN:
	kg = 0
	if j8 == kg {
		dD = jX
		dE = jY
		dF = jZ
		dG = j0
		dH = j1
		dI = j2
		dJ = j3
		dK = j4
		dL = j5
		dM = j6
		dN = kg
		dO = j7
		dP = j9
		dQ = ka
		dR = kb
		dS = kc
		dT = kd
		dU = ke
		dV = kf
		goto q
	}
	bE = jX
	bF = jY
	bG = jZ
	bH = j0
	bI = j1
	bJ = j2
	bK = j3
	bL = j4
	bM = j5
	bN = j6
	bO = kg
	bP = j7
	bQ = j8
	bR = j9
	bS = ka
	bT = kb
	bU = kc
	bV = kd
	bW = ke
	bX = kf
	goto r
h:
	tp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < tp {
		goto aO
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = tq
	if tq != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aO:
	jX = ds
	jY = dn
	jZ = b
	j0 = do
	j1 = c
	j2 = t
	j3 = dp
	j4 = dq
	j5 = dr
	j6 = dC
	j7 = dt
	j8 = du
	j9 = dv
	ka = dw
	kb = dx
	kc = dy
	kd = dz
	ke = dA
	kf = dB
	goto aN
aP:
	av = 0
	if jN == av {
		jX = av
		jY = jM
		jZ = b
		j0 = dm
		j1 = c
		j2 = t
		j3 = jO
		j4 = jP
		j5 = jQ
		j6 = av
		j7 = jR
		j8 = jS
		j9 = jT
		ka = jU
		kb = jV
		kc = jW
		kd = dm
		ke = av
		kf = av
		goto aN
	}
	dn = jM
	a6 = jN
	do = dm
	dp = jO
	dq = jP
	dr = jQ
	ds = av
	dt = jR
	du = jS
	dv = jT
	dw = jU
	dx = jV
	dy = jW
	dz = dm
	dA = av
	dB = av
	dC = av
	goto h
aQ:
	jM = q
	jN = tf
	dm = tg
	jO = th
	jP = v
	jQ = ti
	jR = tj
	jS = tk
	jT = tl
	jU = tm
	jV = tn
	jW = to
	goto aP
Q:
	te = 0
	dn = jx
	a6 = jy
	do = jz
	dp = jA
	dq = jB
	dr = jC
	ds = te
	dt = jD
	du = jE
	dv = te
	dw = jF
	dx = jG
	dy = jH
	dz = jI
	dA = jJ
	dB = jK
	dC = jL
	goto h
R:
	jx = jj
	jy = jk
	jz = jl
	jA = jm
	jB = jn
	jC = jo
	jD = jp
	jE = jq
	jF = jr
	jG = js
	jH = jt
	jI = ju
	jJ = jv
	jK = jw
	jL = 0
	goto Q
S:
	jj = i6
	jk = i7
	jl = i8
	jm = i9
	jn = ja
	jo = jb
	jp = jc
	jq = jd
	jr = je
	js = jf
	jt = jg
	ju = jh
	jv = ji
	jw = 0
	goto R
i:
	i6 = da
	i7 = db
	i8 = dc
	i9 = dd
	ja = de
	jb = df
	jc = dg
	jd = dh
	je = di
	jf = dj
	jg = dk
	jh = dl
	ji = 0
	goto S
aR:
	td = 0
	da = q
	db = N
	dc = l
	dd = s9
	de = v
	df = i
	dg = td
	dh = w
	di = td
	dj = ta
	dk = tb
	dl = tc
	goto i
T:
	s9 = i3
	ta = 0
	tb = i4
	tc = i5
	goto aR
s:
	i3 = f0
	i4 = f1
	i5 = o
	goto T
aS:
	s8 = 0
	i6 = q
	i7 = N
	i8 = l
	i9 = s3
	ja = v
	jb = i
	jc = s8
	jd = w
	je = s8
	jf = s4
	jg = s5
	jh = s6
	ji = s7
	goto S
aT:
	s3 = sZ
	s4 = s0
	s5 = 0
	s6 = s1
	s7 = s2
	goto aS
aU:
	sZ = hI
	s0 = sX
	s1 = o
	s2 = sY
	goto aT
t:
	s3 = bk
	s4 = 0
	s5 = aw
	s6 = s
	s7 = fZ
	goto aS
c3:
	kU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kU {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = kU + 1
c9:
	kV = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	kW = 0
	v = m.Env.PyObject_VectorcallMethod(m, uL, b+36, int32(-2147483646), kW)
	a = m.M
	kX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kX {
		goto aV
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kY
	if kY != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aV:
	if v == 0 {
		kj = q
		kk = 1174
		kl = kW
		goto aC
	}
	uM = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[33])))
	kZ = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < kZ {
		hB = hA
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = kZ + 1
	uN = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[33])))
	hB = uO
da:
	k0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	uP = m.G28
	if k0 == uP {
		goto db
	}
	uQ = m.G29
	if k0 != uQ {
		goto dc
	}
db:
	k1 = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < k2 {
		e1 = k1
		hC = k1
		w = v
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = k2 + 1
	k3 = 0
	e1 = k3
	hC = k3
	w = v
aW:
	k6 = 0
	al = k6
	am = hB
	an = hC
	ao = k6
	L = al
	i = am
	S = an
	o = ao
u:
	if e1 != 0 {
		goto dd
	}
	uS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	uT = m.G28
	k7 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uS != uT {
		goto de
	}
	if k7 <= S {
		goto v
	}
	uU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(uU+S<<2)))
	k8 = *(*int32)(unsafe.Add(a, uint32(hD)))
	if k8 < 1073741824 {
		hF = hD
		la = k8
		goto aX
	}
	hG = hD
aY:
	l = hG
	ch = S + 1
df:
	if o == 0 {
		goto U
	}
	lk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lk {
		goto U
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ll
	if ll != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	lm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lm {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = lm + 1
dg:
	if L == 0 {
		goto V
	}
	ln = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ln {
		goto V
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lo
	if lo != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
V:
	lp = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u0 = m.G24
	u1 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[31])))
	if lp != u0 {
		goto dh
	}
	hH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hH&1 == 0 {
		goto di
	}
	lq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lq {
		N = bi
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = lq + 1
	N = bi
aZ:
	lv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lv {
		goto a0
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lw
	if lw != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a0:
	vb = m.G22
	if i == vb {
		goto a1
	}
	vc = m.G21
	if i == vc {
		goto a1
	}
	vd = m.G5
	if i != vd {
		goto dj
	}
a1:
	ve = m.G22
	lz = base.B2i32(i == ve)
dk:
	if lz != 0 {
		goto dl
	}
	V = o
d:
	mw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mw {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = mw + 1
dm:
	if V == 0 {
		al = i
		am = N
		an = ch
		ao = l
		L = al
		i = am
		S = an
		o = ao
		goto u
	}
	mx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < mx {
		al = i
		am = N
		an = ch
		ao = l
		L = al
		i = am
		S = an
		o = ao
		goto u
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = my
	if my != 0 {
		al = i
		am = N
		an = ch
		ao = l
		L = al
		i = am
		S = an
		o = ao
		goto u
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	al = i
	am = N
	an = ch
	ao = l
	L = al
	i = am
	S = an
	o = ao
	goto u
dc:
	e0 = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if e0 != 0 {
		goto dn
	}
	k5 = 0
do:
	bh = 0
	tf = hB
	tg = bh
	th = 1175
	ti = bh
	tj = bh
	tk = k5
	tl = 0
	tm = bh
	tn = bh
	to = bh
	goto aQ
dn:
	uR = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(uR)+112))
	if k4 != 0 {
		e1 = k4
		hC = -1
		w = e0
		goto aW
	}
	k5 = e0
	goto do
v:
	ld = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ld {
		goto a2
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = le
	if le != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a2:
	lf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lf {
		goto a3
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lg
	if lg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	uY = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[49])))
	lh = m.Env.PyUnicode_Join(m, uZ, v)
	a = m.M
	if lh != 0 {
		goto dp
	}
	km = q
	kn = o
	ko = 1181
	kp = v
	kq = L
	kr = 0
	ks = o
	goto aD
dd:
	lb = m.T0[e1].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if lb != 0 {
		l = lb
		ch = S
		goto df
	}
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto v
	}
	uV = m.G18
	uW = *(*int32)(unsafe.Add(a, uint32(uV)))
	uX = Fn3408(m, lc, uW)
	a = m.M
	if uX != 0 {
		goto dq
	}
	cg = 0
	tf = i
	tg = o
	th = 1175
	ti = L
	tj = cg
	tk = w
	tl = cg
	tm = cg
	tn = cg
	to = cg
	goto aQ
aX:
	*(*int32)(unsafe.Add(a, uint32(hF))) = la + 1
	hG = hF
	goto aY
de:
	if k7 <= S {
		goto v
	}
	hE = *(*int32)(unsafe.Add(a, uint32(w+16+S<<2)))
	k9 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < k9 {
		hG = hE
		goto aY
	}
	hF = hE
	la = k9
	goto aX
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
dp:
	li = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < li {
		goto a4
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lj
	if lj != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a4:
	e = lh
	d = o
	g = v
	h = L
	goto c4
j:
	if bj != 0 {
		N = bj
		goto aZ
	}
	e2 = 0
	da = q
	db = i
	dc = l
	dd = 1175
	de = v
	df = i
	dg = e2
	dh = w
	di = e2
	dj = e2
	dk = e2
	dl = o
	goto i
dr:
	lt = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if lr != 0 {
		goto ds
	}
	lu = lt
dt:
	va = m.Env.PyLong_FromLong(m, lu+1)
	a = m.M
	bj = va
	goto j
dh:
	u7 = m.G25
	if lp != u7 {
		goto du
	}
	zx = *(*float64)(unsafe.Add(a, uint32(i)+8))
	u8 = m.Env.PyFloat_FromDouble(m, base.F64_add(zx, float64(1)))
	a = m.M
	bj = u8
	goto j
di:
	lr = hH & 2
	ls = int32(uint32(hH) >> 3)
	if ls == 1 {
		goto dr
	}
	if ls != 2 {
		goto dv
	}
	zv = int64(*(*uint32)(unsafe.Add(a, uint32(i)+16)))
	zw = int64(*(*uint32)(unsafe.Add(a, uint32(i)+12)))
	ug = zv<<30 | zw
	if lr != 0 {
		goto dw
	}
	uh = ug
dx:
	u2 = m.Env.PyLong_FromLongLong(m, uh+1)
	a = m.M
	bj = u2
	goto j
dv:
	u3 = m.G24
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+48))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	u6 = m.T0[u5].(func(*base.Module, int32, int32) int32)(m, i, bi)
	a = m.M
	bj = u6
	goto j
dw:
	uh = 0 - ug
	goto dx
du:
	u9 = m.Env.PyNumber_Add(m, i, bi)
	a = m.M
	bj = u9
	goto j
ds:
	lu = 0 - lt
	goto dt
dj:
	lx = 0
	ly = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if lx <= ly {
		lz = ly
		goto dk
	}
	f0 = 1176
	f1 = lx
	goto s
dl:
	lA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lA {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = lA + 1
dy:
	lB = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = vf
	vg = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	T = m.Env.PyObject_VectorcallMethod(m, vg, b+24, int32(-2147483646), int32(0))
	a = m.M
	lC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lC {
		goto a5
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lD
	if lD != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a5:
	hI = 1176
	aw = 0
	if T == aw {
		f0 = hI
		f1 = aw
		goto s
	}
	vh = m.G22
	if T == vh {
		goto a6
	}
	vi = m.G21
	if T == vi {
		goto a6
	}
	vj = m.G5
	if T != vj {
		goto dz
	}
a6:
	vk = m.G22
	lG = base.B2i32(T == vk)
dA:
	lH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < lH {
		goto a7
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lI
	if lI != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a7:
	if lG != 0 {
		goto dB
	}
	V = o
	goto d
dz:
	lE = 0
	lF = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if lF < lE {
		sX = lE
		sY = T
		goto aU
	}
	lG = lF
	goto dA
dB:
	lJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lJ {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = lJ + 1
dC:
	lK = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = vl
	vm = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	U = m.Env.PyObject_VectorcallMethod(m, vm, b+24, int32(-2147483646), int32(0))
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lL {
		goto a8
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lM
	if lM != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a8:
	if U == 0 {
		f0 = hI
		f1 = aw
		goto s
	}
	vn = m.G22
	if U == vn {
		goto a9
	}
	vo = m.G21
	if U == vo {
		goto a9
	}
	vp = m.G5
	if U != vp {
		goto dD
	}
a9:
	vq = m.G22
	lP = base.B2i32(U == vq)
dE:
	lQ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lQ {
		goto ba
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lR
	if lR != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ba:
	if lP == 0 {
		goto dF
	}
	V = o
	goto d
dD:
	lN = 0
	lO = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if lO < lN {
		sX = lN
		sY = U
		goto aU
	}
	lP = lO
	goto dE
dF:
	if o == 0 {
		lS = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = lS + 5649
		vr = m.G41
		vs = *(*int32)(unsafe.Add(a, uint32(vr)))
		vt = m.Env.PyErr_Format(m, vs, lS+8717, b)
		a = m.M
		lT = 0
		i3 = 1177
		i4 = lT
		i5 = lT
		goto T
	}
	lU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lU {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = lU + 1
dG:
	lV = m.G1
	vu = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = vu
	vv = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	s = m.Env.PyObject_VectorcallMethod(m, vv, b+24, int32(-2147483646), int32(0))
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lW {
		goto bb
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lX
	if lX != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bb:
	if s == 0 {
		f0 = 1177
		f1 = aw
		goto s
	}
	lY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lY {
		goto bc
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lZ
	if lZ != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bc:
	vw = m.G22
	if s == vw {
		goto bd
	}
	vx = m.G21
	if s == vx {
		goto bd
	}
	vy = m.G5
	if s != vy {
		goto dH
	}
bd:
	vz = m.G22
	l5 = base.B2i32(s == vz)
dI:
	if l5 == 0 {
		V = s
		goto d
	}
	vA = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[55])))
	vB = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(vB)+72))
	if l7 == 0 {
		goto dJ
	}
	vC = m.T0[l7].(func(*base.Module, int32, int32) int32)(m, s, l6)
	a = m.M
	J = vC
dK:
	bk = 1179
	if J != 0 {
		goto dL
	}
	i3 = bk
	i4 = aw
	i5 = s
	goto T
dH:
	l3 = 0
	l4 = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if l3 <= l4 {
		l5 = l4
		goto dI
	}
	s9 = 1178
	ta = l3
	tb = 0
	tc = s
	goto aR
dJ:
	vD = m.Env.PyObject_GetAttr(m, s, l6)
	a = m.M
	J = vD
	goto dK
dL:
	vE = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[56])))
	vF = *(*int32)(unsafe.Add(a, uint32(J)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(vF)+64))
	if l9 == 0 {
		goto dM
	}
	vG = m.G1
	vH = m.Env.Py_EnterRecursiveCall(m, vG+12537)
	a = m.M
	if vH != 0 {
		fZ = J
		goto t
	}
	ma = m.T0[l9].(func(*base.Module, int32, int32, int32) int32)(m, J, l8, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ma != 0 {
		y = ma
		goto be
	}
	vI = m.Env.PyErr_Occurred(m)
	a = m.M
	if vI != 0 {
		fZ = J
		goto t
	}
	vJ = m.G1
	vK = m.G16
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	m.Env.PyErr_SetString(m, vL, vJ+50997)
	a = m.M
	fZ = J
	goto t
be:
	md = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < md {
		goto bf
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = me
	if me != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bf:
	hJ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	vM = m.G26
	if hJ != vM {
		goto dN
	}
	mf = *(*int32)(unsafe.Add(a, uint32(y)))
	if mf <= 1073741823 {
		goto dO
	}
	O = y
W:
	hL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	vZ = m.G26
	if hL != vZ {
		goto dP
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mi {
		ap = l
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = mi + 1
	ap = l
bg:
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = wc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	mj = *(*int32)(unsafe.Add(a, uint32(O)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	wd = *(*int32)(unsafe.Add(a, uint32(O)+8))
	we = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	mk = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	ml = 25
	mm = 31
	mn = 2
	mo = 7
	bl = Fn3509(m, b+36, 3, wd+we+1, mk<<(uint(ml)%32)>>(uint(mm)%32)+int32(uint32(mk)>>(uint(mn)%32))&mo|(mj<<(uint(ml)%32)>>(uint(mm)%32)+int32(uint32(mj)>>(uint(mn)%32))&mo))
	a = m.M
	if bl != 0 {
		goto dQ
	}
	hM = 0
	jj = q
	jk = N
	jl = l
	jm = bk
	jn = v
	jo = i
	jp = hM
	jq = w
	jr = hM
	js = hM
	jt = aw
	ju = s
	jv = O
	jw = ap
	goto R
dM:
	mb = 0
	mc = m.Env.PyObject_Call(m, J, l8, mb)
	a = m.M
	if mc != 0 {
		y = mc
		goto be
	}
	sZ = bk
	s0 = mb
	s1 = s
	s2 = J
	goto aT
bh:
	if 1073741823 < hK {
		O = e5
		goto W
	}
	mh = hK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = mh
	if mh != 0 {
		O = e5
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	O = e5
	goto W
dN:
	vN = m.G24
	if hJ != vN {
		goto dR
	}
	vO = m.G24
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+44))
	vQ = m.T0[vP].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	e3 = vQ
bi:
	if e3 != 0 {
		goto dS
	}
	e4 = 0
	jj = q
	jk = N
	jl = l
	jm = bk
	jn = v
	jo = i
	jp = e4
	jq = w
	jr = e4
	js = e4
	jt = aw
	ju = s
	jv = e4
	jw = y
	goto R
dO:
	mg = mf + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = mg
	hK = mg
	e5 = y
	goto bh
dR:
	vR = m.G25
	if hJ == vR {
		vS = m.G25
		vT = *(*int32)(unsafe.Add(a, uint32(vS)+44))
		vU = m.T0[vT].(func(*base.Module, int32) int32)(m, y)
		a = m.M
		e3 = vU
		goto bi
	}
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[42])))
	vX = m.Env.PyObject_Format(m, y, vW)
	a = m.M
	e3 = vX
	goto bi
dS:
	vY = *(*int32)(unsafe.Add(a, uint32(y)))
	hK = vY
	e5 = e3
	goto bh
dP:
	v0 = m.G24
	if hL != v0 {
		goto dT
	}
	v1 = m.G24
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+44))
	v3 = m.T0[v2].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	e6 = v3
bj:
	if e6 == 0 {
		fZ = O
		goto t
	}
	ap = e6
	goto bg
dT:
	v4 = m.G25
	if hL == v4 {
		v5 = m.G25
		v6 = *(*int32)(unsafe.Add(a, uint32(v5)+44))
		v7 = m.T0[v6].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		e6 = v7
		goto bj
	}
	v8 = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[42])))
	wa = m.Env.PyObject_Format(m, l, v9)
	a = m.M
	e6 = wa
	goto bj
dQ:
	mp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mp {
		goto bk
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mq
	if mq != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bk:
	mr = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < mr {
		goto bl
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ms
	if ms != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bl:
	mt = 0
	wf = m.Env.PyObject_SetItem(m, v, i, bl)
	a = m.M
	if !(mt <= wf) {
		ci = 0
		jx = q
		jy = N
		jz = l
		jA = bk
		jB = v
		jC = i
		jD = ci
		jE = w
		jF = mt
		jG = ci
		jH = ci
		jI = s
		jJ = ci
		jK = ci
		jL = bl
		goto Q
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mu {
		V = s
		goto d
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mv
	if mv != 0 {
		V = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	V = s
	goto d
bm:
	km = e
	kn = d
	ko = 1183
	kp = g
	kq = h
	kr = 0
	ks = d
	goto aD
c5:
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB == 0 {
		goto dU
	}
	wi = m.G13
	wj = *(*int32)(unsafe.Add(a, uint32(wi)))
	wk = m.Env.PyErr_GivenExceptionMatches(m, mB, wj)
	a = m.M
	if wk == 0 {
		goto bm
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dU:
	mC = Fn3383(m, hN)
	a = m.M
	if mC == 0 {
		goto bm
	}
	aq = mC
	goto aG
c6:
	hO = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	mD = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < mD {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = mD + 1
dV:
	mE = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < mE {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = mE + 1
dW:
	mF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < mF {
		goto bn
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = mG
	if mG != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bn:
	ck = hO
	mH = 3
	mI = b + 24
	bm = hP
	goto c7
c8:
	wn = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[30])))
	wo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(wo)+72))
	if mP == 0 {
		goto dX
	}
	wp = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, l0, mO)
	a = m.M
	aH = wp
dY:
	if aH != 0 {
		goto dZ
	}
	g9 = e
	ha = d
	hb = 1184
	hc = g
	hd = h
	he = mN
	hf = f
	hg = d
	goto C
dX:
	wq = m.Env.PyObject_GetAttr(m, l0, mO)
	a = m.M
	aH = wq
	goto dY
dZ:
	mQ = 0
	wr = m.G1
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[32])))
	mR = Fn3541(m, aH, ws)
	a = m.M
	if mQ <= mR {
		goto d0
	}
	pm = aH
	pn = 1184
	po = 0
	pp = mQ
d1:
	sQ = e
	sR = pm
	sS = pn
	sT = g
	sU = 0
	sV = po
	sW = pp
d2:
	da = sQ
	db = sR
	dc = d
	dd = sS
	de = sT
	df = h
	dg = sU
	dh = 0
	di = sV
	dj = sW
	dk = f
	dl = d
	goto i
e:
	X = by
	Y = b
	Z = d
	aa = c
	ab = t
	ac = bz
	ad = bA
	ae = h
	af = bB
	ag = 0
	ah = bC
	ai = bD
	aj = f
	ak = d
	goto b
w:
	A = e
	B = d
	C = fX
	D = g
	E = h
	F = 0
	G = fY
	H = f
	I = d
	goto a
d3:
	pq = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < pq {
		goto bo
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = pr
	if pr != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bo:
	if pl == 0 {
		goto d4
	}
	ps = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ps {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ps + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	xS = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	pt = 0
	fk = m.Env.PyObject_VectorcallMethod(m, xT, b+24, int32(-2147483646), pt)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < pu {
		goto bp
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = pv
	if pv != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bp:
	if fk != 0 {
		goto d6
	}
	A = e
	B = d
	C = 1202
	D = g
	E = h
	F = pt
	G = p
	H = f
	I = d
	goto a
d0:
	mS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < mS {
		goto bq
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = mT
	if mT != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bq:
	if mR != 0 {
		goto d7
	}
	p = 0
X:
	xM = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[30])))
	xN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pj = *(*int32)(unsafe.Add(a, uint32(xN)+72))
	if pj == 0 {
		goto d8
	}
	xO = m.T0[pj].(func(*base.Module, int32, int32) int32)(m, l0, pi)
	a = m.M
	aR = xO
d9:
	if aR != 0 {
		goto ea
	}
	fX = 1201
	fY = p
	goto w
d7:
	mU = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[23])))
	hQ = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[57])))
	wu = *(*int32)(unsafe.Add(a, uint32(hQ)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, wt, hQ, wu)
	a = m.M
	if cl == 0 {
		goto eb
	}
	mV = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mV {
		ar = cl
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = mV + 1
	ar = cl
br:
	wy = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[38])))
	wz = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(wz)+72))
	if mZ == 0 {
		goto ec
	}
	wA = m.T0[mZ].(func(*base.Module, int32, int32) int32)(m, ar, mY)
	a = m.M
	P = wA
ed:
	if P != 0 {
		goto ee
	}
	e7 = 0
	pc = e7
	pd = 1185
	pe = e7
	pf = ar
	pg = e7
	ph = e7
ef:
	cL = 0
	bE = pc
	bF = e
	bG = b
	bH = d
	bI = c
	bJ = t
	bK = pd
	bL = g
	bM = h
	bN = pe
	bO = cL
	bP = cL
	bQ = pf
	bR = pg
	bS = cL
	bT = cL
	bU = f
	bV = d
	bW = cL
	bX = ph
	goto r
bs:
	g9 = e
	ha = d
	hb = 1185
	hc = g
	hd = h
	he = 0
	hf = f
	hg = d
	goto C
eb:
	mW = m.Env.PyErr_Occurred(m)
	a = m.M
	if mW == 0 {
		goto eg
	}
	wv = m.G13
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = m.Env.PyErr_GivenExceptionMatches(m, mW, ww)
	a = m.M
	if wx == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eg:
	mX = Fn3383(m, hQ)
	a = m.M
	if mX == 0 {
		goto bs
	}
	ar = mX
	goto br
ec:
	wB = m.Env.PyObject_GetAttr(m, ar, mY)
	a = m.M
	P = wB
	goto ed
ee:
	m0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < m0 {
		goto bt
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = m1
	if m1 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bt:
	ax = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ax == 0 {
		aI = 0
		bY = aI
		bZ = e
		b0 = b
		b1 = d
		b2 = c
		b3 = t
		b4 = 1185
		b5 = g
		b6 = h
		b7 = aI
		b8 = aI
		b9 = aI
		ca = aI
		cb = aI
		cc = aI
		cd = f
		ce = d
		cf = P
		goto o
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < m2 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = m2 + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = f
	m3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < m3 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = m3 + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = e
	m4 = m.G1
	wC = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[23])))
	hR = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[58])))
	wD = *(*int32)(unsafe.Add(a, uint32(hR)+12))
	cm = m.Env.X_PyDict_GetItem_KnownHash(m, wC, hR, wD)
	a = m.M
	if cm == 0 {
		goto ej
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < m5 {
		bn = cm
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = m5 + 1
	bn = cm
bu:
	wH = *(*int32)(unsafe.Add(a, uint32(P)+4))
	wI = m.G27
	if wH == wI {
		goto ek
	}
	nc = -2147483646
	nd = b + 28
	bo = 0
	cn = P
el:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bo
	k = Fn3379(m, cn, nd, nc)
	a = m.M
	if bo == 0 {
		goto Y
	}
	ne = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ne {
		goto Y
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nf
	if nf != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
Y:
	ng = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ng {
		goto bv
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = nh
	if nh != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bv:
	ni = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ni {
		goto bw
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nj
	if nj != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bw:
	nk = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < nk {
		goto bx
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = nl
	if nl != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bx:
	nm = 0
	if k != 0 {
		goto em
	}
	A = e
	B = d
	C = 1185
	D = g
	E = h
	F = nm
	G = 0
	H = f
	I = d
	goto a
by:
	io = 0
	pc = io
	pd = 1185
	pe = io
	pf = ax
	pg = io
	ph = P
	goto ef
ej:
	m6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m6 == 0 {
		goto en
	}
	wE = m.G13
	wF = *(*int32)(unsafe.Add(a, uint32(wE)))
	wG = m.Env.PyErr_GivenExceptionMatches(m, m6, wF)
	a = m.M
	if wG == 0 {
		goto by
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	m7 = Fn3383(m, hR)
	a = m.M
	if m7 == 0 {
		goto by
	}
	bn = m7
	goto bu
ek:
	hS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(P)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < m8 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(hT))) = m8 + 1
eo:
	m9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < m9 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = m9 + 1
ep:
	na = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < na {
		goto bz
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = nb
	if nb != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bz:
	nc = 3
	nd = b + 24
	bo = hT
	cn = hS
	goto el
em:
	nn = m.G1
	wJ = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[23])))
	hU = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[58])))
	wK = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, wJ, hU, wK)
	a = m.M
	if co == 0 {
		goto eq
	}
	no = *(*int32)(unsafe.Add(a, uint32(co)))
	if no < 1073741824 {
		goto er
	}
	if k == co {
		p = k
		goto X
	}
bA:
	hX = 0
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[59])))
	ns = Fn3553(m, k, wQ)
	a = m.M
	if hX <= ns {
		goto es
	}
	A = e
	B = d
	C = 1187
	D = g
	E = h
	F = hX
	G = k
	H = f
	I = d
	goto a
bB:
	A = e
	B = d
	C = 1186
	D = g
	E = h
	F = nm
	G = k
	H = f
	I = d
	goto a
bC:
	if 1073741823 < hW {
		goto bD
	}
	nr = hW + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = nr
	if nr != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	if k == cp {
		p = k
		goto X
	}
	goto bA
eq:
	nq = m.Env.PyErr_Occurred(m)
	a = m.M
	if nq == 0 {
		goto et
	}
	wL = m.G13
	wM = *(*int32)(unsafe.Add(a, uint32(wL)))
	wN = m.Env.PyErr_GivenExceptionMatches(m, nq, wM)
	a = m.M
	if wN == 0 {
		goto bB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
et:
	hV = Fn3383(m, hU)
	a = m.M
	if hV == 0 {
		goto bB
	}
	wO = *(*int32)(unsafe.Add(a, uint32(hV)))
	cp = hV
	hW = wO
	goto bC
er:
	np = no + 1
	*(*int32)(unsafe.Add(a, uint32(co))) = np
	cp = co
	hW = np
	goto bC
bD:
	if k == cp {
		p = k
		goto X
	}
	goto bA
es:
	if ns == 0 {
		goto eu
	}
	nt = m.G1
	wR = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[23])))
	hY = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[60])))
	wS = *(*int32)(unsafe.Add(a, uint32(hY)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, wR, hY, wS)
	a = m.M
	if cq == 0 {
		goto ev
	}
	nu = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < nu {
		as = cq
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = nu + 1
	as = cq
bE:
	wW = *(*int32)(unsafe.Add(a, uint32(as)+4))
	wX = m.G27
	if wW == wX {
		goto ew
	}
	cr = as
	nB = -2147483646
	nC = b + 28
	bp = 0
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	wY = m.G1
	wZ = *(*int32)(unsafe.Add(a, uint32(wY)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = wZ
	r = Fn3379(m, cr, nC, nB)
	a = m.M
	if bp == 0 {
		goto Z
	}
	nD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < nD {
		goto Z
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = nE
	if nE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
Z:
	nF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < nF {
		goto bF
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = nG
	if nG != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bF:
	nH = 0
	if r != 0 {
		goto ey
	}
	nI = 0
	X = e
	Y = b
	Z = d
	aa = c
	ab = t
	ac = 1188
	ad = g
	ae = h
	af = nI
	ag = nI
	ah = nH
	ai = k
	aj = f
	ak = d
	goto b
bG:
	A = e
	B = d
	C = 1188
	D = g
	E = h
	F = hX
	G = k
	H = f
	I = d
	goto a
bH:
	cK = 0
	bY = cK
	bZ = e
	b0 = b
	b1 = d
	b2 = c
	b3 = t
	b4 = 1194
	b5 = g
	b6 = h
	b7 = cK
	b8 = r
	b9 = cK
	ca = cK
	cb = cK
	cc = k
	cd = f
	ce = d
	cf = c
	goto o
c:
	o8 = m.G5
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	if 1073741823 < o9 {
		pb = o8
		goto ez
	}
	pa = m.G5
	*(*int32)(unsafe.Add(a, uint32(pa))) = o9 + 1
	pb = pa
ez:
	hh = e
	hi = b
	hj = d
	hk = c
	hl = pb
	hm = g
	hn = h
	ho = aQ
	hp = 0
	hq = 0
	hr = k
	hs = f
	ht = d
	goto cV
aa:
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
	aQ = in
	goto c
x:
	oO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oO {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = oO + 1
eA:
	oP = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[23])))
	ij = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[62])))
	xG = *(*int32)(unsafe.Add(a, uint32(ij)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, xF, ij, xG)
	a = m.M
	if cF == 0 {
		goto eB
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < oQ {
		aO = cF
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = oQ + 1
	aO = cF
bI:
	oT = 0
	cG = Fn3481(m, aO, r, oT)
	a = m.M
	if cG != 0 {
		goto eC
	}
	cH = 0
	bE = oT
	bF = e
	bG = b
	bH = d
	bI = c
	bJ = t
	bK = 1194
	bL = g
	bM = h
	bN = cH
	bO = r
	bP = cH
	bQ = aO
	bR = cH
	bS = cH
	bT = k
	bU = f
	bV = d
	bW = cH
	bX = c
	goto r
f:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ii
	xB = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = xC
	oK = 1193
	xD = m.G6
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	cE = Fn3379(m, xE, b+28, -2147483647)
	a = m.M
	if cE == ii {
		by = e
		bz = oK
		bA = g
		bB = r
		bC = ii
		bD = k
		goto e
	}
	ff = 0
	Fn3418(m, cE, ff, ff, ff)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < oL {
		by = e
		bz = oK
		bA = g
		bB = r
		bC = ff
		bD = k
		goto e
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = oM
	oN = 1193
	fg = 0
	if oM != 0 {
		X = e
		Y = b
		Z = d
		aa = c
		ab = t
		ac = oN
		ad = g
		ae = h
		af = r
		ag = fg
		ah = fg
		ai = k
		aj = f
		ak = d
		goto b
	}
	tD = cE
	tE = e
	tF = b
	tG = d
	tH = c
	tI = t
	tJ = oN
	tK = g
	tL = h
	tM = r
	tN = fg
	tO = k
	tP = f
	tQ = d
	tR = fg
	goto aI
y:
	oG = 1189
	at = m.Env.PyObject_RichCompare(m, r, aJ, int32(2))
	a = m.M
	if at == 0 {
		by = e
		bz = oG
		bA = g
		bB = r
		bC = nH
		bD = k
		goto e
	}
	xw = m.G22
	if at == xw {
		goto bJ
	}
	xx = m.G21
	if at == xx {
		goto bJ
	}
	xy = m.G5
	if at != xy {
		goto eD
	}
bJ:
	xz = m.G22
	ih = base.B2i32(at == xz)
eE:
	oH = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < oH {
		goto bK
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = oI
	if oI != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bK:
	oJ = 0
	if ih < oJ {
		by = e
		bz = oG
		bA = g
		bB = r
		bC = oJ
		bD = k
		goto e
	}
	if ih == 0 {
		goto x
	}
	goto f
eu:
	nK = 0
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[64])))
	nL = Fn3553(m, k, xb)
	a = m.M
	if nK <= nL {
		goto eF
	}
	A = e
	B = d
	C = 1195
	D = g
	E = h
	F = nK
	G = k
	H = f
	I = d
	goto a
ev:
	nv = m.Env.PyErr_Occurred(m)
	a = m.M
	if nv == 0 {
		goto eG
	}
	wT = m.G13
	wU = *(*int32)(unsafe.Add(a, uint32(wT)))
	wV = m.Env.PyErr_GivenExceptionMatches(m, nv, wU)
	a = m.M
	if wV == 0 {
		goto bG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eG:
	nw = Fn3383(m, hY)
	a = m.M
	if nw == 0 {
		goto bG
	}
	as = nw
	goto bE
ew:
	hZ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	nx = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < nx {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(h0))) = nx + 1
eH:
	ny = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < ny {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = ny + 1
eI:
	nz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < nz {
		goto bL
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = nA
	if nA != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bL:
	cr = hZ
	nB = 3
	nC = b + 24
	bp = h0
	goto ex
ey:
	w0 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[65])))
	w1 = m.G5
	if aJ != w1 {
		goto eJ
	}
	w2 = m.G5
	if r != w2 {
		goto y
	}
	goto f
eJ:
	h1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	w3 = m.G25
	if h1 == w3 {
		goto y
	}
	w4 = m.G24
	if h1 != w4 {
		goto eK
	}
	if r == aJ {
		goto f
	}
	goto y
eK:
	w5 = m.G30
	if h1 != w5 {
		goto y
	}
	if r == aJ {
		goto f
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	w6 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if h2 != w6 {
		goto x
	}
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	if w7 != w8 {
		goto x
	}
	if h2 == 1 {
		goto f
	}
	nJ = 16
	w9 = m.Env.Memcmp(m, r+nJ, aJ+nJ, h2)
	a = m.M
	if w9 == 0 {
		goto f
	}
	goto x
eF:
	e8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if nL == 0 {
		goto eL
	}
	if 1073741823 < e8 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e8 + 1
eM:
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[66])))
	aK = Fn3367(m, xd)
	a = m.M
	if aK != 0 {
		goto eN
	}
	cs = 0
	gl = cs
	gm = e
	gn = b
	gp = d
	gq = c
	gr = t
	gs = 1196
	gt = g
	gu = h
	gv = c
	gw = cs
	gx = cs
	gy = cs
	gz = cs
	gA = k
	gB = f
	gC = d
	goto aL
bM:
	bs = 0
	f2 = bs
	f3 = e
	f4 = b
	f5 = d
	f6 = c
	f7 = t
	f8 = 1196
	f9 = g
	ga = h
	gb = c
	gc = bs
	gd = bs
	ge = bs
	gf = bs
	gg = k
	gh = f
	gi = d
	gj = aK
	gk = bs
	goto aM
bN:
	ig = 0
	bE = oz
	bF = e
	bG = b
	bH = d
	bI = c
	bJ = t
	bK = oA
	bL = g
	bM = h
	bN = oB
	bO = ig
	bP = ig
	bQ = oC
	bR = oD
	bS = ig
	bT = k
	bU = f
	bV = d
	bW = oE
	bX = oF
	goto r
eL:
	if 1073741823 < e8 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e8 + 1
eO:
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[67])))
	aM = Fn3367(m, xn)
	a = m.M
	if aM != 0 {
		goto eP
	}
	h9 = 0
	gT = c
	gU = e
	gV = b
	gW = d
	gX = c
	gY = t
	gZ = 1198
	g0 = g
	g1 = h
	g2 = h9
	g3 = h9
	g4 = h9
	g5 = k
	g6 = f
	g7 = d
	goto aJ
eN:
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[60])))
	ay = Fn3367(m, xf)
	a = m.M
	if ay == 0 {
		goto bM
	}
	xg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	xh = m.G27
	if xg == xh {
		goto eQ
	}
	ct = ay
	nQ = b + 28
	nR = -2147483646
	h5 = 0
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = xj
	bq = Fn3379(m, ct, nQ, nR)
	a = m.M
	Fn3355(m, h5)
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nS {
		goto bO
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = nT
	if nT != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bO:
	if bq == 0 {
		goto bM
	}
	nU = 0
	cu = Fn3481(m, aK, bq, nU)
	a = m.M
	if cu != 0 {
		goto eS
	}
	nV = 0
	oz = nU
	oA = 1196
	oB = c
	oC = bq
	oD = nV
	oE = aK
	oF = nV
	goto bN
eQ:
	h3 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	nM = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < nM {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = nM + 1
eT:
	nN = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < nN {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(h3))) = nN + 1
eU:
	nO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nO {
		goto bP
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nP
	if nP != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bP:
	ct = h3
	nQ = b + 24
	nR = 3
	h5 = h4
	goto eR
eS:
	nW = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < nW {
		goto bQ
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nX
	if nX != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bQ:
	nY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < nY {
		goto bR
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = nZ
	if nZ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bR:
	xk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xl = m.G27
	if xk == xl {
		goto eV
	}
	e9 = b + 28
	cx = 0
	fa = -2147483647
	aL = c
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cu
	fb = Fn3379(m, aL, e9, fa)
	a = m.M
	Fn3355(m, cx)
	a = m.M
	n4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < n4 {
		goto bS
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = n5
	if n5 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bS:
	n6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < n6 {
		goto bT
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = n7
	if n7 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bT:
	if fb != 0 {
		goto eW
	}
	fX = 1196
	fY = k
	goto w
eV:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < n0 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = n0 + 1
eX:
	n1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < n1 {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = n1 + 1
eY:
	h6 = 2
	h7 = b + 24
	n2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n2 {
		e9 = h7
		cx = cw
		fa = h6
		aL = cv
		goto ab
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n3
	if n3 != 0 {
		e9 = h7
		cx = cw
		fa = h6
		aL = cv
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e9 = h7
	cx = cw
	fa = h6
	aL = cv
	goto ab
eW:
	n8 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if !(n8 <= 1073741823) {
		aQ = 0
		goto c
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = n9
	h8 = 0
	if n9 == h8 {
		im = fb
		in = h8
		goto aa
	}
	aQ = h8
	goto c
eP:
	xo = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[60])))
	az = Fn3367(m, xp)
	a = m.M
	if az == 0 {
		goto bU
	}
	xq = *(*int32)(unsafe.Add(a, uint32(az)+4))
	xr = m.G27
	if xq == xr {
		goto eZ
	}
	cy = az
	oe = -2147483646
	of = b + 28
	ic = 0
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ic
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	xs = m.G1
	xt = *(*int32)(unsafe.Add(a, uint32(xs)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = xt
	br = Fn3379(m, cy, of, oe)
	a = m.M
	Fn3355(m, ic)
	a = m.M
	og = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < og {
		goto bV
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = oh
	if oh != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bV:
	if br == 0 {
		goto bU
	}
	oi = 0
	cz = Fn3481(m, aM, br, oi)
	a = m.M
	if cz != 0 {
		goto e1
	}
	oj = 0
	oz = c
	oA = 1198
	oB = oj
	oC = br
	oD = oi
	oE = oj
	oF = aM
	goto bN
bU:
	cD = 0
	bY = c
	bZ = e
	b0 = b
	b1 = d
	b2 = c
	b3 = t
	b4 = 1198
	b5 = g
	b6 = h
	b7 = cD
	b8 = cD
	b9 = cD
	ca = cD
	cb = cD
	cc = k
	cd = f
	ce = d
	cf = aM
	goto o
eZ:
	ia = *(*int32)(unsafe.Add(a, uint32(az)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(az)+12))
	oa = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < oa {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = oa + 1
e2:
	ob = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < ob {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = ob + 1
e3:
	oc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < oc {
		goto bW
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = od
	if od != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bW:
	cy = ia
	oe = 3
	of = b + 24
	ic = ib
	goto e0
e1:
	ok = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ok {
		goto bX
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ol
	if ol != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bX:
	om = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < om {
		goto bY
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = on
	if on != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bY:
	xu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xv = m.G27
	if xu == xv {
		goto e4
	}
	fc = b + 28
	cC = 0
	fd = -2147483647
	aN = c
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cz
	fe = Fn3379(m, aN, fc, fd)
	a = m.M
	Fn3355(m, cC)
	a = m.M
	os = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < os {
		goto bZ
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ot
	if ot != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bZ:
	ou = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ou {
		goto b0
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ov
	if ov != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
b0:
	if fe != 0 {
		goto e5
	}
	fX = 1198
	fY = k
	goto w
e4:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oo = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < oo {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = oo + 1
e6:
	op = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < op {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = op + 1
e7:
	id = 2
	ie = b + 24
	oq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oq {
		fc = ie
		cC = cB
		fd = id
		aN = cA
		goto ac
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = or
	if or != 0 {
		fc = ie
		cC = cB
		fd = id
		aN = cA
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	fc = ie
	cC = cB
	fd = id
	aN = cA
	goto ac
e5:
	ow = *(*int32)(unsafe.Add(a, uint32(fe)))
	if !(ow <= 1073741823) {
		aQ = 0
		goto c
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = ox
	oy = 0
	if ox != 0 {
		aQ = oy
		goto c
	}
	im = fe
	in = oy
	goto aa
eD:
	xA = m.Env.PyObject_IsTrue(m, at)
	a = m.M
	ih = xA
	goto eE
eB:
	oR = m.Env.PyErr_Occurred(m)
	a = m.M
	if oR == 0 {
		goto e8
	}
	xH = m.G13
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = m.Env.PyErr_GivenExceptionMatches(m, oR, xI)
	a = m.M
	if xJ == 0 {
		goto bH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	oS = Fn3383(m, ij)
	a = m.M
	if oS == 0 {
		goto bH
	}
	aO = oS
	goto bI
eC:
	oU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < oU {
		goto b1
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oV
	if oV != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
b1:
	xK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xL = m.G27
	if xK == xL {
		goto e9
	}
	fh = b + 28
	fi = -2147483647
	aA = 0
	aP = c
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	fj = Fn3379(m, aP, fh, fi)
	a = m.M
	if aA == 0 {
		goto ae
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < o0 {
		goto ae
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = o1
	if o1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
ae:
	o2 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < o2 {
		goto b2
	}
	o3 = o2 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = o3
	if o3 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
b2:
	o4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < o4 {
		goto b3
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = o5
	if o5 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b3:
	if fj != 0 {
		goto fa
	}
	by = e
	bz = 1194
	bA = g
	bB = r
	bC = 0
	bD = k
	goto e
e9:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oW = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < oW {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = oW + 1
fb:
	oX = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < oX {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = oX + 1
fc:
	ik = 2
	il = b + 24
	oY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < oY {
		fh = il
		fi = ik
		aA = cJ
		aP = cI
		goto ad
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = oZ
	if oZ != 0 {
		fh = il
		fi = ik
		aA = cJ
		aP = cI
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	fh = il
	fi = ik
	aA = cJ
	aP = cI
	goto ad
fa:
	o6 = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < o6 {
		aQ = r
		goto c
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = o7
	if o7 != 0 {
		aQ = r
		goto c
	}
	im = fj
	in = r
	goto aa
d8:
	xP = m.Env.PyObject_GetAttr(m, l0, pi)
	a = m.M
	aR = xP
	goto d9
ea:
	pk = 0
	xQ = m.G1
	xR = *(*int32)(unsafe.Add(a, uint32(xQ)+uint32(_consts[70])))
	pl = Fn3541(m, aR, xR)
	a = m.M
	if pk <= pl {
		goto d3
	}
	pm = aR
	pn = 1201
	po = pk
	pp = p
	goto d1
b4:
	fW = 0
	gD = fW
	gE = e
	gF = b
	gG = d
	gH = c
	gI = t
	gJ = 1204
	gK = g
	gL = h
	gM = fW
	gN = fW
	gO = c
	gP = fW
	gQ = p
	gR = f
	gS = d
	goto aK
g:
	sG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < sG {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = sG + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	zt = m.G1
	zu = *(*int32)(unsafe.Add(a, uint32(zt)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	sH = 0
	fV = m.Env.PyObject_VectorcallMethod(m, zu, b+24, int32(-2147483646), sH)
	a = m.M
	sI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < sI {
		goto b5
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = sJ
	if sJ != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b5:
	if fV != 0 {
		goto fe
	}
	X = a2
	Y = b
	Z = d
	aa = c
	ab = t
	ac = 1227
	ad = a3
	ae = h
	af = sH
	ag = a4
	ah = a5
	ai = p
	aj = f
	ak = d
	goto b
b6:
	sF = 0
	a2 = e
	a3 = g
	a4 = sF
	a5 = sF
	goto g
b7:
	A = sD
	B = d
	C = sE
	D = n
	E = h
	F = fp
	G = p
	H = f
	I = d
	goto a
b8:
	fU = 0
	dn = u
	a6 = z
	do = d
	dp = 1213
	dq = n
	dr = h
	ds = j
	dt = aY
	du = 0
	dv = fU
	dw = j
	dx = p
	dy = f
	dz = d
	dA = fU
	dB = fU
	dC = fU
	goto h
b9:
	jM = u
	jN = sy
	dm = d
	jO = sz
	jP = n
	jQ = h
	jR = sA
	jS = sB
	jT = sC
	jU = j
	jV = p
	jW = f
	goto aP
af:
	sy = z
	sz = i0
	sA = aY
	sB = i1
	sC = i2
	goto b9
ag:
	i0 = iY
	i1 = 0
	i2 = iZ
	goto af
ca:
	i0 = 1215
	i1 = c
	i2 = 0
	goto af
ah:
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
	a2 = iT
	a3 = iV
	a4 = iW
	a5 = iX
	goto g
d4:
	pV = 0
	x3 = m.G1
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[49])))
	pW = m.Env.PySequence_Contains(m, e, x4)
	a = m.M
	if pV <= pW {
		goto ff
	}
	A = e
	B = d
	C = 1205
	D = g
	E = h
	F = pV
	G = p
	H = f
	I = d
	goto a
d6:
	pw = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < pw {
		goto cb
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = px
	if px != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
cb:
	py = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < py {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = py + 1
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = e
	xU = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	pz = 0
	fl = m.Env.PyObject_VectorcallMethod(m, xV, b+24, int32(-2147483646), pz)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < pA {
		goto cc
	}
	pB = pA + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = pB
	if pB != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
cc:
	if fl == 0 {
		A = e
		B = d
		C = 1203
		D = g
		E = h
		F = pz
		G = p
		H = f
		I = d
		goto a
	}
	pC = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < pC {
		goto cd
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = pD
	if pD != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
cd:
	pE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pE {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = pE + 1
fh:
	pF = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[23])))
	ip = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[71])))
	xX = *(*int32)(unsafe.Add(a, uint32(ip)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, xW, ip, xX)
	a = m.M
	if cM == 0 {
		goto fi
	}
	pG = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < pG {
		bt = cM
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = pG + 1
	bt = cM
ce:
	x1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x2 = m.G27
	if x1 == x2 {
		goto fj
	}
	fm = b + 28
	aB = 0
	fn = -2147483647
	aS = c
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aB
	fo = Fn3379(m, aS, fm, fn)
	a = m.M
	if aB == 0 {
		goto aj
	}
	pN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < pN {
		goto aj
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = pO
	if pO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aj:
	pP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < pP {
		goto cf
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = pQ
	if pQ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cf:
	pR = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < pR {
		goto cg
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = pS
	if pS != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cg:
	if fo != 0 {
		goto fk
	}
	fX = 1204
	fY = p
	goto w
fi:
	pH = m.Env.PyErr_Occurred(m)
	a = m.M
	if pH == 0 {
		goto fl
	}
	xY = m.G13
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)))
	x0 = m.Env.PyErr_GivenExceptionMatches(m, pH, xZ)
	a = m.M
	if x0 == 0 {
		goto b4
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fl:
	pI = Fn3383(m, ip)
	a = m.M
	if pI == 0 {
		goto b4
	}
	bt = pI
	goto ce
fj:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	pJ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < pJ {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = pJ + 1
fm:
	pK = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < pK {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = pK + 1
fn:
	iq = 2
	ir = b + 24
	pL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < pL {
		fm = ir
		aB = cO
		fn = iq
		aS = cN
		goto ai
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = pM
	if pM != 0 {
		fm = ir
		aB = cO
		fn = iq
		aS = cN
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	fm = ir
	aB = cO
	fn = iq
	aS = cN
	goto ai
fk:
	pT = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < pT {
		goto b6
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = pU
	cP = 0
	if pU == cP {
		iT = e
		iU = fo
		iV = g
		iW = cP
		iX = cP
		goto ah
	}
	a2 = e
	a3 = g
	a4 = cP
	a5 = cP
	goto g
ff:
	if pW != 1 {
		goto fo
	}
	pX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pX {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = pX + 1
fp:
	pY = m.G1
	x5 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x5
	x6 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	fp = 0
	n = m.Env.PyObject_VectorcallMethod(m, x6, b+24, int32(-2147483646), fp)
	a = m.M
	pZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pZ {
		goto ch
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p0
	if p0 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ch:
	if n != 0 {
		goto fq
	}
	A = e
	B = d
	C = 1209
	D = g
	E = h
	F = fp
	G = p
	H = f
	I = d
	goto a
ak:
	bu = b + 28
	W = it
	K = 0
z:
	if ft != 0 {
		goto fr
	}
	yq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	yr = m.G28
	qi = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if yq != yr {
		goto fs
	}
	if qi <= W {
		goto A
	}
	ys = *(*int32)(unsafe.Add(a, uint32(z)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(ys+W<<2)))
	qj = *(*int32)(unsafe.Add(a, uint32(iu)))
	if qj < 1073741824 {
		ql = qj
		iw = iu
		goto ci
	}
	ix = iu
cj:
	c3 = W + 1
	aY = ix
ft:
	if K == 0 {
		goto al
	}
	rS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rS {
		goto al
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rT
	if rT != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
al:
	rU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < rU {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = rU + 1
fu:
	rV = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[72])))
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[73])))
	y8 = m.Env.PyObject_GetOptionalAttr(m, y7, rW, b+24)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c4 != 0 {
		goto fv
	}
	y9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if y9 != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rW
	za = m.G1
	zb = m.G11
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	zd = m.Env.PyErr_Format(m, zc, za+70190, b+16)
	a = m.M
	goto b8
fo:
	qc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qc {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qc + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	yo = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	qd = 0
	fr = m.Env.PyObject_VectorcallMethod(m, yp, b+24, int32(-2147483645), qd)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qe {
		goto ck
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = qf
	if qf != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ck:
	if fr != 0 {
		goto fx
	}
	A = e
	B = d
	C = 1225
	D = g
	E = h
	F = qd
	G = p
	H = f
	I = d
	goto a
fq:
	if g == 0 {
		goto am
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p1 {
		goto am
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = p2
	if p2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
am:
	x7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	x8 = m.G28
	x9 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[33])))
	if x7 != x8 {
		goto fy
	}
	ya = Fn3575(m, n, is)
	a = m.M
	u = ya
cl:
	if u != 0 {
		goto fz
	}
	sD = e
	sE = 1210
	goto b7
fy:
	yb = m.G5
	if is == yb {
		yc = m.Env.PyLong_FromSsize_t(m, int32(0))
		a = m.M
		yd = Fn3576(m, n, yc)
		a = m.M
		u = yd
		goto cl
	}
	ye = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = is
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	yg = m.Env.PyObject_VectorcallMethod(m, yf, b+24, int32(-2147483646), int32(0))
	a = m.M
	u = yg
	goto cl
fz:
	p3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p3 {
		goto cm
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p4
	if p4 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cm:
	yh = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[25])))
	yi = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p6 = *(*int32)(unsafe.Add(a, uint32(yi)+72))
	if p6 == 0 {
		goto fA
	}
	yj = m.T0[p6].(func(*base.Module, int32, int32) int32)(m, l0, p5)
	a = m.M
	j = yj
fB:
	if j != 0 {
		goto fC
	}
	sD = u
	sE = 1211
	goto b7
fA:
	yk = m.Env.PyObject_GetAttr(m, l0, p5)
	a = m.M
	j = yk
	goto fB
fC:
	p7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	yl = m.G28
	if p7 == yl {
		goto fD
	}
	ym = m.G29
	if p7 != ym {
		goto fE
	}
fD:
	p8 = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p9 {
		z = n
		ft = p8
		it = p8
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p9 + 1
	qa = 0
	z = n
	ft = qa
	it = qa
	goto ak
fE:
	fq = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if fq == 0 {
		by = u
		bz = 1212
		bA = n
		bB = fp
		bC = j
		bD = p
		goto e
	}
	yn = *(*int32)(unsafe.Add(a, uint32(fq)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(yn)+112))
	if qb != 0 {
		z = fq
		ft = qb
		it = -1
		goto ak
	}
	sQ = u
	sR = fq
	sS = 1212
	sT = n
	sU = 0
	sV = j
	sW = p
	goto d2
fx:
	qg = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < qg {
		goto b6
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = qh
	fs = 0
	if qh != 0 {
		a2 = e
		a3 = g
		a4 = fs
		a5 = fs
		goto g
	}
	iT = e
	iU = fr
	iV = g
	iW = fs
	iX = fs
	goto ah
cn:
	da = u
	db = rP
	dc = d
	dd = rQ
	de = n
	df = h
	dg = rR
	dh = 0
	di = j
	dj = p
	dk = f
	dl = d
	goto i
A:
	qo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qo {
		goto co
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qp
	if qp != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
co:
	qq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qq {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qq + 1
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	qr = 0
	yw = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[74])))
	fu = m.Env.PyObject_VectorcallMethod(m, yx, b+24, int32(-2147483645), qr)
	a = m.M
	Fn3355(m, l0)
	a = m.M
	if fu != 0 {
		goto fG
	}
	rO = 1216
fH:
	X = u
	Y = b
	Z = d
	aa = c
	ab = t
	ac = rO
	ad = n
	ae = h
	af = qr
	ag = K
	ah = j
	ai = p
	aj = f
	ak = d
	goto b
fr:
	qm = m.T0[ft].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if qm != 0 {
		c3 = W
		aY = qm
		goto ft
	}
	qn = m.Env.PyErr_Occurred(m)
	a = m.M
	if qn == 0 {
		goto A
	}
	yt = m.G18
	yu = *(*int32)(unsafe.Add(a, uint32(yt)))
	yv = Fn3408(m, qn, yu)
	a = m.M
	if yv != 0 {
		goto fI
	}
	rP = z
	rQ = 1212
	rR = K
	goto cn
ci:
	*(*int32)(unsafe.Add(a, uint32(iw))) = ql + 1
	ix = iw
	goto cj
fs:
	if qi <= W {
		goto A
	}
	iv = *(*int32)(unsafe.Add(a, uint32(z+16+W<<2)))
	qk = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < qk {
		ix = iv
		goto cj
	}
	ql = qk
	iw = iv
	goto ci
fI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
fG:
	qs = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < qs {
		goto cp
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = qt
	if qt != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
cp:
	qu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	yy = m.G28
	if qu == yy {
		goto fJ
	}
	yz = m.G29
	if qu != yz {
		goto fK
	}
fJ:
	qv = 0
	qw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < qw {
		x = n
		fw = qv
		iy = qv
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = qw + 1
	qx = 0
	x = n
	fw = qx
	iy = qx
cq:
	Q = K
	au = iy
an:
	if fw != 0 {
		goto fL
	}
	yB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	yC = m.G28
	qz = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if yB != yC {
		goto fM
	}
	if qz <= au {
		goto B
	}
	yD = *(*int32)(unsafe.Add(a, uint32(x)+12))
	iz = *(*int32)(unsafe.Add(a, uint32(yD+au<<2)))
	qA = *(*int32)(unsafe.Add(a, uint32(iz)))
	if qA < 1073741824 {
		iB = iz
		qC = qA
		goto cr
	}
	iC = iz
cs:
	R = iC
	fx = au + 1
fN:
	if Q == 0 {
		goto ao
	}
	qH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < qH {
		goto ao
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = qI
	if qI != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ao:
	qJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qJ {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = qJ + 1
fO:
	yH = *(*int32)(unsafe.Add(a, uint32(j)+4))
	yI = m.G27
	if yH == yI {
		goto fP
	}
	fy = -2147483647
	fz = bu
	aC = 0
	aT = j
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aC
	fA = Fn3379(m, aT, fz, fy)
	a = m.M
	if aC == 0 {
		goto aq
	}
	qO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < qO {
		goto aq
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = qP
	if qP != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aq:
	qQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < qQ {
		goto ct
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = qR
	if qR != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ct:
	qS = 0
	if fA != 0 {
		goto fQ
	}
	fM = 1218
	fN = qS
ar:
	da = u
	db = x
	dc = d
	dd = fM
	de = n
	df = h
	dg = R
	dh = fN
	di = j
	dj = p
	dk = f
	dl = d
	goto i
cu:
	rP = rM
	rQ = 1217
	rR = rN
	goto cn
fK:
	fv = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if fv == 0 {
		rO = 1217
		goto fH
	}
	yA = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	qy = *(*int32)(unsafe.Add(a, uint32(yA)+112))
	if qy == 0 {
		rM = fv
		rN = K
		goto cu
	}
	x = fv
	fw = qy
	iy = -1
	goto cq
cv:
	i6 = u
	i7 = x
	i8 = d
	i9 = 1220
	ja = n
	jb = h
	jc = R
	jd = c
	je = j
	jf = p
	jg = f
	jh = d
	ji = 0
	goto S
fR:
	iN = 0
	jx = u
	jy = x
	jz = d
	jA = 1223
	jB = n
	jC = h
	jD = R
	jE = iN
	jF = j
	jG = p
	jH = f
	jI = d
	jJ = iN
	jK = iN
	jL = c
	goto Q
B:
	qF = *(*int32)(unsafe.Add(a, uint32(x)))
	if qF <= 1073741823 {
		goto fS
	}
	a2 = u
	a3 = n
	a4 = Q
	a5 = j
	goto g
fL:
	qD = m.T0[fw].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	if qD != 0 {
		R = qD
		fx = au
		goto fN
	}
	qE = m.Env.PyErr_Occurred(m)
	a = m.M
	if qE == 0 {
		goto B
	}
	yE = m.G18
	yF = *(*int32)(unsafe.Add(a, uint32(yE)))
	yG = Fn3408(m, qE, yF)
	a = m.M
	if yG == 0 {
		rM = x
		rN = Q
		goto cu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
cr:
	*(*int32)(unsafe.Add(a, uint32(iB))) = qC + 1
	iC = iB
	goto cs
fM:
	if qz <= au {
		goto B
	}
	iA = *(*int32)(unsafe.Add(a, uint32(x+16+au<<2)))
	qB = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < qB {
		iC = iA
		goto cs
	}
	iB = iA
	qC = qB
	goto cr
fS:
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = qG
	if qG == 0 {
		iT = u
		iU = x
		iV = n
		iW = Q
		iX = j
		goto ah
	}
	a2 = u
	a3 = n
	a4 = Q
	a5 = j
	goto g
fP:
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	qK = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < qK {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = qK + 1
fT:
	qL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < qL {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = qL + 1
fU:
	iD = 2
	iE = b + 24
	qM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qM {
		fy = iD
		fz = iE
		aC = cR
		aT = cQ
		goto ap
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qN
	if qN != 0 {
		fy = iD
		fz = iE
		aC = cR
		aT = cQ
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	fy = iD
	fz = iE
	aC = cR
	aT = cQ
	goto ap
fQ:
	qT = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < qT {
		goto cw
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = qU
	if qU != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
cw:
	yJ = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[30])))
	yK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(yK)+72))
	if qW == 0 {
		goto fV
	}
	yL = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, l0, qV)
	a = m.M
	aU = yL
fW:
	qX = 1219
	if aU == 0 {
		fM = qX
		fN = qS
		goto ar
	}
	qY = 0
	yN = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[32])))
	qZ = Fn3487(m, aU, yO)
	a = m.M
	if qY <= qZ {
		goto fX
	}
	fB = 0
	dn = u
	a6 = x
	do = d
	dp = qX
	dq = n
	dr = h
	ds = fB
	dt = R
	du = qY
	dv = aU
	dw = j
	dx = p
	dy = f
	dz = d
	dA = fB
	dB = fB
	dC = fB
	goto h
fV:
	yM = m.Env.PyObject_GetAttr(m, l0, qV)
	a = m.M
	aU = yM
	goto fW
fX:
	q0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < q0 {
		goto cx
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = q1
	if q1 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cx:
	fC = *(*int32)(unsafe.Add(a, uint32(c)))
	if qZ == 0 {
		goto fY
	}
	if 1073741823 < fC {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fC + 1
fZ:
	q2 = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[23])))
	iF = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[24])))
	yQ = *(*int32)(unsafe.Add(a, uint32(iF)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, yP, iF, yQ)
	a = m.M
	if cS == 0 {
		goto f0
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < q3 {
		bv = cS
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = q3 + 1
	bv = cS
cy:
	yU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yV = m.G27
	if yU == yV {
		goto f1
	}
	aV = c
	fD = bu
	aD = 0
	fE = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	fF = Fn3379(m, aV, fD, fE)
	a = m.M
	if aD == 0 {
		goto at
	}
	ra = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ra {
		goto at
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = rb
	if rb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
at:
	rc = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < rc {
		goto cz
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = rd
	if rd != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cz:
	re = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < re {
		goto cA
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = rf
	if rf != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cA:
	if fF != 0 {
		goto f2
	}
	fM = 1220
	fN = 0
	goto ar
k:
	ru = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ru {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ru + 1
f3:
	rv = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[23])))
	iK = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[76])))
	y1 = *(*int32)(unsafe.Add(a, uint32(iK)+12))
	c0 = m.Env.X_PyDict_GetItem_KnownHash(m, y0, iK, y1)
	a = m.M
	if c0 == 0 {
		goto f4
	}
	rw = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < rw {
		bw = c0
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = rw + 1
	bw = c0
cB:
	y5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y6 = m.G27
	if y5 == y6 {
		goto f5
	}
	aE = 0
	fJ = bu
	fK = -2147483647
	aX = c
au:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aE
	fL = Fn3379(m, aX, fJ, fK)
	a = m.M
	if aE == 0 {
		goto av
	}
	rD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < rD {
		goto av
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = rE
	if rE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
av:
	rF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < rF {
		goto cC
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = rG
	if rG != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cC:
	rH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < rH {
		goto cD
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = rI
	if rI != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cD:
	if fL != 0 {
		goto f6
	}
	rJ = 0
	sy = x
	sz = 1223
	sA = R
	sB = rJ
	sC = rJ
	goto b9
cE:
	m.Env.X_Py_Dealloc(m, rt)
	a = m.M
	goto k
fY:
	if 1073741823 < fC {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fC + 1
f7:
	ri = 1222
	yW = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[77])))
	cV = Fn3367(m, yX)
	a = m.M
	if cV != 0 {
		goto f8
	}
	cW = 0
	dn = u
	a6 = x
	do = d
	dp = ri
	dq = n
	dr = h
	ds = c
	dt = R
	du = cW
	dv = cW
	dw = j
	dx = p
	dy = f
	dz = d
	dA = cW
	dB = cW
	dC = cW
	goto h
f0:
	q4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q4 == 0 {
		goto f9
	}
	yR = m.G13
	yS = *(*int32)(unsafe.Add(a, uint32(yR)))
	yT = m.Env.PyErr_GivenExceptionMatches(m, q4, yS)
	a = m.M
	if yT == 0 {
		goto cv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f9:
	q5 = Fn3383(m, iF)
	a = m.M
	if q5 == 0 {
		goto cv
	}
	bv = q5
	goto cy
f1:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q6 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < q6 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = q6 + 1
ga:
	q7 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < q7 {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = q7 + 1
gb:
	iG = 2
	iH = b + 24
	q8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q8 {
		aV = cT
		fD = iH
		aD = cU
		fE = iG
		goto as
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q9
	if q9 != 0 {
		aV = cT
		fD = iH
		aD = cU
		fE = iG
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aV = cT
	fD = iH
	aD = cU
	fE = iG
	goto as
f2:
	rg = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < rg {
		goto k
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = rh
	if rh == 0 {
		rt = fF
		goto cE
	}
	goto k
f8:
	yY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yZ = m.G27
	if yY == yZ {
		goto gc
	}
	fG = bu
	cZ = 0
	aW = c
	fH = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cZ
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cV
	fI = Fn3379(m, aW, fG, fH)
	a = m.M
	Fn3355(m, cZ)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < rn {
		goto cF
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ro
	if ro != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
cF:
	rp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < rp {
		goto cG
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = rq
	if rq != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cG:
	if fI != 0 {
		goto gd
	}
	fM = ri
	fN = 0
	goto ar
gc:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	rj = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < rj {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = rj + 1
ge:
	rk = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < rk {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = rk + 1
gf:
	iI = 2
	iJ = b + 24
	rl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rl {
		fG = iJ
		cZ = cY
		aW = cX
		fH = iI
		goto aw
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = rm
	if rm != 0 {
		fG = iJ
		cZ = cY
		aW = cX
		fH = iI
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	fG = iJ
	cZ = cY
	aW = cX
	fH = iI
	goto aw
gd:
	rr = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < rr {
		goto k
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = rs
	if rs != 0 {
		goto k
	}
	rt = fI
	goto cE
cH:
	goto fR
f4:
	rx = m.Env.PyErr_Occurred(m)
	a = m.M
	if rx == 0 {
		goto gg
	}
	y2 = m.G13
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)))
	y4 = m.Env.PyErr_GivenExceptionMatches(m, rx, y3)
	a = m.M
	if y4 == 0 {
		goto cH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gg:
	ry = Fn3383(m, iK)
	a = m.M
	if ry == 0 {
		goto cH
	}
	bw = ry
	goto cB
f5:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	rz = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < rz {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = rz + 1
gh:
	rA = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < rA {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = rA + 1
gi:
	iL = 2
	iM = b + 24
	rB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < rB {
		aE = c2
		fJ = iM
		fK = iL
		aX = c1
		goto au
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = rC
	if rC != 0 {
		aE = c2
		fJ = iM
		fK = iL
		aX = c1
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = c2
	fJ = iM
	fK = iL
	aX = c1
	goto au
f6:
	rK = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < rK {
		Q = R
		au = fx
		goto an
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = rL
	if rL != 0 {
		Q = R
		au = fx
		goto an
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
	Q = R
	au = fx
	goto an
fv:
	ze = *(*int32)(unsafe.Add(a, uint32(j)+4))
	zf = m.G27
	if ze == zf {
		goto gj
	}
	fO = bu
	fP = -2147483647
	aF = 0
	aZ = j
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aF
	fQ = Fn3379(m, aZ, fO, fP)
	a = m.M
	if aF == 0 {
		goto ay
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < r1 {
		goto ay
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = r2
	if r2 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ay:
	r3 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < r3 {
		goto cI
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = r4
	if r4 != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
cI:
	r5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < r5 {
		goto cJ
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = r6
	if r6 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cJ:
	r7 = 0
	if fQ != 0 {
		goto gk
	}
	iY = 1213
	iZ = r7
	goto ag
gj:
	c5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	rX = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < rX {
		goto gl
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = rX + 1
gl:
	rY = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < rY {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = rY + 1
gm:
	iO = 2
	iP = b + 24
	rZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < rZ {
		fO = iP
		fP = iO
		aF = c6
		aZ = c5
		goto ax
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = r0
	if r0 != 0 {
		fO = iP
		fP = iO
		aF = c6
		aZ = c5
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	fO = iP
	fP = iO
	aF = c6
	aZ = c5
	goto ax
gk:
	r8 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < r8 {
		goto cK
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = r9
	if r9 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
cK:
	zg = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[30])))
	zh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	sb = *(*int32)(unsafe.Add(a, uint32(zh)+72))
	if sb == 0 {
		goto gn
	}
	zi = m.T0[sb].(func(*base.Module, int32, int32) int32)(m, l0, sa)
	a = m.M
	a0 = zi
gp:
	sc = 1214
	if a0 == 0 {
		iY = sc
		iZ = r7
		goto ag
	}
	sd = 0
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[32])))
	se = Fn3487(m, a0, zl)
	a = m.M
	if sd <= se {
		goto gq
	}
	i0 = sc
	i1 = sd
	i2 = a0
	goto af
gn:
	zj = m.Env.PyObject_GetAttr(m, l0, sa)
	a = m.M
	a0 = zj
	goto gp
gq:
	sf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < sf {
		goto cL
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = sg
	if sg != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
cL:
	if se == 0 {
		W = c3
		K = aY
		goto z
	}
	sh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < sh {
		goto gr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = sh + 1
gr:
	si = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[23])))
	iQ = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[27])))
	zn = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	c7 = m.Env.X_PyDict_GetItem_KnownHash(m, zm, iQ, zn)
	a = m.M
	if c7 == 0 {
		goto gs
	}
	sj = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < sj {
		bx = c7
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = sj + 1
	bx = c7
cM:
	zr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zs = m.G27
	if zr == zs {
		goto gt
	}
	fR = bu
	fS = -2147483647
	aG = 0
	a1 = c
az:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	fT = Fn3379(m, a1, fR, fS)
	a = m.M
	if aG == 0 {
		goto aA
	}
	sq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < sq {
		goto aA
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = sr
	if sr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aA:
	ss = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ss {
		goto cN
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = st
	if st != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cN:
	su = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < su {
		goto cO
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = sv
	if sv != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cO:
	if fT != 0 {
		goto gu
	}
	iY = 1215
	iZ = 0
	goto ag
gs:
	sk = m.Env.PyErr_Occurred(m)
	a = m.M
	if sk == 0 {
		goto gv
	}
	zo = m.G13
	zp = *(*int32)(unsafe.Add(a, uint32(zo)))
	zq = m.Env.PyErr_GivenExceptionMatches(m, sk, zp)
	a = m.M
	if zq == 0 {
		goto ca
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gv:
	sl = Fn3383(m, iQ)
	a = m.M
	if sl == 0 {
		goto ca
	}
	bx = sl
	goto cM
gt:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sm = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < sm {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = sm + 1
gw:
	sn = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < sn {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = sn + 1
gx:
	iR = 2
	iS = b + 24
	so = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < so {
		fR = iS
		fS = iR
		aG = c9
		a1 = c8
		goto az
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = sp
	if sp != 0 {
		fR = iS
		fS = iR
		aG = c9
		a1 = c8
		goto az
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	fR = iS
	fS = iR
	aG = c9
	a1 = c8
	goto az
gu:
	sw = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < sw {
		W = c3
		K = aY
		goto z
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = sx
	if sx != 0 {
		W = c3
		K = aY
		goto z
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
	W = c3
	K = aY
	goto z
fe:
	sK = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < sK {
		goto cP
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = sL
	if sL != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
cP:
	sM = m.G5
	sN = *(*int32)(unsafe.Add(a, uint32(sM)))
	if 1073741823 < sN {
		sP = sM
		goto gy
	}
	sO = m.G5
	*(*int32)(unsafe.Add(a, uint32(sO))) = sN + 1
	sP = sO
gy:
	kt = a2
	ku = b
	kv = d
	kw = c
	kx = sP
	ky = a3
	kz = h
	kA = 0
	kB = a4
	kC = a5
	kD = p
	kE = f
	kF = d
	goto cU
}
func Fn7346(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, c, e, k, l, d int32
	f = m.G5
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if b != g {
		goto a
	}
	h = m.G5
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if i != j {
		goto a
	}
	c = 1
	if b == c {
		d = c
		goto b
	}
	e = 16
	k = m.G5
	l = m.Env.Memcmp(m, l0+e, k+e, b)
	a = m.M
	if l == 0 {
		d = c
		goto b
	}
a:
	d = 0
b:
	return d
}
func Fn10967(m *base.Module, l0 int32) int32 {
	a := m.M
	var ma, b, mb, ep, mc, eq, md, me, aI, d, mf, mg, mh, mi, er, mj int32
	var mk, es, t, et, eu, ml, mm, mn, mo, ev, ew, ex, aJ, ey, mp, ez int32
	var mq, eA, mr, ms, I, eB, cH, eC, mt, eD, eE, bE, mu, mv, eF, eG int32
	var eH, eI, aK, eJ, mw, bF, mx, my, mz, mA, mB, an, eK, eL, eM, eN int32
	var mC, mD, dr, mE, mF, mG, bG, cI, eO, ds, eP, eQ, mH, mI, eR, ay int32
	var eS, eT, eU, eV, a1, eW, eX, bH, dt, z, mJ, eY, mK, eZ, mL, mM int32
	var e0, e1, du, e2, e3, mN, e4, mO, e5, mP, mQ, J, e6, e7, a2, mR int32
	var mS, c, e8, dv, e9, fa, fb, cJ, cK, fc, mT, fd, mU, fe, mV, mW int32
	var K, ff, mX, mY, mZ, m0, fg, fh, fi, fj, fk, m1, fl, m2, fm, m3 int32
	var m4, az, fn, m5, dw, m6, bI, fo, fp, m7, m8, m9, fq, aL, fr, fs int32
	var ft, fu, fv, fw, fx, na, fy, nb, fz, nc, nd, aM, ne, nf, ng, nh int32
	var fA, ni, nj, fB, a3, g, fC, fD, dx, fE, o, fF, nk, nl, fG, fH int32
	var fI, dy, cL, nm, fJ, dz, w, dA, cM, dB, x, W, nn, no, fK, np int32
	var dC, fL, dD, fM, fN, dE, dF, fO, fP, nq, nr, ns, fQ, fR, fS, fT int32
	var nt, nu, nv, fU, fV, fW, fX, nw, dG, cN, fY, u, nx, ny, nz, nA int32
	var fZ, f0, f1, f2, nB, nC, bJ, bK, f3, f4, dH, dI, f5, f6, aA, aN int32
	var cO, cP, dJ, f7, f8, f9, ga, gb, gc, nD, dK, nE, bL, gd, ge, nF int32
	var nG, nH, gf, L, nI, gg, nJ, gh, nK, nL, aO, gi, gj, nM, gk, nN int32
	var gl, nO, nP, a4, gm, nQ, nR, bM, bN, gn, gp, dL, dM, gq, gr, aP int32
	var cQ, aB, cR, gs, A, gt, gu, gv, gw, gx, gy, gz, gA, gB, nS, nT int32
	var nU, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, gP, nV int32
	var dN, cS, gQ, ao, gR, nW, gS, gT, a5, B, gU, nX, nY, gV, gW, gX int32
	var cT, cU, dO, nZ, gY, v, cV, dP, y, X, n0, n1, gZ, n2, dQ, g0 int32
	var dR, g1, g2, dS, dT, g3, g4, n3, n4, n5, g5, g6, g7, g8, g9, n6 int32
	var ha, hb, ap, hc, hd, he, n7, dU, n8, bO, hf, hg, n9, oa, ob, hh int32
	var aq, oc, od, bP, bQ, hi, hj, dV, dW, hk, hl, cW, aC, aQ, cX, hm int32
	var aR, hn, ho, hp, hq, oe, hr, of, hs, og, oh, ht, hu, hv, hw, q int32
	var bR, hx, hy, oi, hz, oj, hA, ok, ol, N, hB, om, on, oo, op, hC int32
	var hD, hE, hF, oq, hG, or, hH, os, ot, O, ou, ov, ow, ox, hI, hJ int32
	var hK, hL, oy, hM, oz, hN, oA, oB, aD, oC, dX, oD, oE, hO, hP, aE int32
	var aF, aG, p, bS, hQ, hR, oF, hS, oG, hT, oH, oI, P, oJ, oK, oL int32
	var oM, hU, hV, hW, hX, oN, hY, oO, hZ, oP, oQ, Q, oR, oS, oT, oU int32
	var h0, h1, h2, h3, oV, h4, oW, h5, oX, oY, aH, oZ, dY, o0, o1, h6 int32
	var h7, ar, as, h8, h9, ia, a6, e, f, aS, o2, ib, o3, ic, o4, o5 int32
	var id, ie, ig, ih, aT, o6, ii, o7, ij, o8, o9, ik, bT, il, im, pa int32
	var in, pb, io, pc, pd, R, ip, pe, pf, pg, ph, iq, ir, is, it, iu int32
	var pi, iv, pj, iw, pk, pl, at, pm, ix, pn, iy, po, pp, S, iz, iA int32
	var pq, pr, ps, pt, iB, iC, iD, iE, iF, pu, iG, pv, iH, pw, px, au int32
	var py, pz, av, pA, pB, bU, pC, pD, dZ, d0, iI, iJ, iK, iL, iM, bV int32
	var d1, iN, a7, iO, iP, iQ, iR, pE, iS, iT, iU, iV, iW, pF, pG, pH int32
	var pI, iX, iY, pJ, iZ, pK, i0, pL, pM, Y, i1, pN, d2, pO, bW, i2 int32
	var i3, pP, pQ, pR, i4, Z, i5, cY, i6, pS, i7, i8, aU, pT, pU, i9 int32
	var ja, jb, jc, aV, jd, pV, bX, pW, pX, pY, pZ, p0, bY, je, jf, p1 int32
	var p2, bZ, jg, jh, ji, jj, d3, d4, jk, jl, jm, jn, jo, a8, jp, b0 int32
	var jq, a9, jr, js, jt, ju, jv, jw, jx, d5, aW, jy, jz, jA, jB, p3 int32
	var jC, p4, jD, p5, p6, jE, jF, jG, p7, jH, p8, jI, p9, qa, aa, qb int32
	var qc, aw, b1, qd, qe, d6, d7, jJ, jK, jL, jM, jN, b2, d8, jO, ba int32
	var jP, jQ, jR, jS, aX, jT, jU, jV, jW, qf, jX, qg, jY, qh, qi, jZ int32
	var j0, j1, j2, qj, j3, qk, j4, ql, qm, T, qn, qo, qp, qq, j5, j6 int32
	var j7, j8, j9, qr, ka, qs, kb, qt, qu, ab, d9, cZ, qv, qw, ax, qx int32
	var qy, b3, kc, qz, qA, ea, eb, kd, ke, kf, kg, kh, b4, ec, ki, bb int32
	var kj, kk, kl, km, ed, qB, kn, ko, kp, kq, kr, qC, ks, qD, kt, qE int32
	var qF, r, qG, qH, qI, qJ, ku, kv, kw, aY, kx, ky, kz, kA, U, qK int32
	var kB, qL, kC, qM, qN, kD, kE, kF, kG, qO, kH, qP, kI, qQ, qR, s int32
	var qS, qT, qU, qV, kJ, kK, kL, aZ, kM, kN, kO, kP, V, qW, kQ, qX int32
	var kR, qY, qZ, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, ee, ef, eg int32
	var k2, k3, k4, k5, k6, eh, k7, c0, c1, c2, c3, c4, k8, k9, la, lb int32
	var lc, ld, le, lf, c5, ei, ej, ek, lg, C, D, E, F, G, H, lh int32
	var li, lj, lk, ll, lm, ln, c6, c7, c8, c9, da, db, dc, dd, lo, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, lp, lq, lr, ls, lt, lu, lv int32
	var lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, ac, ad, ae, af, ag, ah, ai int32
	var aj, ak, al, am, lK, lL, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz int32
	var de, df, dg, el, lM, lN, lO, lP, lQ, lR, lS, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, lT, lU, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, bs, bt, lV, lW, cA, cB, cC, cD, cE int32
	var cF, a0, cG, lX, lY, bu, bv, bw, bx, by, bz, bA, lZ, l1, h, i int32
	var j, k, l, n, l2, em, en, bB, bC, bD, l3, l4, l5, l6, l7, l8 int32
	var l9, eo int64
	_, _, _ = mu, mI, pT
	ma = m.G0
	b = ma - 16
	m.G0 = b
	mb = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[78])))
	mc = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(mc)+72))
	if eq == 0 {
		goto bN
	}
	md = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, l0, ep)
	a = m.M
	aI = md
bO:
	d = 0
	if aI != 0 {
		goto bP
	}
	cJ = 820
	cK = 0
B:
	fc = 0
	h = b
	i = d
	j = cJ
	k = cK
	l = fc
	n = fc
a:
	l2 = m.G1
	Fn10771(m, l2+17547, j, l2+2309)
	a = m.M
	em = h
	en = i
	bB = k
	bC = l
	bD = n
Z:
	if bC == 0 {
		goto C
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < l3 {
		goto C
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = l4
	if l4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
C:
	if bD == 0 {
		goto D
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < l5 {
		goto D
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = l6
	if l6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
D:
	if bB == 0 {
		goto E
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < l7 {
		goto E
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = l8
	if l8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
E:
	m.G0 = em + 16
	return en
bN:
	me = m.Env.PyObject_GetAttr(m, l0, ep)
	a = m.M
	aI = me
	goto bO
l:
	lZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < lZ {
		h = bu
		i = bv
		j = bw
		k = bx
		l = bz
		n = bA
		goto a
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = l1
	if l1 != 0 {
		h = bu
		i = bv
		j = bw
		k = bx
		l = bz
		n = bA
		goto a
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	h = bu
	i = bv
	j = bw
	k = bx
	l = bz
	n = bA
	goto a
m:
	if a0 == 0 {
		goto F
	}
	lX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lX {
		goto F
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = lY
	if lY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
F:
	if cE == 0 {
		h = cA
		i = cB
		j = cC
		k = cD
		l = cF
		n = cG
		goto a
	}
	bu = cA
	bv = cB
	bw = cC
	bx = cD
	by = cE
	bz = cF
	bA = cG
	goto l
n:
	lV = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lV {
		cA = bl
		cB = bn
		cC = bo
		cD = bp
		cE = bq
		cF = br
		a0 = bs
		cG = bt
		goto m
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lW
	if lW != 0 {
		cA = bl
		cB = bn
		cC = bo
		cD = bp
		cE = bq
		cF = br
		a0 = bs
		cG = bt
		goto m
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	cA = bl
	cB = bn
	cC = bo
	cD = bp
	cE = bq
	cF = br
	a0 = bs
	cG = bt
	goto m
g:
	if bd == 0 {
		cA = bc
		cB = be
		cC = bf
		cD = bg
		cE = bh
		cF = bi
		a0 = bj
		cG = bk
		goto m
	}
	bl = bc
	bm = bd
	bn = be
	bo = bf
	bp = bg
	bq = bh
	br = bi
	bs = bj
	bt = bk
	goto n
aa:
	lT = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lT {
		bc = dh
		bd = di
		be = dj
		bf = dk
		bg = dl
		bh = dn
		bi = do
		bj = dp
		bk = dq
		goto g
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lU
	if lU != 0 {
		bc = dh
		bd = di
		be = dj
		bf = dk
		bg = dl
		bh = dn
		bi = do
		bj = dp
		bk = dq
		goto g
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	bc = dh
	bd = di
	be = dj
	bf = dk
	bg = dl
	bh = dn
	bi = do
	bj = dp
	bk = dq
	goto g
ab:
	lS = 0
	dh = b
	di = lM
	dj = d
	dk = lN
	dl = lO
	dm = lP
	dn = lS
	do = lQ
	dp = lS
	dq = lR
	goto aa
o:
	el = 0
	lM = el
	lN = de
	lO = el
	lP = df
	lQ = dg
	lR = el
	goto ab
p:
	if cv == 0 {
		bc = cq
		bd = cr
		be = cs
		bf = ct
		bg = cu
		bh = cw
		bi = cx
		bj = cy
		bk = cz
		goto g
	}
	dh = cq
	di = cr
	dj = cs
	dk = ct
	dl = cu
	dm = cv
	dn = cw
	do = cx
	dp = cy
	dq = cz
	goto aa
c:
	lK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lK {
		cq = ac
		cr = ad
		cs = af
		ct = ag
		cu = ah
		cv = ai
		cw = aj
		cx = ak
		cy = al
		cz = am
		goto p
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lL
	if lL != 0 {
		cq = ac
		cr = ad
		cs = af
		ct = ag
		cu = ah
		cv = ai
		cw = aj
		cx = ak
		cy = al
		cz = am
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	cq = ac
	cr = ad
	cs = af
	ct = ag
	cu = ah
	cv = ai
	cw = aj
	cx = ak
	cy = al
	cz = am
	goto p
q:
	if ch == 0 {
		cq = cf
		cr = cg
		cs = ci
		ct = cj
		cu = ck
		cv = cl
		cw = cm
		cx = cn
		cy = co
		cz = cp
		goto p
	}
	ac = cf
	ad = cg
	ae = ch
	af = ci
	ag = cj
	ah = ck
	ai = cl
	aj = cm
	ak = cn
	al = co
	am = cp
	goto c
ac:
	cf = b
	cg = lB
	ch = lC
	ci = d
	cj = lD
	ck = lE
	cl = lF
	cm = lI
	cn = lG
	co = lJ
	cp = lH
	goto q
ad:
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
	lB = lr
	lC = lt
	lD = lu
	lE = lv
	lF = lw
	lG = lx
	lH = ly
	lI = lz
	lJ = lA
	goto ac
G:
	lp = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < lp {
		lB = b5
		lC = b7
		lD = b8
		lE = b9
		lF = ca
		lG = cb
		lH = cc
		lI = cd
		lJ = ce
		goto ac
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = lq
	if lq != 0 {
		cf = b
		cg = b5
		ch = b7
		ci = d
		cj = b8
		ck = b9
		cl = ca
		cm = cd
		cn = cb
		co = ce
		cp = cc
		goto q
	}
	lr = b5
	ls = b6
	lt = b7
	lu = b8
	lv = b9
	lw = ca
	lx = cb
	ly = cc
	lz = cd
	lA = ce
	goto ad
r:
	lo = 0
	b5 = c6
	b6 = c7
	b7 = c8
	b8 = c9
	b9 = da
	ca = db
	cb = dc
	cc = dd
	cd = lo
	ce = lo
	goto G
ae:
	c6 = 0
	c7 = lh
	c8 = li
	c9 = lj
	da = lk
	db = ll
	dc = lm
	dd = ln
	goto r
b:
	lh = C
	li = D
	lj = E
	lk = F
	ll = 0
	lm = G
	ln = H
	goto ae
bQ:
	mT = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[79])))
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if fe == 0 {
		goto bR
	}
	mV = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, l0, fd)
	a = m.M
	K = mV
bS:
	ff = 825
	if K != 0 {
		goto bT
	}
	h = b
	i = d
	j = ff
	k = a2
	l = c
	n = 0
	goto a
bP:
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[80])))
	mh = m.Env.PyObject_GetOptionalAttr(m, aI, mg, b+4)
	a = m.M
	if mh != 0 {
		goto bU
	}
	mi = m.G21
	er = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < er {
		goto bV
	}
	mj = m.G21
	*(*int32)(unsafe.Add(a, uint32(mj))) = er + 1
bV:
	mk = m.G21
	t = mk
bW:
	et = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < et {
		goto af
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eu
	if eu != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
af:
	ml = m.G22
	if t == ml {
		goto ag
	}
	mm = m.G21
	if t == mm {
		goto ag
	}
	mn = m.G5
	if t != mn {
		goto bX
	}
ag:
	mo = m.G22
	ex = base.B2i32(t == mo)
bY:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if ex != 0 {
		goto bZ
	}
	if 1073741823 < aJ {
		goto ah
	}
	ey = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ey
	if ey != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ah:
	mp = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[81])))
	mq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if eA == 0 {
		goto b0
	}
	mr = m.T0[eA].(func(*base.Module, int32, int32) int32)(m, l0, ez)
	a = m.M
	I = mr
b1:
	if I != 0 {
		goto b2
	}
	cJ = 821
	cK = 0
	goto B
e:
	mJ = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[80])))
	mK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(mK)+76))
	if eZ == 0 {
		goto b3
	}
	mL = m.T0[eZ].(func(*base.Module, int32, int32, int32) int32)(m, l0, eY, z)
	a = m.M
	e0 = mL
b4:
	e1 = 0
	if e1 <= e0 {
		goto b5
	}
	du = 0
	C = z
	D = du
	E = 820
	F = du
	G = e1
	H = du
	goto b
ai:
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	z = dt
	goto e
b6:
	eW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < eW {
		goto aj
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = eX
	if eX != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aj:
	bH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bH {
		z = ay
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bH + 1
	if bH == 1073741823 {
		z = ay
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bH
	if bH != 0 {
		z = ay
		goto e
	}
	dt = ay
	goto ai
ak:
	a1 = 0
	ac = b
	ad = a1
	ae = eT
	af = d
	ag = eU
	ah = a1
	ai = a1
	aj = eV
	ak = a1
	al = a1
	am = a1
	goto c
bU:
	es = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if es != 0 {
		t = es
		goto bW
	}
	eT = aI
	eU = 820
	eV = 0
	goto ak
bX:
	ev = 0
	ew = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if ev <= ew {
		ex = ew
		goto bY
	}
	de = 820
	df = t
	dg = ev
	goto o
b2:
	eB = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[82])))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[83])))
	if eC < 1 {
		goto al
	}
	mt = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	if mt != 16 {
		goto al
	}
	eD = m.G1
	eE = eC + -1
	*(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[83]))) = eE
	bE = *(*int32)(unsafe.Add(a, uint32(eD+1003972+eE<<2)+2536))
	l9 = 0
	*(*int64)(unsafe.Add(a, uint32(bE)+8)) = l9
	*(*int64)(unsafe.Add(a, uint32(bE))) = l9
	mu = m.Env.PyObject_Init(m, bE, cH)
	a = m.M
	m.Env.PyObject_GC_Track(m, bE)
	a = m.M
	aK = bE
b7:
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = I
	eJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eJ {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = eJ + 1
b8:
	mw = m.G2
	bF = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[84])))
	my = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[85])))
	mz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[86])))
	mA = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[87])))
	mB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[88])))
	an = Fn10907(m, mx, mw+5931, my, aK, mz, mA, mB)
	a = m.M
	if an == 0 {
		bG = aK
		goto H
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eK {
		goto am
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eL
	if eL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
am:
	eM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eM {
		goto an
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eN
	if eN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
an:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(an)+60)))
	mD = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+60)) = uint8(mD)
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dr
	if mC == dr {
		goto b9
	}
	mE = m.G1
	mF = m.G17
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	m.Env.PyErr_SetString(m, mG, mE+54409)
	a = m.M
	eS = dr
ca:
	eT = an
	eU = 821
	eV = eS
	goto ak
bZ:
	if 1073741823 < aJ {
		z = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ + 1
	if aJ == 1073741823 {
		z = t
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ == 0 {
		dt = t
		goto ai
	}
	z = t
	goto e
b0:
	ms = m.Env.PyObject_GetAttr(m, l0, ez)
	a = m.M
	I = ms
	goto b1
b9:
	mH = m.G5
	mI = Fn10789(m, an, mH, b+4)
	a = m.M
	eR = 0
	*(*uint8)(unsafe.Add(a, uint32(an)+60)) = uint8(eR)
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ay != 0 {
		goto b6
	}
	eS = eR
	goto ca
H:
	cI = 821
	eO = m.G1
	Fn10771(m, eO+32559, cI, eO+2309)
	a = m.M
	ds = 0
	eP = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eP {
		de = cI
		df = I
		dg = ds
		goto o
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = eQ
	if eQ != 0 {
		de = cI
		df = I
		dg = ds
		goto o
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	de = cI
	df = I
	dg = ds
	goto o
al:
	mv = *(*int32)(unsafe.Add(a, uint32(cH)+152))
	eF = m.T0[mv].(func(*base.Module, int32, int32) int32)(m, cH, 0)
	a = m.M
	if eF != 0 {
		aK = eF
		goto b7
	}
	eG = m.G5
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < eH {
		bG = eG
		goto H
	}
	eI = m.G5
	*(*int32)(unsafe.Add(a, uint32(eI))) = eH + 1
	bG = eI
	goto H
b3:
	mM = m.Env.PyObject_SetAttr(m, l0, eY, z)
	a = m.M
	e0 = mM
	goto b4
b5:
	e2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < e2 {
		goto ao
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = e3
	if e3 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	mN = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[81])))
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if e5 == 0 {
		goto cb
	}
	mP = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, l0, e4)
	a = m.M
	J = mP
cc:
	e6 = 824
	if J != 0 {
		goto cd
	}
	cJ = e6
	cK = 0
	goto B
cb:
	mQ = m.Env.PyObject_GetAttr(m, l0, e4)
	a = m.M
	J = mQ
	goto cc
cd:
	e7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e7 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = e7 + 1
ce:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a2
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	c = m.Env.PyObject_VectorcallMethod(m, mS, b+4, int32(-2147483647), a2)
	a = m.M
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto I
	}
	dv = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dv
	if dv != 0 {
		fa = dv
		goto cf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e9 {
		goto I
	}
	fa = e9
cf:
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fb
	if fb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	if c != 0 {
		goto bQ
	}
	cJ = e6
	cK = a2
	goto B
bR:
	mW = m.Env.PyObject_GetAttr(m, l0, fd)
	a = m.M
	K = mW
	goto bS
bT:
	mX = m.G22
	if K == mX {
		goto ap
	}
	mY = m.G21
	if K == mY {
		goto ap
	}
	mZ = m.G5
	if K != mZ {
		goto cg
	}
ap:
	m0 = m.G22
	fi = base.B2i32(K == m0)
ch:
	fj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fj {
		goto aq
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fk
	if fk != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	if fi == 0 {
		goto ar
	}
	m1 = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[90])))
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if fm == 0 {
		goto ci
	}
	m3 = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, l0, fl)
	a = m.M
	az = m3
cj:
	if az != 0 {
		goto ck
	}
	h = b
	i = d
	j = ff
	k = a2
	l = c
	n = 0
	goto a
J:
	lg = 0
	C = ei
	D = lg
	E = ej
	F = lg
	G = c
	H = ek
	goto b
cg:
	fg = 0
	fh = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if fg <= fh {
		fi = fh
		goto ch
	}
	ei = K
	ej = 825
	ek = fg
	goto J
as:
	ei = az
	ej = 825
	ek = 0
	goto J
at:
	c5 = 0
	ac = b
	ad = c5
	ae = o
	af = d
	ag = 828
	ah = c5
	ai = c5
	aj = lf
	ak = c
	al = c5
	am = g
	goto c
au:
	le = 0
	cf = b
	cg = k8
	ch = k9
	ci = d
	cj = la
	ck = lb
	cl = lc
	cm = le
	cn = c
	co = le
	cp = ld
	goto q
s:
	k8 = 0
	k9 = c0
	la = c1
	lb = c2
	lc = c3
	ld = c4
	goto au
t:
	aS = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aS != 0 {
		goto cl
	}
	h = b
	i = d
	j = 834
	k = e
	l = c
	n = f
	goto a
ar:
	na = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[78])))
	nb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if fz == 0 {
		goto cm
	}
	nc = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, l0, fy)
	a = m.M
	aM = nc
cn:
	if aM != 0 {
		goto co
	}
	h = b
	i = d
	j = 826
	k = a2
	l = c
	n = 0
	goto a
ci:
	m4 = m.Env.PyObject_GetAttr(m, l0, fl)
	a = m.M
	az = m4
	goto cj
ck:
	fn = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[91])))
	dw = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[92])))
	m6 = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, m5, dw, m6)
	a = m.M
	if bI == 0 {
		goto cp
	}
	fo = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fo {
		aL = bI
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fo + 1
	aL = bI
av:
	fr = 0
	fs = Fn10956(m, az, aL)
	a = m.M
	if fr <= fs {
		goto cq
	}
	C = az
	D = aL
	E = 825
	F = 0
	G = c
	H = fr
	goto b
cp:
	fp = m.Env.PyErr_Occurred(m)
	a = m.M
	if fp == 0 {
		goto cr
	}
	m7 = m.G13
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)))
	m9 = m.Env.PyErr_GivenExceptionMatches(m, fp, m8)
	a = m.M
	if m9 == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	fq = Fn10774(m, dw)
	a = m.M
	if fq == 0 {
		goto as
	}
	aL = fq
	goto av
cq:
	ft = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ft {
		goto aw
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = fu
	if fu != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aw:
	fv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fv {
		goto ax
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fw
	if fw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ax:
	if fs != 0 {
		goto ar
	}
	fx = 0
	e = fx
	f = fx
	goto t
cm:
	nd = m.Env.PyObject_GetAttr(m, l0, fy)
	a = m.M
	aM = nd
	goto cn
co:
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[93])))
	ng = m.Env.PyObject_GetOptionalAttr(m, aM, nf, b+4)
	a = m.M
	if ng != 0 {
		goto cs
	}
	nh = m.G5
	fA = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741823 < fA {
		goto ct
	}
	ni = m.G5
	*(*int32)(unsafe.Add(a, uint32(ni))) = fA + 1
ct:
	nj = m.G5
	g = nj
cu:
	fC = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fC {
		goto ay
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fD
	if fD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ay:
	dx = 0
	fE = 828
	o = m.Env.PyList_New(m, dx)
	a = m.M
	if o == dx {
		h = b
		i = d
		j = fE
		k = dx
		l = c
		n = g
		goto a
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nk = m.G28
	if fF == nk {
		goto cv
	}
	nl = m.G29
	if fF != nl {
		goto cw
	}
cv:
	fG = 0
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fH {
		w = c
		dA = fG
		cM = fG
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fH + 1
	fI = 0
	w = c
	dA = fI
	cM = fI
az:
	dB = b + 8
	x = 0
	W = dA
u:
	if cM != 0 {
		goto cx
	}
	nn = *(*int32)(unsafe.Add(a, uint32(w)+4))
	no = m.G28
	fK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if nn != no {
		goto cy
	}
	if fK <= W {
		goto v
	}
	np = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(np+W<<2)))
	fL = *(*int32)(unsafe.Add(a, uint32(dC)))
	if fL < 1073741824 {
		fN = fL
		dE = dC
		goto aA
	}
	dF = dC
aB:
	p = dF
	bS = W + 1
cz:
	if x == 0 {
		goto K
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hQ {
		goto K
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hR
	if hR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	oF = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[94])))
	oG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(oG)+72))
	if hT == 0 {
		goto cA
	}
	oH = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, p, hS)
	a = m.M
	P = oH
cB:
	if P != 0 {
		goto cC
	}
	ar = 0
	as = p
f:
	h8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if h8 <= 1073741823 {
		goto cD
	}
	k8 = ar
	k9 = o
	la = 828
	lb = 0
	lc = w
	ld = g
	goto au
cs:
	fB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if fB != 0 {
		g = fB
		goto cu
	}
	a3 = 0
	ac = b
	ad = a3
	ae = aM
	af = d
	ag = 826
	ah = a3
	ai = a3
	aj = a3
	ak = c
	al = a3
	am = a3
	goto c
cw:
	dy = 0
	cL = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if cL == dy {
		lf = dy
		goto at
	}
	nm = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(nm)+112))
	if fJ != 0 {
		w = cL
		dA = -1
		cM = fJ
		goto az
	}
	dz = 0
	ac = b
	ad = dz
	ae = o
	af = d
	ag = 828
	ah = dz
	ai = cL
	aj = dy
	ak = c
	al = dz
	am = g
	goto c
cE:
	ar = aH
	as = p
	goto f
w:
	nx = m.G22
	if g == nx {
		goto aC
	}
	ny = m.G21
	if g == ny {
		goto aC
	}
	nz = m.G5
	if g != nz {
		goto cF
	}
aC:
	nA = m.G22
	f1 = base.B2i32(g == nA)
cG:
	if f1 == 0 {
		goto cH
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f2 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = f2 + 1
cI:
	nB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nC = m.G27
	if nB != nC {
		aA = 0
		aN = g
		cO = -2147483648
		cP = dB
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f3 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = f3 + 1
cJ:
	f4 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < f4 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = f4 + 1
cK:
	dH = 1
	dI = b + 4
	f5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f5 {
		aA = bK
		aN = bJ
		cO = dH
		cP = dI
		goto L
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f6
	if f6 != 0 {
		aA = bK
		aN = bJ
		cO = dH
		cP = dI
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aA = bK
	aN = bJ
	cO = dH
	cP = dI
L:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	f7 = Fn10758(m, aN, cP, cO, dJ)
	a = m.M
	if aA == dJ {
		goto M
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < f8 {
		goto M
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f9
	if f9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
M:
	ga = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ga {
		goto aD
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gb
	if gb != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aD:
	if f7 != 0 {
		ao = f7
		goto h
	}
aE:
	ei = u
	ej = 829
	ek = g
	goto J
aF:
	if 1073741823 < dG {
		u = cN
		goto w
	}
	fY = dG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fY
	if fY != 0 {
		u = cN
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	u = cN
	goto w
aG:
	fX = m.Env.PySequence_List(m, o)
	a = m.M
	if fX != 0 {
		goto cL
	}
	lf = 0
	goto at
cM:
	fW = fU + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = fW
	dG = fW
	cN = o
	goto aF
cN:
	fV = 0
	if x == fV {
		goto cO
	}
	ar = 0
	as = x
	goto f
v:
	fQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fQ {
		goto aH
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fR
	if fR != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aH:
	if x == 0 {
		goto N
	}
	fS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fS {
		goto N
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fT
	if fT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	nt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nu = m.G28
	if nt != nu {
		goto aG
	}
	nv = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, o)
	a = m.M
	if nv == 0 {
		goto aG
	}
	fU = *(*int32)(unsafe.Add(a, uint32(o)))
	if fU <= 1073741823 {
		goto cM
	}
	u = o
	goto w
cx:
	fO = m.T0[cM].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	if fO != 0 {
		p = fO
		bS = W
		goto cz
	}
	fP = m.Env.PyErr_Occurred(m)
	a = m.M
	if fP == 0 {
		goto v
	}
	nq = m.G18
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	ns = Fn10795(m, fP, nr)
	a = m.M
	if ns == 0 {
		goto cN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
aA:
	*(*int32)(unsafe.Add(a, uint32(dE))) = fN + 1
	dF = dE
	goto aB
cy:
	if fK <= W {
		goto v
	}
	dD = *(*int32)(unsafe.Add(a, uint32(w+16+W<<2)))
	fM = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < fM {
		dF = dD
		goto aB
	}
	fN = fM
	dE = dD
	goto aA
cO:
	c0 = o
	c1 = 828
	c2 = fV
	c3 = w
	c4 = g
	goto s
cL:
	nw = *(*int32)(unsafe.Add(a, uint32(o)))
	dG = nw
	cN = fX
	goto aF
cF:
	fZ = 0
	f0 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if fZ <= f0 {
		f1 = f0
		goto cG
	}
	C = u
	D = 0
	E = 829
	F = fZ
	G = c
	H = g
	goto b
h:
	gR = 0
	nW = m.Env.PyList_Extend(m, u, ao)
	a = m.M
	if gR <= nW {
		goto cP
	}
	C = u
	D = ao
	E = 829
	F = gR
	G = c
	H = g
	goto b
cH:
	gc = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[91])))
	dK = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[95])))
	nE = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bL = m.Env.X_PyDict_GetItem_KnownHash(m, nD, dK, nE)
	a = m.M
	if bL == 0 {
		goto cQ
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gd {
		L = bL
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = gd + 1
	L = bL
aI:
	nI = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[78])))
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gh = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if gh == 0 {
		goto cR
	}
	nK = m.T0[gh].(func(*base.Module, int32, int32) int32)(m, l0, gg)
	a = m.M
	aO = nK
cS:
	gi = 0
	if aO != 0 {
		goto cT
	}
	gj = 0
	gH = L
	gI = gj
	gJ = gi
	gK = gj
cU:
	gL = gH
	gM = gI
	gN = gJ
	gO = gK
	gP = 0
cV:
	b5 = gL
	b6 = u
	b7 = gM
	b8 = 829
	b9 = gN
	ca = gO
	cb = c
	cc = g
	cd = 0
	ce = gP
	goto G
cQ:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto cW
	}
	nF = m.G13
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	nH = m.Env.PyErr_GivenExceptionMatches(m, ge, nG)
	a = m.M
	if nH == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	gf = Fn10774(m, dK)
	a = m.M
	if gf == 0 {
		goto aE
	}
	L = gf
	goto aI
cR:
	nL = m.Env.PyObject_GetAttr(m, l0, gg)
	a = m.M
	aO = nL
	goto cS
aJ:
	if 1073741823 < dN {
		ao = cS
		goto h
	}
	gQ = dN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gQ
	if gQ != 0 {
		ao = cS
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	ao = cS
	goto h
cX:
	nV = *(*int32)(unsafe.Add(a, uint32(A)))
	dN = nV
	cS = gE
	goto aJ
cT:
	nM = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[96])))
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if gl == 0 {
		goto cY
	}
	nO = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, l0, gk)
	a = m.M
	a4 = nO
cZ:
	if a4 != 0 {
		goto c0
	}
	gm = 0
	gL = L
	gM = gm
	gN = gi
	gO = gm
	gP = aO
	goto cV
cY:
	nP = m.Env.PyObject_GetAttr(m, l0, gk)
	a = m.M
	a4 = nP
	goto cZ
c0:
	nQ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	nR = m.G27
	if nQ == nR {
		goto c1
	}
	aP = L
	cQ = -2147483646
	aB = 0
	cR = dB
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	gs = 0
	A = Fn10758(m, aP, cR, cQ, gs)
	a = m.M
	if aB == gs {
		goto P
	}
	gt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gt {
		goto P
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gu
	if gu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
P:
	gv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gv {
		goto aK
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gw
	if gw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aK:
	gx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gx {
		goto aL
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gy
	if gy != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aL:
	gz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gz {
		goto aM
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gA
	if gA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aM:
	if A != 0 {
		goto c2
	}
	gB = 0
	gF = gB
	gG = gB
c3:
	gH = 0
	gI = gF
	gJ = 0
	gK = gG
	goto cU
c1:
	bM = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gn {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gn + 1
c4:
	gp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gp {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gp + 1
c5:
	dL = 3
	dM = b + 4
	gq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gq {
		aP = bM
		cQ = dL
		aB = bN
		cR = dM
		goto O
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gr
	if gr != 0 {
		aP = bM
		cQ = dL
		aB = bN
		cR = dM
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aP = bM
	cQ = dL
	aB = bN
	cR = dM
	goto O
c2:
	nS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	nT = m.G28
	if nS != nT {
		goto aN
	}
	nU = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, A)
	a = m.M
	if nU == 0 {
		goto aN
	}
	gC = *(*int32)(unsafe.Add(a, uint32(A)))
	if gC <= 1073741823 {
		goto c6
	}
	ao = A
	goto h
aN:
	gE = m.Env.PySequence_List(m, A)
	a = m.M
	if gE != 0 {
		goto cX
	}
	gF = 0
	gG = A
	goto c3
c6:
	gD = gC + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gD
	dN = gD
	cS = A
	goto aJ
cP:
	gS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gS {
		goto aO
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gT
	if gT != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aO:
	a5 = 0
	B = m.Env.PyList_New(m, a5)
	a = m.M
	if B == a5 {
		aE = a5
		aF = a5
		aG = a5
		goto d
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nX = m.G28
	if gU == nX {
		goto c7
	}
	nY = m.G29
	if gU != nY {
		goto c8
	}
c7:
	gV = 0
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		v = c
		cV = gV
		dP = gV
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gW + 1
	gX = 0
	v = c
	cV = gX
	dP = gX
aP:
	y = 0
	X = dP
x:
	if cV != 0 {
		goto c9
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	n1 = m.G28
	gZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if n0 != n1 {
		goto da
	}
	if gZ <= X {
		goto y
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(n2+X<<2)))
	g0 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if g0 < 1073741824 {
		g2 = g0
		dS = dQ
		goto aQ
	}
	dT = dQ
aR:
	q = dT
	bR = X + 1
db:
	if y == 0 {
		goto Q
	}
	hx = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hx {
		goto Q
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hy
	if hy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Q:
	oi = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[94])))
	oj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hA = *(*int32)(unsafe.Add(a, uint32(oj)+72))
	if hA == 0 {
		goto dc
	}
	ok = m.T0[hA].(func(*base.Module, int32, int32) int32)(m, q, hz)
	a = m.M
	N = ok
dd:
	hB = 0
	if N == hB {
		goto R
	}
	om = m.G22
	if N == om {
		goto aS
	}
	on = m.G21
	if N == on {
		goto aS
	}
	oo = m.G5
	if N != oo {
		goto de
	}
aS:
	op = m.G22
	hD = base.B2i32(N == op)
df:
	hE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hE {
		goto aT
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hF
	if hF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aT:
	if hD == 0 {
		y = q
		X = bR
		goto x
	}
	oq = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[97])))
	or = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if hH == 0 {
		goto dg
	}
	os = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, q, hG)
	a = m.M
	O = os
dh:
	if O == 0 {
		goto R
	}
	ou = m.G22
	if O == ou {
		goto aU
	}
	ov = m.G21
	if O == ov {
		goto aU
	}
	ow = m.G5
	if O != ow {
		goto di
	}
aU:
	ox = m.G22
	hJ = base.B2i32(O == ox)
dj:
	hK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hK {
		goto aV
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hL
	if hL != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aV:
	if hJ != 0 {
		y = q
		X = bR
		goto x
	}
	oy = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[98])))
	oz = *(*int32)(unsafe.Add(a, uint32(q)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if hN == 0 {
		goto dk
	}
	oA = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, q, hM)
	a = m.M
	aD = oA
dl:
	if aD == 0 {
		goto R
	}
	oC = *(*int32)(unsafe.Add(a, uint32(B)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if oC <= dX {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dX + 1
	oD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(oD+dX<<2))) = aD
	y = q
	X = bR
	goto x
d:
	Fn10740(m, aG)
	a = m.M
	c6 = aE
	c7 = u
	c8 = B
	c9 = 830
	da = a5
	db = aF
	dc = c
	dd = g
	goto r
c8:
	cT = 0
	cU = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if cU == cT {
		aE = cT
		aF = cT
		aG = cT
		goto d
	}
	dO = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	if gY == dO {
		aE = cU
		aF = dO
		aG = dO
		goto d
	}
	v = cU
	cV = gY
	dP = -1
	goto aP
R:
	aE = v
	aF = hB
	aG = q
	goto d
dn:
	aE = v
	aF = aD
	aG = q
	goto d
y:
	g5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g5 {
		goto aW
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g6
	if g6 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aW:
	if y == 0 {
		goto S
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g7 {
		goto S
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g8
	if g8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
S:
	g9 = 0
	n6 = m.Env.PyList_Extend(m, u, B)
	a = m.M
	if g9 <= n6 {
		goto do
	}
	C = u
	D = B
	E = 830
	F = g9
	G = c
	H = g
	goto b
c9:
	g3 = m.T0[cV].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if g3 != 0 {
		q = g3
		bR = X
		goto db
	}
	g4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g4 == 0 {
		goto y
	}
	n3 = m.G18
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = Fn10795(m, g4, n4)
	a = m.M
	if n5 != 0 {
		goto dp
	}
	aE = v
	aF = 0
	aG = y
	goto d
aQ:
	*(*int32)(unsafe.Add(a, uint32(dS))) = g2 + 1
	dT = dS
	goto aR
da:
	if gZ <= X {
		goto y
	}
	dR = *(*int32)(unsafe.Add(a, uint32(v+16+X<<2)))
	g1 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < g1 {
		dT = dR
		goto aR
	}
	g2 = g1
	dS = dR
	goto aQ
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
do:
	ha = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ha {
		goto aX
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hb
	if hb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aX:
	ap = m.Env.PyList_AsTuple(m, u)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hc {
		goto aY
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hd
	if hd != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aY:
	if ap == 0 {
		h = b
		i = d
		j = fE
		k = 0
		l = c
		n = g
		goto a
	}
	he = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[91])))
	dU = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[99])))
	n8 = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, n7, dU, n8)
	a = m.M
	if bO == 0 {
		goto dq
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hf {
		aq = bO
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hf + 1
	aq = bO
aZ:
	oc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	od = m.G27
	if oc == od {
		goto dr
	}
	cW = -2147483647
	aC = 0
	aQ = aq
	cX = dB
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	hm = 0
	aR = Fn10758(m, aQ, cX, cW, hm)
	a = m.M
	if aC == hm {
		goto U
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hn {
		goto U
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ho
	if ho != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
U:
	hp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hp {
		goto a0
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hq
	if hq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a0:
	if aR != 0 {
		goto ds
	}
	h = b
	i = d
	j = 832
	k = ap
	l = c
	n = g
	goto a
dq:
	hg = m.Env.PyErr_Occurred(m)
	a = m.M
	if hg == 0 {
		goto a1
	}
	n9 = m.G13
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = m.Env.PyErr_GivenExceptionMatches(m, hg, oa)
	a = m.M
	if ob != 0 {
		goto dt
	}
	h = b
	i = d
	j = 832
	k = ap
	l = c
	n = g
	goto a
a1:
	hh = Fn10774(m, dU)
	a = m.M
	if hh != 0 {
		aq = hh
		goto aZ
	}
	h = b
	i = d
	j = 832
	k = ap
	l = c
	n = g
	goto a
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
dr:
	bP = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hi {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hi + 1
du:
	hj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hj {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hj + 1
dv:
	dV = 2
	dW = b + 4
	hk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hk {
		cW = dV
		aC = bQ
		aQ = bP
		cX = dW
		goto T
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hl
	if hl != 0 {
		cW = dV
		aC = bQ
		aQ = bP
		cX = dW
		goto T
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	cW = dV
	aC = bQ
	aQ = bP
	cX = dW
	goto T
ds:
	oe = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[100])))
	of = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(of)+76))
	if hs == 0 {
		goto dw
	}
	og = m.T0[hs].(func(*base.Module, int32, int32, int32) int32)(m, l0, hr, aR)
	a = m.M
	ht = og
dx:
	hu = 0
	if hu <= ht {
		goto dy
	}
	C = aR
	D = hu
	E = 832
	F = ap
	G = c
	H = g
	goto b
dw:
	oh = m.Env.PyObject_SetAttr(m, l0, hr, aR)
	a = m.M
	ht = oh
	goto dx
dy:
	hv = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hv {
		e = ap
		f = g
		goto t
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hw
	if hw != 0 {
		e = ap
		f = g
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	e = ap
	f = g
	goto t
dc:
	ol = m.Env.PyObject_GetAttr(m, q, hz)
	a = m.M
	N = ol
	goto dd
de:
	hC = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if 0 <= hC {
		hD = hC
		goto df
	}
	aE = v
	aF = N
	aG = q
	goto d
dg:
	ot = m.Env.PyObject_GetAttr(m, q, hG)
	a = m.M
	O = ot
	goto dh
di:
	hI = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if 0 <= hI {
		hJ = hI
		goto dj
	}
	aE = v
	aF = O
	aG = q
	goto d
dk:
	oB = m.Env.PyObject_GetAttr(m, q, hM)
	a = m.M
	aD = oB
	goto dl
dm:
	oE = m.Env.PyList_Append(m, B, aD)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hO {
		goto a2
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = hP
	if hP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a2:
	if oE == 0 {
		y = q
		X = bR
		goto x
	}
	goto dn
cA:
	oI = m.Env.PyObject_GetAttr(m, p, hS)
	a = m.M
	P = oI
	goto cB
cC:
	oJ = m.G22
	if P == oJ {
		goto a3
	}
	oK = m.G21
	if P == oK {
		goto a3
	}
	oL = m.G5
	if P != oL {
		goto dz
	}
a3:
	oM = m.G22
	hV = base.B2i32(P == oM)
dA:
	hW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hW {
		goto a4
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hX
	if hX != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a4:
	if hV == 0 {
		x = p
		W = bS
		goto u
	}
	oN = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[97])))
	oO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if hZ == 0 {
		goto dB
	}
	oP = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, p, hY)
	a = m.M
	Q = oP
dC:
	if Q != 0 {
		goto dD
	}
	ar = 0
	as = p
	goto f
dz:
	hU = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if hU < 0 {
		ar = P
		as = p
		goto f
	}
	hV = hU
	goto dA
dB:
	oQ = m.Env.PyObject_GetAttr(m, p, hY)
	a = m.M
	Q = oQ
	goto dC
dD:
	oR = m.G22
	if Q == oR {
		goto a5
	}
	oS = m.G21
	if Q == oS {
		goto a5
	}
	oT = m.G5
	if Q != oT {
		goto dE
	}
a5:
	oU = m.G22
	h1 = base.B2i32(Q == oU)
dF:
	h2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h2 {
		goto a6
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = h3
	if h3 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a6:
	if h1 == 0 {
		x = p
		W = bS
		goto u
	}
	oV = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[98])))
	oW = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if h5 == 0 {
		goto dG
	}
	oX = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, p, h4)
	a = m.M
	aH = oX
dH:
	if aH != 0 {
		goto dI
	}
	ar = 0
	as = p
	goto f
dE:
	h0 = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if h0 < 0 {
		ar = Q
		as = p
		goto f
	}
	h1 = h0
	goto dF
dG:
	oY = m.Env.PyObject_GetAttr(m, p, h4)
	a = m.M
	aH = oY
	goto dH
dI:
	oZ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if !(oZ <= dY) {
		*(*int32)(unsafe.Add(a, uint32(o)+8)) = dY + 1
		o0 = *(*int32)(unsafe.Add(a, uint32(o)+12))
		*(*int32)(unsafe.Add(a, uint32(o0+dY<<2))) = aH
		x = p
		W = bS
		goto u
	}
	o1 = m.Env.PyList_Append(m, o, aH)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < h6 {
		goto a7
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = h7
	if h7 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a7:
	if o1 == 0 {
		x = p
		W = bS
		goto u
	}
	goto cE
cD:
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h9
	ia = 828
	a6 = 0
	if h9 != 0 {
		cf = b
		cg = ar
		ch = o
		ci = d
		cj = ia
		ck = a6
		cl = w
		cm = a6
		cn = c
		co = a6
		cp = g
		goto q
	}
	lr = ar
	ls = as
	lt = o
	lu = ia
	lv = a6
	lw = w
	lx = c
	ly = g
	lz = a6
	lA = a6
	goto ad
cl:
	o2 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[101])))
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(o3)+76))
	if ic == 0 {
		goto dJ
	}
	o4 = m.T0[ic].(func(*base.Module, int32, int32, int32) int32)(m, l0, ib, aS)
	a = m.M
	id = o4
dK:
	ie = 0
	if ie <= id {
		goto dL
	}
	C = aS
	D = ie
	E = 834
	F = e
	G = c
	H = f
	goto b
dJ:
	o5 = m.Env.PyObject_SetAttr(m, l0, ib, aS)
	a = m.M
	id = o5
	goto dK
dL:
	ig = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ig {
		goto a8
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ih
	if ih != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a8:
	aT = m.Env.PyList_New(m, int32(0))
	a = m.M
	if aT == 0 {
		h = b
		i = d
		j = 835
		k = e
		l = c
		n = f
		goto a
	}
	o6 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[102])))
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(o7)+76))
	if ij == 0 {
		goto dM
	}
	o8 = m.T0[ij].(func(*base.Module, int32, int32, int32) int32)(m, l0, ii, aT)
	a = m.M
	ik = o8
dN:
	bT = 0
	if bT <= ik {
		goto dO
	}
	C = aT
	D = bT
	E = 835
	F = e
	G = c
	H = f
	goto b
dM:
	o9 = m.Env.PyObject_SetAttr(m, l0, ii, aT)
	a = m.M
	ik = o9
	goto dN
dO:
	il = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < il {
		goto a9
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = im
	if im != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a9:
	pa = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[103])))
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	io = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if io == 0 {
		goto dP
	}
	pc = m.T0[io].(func(*base.Module, int32, int32) int32)(m, l0, in)
	a = m.M
	R = pc
dQ:
	ip = 837
	if R == 0 {
		h = b
		i = d
		j = ip
		k = e
		l = c
		n = f
		goto a
	}
	pe = m.G22
	if R == pe {
		goto ba
	}
	pf = m.G21
	if R == pf {
		goto ba
	}
	pg = m.G5
	if R != pg {
		goto dR
	}
ba:
	ph = m.G22
	is = base.B2i32(R == ph)
dS:
	it = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < it {
		goto bb
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iu
	if iu != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bb:
	if is == 0 {
		goto i
	}
	pi = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[103])))
	pj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(pj)+72))
	if iw == 0 {
		goto dT
	}
	pk = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, l0, iv)
	a = m.M
	at = pk
dU:
	if at == 0 {
		h = b
		i = d
		j = ip
		k = e
		l = c
		n = f
		goto a
	}
	pm = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[104])))
	pn = *(*int32)(unsafe.Add(a, uint32(at)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(pn)+72))
	if iy == 0 {
		goto dV
	}
	po = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, at, ix)
	a = m.M
	S = po
dW:
	if S != 0 {
		goto dX
	}
	C = at
	D = bT
	E = 837
	F = e
	G = c
	H = f
	goto b
dP:
	pd = m.Env.PyObject_GetAttr(m, l0, in)
	a = m.M
	R = pd
	goto dQ
dR:
	iq = 0
	ir = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if iq <= ir {
		is = ir
		goto dS
	}
	lh = R
	li = 0
	lj = 837
	lk = e
	ll = iq
	lm = c
	ln = f
	goto ae
bc:
	k7 = 0
	bl = b
	bm = au
	bn = d
	bo = 838
	bp = e
	bq = k7
	br = c
	bs = k7
	bt = f
	goto n
i:
	pF = m.G22
	if c == pF {
		goto bd
	}
	pG = m.G21
	if c == pG {
		goto bd
	}
	pH = m.G5
	if c != pH {
		goto dY
	}
bd:
	pI = m.G22
	iY = base.B2i32(c == pI)
dZ:
	if iY == 0 {
		goto z
	}
	pJ = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[101])))
	pK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if i0 == 0 {
		goto d0
	}
	pL = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, l0, iZ)
	a = m.M
	Y = pL
d1:
	if Y != 0 {
		goto d2
	}
	h = b
	i = d
	j = 841
	k = e
	l = c
	n = f
	goto a
dT:
	pl = m.Env.PyObject_GetAttr(m, l0, iv)
	a = m.M
	at = pl
	goto dU
dV:
	pp = m.Env.PyObject_GetAttr(m, at, ix)
	a = m.M
	S = pp
	goto dW
dX:
	iz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iz {
		goto be
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iA
	if iA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
be:
	pq = m.G22
	if S == pq {
		goto bf
	}
	pr = m.G21
	if S == pr {
		goto bf
	}
	ps = m.G5
	if S != ps {
		goto d3
	}
bf:
	pt = m.G22
	iD = base.B2i32(S == pt)
d4:
	iE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iE {
		goto bg
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iF
	if iF != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bg:
	if iD == 0 {
		goto i
	}
	pu = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[102])))
	pv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(pv)+72))
	if iH == 0 {
		goto d5
	}
	pw = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, l0, iG)
	a = m.M
	au = pw
d6:
	if au != 0 {
		goto d7
	}
	h = b
	i = d
	j = 838
	k = e
	l = c
	n = f
	goto a
d3:
	iB = 0
	iC = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if iB <= iC {
		iD = iC
		goto d4
	}
	bc = b
	bd = S
	be = d
	bf = 837
	bg = e
	bh = 0
	bi = c
	bj = iB
	bk = f
	goto g
d5:
	px = m.Env.PyObject_GetAttr(m, l0, iG)
	a = m.M
	au = px
	goto d6
d7:
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[105])))
	av = Fn10757(m, pz)
	a = m.M
	if av == 0 {
		goto bc
	}
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[106])))
	bU = Fn10757(m, pB)
	a = m.M
	if bU == 0 {
		lM = au
		lN = 838
		lO = e
		lP = av
		lQ = c
		lR = f
		goto ab
	}
	pC = *(*int32)(unsafe.Add(a, uint32(av)+4))
	pD = m.G27
	if pC == pD {
		goto d8
	}
	iM = b + 8
	bV = av
	d1 = 0
	iN = -2147483647
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	a7 = Fn10758(m, bV, iM, iN, 0)
	a = m.M
	Fn10740(m, d1)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iO {
		goto bh
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iP
	if iP != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bh:
	iQ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iQ {
		goto bi
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iR
	if iR != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bi:
	if a7 == 0 {
		goto bc
	}
	pE = Fn10969(m, au, a7)
	a = m.M
	if pE != -1 {
		goto ea
	}
	iS = 0
	c6 = au
	c7 = a7
	c8 = iS
	c9 = 838
	da = e
	db = iS
	dc = c
	dd = f
	goto r
d8:
	dZ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(av)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < iI {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = iI + 1
eb:
	iJ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < iJ {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = iJ + 1
ec:
	iK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iK {
		goto bj
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iL
	if iL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bj:
	iM = b + 4
	bV = dZ
	d1 = d0
	iN = 2
	goto d9
ea:
	iT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iT {
		goto bk
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iU
	if iU != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bk:
	iV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iV {
		goto i
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iW
	if iW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto i
dY:
	iX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= iX {
		iY = iX
		goto dZ
	}
	h = b
	i = d
	j = 840
	k = e
	l = c
	n = f
	goto a
bl:
	C = Y
	D = bT
	E = 841
	F = e
	G = c
	H = f
	goto b
V:
	eh = 0
	b5 = eh
	b6 = Y
	b7 = bT
	b8 = jg
	b9 = e
	ca = eh
	cb = c
	cc = f
	cd = Z
	ce = eh
	goto G
bm:
	k6 = 0
	ac = b
	ad = k6
	ae = k2
	af = d
	ag = k3
	ah = e
	ai = k6
	aj = k4
	ak = c
	al = k5
	am = f
	goto c
W:
	k2 = ee
	k3 = ef
	k4 = eg
	k5 = 0
	goto bm
z:
	qj = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[107])))
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(qk)+72))
	if j4 == 0 {
		goto ed
	}
	ql = m.T0[j4].(func(*base.Module, int32, int32) int32)(m, l0, j3)
	a = m.M
	T = ql
ee:
	if T != 0 {
		goto ef
	}
	h = b
	i = d
	j = 844
	k = e
	l = c
	n = f
	goto a
d0:
	pM = m.Env.PyObject_GetAttr(m, l0, iZ)
	a = m.M
	Y = pM
	goto d1
d2:
	i1 = m.G1
	pN = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[91])))
	d2 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[99])))
	pO = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, pN, d2, pO)
	a = m.M
	if bW == 0 {
		goto eg
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < i2 {
		Z = bW
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = i2 + 1
	Z = bW
bn:
	i5 = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[108])))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[109])))
	if i6 < 1 {
		goto bo
	}
	pS = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	if pS != 28 {
		goto bo
	}
	i7 = m.G1
	i8 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[109]))) = i8
	aU = *(*int32)(unsafe.Add(a, uint32(i7+1003972+i8<<2)+2572))
	*(*int32)(unsafe.Add(a, uint32(aU)+24)) = 0
	eo = 0
	*(*int64)(unsafe.Add(a, uint32(aU)+16)) = eo
	*(*int64)(unsafe.Add(a, uint32(aU)+8)) = eo
	*(*int64)(unsafe.Add(a, uint32(aU))) = eo
	pT = m.Env.PyObject_Init(m, aU, cY)
	a = m.M
	m.Env.PyObject_GC_Track(m, aU)
	a = m.M
	aV = aU
eh:
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = c
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jd {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
ei:
	pV = m.G2
	bX = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[84])))
	pX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[110])))
	pY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[86])))
	pZ = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[87])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[88])))
	bY = Fn10907(m, pW, pV+5932, pX, aV, pY, pZ, p0)
	a = m.M
	if bY == 0 {
		bZ = aV
		goto X
	}
	je = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < je {
		goto bp
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jf
	if jf != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bp:
	p1 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	p2 = m.G27
	if p1 == p2 {
		goto ej
	}
	jo = b + 8
	a8 = 0
	jp = -2147483647
	b0 = Z
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	jq = 0
	a9 = Fn10758(m, b0, jo, jp, jq)
	a = m.M
	if a8 == jq {
		goto Y
	}
	jr = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jr {
		goto Y
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = js
	if js != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Y:
	jt = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jt {
		goto bq
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ju
	if ju != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bq:
	jv = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jv {
		goto br
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jw
	if jw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
br:
	jx = 841
	d5 = 0
	if a9 == d5 {
		C = Y
		D = d5
		E = jx
		F = e
		G = c
		H = f
		goto b
	}
	aW = Fn10971(m, Y, a9)
	a = m.M
	if aW != 0 {
		goto el
	}
	c6 = a9
	c7 = Y
	c8 = d5
	c9 = jx
	da = e
	db = 0
	dc = c
	dd = f
	goto r
eg:
	i3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i3 == 0 {
		goto em
	}
	pP = m.G13
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.Env.PyErr_GivenExceptionMatches(m, i3, pQ)
	a = m.M
	if pR == 0 {
		goto bl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
em:
	i4 = Fn10774(m, d2)
	a = m.M
	if i4 == 0 {
		goto bl
	}
	Z = i4
	goto bn
ej:
	d3 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < jk {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = jk + 1
en:
	jl = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < jl {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = jl + 1
eo:
	jm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jm {
		goto bs
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jn
	if jn != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bs:
	jo = b + 4
	a8 = d4
	jp = 2
	b0 = d3
	goto ek
X:
	jg = 841
	jh = m.G1
	Fn10771(m, jh+32559, jg, jh+2309)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ji {
		goto V
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jj
	if jj != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	goto V
bo:
	pU = *(*int32)(unsafe.Add(a, uint32(cY)+152))
	i9 = m.T0[pU].(func(*base.Module, int32, int32) int32)(m, cY, 0)
	a = m.M
	if i9 != 0 {
		aV = i9
		goto eh
	}
	ja = m.G5
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < jb {
		bZ = ja
		goto X
	}
	jc = m.G5
	*(*int32)(unsafe.Add(a, uint32(jc))) = jb + 1
	bZ = jc
	goto X
el:
	jy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jy {
		goto bt
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jz
	if jz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bt:
	jA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jA {
		goto bu
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jB
	if jB != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bu:
	p3 = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[101])))
	p4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(p4)+76))
	if jD == 0 {
		goto ep
	}
	p5 = m.T0[jD].(func(*base.Module, int32, int32, int32) int32)(m, l0, jC, aW)
	a = m.M
	jE = p5
eq:
	if 0 <= jE {
		goto er
	}
	bu = b
	bv = d
	bw = 841
	bx = e
	by = aW
	bz = c
	bA = f
	goto l
ep:
	p6 = m.Env.PyObject_SetAttr(m, l0, jC, aW)
	a = m.M
	jE = p6
	goto eq
er:
	jF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jF {
		goto bv
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jG
	if jG != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bv:
	p7 = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[102])))
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(p8)+72))
	if jI == 0 {
		goto es
	}
	p9 = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, l0, jH)
	a = m.M
	aa = p9
et:
	if aa != 0 {
		goto eu
	}
	h = b
	i = d
	j = 842
	k = e
	l = c
	n = f
	goto a
es:
	qa = m.Env.PyObject_GetAttr(m, l0, jH)
	a = m.M
	aa = qa
	goto et
eu:
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[99])))
	aw = Fn10757(m, qc)
	a = m.M
	if aw == 0 {
		bu = b
		bv = d
		bw = 842
		bx = e
		by = aa
		bz = c
		bA = f
		goto l
	}
	b1 = Fn10972(m, c)
	a = m.M
	if b1 == 0 {
		k2 = aw
		k3 = 842
		k4 = aa
		k5 = 0
		goto bm
	}
	qd = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	qe = m.G27
	if qd == qe {
		goto ev
	}
	jN = b + 8
	b2 = aw
	d8 = 0
	jO = -2147483647
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b1
	ba = Fn10758(m, b2, jN, jO, 0)
	a = m.M
	Fn10740(m, d8)
	a = m.M
	jP = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < jP {
		goto bw
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = jQ
	if jQ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bw:
	jR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jR {
		goto bx
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jS
	if jS != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bx:
	if ba != 0 {
		goto ex
	}
	bu = b
	bv = d
	bw = 842
	bx = e
	by = aa
	bz = c
	bA = f
	goto l
ev:
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < jJ {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = jJ + 1
ey:
	jK = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < jK {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = jK + 1
ez:
	jL = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jL {
		goto by
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jM
	if jM != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
by:
	jN = b + 4
	b2 = d6
	d8 = d7
	jO = 2
	goto ew
ex:
	aX = Fn10971(m, aa, ba)
	a = m.M
	if aX == 0 {
		bl = b
		bm = ba
		bn = d
		bo = 842
		bp = e
		bq = aa
		br = c
		bs = 0
		bt = f
		goto n
	}
	jT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jT {
		goto bz
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jU
	if jU != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bz:
	jV = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jV {
		goto bA
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jW
	if jW != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bA:
	qf = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[102])))
	qg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(qg)+76))
	if jY == 0 {
		goto eA
	}
	qh = m.T0[jY].(func(*base.Module, int32, int32, int32) int32)(m, l0, jX, aX)
	a = m.M
	jZ = qh
eB:
	j0 = 0
	if j0 <= jZ {
		goto eC
	}
	ee = aX
	ef = 842
	eg = j0
	goto W
eA:
	qi = m.Env.PyObject_SetAttr(m, l0, jX, aX)
	a = m.M
	jZ = qi
	goto eB
eC:
	j1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < j1 {
		goto z
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = j2
	if j2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto z
ed:
	qm = m.Env.PyObject_GetAttr(m, l0, j3)
	a = m.M
	T = qm
	goto ee
ef:
	qn = m.G22
	if T == qn {
		goto bB
	}
	qo = m.G21
	if T == qo {
		goto bB
	}
	qp = m.G5
	if T != qp {
		goto eD
	}
bB:
	qq = m.G22
	j7 = base.B2i32(T == qq)
eE:
	j8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j8 {
		goto bC
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = j9
	if j9 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bC:
	if j7 == 0 {
		goto A
	}
	qr = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[101])))
	qs = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kb = *(*int32)(unsafe.Add(a, uint32(qs)+72))
	if kb == 0 {
		goto eF
	}
	qt = m.T0[kb].(func(*base.Module, int32, int32) int32)(m, l0, ka)
	a = m.M
	ab = qt
eG:
	if ab != 0 {
		goto eH
	}
	h = b
	i = d
	j = 845
	k = e
	l = c
	n = f
	goto a
eD:
	j5 = 0
	j6 = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if j5 <= j6 {
		j7 = j6
		goto eE
	}
	c0 = T
	c1 = 844
	c2 = e
	c3 = j5
	c4 = f
	goto s
A:
	qC = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[101])))
	qD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(qD)+72))
	if kt == 0 {
		goto eI
	}
	qE = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, l0, ks)
	a = m.M
	r = qE
eJ:
	if r != 0 {
		goto eK
	}
	h = b
	i = d
	j = 847
	k = e
	l = c
	n = f
	goto a
eF:
	qu = m.Env.PyObject_GetAttr(m, l0, ka)
	a = m.M
	ab = qu
	goto eG
eH:
	d9 = 0
	cZ = 845
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[105])))
	ax = Fn10757(m, qw)
	a = m.M
	if ax == d9 {
		ee = ab
		ef = cZ
		eg = d9
		goto W
	}
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[111])))
	b3 = Fn10757(m, qy)
	a = m.M
	if b3 == 0 {
		kc = 0
		ac = b
		ad = kc
		ae = ab
		af = d
		ag = cZ
		ah = e
		ai = ax
		aj = d9
		ak = c
		al = kc
		am = f
		goto c
	}
	qz = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	qA = m.G27
	if qz == qA {
		goto eL
	}
	kh = b + 8
	b4 = ax
	ec = 0
	ki = -2147483647
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b3
	bb = Fn10758(m, b4, kh, ki, 0)
	a = m.M
	Fn10740(m, ec)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < kj {
		goto bD
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = kk
	if kk != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bD:
	kl = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < kl {
		goto bE
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = km
	if km != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bE:
	ed = 0
	if bb == ed {
		ee = ab
		ef = cZ
		eg = ed
		goto W
	}
	qB = Fn10969(m, ab, bb)
	a = m.M
	if qB != -1 {
		goto eN
	}
	kn = 0
	ac = b
	ad = bb
	ae = ab
	af = d
	ag = cZ
	ah = e
	ai = kn
	aj = ed
	ak = c
	al = kn
	am = f
	goto c
eL:
	ea = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < kd {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = kd + 1
eO:
	ke = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ke {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = ke + 1
eP:
	kf = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kf {
		goto bF
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kg
	if kg != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bF:
	kh = b + 4
	b4 = ea
	ec = eb
	ki = 2
	goto eM
eN:
	ko = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ko {
		goto bG
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kp
	if kp != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bG:
	kq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kq {
		goto A
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kr
	if kr != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto A
eI:
	qF = m.Env.PyObject_GetAttr(m, l0, ks)
	a = m.M
	r = qF
	goto eJ
eK:
	qG = m.G22
	if r == qG {
		goto bH
	}
	qH = m.G21
	if r == qH {
		goto bH
	}
	qI = m.G5
	if r != qI {
		goto eQ
	}
bH:
	qJ = m.G22
	kw = base.B2i32(r == qJ)
eR:
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if kw != 0 {
		goto eS
	}
	if 1073741823 < aY {
		goto bI
	}
	kx = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kx
	if kx != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bI:
	ky = m.G5
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < kz {
		U = ky
		goto j
	}
	kA = m.G5
	*(*int32)(unsafe.Add(a, uint32(kA))) = kz + 1
	U = kA
j:
	qK = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[101])))
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kC = *(*int32)(unsafe.Add(a, uint32(qL)+76))
	if kC == 0 {
		goto eT
	}
	qM = m.T0[kC].(func(*base.Module, int32, int32, int32) int32)(m, l0, kB, U)
	a = m.M
	kD = qM
eU:
	kE = 0
	if kE <= kD {
		goto eV
	}
	kZ = U
	k0 = 847
	k1 = kE
eW:
	bl = b
	bm = kZ
	bn = d
	bo = k0
	bp = e
	bq = k1
	br = c
	bs = 0
	bt = f
	goto n
eQ:
	ku = 0
	kv = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if ku <= kv {
		kw = kv
		goto eR
	}
	c0 = r
	c1 = 847
	c2 = e
	c3 = ku
	c4 = f
	goto s
eS:
	if 1073741823 < aY {
		U = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aY + 1
	if aY == 1073741823 {
		U = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		U = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	U = r
	goto j
eT:
	qN = m.Env.PyObject_SetAttr(m, l0, kB, U)
	a = m.M
	kD = qN
	goto eU
eV:
	kF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kF {
		goto bJ
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kG
	if kG != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bJ:
	qO = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[102])))
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(qP)+72))
	if kI == 0 {
		goto eX
	}
	qQ = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, l0, kH)
	a = m.M
	s = qQ
eY:
	if s != 0 {
		goto eZ
	}
	h = b
	i = d
	j = 848
	k = e
	l = c
	n = f
	goto a
eX:
	qR = m.Env.PyObject_GetAttr(m, l0, kH)
	a = m.M
	s = qR
	goto eY
eZ:
	qS = m.G22
	if s == qS {
		goto bK
	}
	qT = m.G21
	if s == qT {
		goto bK
	}
	qU = m.G5
	if s != qU {
		goto e0
	}
bK:
	qV = m.G22
	kL = base.B2i32(s == qV)
e1:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if kL != 0 {
		goto e2
	}
	if 1073741823 < aZ {
		goto bL
	}
	kM = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kM
	if kM != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bL:
	kN = m.G5
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < kO {
		V = kN
		goto k
	}
	kP = m.G5
	*(*int32)(unsafe.Add(a, uint32(kP))) = kO + 1
	V = kP
k:
	qW = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[102])))
	qX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kR = *(*int32)(unsafe.Add(a, uint32(qX)+76))
	if kR == 0 {
		goto e3
	}
	qY = m.T0[kR].(func(*base.Module, int32, int32, int32) int32)(m, l0, kQ, V)
	a = m.M
	kS = qY
e4:
	kT = 0
	if kT <= kS {
		goto e5
	}
	kZ = V
	k0 = 848
	k1 = kT
	goto eW
e0:
	kJ = 0
	kK = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if kJ <= kK {
		kL = kK
		goto e1
	}
	c0 = s
	c1 = 848
	c2 = e
	c3 = kJ
	c4 = f
	goto s
e2:
	if 1073741823 < aZ {
		V = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ + 1
	if aZ == 1073741823 {
		V = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		V = s
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	V = s
	goto k
e3:
	qZ = m.Env.PyObject_SetAttr(m, l0, kQ, V)
	a = m.M
	kS = qZ
	goto e4
e5:
	kU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kU {
		goto bM
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kV
	if kV != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bM:
	kW = m.G5
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < kX {
		em = b
		en = kW
		bB = e
		bC = c
		bD = f
		goto Z
	}
	kY = m.G5
	*(*int32)(unsafe.Add(a, uint32(kY))) = kX + 1
	em = b
	en = kY
	bB = e
	bC = c
	bD = f
	goto Z
}
