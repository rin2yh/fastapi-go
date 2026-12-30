//go:build !arm64 && !amd64

package p26

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p25"
	"unsafe"
)

func Fn2418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, l4, b, c, l5, l6, eW, dl, l7, l8, l9, bK, ac, ad, ma, mb int32
	var eX, bL, eY, mc, eZ, md, me, mf, dm, bM, e0, e1, s, e2, mg, mh int32
	var e3, e4, bN, e5, mi, dn, be, e6, mj, do, bO, e7, mk, dp, bP, e8 int32
	var ml, e9, bQ, fa, fb, bf, mm, mn, mo, mp, dq, fc, fd, fe, mq, mr int32
	var ms, bR, ff, bg, fg, bS, fh, bT, fi, bU, fj, q, bh, mt, mu, aG int32
	var aH, dr, mv, ds, dt, mw, bi, mx, bV, my, du, mz, mA, fk, fl, bj int32
	var bk, bl, bm, bn, fm, mB, fn, mC, mD, fo, dv, ae, mE, fp, dw, fq int32
	var dx, fr, mF, mG, fs, ft, dy, af, mH, fu, dz, fv, dA, fw, mI, d int32
	var e, f, fx, mJ, dB, mK, bo, fy, fz, mL, mM, mN, mO, mP, fA, mQ int32
	var mR, fB, mS, fC, fD, mT, fE, J, mU, fF, mV, fG, mW, mX, A, mY int32
	var fH, fI, fJ, fK, mZ, m0, bW, dC, fL, fM, fN, fO, fP, fQ, fR, ag int32
	var m1, m2, m3, m4, ah, fS, dD, fT, fU, fV, fW, dE, fX, fY, fZ, f0 int32
	var m5, f1, dF, f2, f3, ai, f4, m6, m7, m8, bX, bp, f5, f6, m9, f7 int32
	var f8, aI, na, f9, nb, nc, ga, gb, gc, dG, nd, gd, ne, nf, ge, dH int32
	var bY, gf, gg, v, bq, br, w, ng, nh, gh, ni, dI, gi, dJ, gj, dK int32
	var gk, bZ, dL, gl, nj, nk, nl, nm, gm, gn, dM, aJ, nn, gp, no, gq int32
	var np, nq, nr, ns, aj, nt, gr, b0, gs, gt, nu, gu, nv, nw, bs, nx int32
	var ny, nz, nA, dN, nB, ak, dO, nC, nD, nE, gv, aK, dP, gw, gx, aL int32
	var nF, nG, aM, gy, gz, nH, b1, gA, gB, nI, aN, p, gC, nJ, nK, gD int32
	var gE, dQ, gF, nL, dR, dS, gG, nM, dT, dU, gH, nN, dV, dW, gI, nO int32
	var gJ, dX, gK, gL, bt, gM, nP, nQ, nR, nS, dY, gN, dZ, gO, nT, nU int32
	var nV, b2, gP, b3, gQ, b4, gR, d0, gS, d1, gT, d2, d3, d4, gU, gV int32
	var nW, bu, r, d5, gW, gX, gY, nX, nY, aO, P, gZ, nZ, g0, Q, n0 int32
	var al, n1, g1, n2, g2, n3, n4, g3, g4, b5, b6, b7, b8, g5, g6, d6 int32
	var g7, g8, d7, g9, ha, d8, n5, hb, hc, b9, n6, hd, he, hf, R, n7 int32
	var n8, n9, hg, oa, d9, S, ob, hh, bv, hi, ca, hj, oc, am, aP, aQ int32
	var an, hk, od, oe, of, aR, hl, hm, hn, og, ho, hp, hq, hr, ea, oh int32
	var hs, oi, ht, T, U, ao, V, oj, hu, ok, ol, om, on, oo, eb, op int32
	var hv, ec, hw, oq, hx, ed, hy, or, os, ee, ot, aS, hz, ou, bw, ov int32
	var cb, ow, ox, oy, hA, B, aT, oz, oA, hB, oB, oC, ef, hC, oD, W int32
	var eg, oE, hD, hE, oF, oG, ap, hF, hG, C, hH, hI, hJ, oH, hK, oI int32
	var oJ, oK, oL, hL, oM, oN, hM, oO, oP, hN, hO, hP, hQ, hR, hS, hT int32
	var hU, hV, hW, cc, hX, hY, oQ, hZ, eh, oR, h0, oS, oT, aU, h1, cd int32
	var oU, oV, oW, oX, ce, ei, oY, oZ, h2, h3, o0, o1, ej, h4, h5, ek int32
	var h6, h7, cf, bx, h8, cg, h9, o2, o3, el, ia, ib, ic, ch, id, ie int32
	var ig, ih, ii, ci, ij, ik, il, cj, o4, im, ck, cl, in, io, ip, iq int32
	var ir, is, em, en, cm, cn, it, co, cp, cq, cr, aV, aW, eo, iu, iv int32
	var aq, o5, o6, o7, o8, o9, pa, pb, pc, pd, pe, cs, iw, pf, pg, ep int32
	var ix, ph, aX, iy, iz, iA, iB, iC, pi, pj, pk, pl, eq, iD, iE, ct int32
	var ar, as, er, iF, pm, iG, iH, cu, iI, iJ, iK, iL, iM, iN, iO, cv int32
	var pn, cw, cx, iP, iQ, iR, iS, iT, iU, po, pp, iV, pq, es, pr, iW int32
	var iX, ps, iY, pt, et, pu, iZ, i0, by, bz, aY, aZ, i1, i2, pv, pw int32
	var px, py, pz, pA, eu, cy, cz, cA, pB, i3, i4, pC, pD, at, au, av int32
	var aw, ax, g, h, i, j, k, l, n, i5, u, ay, D, E, F, x int32
	var G, H, y, cB, i6, i7, i8, i9, ja, cC, jb, jc, jd, je, jf, jg int32
	var jh, cD, ji, jj, jk, cE, jl, jm, jn, jo, pE, az, X, pF, jp, pG int32
	var pH, pI, pJ, pK, ev, jq, ew, jr, pL, js, ex, jt, pM, pN, ey, pO int32
	var a0, ju, cF, jv, jw, cG, bA, jx, cH, jy, pP, pQ, jz, cI, pR, a1 int32
	var pS, cJ, jA, jB, jC, jD, jE, jF, ez, jG, a2, cK, cL, jH, jI, jJ int32
	var K, eA, pT, jK, jL, jM, eB, jN, bB, jO, eC, jP, a3, a4, eD, eE int32
	var jQ, jR, jS, jT, cM, jU, jV, jW, jX, jY, jZ, a5, cN, cO, pU, pV int32
	var cP, j0, j1, j2, j3, j4, j5, a6, pW, t, bC, bD, j6, cQ, j7, j8 int32
	var j9, ka, kb, kc, cR, kd, ke, kf, cS, kg, kh, ki, cT, kj, kk, kl int32
	var cU, km, kn, pX, ko, pY, pZ, eF, aA, p0, kp, eG, kq, eH, kr, p1 int32
	var p2, aB, aC, aD, aE, ks, kt, p3, p4, cV, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, kD, kE, kF, eI, p5, Y, I, p6, kG, p7, p8, p9, qa int32
	var qb, kH, eJ, kI, eK, eL, kJ, kK, eM, kL, qc, bE, kM, qd, eN, kN int32
	var kO, cW, kP, kQ, kR, a7, cX, cY, qe, qf, cZ, kS, kT, kU, kV, kW int32
	var kX, eO, kY, kZ, c0, qg, c1, c2, k0, k1, k2, k3, k4, k5, a8, c3 int32
	var c4, k6, k7, k8, c5, k9, la, lb, c6, lc, ld, le, c7, lf, lg, lh int32
	var L, c8, qh, li, lj, eP, lk, bF, ll, eQ, lm, bG, bH, ln, qi, lo int32
	var qj, eR, qk, lp, lq, ql, lr, qm, eS, qn, ls, lt, lu, c9, lv, lw int32
	var lx, ly, lz, lA, a9, da, db, qo, qp, dc, lB, lC, lD, lE, lF, lG int32
	var dd, Z, aa, ab, bI, bJ, ba, bb, lH, lI, qq, qr, qs, qt, qu, de int32
	var df, lJ, lK, lL, aF, bc, z, bd, N, O, dg, lM, lN, lO, lP, lQ int32
	var lR, dh, lS, lT, di, lU, lV, dj, lW, lX, qv, lY, dk, eT, eU, qw int32
	var lZ, l3 int32
	var eV int64
	_, _, _, _, _, _, _, _, _, _, _ = mp, ms, nR, nV, oL, pz, pS, pV, qf, qp, qu
	o = 0
	l4 = m.G0
	b = l4 - 224
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = o
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l5 {
	case 0:
		goto bT
	case 1:
		goto bU
	default:
		lZ = b
		l3 = o
	}
bV:
	m.G0 = lZ + 224
	return l3
aP:
	qw = *(*int32)(unsafe.Add(a, uint32(eU)+220))
	lZ = eU
	l3 = qw
	goto bV
w:
	*(*int32)(unsafe.Add(a, uint32(dk)+56)) = -1
	Fn1986(m, dk)
	a = m.M
	eU = eT
	goto aP
e:
	dg = *(*int32)(unsafe.Add(a, uint32(z)+216))
	if dg == 0 {
		goto x
	}
	lM = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < lM {
		goto x
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lN
	if lN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
x:
	if N == 0 {
		goto y
	}
	lO = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lO {
		goto y
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lP
	if lP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	if O == 0 {
		goto z
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lQ {
		goto z
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lR
	if lR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
z:
	dh = *(*int32)(unsafe.Add(a, uint32(z)+212))
	if dh == 0 {
		goto A
	}
	lS = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < lS {
		goto A
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lT
	if lT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
A:
	di = *(*int32)(unsafe.Add(a, uint32(z)+208))
	if di == 0 {
		goto B
	}
	lU = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lU {
		goto B
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = lV
	if lV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
B:
	dj = *(*int32)(unsafe.Add(a, uint32(z)+192))
	if dj == 0 {
		goto C
	}
	lW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lW {
		goto C
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = lX
	if lX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
C:
	qv = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	if qv == 0 {
		dk = aF
		eT = z
		goto w
	}
	lY = m.G1
	Fn2290(m)
	a = m.M
	Fn1958(m, lY+49105, bd, lY+1003)
	a = m.M
	dk = aF
	eT = z
	goto w
aQ:
	aF = l0
	bc = l1
	z = b
	bd = 1020
	N = 0
	O = lL
	goto e
aR:
	lJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lJ {
		aF = l0
		bc = l1
		z = b
		bd = bh
		N = de
		O = df
		goto e
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lK
	if lK != 0 {
		aF = l0
		bc = l1
		z = b
		bd = bh
		N = de
		O = df
		goto e
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	aF = l0
	bc = l1
	z = b
	bd = bh
	N = de
	O = df
	goto e
f:
	lH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lH {
		goto aS
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lI
	if lI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	qq = Fn2340(m)
	a = m.M
	if qq != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	qr = m.G1
	qs = m.G25
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_Format(m, qt, qr+49421, b+96)
	a = m.M
bW:
	if aH == 0 {
		aF = l0
		bc = l1
		z = b
		bd = bh
		N = ba
		O = bb
		goto e
	}
	de = ba
	df = bb
	goto aR
b:
	aF = l0
	bc = Z
	z = b
	bd = aa
	N = ab
	O = 0
	goto e
c:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cB == 0 {
		goto D
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i6 {
		goto D
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i7
	if i7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
D:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i8
	if F == i8 {
		goto E
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i9 {
		goto E
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ja
	if ja != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cC == 0 {
		goto F
	}
	jb = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jb {
		goto F
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jc
	if jc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
F:
	jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = jd
	if D == jd {
		goto G
	}
	je = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < je {
		goto G
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jf
	if jf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if E == 0 {
		goto H
	}
	jg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jg {
		goto H
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jh
	if jh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cD == 0 {
		goto I
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ji {
		goto I
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jj
	if jj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
I:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = jk
	cE = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cE == jk {
		goto J
	}
	jl = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jl {
		goto J
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = jm
	if jm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
J:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(u)+88))
	pE = m.G63
	if jo == jn {
		t = u
		bC = x
		bD = y
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(jo)+4))
	X = *(*int32)(unsafe.Add(a, uint32(pE)))
	if az == X {
		goto K
	}
	pF = *(*int32)(unsafe.Add(a, uint32(X)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(pF)+84))
	if jp&67108864 == 0 {
		goto bX
	}
	pG = Fn1976(m, az, X)
	a = m.M
	ey = pG
aT:
	if ey == 0 {
		t = u
		bC = x
		bD = y
		goto k
	}
K:
	pO = m.G1
	Fn1958(m, pO+49071, x, y)
	a = m.M
	Fn1959(m, u, b+212, b+216, b+208)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	ju = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ju {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ju + 1
bY:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a0
	if cF == 0 {
		goto L
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jv {
		goto L
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jw
	if jw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
L:
	cG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jx = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if jx <= cH {
		goto aU
	}
	if cH <= jx>>1 {
		goto aU
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jy {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = jy + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = cH + 1
	pP = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	*(*int32)(unsafe.Add(a, uint32(pP+cH<<2))) = cG
b0:
	jz = m.Env.PyThreadState_Get(m)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(b)+212))
	pR = *(*int32)(unsafe.Add(a, uint32(a0)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if pR == a1 {
		goto b1
	}
	pS = m.Env.PyException_SetTraceback(m, a0, a1)
	a = m.M
b1:
	cJ = *(*int32)(unsafe.Add(a, uint32(jz)+88))
	*(*int32)(unsafe.Add(a, uint32(jz)+88)) = a0
	if cJ == 0 {
		goto M
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jA {
		goto M
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jB
	if jB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
M:
	if cI == 0 {
		goto N
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jC {
		goto N
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jD
	if jD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
N:
	if a1 == 0 {
		goto O
	}
	jE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jE {
		goto O
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jF
	if jF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
O:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ez
	jG = 1051
b2:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cL == cK {
		goto P
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jH {
		goto P
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jI
	if jI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
P:
	jJ = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	K = *(*int32)(unsafe.Add(a, uint32(jJ)))
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(jJ))) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eA
	if K == eA {
		goto b3
	}
	pT = m.G5
	if K != pT {
		goto b4
	}
b3:
	jK = 0
	if K == jK {
		goto Q
	}
	jL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jL {
		goto Q
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jM
	if jM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Q:
	jP = 0
	a3 = jP
	a4 = jP
	eD = jK
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	Fn1959(m, a2, b+180, b+184, b+188)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jQ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < jQ {
		goto aV
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = jR
	if jR != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
aV:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	cM = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = eD
	if cM == jS {
		goto R
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jU {
		goto R
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jV
	if jV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
R:
	if a3 == 0 {
		goto S
	}
	jW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < jW {
		goto S
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = jX
	if jX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
S:
	if a4 == 0 {
		goto T
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jY {
		goto T
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jZ
	if jZ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	cN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cO == 0 {
		goto aW
	}
	pU = *(*int32)(unsafe.Add(a, uint32(cO)+20))
	if pU == a5 {
		goto aW
	}
	pV = m.Env.PyException_SetTraceback(m, cO, a5)
	a = m.M
aW:
	cP = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	*(*int32)(unsafe.Add(a, uint32(a2)+88)) = cO
	if cP == 0 {
		goto U
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < j0 {
		goto U
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = j1
	if j1 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
U:
	if cN == 0 {
		goto V
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j2 {
		goto V
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j3
	if j3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
V:
	if a5 == 0 {
		goto W
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < j4 {
		goto W
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = j5
	if j5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
W:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a6
	pW = m.G1
	t = a2
	bC = jG
	bD = pW + 1003
k:
	j6 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	cQ = *(*int32)(unsafe.Add(a, uint32(j6)))
	*(*int32)(unsafe.Add(a, uint32(j6))) = ay
	if cQ == 0 {
		goto X
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j7 {
		goto X
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j8
	if j8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
X:
	if G == 0 {
		goto Y
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < j9 {
		goto Y
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ka
	if ka != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Y:
	if H == 0 {
		goto Z
	}
	kb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kb {
		goto Z
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kc
	if kc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cR == 0 {
		goto aa
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < kd {
		goto aa
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ke
	if ke != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aa:
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kf
	cS = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cS == kf {
		goto ab
	}
	kg = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kg {
		goto ab
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = kh
	if kh != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
ab:
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ki
	cT = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if cT == ki {
		goto ac
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kj {
		goto ac
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = kk
	if kk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
ac:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = kl
	cU = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if cU == kl {
		goto ad
	}
	km = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < km {
		goto ad
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = kn
	if kn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	pX = m.G1
	Fn1958(m, pX+49071, bC, bD)
	a = m.M
	Fn1959(m, t, b+208, b+216, b+212)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(c)+60))
	pY = m.G5
	if ko == pY {
		goto g
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(t)+92))
	eF = pZ
b6:
	aA = *(*int32)(unsafe.Add(a, uint32(eF)))
	if aA == 0 {
		goto b7
	}
	p0 = m.G5
	if aA != p0 {
		goto b8
	}
b7:
	kp = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if kp != 0 {
		eF = kp
		goto b6
	}
	eG = 0
	aB = ko
	aC = eG
	aD = eG
	aE = eG
b9:
	ks = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ks {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ks + 1
ca:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kt
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	cV = m.Env.PyObject_VectorcallMethod(m, p4, b+112, int32(-2147483647), kt)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ku {
		goto aX
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kv
	if kv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aX:
	if cV == 0 {
		goto cb
	}
	kw = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kw {
		goto aY
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kx
	if kx != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aY:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ky
	if aE == ky {
		goto ae
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kz {
		goto ae
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kA
	if kA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ae:
	if aC == 0 {
		goto af
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kB {
		goto af
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kC
	if kC != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
af:
	if aD == 0 {
		goto g
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < kD {
		goto g
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kE
	if kE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
g:
	kR = m.Env.PyThreadState_Get(m)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+208))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if cY == 0 {
		goto aZ
	}
	qe = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	if qe == a7 {
		goto aZ
	}
	qf = m.Env.PyException_SetTraceback(m, cY, a7)
	a = m.M
aZ:
	cZ = *(*int32)(unsafe.Add(a, uint32(kR)+88))
	*(*int32)(unsafe.Add(a, uint32(kR)+88)) = cY
	if cZ == 0 {
		goto ag
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kS {
		goto ag
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kT
	if kT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
ag:
	if cX == 0 {
		goto ah
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kU {
		goto ah
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kV
	if kV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ah:
	if a7 == 0 {
		goto ai
	}
	kW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < kW {
		goto ai
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kX
	if kX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ai:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eO
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eO
	kY = 1061
cc:
	kZ = *(*int32)(unsafe.Add(a, uint32(t)+92))
	c0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	qg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = qg
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if c0 == 0 {
		goto aj
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < k0 {
		goto aj
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = k1
	if k1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aj:
	if c2 == 0 {
		goto ak
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < k2 {
		goto ak
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = k3
	if k3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
ak:
	if c1 == 0 {
		goto al
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < k4 {
		goto al
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = k5
	if k5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
al:
	a8 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if c4 == c3 {
		goto am
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < k6 {
		goto am
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = k7
	if k7 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
am:
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = k8
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c5 == k8 {
		goto an
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < k9 {
		goto an
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = la
	if la != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
an:
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = lb
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c6 == lb {
		goto ao
	}
	lc = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lc {
		goto ao
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ld
	if ld != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ao:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = le
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if c7 == le {
		goto ap
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < lf {
		goto ap
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lg
	if lg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ap:
	lh = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	L = *(*int32)(unsafe.Add(a, uint32(lh)))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(lh))) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = c8
	if L == c8 {
		goto cd
	}
	qh = m.G5
	if L != qh {
		goto ce
	}
cd:
	if L == 0 {
		goto aq
	}
	li = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < li {
		goto aq
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lj
	if lj != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	lm = 0
	bG = lm
	bH = lm
	ln = c8
cf:
	Fn1959(m, a8, b+196, b+200, b+204)
	a = m.M
	qi = m.G5
	lo = *(*int32)(unsafe.Add(a, uint32(qi)))
	if 1073741823 < lo {
		goto cg
	}
	qj = m.G5
	*(*int32)(unsafe.Add(a, uint32(qj))) = lo + 1
cg:
	eR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	qk = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = qk
	lp = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < lp {
		goto a0
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = lq
	if lq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
a0:
	ql = m.G5
	lr = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 1073741823 < lr {
		goto ch
	}
	qm = m.G5
	*(*int32)(unsafe.Add(a, uint32(qm))) = lr + 1
ch:
	eS = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qn = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = qn
	ls = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < ls {
		goto a1
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = lt
	if lt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
a1:
	lu = *(*int32)(unsafe.Add(a, uint32(a8)+92))
	c9 = *(*int32)(unsafe.Add(a, uint32(lu)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = ln
	if c9 == 0 {
		goto ar
	}
	lv = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < lv {
		goto ar
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = lw
	if lw != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
ar:
	if bG == 0 {
		goto as
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lx {
		goto as
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ly
	if ly != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
as:
	if bH == 0 {
		goto at
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < lz {
		goto at
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = lA
	if lA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
at:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	da = *(*int32)(unsafe.Add(a, uint32(b)+196))
	db = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if db == 0 {
		goto a2
	}
	qo = *(*int32)(unsafe.Add(a, uint32(db)+20))
	if qo == a9 {
		goto a2
	}
	qp = m.Env.PyException_SetTraceback(m, db, a9)
	a = m.M
a2:
	dc = *(*int32)(unsafe.Add(a, uint32(a8)+88))
	*(*int32)(unsafe.Add(a, uint32(a8)+88)) = db
	if dc == 0 {
		goto au
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lB {
		goto au
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lC
	if lC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
au:
	if da == 0 {
		goto av
	}
	lD = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lD {
		goto av
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lE
	if lE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
av:
	if a9 == 0 {
		goto aw
	}
	lF = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lF {
		goto aw
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lG
	if lG != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aw:
	dd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dd
	Z = a8
	aa = kY
	ab = dd
	goto b
a:
	i5 = 0
	u = g
	ay = h
	D = i5
	E = i5
	F = i
	x = j
	G = k
	H = l
	y = n
	goto c
d:
	g = l1
	h = at
	i = 0
	j = au
	k = av
	l = aw
	n = ax
	goto a
ci:
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = i4
	pC = m.G1
	if i4 == 0 {
		goto cj
	}
	u = l1
	ay = d
	D = P
	E = cz
	F = cA
	x = bu
	G = e
	H = f
	y = pC + 1003
	goto c
ck:
	u = l1
	ay = d
	D = P
	E = aY
	F = eu
	x = bu
	G = e
	H = f
	y = pA + 1003
	goto c
a3:
	pB = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if i3 <= 1073741823 {
		goto ci
	}
	u = l1
	ay = d
	D = P
	E = cz
	F = cA
	x = bu
	G = e
	H = f
	y = pB + 1003
	goto c
h:
	i1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < i1 {
		goto a4
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i2
	if i2 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a4:
	pv = Fn2340(m)
	a = m.M
	if pv != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	pw = m.G1
	px = m.G25
	py = *(*int32)(unsafe.Add(a, uint32(px)))
	pz = m.Env.PyErr_Format(m, py, pw+49421, b+48)
	a = m.M
cl:
	pA = m.G1
	eu = 0
	if aZ == eu {
		goto ck
	}
	cy = aZ
	cz = aY
	cA = eu
	goto a3
l:
	er = *(*int32)(unsafe.Add(a, uint32(c)+60))
	iF = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < iF {
		iG = er
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = iF + 1
	pm = *(*int32)(unsafe.Add(a, uint32(c)+60))
	iG = pm
cm:
	iH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iG
	if cu == 0 {
		goto ax
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iI {
		goto ax
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = iJ
	if iJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ax:
	if ar == 0 {
		goto ay
	}
	iK = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < iK {
		goto ay
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = iL
	if iL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ay:
	if as == 0 {
		goto az
	}
	iM = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iM {
		goto az
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iN
	if iN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(iO)))
	pn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(iO))) = pn
	cw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if cv == 0 {
		goto aA
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iP {
		goto aA
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = iQ
	if iQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aA:
	if cx == 0 {
		goto aB
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < iR {
		goto aB
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = iS
	if iS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aB:
	if cw == 0 {
		goto aC
	}
	iT = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < iT {
		goto aC
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = iU
	if iU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aC:
	po = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	pp = m.G5
	iV = *(*int32)(unsafe.Add(a, uint32(pp)))
	if 1073741823 < iV {
		goto cn
	}
	pq = m.G5
	*(*int32)(unsafe.Add(a, uint32(pq))) = iV + 1
cn:
	es = *(*int32)(unsafe.Add(a, uint32(c)+24))
	pr = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = pr
	iW = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < iW {
		goto a5
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = iX
	if iX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
a5:
	ps = m.G5
	iY = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < iY {
		goto co
	}
	pt = m.G5
	*(*int32)(unsafe.Add(a, uint32(pt))) = iY + 1
co:
	et = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pu = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pu
	iZ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < iZ {
		goto a6
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = i0
	if i0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = po
	dk = l0
	eT = b
	goto w
aD:
	mU = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[1])))
	mV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(mV)+72))
	if fG == 0 {
		goto cp
	}
	mW = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, J, fF)
	a = m.M
	A = mW
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = A
	mY = m.G1
	fH = 1025
	if A != 0 {
		goto cr
	}
	fI = 0
	u = l1
	ay = d
	D = J
	E = fI
	F = fI
	x = fH
	G = e
	H = f
	y = mY + 1003
	goto c
a7:
	at = d
	au = 1025
	av = e
	aw = f
	ax = fE
	goto d
bU:
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	eV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = eV
	fB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	mS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = eV
	fC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = eV
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mR
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mQ
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mS
	mT = m.G1
	if l2 != 0 {
		ct = fD
		ar = fB
		as = fC
		goto l
	}
	at = fD
	au = 1047
	av = fB
	aw = fC
	ax = mT + 1003
	goto d
bT:
	l6 = m.G5
	if l2 == l6 {
		goto cs
	}
	eW = 1017
	dl = 0
	if l2 == dl {
		Z = l1
		aa = eW
		ab = dl
		goto b
	}
	l7 = m.G1
	l8 = m.G10
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	m.Env.PyErr_SetString(m, l9, l7+64609)
	a = m.M
	Z = l1
	aa = eW
	ab = dl
	goto b
cs:
	bK = 0
	ac = m.Env.PyList_New(m, bK)
	a = m.M
	if ac == 0 {
		Z = l1
		aa = 1019
		ab = bK
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ma = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	mb = m.G20
	if ma != mb {
		goto ct
	}
	eX = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if eX <= bL {
		goto a8
	}
	if bL <= eX>>1 {
		goto a8
	}
	eY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eY {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eY + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bL + 1
	mc = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(mc+bL<<2))) = ac
m:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	mg = m.G21
	if e2 == mg {
		goto cv
	}
	mh = m.G20
	if e2 != mh {
		goto cw
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e3 != 5 {
		bf = e3
		goto a9
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < e5 {
		dn = e4
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = e5 + 1
	mi = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dn = mi
cx:
	be = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e6 {
		do = dn
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = e6 + 1
	mj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	do = mj
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = be
	bO = *(*int32)(unsafe.Add(a, uint32(do)+8))
	e7 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < e7 {
		dp = do
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = e7 + 1
	mk = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dp = mk
cz:
	bP = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < e8 {
		e9 = dp
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = e8 + 1
	ml = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e9 = ml
cA:
	bQ = *(*int32)(unsafe.Add(a, uint32(e9)+16))
	fa = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fa {
		bj = be
		bk = bQ
		bl = bO
		bm = bN
		bn = bP
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fa + 1
	bj = be
	bk = bQ
	bl = bO
	bm = bN
	bn = bP
n:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bm
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bl
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bn
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = fm
	mB = m.G5
	fn = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < fn {
		goto cB
	}
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(mC))) = fn + 1
cB:
	mD = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mD
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dv = fo
cC:
	ae = *(*int32)(unsafe.Add(a, uint32(dv)))
	if ae == 0 {
		goto cD
	}
	mE = m.G5
	if ae != mE {
		goto cE
	}
cD:
	fp = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	if fp != 0 {
		dv = fp
		goto cC
	}
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dw
	fs = fo
	ft = dw
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ft
	dy = fs
cG:
	af = *(*int32)(unsafe.Add(a, uint32(dy)))
	if af == 0 {
		goto cH
	}
	mH = m.G5
	if af != mH {
		goto cI
	}
cH:
	fu = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	if fu != 0 {
		dy = fu
		goto cG
	}
	dz = 0
	d = dz
	e = dz
	f = dz
cJ:
	fx = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[2])))
	dB = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	mK = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, dB, mK)
	a = m.M
	if bo == 0 {
		goto cK
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fy {
		J = bo
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = fy + 1
	J = bo
	goto aD
ct:
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ad
	dm = 0
	bM = m.Env.PyObject_VectorcallMethod(m, mf, b+160, int32(-2147483646), dm)
	a = m.M
	if bM == dm {
		lL = dm
		goto aQ
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < e0 {
		goto m
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = e1
	if e1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto m
a8:
	eZ = 0
	md = m.Env.PyList_Append(m, ad, ac)
	a = m.M
	if eZ <= md {
		goto m
	}
	lL = eZ
	goto aQ
cw:
	q = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = q
	bh = 1021
	if q == 0 {
		Z = l1
		aa = bh
		ab = bK
		goto b
	}
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(mu)+112))
	aH = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if aH != 0 {
		goto cL
	}
	dr = 0
	bI = dr
	bJ = mt + 24710
	ba = dr
	bb = dr
	goto f
cM:
	bR = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ff {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = ff + 1
cN:
	bg = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bg
	fg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fg {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fg + 1
cO:
	bS = *(*int32)(unsafe.Add(a, uint32(s)+24))
	fh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fh {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fh + 1
cP:
	bT = *(*int32)(unsafe.Add(a, uint32(s)+28))
	fi = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fi {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fi + 1
cQ:
	bU = *(*int32)(unsafe.Add(a, uint32(s)+32))
	fj = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fj {
		bj = bg
		bk = bU
		bl = bS
		bm = bR
		bn = bT
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fj + 1
	bj = bg
	bk = bU
	bl = bS
	bm = bR
	bn = bT
	goto n
a9:
	if bf < 6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 5
	mm = m.G1
	mn = m.G25
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_Format(m, mo, mm+98363, b+64)
	a = m.M
	Z = l1
	aa = 1021
	ab = bK
	goto b
cv:
	fb = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if fb == 5 {
		goto cM
	}
	bf = fb
	goto a9
cR:
	dq = 0
	fc = 1021
	if bf < dq {
		Z = l1
		aa = fc
		ab = dq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bf
	fd = m.G1
	if bf == 1 {
		goto cS
	}
	fe = 24710
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fd + fe
	mq = m.G25
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_Format(m, mr, fd+49421, b+80)
	a = m.M
	Z = l1
	aa = fc
	ab = dq
	goto b
cS:
	fe = 98896
	goto cT
cL:
	mv = m.G1
	ds = 0
	dt = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if dt == 0 {
		bI = 1
		bJ = mv + 98896
		ba = 0
		bb = ds
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dt
	mw = m.G1
	bi = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if bi == 0 {
		bI = 2
		bJ = mw + 24710
		ba = 0
		bb = ds
		goto f
	}
	mx = m.G1
	bV = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if bV == 0 {
		bI = 3
		bJ = mx + 24710
		ba = bi
		bb = ds
		goto f
	}
	my = m.G1
	du = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if du == 0 {
		bI = 4
		bJ = my + 24710
		ba = bi
		bb = bV
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = du
	mz = m.T0[aG].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	mA = Fn2343(m, mz, 5)
	a = m.M
	if !(0 <= mA) {
		de = bi
		df = bV
		goto aR
	}
	fk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fk {
		goto ba
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fl
	if fl != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 0
	bj = dt
	bk = du
	bl = bi
	bm = aH
	bn = bV
	goto n
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ae
	fq = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fq {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = fq + 1
cU:
	dx = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dx
	fr = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < fr {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = fr + 1
cV:
	mF = m.Env.PyException_GetTraceback(m, ae)
	a = m.M
	mG = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	fs = mG
	ft = mF
	goto cF
cI:
	fv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fv {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fv + 1
cW:
	dA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < fw {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = fw + 1
cX:
	mI = m.Env.PyException_GetTraceback(m, af)
	a = m.M
	d = af
	e = dA
	f = mI
	goto cJ
cK:
	fz = m.Env.PyErr_Occurred(m)
	a = m.M
	if fz == 0 {
		goto bb
	}
	mL = m.G1
	mM = m.G11
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, fz, mN)
	a = m.M
	if mO != 0 {
		goto cY
	}
	fE = mL + 1003
	goto a7
bb:
	mP = m.G1
	fA = Fn1978(m, dB)
	a = m.M
	if fA != 0 {
		J = fA
		goto aD
	}
	fE = mP + 1003
	goto a7
cY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
cp:
	mX = m.Env.PyObject_GetAttr(m, J, fF)
	a = m.M
	A = mX
	goto cq
cr:
	fJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fJ {
		goto bc
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fK
	if fK != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bc:
	mZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m0 = m.G43
	if mZ == m0 {
		goto cZ
	}
	fP = -2147483648
	fQ = b + 160 | 4
	fR = A
	ag = 0
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ag
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = m2
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = m3
	m4 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[4])))
	if ah == 0 {
		f0 = ag
		goto c1
	}
	fS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fS {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fS + 1
c2:
	dD = m.Env.PyObject_Vectorcall(m, fR, fQ, fP, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dD
	if ag == 0 {
		goto aE
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fT {
		goto aE
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fU
	if fU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aE:
	fV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fV {
		goto bd
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fW
	if fW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+216))
	fX = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fX {
		goto be
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = fY
	if fY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
be:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = fZ
	if dD != 0 {
		goto c3
	}
	f0 = fZ
c1:
	m5 = m.G1
	f1 = 0
	u = l1
	ay = d
	D = f1
	E = f0
	F = f1
	x = fH
	G = e
	H = f
	y = m5 + 1003
	goto c
cZ:
	bW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < fL {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = fL + 1
c4:
	fM = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < fM {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = fM + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bW
	fN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fN {
		goto bf
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fO
	if fO != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bf:
	fP = 1
	fQ = b + 160
	fR = bW
	ag = dC
	goto c0
c3:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dD
	f2 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < f2 {
		goto bg
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = f3
	if f3 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bg:
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ai
	f4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f4 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = f4 + 1
c6:
	m6 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = m6
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ai
	bX = 0
	bp = m.Env.PyObject_VectorcallMethod(m, m8, b+160, int32(-2147483646), bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bp
	f5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < f5 {
		goto bh
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = f6
	if f6 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	m9 = m.G1
	if bp == 0 {
		g = l1
		h = d
		i = bX
		j = 1026
		k = e
		l = f
		n = m9 + 1003
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < f7 {
		goto bi
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = f8
	if f8 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bi:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+40))
	na = m.G5
	if aI == na {
		goto o
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	nb = m.G20
	if f9 == nb {
		goto c7
	}
	nc = m.G21
	if f9 != nc {
		goto c8
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aI
	ga = 0
	gb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gb {
		dH = ga
		bY = ga
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gb + 1
	gc = 0
	dH = gc
	bY = gc
bj:
	gf = b + 124
	gg = 0
	v = dH
	bq = gg
	br = gg
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if bY != 0 {
		goto c9
	}
	ng = *(*int32)(unsafe.Add(a, uint32(w)+4))
	nh = m.G20
	gh = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ng != nh {
		goto da
	}
	if gh <= v {
		goto p
	}
	ni = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(ni+v<<2)))
	gi = *(*int32)(unsafe.Add(a, uint32(dI)))
	if gi < 1073741824 {
		dK = dI
		gk = gi
		goto bk
	}
	bZ = dI
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bZ
	aN = v + 1
	p = bZ
db:
	gC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nJ = m.G21
	if gC == nJ {
		goto dc
	}
	nK = m.G20
	if gC != nK {
		goto dd
	}
	gD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gD != 5 {
		bt = gD
		goto bm
	}
	gE = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < gF {
		dR = gE
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = gF + 1
	nL = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dR = nL
de:
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < gG {
		dT = dR
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = gG + 1
	nM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dT = nM
df:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < gH {
		dV = dT
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = gH + 1
	nN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dV = nN
dg:
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < gI {
		gJ = dV
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = gI + 1
	nO = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gJ = nO
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(gJ)+16))
	gK = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < gK {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = gK + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dX
	d2 = dU
	d3 = dQ
	d4 = dS
bn:
	gU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gU {
		goto bo
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gV
	if gV != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	b5 = d2
	b6 = d3
	b7 = d4
aF:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = b6
	if b8 == 0 {
		goto aG
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < g5 {
		goto aG
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = g6
	if g6 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aG:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b7
	g7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < g7 {
		goto bp
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = g8
	if g8 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
bp:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b5
	g9 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g9 {
		goto bq
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = ha
	if ha != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bq:
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n5
	hb = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hb {
		goto br
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = hc
	if hc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
br:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n6
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = hd
	if b9 == hd {
		goto aH
	}
	he = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < he {
		goto aH
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = hf
	if hf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
aH:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = R
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hg = Fn2272(m, n8, n9)
	a = m.M
	if R <= hg {
		goto dj
	}
	g = l1
	h = d
	i = R
	j = 1030
	k = e
	l = f
	n = n7 + 1003
	goto a
o:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+56))
	iw = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iw {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = iw + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cs
	pf = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pf
	pg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pg
	ep = 0
	ix = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[6])))
	aX = m.Env.PyObject_VectorcallMethod(m, ph, b+120, int32(-2147483645), ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aX
	Fn1910(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ep
	iy = 1047
	if aX != 0 {
		goto dl
	}
	g = l1
	h = d
	i = ep
	j = iy
	k = e
	l = f
	n = ix + 1003
	goto a
c8:
	dG = m.Env.PyObject_GetIter(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dG
	nd = m.G1
	gd = 1028
	if dG == 0 {
		g = l1
		h = d
		i = bX
		j = gd
		k = e
		l = f
		n = nd + 1003
		goto a
	}
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(nf)+112))
	if ge != 0 {
		dH = -1
		bY = ge
		goto bj
	}
	g = l1
	h = d
	i = bX
	j = gd
	k = e
	l = f
	n = ne + 1003
	goto a
q:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	Fn1910(m, cp)
	a = m.M
	Fn1910(m, cq)
	a = m.M
	Fn1910(m, co)
	a = m.M
	Fn2327(m, aV, b+144, b+140, b+136)
	a = m.M
	Fn1959(m, aV, b+156, b+152, b+148)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iu = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < iu {
		goto bs
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = iv
	if iv != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bs:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn1960(m, aV, o5, o6, o7)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	pa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2003(m, aV, o8, o9, pa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aq
	pb = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	pe = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn1960(m, aV, pc, pd, pe)
	a = m.M
	g = aV
	h = d
	i = R
	j = cr
	k = e
	l = f
	n = pb + 1003
	goto a
r:
	it = 0
	co = it
	cp = it
	cq = cm
	cr = cn
	goto q
bt:
	cm = 0
	cn = bw
	goto r
dm:
	co = em
	cp = B
	cq = 0
	cr = en
	goto q
p:
	gm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gm {
		goto bu
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gn
	if gn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bu:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dM
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nn = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if nn == dM {
		goto dn
	}
	gp = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	no = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if gp <= no>>1 {
		goto do
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = gq
	np = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	nq = *(*int32)(unsafe.Add(a, uint32(np+gq<<2)))
	aj = nq
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aj
	nt = m.G1
	gr = 1044
	if aj != 0 {
		goto dq
	}
	g = l1
	h = d
	i = dM
	j = gr
	k = e
	l = f
	n = nt + 1003
	goto a
c9:
	dL = m.T0[bY].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dL
	if dL != 0 {
		aN = v
		p = dL
		goto db
	}
	gl = m.Env.PyErr_Occurred(m)
	a = m.M
	if gl == 0 {
		goto p
	}
	nj = m.G1
	nk = m.G22
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	nm = Fn2008(m, gl, nl)
	a = m.M
	if nm != 0 {
		goto dr
	}
	at = d
	au = 1028
	av = e
	aw = f
	ax = nj + 1003
	goto d
bk:
	*(*int32)(unsafe.Add(a, uint32(dK))) = gk + 1
	bZ = dK
	goto bl
da:
	if gh <= v {
		goto p
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(w+v<<2+16)))
	gj = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gj {
		bZ = dJ
		goto bl
	}
	dK = dJ
	gk = gj
	goto bk
dr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
dn:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gu
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bs = m.Env.PyObject_Repr(m, nw)
	a = m.M
	if bs != 0 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	nx = m.G1
	g = l1
	h = d
	i = gu
	j = 1046
	k = e
	l = f
	n = nx + 1003
	goto a
do:
	nr = m.G1
	ns = Fn2420(m, nr+788360, aJ)
	a = m.M
	aj = ns
	goto dp
dq:
	b0 = 0
	Fn2007(m, aj, b0, b0, b0)
	a = m.M
	gs = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gs {
		goto bv
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gt
	if gt != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	nu = m.G1
	g = l1
	h = d
	i = b0
	j = gr
	k = e
	l = f
	n = nu + 1003
	goto a
ds:
	ny = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[7])))
	nz = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	nA = m.G17
	if nz != nA {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bs
	ak = bs
du:
	dO = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = nD
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	nE = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	aK = Fn2311(m, b+120, 3, nE+44, gv<<25>>31+int32(uint32(gv)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aK
	dP = 1046
	if aK != 0 {
		goto dv
	}
	at = d
	au = dP
	av = e
	aw = f
	ax = dO + 1003
	goto d
dt:
	dN = Fn2310(m, bs, ny)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dN
	nB = m.G1
	if dN != 0 {
		ak = dN
		goto du
	}
	at = d
	au = 1046
	av = e
	aw = f
	ax = nB + 1003
	goto d
dv:
	gw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gw {
		goto bw
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gx
	if gx != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bw:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	nF = m.G63
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	aM = Fn1968(m, nG, b+116, -2147483647, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aM
	Fn1910(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aL
	gy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gy {
		goto bx
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gz
	if gz != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	nH = m.G1
	if aM == 0 {
		g = l1
		h = d
		i = aL
		j = dP
		k = e
		l = f
		n = nH + 1003
		goto a
	}
	b1 = 0
	Fn2007(m, aM, b1, b1, b1)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gA {
		goto by
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gB
	if gB != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	nI = m.G1
	g = l1
	h = d
	i = b1
	j = dP
	k = e
	l = f
	n = nI + 1003
	goto a
dd:
	nW = m.G1
	bu = 1028
	r = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if r != 0 {
		goto dw
	}
	at = d
	au = bu
	av = e
	aw = f
	ax = nW + 1003
	goto d
dx:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gP = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gP {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = gP + 1
dy:
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	gQ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < gQ {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = gQ + 1
dz:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	gR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gR {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gR + 1
dA:
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = d0
	gS = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < gS {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = gS + 1
dB:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d1
	gT = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < gT {
		d2 = b4
		d3 = b2
		d4 = b3
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = gT + 1
	d2 = b4
	d3 = b2
	d4 = b3
	goto bn
bm:
	if bt < 6 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 5
	gM = m.G1
	nP = m.G25
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)))
	nR = m.Env.PyErr_Format(m, nQ, gM+98363, b+16)
	a = m.M
	at = d
	au = 1028
	av = e
	aw = f
	ax = gM + 1003
	goto d
dc:
	gL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gL == 5 {
		goto dx
	}
	bt = gL
	goto bm
dC:
	nS = m.G1
	dY = 0
	gN = 1028
	if !(dY <= bt) {
		g = l1
		h = d
		i = dY
		j = gN
		k = e
		l = f
		n = nS + 1003
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bt
	dZ = m.G1
	if bt == 1 {
		goto dD
	}
	gO = 24710
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dZ + gO
	nT = m.G25
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, dZ+49421, b+32)
	a = m.M
	g = l1
	h = d
	i = dY
	j = gN
	k = e
	l = f
	n = dZ + 1003
	goto a
dD:
	gO = 98896
	goto dE
dw:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	gW = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < gW {
		goto bz
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = gX
	if gX != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bz:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gY
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(nY)+112))
	P = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if P == 0 {
		gZ = 0
		by = gZ
		bz = nX + 24710
		aY = gY
		aZ = gZ
		goto h
	}
	nZ = m.G1
	g0 = 0
	Q = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if Q == 0 {
		by = 1
		bz = nZ + 98896
		aY = 0
		aZ = g0
		goto h
	}
	n0 = m.G1
	al = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if al == 0 {
		by = 2
		bz = n0 + 24710
		aY = Q
		aZ = g0
		goto h
	}
	n1 = m.G1
	g1 = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if g1 == 0 {
		by = 3
		bz = n1 + 24710
		aY = Q
		aZ = al
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g1
	n2 = m.G1
	g2 = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if g2 == 0 {
		by = 4
		bz = n2 + 24710
		aY = Q
		aZ = al
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = g2
	n3 = m.T0[aO].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	n4 = Fn2343(m, n3, 5)
	a = m.M
	if n4 < 0 {
		cy = al
		cz = Q
		cA = r
		goto a3
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g3 {
		b5 = al
		b6 = P
		b7 = Q
		goto aF
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g4
	if g4 != 0 {
		b5 = al
		b6 = P
		b7 = Q
		goto aF
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b5 = al
	b6 = P
	b7 = Q
	goto aF
dj:
	if hg != 0 {
		v = aN
		goto i
	}
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	d9 = oa
dF:
	S = *(*int32)(unsafe.Add(a, uint32(d9)))
	if S == 0 {
		goto dG
	}
	ob = m.G5
	if S != ob {
		goto dH
	}
dG:
	hh = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	if hh != 0 {
		d9 = hh
		goto dF
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bv
	am = bv
	aP = bv
	aQ = bv
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = am
	an = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = an
	hk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hk {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = hk + 1
dJ:
	od = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = od
	oe = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	aR = m.Env.PyObject_VectorcallMethod(m, of, b+120, int32(-2147483646), int32(0))
	a = m.M
	hl = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hl {
		goto bA
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hm
	if hm != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bA:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hn
	og = m.G1
	if aR == hn {
		goto dK
	}
	ho = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ho {
		goto bB
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hp
	if hp != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	Fn1960(m, l1, aQ, aP, am)
	a = m.M
	hq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hq {
		goto o
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hr
	if hr != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto o
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = S
	hi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hi {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hi + 1
dL:
	ca = *(*int32)(unsafe.Add(a, uint32(S)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ca
	hj = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < hj {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = hj + 1
dM:
	oc = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	am = oc
	aP = S
	aQ = ca
	goto dI
dK:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ea
	oh = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	oi = m.G63
	ht = 1033
	if hs == 0 {
		Fn1960(m, l1, aQ, aP, am)
		a = m.M
		g = l1
		h = d
		i = R
		j = ht
		k = e
		l = f
		n = oh + 1003
		goto a
	}
	if aR != 0 {
		goto dN
	}
	T = 1033
dO:
	if aR != 0 {
		goto dP
	}
	U = og + 1003
dQ:
	ao = *(*int32)(unsafe.Add(a, uint32(hs)+4))
	V = *(*int32)(unsafe.Add(a, uint32(oi)))
	if ao == V {
		goto s
	}
	oj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(oj)+84))
	if hu&67108864 == 0 {
		goto dR
	}
	ok = Fn1976(m, ao, V)
	a = m.M
	ee = ok
bC:
	if ee != 0 {
		goto s
	}
	Fn1960(m, l1, aQ, aP, am)
	a = m.M
	g = l1
	h = d
	i = R
	j = T
	k = e
	l = f
	n = U
	goto a
dN:
	T = br
	goto dO
dP:
	U = bq
	goto dQ
s:
	ot = m.G1
	Fn1958(m, ot+49071, T, U)
	a = m.M
	Fn1959(m, l1, b+216, b+192, b+208)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(b)+192))
	hz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hz {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hz + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aS
	ou = m.G1
	bw = 1038
	ov = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cb = m.Env.PyObject_Repr(m, ov)
	a = m.M
	if cb == 0 {
		goto bt
	}
	ow = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[7])))
	ox = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	oy = m.G17
	if ox == oy {
		B = cb
		goto dT
	}
	hA = Fn2310(m, cb, ow)
	a = m.M
	if hA == 0 {
		goto bt
	}
	B = hA
dT:
	aT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oz = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	oA = m.G17
	if oz != oA {
		goto dU
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aT)))
	oB = m.G17
	if 1073741823 < hB {
		W = aT
		eg = oB
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = hB + 1
	oC = m.G17
	W = aT
	eg = oC
bD:
	oE = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[11])))
	hE = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if hE == 0 {
		goto dV
	}
	oF = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, W, hD)
	a = m.M
	ap = oF
dW:
	if ap == 0 {
		em = W
		en = bw
		goto aI
	}
	hF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hF {
		goto bE
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hG
	if hG != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bE:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	C = Fn1968(m, ap, b+120|4, -2147483648, 0)
	a = m.M
	if C != 0 {
		goto dX
	}
	co = 0
	cp = B
	cq = ap
	cr = bw
	goto q
dR:
	ol = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+84))
	if -1 < om {
		goto t
	}
	if -1 < hu {
		goto t
	}
	on = *(*int32)(unsafe.Add(a, uint32(ao)+84))
	if on&1073741824 == 0 {
		goto t
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(V)+87)))
	if oo&64 == 0 {
		goto t
	}
	eb = *(*int32)(unsafe.Add(a, uint32(ao)+172))
	if eb == 0 {
		goto dY
	}
	op = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if 1 <= hv {
		goto dZ
	}
	Fn1960(m, l1, aQ, aP, am)
	a = m.M
	g = l1
	h = d
	i = R
	j = ht
	k = e
	l = f
	n = op + 1003
	goto a
t:
	os = m.Env.PyErr_GivenExceptionMatches(m, ao, V)
	a = m.M
	ee = os
	goto bC
dY:
	ed = ao
d0:
	if ed == 0 {
		goto d1
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ed)+128))
	if hy == V {
		goto s
	}
	ed = hy
	goto d0
dZ:
	ec = eb + 16
	hw = hv
d2:
	oq = *(*int32)(unsafe.Add(a, uint32(ec)))
	if oq == V {
		goto s
	}
	hx = hw + -1
	if hx != 0 {
		ec = ec + 4
		hw = hx
		goto d2
	}
	Fn1960(m, l1, aQ, aP, am)
	a = m.M
	g = l1
	h = d
	i = R
	j = T
	k = e
	l = f
	n = U
	goto a
d1:
	or = m.G14
	ee = base.B2i32(V == or)
	goto bC
dU:
	ef = m.Env.PyObject_Str(m, aT)
	a = m.M
	if ef == 0 {
		hC = 0
		co = hC
		cp = B
		cq = hC
		cr = bw
		goto q
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	W = ef
	eg = oD
	goto bD
dV:
	oG = m.Env.PyObject_GetAttr(m, W, hD)
	a = m.M
	ap = oG
	goto dW
aI:
	goto dm
dX:
	hH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hH {
		goto bF
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hI
	if hI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bF:
	hJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	oH = m.G17
	if hJ != oH {
		hK = m.G1
		oI = *(*int32)(unsafe.Add(a, uint32(hJ)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = hK + 24846
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = oI
		oJ = m.G10
		oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
		oL = m.Env.PyErr_Format(m, oK, hK+24481, b)
		a = m.M
		em = C
		en = bw
		goto aI
	}
	hL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oN
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = B
	hM = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = C
	oO = *(*int32)(unsafe.Add(a, uint32(B)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(C)+8))
	hN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	hO = 25
	hP = 31
	hQ = 2
	hR = 7
	hS = Fn2311(m, b+160, 4, oO+oP+44, hN<<(uint(hO)%32)>>(uint(hP)%32)+int32(uint32(hN)>>(uint(hQ)%32))&hR|(hM<<(uint(hO)%32)>>(uint(hP)%32)+int32(uint32(hM)>>(uint(hQ)%32))&hR))
	a = m.M
	if hS == 0 {
		em = C
		en = 1037
		goto aI
	}
	hT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hT {
		goto bG
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hU
	if hU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bG:
	hV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hV {
		goto bH
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hW
	if hW != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bH:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = hS
	if cc == 0 {
		goto aJ
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hX {
		goto aJ
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = hY
	if hY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aJ:
	oQ = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[14])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oR = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(oR)+72))
	if h0 == 0 {
		goto d3
	}
	oS = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, eh, hZ)
	a = m.M
	aU = oS
d4:
	h1 = 1040
	cd = 0
	if aU == cd {
		cm = cd
		cn = h1
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	oU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oU
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[15])))
	oX = m.G63
	ce = *(*int32)(unsafe.Add(a, uint32(oX)))
	ei = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if oW != ei {
		goto d5
	}
	h2 = 24
d6:
	h3 = *(*int32)(unsafe.Add(a, uint32(ce+h2)))
	if h3 == 0 {
		goto bI
	}
	o0 = m.T0[h3].(func(*base.Module, int32, int32, int32, int32) int32)(m, ce, gf, -2147483646, 0)
	a = m.M
	ej = o0
d7:
	h4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < h4 {
		goto bJ
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = h5
	if h5 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bJ:
	if ej == 0 {
		cm = cd
		cn = h1
		goto r
	}
	ek = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ej
	h6 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < h6 {
		goto bK
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = h7
	if h7 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bK:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	h8 = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	if h8 <= cg {
		goto bL
	}
	if cg <= h8>>1 {
		goto bL
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h9 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = h9 + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = cg + 1
	o2 = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	*(*int32)(unsafe.Add(a, uint32(o2+cg<<2))) = cf
d9:
	el = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ia = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ia {
		goto bM
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = ib
	if ib != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bM:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ic
	ch = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if ch == ic {
		goto aK
	}
	id = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < id {
		goto aK
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ie
	if ie != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ig {
		goto bN
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ih
	if ih != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bN:
	ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ii
	ci = *(*int32)(unsafe.Add(a, uint32(b)+208))
	if ci == ii {
		goto aL
	}
	ij = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ij {
		goto aL
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ik
	if ik != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aL:
	il = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cj = *(*int32)(unsafe.Add(a, uint32(il)))
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(il))) = o4
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = im
	ck = *(*int32)(unsafe.Add(a, uint32(b)+180))
	cl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cj == im {
		goto aM
	}
	in = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < in {
		goto aM
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = io
	if io != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aM:
	if cl == 0 {
		goto aN
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ip {
		goto aN
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iq
	if iq != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aN:
	if ck == 0 {
		v = aN
		bq = U
		br = T
		goto i
	}
	ir = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ir {
		v = aN
		bq = U
		br = T
		goto i
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = is
	if is != 0 {
		v = aN
		bq = U
		br = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
	v = aN
	bq = U
	br = T
	goto i
d3:
	oT = m.Env.PyObject_GetAttr(m, eh, hZ)
	a = m.M
	aU = oT
	goto d4
bI:
	o1 = m.Env.PyObject_VectorcallDict(m, ce, gf, int32(-2147483646), int32(0))
	a = m.M
	ej = o1
	goto d7
d5:
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(ei)+85)))
	if oY&8 == 0 {
		goto bI
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(ei)+28))
	h2 = oZ
	goto d6
bL:
	o3 = m.Env.PyList_Append(m, bx, cf)
	a = m.M
	if o3 != -1 {
		goto d9
	}
	cm = cd
	cn = 1041
	goto r
dl:
	iz = Fn2298(m, l0, aX, b+220)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iA {
		goto bO
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iB
	if iB != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bO:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = iC
	pi = m.G1
	if iz == 1 {
		goto ea
	}
	if iz != 0 {
		g = l1
		h = d
		i = iC
		j = iy
		k = e
		l = f
		n = pi + 1003
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+220))
	iD = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < iD {
		ct = d
		ar = e
		as = f
		goto l
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = iE
	if iE != 0 {
		ct = d
		ar = e
		as = f
		goto l
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
	ct = d
	ar = e
	as = f
	goto l
ea:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = pk
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = e
	pl = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = pl
	Fn1996(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	eU = b
	goto aP
cj:
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	pD = m.G1
	u = l1
	ay = d
	D = P
	E = cz
	F = cA
	x = bu
	G = e
	H = f
	y = pD + 1003
	goto c
bX:
	pH = *(*int32)(unsafe.Add(a, uint32(az)+4))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+84))
	if -1 < pI {
		goto u
	}
	if -1 < jp {
		goto u
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(az)+84))
	if pJ&1073741824 == 0 {
		goto u
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if pK&64 == 0 {
		goto u
	}
	ev = *(*int32)(unsafe.Add(a, uint32(az)+172))
	if ev == 0 {
		goto eb
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if jq < 1 {
		t = u
		bC = x
		bD = y
		goto k
	}
	ew = ev + 16
	jr = jq
ec:
	pL = *(*int32)(unsafe.Add(a, uint32(ew)))
	if pL == X {
		goto K
	}
	js = jr + -1
	if js == 0 {
		t = u
		bC = x
		bD = y
		goto k
	}
	ew = ew + 4
	jr = js
	goto ec
u:
	pN = m.Env.PyErr_GivenExceptionMatches(m, az, X)
	a = m.M
	ey = pN
	goto aT
eb:
	ex = az
ed:
	if ex == 0 {
		goto ee
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if jt != X {
		ex = jt
		goto ed
	}
	goto K
ee:
	pM = m.G14
	ey = base.B2i32(X == pM)
	goto aT
aU:
	pQ = m.Env.PyList_Append(m, bA, cG)
	a = m.M
	if pQ != -1 {
		goto b0
	}
	jG = 1050
	goto b2
b4:
	eB = *(*int32)(unsafe.Add(a, uint32(K)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < jN {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = jN + 1
ef:
	bB = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bB != 0 {
		goto eg
	}
	eC = 0
bP:
	a3 = eB
	a4 = eC
	eD = K
	goto b5
eg:
	jO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jO {
		eC = bB
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jO + 1
	eC = bB
	goto bP
bQ:
	Fn1960(m, t, aE, aC, aD)
	a = m.M
	kY = 1055
	goto cc
b8:
	kq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kq {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = kq + 1
eh:
	eH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < kr {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = kr + 1
ei:
	p1 = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aB = p2
	aC = aA
	aD = p1
	aE = eH
	goto b9
cb:
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kF
	eI = *(*int32)(unsafe.Add(a, uint32(t)+88))
	p5 = m.G63
	if eI == kF {
		goto bQ
	}
	Y = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	I = *(*int32)(unsafe.Add(a, uint32(p5)))
	if Y != I {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = 0
	cW = eI
ek:
	kP = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kP {
		goto aO
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kQ
	if kQ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aO:
	Fn1960(m, t, aE, aC, aD)
	a = m.M
	goto g
ej:
	p6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kG = *(*int32)(unsafe.Add(a, uint32(p6)+84))
	if kG&67108864 == 0 {
		goto el
	}
	p7 = Fn1976(m, Y, I)
	a = m.M
	eN = p7
bR:
	if eN == 0 {
		goto bQ
	}
	kN = *(*int32)(unsafe.Add(a, uint32(t)+88))
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = kO
	if kN == kO {
		goto aO
	}
	cW = kN
	goto ek
el:
	p8 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+84))
	if -1 < p9 {
		goto v
	}
	if -1 < kG {
		goto v
	}
	qa = *(*int32)(unsafe.Add(a, uint32(Y)+84))
	if qa&1073741824 == 0 {
		goto v
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(I)+87)))
	if qb&64 == 0 {
		goto v
	}
	kH = 1
	if Y == I {
		bE = kH
		goto j
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+172))
	if eJ == 0 {
		goto em
	}
	kI = *(*int32)(unsafe.Add(a, uint32(eJ)+8))
	if 1 <= kI {
		goto en
	}
	kM = 0
eo:
	eN = kM
	goto bR
v:
	qd = m.Env.PyErr_GivenExceptionMatches(m, Y, I)
	a = m.M
	eN = qd
	goto bR
j:
	kM = bE
	goto eo
em:
	eM = Y
ep:
	if eM == 0 {
		goto eq
	}
	kL = *(*int32)(unsafe.Add(a, uint32(eM)+128))
	if kL != I {
		eM = kL
		goto ep
	}
	bE = kH
	goto j
en:
	eK = eJ + 16
	eL = kI + -1
er:
	kJ = *(*int32)(unsafe.Add(a, uint32(eK)))
	kK = base.B2i32(kJ == I)
	if kJ == I {
		bE = kK
		goto j
	}
	if eL != 0 {
		eK = eK + 4
		eL = eL + -1
		goto er
	}
	bE = kK
	goto j
eq:
	qc = m.G14
	bE = base.B2i32(I == qc)
	goto j
ce:
	eP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < lk {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = lk + 1
es:
	bF = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if bF != 0 {
		goto et
	}
	eQ = 0
bS:
	bG = eP
	bH = eQ
	ln = L
	goto cf
et:
	ll = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ll {
		eQ = bF
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = ll + 1
	eQ = bF
	goto bS
}
func Fn2565(m *base.Module, l0 int32) int32 {
	a := m.M
	var li, p, lj, dW, lk, ll, lm, dX, dY, ci, c0, dZ, d0, d1, d2, d3 int32
	var d4, c1, ln, lo, lp, lq, c2, d5, c3, d6, lr, d7, c4, ls, d8, lt int32
	var d9, ea, eb, ec, ed, ee, ef, c5, U, bm, eg, eh, c6, lu, lv, a9 int32
	var cj, aK, lw, lx, ei, ej, ly, ek, el, c7, bn, lz, lA, c8, ck, c9 int32
	var da, cl, cm, db, dc, cn, dd, lB, lC, em, en, co, lD, cp, eo, ep int32
	var lE, eq, er, de, cq, es, lF, et, eu, df, dg, ev, ew, ex, ey, ez int32
	var dh, eA, lG, lH, lI, eB, bo, lJ, eC, di, lK, eD, lL, eE, lM, lN int32
	var eF, bp, eG, eH, eI, eJ, lO, lP, eK, lQ, lR, dj, lS, eL, eM, eN int32
	var eO, eP, lT, lU, eQ, lV, bq, br, eR, eS, eT, eU, eV, lW, eW, lX int32
	var lY, dk, lZ, eX, l1, l2, l3, dl, l4, l5, l6, l7, dm, l8, l9, eY int32
	var ma, mb, mc, md, me, mf, mg, mh, mi, mj, ba, mk, ml, bb, eZ, mm int32
	var mn, mo, dn, e0, e1, bs, bt, mp, mq, bc, e2, mr, ms, mt, do, e3 int32
	var e4, bu, mu, mv, bd, e5, mw, mx, my, dp, e6, e7, bv, mz, mA, be int32
	var e8, mB, mC, mD, dq, e9, fa, bw, mE, mF, bf, fb, mG, mH, mI, dr int32
	var fc, fd, bg, mJ, mK, bh, fe, mL, mM, mN, ds, ff, fg, dt, mO, du int32
	var mP, mQ, aL, fh, mR, fi, bi, dv, fj, mS, mT, mU, fk, fl, fm, fn int32
	var fo, dw, mV, dx, mW, mX, aM, fp, mY, fq, bj, fr, mZ, m0, m1, fs int32
	var ft, fu, fv, dy, m2, cr, m3, m4, aN, fw, m5, fx, bk, fy, m6, m7 int32
	var m8, fz, fA, fB, fC, m9, na, Y, nb, fD, nc, fE, nd, ne, aO, fF int32
	var fG, G, dz, fH, fI, fJ, cs, c, dA, fK, fL, fM, d, fN, fO, fP int32
	var nf, b, fQ, ng, nh, fR, fS, fT, e, fU, ct, bx, ni, nj, nk, nl int32
	var X, nm, nn, no, dB, fV, np, nq, nr, fW, ns, nt, fX, fY, fZ, f0 int32
	var f1, cu, by, nu, nv, nw, nx, Z, ny, nz, nA, nB, f2, nC, nD, f3 int32
	var f4, f5, f6, f7, cv, bz, nE, nF, nG, nH, aa, nI, nJ, nK, nL, f8 int32
	var nM, nN, f9, ga, gb, gc, gd, cw, bA, nO, nP, nQ, nR, ab, nS, nT int32
	var nU, nV, ge, nW, nX, gf, gg, gh, gi, gj, cx, bB, nY, nZ, n0, n1 int32
	var ac, n2, n3, n4, n5, gk, n6, n7, gl, gm, gn, gp, gq, cy, bC, n8 int32
	var n9, oa, ob, ad, oc, od, oe, of, gr, og, oh, gs, gt, gu, gv, gw int32
	var cz, bD, oi, oj, ok, ol, ae, om, on, oo, op, gx, oq, or, gy, gz int32
	var gA, gB, cA, cB, bE, os, ot, ou, ov, V, ow, cC, ox, oy, gC, oz int32
	var oA, af, oB, gD, oC, gE, oD, oE, dC, gF, gG, oF, oG, oH, oI, oJ int32
	var gH, oK, oL, gI, gJ, gK, gL, gM, cD, bF, oM, oN, oO, oP, ag, oQ int32
	var oR, oS, oT, gN, oU, oV, gO, gP, gQ, gR, gS, cE, bG, oW, oX, oY int32
	var oZ, ah, o0, o1, o2, o3, gT, o4, o5, gU, gV, gW, gX, gY, cF, bH int32
	var o6, o7, o8, o9, ai, pa, pb, pc, pd, gZ, pe, pf, g0, g1, g2, g3 int32
	var g4, cG, bI, pg, ph, pi, pj, aj, pk, pl, pm, pn, g5, po, pp, g6 int32
	var g7, g8, g9, dD, ha, pq, pr, ak, ps, hb, pt, hc, pu, pv, aP, hd int32
	var he, hf, pw, px, hg, hh, hi, dE, hj, hk, hl, hm, cH, hn, py, al int32
	var pz, pA, pB, pC, ho, pD, pE, hp, hq, hr, hs, ht, cI, bJ, pF, pG int32
	var pH, pI, am, pJ, pK, pL, pM, hu, pN, pO, hv, hw, hx, hy, hz, cJ int32
	var bK, pP, pQ, pR, pS, an, pT, pU, pV, pW, hA, pX, pY, hB, hC, hD int32
	var hE, hF, cK, hG, pZ, ao, p0, p1, p2, p3, hH, p4, p5, hI, hJ, hK int32
	var hL, hM, cL, bL, p6, p7, p8, p9, ap, qa, qb, qc, qd, hN, qe, qf int32
	var hO, hP, hQ, hR, hS, cM, bM, qg, qh, qi, qj, aq, qk, ql, qm, qn int32
	var hT, qo, qp, hU, hV, hW, hX, hY, hZ, dF, bN, qq, qr, qs, qt, ar int32
	var qu, qv, qw, qx, h0, qy, qz, h1, h2, h3, h4, h5, cN, bO, qA, qB int32
	var qC, qD, as, qE, qF, qG, qH, h6, qI, qJ, h7, h8, h9, ia, ib, cO int32
	var bP, qK, qL, qM, qN, at, qO, qP, qQ, qR, ic, qS, qT, id, ie, ig int32
	var ih, ii, cP, bQ, qU, qV, qW, qX, au, qY, qZ, q0, q1, ij, q2, q3 int32
	var ik, il, im, in, io, cQ, bR, q4, q5, q6, q7, av, q8, q9, ra, rb int32
	var ip, rc, rd, iq, ir, is, it, iu, dG, bS, re, rf, rg, rh, aw, ri int32
	var rj, rk, rl, iv, rm, rn, iw, ix, iy, iz, iA, cR, bT, ro, rp, rq int32
	var rr, ax, rs, rt, ru, rv, iB, rw, rx, iC, iD, iE, iF, iG, cS, bU int32
	var ry, rz, rA, rB, ay, rC, rD, rE, rF, iH, rG, rH, iI, iJ, iK, iL int32
	var rI, rJ, az, rK, iM, iN, iO, iP, rL, rM, rN, iQ, iR, iS, iT, iU int32
	var iV, iW, iX, rO, rP, aA, rQ, iY, rR, iZ, rS, rT, aQ, cT, i0, i1 int32
	var i2, i3, H, i4, i5, i6, i7, r, i8, i9, J, dH, cU, ja, jb, rU int32
	var o, jc, rV, rW, jd, je, dI, bV, rX, rY, rZ, r0, aB, r1, r2, r3 int32
	var r4, jf, r5, r6, jg, jh, ji, jj, dJ, bW, r7, r8, r9, sa, aC, sb int32
	var sc, sd, se, jk, sf, sg, jl, jm, jn, jo, dK, bX, sh, si, sj, sk int32
	var aD, sl, sm, sn, so, jp, sp, sq, jq, jr, js, jt, dL, bY, sr, ss int32
	var st, su, aE, sv, sw, sx, sy, ju, sz, sA, jv, jw, jx, jy, dM, bZ int32
	var sB, sC, sD, sE, aF, sF, sG, sH, sI, jz, sJ, sK, jA, jB, jC, jD int32
	var dN, b0, sL, sM, sN, sO, aG, sP, sQ, sR, sS, jE, sT, sU, jF, jG int32
	var jH, jI, sV, sW, aR, dO, sX, jJ, jK, sY, sZ, s0, jL, jM, jN, jO int32
	var jP, jQ, jR, jS, s1, s2, aH, s3, s4, aI, s5, jT, s6, jU, s7, s8 int32
	var aS, jV, jW, jX, I, jY, jZ, j0, j1, j2, j3, cV, K, cW, j4, j5 int32
	var j6, W, j7, j8, s9, T, j9, ka, ta, tb, kb, kc, dP, b1, tc, td int32
	var te, tf, aJ, tg, th, ti, tj, kd, tk, tl, ke, kf, kg, kh, tm, tn int32
	var aT, ki, to, kj, kk, tp, tq, tr, kl, km, kn, ko, kp, kq, kr, ks int32
	var bl, kt, ku, ts, tt, tu, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE int32
	var kF, kG, kH, kI, kJ, kK, kL, kM, aU, aV, aW, aX, aY, kN, kO, kP int32
	var kQ, kR, kS, dQ, dR, cX, f, g, h, i, j, k, L, N, O, P int32
	var Q, R, S, s, t, q, u, v, w, x, y, kT, kU, z, A, B int32
	var C, D, E, F, kV, kW, b2, b3, b4, b5, b6, b7, aZ, a0, a1, a2 int32
	var a3, a4, kX, kY, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, kZ, k0 int32
	var a5, a6, a7, a8, k1, k2, k3, k4, cY, k5, k6, k7, tv, tw, tx, dS int32
	var dT, k8, k9, la, lb, lc, l, n, ty, ld, tz, tA, dU, le, cZ, tB int32
	var lf, lg, tC, tD, tE, tF, tG, tH, lh, dV int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lr, nm, nn, ny, nI, nS, n2, oc, om, ow, oQ, o0, pa, pk, pz, pJ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pT, p0, qa, qk, qu, qE, qO, qY, q8, ri, rs, rC, rK, r1, sb, sl
	_, _, _, _, _, _ = sv, sF, sP, sX, tg, to
	li = m.G0
	p = li - 256
	m.G0 = p
	lj = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[16])))
	if dW == 0 {
		goto aZ
	}
	if dW != l0 {
		goto a0
	}
	dV = 0
r:
	m.G0 = p + 256
	return dV
aZ:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dX {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dX + 1
a1:
	dY = m.G1
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[16]))) = l0
	ci = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[17]))) = ci
	c0 = 0
	if ci != 0 {
		goto a2
	}
	l = c0
	n = 1
b:
	ty = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[16])))
	if ld == 0 {
		goto a3
	}
	tz = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[17])))
	if l^1|base.B2i32(tA == 0) != 0 {
		cZ = ld
		goto a4
	}
	dU = m.G1
	Fn2586(m, dU+19363, n, dU+1061)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[16])))
	if le == 0 {
		goto g
	}
	cZ = le
a4:
	tB = m.G1
	*(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[16]))) = 0
	lf = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lf {
		goto g
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lg
	if lg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
g:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[16])))
	if tH != 0 {
		goto a5
	}
	lh = -1
a6:
	dV = lh
	goto r
a0:
	lk = m.G1
	ll = m.G6
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	m.Env.PyErr_SetString(m, lm, lk+94045)
	a = m.M
	dV = -1
	goto r
a2:
	dZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dZ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dZ + 1
a7:
	d0 = m.G1
	d1 = m.Env.PyImport_AddModuleRef(m, d0+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[18]))) = d1
	if d1 == 0 {
		l = c0
		n = 1
		goto b
	}
	d2 = m.G1
	d3 = m.Env.PyImport_AddModuleRef(m, d2+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[19]))) = d3
	if d3 == 0 {
		l = c0
		n = 1
		goto b
	}
	d4 = 0
	c1 = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[16])))
	lo = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[18])))
	lp = m.Env.PyObject_SetAttrString(m, ln, c1+83040, lo)
	a = m.M
	if !(d4 <= lp) {
		l = d4
		n = 1
		goto b
	}
	lq = m.G7
	c2 = *(*int32)(unsafe.Add(a, uint32(lq)))
	if c2&-65536 == 51314688 {
		goto a8
	}
	d5 = 16
	*(*int32)(unsafe.Add(a, uint32(p+32))) = int32(uint32(c2) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p+36))) = int32(uint32(c2)>>(uint(d5)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 64424509443
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = c3 + 19368
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = c3 + 50801
	d6 = p + 48
	lr = m.Env.PyOS_snprintf(m, d6, int32(200), c3+74492, p+d5)
	a = m.M
	d7 = 1
	c4 = 0
	ls = m.Env.PyErr_WarnEx(m, c4, d6, d7)
	a = m.M
	if ls < c4 {
		l = c4
		n = d7
		goto b
	}
a8:
	d8 = 0
	lt = m.G1
	d9 = m.Env.PyTuple_New(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[20]))) = d9
	if d9 == 0 {
		l = d8
		n = 1
		goto b
	}
	ea = 0
	eb = m.G1
	ec = m.Env.PyBytes_FromStringAndSize(m, eb+98896, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[21]))) = ec
	if ec == 0 {
		l = ea
		n = 1
		goto b
	}
	ed = 0
	ee = m.G1
	ef = m.Env.PyUnicode_FromStringAndSize(m, ee+98896, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[22]))) = ef
	if ef == 0 {
		l = ed
		n = 1
		goto b
	}
	c5 = 0
	U = m.Env.PyBytes_FromStringAndSize(m, c5, int32(4208))
	a = m.M
	if U == c5 {
		l = c5
		n = 1
		goto b
	}
	bm = U + 16
	eg = 0
	eh = eg
	c6 = eg
a9:
	lu = m.G1
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(lu+294368+c6))))
	a9 = eh
	cj = lv | 65280
	aK = c6 + 1
ba:
	if cj&1 == 0 {
		goto bb
	}
	lw = m.G1
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(lw+294368+aK))))
	*(*uint8)(unsafe.Add(a, uint32(bm+a9))) = uint8(lx)
	ei = 1
	cl = a9 + ei
	cm = aK + ei
bc:
	if 4208 <= uint32(cl) {
		goto bd
	}
	if cj&512 == 0 {
		eh = cl
		c6 = cm
		goto a9
	}
	a9 = cl
	cj = int32(uint32(cj) >> 1)
	aK = cm
	goto ba
bd:
	if cm != 2441 {
		goto be
	}
	db = 0
	dc = db
	cn = db
	dd = db
bf:
	lB = m.G1
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(lB+293408+cn))))
	em = lC & 63
	en = 0
	co = m.Env.PyUnicode_DecodeUTF8(m, bm+dc, em, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = co
	if co == en {
		cp = co
		goto s
	}
	if uint32(dd) < 26 {
		cp = co
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, p+48)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(p)+48))
	cp = lD
s:
	if cp != 0 {
		goto bg
	}
	eo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eo {
		goto t
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ep
	if ep != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	lc = 1
bh:
	l = 0
	n = lc
	goto b
bb:
	ej = aK + 2
	ly = m.G1
	ek = ly + 294368 + aK
	el = int32(*(*int8)(unsafe.Add(a, uint32(ek))))
	c7 = el & 255
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ek+1))))
	if el <= -1 {
		goto bi
	}
	c8 = ej
	ck = bn
	c9 = c7
u:
	da = ck + 3
	if da == 0 {
		goto bj
	}
	base.MemoryCopy(m, bm+a9, bm+(a9-(c9+ck))+-3, da)
bj:
	cl = da + a9
	cm = c8
	goto bc
bi:
	if !(base.I32_extend8_s(bn) < 0) {
		c8 = ej
		ck = bn & 31
		c9 = bn<<2&384 + c7
		goto u
	}
	lz = m.G1
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(lz+294368+aK+2))))
	c8 = aK + 3
	ck = lA
	c9 = bn<<7&16256 + c7
	goto u
v:
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	l = la
	n = lb
	goto b
be:
	tv = m.G1
	tw = m.G6
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	m.Env.PyErr_SetString(m, tx, tv+73750)
	a = m.M
	dS = 1
	dT = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < k8 {
		l = dT
		n = dS
		goto b
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = k9
	if k9 != 0 {
		l = dT
		n = dS
		goto b
	}
	la = dT
	lb = dS
	goto v
bk:
	de = eq
	cq = -124
bl:
	es = m.G1
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(es+294240+cq+124))))
	et = lF & 511
	eu = m.Env.PyBytes_FromStringAndSize(m, bm+de, et)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es+794388+cq+1220))) = eu
	if eu != 0 {
		goto bm
	}
	df = 1
	dg = 0
	ev = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ev {
		l = dg
		n = df
		goto b
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ew
	if ew == 0 {
		la = dg
		lb = df
		goto v
	}
	l = dg
	n = df
	goto b
bg:
	lE = m.G1
	*(*int32)(unsafe.Add(a, uint32(lE+794388+cn+272))) = cp
	eq = dc + em
	er = dd + 1
	if er != 206 {
		dc = eq
		cn = cn + 4
		dd = er
		goto bf
	}
	goto bk
bn:
	ey = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ey {
		goto w
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ez
	if ez != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	dh = 272
bo:
	eA = 1
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG+794388+dh)))
	lI = m.Env.PyObject_Hash(m, lH)
	a = m.M
	if lI == -1 {
		lc = eA
		goto bh
	}
	eB = dh + 4
	if eB != 1220 {
		dh = eB
		goto bo
	}
	bo = 0
	lJ = m.G1
	eC = m.Env.PyLong_FromLong(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[23]))) = eC
	if eC == bo {
		l = bo
		n = eA
		goto b
	}
	di = 1
	lK = m.G1
	eD = m.Env.PyLong_FromLong(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[24]))) = eD
	if eD == 0 {
		l = bo
		n = di
		goto b
	}
	lL = m.G1
	eE = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[25]))) = eE
	if eE == 0 {
		l = bo
		n = di
		goto b
	}
	lM = m.Env.PyErr_Occurred(m)
	a = m.M
	if lM != 0 {
		goto c
	}
	lN = m.G8
	*(*int32)(unsafe.Add(a, uint32(p))) = lN
	eF = 1
	bp = m.Env.PyTuple_Pack(m, eF, p)
	a = m.M
	if bp == 0 {
		goto bp
	}
	eG = m.G1
	eH = Fn2566(m, 0, eG+653360, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[26]))) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eI {
		eK = eH
		goto bq
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eJ
	if eJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
br:
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[26])))
	eK = lP
bq:
	if eK != 0 {
		goto x
	}
bp:
	lQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lQ == 0 {
		goto x
	}
	l = eF
	n = 1
	goto b
bm:
	ex = cq + 4
	if ex != 0 {
		de = de + et
		cq = ex
		goto bl
	}
	goto bn
c:
	k7 = 1
	l = k7
	n = k7
	goto b
x:
	lR = m.Env.PyErr_Occurred(m)
	a = m.M
	if lR != 0 {
		goto c
	}
	dj = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[26])))
	eL = 0
	eM = Fn2566(m, lS, dj+653448, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[27]))) = eM
	if eM == eL {
		goto bs
	}
	eN = m.G1
	eO = 0
	eP = Fn2566(m, eO, eN+653468, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[28]))) = eP
	if eP != 0 {
		goto bt
	}
bs:
	lT = m.Env.PyErr_Occurred(m)
	a = m.M
	if lT != 0 {
		goto c
	}
bt:
	lU = m.Env.PyErr_Occurred(m)
	a = m.M
	if lU != 0 {
		goto c
	}
	eQ = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if eQ == 0 {
		goto j
	}
	lV = m.G1
	bq = m.Env.PyUnicode_FromStringAndSize(m, lV+89535, int32(9))
	a = m.M
	if bq == 0 {
		goto j
	}
	br = m.Env.PyObject_GetItem(m, eQ, bq)
	a = m.M
	eR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eR {
		goto y
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = eS
	if eS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
y:
	if br == 0 {
		goto j
	}
	eT = m.Env.PyObject_IsTrue(m, br)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eU {
		goto z
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eV
	if eV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
z:
	if eT == -1 {
		goto j
	}
	lW = m.G1
	*(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[29]))) = eT
bu:
	dk = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[26])))
	eX = Fn2566(m, lZ, dk+654032, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[30]))) = eX
	if eX != 0 {
		goto bv
	}
	l1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l1 != 0 {
		goto c
	}
bv:
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[31])))
	if l3 == 0 {
		goto bw
	}
	dl = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[16])))
	l5 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[32])))
	l6 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[33])))
	l7 = m.Env.PyObject_SetAttr(m, l4, l5, l6)
	a = m.M
	if l7 < 0 {
		goto c
	}
bw:
	dm = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if dm == 0 {
		goto c
	}
	l8 = m.G1
	l9 = m.Env.PyDict_GetItemString(m, dm, l8+19368)
	a = m.M
	if l9 != 0 {
		goto bx
	}
	eY = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[16])))
	mb = m.Env.PyDict_SetItemString(m, dm, eY+19368, ma)
	a = m.M
	if mb < 0 {
		goto c
	}
bx:
	mc = Fn2567(m)
	a = m.M
	if mc < 0 {
		goto c
	}
	md = Fn2568(m)
	a = m.M
	if md < 0 {
		goto c
	}
	me = Fn2569(m)
	a = m.M
	if me < 0 {
		goto c
	}
	mf = Fn2570(m)
	a = m.M
	if mf < 0 {
		goto c
	}
	mg = Fn2571(m)
	a = m.M
	if mg < 0 {
		goto c
	}
	mh = Fn2572(m)
	a = m.M
	if mh < 0 {
		goto c
	}
	mi = Fn2573(m)
	a = m.M
	if mi < 0 {
		goto c
	}
	mj = Fn2574(m)
	a = m.M
	if mj < 0 {
		goto c
	}
	ba = 0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[34])))
	bb = Fn2575(m, ml, ba, ba, ba, ba)
	a = m.M
	if bb == ba {
		goto c
	}
	eZ = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[17])))
	mn = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[34])))
	mo = m.Env.PyDict_SetItem(m, mm, mn, bb)
	a = m.M
	if 0 <= mo {
		goto by
	}
	dn = 0
	f = dn
	g = 1
	h = bb
	i = ba
	j = dn
	k = dn
a:
	L = f
	N = g
	O = h
	P = i
	Q = j
	R = k
	S = 0
f:
	s = L
	t = N
	q = O
	u = P
	v = 0
	w = Q
	x = R
	y = S
d:
	kT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kT {
		goto A
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kU
	if kU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
A:
	if u == 0 {
		b2 = s
		b3 = t
		b4 = v
		b5 = w
		b6 = x
		b7 = y
		goto l
	}
	z = s
	A = t
	B = u
	C = v
	D = w
	E = x
	F = y
e:
	kV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kV {
		b2 = z
		b3 = A
		b4 = C
		b5 = D
		b6 = E
		b7 = F
		goto l
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kW
	if kW != 0 {
		b2 = z
		b3 = A
		b4 = C
		b5 = D
		b6 = E
		b7 = F
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	b2 = z
	b3 = A
	b4 = C
	b5 = D
	b6 = E
	b7 = F
l:
	if b5 == 0 {
		b8 = b2
		b9 = b3
		ca = b4
		cb = b6
		cc = b7
		goto m
	}
	aZ = b2
	a0 = b3
	a1 = b4
	a2 = b5
	a3 = b6
	a4 = b7
k:
	kX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kX {
		b8 = aZ
		b9 = a0
		ca = a1
		cb = a3
		cc = a4
		goto m
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kY
	if kY != 0 {
		b8 = aZ
		b9 = a0
		ca = a1
		cb = a3
		cc = a4
		goto m
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	b8 = aZ
	b9 = a0
	ca = a1
	cb = a3
	cc = a4
m:
	if b8 == 0 {
		a5 = b9
		a6 = ca
		a7 = cb
		a8 = cc
		goto n
	}
	cd = b8
	ce = b9
	cf = ca
	cg = cb
	ch = cc
B:
	kZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kZ {
		a5 = ce
		a6 = cf
		a7 = cg
		a8 = ch
		goto n
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = k0
	if k0 != 0 {
		a5 = ce
		a6 = cf
		a7 = cg
		a8 = ch
		goto n
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	a5 = ce
	a6 = cf
	a7 = cg
	a8 = ch
n:
	if a7 == 0 {
		goto o
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < k1 {
		goto o
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = k2
	if k2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
o:
	if a8 == 0 {
		goto p
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < k3 {
		goto p
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = k4
	if k4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
p:
	cY = 1
	if a6 == 0 {
		l = cY
		n = a5
		goto b
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < k5 {
		l = cY
		n = a5
		goto b
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = k6
	if k6 != 0 {
		l = cY
		n = a5
		goto b
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	l = cY
	n = a5
	goto b
j:
	eW = 1
	lX = m.G1
	*(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[29]))) = eW
	lY = m.Env.PyErr_Occurred(m)
	a = m.M
	if lY == 0 {
		goto bu
	}
	l = eW
	n = 1
	goto b
by:
	e0 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e0 {
		goto C
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e1
	if e1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
C:
	bs = 1
	bt = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[35])))
	bc = Fn2575(m, mq, bt, bt, bt, bt)
	a = m.M
	if bc == 0 {
		l = bs
		n = 2
		goto b
	}
	e2 = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[17])))
	ms = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[35])))
	mt = m.Env.PyDict_SetItem(m, mr, ms, bc)
	a = m.M
	if !(0 <= mt) {
		do = 0
		f = do
		g = 2
		h = bc
		i = bt
		j = do
		k = do
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e3 {
		goto D
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e4
	if e4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
D:
	bu = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[36])))
	bd = Fn2575(m, mv, bu, bu, bu, bu)
	a = m.M
	if bd == 0 {
		l = bs
		n = 3
		goto b
	}
	e5 = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[17])))
	mx = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[36])))
	my = m.Env.PyDict_SetItem(m, mw, mx, bd)
	a = m.M
	if !(0 <= my) {
		dp = 0
		f = dp
		g = 3
		h = bd
		i = bu
		j = dp
		k = dp
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e6 {
		goto E
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e7
	if e7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
E:
	bv = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[37])))
	be = Fn2575(m, mA, bv, bv, bv, bv)
	a = m.M
	if be == 0 {
		l = bs
		n = 4
		goto b
	}
	e8 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[17])))
	mC = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[37])))
	mD = m.Env.PyDict_SetItem(m, mB, mC, be)
	a = m.M
	if !(0 <= mD) {
		dq = 0
		f = dq
		g = 4
		h = be
		i = bv
		j = dq
		k = dq
		goto a
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < e9 {
		goto F
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fa
	if fa != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
F:
	bw = 0
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[38])))
	bf = Fn2575(m, mF, bw, bw, bw, bw)
	a = m.M
	if bf == 0 {
		l = bs
		n = 5
		goto b
	}
	fb = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[17])))
	mH = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[38])))
	mI = m.Env.PyDict_SetItem(m, mG, mH, bf)
	a = m.M
	if !(0 <= mI) {
		dr = 0
		f = dr
		g = 5
		h = bf
		i = bw
		j = dr
		k = dr
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fc {
		goto G
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fd
	if fd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
G:
	bg = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[39])))
	bh = Fn2575(m, mK, bg, bg, bg, bg)
	a = m.M
	if bh == 0 {
		l = bs
		n = 6
		goto b
	}
	fe = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[17])))
	mM = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[39])))
	mN = m.Env.PyDict_SetItem(m, mL, mM, bh)
	a = m.M
	if !(0 <= mN) {
		ds = 0
		f = ds
		g = 6
		h = bh
		i = bg
		j = ds
		k = ds
		goto a
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ff {
		goto H
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fg
	if fg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
H:
	dt = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = mO
	du = 1
	mP = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[41])))
	mQ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[42])))
	aL = Fn2575(m, mP, p+48, du, mQ, du)
	a = m.M
	if aL == 0 {
		l = du
		n = 8
		goto b
	}
	fh = 8
	mR = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[40])))
	bi = Fn2576(m, aL, fi)
	a = m.M
	if bi == 0 {
		dv = 0
		f = dv
		g = fh
		h = aL
		i = bg
		j = dv
		k = dv
		goto a
	}
	fj = 0
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[17])))
	mU = m.Env.PyDict_SetItem(m, mT, fi, bi)
	a = m.M
	if !(fj <= mU) {
		fk = 0
		f = fk
		g = fh
		h = aL
		i = bi
		j = fj
		k = fk
		goto a
	}
	fl = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fl {
		goto I
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fm
	if fm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
I:
	fn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fn {
		goto J
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fo
	if fo != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
J:
	dw = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = mV
	dx = 1
	mW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[41])))
	mX = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[42])))
	aM = Fn2575(m, mW, p+48, dx, mX, dx)
	a = m.M
	if aM == 0 {
		l = dx
		n = 9
		goto b
	}
	fp = 9
	mY = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[43])))
	bj = Fn2576(m, aM, fq)
	a = m.M
	if bj == 0 {
		dQ = fp
		dR = aM
		goto q
	}
	fr = 0
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[17])))
	m1 = m.Env.PyDict_SetItem(m, m0, fq, bj)
	a = m.M
	if m1 < fr {
		kO = fp
		kP = aM
		kQ = bj
		kR = fr
		goto K
	}
	fs = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fs {
		goto L
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ft
	if ft != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
L:
	fu = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fu {
		goto M
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fv
	if fv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
M:
	dy = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = m2
	cr = 1
	m3 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[45])))
	m4 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[46])))
	aN = Fn2575(m, m3, p+48, cr, m4, cr)
	a = m.M
	if aN != 0 {
		goto bz
	}
	l = cr
	n = 10
	goto b
q:
	cX = 0
	f = cX
	g = dQ
	h = dR
	i = cX
	j = cX
	k = cX
	goto a
K:
	kS = 0
	f = kS
	g = kO
	h = kP
	i = kQ
	j = kR
	k = kS
	goto a
bz:
	fw = 10
	m5 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[44])))
	bk = Fn2576(m, aN, fx)
	a = m.M
	if bk == 0 {
		dQ = fw
		dR = aN
		goto q
	}
	fy = 0
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[17])))
	m8 = m.Env.PyDict_SetItem(m, m7, fx, bk)
	a = m.M
	if m8 < fy {
		kO = fw
		kP = aN
		kQ = bk
		kR = fy
		goto K
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fz {
		goto N
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fA
	if fA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
N:
	fB = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fB {
		goto O
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fC
	if fC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
O:
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[43])))
	Y = Fn2577(m, na)
	a = m.M
	if Y == 0 {
		l = cr
		n = 13
		goto b
	}
	nb = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[47])))
	nc = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(nc)+72))
	if fE == 0 {
		goto bA
	}
	nd = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, Y, fD)
	a = m.M
	aO = nd
bB:
	if aO != 0 {
		goto bC
	}
	dQ = 13
	dR = Y
	goto q
bA:
	ne = m.Env.PyObject_GetAttr(m, Y, fD)
	a = m.M
	aO = ne
	goto bB
bC:
	fF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fF {
		goto P
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fG
	if fG != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aO
	G = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if G != 0 {
		goto bD
	}
	dz = 0
	aU = dz
	aV = 13
	aW = aO
	aX = dz
	aY = dz
h:
	kN = 0
	z = aU
	A = aV
	B = aW
	C = kN
	D = aX
	E = aY
	F = kN
	goto e
bD:
	fH = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fH {
		goto Q
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fI
	if fI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Q:
	fJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fJ {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fJ + 1
bE:
	cs = 13
	c = Fn2578(m, G)
	a = m.M
	if c == 0 {
		dA = 0
		f = dA
		g = cs
		h = G
		i = G
		j = dA
		k = dA
		goto a
	}
	fK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fK {
		goto R
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fL
	if fL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
R:
	fM = 0
	d = Fn2579(m, c)
	a = m.M
	if d == 0 {
		fN = 0
		f = fN
		g = cs
		h = G
		i = fN
		j = c
		k = fM
		goto a
	}
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[48])))
	nf = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[49])))
	b = Fn2580(m, d, c, fP, fP, nf)
	a = m.M
	if b == 0 {
		f = 0
		g = cs
		h = G
		i = d
		j = c
		k = fM
		goto a
	}
	if c == G {
		goto bF
	}
	fQ = 0
	ng = m.G1
	nh = m.Env.PyDict_SetItemString(m, b, ng+83216, G)
	a = m.M
	if nh < fQ {
		f = b
		g = cs
		h = G
		i = d
		j = c
		k = fQ
		goto a
	}
bF:
	fR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fR {
		goto S
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fS
	if fS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	fT = 0
	e = m.Env.PyList_New(m, fT)
	a = m.M
	if e == 0 {
		aU = b
		aV = 13
		aW = d
		aX = c
		aY = fT
		goto h
	}
	fU = 15
	ct = 0
	bx = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[50])))
	nj = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[49])))
	nk = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[17])))
	nl = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[51])))
	X = Fn2581(m, bx+652832, ct, ni, ct, nj, nk, nl)
	a = m.M
	if X == ct {
		f = b
		g = fU
		h = e
		i = d
		j = c
		k = ct
		goto a
	}
	nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nn = m.Env.PyList_Append(m, e, X)
	a = m.M
	no = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = dB
	fV = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fV {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fV + 1
bG:
	np = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nq = m.G9
	nr = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[53])))
	if np != nq {
		goto bH
	}
	ns = m.Env.PyDict_SetItem(m, b, fW, X)
	a = m.M
	fX = ns
bI:
	fY = 0
	if fY <= fX {
		goto bJ
	}
	L = b
	N = fU
	O = e
	P = d
	Q = c
	R = X
	S = fY
	goto f
bH:
	nt = m.Env.PyObject_SetItem(m, b, fW, X)
	a = m.M
	fX = nt
	goto bI
bJ:
	fZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fZ {
		goto T
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = f0
	if f0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
T:
	f1 = 58
	cu = 0
	by = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[54])))
	nv = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[49])))
	nw = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[17])))
	nx = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[55])))
	Z = Fn2581(m, by+652848, cu, nu, cu, nv, nw, nx)
	a = m.M
	if Z == cu {
		f = b
		g = f1
		h = e
		i = d
		j = c
		k = cu
		goto a
	}
	ny = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nA = m.G9
	nB = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[56])))
	if nz != nA {
		goto bK
	}
	nC = m.Env.PyDict_SetItem(m, b, f2, Z)
	a = m.M
	f3 = nC
bL:
	f4 = 0
	if f4 <= f3 {
		goto bM
	}
	L = b
	N = f1
	O = e
	P = d
	Q = c
	R = Z
	S = f4
	goto f
bK:
	nD = m.Env.PyObject_SetItem(m, b, f2, Z)
	a = m.M
	f3 = nD
	goto bL
bM:
	f5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f5 {
		goto U
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = f6
	if f6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
U:
	f7 = 87
	cv = 0
	bz = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[57])))
	nF = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[49])))
	nG = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[17])))
	nH = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[58])))
	aa = Fn2581(m, bz+652864, cv, nE, cv, nF, nG, nH)
	a = m.M
	if aa == cv {
		f = b
		g = f7
		h = e
		i = d
		j = c
		k = cv
		goto a
	}
	nI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nK = m.G9
	nL = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[59])))
	if nJ != nK {
		goto bN
	}
	nM = m.Env.PyDict_SetItem(m, b, f8, aa)
	a = m.M
	f9 = nM
bO:
	ga = 0
	if ga <= f9 {
		goto bP
	}
	L = b
	N = f7
	O = e
	P = d
	Q = c
	R = aa
	S = ga
	goto f
bN:
	nN = m.Env.PyObject_SetItem(m, b, f8, aa)
	a = m.M
	f9 = nN
	goto bO
bP:
	gb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gb {
		goto V
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gc
	if gc != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
V:
	gd = 90
	cw = 0
	bA = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[60])))
	nP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[49])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[17])))
	nR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[61])))
	ab = Fn2581(m, bA+652880, cw, nO, cw, nP, nQ, nR)
	a = m.M
	if ab == cw {
		f = b
		g = gd
		h = e
		i = d
		j = c
		k = cw
		goto a
	}
	nS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	nT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nU = m.G9
	nV = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[62])))
	if nT != nU {
		goto bQ
	}
	nW = m.Env.PyDict_SetItem(m, b, ge, ab)
	a = m.M
	gf = nW
bR:
	gg = 0
	if gg <= gf {
		goto bS
	}
	L = b
	N = gd
	O = e
	P = d
	Q = c
	R = ab
	S = gg
	goto f
bQ:
	nX = m.Env.PyObject_SetItem(m, b, ge, ab)
	a = m.M
	gf = nX
	goto bR
bS:
	gh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gh {
		goto W
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gi
	if gi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
W:
	gj = 93
	cx = 0
	bB = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[63])))
	nZ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[49])))
	n0 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[17])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[64])))
	ac = Fn2581(m, bB+652896, cx, nY, cx, nZ, n0, n1)
	a = m.M
	if ac == cx {
		f = b
		g = gj
		h = e
		i = d
		j = c
		k = cx
		goto a
	}
	n2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n4 = m.G9
	n5 = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[65])))
	if n3 != n4 {
		goto bT
	}
	n6 = m.Env.PyDict_SetItem(m, b, gk, ac)
	a = m.M
	gl = n6
bU:
	gm = 0
	if gm <= gl {
		goto bV
	}
	L = b
	N = gj
	O = e
	P = d
	Q = c
	R = ac
	S = gm
	goto f
bT:
	n7 = m.Env.PyObject_SetItem(m, b, gk, ac)
	a = m.M
	gl = n7
	goto bU
bV:
	gn = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gn {
		goto X
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gp
	if gp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
X:
	gq = 96
	cy = 0
	bC = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[66])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[49])))
	oa = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[17])))
	ob = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[67])))
	ad = Fn2581(m, bC+652912, cy, n8, cy, n9, oa, ob)
	a = m.M
	if ad == cy {
		f = b
		g = gq
		h = e
		i = d
		j = c
		k = cy
		goto a
	}
	oc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	od = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oe = m.G9
	of = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[68])))
	if od != oe {
		goto bW
	}
	og = m.Env.PyDict_SetItem(m, b, gr, ad)
	a = m.M
	gs = og
bX:
	gt = 0
	if gt <= gs {
		goto bY
	}
	L = b
	N = gq
	O = e
	P = d
	Q = c
	R = ad
	S = gt
	goto f
bW:
	oh = m.Env.PyObject_SetItem(m, b, gr, ad)
	a = m.M
	gs = oh
	goto bX
bY:
	gu = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gu {
		goto Y
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gv
	if gv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
Y:
	gw = 99
	cz = 0
	bD = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[69])))
	oj = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[49])))
	ok = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[17])))
	ol = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[70])))
	ae = Fn2581(m, bD+652928, cz, oi, cz, oj, ok, ol)
	a = m.M
	if ae == cz {
		f = b
		g = gw
		h = e
		i = d
		j = c
		k = cz
		goto a
	}
	om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oo = m.G9
	op = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[71])))
	if on != oo {
		goto bZ
	}
	oq = m.Env.PyDict_SetItem(m, b, gx, ae)
	a = m.M
	gy = oq
b0:
	gz = 0
	if gz <= gy {
		goto b1
	}
	L = b
	N = gw
	O = e
	P = d
	Q = c
	R = ae
	S = gz
	goto f
bZ:
	or = m.Env.PyObject_SetItem(m, b, gx, ae)
	a = m.M
	gy = or
	goto b0
b1:
	gA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gA {
		goto Z
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gB
	if gB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
Z:
	cA = 132
	cB = 0
	bE = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[72])))
	ot = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[49])))
	ou = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[17])))
	ov = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[73])))
	V = Fn2581(m, bE+652944, cB, os, cB, ot, ou, ov)
	a = m.M
	if V == cB {
		f = b
		g = cA
		h = e
		i = d
		j = c
		k = cB
		goto a
	}
	ow = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	cC = 0
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[74])))
	gC = m.Env.PyObject_CallObject(m, oy, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+56)) = gC
	if gC == cC {
		goto aa
	}
	oz = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[36])))
	af = Fn2577(m, oA)
	a = m.M
	if af == 0 {
		goto aa
	}
	oB = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[75])))
	oC = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if gE == 0 {
		goto b2
	}
	oD = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, af, gD)
	a = m.M
	dC = oD
b3:
	if dC != 0 {
		goto b4
	}
	s = b
	t = cA
	q = e
	u = d
	v = cC
	w = c
	x = V
	y = af
	goto d
aa:
	s = b
	t = cA
	q = e
	u = d
	v = cC
	w = c
	x = V
	y = 0
	goto d
b2:
	oE = m.Env.PyObject_GetAttr(m, af, gD)
	a = m.M
	dC = oE
	goto b3
b4:
	gF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gF {
		goto ab
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gG
	if gG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ab:
	oF = *(*int32)(unsafe.Add(a, uint32(V)+56))
	*(*int32)(unsafe.Add(a, uint32(oF)+8)) = dC
	oG = m.G2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = oG + 1409
	oH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oI = m.G9
	oJ = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[76])))
	if oH != oI {
		goto b5
	}
	oK = m.Env.PyDict_SetItem(m, b, gH, V)
	a = m.M
	gI = oK
b6:
	gJ = 0
	if gJ <= gI {
		goto b7
	}
	L = b
	N = cA
	O = e
	P = d
	Q = c
	R = V
	S = gJ
	goto f
b5:
	oL = m.Env.PyObject_SetItem(m, b, gH, V)
	a = m.M
	gI = oL
	goto b6
b7:
	gK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gK {
		goto ac
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gL
	if gL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ac:
	gM = 137
	cD = 0
	bF = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[77])))
	oN = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[49])))
	oO = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[17])))
	oP = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[78])))
	ag = Fn2581(m, bF+652960, cD, oM, cD, oN, oO, oP)
	a = m.M
	if ag == cD {
		f = b
		g = gM
		h = e
		i = d
		j = c
		k = cD
		goto a
	}
	oQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	oR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oS = m.G9
	oT = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[79])))
	if oR != oS {
		goto b8
	}
	oU = m.Env.PyDict_SetItem(m, b, gN, ag)
	a = m.M
	gO = oU
b9:
	gP = 0
	if gP <= gO {
		goto ca
	}
	L = b
	N = gM
	O = e
	P = d
	Q = c
	R = ag
	S = gP
	goto f
b8:
	oV = m.Env.PyObject_SetItem(m, b, gN, ag)
	a = m.M
	gO = oV
	goto b9
ca:
	gQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gQ {
		goto ad
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gR
	if gR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ad:
	gS = 140
	cE = 0
	bG = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[80])))
	oX = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[49])))
	oY = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[17])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[81])))
	ah = Fn2581(m, bG+652976, cE, oW, cE, oX, oY, oZ)
	a = m.M
	if ah == cE {
		f = b
		g = gS
		h = e
		i = d
		j = c
		k = cE
		goto a
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o2 = m.G9
	o3 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[82])))
	if o1 != o2 {
		goto cb
	}
	o4 = m.Env.PyDict_SetItem(m, b, gT, ah)
	a = m.M
	gU = o4
cc:
	gV = 0
	if gV <= gU {
		goto cd
	}
	L = b
	N = gS
	O = e
	P = d
	Q = c
	R = ah
	S = gV
	goto f
cb:
	o5 = m.Env.PyObject_SetItem(m, b, gT, ah)
	a = m.M
	gU = o5
	goto cc
cd:
	gW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gW {
		goto ae
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gX
	if gX != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ae:
	gY = 143
	cF = 0
	bH = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[83])))
	o7 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[49])))
	o8 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[17])))
	o9 = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[84])))
	ai = Fn2581(m, bH+652992, cF, o6, cF, o7, o8, o9)
	a = m.M
	if ai == cF {
		f = b
		g = gY
		h = e
		i = d
		j = c
		k = cF
		goto a
	}
	pa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	pb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pc = m.G9
	pd = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[85])))
	if pb != pc {
		goto ce
	}
	pe = m.Env.PyDict_SetItem(m, b, gZ, ai)
	a = m.M
	g0 = pe
cf:
	g1 = 0
	if g1 <= g0 {
		goto cg
	}
	L = b
	N = gY
	O = e
	P = d
	Q = c
	R = ai
	S = g1
	goto f
ce:
	pf = m.Env.PyObject_SetItem(m, b, gZ, ai)
	a = m.M
	g0 = pf
	goto cf
cg:
	g2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < g2 {
		goto af
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = g3
	if g3 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
af:
	g4 = 149
	cG = 0
	bI = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[86])))
	ph = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[49])))
	pi = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[17])))
	pj = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[87])))
	aj = Fn2581(m, bI+653008, cG, pg, cG, ph, pi, pj)
	a = m.M
	if aj == cG {
		f = b
		g = g4
		h = e
		i = d
		j = c
		k = cG
		goto a
	}
	pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	pl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pm = m.G9
	pn = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[88])))
	if pl != pm {
		goto ch
	}
	po = m.Env.PyDict_SetItem(m, b, g5, aj)
	a = m.M
	g6 = po
ci:
	g7 = 0
	if g7 <= g6 {
		goto cj
	}
	L = b
	N = g4
	O = e
	P = d
	Q = c
	R = aj
	S = g7
	goto f
ch:
	pp = m.Env.PyObject_SetItem(m, b, g5, aj)
	a = m.M
	g6 = pp
	goto ci
cj:
	g8 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < g8 {
		goto ag
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = g9
	if g9 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	dD = 153
	ha = 0
	pq = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[39])))
	ak = Fn2577(m, pr)
	a = m.M
	if ak == 0 {
		L = b
		N = dD
		O = e
		P = d
		Q = c
		R = 0
		S = ha
		goto f
	}
	ps = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[89])))
	pt = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(pt)+72))
	if hc == 0 {
		goto ck
	}
	pu = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, ak, hb)
	a = m.M
	aP = pu
cl:
	if aP == 0 {
		L = b
		N = dD
		O = e
		P = d
		Q = c
		R = ak
		S = ha
		goto f
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hd {
		goto ah
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = he
	if he != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ah:
	hf = 0
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[90])))
	hg = Fn2583(m, aP, px)
	a = m.M
	if hf <= hg {
		goto cm
	}
	s = b
	t = dD
	q = e
	u = d
	v = aP
	w = c
	x = hf
	y = 0
	goto d
ck:
	pv = m.Env.PyObject_GetAttr(m, ak, hb)
	a = m.M
	aP = pv
	goto cl
cm:
	hh = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hh {
		goto ai
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hi
	if hi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ai:
	dE = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[17])))
	hk = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[49])))
	hl = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[91])))
	if hg == 0 {
		goto cn
	}
	hm = 154
	cH = 0
	hn = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[92])))
	al = Fn2581(m, hn+653024, cH, hl, cH, hk, hj, py)
	a = m.M
	if al == cH {
		f = b
		g = hm
		h = e
		i = d
		j = c
		k = cH
		goto a
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	pA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pB = m.G9
	pC = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[93])))
	if pA != pB {
		goto co
	}
	pD = m.Env.PyDict_SetItem(m, b, ho, al)
	a = m.M
	hp = pD
cp:
	hq = 0
	if hq <= hp {
		goto cq
	}
	s = b
	t = hm
	q = e
	u = d
	v = al
	w = c
	x = hq
	y = 0
	goto d
i:
	hZ = 182
	dF = 0
	bN = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[94])))
	qr = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[49])))
	qs = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[17])))
	qt = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[95])))
	ar = Fn2581(m, bN+653120, 8, qq, dF, qr, qs, qt)
	a = m.M
	if ar == dF {
		f = b
		g = hZ
		h = e
		i = d
		j = c
		k = dF
		goto a
	}
	qu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	qv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qw = m.G9
	qx = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[96])))
	if qv != qw {
		goto cr
	}
	qy = m.Env.PyDict_SetItem(m, b, h0, ar)
	a = m.M
	h1 = qy
cs:
	h2 = 0
	if h2 <= h1 {
		goto ct
	}
	s = b
	t = hZ
	q = e
	u = d
	v = ar
	w = c
	x = h2
	y = 0
	goto d
aj:
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
	goto i
cn:
	hF = 166
	cK = 0
	hG = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[97])))
	ao = Fn2581(m, hG+653072, cK, hl, cK, hk, hj, pZ)
	a = m.M
	if ao == cK {
		f = b
		g = hF
		h = e
		i = d
		j = c
		k = cK
		goto a
	}
	p0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p2 = m.G9
	p3 = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[93])))
	if p1 != p2 {
		goto cu
	}
	p4 = m.Env.PyDict_SetItem(m, b, hH, ao)
	a = m.M
	hI = p4
cv:
	hJ = 0
	if hJ <= hI {
		goto cw
	}
	s = b
	t = hF
	q = e
	u = d
	v = ao
	w = c
	x = hJ
	y = 0
	goto d
co:
	pE = m.Env.PyObject_SetItem(m, b, ho, al)
	a = m.M
	hp = pE
	goto cp
cq:
	hr = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hr {
		goto ak
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hs
	if hs != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ak:
	ht = 158
	cI = 0
	bJ = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[98])))
	pG = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[49])))
	pH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[17])))
	pI = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[99])))
	am = Fn2581(m, bJ+653040, cI, pF, cI, pG, pH, pI)
	a = m.M
	if am == cI {
		f = b
		g = ht
		h = e
		i = d
		j = c
		k = cI
		goto a
	}
	pJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	pK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pL = m.G9
	pM = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[100])))
	if pK != pL {
		goto cx
	}
	pN = m.Env.PyDict_SetItem(m, b, hu, am)
	a = m.M
	hv = pN
cy:
	hw = 0
	if hw <= hv {
		goto cz
	}
	s = b
	t = ht
	q = e
	u = d
	v = am
	w = c
	x = hw
	y = 0
	goto d
cx:
	pO = m.Env.PyObject_SetItem(m, b, hu, am)
	a = m.M
	hv = pO
	goto cy
cz:
	hx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hx {
		goto al
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hy
	if hy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
al:
	hz = 162
	cJ = 0
	bK = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[101])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[49])))
	pR = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[17])))
	pS = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[102])))
	an = Fn2581(m, bK+653056, cJ, pP, cJ, pQ, pR, pS)
	a = m.M
	if an == cJ {
		f = b
		g = hz
		h = e
		i = d
		j = c
		k = cJ
		goto a
	}
	pT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	pU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pV = m.G9
	pW = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[103])))
	if pU != pV {
		goto cA
	}
	pX = m.Env.PyDict_SetItem(m, b, hA, an)
	a = m.M
	hB = pX
cB:
	hC = 0
	if hC <= hB {
		goto cC
	}
	s = b
	t = hz
	q = e
	u = d
	v = an
	w = c
	x = hC
	y = 0
	goto d
cA:
	pY = m.Env.PyObject_SetItem(m, b, hA, an)
	a = m.M
	hB = pY
	goto cB
cC:
	hD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hD {
		goto i
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hE
	if hE == 0 {
		hY = an
		goto aj
	}
	goto i
cu:
	p5 = m.Env.PyObject_SetItem(m, b, hH, ao)
	a = m.M
	hI = p5
	goto cv
cw:
	hK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hK {
		goto am
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hL
	if hL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
am:
	hM = 176
	cL = 0
	bL = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[98])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[49])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[17])))
	p9 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[104])))
	ap = Fn2581(m, bL+653088, cL, p6, cL, p7, p8, p9)
	a = m.M
	if ap == cL {
		f = b
		g = hM
		h = e
		i = d
		j = c
		k = cL
		goto a
	}
	qa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	qb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qc = m.G9
	qd = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[100])))
	if qb != qc {
		goto cD
	}
	qe = m.Env.PyDict_SetItem(m, b, hN, ap)
	a = m.M
	hO = qe
cE:
	hP = 0
	if hP <= hO {
		goto cF
	}
	s = b
	t = hM
	q = e
	u = d
	v = ap
	w = c
	x = hP
	y = 0
	goto d
cD:
	qf = m.Env.PyObject_SetItem(m, b, hN, ap)
	a = m.M
	hO = qf
	goto cE
cF:
	hQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hQ {
		goto an
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hR
	if hR != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	hS = 179
	cM = 0
	bM = m.G1
	qg = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[101])))
	qh = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[49])))
	qi = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[17])))
	qj = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[105])))
	aq = Fn2581(m, bM+653104, cM, qg, cM, qh, qi, qj)
	a = m.M
	if aq == cM {
		f = b
		g = hS
		h = e
		i = d
		j = c
		k = cM
		goto a
	}
	qk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	ql = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qm = m.G9
	qn = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[103])))
	if ql != qm {
		goto cG
	}
	qo = m.Env.PyDict_SetItem(m, b, hT, aq)
	a = m.M
	hU = qo
cH:
	hV = 0
	if hV <= hU {
		goto cI
	}
	s = b
	t = hS
	q = e
	u = d
	v = aq
	w = c
	x = hV
	y = 0
	goto d
cG:
	qp = m.Env.PyObject_SetItem(m, b, hT, aq)
	a = m.M
	hU = qp
	goto cH
cI:
	hW = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hW {
		goto i
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hX
	if hX != 0 {
		goto i
	}
	hY = aq
	goto aj
cr:
	qz = m.Env.PyObject_SetItem(m, b, h0, ar)
	a = m.M
	h1 = qz
	goto cs
ct:
	h3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < h3 {
		goto ao
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h4
	if h4 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ao:
	h5 = 228
	cN = 0
	bO = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[106])))
	qB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[49])))
	qC = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[17])))
	qD = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[107])))
	as = Fn2581(m, bO+653136, cN, qA, cN, qB, qC, qD)
	a = m.M
	if as == cN {
		f = b
		g = h5
		h = e
		i = d
		j = c
		k = cN
		goto a
	}
	qE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	qF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qG = m.G9
	qH = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[108])))
	if qF != qG {
		goto cJ
	}
	qI = m.Env.PyDict_SetItem(m, b, h6, as)
	a = m.M
	h7 = qI
cK:
	h8 = 0
	if h8 <= h7 {
		goto cL
	}
	s = b
	t = h5
	q = e
	u = d
	v = as
	w = c
	x = h8
	y = 0
	goto d
cJ:
	qJ = m.Env.PyObject_SetItem(m, b, h6, as)
	a = m.M
	h7 = qJ
	goto cK
cL:
	h9 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < h9 {
		goto ap
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ia
	if ia != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ap:
	ib = 234
	cO = 0
	bP = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[109])))
	qL = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[49])))
	qM = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[17])))
	qN = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[110])))
	at = Fn2581(m, bP+653152, cO, qK, cO, qL, qM, qN)
	a = m.M
	if at == cO {
		f = b
		g = ib
		h = e
		i = d
		j = c
		k = cO
		goto a
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	qQ = m.G9
	qR = m.G1
	ic = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[111])))
	if qP != qQ {
		goto cM
	}
	qS = m.Env.PyDict_SetItem(m, b, ic, at)
	a = m.M
	id = qS
cN:
	ie = 0
	if ie <= id {
		goto cO
	}
	s = b
	t = ib
	q = e
	u = d
	v = at
	w = c
	x = ie
	y = 0
	goto d
cM:
	qT = m.Env.PyObject_SetItem(m, b, ic, at)
	a = m.M
	id = qT
	goto cN
cO:
	ig = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ig {
		goto aq
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ih
	if ih != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aq:
	ii = 238
	cP = 0
	bQ = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[112])))
	qV = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[49])))
	qW = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[17])))
	qX = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[113])))
	au = Fn2581(m, bQ+653168, cP, qU, cP, qV, qW, qX)
	a = m.M
	if au == cP {
		f = b
		g = ii
		h = e
		i = d
		j = c
		k = cP
		goto a
	}
	qY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q0 = m.G9
	q1 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[114])))
	if qZ != q0 {
		goto cP
	}
	q2 = m.Env.PyDict_SetItem(m, b, ij, au)
	a = m.M
	ik = q2
cQ:
	il = 0
	if il <= ik {
		goto cR
	}
	s = b
	t = ii
	q = e
	u = d
	v = au
	w = c
	x = il
	y = 0
	goto d
cP:
	q3 = m.Env.PyObject_SetItem(m, b, ij, au)
	a = m.M
	ik = q3
	goto cQ
cR:
	im = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < im {
		goto ar
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = in
	if in != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ar:
	io = 241
	cQ = 0
	bR = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[115])))
	q5 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[49])))
	q6 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[17])))
	q7 = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[116])))
	av = Fn2581(m, bR+653184, cQ, q4, cQ, q5, q6, q7)
	a = m.M
	if av == cQ {
		f = b
		g = io
		h = e
		i = d
		j = c
		k = cQ
		goto a
	}
	q8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ra = m.G9
	rb = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[117])))
	if q9 != ra {
		goto cS
	}
	rc = m.Env.PyDict_SetItem(m, b, ip, av)
	a = m.M
	iq = rc
cT:
	ir = 0
	if ir <= iq {
		goto cU
	}
	s = b
	t = io
	q = e
	u = d
	v = av
	w = c
	x = ir
	y = 0
	goto d
cS:
	rd = m.Env.PyObject_SetItem(m, b, ip, av)
	a = m.M
	iq = rd
	goto cT
cU:
	is = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < is {
		goto as
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = it
	if it != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	iu = 263
	dG = 0
	bS = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[118])))
	rf = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[49])))
	rg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[17])))
	rh = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[119])))
	aw = Fn2581(m, bS+653200, 8, re, dG, rf, rg, rh)
	a = m.M
	if aw == dG {
		f = b
		g = iu
		h = e
		i = d
		j = c
		k = dG
		goto a
	}
	ri = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	rj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rk = m.G9
	rl = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[120])))
	if rj != rk {
		goto cV
	}
	rm = m.Env.PyDict_SetItem(m, b, iv, aw)
	a = m.M
	iw = rm
cW:
	ix = 0
	if ix <= iw {
		goto cX
	}
	s = b
	t = iu
	q = e
	u = d
	v = aw
	w = c
	x = ix
	y = 0
	goto d
cV:
	rn = m.Env.PyObject_SetItem(m, b, iv, aw)
	a = m.M
	iw = rn
	goto cW
cX:
	iy = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iy {
		goto at
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iz
	if iz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
at:
	iA = 278
	cR = 0
	bT = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[121])))
	rp = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[49])))
	rq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[17])))
	rr = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[122])))
	ax = Fn2581(m, bT+653216, cR, ro, cR, rp, rq, rr)
	a = m.M
	if ax == cR {
		f = b
		g = iA
		h = e
		i = d
		j = c
		k = cR
		goto a
	}
	rs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	rt = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ru = m.G9
	rv = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[123])))
	if rt != ru {
		goto cY
	}
	rw = m.Env.PyDict_SetItem(m, b, iB, ax)
	a = m.M
	iC = rw
cZ:
	iD = 0
	if iD <= iC {
		goto c0
	}
	s = b
	t = iA
	q = e
	u = d
	v = ax
	w = c
	x = iD
	y = 0
	goto d
cY:
	rx = m.Env.PyObject_SetItem(m, b, iB, ax)
	a = m.M
	iC = rx
	goto cZ
c0:
	iE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iE {
		goto au
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iF
	if iF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
au:
	iG = 288
	cS = 0
	bU = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[124])))
	rz = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[49])))
	rA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[17])))
	rB = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[125])))
	ay = Fn2581(m, bU+653232, cS, ry, cS, rz, rA, rB)
	a = m.M
	if ay == cS {
		f = b
		g = iG
		h = e
		i = d
		j = c
		k = cS
		goto a
	}
	rC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	rD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	rE = m.G9
	rF = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[126])))
	if rD != rE {
		goto c1
	}
	rG = m.Env.PyDict_SetItem(m, b, iH, ay)
	a = m.M
	iI = rG
c2:
	iJ = 0
	if iJ <= iI {
		goto c3
	}
	s = b
	t = iG
	q = e
	u = d
	v = ay
	w = c
	x = iJ
	y = 0
	goto d
c1:
	rH = m.Env.PyObject_SetItem(m, b, iH, ay)
	a = m.M
	iI = rH
	goto c2
c3:
	iK = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iK {
		goto av
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iL
	if iL != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
av:
	rI = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[48])))
	az = Fn2584(m, d, rJ, c, b)
	a = m.M
	if az == 0 {
		f = b
		g = 13
		h = e
		i = d
		j = c
		k = 0
		goto a
	}
	rK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	Fn2585(m, e, az)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iM {
		goto aw
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iN
	if iN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	iO = 0
	iP = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[17])))
	rM = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[48])))
	rN = m.Env.PyDict_SetItem(m, rL, rM, az)
	a = m.M
	if !(iO <= rN) {
		z = b
		A = 13
		B = d
		C = az
		D = c
		E = iO
		F = 0
		goto e
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iQ {
		goto ax
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iR
	if iR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ax:
	iS = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iS {
		goto ay
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iT
	if iT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ay:
	iU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iU {
		goto az
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iV
	if iV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
az:
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		goto aA
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iX
	if iX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[40])))
	aA = Fn2577(m, rP)
	a = m.M
	if aA == 0 {
		l = 1
		n = 297
		goto b
	}
	rQ = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[127])))
	rR = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(rR)+72))
	if iZ == 0 {
		goto c4
	}
	rS = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, aA, iY)
	a = m.M
	aQ = rS
c5:
	if aQ != 0 {
		goto c6
	}
	cT = 0
	aZ = cT
	a0 = 297
	a1 = cT
	a2 = aA
	a3 = cT
	a4 = cT
	goto k
c4:
	rT = m.Env.PyObject_GetAttr(m, aA, iY)
	a = m.M
	aQ = rT
	goto c5
c6:
	i0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i0 {
		goto aB
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i1
	if i1 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aQ
	i2 = 297
	i3 = 0
	H = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if H == 0 {
		i4 = 0
		aU = i4
		aV = i2
		aW = aQ
		aX = i4
		aY = i3
		goto h
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < i5 {
		goto aC
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i6
	if i6 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aC:
	i7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i7 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = i7 + 1
c7:
	r = Fn2578(m, H)
	a = m.M
	if r == 0 {
		aU = 0
		aV = i2
		aW = H
		aX = H
		aY = i3
		goto h
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i8 {
		goto aD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = i9
	if i9 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aD:
	J = Fn2579(m, r)
	a = m.M
	if J == 0 {
		dH = 0
		aZ = r
		a0 = 297
		a1 = dH
		a2 = H
		a3 = dH
		a4 = dH
		goto k
	}
	cU = 297
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[128])))
	rU = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[49])))
	o = Fn2580(m, J, r, jb, jb, rU)
	a = m.M
	if o == 0 {
		aU = r
		aV = cU
		aW = J
		aX = H
		aY = 0
		goto h
	}
	if r == H {
		goto c8
	}
	jc = 0
	rV = m.G1
	rW = m.Env.PyDict_SetItemString(m, o, rV+83216, H)
	a = m.M
	if !(jc <= rW) {
		z = r
		A = cU
		B = J
		C = o
		D = H
		E = jc
		F = 0
		goto e
	}
c8:
	jd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jd {
		goto aE
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = je
	if je != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aE:
	dI = 0
	bV = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[129])))
	rY = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[49])))
	rZ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[17])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[130])))
	aB = Fn2581(m, bV+653248, dI, rX, dI, rY, rZ, r0)
	a = m.M
	if aB != 0 {
		goto c9
	}
	kL = dI
	kM = 0
da:
	z = r
	A = 299
	B = J
	C = o
	D = kL
	E = kM
	F = 0
	goto e
c9:
	r1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	r3 = m.G9
	r4 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[53])))
	if r2 != r3 {
		goto db
	}
	r5 = m.Env.PyDict_SetItem(m, o, jf, aB)
	a = m.M
	jg = r5
dc:
	jh = 0
	if jh <= jg {
		goto dd
	}
	kL = aB
	kM = jh
	goto da
db:
	r6 = m.Env.PyObject_SetItem(m, o, jf, aB)
	a = m.M
	jg = r6
	goto dc
dd:
	ji = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ji {
		goto aF
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jj
	if jj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aF:
	dJ = 0
	bW = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[131])))
	r8 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[49])))
	r9 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[17])))
	sa = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[132])))
	aC = Fn2581(m, bW+653264, dJ, r7, dJ, r8, r9, sa)
	a = m.M
	if aC != 0 {
		goto de
	}
	kJ = dJ
	kK = 0
df:
	z = r
	A = 305
	B = J
	C = o
	D = kJ
	E = kK
	F = 0
	goto e
de:
	sb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sd = m.G9
	se = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[133])))
	if sc != sd {
		goto dg
	}
	sf = m.Env.PyDict_SetItem(m, o, jk, aC)
	a = m.M
	jl = sf
dh:
	jm = 0
	if jm <= jl {
		goto di
	}
	kJ = aC
	kK = jm
	goto df
dg:
	sg = m.Env.PyObject_SetItem(m, o, jk, aC)
	a = m.M
	jl = sg
	goto dh
di:
	jn = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jn {
		goto aG
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jo
	if jo != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aG:
	dK = 0
	bX = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[134])))
	si = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[49])))
	sj = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[17])))
	sk = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[135])))
	aD = Fn2581(m, bX+653280, dK, sh, dK, si, sj, sk)
	a = m.M
	if aD != 0 {
		goto dj
	}
	kH = dK
	kI = 0
dk:
	z = r
	A = 308
	B = J
	C = o
	D = kH
	E = kI
	F = 0
	goto e
dj:
	sl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	sm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sn = m.G9
	so = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[56])))
	if sm != sn {
		goto dl
	}
	sp = m.Env.PyDict_SetItem(m, o, jp, aD)
	a = m.M
	jq = sp
dm:
	jr = 0
	if jr <= jq {
		goto dn
	}
	kH = aD
	kI = jr
	goto dk
dl:
	sq = m.Env.PyObject_SetItem(m, o, jp, aD)
	a = m.M
	jq = sq
	goto dm
dn:
	js = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < js {
		goto aH
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jt
	if jt != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aH:
	dL = 0
	bY = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[136])))
	ss = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[49])))
	st = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[17])))
	su = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[137])))
	aE = Fn2581(m, bY+653296, dL, sr, dL, ss, st, su)
	a = m.M
	if aE != 0 {
		goto do
	}
	kF = dL
	kG = 0
dp:
	z = r
	A = 311
	B = J
	C = o
	D = kF
	E = kG
	F = 0
	goto e
do:
	sv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	sw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sx = m.G9
	sy = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[138])))
	if sw != sx {
		goto dq
	}
	sz = m.Env.PyDict_SetItem(m, o, ju, aE)
	a = m.M
	jv = sz
dr:
	jw = 0
	if jw <= jv {
		goto ds
	}
	kF = aE
	kG = jw
	goto dp
dq:
	sA = m.Env.PyObject_SetItem(m, o, ju, aE)
	a = m.M
	jv = sA
	goto dr
ds:
	jx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jx {
		goto aI
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jy
	if jy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aI:
	dM = 0
	bZ = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[139])))
	sC = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[49])))
	sD = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[17])))
	sE = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[140])))
	aF = Fn2581(m, bZ+653312, dM, sB, dM, sC, sD, sE)
	a = m.M
	if aF != 0 {
		goto dt
	}
	kD = dM
	kE = 0
du:
	z = r
	A = 316
	B = J
	C = o
	D = kD
	E = kE
	F = 0
	goto e
dt:
	sF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	sG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sH = m.G9
	sI = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[141])))
	if sG != sH {
		goto dv
	}
	sJ = m.Env.PyDict_SetItem(m, o, jz, aF)
	a = m.M
	jA = sJ
dw:
	jB = 0
	if jB <= jA {
		goto dx
	}
	kD = aF
	kE = jB
	goto du
dv:
	sK = m.Env.PyObject_SetItem(m, o, jz, aF)
	a = m.M
	jA = sK
	goto dw
dx:
	jC = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jC {
		goto aJ
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jD
	if jD != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aJ:
	dN = 0
	b0 = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[142])))
	sM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[49])))
	sN = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[17])))
	sO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[143])))
	aG = Fn2581(m, b0+653328, dN, sL, dN, sM, sN, sO)
	a = m.M
	if aG != 0 {
		goto dy
	}
	kB = dN
	kC = 0
dz:
	z = r
	A = 319
	B = J
	C = o
	D = kB
	E = kC
	F = 0
	goto e
dy:
	sP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	sQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sR = m.G9
	sS = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[144])))
	if sQ != sR {
		goto dA
	}
	sT = m.Env.PyDict_SetItem(m, o, jE, aG)
	a = m.M
	jF = sT
dB:
	jG = 0
	if jG <= jF {
		goto dC
	}
	kB = aG
	kC = jG
	goto dz
dA:
	sU = m.Env.PyObject_SetItem(m, o, jE, aG)
	a = m.M
	jF = sU
	goto dB
dC:
	jH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jH {
		goto aK
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jI
	if jI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aK:
	sV = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[128])))
	aR = Fn2584(m, J, sW, r, o)
	a = m.M
	if aR == 0 {
		dO = 0
		z = r
		A = cU
		B = J
		C = o
		D = dO
		E = dO
		F = dO
		goto e
	}
	sX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	jJ = 0
	jK = m.G1
	sY = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[17])))
	sZ = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[128])))
	s0 = m.Env.PyDict_SetItem(m, sY, sZ, aR)
	a = m.M
	if !(jJ <= s0) {
		z = r
		A = cU
		B = J
		C = o
		D = aR
		E = jJ
		F = 0
		goto e
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jL {
		goto aL
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jM
	if jM != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aL:
	jN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jN {
		goto aM
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jO
	if jO != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aM:
	jP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jP {
		goto aN
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jQ
	if jQ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aN:
	jR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jR {
		goto aO
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jS
	if jS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aO:
	s1 = m.G1
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[128])))
	aH = Fn2577(m, s2)
	a = m.M
	if aH == 0 {
		l = 1
		n = 323
		goto b
	}
	s3 = m.G1
	s4 = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[40])))
	aI = Fn2577(m, s4)
	a = m.M
	if aI != 0 {
		goto dD
	}
	kv = aH
	kw = 324
	kx = 0
dE:
	ky = 0
	cd = kv
	ce = kw
	cf = ky
	cg = kx
	ch = ky
	goto B
dF:
	kz = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kz {
		goto g
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kA
	if kA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto g
dD:
	s5 = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[145])))
	s6 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(s6)+72))
	if jU == 0 {
		goto dG
	}
	s7 = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, aI, jT)
	a = m.M
	aS = s7
dH:
	if aS != 0 {
		goto dI
	}
	jV = 0
	aU = aH
	aV = 324
	aW = aI
	aX = jV
	aY = jV
	goto h
dG:
	s8 = m.Env.PyObject_GetAttr(m, aI, jT)
	a = m.M
	aS = s8
	goto dH
dI:
	jW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jW {
		goto aP
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jX
	if jX != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aH
	I = m.Env.PyTuple_FromArray(m, p+48, int32(2))
	a = m.M
	if I == 0 {
		jY = 0
		cd = aH
		ce = 323
		cf = aS
		cg = jY
		ch = jY
		goto B
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jZ {
		goto aQ
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = j0
	if j0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aQ:
	j1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < j1 {
		goto aR
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = j2
	if j2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aR:
	j3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j3 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = j3 + 1
dJ:
	cV = 323
	K = Fn2578(m, I)
	a = m.M
	if K == 0 {
		cW = 0
		z = cW
		A = cV
		B = I
		C = I
		D = cW
		E = cW
		F = cW
		goto e
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j4 {
		goto aS
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = j5
	if j5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aS:
	j6 = 0
	W = Fn2579(m, K)
	a = m.M
	if W == 0 {
		aU = K
		aV = cV
		aW = I
		aX = 0
		aY = j6
		goto h
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[146])))
	s9 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[49])))
	T = Fn2580(m, W, K, j8, j8, s9)
	a = m.M
	if T == 0 {
		j9 = 0
		z = K
		A = cV
		B = I
		C = W
		D = j9
		E = j6
		F = j9
		goto e
	}
	if K == I {
		goto dK
	}
	ka = 0
	ta = m.G1
	tb = m.Env.PyDict_SetItemString(m, T, ta+83216, I)
	a = m.M
	if !(ka <= tb) {
		z = K
		A = cV
		B = I
		C = W
		D = T
		E = ka
		F = 0
		goto e
	}
dK:
	kb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kb {
		goto aT
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kc
	if kc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aT:
	dP = 0
	b1 = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[147])))
	td = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[49])))
	te = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[17])))
	tf = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[148])))
	aJ = Fn2581(m, b1+653344, dP, tc, dP, td, te, tf)
	a = m.M
	if aJ == 0 {
		aZ = K
		a0 = 326
		a1 = W
		a2 = T
		a3 = 0
		a4 = dP
		goto k
	}
	tg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	th = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ti = m.G9
	tj = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[149])))
	if th != ti {
		goto dL
	}
	tk = m.Env.PyDict_SetItem(m, T, kd, aJ)
	a = m.M
	ke = tk
dM:
	kf = 0
	if kf <= ke {
		goto dN
	}
	z = K
	A = 326
	B = aJ
	C = W
	D = T
	E = kf
	F = 0
	goto e
dL:
	tl = m.Env.PyObject_SetItem(m, T, kd, aJ)
	a = m.M
	ke = tl
	goto dM
dN:
	kg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kg {
		goto aU
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kh
	if kh != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aU:
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[146])))
	aT = Fn2584(m, W, tn, K, T)
	a = m.M
	if aT == 0 {
		ki = 0
		aZ = K
		a0 = 323
		a1 = W
		a2 = T
		a3 = ki
		a4 = ki
		goto k
	}
	to = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	kj = 0
	kk = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[17])))
	tq = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[146])))
	tr = m.Env.PyDict_SetItem(m, tp, tq, aT)
	a = m.M
	if !(kj <= tr) {
		z = K
		A = 323
		B = aT
		C = W
		D = T
		E = kj
		F = 0
		goto e
	}
	kl = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kl {
		goto aV
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = km
	if km != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aV:
	kn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kn {
		goto aW
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ko
	if ko != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aW:
	kp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kp {
		goto aX
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kq
	if kq != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aX:
	kr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < kr {
		goto aY
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ks
	if ks != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aY:
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		goto c
	}
	kt = 0
	ku = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[17])))
	tt = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[150])))
	tu = m.Env.PyDict_SetItem(m, ts, tt, bl)
	a = m.M
	if kt <= tu {
		goto dF
	}
	kv = bl
	kw = 1
	kx = kt
	goto dE
a3:
	tC = m.Env.PyErr_Occurred(m)
	a = m.M
	if tC != 0 {
		goto g
	}
	tD = m.G1
	tE = m.G3
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	m.Env.PyErr_SetString(m, tF, tD+19363)
	a = m.M
	goto g
a5:
	lh = 0
	goto a6
}
func Fn5234(m *base.Module, l0 int32) int32 {
	a := m.M
	var j1, r, j2, cQ, j3, j4, j5, cR, cS, bS, b7, cT, cU, cV, cW, cX int32
	var cY, b8, j6, j7, j8, j9, b9, cZ, ca, c0, ka, c1, cb, kb, c2, kc int32
	var c3, c4, c5, c6, c7, c8, c9, cc, X, a6, da, db, cd, kd, ke, aX int32
	var bT, aI, kf, kg, dc, dd, kh, de, df, ce, a7, ki, kj, cf, bU, cg int32
	var ch, bV, bW, ci, cj, bX, ck, kk, kl, dg, dh, bY, km, bZ, di, dj int32
	var kn, dk, dl, cl, b0, dm, ko, dn, do, cm, cn, dp, dq, dr, ds, dt int32
	var co, b1, kp, kq, kr, du, a8, ks, dv, kt, dw, ku, dx, dy, kv, a9 int32
	var ba, dz, dA, dB, dC, dD, kw, dE, kx, ky, kz, dF, bb, dG, dH, dI int32
	var dJ, kA, kB, dK, kC, kD, kE, kF, cp, kG, kH, kI, kJ, cq, kK, kL int32
	var dL, kM, kN, kO, kP, kQ, kR, aJ, cr, kS, kT, kU, kV, b2, kW, dM int32
	var kX, kY, k, kZ, k0, dN, dO, dP, k1, k2, dQ, cs, dR, bc, k3, k4 int32
	var k5, k6, ac, k7, k8, ct, dS, k9, la, lb, dT, lc, ld, dU, dV, dW int32
	var dX, dY, bd, le, lf, lg, lh, ad, li, lj, cu, dZ, lk, ll, lm, d0 int32
	var ln, lo, d1, d2, d3, d4, d5, be, lp, lq, lr, ls, ai, lt, lu, lv int32
	var lw, d6, lx, ly, d7, d8, d9, ea, eb, bf, lz, lA, lB, lC, aj, lD int32
	var lE, lF, lG, ec, lH, lI, ed, ee, ef, eg, eh, bg, lJ, lK, lL, lM int32
	var ak, lN, lO, lP, lQ, ei, lR, lS, ej, ek, el, em, en, bh, lT, lU int32
	var lV, lW, al, lX, lY, lZ, l1, eo, l2, l3, ep, eq, er, es, et, l4 int32
	var l5, eu, l6, aK, l7, ev, ew, l8, l9, ma, ex, ey, ez, eA, mb, mc int32
	var aY, eB, eC, P, eD, eE, eF, eG, y, eH, eI, Q, b3, cv, eJ, md int32
	var me, q, eK, mf, mg, eL, eM, mh, mi, eN, eO, eP, mj, mk, eQ, cw int32
	var bi, ml, mm, mn, mo, am, mp, mq, mr, ms, eR, mt, mu, eS, eT, eU int32
	var eV, bj, mv, mw, mx, my, an, eW, mz, mA, mB, mC, eX, mD, mE, eY int32
	var eZ, e0, e1, bk, mF, mG, mH, mI, ao, e2, mJ, mK, mL, mM, e3, mN int32
	var mO, e4, e5, e6, e7, mP, mQ, aL, mR, e8, e9, mS, mT, mU, fa, fb int32
	var fc, fd, fe, ff, fg, fh, mV, mW, aZ, R, fi, fj, fk, fl, b4, o int32
	var fm, fn, fo, s, fp, cx, fq, mX, mY, c, fr, mZ, m0, fs, ft, m1 int32
	var m2, fu, fv, fw, m3, m4, fx, cy, bl, m5, m6, m7, m8, ae, m9, na int32
	var cz, fy, nb, nc, nd, fz, ne, nf, fA, fB, fC, fD, bm, ng, nh, ni int32
	var nj, ap, nk, nl, nm, nn, fE, no, np, fF, fG, fH, fI, bn, nq, nr int32
	var ns, nt, aq, nu, nv, nw, nx, fJ, ny, nz, fK, fL, fM, fN, bo, nA int32
	var nB, nC, nD, ar, nE, nF, nG, nH, fO, nI, nJ, fP, fQ, fR, fS, bp int32
	var nK, nL, nM, nN, as, nO, nP, nQ, nR, fT, nS, nT, fU, fV, fW, fX int32
	var bq, nU, nV, nW, nX, at, nY, nZ, n0, n1, fY, n2, n3, fZ, f0, f1 int32
	var f2, br, n4, n5, n6, n7, au, n8, n9, oa, ob, f3, oc, od, f4, f5 int32
	var f6, f7, bs, oe, of, og, oh, av, oi, oj, ok, ol, f8, om, on, f9 int32
	var ga, gb, gc, oo, op, aM, oq, gd, ge, or, os, ot, gf, gg, gh, gi int32
	var gj, gk, gl, gm, ou, ov, aN, ow, ox, a0, S, gn, gp, gq, gr, gs int32
	var cA, Y, gt, gu, gv, gw, aa, cB, gx, oy, oz, Z, gy, oA, oB, gz int32
	var gA, oC, oD, gB, gC, gD, oE, oF, gE, cC, gF, oG, oH, aO, oI, gG int32
	var gH, oJ, oK, oL, gI, gJ, gK, gL, gM, gN, gO, gP, oM, oN, a1, T int32
	var gQ, gR, gS, O, gT, gU, gV, W, gW, cD, gX, oO, oP, v, gY, oQ int32
	var oR, gZ, g0, oS, oT, g1, g2, g3, oU, oV, g4, cE, g5, bt, oW, oX int32
	var oY, oZ, af, o0, o1, cF, g6, o2, o3, o4, g7, o5, o6, g8, g9, ha int32
	var hb, hc, bu, o7, o8, o9, pa, aw, pb, pc, pd, pe, hd, pf, pg, he int32
	var hf, hg, hh, ph, pi, aP, hi, pj, hj, hk, pk, pl, pm, hl, hm, hn int32
	var ho, hp, hq, hr, hs, pn, po, a2, ht, hu, U, hv, hw, hx, t, hy int32
	var hz, w, hA, hB, hC, hD, pp, j, hE, pq, pr, hF, hG, ps, pt, hH int32
	var hI, hJ, pu, pv, hK, cG, hL, bv, pw, px, py, pz, ax, pA, pB, pC int32
	var pD, hM, pE, pF, hN, hO, hP, hQ, hR, bw, pG, pH, pI, pJ, ay, pK int32
	var pL, pM, pN, hS, pO, pP, hT, hU, hV, hW, hX, bx, pQ, pR, pS, pT int32
	var az, pU, pV, pW, pX, hY, pY, pZ, hZ, h0, h1, h2, h3, by, p0, p1 int32
	var p2, p3, aA, p4, p5, p6, p7, h4, p8, p9, h5, h6, h7, h8, h9, bz int32
	var qa, qb, qc, qd, aB, qe, qf, qg, qh, ia, qi, qj, ib, ic, id, ie int32
	var ig, bA, qk, ql, qm, qn, aC, qo, qp, qq, qr, ih, qs, qt, ii, ij int32
	var ik, il, qu, qv, aQ, im, qw, in, io, qx, qy, qz, ip, iq, ir, is int32
	var it, iu, iv, iw, qA, qB, a3, V, ix, iy, iz, b5, p, iA, iB, iC int32
	var u, iD, cH, iE, qC, qD, i, iF, qE, qF, iG, iH, iI, x, qG, qH int32
	var iJ, iK, iL, qI, qJ, iM, cI, iN, bB, qK, qL, qM, qN, ab, qO, qP int32
	var qQ, cJ, iO, qR, qS, qT, iP, qU, qV, iQ, iR, iS, iT, bC, qW, qX int32
	var qY, qZ, aD, q0, q1, q2, q3, iU, q4, q5, iV, iW, iX, iY, bD, q6 int32
	var q7, q8, q9, aE, ra, rb, rc, rd, iZ, re, rf, i0, i1, i2, i3, bE int32
	var rg, rh, ri, rj, aF, rk, rl, rm, rn, i4, ro, rp, i5, i6, i7, i8 int32
	var bF, rq, rr, rs, rt, ag, ru, rv, cK, i9, rw, rx, ry, ja, rz, rA int32
	var jb, jc, jd, je, bG, rB, rC, rD, rE, ah, rF, rG, cL, jf, rH, rI int32
	var rJ, jg, rK, rL, jh, ji, jj, jk, bH, rM, rN, rO, rP, aG, rQ, rR int32
	var rS, rT, jl, rU, rV, jm, jn, jo, rW, rX, aH, rY, jp, jq, jr, rZ int32
	var r0, r1, js, jt, ju, jv, jw, jx, jy, jz, a4, jA, jB, r2, r3, r4 int32
	var jC, jD, jE, jF, jG, jH, a5, jI, J, K, L, N, z, A, B, C int32
	var D, d, b, e, f, g, h, jJ, jK, E, F, G, H, I, jL, jM int32
	var bI, bJ, bK, bL, aR, aS, aT, aU, jN, jO, bM, bN, bO, bP, bQ, bR int32
	var jP, jQ, aV, aW, jR, jS, jT, r5, r6, r7, cM, cN, jU, jV, l, n int32
	var r8, jW, r9, sa, cO, jX, b6, sb, jY, jZ, sc, sd, se, sf, sg, sh int32
	var j0, cP int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ka, k7, li, lt, lD, lN, lX, l7, mp, mz, mJ, mR, m9, nk, nu, nE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nO, nY, n8, oi, oq, oI, o0, pb, pj, pA, pK, pU, p4, qe, qo, qw
	_, _, _, _, _, _, _, _, _ = qO, qP, q0, ra, rk, ru, rF, rQ, rY
	j1 = m.G0
	r = j1 - 256
	m.G0 = r
	j2 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[151])))
	if cQ == 0 {
		goto aX
	}
	if cQ != l0 {
		goto aY
	}
	cP = 0
n:
	m.G0 = r + 256
	return cP
aX:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cR {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cR + 1
aZ:
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[151]))) = l0
	bS = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[152]))) = bS
	b7 = 0
	if bS != 0 {
		goto a0
	}
	l = b7
	n = 1
b:
	r8 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[151])))
	if jW == 0 {
		goto a1
	}
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[152])))
	if l^1|base.B2i32(sa == 0) != 0 {
		b6 = jW
		goto a2
	}
	cO = m.G1
	Fn5247(m, cO+16596, n, cO+910)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[151])))
	if jX == 0 {
		goto g
	}
	b6 = jX
a2:
	sb = m.G1
	*(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[151]))) = 0
	jY = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jY {
		goto g
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jZ
	if jZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
g:
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[151])))
	if sh != 0 {
		goto a3
	}
	j0 = -1
a4:
	cP = j0
	goto n
aY:
	j3 = m.G1
	j4 = m.G6
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	m.Env.PyErr_SetString(m, j5, j3+93624)
	a = m.M
	cP = -1
	goto n
a0:
	cT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < cT {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = cT + 1
a5:
	cU = m.G1
	cV = m.Env.PyImport_AddModuleRef(m, cU+20492)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[153]))) = cV
	if cV == 0 {
		l = b7
		n = 1
		goto b
	}
	cW = m.G1
	cX = m.Env.PyImport_AddModuleRef(m, cW+64981)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[154]))) = cX
	if cX == 0 {
		l = b7
		n = 1
		goto b
	}
	cY = 0
	b8 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[151])))
	j7 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[153])))
	j8 = m.Env.PyObject_SetAttrString(m, j6, b8+83040, j7)
	a = m.M
	if !(cY <= j8) {
		l = cY
		n = 1
		goto b
	}
	j9 = m.G7
	b9 = *(*int32)(unsafe.Add(a, uint32(j9)))
	if b9&-65536 == 51314688 {
		goto a6
	}
	cZ = 16
	*(*int32)(unsafe.Add(a, uint32(r+32))) = int32(uint32(b9) >> 24)
	*(*int32)(unsafe.Add(a, uint32(r+36))) = int32(uint32(b9)>>(uint(cZ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = 64424509443
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ca + 16601
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = ca + 50801
	c0 = r + 48
	ka = m.Env.PyOS_snprintf(m, c0, int32(200), ca+74492, r+cZ)
	a = m.M
	c1 = 1
	cb = 0
	kb = m.Env.PyErr_WarnEx(m, cb, c0, c1)
	a = m.M
	if kb < cb {
		l = cb
		n = c1
		goto b
	}
a6:
	c2 = 0
	kc = m.G1
	c3 = m.Env.PyTuple_New(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[155]))) = c3
	if c3 == 0 {
		l = c2
		n = 1
		goto b
	}
	c4 = 0
	c5 = m.G1
	c6 = m.Env.PyBytes_FromStringAndSize(m, c5+98896, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[156]))) = c6
	if c6 == 0 {
		l = c4
		n = 1
		goto b
	}
	c7 = 0
	c8 = m.G1
	c9 = m.Env.PyUnicode_FromStringAndSize(m, c8+98896, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[157]))) = c9
	if c9 == 0 {
		l = c7
		n = 1
		goto b
	}
	cc = 0
	X = m.Env.PyBytes_FromStringAndSize(m, cc, int32(4158))
	a = m.M
	if X == cc {
		l = cc
		n = 1
		goto b
	}
	a6 = X + 16
	da = 0
	db = da
	cd = da
a7:
	kd = m.G1
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(kd+382288+cd))))
	aX = db
	bT = ke | 65280
	aI = cd + 1
a8:
	if bT&1 == 0 {
		goto a9
	}
	kf = m.G1
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(kf+382288+aI))))
	*(*uint8)(unsafe.Add(a, uint32(a6+aX))) = uint8(kg)
	dc = 1
	bV = aX + dc
	bW = aI + dc
ba:
	if 4158 <= uint32(bV) {
		goto bb
	}
	if bT&512 == 0 {
		db = bV
		cd = bW
		goto a7
	}
	aX = bV
	bT = int32(uint32(bT) >> 1)
	aI = bW
	goto a8
bb:
	if bW != 2213 {
		goto bc
	}
	ci = 0
	cj = ci
	bX = ci
	ck = ci
bd:
	kk = m.G1
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(kk+381680+bX))))
	dg = kl & 1023
	dh = 0
	bY = m.Env.PyUnicode_DecodeUTF8(m, a6+cj, dg, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = bY
	if bY == dh {
		bZ = bY
		goto o
	}
	if uint32(ck) < 13 {
		bZ = bY
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, r+48)
	a = m.M
	km = *(*int32)(unsafe.Add(a, uint32(r)+48))
	bZ = km
o:
	if bZ != 0 {
		goto be
	}
	di = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < di {
		goto p
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dj
	if dj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
p:
	l = 0
	n = 1
	goto b
a9:
	dd = aI + 2
	kh = m.G1
	de = kh + 382288 + aI
	df = int32(*(*int8)(unsafe.Add(a, uint32(de))))
	ce = df & 255
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(de+1))))
	if df <= -1 {
		goto bf
	}
	cf = dd
	bU = a7
	cg = ce
q:
	ch = bU + 3
	if ch == 0 {
		goto bg
	}
	base.MemoryCopy(m, a6+aX, a6+(aX-(cg+bU))+-3, ch)
bg:
	bV = ch + aX
	bW = cf
	goto ba
bf:
	if !(base.I32_extend8_s(a7) < 0) {
		cf = dd
		bU = a7 & 31
		cg = a7<<2&384 + ce
		goto q
	}
	ki = m.G1
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(ki+382288+aI+2))))
	cf = aI + 3
	bU = kj
	cg = a7<<7&16256 + ce
	goto q
bc:
	r5 = m.G1
	r6 = m.G6
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	m.Env.PyErr_SetString(m, r7, r5+73750)
	a = m.M
	cM = 1
	cN = 0
	jU = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jU {
		l = cN
		n = cM
		goto b
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = jV
	if jV != 0 {
		l = cN
		n = cM
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	l = cN
	n = cM
	goto b
bh:
	cl = dk
	b0 = -80
bi:
	dm = m.G1
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(dm+382208+b0+80))))
	dn = ko & 127
	do = m.Env.PyBytes_FromStringAndSize(m, a6+cl, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm+813988+b0+840))) = do
	if do != 0 {
		goto bj
	}
	cm = 1
	cn = 0
	dp = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dp {
		l = cn
		n = cm
		goto b
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dq
	if dq != 0 {
		l = cn
		n = cm
		goto b
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	l = cn
	n = cm
	goto b
be:
	kn = m.G1
	*(*int32)(unsafe.Add(a, uint32(kn+813988+bX+236))) = bZ
	dk = cj + dg
	dl = ck + 1
	if dl != 131 {
		cj = dk
		bX = bX + 4
		ck = dl
		goto bd
	}
	goto bh
bk:
	ds = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ds {
		goto r
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dt
	if dt != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
r:
	co = 236
bl:
	b1 = 1
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp+813988+co)))
	kr = m.Env.PyObject_Hash(m, kq)
	a = m.M
	if kr == -1 {
		goto bm
	}
	du = co + 4
	if du == 840 {
		goto bn
	}
	co = du
	goto bl
bj:
	dr = b0 + 4
	if dr != 0 {
		cl = cl + dn
		b0 = dr
		goto bi
	}
	goto bk
bn:
	a8 = 0
	ks = m.G1
	dv = m.Env.PyLong_FromLong(m, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[158]))) = dv
	if dv == a8 {
		l = a8
		n = b1
		goto b
	}
	kt = m.G1
	dw = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[159]))) = dw
	if dw == 0 {
		l = a8
		n = b1
		goto b
	}
	ku = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[160]))) = dx
	if dx == 0 {
		l = a8
		n = b1
		goto b
	}
	dy = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dy == 0 {
		goto i
	}
	kv = m.G1
	a9 = m.Env.PyUnicode_FromStringAndSize(m, kv+89535, int32(9))
	a = m.M
	if a9 == 0 {
		goto i
	}
	ba = m.Env.PyObject_GetItem(m, dy, a9)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dz {
		goto s
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = dA
	if dA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
s:
	if ba == 0 {
		goto i
	}
	dB = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	dC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dC {
		goto t
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dD
	if dD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
t:
	if dB == -1 {
		goto i
	}
	kw = m.G1
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[161]))) = dB
bo:
	kz = m.G8
	*(*int32)(unsafe.Add(a, uint32(r))) = kz
	dF = 1
	bb = m.Env.PyTuple_Pack(m, dF, r)
	a = m.M
	if bb == 0 {
		goto bp
	}
	dG = m.G1
	dH = Fn5235(m, 0, dG+697616, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[162]))) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dI {
		dK = dH
		goto bq
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = dJ
	if dJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
br:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[162])))
	dK = kB
bq:
	if dK != 0 {
		goto u
	}
bp:
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC == 0 {
		goto u
	}
	l = dF
	n = 1
	goto b
bm:
	l = 0
	n = b1
	goto b
i:
	dE = 1
	kx = m.G1
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[161]))) = dE
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == 0 {
		goto bo
	}
	l = dE
	n = 1
	goto b
u:
	kD = m.Env.PyErr_Occurred(m)
	a = m.M
	if kD != 0 {
		goto f
	}
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[163])))
	if kF == 0 {
		goto bs
	}
	cp = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[151])))
	kH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[164])))
	kI = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[165])))
	kJ = m.Env.PyObject_SetAttr(m, kG, kH, kI)
	a = m.M
	if kJ < 0 {
		goto f
	}
bs:
	cq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cq == 0 {
		goto f
	}
	kK = m.G1
	kL = m.Env.PyDict_GetItemString(m, cq, kK+16601)
	a = m.M
	if kL != 0 {
		goto bt
	}
	dL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[151])))
	kN = m.Env.PyDict_SetItemString(m, cq, dL+16601, kM)
	a = m.M
	if kN < 0 {
		goto f
	}
bt:
	kO = Fn5236(m)
	a = m.M
	if kO < 0 {
		goto f
	}
	kP = Fn5237(m)
	a = m.M
	if kP < 0 {
		goto f
	}
	kQ = Fn5238(m)
	a = m.M
	if kQ < 0 {
		goto f
	}
	kR = Fn5239(m)
	a = m.M
	if kR < 0 {
		goto f
	}
	aJ = 1
	cr = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[152])))
	kT = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[166])))
	kU = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[167])))
	kV = m.Env.PyDict_SetItem(m, kS, kT, kU)
	a = m.M
	if 0 <= kV {
		goto bu
	}
	l = aJ
	n = 3
	goto b
f:
	jT = 1
	l = jT
	n = jT
	goto b
bu:
	b2 = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[155])))
	dM = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[168])))
	kX = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[169])))
	kY = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[170])))
	k = Fn5240(m, 0, kW, dM, dM, kX, kY)
	a = m.M
	if k == 0 {
		l = aJ
		n = 9
		goto b
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	k0 = m.G9
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[171])))
	dP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[172])))
	if kZ != k0 {
		goto bv
	}
	k1 = m.Env.PyDict_SetItem(m, k, dP, dO)
	a = m.M
	dQ = k1
bw:
	cs = 0
	if cs <= dQ {
		goto bx
	}
	J = 12
	K = k
	L = cs
	N = 0
d:
	z = J
	A = K
	B = L
	C = N
	D = 0
c:
	d = z
	b = A
	e = B
	f = C
	g = D
	h = 0
a:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < jJ {
		goto v
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = jK
	if jK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
v:
	if e == 0 {
		bI = d
		bJ = f
		bK = g
		bL = h
		goto k
	}
	E = d
	F = e
	G = f
	H = g
	I = h
e:
	jL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jL {
		bI = E
		bJ = G
		bK = H
		bL = I
		goto k
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jM
	if jM != 0 {
		bI = E
		bJ = G
		bK = H
		bL = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	bI = E
	bJ = G
	bK = H
	bL = I
k:
	if bJ == 0 {
		bM = bI
		bN = bK
		bO = bL
		goto l
	}
	aR = bI
	aS = bJ
	aT = bK
	aU = bL
j:
	jN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jN {
		bM = aR
		bN = aT
		bO = aU
		goto l
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jO
	if jO != 0 {
		bM = aR
		bN = aT
		bO = aU
		goto l
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
	bM = aR
	bN = aT
	bO = aU
l:
	if bN == 0 {
		aV = bM
		aW = bO
		goto m
	}
	bP = bM
	bQ = bN
	bR = bO
w:
	jP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jP {
		aV = bP
		aW = bR
		goto m
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jQ
	if jQ != 0 {
		aV = bP
		aW = bR
		goto m
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	aV = bP
	aW = bR
m:
	if aW == 0 {
		l = aJ
		n = aV
		goto b
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jR {
		l = aJ
		n = aV
		goto b
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = jS
	if jS != 0 {
		l = aJ
		n = aV
		goto b
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	l = aJ
	n = aV
	goto b
bv:
	k2 = m.Env.PyObject_SetItem(m, k, dP, dO)
	a = m.M
	dQ = k2
	goto bw
bx:
	dR = 14
	bc = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[173])))
	k4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[169])))
	k5 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[152])))
	k6 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[174])))
	ac = Fn5241(m, bc+697104, k3, k4, k5, k6)
	a = m.M
	if ac == 0 {
		J = dR
		K = k
		L = cs
		N = 0
		goto d
	}
	k7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	k8 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = ct
	dS = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dS {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dS + 1
by:
	k9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	la = m.G9
	lb = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[176])))
	if k9 != la {
		goto bz
	}
	lc = m.Env.PyDict_SetItem(m, k, dT, ac)
	a = m.M
	dU = lc
bA:
	dV = 0
	if dV <= dU {
		goto bB
	}
	J = dR
	K = k
	L = ac
	N = dV
	goto d
bz:
	ld = m.Env.PyObject_SetItem(m, k, dT, ac)
	a = m.M
	dU = ld
	goto bA
bB:
	dW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dW {
		goto x
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dX
	if dX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	dY = 19
	bd = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[177])))
	lf = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[169])))
	lg = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[152])))
	lh = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[178])))
	ad = Fn5241(m, bd+697120, le, lf, lg, lh)
	a = m.M
	if ad == 0 {
		a5 = dY
		goto h
	}
	li = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	lj = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cu
	dZ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dZ + 1
bC:
	lk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ll = m.G9
	lm = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[179])))
	if lk != ll {
		goto bD
	}
	ln = m.Env.PyDict_SetItem(m, k, d0, ad)
	a = m.M
	d1 = ln
bE:
	d2 = 0
	if d1 < d2 {
		J = dY
		K = k
		L = ad
		N = d2
		goto d
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d3 {
		goto y
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d4
	if d4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	d5 = 23
	be = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[180])))
	lq = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[169])))
	lr = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[152])))
	ls = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[181])))
	ai = Fn5241(m, be+697136, lp, lq, lr, ls)
	a = m.M
	if ai == 0 {
		a5 = d5
		goto h
	}
	lt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	lu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lv = m.G9
	lw = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[182])))
	if lu != lv {
		goto bF
	}
	lx = m.Env.PyDict_SetItem(m, k, d6, ai)
	a = m.M
	d7 = lx
bG:
	d8 = 0
	if d7 < d8 {
		J = d5
		K = k
		L = ai
		N = d8
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d9 {
		goto z
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ea
	if ea != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
z:
	eb = 27
	bf = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[183])))
	lA = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[169])))
	lB = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[152])))
	lC = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[184])))
	aj = Fn5241(m, bf+697152, lz, lA, lB, lC)
	a = m.M
	if aj == 0 {
		a5 = eb
		goto h
	}
	lD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lF = m.G9
	lG = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[185])))
	if lE != lF {
		goto bH
	}
	lH = m.Env.PyDict_SetItem(m, k, ec, aj)
	a = m.M
	ed = lH
bI:
	ee = 0
	if ed < ee {
		J = eb
		K = k
		L = aj
		N = ee
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ef {
		goto A
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eg
	if eg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
A:
	eh = 37
	bg = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[186])))
	lK = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[169])))
	lL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[152])))
	lM = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[187])))
	ak = Fn5241(m, bg+697168, lJ, lK, lL, lM)
	a = m.M
	if ak == 0 {
		a5 = eh
		goto h
	}
	lN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lP = m.G9
	lQ = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[188])))
	if lO != lP {
		goto bJ
	}
	lR = m.Env.PyDict_SetItem(m, k, ei, ak)
	a = m.M
	ej = lR
bK:
	ek = 0
	if ej < ek {
		J = eh
		K = k
		L = ak
		N = ek
		goto d
	}
	el = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < el {
		goto B
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = em
	if em != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
B:
	en = 41
	bh = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[189])))
	lU = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[169])))
	lV = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[152])))
	lW = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[190])))
	al = Fn5241(m, bh+697184, lT, lU, lV, lW)
	a = m.M
	if al == 0 {
		a5 = en
		goto h
	}
	lX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	lZ = m.G9
	l1 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[191])))
	if lY != lZ {
		goto bL
	}
	l2 = m.Env.PyDict_SetItem(m, k, eo, al)
	a = m.M
	ep = l2
bM:
	eq = 0
	if ep < eq {
		J = en
		K = k
		L = al
		N = eq
		goto d
	}
	er = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < er {
		goto C
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = es
	if es != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
C:
	et = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[155])))
	l5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[168])))
	eu = 9
	l6 = m.G8
	aK = Fn5242(m, l6, l5, l4, k)
	a = m.M
	if aK == 0 {
		a5 = eu
		goto h
	}
	l7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	ev = 0
	ew = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[152])))
	l9 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[168])))
	ma = m.Env.PyDict_SetItem(m, l8, l9, aK)
	a = m.M
	if ma < ev {
		J = eu
		K = k
		L = aK
		N = ev
		goto d
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ex {
		goto D
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ey
	if ey != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
D:
	ez = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ez {
		goto E
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eA
	if eA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	mb = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[168])))
	aY = Fn5243(m, mc)
	a = m.M
	if aY != 0 {
		goto bN
	}
	l = aJ
	n = 46
	goto b
h:
	jI = 0
	J = a5
	K = k
	L = jI
	N = jI
	goto d
bD:
	lo = m.Env.PyObject_SetItem(m, k, d0, ad)
	a = m.M
	d1 = lo
	goto bE
bF:
	ly = m.Env.PyObject_SetItem(m, k, d6, ai)
	a = m.M
	d7 = ly
	goto bG
bH:
	lI = m.Env.PyObject_SetItem(m, k, ec, aj)
	a = m.M
	ed = lI
	goto bI
bJ:
	lS = m.Env.PyObject_SetItem(m, k, ei, ak)
	a = m.M
	ej = lS
	goto bK
bL:
	l3 = m.Env.PyObject_SetItem(m, k, eo, al)
	a = m.M
	ep = l3
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aY
	eB = 46
	eC = 0
	P = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if P == 0 {
		eD = 0
		z = eB
		A = aY
		B = eD
		C = eD
		D = eC
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eE {
		goto F
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = eF
	if eF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	eG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eG {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eG + 1
bO:
	y = Fn5244(m, P)
	a = m.M
	if y == 0 {
		z = eB
		A = P
		B = P
		C = 0
		D = eC
		goto c
	}
	eH = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eH {
		goto G
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eI
	if eI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
G:
	Q = Fn5245(m, y)
	a = m.M
	if Q != 0 {
		goto bP
	}
	jE = 46
	jF = P
	jG = y
bQ:
	jH = 0
	E = jE
	F = jF
	G = jG
	H = jH
	I = jH
	goto e
bP:
	b3 = 46
	cv = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[192])))
	md = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[169])))
	me = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[193])))
	q = Fn5240(m, Q, y, eJ, eJ, md, me)
	a = m.M
	if q == 0 {
		J = b3
		K = Q
		L = P
		N = y
		goto d
	}
	if y == P {
		goto bR
	}
	eK = 0
	mf = m.G1
	mg = m.Env.PyDict_SetItemString(m, q, mf+83216, P)
	a = m.M
	if mg < eK {
		d = b3
		b = Q
		e = P
		f = y
		g = q
		h = eK
		goto a
	}
bR:
	eL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eL {
		goto H
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eM
	if eM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	mh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mi = m.G9
	eN = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[155])))
	eP = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[172])))
	if mh != mi {
		goto bS
	}
	mj = m.Env.PyDict_SetItem(m, q, eP, eO)
	a = m.M
	eQ = mj
bT:
	cw = 0
	if cw <= eQ {
		goto bU
	}
	z = 49
	A = Q
	B = cw
	C = y
	D = q
	goto c
bS:
	mk = m.Env.PyObject_SetItem(m, q, eP, eO)
	a = m.M
	eQ = mk
	goto bT
bU:
	bi = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[194])))
	mm = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[169])))
	mn = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[152])))
	mo = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[195])))
	am = Fn5241(m, bi+697200, ml, mm, mn, mo)
	a = m.M
	if am == 0 {
		d = 51
		b = Q
		e = cw
		f = y
		g = q
		h = 0
		goto a
	}
	mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mr = m.G9
	ms = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[196])))
	if mq != mr {
		goto bV
	}
	mt = m.Env.PyDict_SetItem(m, q, eR, am)
	a = m.M
	eS = mt
bW:
	eT = 0
	if eT <= eS {
		goto bX
	}
	d = 51
	b = Q
	e = am
	f = y
	g = q
	h = eT
	goto a
bV:
	mu = m.Env.PyObject_SetItem(m, q, eR, am)
	a = m.M
	eS = mu
	goto bW
bX:
	eU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eU {
		goto I
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eV
	if eV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
I:
	bj = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[197])))
	mw = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[169])))
	mx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[152])))
	my = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[198])))
	an = Fn5241(m, bj+697216, mv, mw, mx, my)
	a = m.M
	if an == 0 {
		eW = 0
		d = 55
		b = Q
		e = eW
		f = y
		g = q
		h = eW
		goto a
	}
	mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mB = m.G9
	mC = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[199])))
	if mA != mB {
		goto bY
	}
	mD = m.Env.PyDict_SetItem(m, q, eX, an)
	a = m.M
	eY = mD
bZ:
	eZ = 0
	if eZ <= eY {
		goto b0
	}
	d = 55
	b = Q
	e = an
	f = y
	g = q
	h = eZ
	goto a
bY:
	mE = m.Env.PyObject_SetItem(m, q, eX, an)
	a = m.M
	eY = mE
	goto bZ
b0:
	e0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e0 {
		goto J
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e1
	if e1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
J:
	bk = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[200])))
	mG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[169])))
	mH = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[152])))
	mI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[201])))
	ao = Fn5241(m, bk+697232, mF, mG, mH, mI)
	a = m.M
	if ao == 0 {
		e2 = 0
		d = 63
		b = Q
		e = e2
		f = y
		g = q
		h = e2
		goto a
	}
	mJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	mL = m.G9
	mM = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[202])))
	if mK != mL {
		goto b1
	}
	mN = m.Env.PyDict_SetItem(m, q, e3, ao)
	a = m.M
	e4 = mN
b2:
	e5 = 0
	if e5 <= e4 {
		goto b3
	}
	d = 63
	b = Q
	e = ao
	f = y
	g = q
	h = e5
	goto a
b1:
	mO = m.Env.PyObject_SetItem(m, q, e3, ao)
	a = m.M
	e4 = mO
	goto b2
b3:
	e6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < e6 {
		goto K
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = e7
	if e7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
K:
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[192])))
	aL = Fn5242(m, Q, mQ, y, q)
	a = m.M
	if aL == 0 {
		z = b3
		A = Q
		B = 0
		C = y
		D = q
		goto c
	}
	mR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	e8 = 0
	e9 = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[152])))
	mT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[192])))
	mU = m.Env.PyDict_SetItem(m, mS, mT, aL)
	a = m.M
	if mU < e8 {
		d = b3
		b = Q
		e = aL
		f = y
		g = q
		h = e8
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fa {
		goto L
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fb
	if fb != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
L:
	fc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fc {
		goto M
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fd
	if fd != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fe {
		goto N
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ff
	if ff != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	fg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fg {
		goto O
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fh
	if fh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	mV = m.G1
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[168])))
	aZ = Fn5243(m, mW)
	a = m.M
	if aZ == 0 {
		l = 1
		n = 72
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aZ
	R = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if R == 0 {
		fi = 0
		aR = 72
		aS = aZ
		aT = fi
		aU = fi
		goto j
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fj {
		goto P
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fk
	if fk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
P:
	fl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fl {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fl + 1
b4:
	b4 = 72
	o = Fn5244(m, R)
	a = m.M
	if o == 0 {
		J = b4
		K = R
		L = 0
		N = R
		goto d
	}
	fm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fm {
		goto Q
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fn
	if fn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	fo = 0
	s = Fn5245(m, o)
	a = m.M
	if s == 0 {
		fp = 0
		d = b4
		b = R
		e = fp
		f = fp
		g = o
		h = fo
		goto a
	}
	cx = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[203])))
	mX = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[169])))
	mY = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[204])))
	c = Fn5240(m, s, o, fq, fq, mX, mY)
	a = m.M
	if c == 0 {
		d = b4
		b = R
		e = 0
		f = s
		g = o
		h = fo
		goto a
	}
	if o == R {
		goto b5
	}
	fr = 0
	mZ = m.G1
	m0 = m.Env.PyDict_SetItemString(m, c, mZ+83216, R)
	a = m.M
	if m0 < fr {
		d = b4
		b = R
		e = c
		f = s
		g = o
		h = fr
		goto a
	}
b5:
	fs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fs {
		goto R
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ft
	if ft != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
R:
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m2 = m.G9
	fu = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[155])))
	fw = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[172])))
	if m1 != m2 {
		goto b6
	}
	m3 = m.Env.PyDict_SetItem(m, c, fw, fv)
	a = m.M
	fx = m3
b7:
	cy = 0
	if cy <= fx {
		goto b8
	}
	E = 75
	F = c
	G = s
	H = o
	I = cy
	goto e
b6:
	m4 = m.Env.PyObject_SetItem(m, c, fw, fv)
	a = m.M
	fx = m4
	goto b7
b8:
	bl = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[205])))
	m6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[169])))
	m7 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[152])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[206])))
	ae = Fn5241(m, bl+697248, m5, m6, m7, m8)
	a = m.M
	if ae == 0 {
		E = 77
		F = c
		G = s
		H = o
		I = cy
		goto e
	}
	m9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	na = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(ae)+64)) = cz
	fy = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fy {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fy + 1
b9:
	nb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nc = m.G9
	nd = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[208])))
	if nb != nc {
		goto ca
	}
	ne = m.Env.PyDict_SetItem(m, c, fz, ae)
	a = m.M
	fA = ne
cb:
	fB = 0
	if fB <= fA {
		goto cc
	}
	d = 77
	b = ae
	e = c
	f = s
	g = o
	h = fB
	goto a
ca:
	nf = m.Env.PyObject_SetItem(m, c, fz, ae)
	a = m.M
	fA = nf
	goto cb
cc:
	fC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fC {
		goto S
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fD
	if fD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	bm = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[209])))
	nh = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[169])))
	ni = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[152])))
	nj = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[210])))
	ap = Fn5241(m, bm+697264, ng, nh, ni, nj)
	a = m.M
	if ap == 0 {
		E = 98
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	nl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nm = m.G9
	nn = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[211])))
	if nl != nm {
		goto cd
	}
	no = m.Env.PyDict_SetItem(m, c, fE, ap)
	a = m.M
	fF = no
ce:
	fG = 0
	if fG <= fF {
		goto cf
	}
	d = 98
	b = ap
	e = c
	f = s
	g = o
	h = fG
	goto a
cd:
	np = m.Env.PyObject_SetItem(m, c, fE, ap)
	a = m.M
	fF = np
	goto ce
cf:
	fH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fH {
		goto T
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fI
	if fI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	bn = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[212])))
	nr = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[169])))
	ns = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[152])))
	nt = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[213])))
	aq = Fn5241(m, bn+697280, nq, nr, ns, nt)
	a = m.M
	if aq == 0 {
		E = 102
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	nv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nw = m.G9
	nx = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[214])))
	if nv != nw {
		goto cg
	}
	ny = m.Env.PyDict_SetItem(m, c, fJ, aq)
	a = m.M
	fK = ny
ch:
	fL = 0
	if fL <= fK {
		goto ci
	}
	d = 102
	b = aq
	e = c
	f = s
	g = o
	h = fL
	goto a
cg:
	nz = m.Env.PyObject_SetItem(m, c, fJ, aq)
	a = m.M
	fK = nz
	goto ch
ci:
	fM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fM {
		goto U
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fN
	if fN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
U:
	bo = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[215])))
	nB = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[169])))
	nC = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[152])))
	nD = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[216])))
	ar = Fn5241(m, bo+697296, nA, nB, nC, nD)
	a = m.M
	if ar == 0 {
		E = 108
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nG = m.G9
	nH = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[217])))
	if nF != nG {
		goto cj
	}
	nI = m.Env.PyDict_SetItem(m, c, fO, ar)
	a = m.M
	fP = nI
ck:
	fQ = 0
	if fQ <= fP {
		goto cl
	}
	d = 108
	b = ar
	e = c
	f = s
	g = o
	h = fQ
	goto a
cj:
	nJ = m.Env.PyObject_SetItem(m, c, fO, ar)
	a = m.M
	fP = nJ
	goto ck
cl:
	fR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fR {
		goto V
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fS
	if fS != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
V:
	bp = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[218])))
	nL = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[169])))
	nM = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[152])))
	nN = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[219])))
	as = Fn5241(m, bp+697312, nK, nL, nM, nN)
	a = m.M
	if as == 0 {
		E = 116
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nQ = m.G9
	nR = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[220])))
	if nP != nQ {
		goto cm
	}
	nS = m.Env.PyDict_SetItem(m, c, fT, as)
	a = m.M
	fU = nS
cn:
	fV = 0
	if fV <= fU {
		goto co
	}
	d = 116
	b = as
	e = c
	f = s
	g = o
	h = fV
	goto a
cm:
	nT = m.Env.PyObject_SetItem(m, c, fT, as)
	a = m.M
	fU = nT
	goto cn
co:
	fW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fW {
		goto W
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fX
	if fX != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
W:
	bq = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[221])))
	nV = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[169])))
	nW = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[152])))
	nX = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[222])))
	at = Fn5241(m, bq+697328, nU, nV, nW, nX)
	a = m.M
	if at == 0 {
		E = 125
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	nY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n0 = m.G9
	n1 = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[223])))
	if nZ != n0 {
		goto cp
	}
	n2 = m.Env.PyDict_SetItem(m, c, fY, at)
	a = m.M
	fZ = n2
cq:
	f0 = 0
	if f0 <= fZ {
		goto cr
	}
	d = 125
	b = at
	e = c
	f = s
	g = o
	h = f0
	goto a
cp:
	n3 = m.Env.PyObject_SetItem(m, c, fY, at)
	a = m.M
	fZ = n3
	goto cq
cr:
	f1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f1 {
		goto X
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f2
	if f2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
X:
	br = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[224])))
	n5 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[169])))
	n6 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[152])))
	n7 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[225])))
	au = Fn5241(m, br+697344, n4, n5, n6, n7)
	a = m.M
	if au == 0 {
		E = 134
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	n8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oa = m.G9
	ob = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[226])))
	if n9 != oa {
		goto cs
	}
	oc = m.Env.PyDict_SetItem(m, c, f3, au)
	a = m.M
	f4 = oc
ct:
	f5 = 0
	if f5 <= f4 {
		goto cu
	}
	d = 134
	b = au
	e = c
	f = s
	g = o
	h = f5
	goto a
cs:
	od = m.Env.PyObject_SetItem(m, c, f3, au)
	a = m.M
	f4 = od
	goto ct
cu:
	f6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < f6 {
		goto Y
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f7
	if f7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
Y:
	bs = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[227])))
	of = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[169])))
	og = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[152])))
	oh = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[228])))
	av = Fn5241(m, bs+697360, oe, of, og, oh)
	a = m.M
	if av == 0 {
		E = 138
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	oi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	oj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ok = m.G9
	ol = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[229])))
	if oj != ok {
		goto cv
	}
	om = m.Env.PyDict_SetItem(m, c, f8, av)
	a = m.M
	f9 = om
cw:
	ga = 0
	if ga <= f9 {
		goto cx
	}
	d = 138
	b = av
	e = c
	f = s
	g = o
	h = ga
	goto a
cv:
	on = m.Env.PyObject_SetItem(m, c, f8, av)
	a = m.M
	f9 = on
	goto cw
cx:
	gb = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gb {
		goto Z
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gc
	if gc != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
Z:
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[203])))
	aM = Fn5242(m, s, op, o, c)
	a = m.M
	if aM == 0 {
		E = 72
		F = c
		G = s
		H = o
		I = 0
		goto e
	}
	oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	gd = 0
	ge = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[152])))
	os = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[203])))
	ot = m.Env.PyDict_SetItem(m, or, os, aM)
	a = m.M
	if !(gd <= ot) {
		d = 72
		b = aM
		e = c
		f = s
		g = o
		h = gd
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gf {
		goto aa
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gg
	if gg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aa:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto ab
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gi
	if gi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ab:
	gj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gj {
		goto ac
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gk
	if gk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	gl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gl {
		goto ad
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gm
	if gm != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ad:
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[192])))
	aN = Fn5243(m, ov)
	a = m.M
	if aN == 0 {
		l = 1
		n = 148
		goto b
	}
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[203])))
	a0 = Fn5243(m, ox)
	a = m.M
	if a0 == 0 {
		bP = 148
		bQ = aN
		bR = 0
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = a0
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = aN
	S = m.Env.PyTuple_FromArray(m, r+48, int32(2))
	a = m.M
	if S == 0 {
		aR = 148
		aS = a0
		aT = aN
		aU = 0
		goto j
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gn {
		goto ae
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gp
	if gp != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ae:
	gq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gq {
		goto af
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gr
	if gr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
af:
	gs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gs {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gs + 1
cy:
	cA = 148
	Y = Fn5244(m, S)
	a = m.M
	if Y == 0 {
		gt = 0
		E = cA
		F = S
		G = S
		H = gt
		I = gt
		goto e
	}
	gu = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gu {
		goto ag
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gv
	if gv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ag:
	gw = 0
	aa = Fn5245(m, Y)
	a = m.M
	if aa == 0 {
		E = cA
		F = S
		G = 0
		H = Y
		I = gw
		goto e
	}
	cB = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[230])))
	oy = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[169])))
	oz = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[231])))
	Z = Fn5240(m, aa, Y, gx, gx, oy, oz)
	a = m.M
	if Z == 0 {
		E = cA
		F = S
		G = aa
		H = Y
		I = gw
		goto e
	}
	if Y == S {
		goto cz
	}
	gy = 0
	oA = m.G1
	oB = m.Env.PyDict_SetItemString(m, Z, oA+83216, S)
	a = m.M
	if !(gy <= oB) {
		d = 148
		b = Z
		e = S
		f = aa
		g = Y
		h = gy
		goto a
	}
cz:
	gz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gz {
		goto ah
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gA
	if gA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	oC = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	oD = m.G9
	gB = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[155])))
	gD = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[172])))
	if oC != oD {
		goto cA
	}
	oE = m.Env.PyDict_SetItem(m, Z, gD, gC)
	a = m.M
	gE = oE
cB:
	cC = 0
	if cC <= gE {
		goto cC
	}
	z = 169
	A = Z
	B = cC
	C = aa
	D = Y
	goto c
cA:
	oF = m.Env.PyObject_SetItem(m, Z, gD, gC)
	a = m.M
	gE = oF
	goto cB
cC:
	gF = 148
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[230])))
	aO = Fn5242(m, aa, oH, Y, Z)
	a = m.M
	if aO == 0 {
		z = gF
		A = Z
		B = cC
		C = aa
		D = Y
		goto c
	}
	oI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	gG = 0
	gH = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[152])))
	oK = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[230])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, aO)
	a = m.M
	if !(gG <= oL) {
		d = gF
		b = Z
		e = aO
		f = aa
		g = Y
		h = gG
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gI {
		goto ai
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gJ
	if gJ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ai:
	gK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gK {
		goto aj
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gL
	if gL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aj:
	gM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gM {
		goto ak
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gN
	if gN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ak:
	gO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gO {
		goto al
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gP
	if gP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
al:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[168])))
	a1 = Fn5243(m, oN)
	a = m.M
	if a1 == 0 {
		l = 1
		n = 172
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = a1
	T = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if T == 0 {
		bP = 172
		bQ = a1
		bR = 0
		goto w
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gQ {
		goto am
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gR
	if gR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
am:
	gS = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gS {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = gS + 1
cD:
	O = Fn5244(m, T)
	a = m.M
	if O == 0 {
		aR = 172
		aS = T
		aT = T
		aU = 0
		goto j
	}
	gT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gT {
		goto an
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gU
	if gU != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	gV = 0
	W = Fn5245(m, O)
	a = m.M
	if W == 0 {
		gW = 0
		d = 172
		b = O
		e = gW
		f = T
		g = gW
		h = gV
		goto a
	}
	cD = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[232])))
	oO = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[169])))
	oP = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[233])))
	v = Fn5240(m, W, O, gX, gX, oO, oP)
	a = m.M
	if v == 0 {
		d = 172
		b = O
		e = 0
		f = T
		g = W
		h = gV
		goto a
	}
	if O == T {
		goto cE
	}
	gY = 0
	oQ = m.G1
	oR = m.Env.PyDict_SetItemString(m, v, oQ+83216, T)
	a = m.M
	if !(gY <= oR) {
		d = 172
		b = O
		e = v
		f = T
		g = W
		h = gY
		goto a
	}
cE:
	gZ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gZ {
		goto ao
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g0
	if g0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ao:
	oS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oT = m.G9
	g1 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[155])))
	g3 = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[172])))
	if oS != oT {
		goto cF
	}
	oU = m.Env.PyDict_SetItem(m, v, g3, g2)
	a = m.M
	g4 = oU
cG:
	cE = 0
	if cE <= g4 {
		goto cH
	}
	z = 175
	A = O
	B = v
	C = cE
	D = W
	goto c
cF:
	oV = m.Env.PyObject_SetItem(m, v, g3, g2)
	a = m.M
	g4 = oV
	goto cG
cH:
	g5 = 177
	bt = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[234])))
	oX = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[169])))
	oY = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[152])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[235])))
	af = Fn5241(m, bt+697376, oW, oX, oY, oZ)
	a = m.M
	if af == 0 {
		z = g5
		A = O
		B = v
		C = cE
		D = W
		goto c
	}
	o0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	o1 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(af)+64)) = cF
	g6 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < g6 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = g6 + 1
cI:
	o2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	o3 = m.G9
	o4 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[236])))
	if o2 != o3 {
		goto cJ
	}
	o5 = m.Env.PyDict_SetItem(m, v, g7, af)
	a = m.M
	g8 = o5
cK:
	g9 = 0
	if g9 <= g8 {
		goto cL
	}
	d = g5
	b = O
	e = v
	f = af
	g = W
	h = g9
	goto a
cJ:
	o6 = m.Env.PyObject_SetItem(m, v, g7, af)
	a = m.M
	g8 = o6
	goto cK
cL:
	ha = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ha {
		goto ap
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hb
	if hb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ap:
	hc = 189
	bu = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[237])))
	o8 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[169])))
	o9 = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[152])))
	pa = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[238])))
	aw = Fn5241(m, bu+697392, o7, o8, o9, pa)
	a = m.M
	if aw == 0 {
		z = hc
		A = O
		B = v
		C = 0
		D = W
		goto c
	}
	pb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	pd = m.G9
	pe = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[229])))
	if pc != pd {
		goto cM
	}
	pf = m.Env.PyDict_SetItem(m, v, hd, aw)
	a = m.M
	he = pf
cN:
	hf = 0
	if he < hf {
		d = hc
		b = O
		e = v
		f = aw
		g = W
		h = hf
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hg {
		goto aq
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hh
	if hh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aq:
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[232])))
	aP = Fn5242(m, W, pi, O, v)
	a = m.M
	if aP != 0 {
		goto cO
	}
	hi = 0
	d = 172
	b = O
	e = v
	f = hi
	g = W
	h = hi
	goto a
cM:
	pg = m.Env.PyObject_SetItem(m, v, hd, aw)
	a = m.M
	he = pg
	goto cN
cO:
	pj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	hj = 0
	hk = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[152])))
	pl = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[232])))
	pm = m.Env.PyDict_SetItem(m, pk, pl, aP)
	a = m.M
	if !(hj <= pm) {
		d = 172
		b = O
		e = v
		f = aP
		g = W
		h = hj
		goto a
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hl {
		goto ar
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hm
	if hm != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ar:
	hn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hn {
		goto as
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ho
	if ho != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
as:
	hp = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hp {
		goto at
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hq
	if hq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	hr = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hr {
		goto au
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hs
	if hs != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
au:
	pn = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[168])))
	a2 = Fn5243(m, po)
	a = m.M
	if a2 == 0 {
		l = 1
		n = 199
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = a2
	ht = 199
	hu = 0
	U = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if U == 0 {
		J = ht
		K = a2
		L = 0
		N = hu
		goto d
	}
	hv = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hv {
		goto av
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hw
	if hw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
av:
	hx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hx {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = hx + 1
cP:
	t = Fn5244(m, U)
	a = m.M
	if t == 0 {
		z = ht
		A = U
		B = 0
		C = hu
		D = U
		goto c
	}
	hy = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hy {
		goto aw
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hz
	if hz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	w = Fn5245(m, t)
	a = m.M
	if w == 0 {
		hA = 0
		E = 199
		F = t
		G = hA
		H = U
		I = hA
		goto e
	}
	hB = 0
	hC = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[239])))
	pp = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[169])))
	j = Fn5240(m, w, t, hD, hD, pp, hB)
	a = m.M
	if j == 0 {
		d = 199
		b = w
		e = t
		f = 0
		g = U
		h = hB
		goto a
	}
	if t == U {
		goto cQ
	}
	hE = 0
	pq = m.G1
	pr = m.Env.PyDict_SetItemString(m, j, pq+83216, U)
	a = m.M
	if !(hE <= pr) {
		d = 199
		b = w
		e = t
		f = j
		g = U
		h = hE
		goto a
	}
cQ:
	hF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hF {
		goto ax
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hG
	if hG != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	ps = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pt = m.G9
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[155])))
	hJ = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[172])))
	if ps != pt {
		goto cR
	}
	pu = m.Env.PyDict_SetItem(m, j, hJ, hI)
	a = m.M
	hK = pu
cS:
	cG = 0
	if cG <= hK {
		goto cT
	}
	z = 201
	A = w
	B = t
	C = j
	D = cG
	goto c
cR:
	pv = m.Env.PyObject_SetItem(m, j, hJ, hI)
	a = m.M
	hK = pv
	goto cS
cT:
	hL = 203
	bv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[240])))
	px = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[169])))
	py = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[152])))
	pz = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[241])))
	ax = Fn5241(m, bv+697408, pw, px, py, pz)
	a = m.M
	if ax == 0 {
		z = hL
		A = w
		B = t
		C = j
		D = cG
		goto c
	}
	pA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	pB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pC = m.G9
	pD = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[242])))
	if pB != pC {
		goto cU
	}
	pE = m.Env.PyDict_SetItem(m, j, hM, ax)
	a = m.M
	hN = pE
cV:
	hO = 0
	if hO <= hN {
		goto cW
	}
	d = hL
	b = w
	e = t
	f = j
	g = ax
	h = hO
	goto a
cU:
	pF = m.Env.PyObject_SetItem(m, j, hM, ax)
	a = m.M
	hN = pF
	goto cV
cW:
	hP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hP {
		goto ay
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hQ
	if hQ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ay:
	hR = 207
	bw = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[243])))
	pH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[169])))
	pI = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[152])))
	pJ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[244])))
	ay = Fn5241(m, bw+697424, pG, pH, pI, pJ)
	a = m.M
	if ay == 0 {
		J = hR
		K = w
		L = t
		N = j
		goto d
	}
	pK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	pL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pM = m.G9
	pN = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[245])))
	if pL != pM {
		goto cX
	}
	pO = m.Env.PyDict_SetItem(m, j, hS, ay)
	a = m.M
	hT = pO
cY:
	hU = 0
	if hT < hU {
		d = hR
		b = w
		e = t
		f = j
		g = ay
		h = hU
		goto a
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hV {
		goto az
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hW
	if hW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
az:
	hX = 215
	bx = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[246])))
	pR = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[169])))
	pS = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[152])))
	pT = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[247])))
	az = Fn5241(m, bx+697440, pQ, pR, pS, pT)
	a = m.M
	if az == 0 {
		J = hX
		K = w
		L = t
		N = j
		goto d
	}
	pU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	pV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pW = m.G9
	pX = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[248])))
	if pV != pW {
		goto cZ
	}
	pY = m.Env.PyDict_SetItem(m, j, hY, az)
	a = m.M
	hZ = pY
c0:
	h0 = 0
	if hZ < h0 {
		d = hX
		b = w
		e = t
		f = j
		g = az
		h = h0
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h1 {
		goto aA
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h2
	if h2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aA:
	h3 = 219
	by = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[249])))
	p1 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[169])))
	p2 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[152])))
	p3 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[250])))
	aA = Fn5241(m, by+697456, p0, p1, p2, p3)
	a = m.M
	if aA == 0 {
		J = h3
		K = w
		L = t
		N = j
		goto d
	}
	p4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	p6 = m.G9
	p7 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[251])))
	if p5 != p6 {
		goto c1
	}
	p8 = m.Env.PyDict_SetItem(m, j, h4, aA)
	a = m.M
	h5 = p8
c2:
	h6 = 0
	if h5 < h6 {
		d = h3
		b = w
		e = t
		f = j
		g = aA
		h = h6
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < h7 {
		goto aB
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = h8
	if h8 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	h9 = 227
	bz = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[252])))
	qb = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[169])))
	qc = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[152])))
	qd = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[253])))
	aB = Fn5241(m, bz+697472, qa, qb, qc, qd)
	a = m.M
	if aB == 0 {
		J = h9
		K = w
		L = t
		N = j
		goto d
	}
	qe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qg = m.G9
	qh = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[254])))
	if qf != qg {
		goto c3
	}
	qi = m.Env.PyDict_SetItem(m, j, ia, aB)
	a = m.M
	ib = qi
c4:
	ic = 0
	if ib < ic {
		d = h9
		b = w
		e = t
		f = j
		g = aB
		h = ic
		goto a
	}
	id = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < id {
		goto aC
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ie
	if ie != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aC:
	ig = 241
	bA = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[255])))
	ql = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[169])))
	qm = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[152])))
	qn = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[256])))
	aC = Fn5241(m, bA+697488, qk, ql, qm, qn)
	a = m.M
	if aC == 0 {
		J = ig
		K = w
		L = t
		N = j
		goto d
	}
	qo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qq = m.G9
	qr = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[257])))
	if qp != qq {
		goto c5
	}
	qs = m.Env.PyDict_SetItem(m, j, ih, aC)
	a = m.M
	ii = qs
c6:
	ij = 0
	if ii < ij {
		d = ig
		b = w
		e = t
		f = j
		g = aC
		h = ij
		goto a
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ik {
		goto aD
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = il
	if il != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aD:
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[239])))
	aQ = Fn5242(m, w, qv, t, j)
	a = m.M
	if aQ != 0 {
		goto c7
	}
	im = 0
	d = 199
	b = w
	e = t
	f = j
	g = im
	h = im
	goto a
cX:
	pP = m.Env.PyObject_SetItem(m, j, hS, ay)
	a = m.M
	hT = pP
	goto cY
cZ:
	pZ = m.Env.PyObject_SetItem(m, j, hY, az)
	a = m.M
	hZ = pZ
	goto c0
c1:
	p9 = m.Env.PyObject_SetItem(m, j, h4, aA)
	a = m.M
	h5 = p9
	goto c2
c3:
	qj = m.Env.PyObject_SetItem(m, j, ia, aB)
	a = m.M
	ib = qj
	goto c4
c5:
	qt = m.Env.PyObject_SetItem(m, j, ih, aC)
	a = m.M
	ii = qt
	goto c6
c7:
	qw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	in = 0
	io = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[152])))
	qy = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[239])))
	qz = m.Env.PyDict_SetItem(m, qx, qy, aQ)
	a = m.M
	if !(in <= qz) {
		d = 199
		b = w
		e = t
		f = j
		g = aQ
		h = in
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ip {
		goto aE
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iq
	if iq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aE:
	ir = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ir {
		goto aF
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = is
	if is != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aF:
	it = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < it {
		goto aG
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iu
	if iu != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aG:
	iv = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iv {
		goto aH
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = iw
	if iw != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aH:
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[230])))
	a3 = Fn5243(m, qB)
	a = m.M
	if a3 == 0 {
		l = 1
		n = 253
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = a3
	V = m.Env.PyTuple_FromArray(m, r+48, int32(1))
	a = m.M
	if V == 0 {
		jE = 253
		jF = a3
		jG = 0
		goto bQ
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ix {
		goto aI
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iy
	if iy != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aI:
	iz = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iz {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = iz + 1
c8:
	b5 = 253
	p = Fn5244(m, V)
	a = m.M
	if p == 0 {
		J = b5
		K = V
		L = V
		N = 0
		goto d
	}
	iA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iA {
		goto aJ
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iB
	if iB != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aJ:
	iC = 0
	u = Fn5245(m, p)
	a = m.M
	if u == 0 {
		iD = 0
		d = b5
		b = V
		e = iD
		f = p
		g = iD
		h = iC
		goto a
	}
	cH = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[258])))
	qC = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[169])))
	qD = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[259])))
	i = Fn5240(m, u, p, iE, iE, qC, qD)
	a = m.M
	if i == 0 {
		d = b5
		b = V
		e = u
		f = p
		g = 0
		h = iC
		goto a
	}
	if p == V {
		goto c9
	}
	iF = 0
	qE = m.G1
	qF = m.Env.PyDict_SetItemString(m, i, qE+83216, V)
	a = m.M
	if qF < iF {
		d = b5
		b = V
		e = u
		f = p
		g = i
		h = iF
		goto a
	}
c9:
	iG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iG {
		goto aK
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iH
	if iH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aK:
	iI = 0
	x = m.Env.PyList_New(m, iI)
	a = m.M
	if x == 0 {
		E = 253
		F = u
		G = p
		H = i
		I = iI
		goto e
	}
	qG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qH = m.G9
	iJ = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[260])))
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[172])))
	if qG != qH {
		goto da
	}
	qI = m.Env.PyDict_SetItem(m, i, iL, iK)
	a = m.M
	iM = qI
db:
	cI = 0
	if cI <= iM {
		goto dc
	}
	d = 270
	b = x
	e = u
	f = p
	g = i
	h = cI
	goto a
da:
	qJ = m.Env.PyObject_SetItem(m, i, iL, iK)
	a = m.M
	iM = qJ
	goto db
dc:
	iN = 272
	bB = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[261])))
	qL = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[169])))
	qM = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[152])))
	qN = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[262])))
	ab = Fn5241(m, bB+697504, qK, qL, qM, qN)
	a = m.M
	if ab == 0 {
		d = iN
		b = x
		e = u
		f = p
		g = i
		h = cI
		goto a
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	qP = m.Env.PyList_Append(m, x, ab)
	a = m.M
	qQ = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = cJ
	iO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < iO {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = iO + 1
dd:
	qR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	qS = m.G9
	qT = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[176])))
	if qR != qS {
		goto de
	}
	qU = m.Env.PyDict_SetItem(m, i, iP, ab)
	a = m.M
	iQ = qU
df:
	if 0 <= iQ {
		goto dg
	}
	d = iN
	b = x
	e = u
	f = p
	g = i
	h = ab
	goto a
de:
	qV = m.Env.PyObject_SetItem(m, i, iP, ab)
	a = m.M
	iQ = qV
	goto df
dg:
	iR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iR {
		goto aL
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iS
	if iS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aL:
	iT = 279
	bC = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[263])))
	qX = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[169])))
	qY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[152])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[264])))
	aD = Fn5241(m, bC+697520, qW, qX, qY, qZ)
	a = m.M
	if aD == 0 {
		z = iT
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	q0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q2 = m.G9
	q3 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[265])))
	if q1 != q2 {
		goto dh
	}
	q4 = m.Env.PyDict_SetItem(m, i, iU, aD)
	a = m.M
	iV = q4
di:
	if iV < 0 {
		d = iT
		b = x
		e = u
		f = p
		g = i
		h = aD
		goto a
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iW {
		goto aM
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iX
	if iX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aM:
	iY = 297
	bD = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[266])))
	q7 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[169])))
	q8 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[152])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[267])))
	aE = Fn5241(m, bD+697536, q6, q7, q8, q9)
	a = m.M
	if aE == 0 {
		z = iY
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	ra = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	rb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rc = m.G9
	rd = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[268])))
	if rb != rc {
		goto dj
	}
	re = m.Env.PyDict_SetItem(m, i, iZ, aE)
	a = m.M
	i0 = re
dk:
	if i0 < 0 {
		d = iY
		b = x
		e = u
		f = p
		g = i
		h = aE
		goto a
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < i1 {
		goto aN
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = i2
	if i2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	i3 = 313
	bE = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[269])))
	rh = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[169])))
	ri = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[152])))
	rj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[270])))
	aF = Fn5241(m, bE+697552, rg, rh, ri, rj)
	a = m.M
	if aF == 0 {
		z = i3
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	rk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	rl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rm = m.G9
	rn = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[214])))
	if rl != rm {
		goto dl
	}
	ro = m.Env.PyDict_SetItem(m, i, i4, aF)
	a = m.M
	i5 = ro
dm:
	if i5 < 0 {
		d = i3
		b = x
		e = u
		f = p
		g = i
		h = aF
		goto a
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < i6 {
		goto aO
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = i7
	if i7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aO:
	i8 = 316
	bF = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[271])))
	rr = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[169])))
	rs = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[152])))
	rt = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[272])))
	ag = Fn5241(m, bF+697568, rq, rr, rs, rt)
	a = m.M
	if ag == 0 {
		z = i8
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	ru = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	rv = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(ag)+64)) = cK
	i9 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < i9 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = i9 + 1
dn:
	rw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rx = m.G9
	ry = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[273])))
	if rw != rx {
		goto do
	}
	rz = m.Env.PyDict_SetItem(m, i, ja, ag)
	a = m.M
	jb = rz
dp:
	if jb < 0 {
		d = i8
		b = x
		e = u
		f = p
		g = i
		h = ag
		goto a
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jc {
		goto aP
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jd
	if jd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	je = 332
	bG = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[274])))
	rC = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[169])))
	rD = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[152])))
	rE = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[275])))
	ah = Fn5241(m, bG+697584, rB, rC, rD, rE)
	a = m.M
	if ah == 0 {
		z = je
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	rF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	rG = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(ah)+64)) = cL
	jf = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jf {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = jf + 1
dq:
	rH = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rI = m.G9
	rJ = m.G1
	jg = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[208])))
	if rH != rI {
		goto dr
	}
	rK = m.Env.PyDict_SetItem(m, i, jg, ah)
	a = m.M
	jh = rK
ds:
	if jh < 0 {
		d = je
		b = x
		e = u
		f = p
		g = i
		h = ah
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ji {
		goto aQ
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jj
	if jj != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aQ:
	jk = 336
	bH = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[276])))
	rN = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[169])))
	rO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[152])))
	rP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[277])))
	aG = Fn5241(m, bH+697600, rM, rN, rO, rP)
	a = m.M
	if aG == 0 {
		z = jk
		A = x
		B = u
		C = p
		D = i
		goto c
	}
	rQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	rR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	rS = m.G9
	rT = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[211])))
	if rR != rS {
		goto dt
	}
	rU = m.Env.PyDict_SetItem(m, i, jl, aG)
	a = m.M
	jm = rU
du:
	if jm < 0 {
		d = jk
		b = x
		e = u
		f = p
		g = i
		h = aG
		goto a
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jn {
		goto aR
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jo
	if jo != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aR:
	rW = m.G1
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[258])))
	aH = Fn5242(m, u, rX, p, i)
	a = m.M
	if aH != 0 {
		goto dv
	}
	z = 253
	A = x
	B = u
	C = p
	D = i
	goto c
dh:
	q5 = m.Env.PyObject_SetItem(m, i, iU, aD)
	a = m.M
	iV = q5
	goto di
dj:
	rf = m.Env.PyObject_SetItem(m, i, iZ, aE)
	a = m.M
	i0 = rf
	goto dk
dl:
	rp = m.Env.PyObject_SetItem(m, i, i4, aF)
	a = m.M
	i5 = rp
	goto dm
do:
	rA = m.Env.PyObject_SetItem(m, i, ja, ag)
	a = m.M
	jb = rA
	goto dp
dr:
	rL = m.Env.PyObject_SetItem(m, i, jg, ah)
	a = m.M
	jh = rL
	goto ds
dt:
	rV = m.Env.PyObject_SetItem(m, i, jl, aG)
	a = m.M
	jm = rV
	goto du
dv:
	rY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	Fn5246(m, x, aH)
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jp {
		goto aS
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jq
	if jq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aS:
	jr = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[152])))
	r0 = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[258])))
	r1 = m.Env.PyDict_SetItem(m, rZ, r0, aH)
	a = m.M
	if !(0 <= r1) {
		E = 253
		F = u
		G = p
		H = i
		I = aH
		goto e
	}
	js = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < js {
		goto aT
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jt
	if jt != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aT:
	ju = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ju {
		goto aU
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jv
	if jv != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aU:
	jw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jw {
		goto aV
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jx
	if jx != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aV:
	jy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jy {
		goto aW
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jz
	if jz != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aW:
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		goto f
	}
	jA = 0
	jB = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[152])))
	r3 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[278])))
	r4 = m.Env.PyDict_SetItem(m, r2, r3, a4)
	a = m.M
	if !(jA <= r4) {
		aR = 1
		aS = a4
		aT = 0
		aU = jA
		goto j
	}
	jC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jC {
		goto g
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jD
	if jD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	goto g
a1:
	sc = m.Env.PyErr_Occurred(m)
	a = m.M
	if sc != 0 {
		goto g
	}
	sd = m.G1
	se = m.G3
	sf = *(*int32)(unsafe.Add(a, uint32(se)))
	m.Env.PyErr_SetString(m, sf, sd+16596)
	a = m.M
	goto g
a3:
	j0 = 0
	goto a4
}
func Fn5586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, ai, b4, N, O, aj, P, ak, Q, b5, b6, al, b7, am, b8 int32
	var an, R, b9, D, ca, cb, cc, E, ao, ap, F, aq, S, T, ar, cd int32
	var as, ce, at, G, j, cf, cg, ch, r, ci, au, av, aw, cj, ck, cl int32
	var H, ax, ay, az, d, aA, aB, aC, I, U, cm, cn, co, aD, aE, cp int32
	var cq, e, aF, aG, aH, aI, cr, cs, J, aJ, V, aK, aL, aM, aN, aO int32
	var k, ct, aP, cu, aQ, cv, cw, aR, aS, aT, l, cx, aU, cy, aV, cz int32
	var cA, aW, aX, aY, aZ, cB, W, cC, w, a0, a1, cD, cE, cF, a2, g int32
	var cG, cH, X, Y, a3, a4, a5, a6, a7, s, x, a8, Z, f, a9, ba int32
	var bb, bc, cI, cJ, cK, cL, bd, be, bf, bg, cM, bh, cN, aa, cO, y int32
	var bi, bj, cP, cQ, cR, bk, cS, ab, cT, z, bl, bm, cU, cV, cW, bn int32
	var h, cX, cY, ac, ad, bo, bp, bq, br, bs, t, A, bt, ae, n, bu int32
	var bv, bw, bx, cZ, by, c0, bz, c1, c2, bA, bB, bC, i, c3, c4, af int32
	var ag, bD, bE, bF, bG, bH, u, B, bI, ah, o, bJ, bK, bL, bM, c5 int32
	var bN, c6, bO, c7, c8, bP, bQ, bR, bS, bT, bU, bV, p, q, bW, bX int32
	var c, bY, v, K, bZ, b0, L, b1, b2, C int32
	var c9 int64
	_, _, _ = cc, ci, cl
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	c9 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[280])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	if l3 == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto g
	}
	if N == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 81865
	ci = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	au = r + 5792
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	if l2 < 1 {
		goto Q
	}
	av = 2
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	if l2 < 1 {
		goto S
	}
	aw = r + 24710
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, r+98279, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	az = m.G1
	Fn5456(m, az+80659, 61, az+939)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		C = v
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		C = v
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		C = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = v
	goto d
a:
	bY = m.G1
	Fn5456(m, bY+80659, c, bY+939)
	a = m.M
	v = 0
	goto i
U:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aB = b + 68
	aC = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[281])))
	U = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[282])))
	if U != cm {
		goto W
	}
	aD = 24
X:
	aE = *(*int32)(unsafe.Add(a, uint32(I+aD)))
	if aE == 0 {
		goto r
	}
	cp = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, aB, -2147483646, 0)
	a = m.M
	e = cp
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aH = 62
	if e == 0 {
		c = aH
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	J = m.Env.PyObject_VectorcallMethod(m, cs, b+64, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto k
	}
	V = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		aL = V
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK
aa:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if J == 0 {
		c = aH
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto ab
	}
	c = 63
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto U
	}
	cf = m.G1
	cg = m.G6
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.Env.PyErr_SetString(m, ch, cf+46286)
	a = m.M
	c = 62
	goto a
o:
	switch l2 + -1 {
	case 0:
		S = 0
		goto u
	case 1:
		goto ac
	default:
		goto N
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
p:
	Q = 0
	b5 = m.G1
	b6 = Fn5575(m, l3, l1+l2<<2, b+64, Q, b+56, l2, N, b5+81865, Q)
	a = m.M
	if b6 < Q {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al != 0 {
		R = al
		goto ad
	}
	b7 = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < am {
		goto ae
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = am + 1
ae:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	R = an
ad:
	if l2 != 0 {
		G = R
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b9 != 0 {
		G = R
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 98896
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, D+98279, b+32)
	a = m.M
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	goto p
M:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto q
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	if S != 0 {
		G = S
		goto e
	}
	cd = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < as {
		goto ai
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = as + 1
ai:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	G = at
	goto e
ac:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	S = F
	goto u
O:
	au = r + 6863
	goto P
Q:
	av = 1
	goto R
S:
	aw = r + 98896
	goto T
r:
	cq = m.Env.PyObject_VectorcallDict(m, I, aB, int32(-2147483646), int32(0))
	a = m.M
	e = cq
	goto Y
W:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if cn&8 == 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aD = co
	goto X
ab:
	ct = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[284])))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if aQ == 0 {
		goto ak
	}
	cv = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, d, aP, k)
	a = m.M
	aR = cv
al:
	if 0 <= aR {
		goto am
	}
	p = 63
	q = k
f:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		c = p
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = p
	goto a
ak:
	cw = m.Env.PyObject_SetAttr(m, d, aP, k)
	a = m.M
	aR = cw
	goto al
am:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		c = 64
		goto a
	}
	cx = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[285])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if aV == 0 {
		goto an
	}
	cz = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, d, aU, l)
	a = m.M
	aW = cz
ao:
	if 0 <= aW {
		goto ap
	}
	p = 64
	q = l
	goto f
an:
	cA = m.Env.PyObject_SetAttr(m, d, aU, l)
	a = m.M
	aW = cA
	goto ao
ap:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto w
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aZ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[286])))
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[287])))
	cC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cB, W, cC)
	a = m.M
	if w == 0 {
		goto aq
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		g = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a0 + 1
	g = w
x:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cH = m.G43
	if cG == cH {
		goto ar
	}
	a7 = -2147483648
	s = 0
	x = g
	a8 = b + 68
as:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	f = Fn5445(m, x, a8, a7, Z)
	a = m.M
	if s == Z {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if f != 0 {
		goto at
	}
	c = 65
	goto a
aq:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto z
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, a1, cE)
	a = m.M
	if cF != 0 {
		goto au
	}
	c = 65
	goto a
z:
	a2 = Fn5459(m, W)
	a = m.M
	if a2 != 0 {
		g = a2
		goto x
	}
	c = 65
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ar:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a3 + 1
av:
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a4 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 + 1
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a7 = 1
	s = Y
	x = X
	a8 = b + 64
	goto as
at:
	cI = m.G31
	if f == cI {
		goto B
	}
	cJ = m.G30
	if f == cJ {
		goto B
	}
	cK = m.G5
	if f != cK {
		goto ax
	}
B:
	cL = m.G31
	be = base.B2i32(f == cL)
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cM = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[286])))
	if be == 0 {
		goto az
	}
	cN = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[288])))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bh, aa, cO)
	a = m.M
	if y == 0 {
		goto aA
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bi {
		i = y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bi + 1
	i = y
D:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c4 = m.G43
	if c3 == c4 {
		goto aB
	}
	bH = -2147483648
	u = 0
	B = i
	bI = b + 68
aC:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	o = Fn5445(m, B, bI, bH, ah)
	a = m.M
	if u == ah {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto E
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if o != 0 {
		goto aD
	}
	c = 66
	goto a
ax:
	bd = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bd {
		be = bd
		goto ay
	}
	p = 65
	q = f
	goto f
b:
	bT = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
		v = bT
		goto i
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU + 1
	v = bV
	goto i
F:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto b
az:
	cS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[289])))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bh, ab, cT)
	a = m.M
	if z == 0 {
		goto aE
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		h = z
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bl + 1
	h = z
G:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cY = m.G43
	if cX == cY {
		goto aF
	}
	bs = -2147483648
	t = 0
	A = h
	bt = b + 68
aG:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	n = Fn5445(m, A, bt, bs, ae)
	a = m.M
	if t == ae {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if n != 0 {
		goto aH
	}
	c = 68
	goto a
aA:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto I
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bj, cQ)
	a = m.M
	if cR != 0 {
		goto aI
	}
	c = 66
	goto a
I:
	bk = Fn5459(m, aa)
	a = m.M
	if bk != 0 {
		i = bk
		goto D
	}
	c = 66
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aE:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto J
	}
	cU = m.G11
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, bm, cV)
	a = m.M
	if cW != 0 {
		goto aJ
	}
	c = 68
	goto a
J:
	bn = Fn5459(m, ab)
	a = m.M
	if bn != 0 {
		h = bn
		goto G
	}
	c = 68
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aF:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bo + 1
aK:
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bp + 1
aL:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bs = 1
	t = ad
	A = ac
	bt = b + 64
	goto aG
aH:
	cZ = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[290])))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if bz == 0 {
		goto aM
	}
	c1 = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, d, by, n)
	a = m.M
	bA = c1
aN:
	if 0 <= bA {
		goto aO
	}
	p = 68
	q = n
	goto f
aM:
	c2 = m.Env.PyObject_SetAttr(m, d, by, n)
	a = m.M
	bA = c2
	goto aN
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto b
	}
	bS = n
	goto F
aB:
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bD + 1
aP:
	bE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bE {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bE + 1
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	bH = 1
	u = ag
	B = af
	bI = b + 64
	goto aC
aD:
	c5 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[290])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(c6)+76))
	if bO == 0 {
		goto aR
	}
	c7 = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, d, bN, o)
	a = m.M
	bP = c7
aS:
	if 0 <= bP {
		goto aT
	}
	p = 66
	q = o
	goto f
aR:
	c8 = m.Env.PyObject_SetAttr(m, d, bN, o)
	a = m.M
	bP = c8
	goto aS
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto b
	}
	bS = o
	goto F
}
func Fn7651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var fM, nQ, b, nR, fN, nS, fO, nT, nU, A, de, nV, fP, nW, fQ, nX int32
	var nY, e, nZ, fR, n0, fS, n1, n2, f, af, n3, n4, G, n5, n6, n7 int32
	var n8, fT, fU, fV, aH, fW, n9, fX, oa, fY, ob, oc, F, od, oe, of int32
	var og, fZ, f0, f1, aI, f2, oh, f3, oi, f4, oj, ok, aJ, ol, om, aq int32
	var Q, f5, f6, ce, df, d, on, oo, op, oq, f7, f8, f9, or, ga, os int32
	var gb, ot, ou, aK, er, ov, aL, gc, ow, ox, dg, gd, ge, gf, gg, gh int32
	var gi, gj, gk, c, oy, oz, oA, oB, gl, gm, gn, cf, oC, gp, oD, gq int32
	var oE, oF, R, bc, oG, oH, oI, oJ, gr, gs, dh, gt, gu, gv, oK, di int32
	var oL, gw, oM, oN, n, es, gx, gy, oO, oP, oQ, oR, gz, gA, gB, oS int32
	var et, gC, gD, gE, dj, gF, oT, gG, gH, cg, oU, oV, gI, gJ, gK, gL int32
	var oW, oX, bd, gM, gN, dk, gO, oY, oZ, eu, gP, dl, gQ, ag, o0, gR int32
	var o1, o2, ah, gS, o3, o4, o5, o6, gT, gU, o7, dm, gV, gW, gX, ev int32
	var o8, gY, o9, gZ, pa, pb, be, g0, g1, pc, g2, ew, g3, g4, ex, g5 int32
	var g6, g7, g8, pd, ai, pe, g9, pf, pg, ph, pi, X, ha, hb, hc, hd int32
	var pj, he, pk, hf, pl, pm, bf, hg, hh, hi, pn, hj, po, ey, pp, ch int32
	var hk, hl, pq, pr, ps, hm, pt, hn, pu, ho, pv, pw, ez, aj, dn, bg int32
	var hp, hq, do, hr, px, py, eA, hs, ht, aM, pz, pA, bh, hu, hv, dp int32
	var hw, pB, pC, eB, hx, eC, hy, Y, ar, as, hz, hA, hB, hC, hD, ci int32
	var cj, ck, cl, dq, aN, hE, pD, cm, pE, pF, pG, pH, pI, Z, hF, hG int32
	var pJ, pK, eD, pL, pM, pN, hH, cn, hI, hJ, hK, hL, hM, at, pO, pP int32
	var eE, S, dr, hN, hO, pQ, pR, pS, pT, eF, hP, hQ, aa, hR, hS, hT int32
	var hU, pU, eG, pV, co, hV, hW, hX, pW, pX, pY, hY, hZ, h0, h1, ds int32
	var h2, pZ, h3, h4, aO, p0, p1, h5, h6, h7, h8, aP, h9, p2, cp, p3 int32
	var p4, p5, p6, p7, T, cq, ia, ib, ic, id, ie, ig, p8, p9, ih, ii int32
	var ij, aQ, ik, il, qa, eH, dt, im, B, qb, du, in, io, ip, cr, cs int32
	var ct, cu, cv, dv, I, eI, qc, iq, ir, qd, qe, qf, qg, qh, qi, qj int32
	var qk, ql, qm, qn, dw, qo, eJ, dx, is, H, qp, dy, it, iu, iv, iw int32
	var ix, cw, J, eK, qq, iy, iz, qr, qs, qt, qu, qv, qw, qx, qy, qz int32
	var qA, qB, dz, iA, iB, iC, iD, qC, eL, dA, iE, L, qD, dB, iF, iG int32
	var bi, K, eM, qE, iH, iI, qF, qG, qH, qI, qJ, qK, qL, qM, qN, qO int32
	var qP, dC, qQ, dD, eN, iJ, U, qR, dE, iK, iL, N, eO, qS, iM, qT int32
	var qU, qV, qW, qX, qY, qZ, q0, q1, q2, q3, dF, eP, eQ, eR, eS, eT int32
	var iN, iO, eU, iP, iQ, q4, iR, cx, q5, q6, q7, q8, iS, dG, dH, dI int32
	var iT, iU, iV, iW, iX, iY, iZ, i0, i1, eV, i2, i3, cy, au, ak, eW int32
	var q9, i4, ra, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, dJ, aR, i5 int32
	var eX, i6, i7, i8, i9, ja, jb, jc, eY, jd, je, dK, jf, dL, jg, rl int32
	var rm, eZ, jh, ji, jj, dM, dN, dO, dP, dQ, dR, dS, av, aw, ax, ay int32
	var az, g, h, i, j, k, rn, jk, ro, jl, rp, rq, aS, jm, jn, e0 int32
	var rr, rs, jo, rt, jp, ru, rv, ab, jq, jr, e1, rw, js, rx, ry, rz int32
	var rA, rB, rC, rD, rE, rF, rG, rH, rI, cz, aA, e2, jt, ju, jv, jw int32
	var rJ, rK, rL, jx, jy, jz, dT, jA, jB, bj, e3, rM, jC, rN, rO, rP int32
	var rQ, rR, rS, rT, rU, rV, rW, rX, cA, rY, rZ, bk, jD, jE, dU, jF int32
	var r0, r1, e4, jG, jH, e5, jI, r2, r3, bl, e6, jJ, jK, jL, jM, jN int32
	var jO, dV, jP, dW, jQ, r4, r5, e7, jR, jS, jT, jU, l, aB, r6, r7 int32
	var jV, r8, jW, r9, jX, sa, sb, dX, jY, aC, e8, jZ, j0, e9, sc, j1 int32
	var sd, se, sf, sg, sh, si, sj, sk, sl, sm, sn, cB, j2, fa, j3, so int32
	var sp, bm, fb, j4, j5, j6, j7, j8, j9, ka, sq, sr, al, fc, kb, kc int32
	var kd, ke, dY, kf, ss, st, kg, kh, su, sv, sw, sx, ki, kj, kk, dZ int32
	var kl, sy, d0, km, sz, sA, d1, kn, sB, fd, ko, fe, sC, sD, kp, sE int32
	var kq, sF, sG, am, kr, ks, kt, sH, ff, sI, cC, ku, kv, sJ, sK, sL int32
	var kw, bn, sM, sN, sO, kx, an, d2, ky, kz, kA, kB, kC, kD, fg, kE int32
	var d3, kF, sP, sQ, kG, kH, sR, kI, sS, kJ, sT, sU, bo, kK, kL, sV int32
	var sW, kM, sX, kN, sY, sZ, aT, kO, kP, kQ, D, kR, s0, fh, s1, cD int32
	var kS, kT, s2, s3, s4, kU, O, s5, s6, s7, kV, kW, s8, kX, kY, s9 int32
	var ta, tb, kZ, tc, k0, k1, td, te, tf, tg, E, k2, k3, k4, k5, fi int32
	var k6, bp, k7, k8, k9, la, lb, lc, ld, le, th, fj, ao, lf, cE, C int32
	var ti, lg, tj, lh, tk, tl, aU, li, lj, lk, aD, ll, lm, tm, fk, tn int32
	var cF, ln, lo, to, tp, tq, lp, aV, lq, cG, lr, ls, tr, ts, P, lt int32
	var lu, lv, lw, fl, lx, ly, lz, tt, tu, lA, tv, tw, tx, ty, lB, d4 int32
	var lC, tz, tA, lD, lE, tB, lF, tC, lG, tD, tE, V, tF, tG, tH, tI int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, tJ, lP, tK, lQ, tL, tM, aW, tN int32
	var tO, lR, lS, lT, tP, tQ, tR, ap, fm, lU, lV, lW, lX, d5, lY, tS int32
	var tT, lZ, l3, W, l4, l5, tU, tV, ac, l6, l7, tW, tX, ad, l8, fn int32
	var l9, ma, mb, mc, tY, tZ, md, t0, t1, t2, t3, t4, me, t5, mf, t6 int32
	var t7, aX, mg, t8, t9, aY, mh, ua, ub, d6, d7, mi, mj, mk, ml, mm int32
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, fo, bq, br, bs, bt int32
	var fp, fq, fr, fs, d8, d9, ea, eb, ft, fu, fv, fw, fx, my, mz, mA int32
	var mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, ec, aE, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, m1, m2, m3, m4, m5, m6, m7, bF, m8 int32
	var m9, na, nb, nc, nd, ne, nf, ng, aF, ed, ee, ef, eg, eh, ei, ej int32
	var ek, el, em, en, eo, ep, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, nh, ni, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, nj, nk, cT int32
	var cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, nl, nm, c4, c5, c6, c7, c8, c9, da, db, dc int32
	var dd, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, aG, nn, ae int32
	var o, p, q, r, s, t, u, v, w, x, y, z, eq, no, np, nq int32
	var fK, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, nr, ns, nt, nu int32
	var nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK int32
	var nL, nM, nN, nO int32
	var nP, fL int64
	_, _, _, _, _ = oU, pP, p0, ty, t3
	fM = 0
	nQ = m.G0
	b = nQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fM
	nR = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[291])))
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if fO == fM {
		goto ci
	}
	nT = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, l0, fN)
	a = m.M
	A = nT
cj:
	de = 0
	if A != 0 {
		goto ck
	}
	nn = 484
cl:
	ae = 0
	o = de
	p = nn
	q = ae
	r = ae
	s = ae
	t = ae
	u = ae
	v = ae
	w = ae
	x = ae
	y = ae
	z = ae
a:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if eq == 0 {
		goto A
	}
	no = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < no {
		goto A
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = np
	if np != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
A:
	nq = m.G1
	Fn7465(m, nq+64892, p, nq+1473)
	a = m.M
	fK = 0
	b3 = o
	b4 = q
	b5 = r
	b6 = s
	b7 = t
	b8 = u
	b9 = v
	ca = w
	cb = x
	cc = y
	cd = z
ah:
	if A == 0 {
		goto B
	}
	nr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nr {
		goto B
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ns
	if ns != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	if b4 == 0 {
		goto C
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nt {
		goto C
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nu
	if nu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
C:
	if b5 == 0 {
		goto D
	}
	nv = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nv {
		goto D
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = nw
	if nw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
D:
	if cd == 0 {
		goto E
	}
	nx = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < nx {
		goto E
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ny
	if ny != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
E:
	if cc == 0 {
		goto F
	}
	nz = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nz {
		goto F
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = nA
	if nA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
F:
	if cb == 0 {
		goto G
	}
	nB = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < nB {
		goto G
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = nC
	if nC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
G:
	if b3 == 0 {
		goto H
	}
	nD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < nD {
		goto H
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nE
	if nE != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
H:
	if b6 == 0 {
		goto I
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < nF {
		goto I
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = nG
	if nG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
I:
	if b7 == 0 {
		goto J
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < nH {
		goto J
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = nI
	if nI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
J:
	if b8 == 0 {
		goto K
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < nJ {
		goto K
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = nK
	if nK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
K:
	if b9 == 0 {
		goto L
	}
	nL = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < nL {
		goto L
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = nM
	if nM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
L:
	if ca == 0 {
		goto M
	}
	nN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nN {
		goto M
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = nO
	if nO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
M:
	m.G0 = b + 80
	return fK
ci:
	nU = m.Env.PyObject_GetAttr(m, l0, fN)
	a = m.M
	A = nU
	goto cj
ck:
	nV = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[292])))
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(nW)+72))
	if fQ == 0 {
		goto cm
	}
	nX = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, l0, fP)
	a = m.M
	e = nX
cn:
	if e != 0 {
		goto co
	}
	nn = 485
	goto cl
cm:
	nY = m.Env.PyObject_GetAttr(m, l0, fP)
	a = m.M
	e = nY
	goto cn
co:
	nZ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[293])))
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if fS == 0 {
		goto cp
	}
	n1 = m.T0[fS].(func(*base.Module, int32, int32) int32)(m, l0, fR)
	a = m.M
	f = n1
cq:
	if f != 0 {
		goto cr
	}
	af = 0
	o = de
	p = 486
	q = e
	r = af
	s = af
	t = af
	u = af
	v = af
	w = af
	x = af
	y = af
	z = af
	goto a
cp:
	n2 = m.Env.PyObject_GetAttr(m, l0, fR)
	a = m.M
	f = n2
	goto cq
cr:
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[294])))
	G = Fn7652(m, A, n4)
	a = m.M
	if G != 0 {
		goto cs
	}
	fJ = 488
ai:
	aG = 0
	o = de
	p = fJ
	q = e
	r = f
	s = aG
	t = aG
	u = aG
	v = aG
	w = aG
	x = aG
	y = aG
	z = aG
	goto a
cs:
	n5 = m.G31
	if G == n5 {
		goto aj
	}
	n6 = m.G30
	if G == n6 {
		goto aj
	}
	n7 = m.G5
	if G != n7 {
		goto ct
	}
aj:
	n8 = m.G31
	fV = base.B2i32(G == n8)
cu:
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	if fV == 0 {
		goto cv
	}
	if 1073741823 < aH {
		goto ak
	}
	fW = aH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fW
	if fW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ak:
	n9 = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[296])))
	oa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if fY == 0 {
		goto cw
	}
	ob = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, l1, fX)
	a = m.M
	F = ob
cx:
	if F != 0 {
		goto cy
	}
	fJ = 489
	goto ai
N:
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	o = fy
	p = fz
	q = e
	r = f
	s = fA
	t = fB
	u = fC
	v = fD
	w = fE
	x = fF
	y = fG
	z = fH
	goto a
h:
	o = c5
	p = c6
	q = e
	r = f
	s = c7
	t = c8
	u = c9
	v = da
	w = db
	x = dc
	y = dd
	z = c4
	goto a
p:
	nl = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < nl {
		c4 = bS
		c5 = bT
		c6 = bU
		c7 = bV
		c8 = bW
		c9 = bX
		da = bY
		db = bZ
		dc = b0
		dd = b1
		goto h
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = nm
	if nm == 0 {
		fy = bT
		fz = bU
		fA = bV
		fB = bW
		fC = bX
		fD = bY
		fE = bZ
		fF = b0
		fG = b1
		fH = bS
		fI = b2
		goto N
	}
	c4 = bS
	c5 = bT
	c6 = bU
	c7 = bV
	c8 = bW
	c9 = bX
	da = bY
	db = bZ
	dc = b0
	dd = b1
	goto h
q:
	if c3 == 0 {
		c4 = cT
		c5 = cU
		c6 = cV
		c7 = cW
		c8 = cX
		c9 = cY
		da = cZ
		db = c0
		dc = c1
		dd = c2
		goto h
	}
	bS = cT
	bT = cU
	bU = cV
	bV = cW
	bW = cX
	bX = cY
	bY = cZ
	bZ = c0
	b0 = c1
	b1 = c2
	b2 = c3
	goto p
O:
	nj = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < nj {
		cT = cH
		cU = cJ
		cV = cK
		cW = cL
		cX = cM
		cY = cN
		cZ = cO
		c0 = cP
		c1 = cQ
		c2 = cR
		c3 = cS
		goto q
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = nk
	if nk != 0 {
		cT = cH
		cU = cJ
		cV = cK
		cW = cL
		cX = cM
		cY = cN
		cZ = cO
		c0 = cP
		c1 = cQ
		c2 = cR
		c3 = cS
		goto q
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	cT = cH
	cU = cJ
	cV = cK
	cW = cL
	cX = cM
	cY = cN
	cZ = cO
	c0 = cP
	c1 = cQ
	c2 = cR
	c3 = cS
	goto q
i:
	if bH == 0 {
		cT = bG
		cU = bI
		cV = bJ
		cW = bK
		cX = bL
		cY = bM
		cZ = bN
		c0 = bO
		c1 = bP
		c2 = bQ
		c3 = bR
		goto q
	}
	cH = bG
	cI = bH
	cJ = bI
	cK = bJ
	cL = bK
	cM = bL
	cN = bM
	cO = bN
	cP = bO
	cQ = bP
	cR = bQ
	cS = bR
	goto O
j:
	nh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nh {
		bG = aZ
		bH = a0
		bI = a1
		bJ = a2
		bK = a3
		bL = a4
		bM = a5
		bN = a6
		bO = a7
		bP = a8
		bQ = a9
		bR = bb
		goto i
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ni
	if ni != 0 {
		bG = aZ
		bH = a0
		bI = a1
		bJ = a2
		bK = a3
		bL = a4
		bM = a5
		bN = a6
		bO = a7
		bP = a8
		bQ = a9
		bR = bb
		goto i
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	bG = aZ
	bH = a0
	bI = a1
	bJ = a2
	bK = a3
	bL = a4
	bM = a5
	bN = a6
	bO = a7
	bP = a8
	bQ = a9
	bR = bb
	goto i
P:
	if eo == 0 {
		bG = ed
		bH = ee
		bI = ef
		bJ = eg
		bK = eh
		bL = ei
		bM = ej
		bN = ek
		bO = el
		bP = em
		bQ = en
		bR = ep
		goto i
	}
	aZ = ed
	a0 = ee
	a1 = ef
	a2 = eg
	a3 = eh
	a4 = ei
	a5 = ej
	a6 = ek
	a7 = el
	a8 = em
	a9 = en
	ba = eo
	bb = ep
	goto j
al:
	aF = 0
	ed = nc
	ee = nd
	ef = aF
	eg = ne
	eh = aF
	ei = aF
	ej = aF
	ek = aF
	el = aF
	em = aF
	en = aF
	eo = nf
	ep = ng
	goto P
am:
	nb = 0
	nc = m8
	nd = nb
	ne = m9
	nf = na
	ng = nb
	goto al
ct:
	fT = 0
	fU = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if fT <= fU {
		fV = fU
		goto cu
	}
	m8 = fT
	m9 = 488
	na = G
	goto am
b:
	on = m.G31
	if d == on {
		goto an
	}
	oo = m.G30
	if d == oo {
		goto an
	}
	op = m.G5
	if d != op {
		goto cz
	}
an:
	oq = m.G31
	f9 = base.B2i32(d == oq)
cA:
	if f9 == 0 {
		goto r
	}
	or = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[298])))
	os = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if gb == 0 {
		goto cB
	}
	ot = m.T0[gb].(func(*base.Module, int32, int32) int32)(m, l0, ga)
	a = m.M
	aK = ot
cC:
	if aK != 0 {
		goto cD
	}
	m3 = de
	m4 = 492
cE:
	m5 = m3
	m6 = m4
	m7 = 0
cF:
	bF = 0
	o = m5
	p = m6
	q = e
	r = f
	s = m7
	t = bF
	u = bF
	v = bF
	w = bF
	x = bF
	y = bF
	z = d
	goto a
Q:
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
	d = df
	goto b
cy:
	od = m.G31
	if F == od {
		goto ao
	}
	oe = m.G30
	if F == oe {
		goto ao
	}
	of = m.G5
	if F != of {
		goto cG
	}
ao:
	og = m.G31
	f1 = base.B2i32(F == og)
cH:
	aI = *(*int32)(unsafe.Add(a, uint32(F)))
	if f1 == 0 {
		goto cI
	}
	if 1073741823 < aI {
		goto ap
	}
	f2 = aI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = f2
	if f2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ap:
	oh = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[299])))
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if f4 == 0 {
		goto cJ
	}
	oj = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, l1, f3)
	a = m.M
	aJ = oj
cK:
	if aJ != 0 {
		goto cL
	}
	fJ = 490
	goto ai
cv:
	if 1073741823 < aH {
		d = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aH + 1
	if aH == 1073741823 {
		d = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aH
	if aH == 0 {
		df = G
		goto Q
	}
	d = G
	goto b
cw:
	oc = m.Env.PyObject_GetAttr(m, l1, fX)
	a = m.M
	F = oc
	goto cx
cG:
	fZ = 0
	f0 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if fZ <= f0 {
		f1 = f0
		goto cH
	}
	m8 = fZ
	m9 = 489
	na = F
	goto am
cL:
	ol = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[294])))
	aq = Fn7652(m, aJ, om)
	a = m.M
	if aq != 0 {
		goto cM
	}
	Q = 0
	aZ = Q
	a0 = Q
	a1 = Q
	a2 = 490
	a3 = Q
	a4 = Q
	a5 = Q
	a6 = Q
	a7 = Q
	a8 = Q
	a9 = Q
	ba = aJ
	bb = Q
	goto j
cI:
	if 1073741823 < aI {
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aI + 1
	if aI == 1073741823 {
		d = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	if aI == 0 {
		df = F
		goto Q
	}
	d = F
	goto b
cJ:
	ok = m.Env.PyObject_GetAttr(m, l1, f3)
	a = m.M
	aJ = ok
	goto cK
cM:
	f5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f5 {
		goto aq
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f6
	if f6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aq:
	ce = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ce {
		d = aq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ce + 1
	if ce == 1073741823 {
		d = aq
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = ce
	if ce != 0 {
		d = aq
		goto b
	}
	df = aq
	goto Q
cz:
	f7 = 0
	f8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if f7 <= f8 {
		f9 = f8
		goto cA
	}
	m5 = 0
	m6 = 491
	m7 = f7
	goto cF
r:
	gk = 0
	c = m.Env.PyList_New(m, gk)
	a = m.M
	if c != 0 {
		goto cN
	}
	m3 = gk
	m4 = 494
	goto cE
cB:
	ou = m.Env.PyObject_GetAttr(m, l0, ga)
	a = m.M
	aK = ou
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = er
	ov = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[300])))
	if aL == er {
		gh = aK
		goto cO
	}
	gc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gc {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gc + 1
cP:
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[301])))
	dg = m.Env.PyObject_Vectorcall(m, ox, b+52, int32(-2147483648), aL)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gd {
		goto ar
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ge
	if ge != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ar:
	gf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gf {
		goto as
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gg
	if gg != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
as:
	if dg != 0 {
		goto cQ
	}
	gh = 0
cO:
	nc = d
	nd = 0
	ne = 492
	nf = gh
	ng = er
	goto al
cQ:
	gi = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gi {
		goto r
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = gj
	if gj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	goto r
cN:
	oy = m.G31
	if A == oy {
		goto at
	}
	oz = m.G30
	if A == oz {
		goto at
	}
	oA = m.G5
	if A != oA {
		goto cR
	}
at:
	oB = m.G31
	gn = base.B2i32(A == oB)
cS:
	if gn != 0 {
		goto cT
	}
	cf = 0
	g = cf
	h = cf
	i = cf
	j = cf
	k = cf
cU:
	rn = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[302])))
	ro = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(ro)+72))
	if jl == 0 {
		goto cV
	}
	rp = m.T0[jl].(func(*base.Module, int32, int32) int32)(m, l1, jk)
	a = m.M
	aS = rp
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	if aS != 0 {
		goto cX
	}
	mA = g
	mB = 517
	mC = h
	mD = i
	mE = j
	mF = k
cY:
	mG = 0
	o = mA
	p = mB
	q = e
	r = f
	s = mC
	t = mD
	u = mG
	v = mG
	w = mE
	x = mF
	y = c
	z = d
	goto a
f:
	m1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < m1 {
		goto au
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = m2
	if m2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
au:
	ed = d
	ee = bu
	ef = bv
	eg = bw
	eh = bx
	ei = by
	ej = bz
	ek = bA
	el = bB
	em = bC
	en = c
	eo = bD
	ep = bE
	goto P
av:
	ec = 0
	aE = mT
	bu = mU
	bv = ec
	bw = mV
	bx = ec
	by = ec
	bz = ec
	bA = mW
	bB = mX
	bC = mY
	bD = mZ
	bE = m0
	goto f
aw:
	mT = mM
	mU = mN
	mV = mO
	mW = 0
	mX = mP
	mY = mQ
	mZ = mR
	m0 = mS
	goto av
ax:
	mM = mH
	mN = mI
	mO = mJ
	mP = n
	mQ = 0
	mR = mK
	mS = mL
	goto aw
ay:
	mz = 0
	mA = au
	mB = 505
	mC = mz
	mD = mz
	mE = n
	mF = ak
	goto cY
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	g = av
	h = aw
	i = ax
	j = ay
	k = az
	goto cU
s:
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	av = dO
	aw = dP
	ax = dQ
	ay = dR
	az = dS
	goto c
cZ:
	jd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jd {
		goto az
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = je
	if je != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
az:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jf <= dL {
		goto aA
	}
	if dL <= jf>>1 {
		goto aA
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jg {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jg + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dL + 1
	rl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(rl+dL<<2))) = dK
c1:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jh = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if jh <= 1073741823 {
		goto c2
	}
	ji = 0
	av = au
	aw = ji
	ax = ji
	ay = n
	az = ak
	goto c
aB:
	eY = 0
	aE = i6
	bu = i7
	bv = i8
	bw = i9
	bx = eY
	by = eY
	bz = eY
	bA = eE
	bB = n
	bC = ja
	bD = jb
	bE = jc
	goto f
t:
	eW = *(*int32)(unsafe.Add(a, uint32(A)+4))
	q9 = m.G17
	if eW != q9 {
		goto c3
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i4 {
		aR = A
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = i4 + 1
	aR = A
aC:
	i5 = m.Env.PyObject_Format(m, ak, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i5
	if i5 != 0 {
		goto cZ
	}
	eX = 0
	i6 = aR
	i7 = eX
	i8 = au
	i9 = 505
	ja = ak
	jb = eX
	jc = eX
	goto aB
aD:
	cy = 0
	aZ = d
	a0 = U
	a1 = B
	a2 = 504
	a3 = cy
	a4 = cy
	a5 = cy
	a6 = cy
	a7 = n
	a8 = cy
	a9 = c
	ba = L
	bb = H
	goto j
aE:
	iN = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iN {
		goto aF
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iO
	if iO != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aF:
	eU = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eU
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = iQ
	q4 = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	iR = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	cx = 7
	q5 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	q6 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	q7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	q8 = *(*int32)(unsafe.Add(a, uint32(eU)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(eU)+16))
	dG = 25
	dH = 31
	dI = 2
	iT = *(*int32)(unsafe.Add(a, uint32(U)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(L)+16))
	iV = Fn7649(m, b+48, cx, q5+q6+q7+q8+3, iS<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(iS)>>(uint(dI)%32))&cx|(iT<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(iT)>>(uint(dI)%32))&cx|(iU<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(iU)>>(uint(dI)%32))&cx|(iR<<(uint(dG)%32)>>(uint(dH)%32)+int32(uint32(iR)>>(uint(dI)%32))&cx))))
	a = m.M
	if iV == 0 {
		goto aD
	}
	iW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iW {
		goto aG
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iX
	if iX != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aG:
	iY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iY {
		goto aH
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iZ
	if iZ != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	i0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i0 {
		goto aI
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i1
	if i1 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aI:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i2 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < i2 {
		goto aJ
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = i3
	if i3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	au = B
	ak = iV
	goto t
R:
	i6 = eP
	i7 = eQ
	i8 = B
	i9 = eR
	ja = 0
	jb = eS
	jc = eT
	goto aB
u:
	qD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(qD) < 2 {
		goto c4
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B)+20))
	iF = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < iF {
		K = dB
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = iF + 1
	K = dB
aK:
	eM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	qE = m.G17
	if eM != qE {
		goto c5
	}
	iH = *(*int32)(unsafe.Add(a, uint32(K)))
	if iH <= 1073741823 {
		goto c6
	}
	U = K
S:
	qR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(qR) < 4 {
		goto c7
	}
	dE = *(*int32)(unsafe.Add(a, uint32(B)+28))
	iK = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < iK {
		N = dE
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = iK + 1
	N = dE
aL:
	eO = *(*int32)(unsafe.Add(a, uint32(N)+4))
	qS = m.G17
	if eO != qS {
		goto c8
	}
	iM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iM {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = iM + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto aE
aM:
	if 1073741823 < eL {
		L = dA
		goto u
	}
	iE = eL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iE
	if iE != 0 {
		L = dA
		goto u
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	L = dA
	goto u
da:
	qC = *(*int32)(unsafe.Add(a, uint32(J)))
	eL = qC
	dA = dz
	goto aM
aN:
	iD = 0
	eP = iA
	eQ = iD
	eR = iB
	eS = iD
	eT = iC
	goto R
T:
	eK = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qq = m.G17
	if eK != qq {
		goto db
	}
	iy = *(*int32)(unsafe.Add(a, uint32(J)))
	if iy <= 1073741823 {
		goto dc
	}
	L = J
	goto u
aO:
	cw = 0
	bS = d
	bT = iv
	bU = iw
	bV = cw
	bW = cw
	bX = cw
	bY = cw
	bZ = n
	b0 = cw
	b1 = c
	b2 = ix
	goto p
U:
	eI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qc = m.G17
	if eI != qc {
		goto dd
	}
	iq = *(*int32)(unsafe.Add(a, uint32(I)))
	if iq <= 1073741823 {
		goto de
	}
	H = I
V:
	qp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(qp) < 3 {
		goto df
	}
	dy = *(*int32)(unsafe.Add(a, uint32(B)+24))
	it = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < it {
		J = dy
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = it + 1
	J = dy
	goto T
k:
	dv = 0
	o = ct
	p = cu
	q = e
	r = f
	s = cv
	t = dv
	u = dv
	v = dv
	w = n
	x = dv
	y = c
	z = d
	goto a
l:
	ct = cr
	cu = cs
	cv = 0
	goto k
dg:
	pO = m.G5
	pP = Fn7487(m, Z, pO, b+48)
	a = m.M
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(Z)+60)) = uint8(eE)
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if S != 0 {
		goto dh
	}
	dr = 0
	mT = Z
	mU = dr
	mV = 500
	mW = eE
	mX = n
	mY = dr
	mZ = dr
	m0 = dr
	goto av
W:
	hI = 500
	hJ = m.G1
	Fn7465(m, hJ+28802, hI, hJ+1473)
	a = m.M
	hK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < hK {
		cr = bc
		cs = hI
		goto l
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = hL
	hM = 500
	at = 0
	if hL == at {
		fy = at
		fz = hM
		fA = at
		fB = at
		fC = at
		fD = at
		fE = n
		fF = at
		fG = c
		fH = d
		fI = cn
		goto N
	}
	cr = at
	cs = hM
	goto l
aP:
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = n
	hE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hE {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hE + 1
di:
	pD = m.G2
	cm = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[305])))
	pF = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[306])))
	pG = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[307])))
	pH = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[308])))
	pI = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[309])))
	Z = Fn7654(m, pE, pD+4260, pF, aN, pG, pH, pI)
	a = m.M
	if Z == 0 {
		cn = aN
		goto W
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hF {
		goto aQ
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hG
	if hG != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aQ:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+60)))
	pK = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+60)) = uint8(pK)
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = eD
	if pJ == eD {
		goto dg
	}
	pL = m.G1
	pM = m.G25
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	m.Env.PyErr_SetString(m, pN, pL+51657)
	a = m.M
	hH = 0
	mH = Z
	mI = hH
	mJ = 500
	mK = hH
	mL = eD
	goto ax
m:
	dq = 0
	o = ci
	p = cj
	q = e
	r = f
	s = ck
	t = cl
	u = dq
	v = dq
	w = dq
	x = dq
	y = c
	z = d
	goto a
v:
	ci = hg
	cj = 512
	ck = X
	cl = 0
	goto m
aR:
	hD = 0
	av = hA
	aw = hB
	ax = hC
	ay = hD
	az = hD
	goto c
d:
	hz = 0
	ci = ar
	cj = as
	ck = hz
	cl = hz
	goto m
cR:
	gl = 0
	gm = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if gl <= gm {
		gn = gm
		goto cS
	}
	ar = gl
	as = 496
	goto d
cT:
	oC = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[295])))
	oD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if gq == 0 {
		goto dj
	}
	oE = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, l0, gp)
	a = m.M
	R = oE
dk:
	bc = 0
	if R != 0 {
		goto dl
	}
	ar = bc
	as = 497
	goto d
dj:
	oF = m.Env.PyObject_GetAttr(m, l0, gp)
	a = m.M
	R = oF
	goto dk
dl:
	oG = m.G31
	if R == oG {
		goto aS
	}
	oH = m.G30
	if R == oH {
		goto aS
	}
	oI = m.G5
	if R != oI {
		goto dm
	}
aS:
	oJ = m.G31
	gt = base.B2i32(R == oJ)
dn:
	gu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gu {
		goto aT
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gv
	if gv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	oK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(oK)+72))
	if gt == 0 {
		goto do
	}
	oL = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[310])))
	if di == 0 {
		goto dp
	}
	oM = m.T0[di].(func(*base.Module, int32, int32) int32)(m, l1, gw)
	a = m.M
	n = oM
dq:
	if n != 0 {
		goto dr
	}
	ar = bc
	as = 499
	goto d
dm:
	gr = 0
	gs = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if gr <= gs {
		gt = gs
		goto dn
	}
	dh = 0
	mM = R
	mN = dh
	mO = 497
	mP = dh
	mQ = dh
	mR = dh
	mS = gr
	goto aw
do:
	o0 = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[296])))
	if di == 0 {
		goto ds
	}
	o1 = m.T0[di].(func(*base.Module, int32, int32) int32)(m, l1, gR)
	a = m.M
	ah = o1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	gS = 509
	if ah == 0 {
		ar = bc
		as = gS
		goto d
	}
	o3 = m.G31
	if ah == o3 {
		goto aU
	}
	o4 = m.G30
	if ah == o4 {
		goto aU
	}
	o5 = m.G5
	if ah != o5 {
		goto du
	}
aU:
	o6 = m.G31
	dm = ah
	gV = base.B2i32(ah != o6)
dv:
	gW = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gW {
		goto aV
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = gX
	if gX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aV:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ev
	if gV != 0 {
		goto dw
	}
	o8 = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[311])))
	o9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if gZ == 0 {
		goto dx
	}
	pa = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, l1, gY)
	a = m.M
	be = pa
dy:
	if be != 0 {
		goto dz
	}
	ar = 0
	as = 510
	goto d
dp:
	oN = m.Env.PyObject_GetAttr(m, l1, gw)
	a = m.M
	n = oN
	goto dq
dr:
	es = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < es {
		gy = es
		goto dA
	}
	gx = es + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = gx
	gy = gx
dA:
	oO = m.G31
	if n == oO {
		goto aW
	}
	oP = m.G30
	if n == oP {
		goto aW
	}
	oQ = m.G5
	if n != oQ {
		goto dB
	}
aW:
	oR = m.G31
	et = gy
	gC = base.B2i32(n != oR)
dC:
	if 1073741823 < et {
		goto aX
	}
	gD = et + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gD
	if gD != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	if gC != 0 {
		goto dD
	}
	gE = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[312])))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[313])))
	if gF < 1 {
		goto aY
	}
	oT = *(*int32)(unsafe.Add(a, uint32(dj)+16))
	if oT != 16 {
		goto aY
	}
	gG = m.G1
	gH = gF + -1
	*(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[313]))) = gH
	cg = *(*int32)(unsafe.Add(a, uint32(gG+831140+gH<<2)+2944))
	nP = 0
	*(*int64)(unsafe.Add(a, uint32(cg)+8)) = nP
	*(*int64)(unsafe.Add(a, uint32(cg))) = nP
	oU = m.Env.PyObject_Init(m, cg, dj)
	a = m.M
	m.Env.PyObject_GC_Track(m, cg)
	a = m.M
	aN = cg
	goto aP
dB:
	gz = 0
	gA = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if !(gz <= gA) {
		gB = 0
		mH = n
		mI = gB
		mJ = 499
		mK = gB
		mL = gz
		goto ax
	}
	oS = *(*int32)(unsafe.Add(a, uint32(n)))
	et = oS
	gC = base.B2i32(gA == 0)
	goto dC
dD:
	oW = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[297])))
	bd = m.Env.PyNumber_Multiply(m, oX, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bd
	gM = 507
	if bd == 0 {
		cr = bc
		cs = gM
		goto l
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gN <= dk {
		goto aZ
	}
	if dk <= gN>>1 {
		goto aZ
	}
	gO = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gO {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gO + 1
dE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dk + 1
	oY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oY+dk<<2))) = bd
dF:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gP = *(*int32)(unsafe.Add(a, uint32(eu)))
	if gP <= 1073741823 {
		goto dG
	}
	dl = 0
	av = dl
	aw = dl
	ax = dl
	ay = n
	az = dl
	goto c
aY:
	oV = *(*int32)(unsafe.Add(a, uint32(dj)+152))
	gI = m.T0[oV].(func(*base.Module, int32, int32) int32)(m, dj, 0)
	a = m.M
	if gI != 0 {
		aN = gI
		goto aP
	}
	gJ = m.G5
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < gK {
		cn = gJ
		goto W
	}
	gL = m.G5
	*(*int32)(unsafe.Add(a, uint32(gL))) = gK + 1
	cn = gL
	goto W
aZ:
	oZ = m.Env.PyList_Append(m, c, bd)
	a = m.M
	if oZ == -1 {
		cr = bc
		cs = gM
		goto l
	}
	goto dF
dG:
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = gQ
	ag = 0
	if gQ == ag {
		dN = eu
		dO = ag
		dP = ag
		dQ = ag
		dR = n
		dS = ag
		goto s
	}
	av = ag
	aw = ag
	ax = ag
	ay = n
	az = ag
	goto c
ds:
	o2 = m.Env.PyObject_GetAttr(m, l1, gR)
	a = m.M
	ah = o2
	goto dt
du:
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if gU < gT {
		ar = gT
		as = gS
		goto d
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	dm = o7
	gV = base.B2i32(gU == 0)
	goto dv
dw:
	pz = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[297])))
	bh = m.Env.PyNumber_Multiply(m, pA, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	hu = 515
	if bh == 0 {
		ar = ev
		as = hu
		goto d
	}
	hv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hv <= dp {
		goto a0
	}
	if dp <= hv>>1 {
		goto a0
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hw {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hw + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dp + 1
	pB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(pB+dp<<2))) = bh
dI:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hx = *(*int32)(unsafe.Add(a, uint32(eB)))
	if hx <= 1073741823 {
		goto dJ
	}
	eC = 0
	hA = eC
	hB = eC
	hC = eC
	goto aR
dx:
	pb = m.Env.PyObject_GetAttr(m, l1, gY)
	a = m.M
	be = pb
	goto dy
dz:
	g0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g0 {
		goto a1
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g1
	if g1 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a1:
	pc = m.G5
	if be == pc {
		goto dK
	}
	g2 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[314])))
	g3 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741824 <= g3 {
		ai = ew
		goto a2
	}
	g6 = ew
	g7 = g3
	g8 = g2 + 831772
dL:
	*(*int32)(unsafe.Add(a, uint32(g6))) = g7 + 1
	pd = *(*int32)(unsafe.Add(a, uint32(g8)))
	ai = pd
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	pe = m.G5
	if ai == pe {
		goto dM
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(g9)+84))
	pg = m.G17
	if g9 == pg {
		goto a3
	}
	if pf&268435456 == 0 {
		goto a3
	}
dM:
	ph = m.Env.PyNumber_Remainder(m, ai, A)
	a = m.M
	X = ph
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	if X != 0 {
		goto dO
	}
	ha = 0
	ci = ha
	cj = 511
	ck = ai
	cl = ha
	goto m
dK:
	g4 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[315])))
	g5 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < g5 {
		ai = ex
		goto a2
	}
	g6 = ex
	g7 = g5
	g8 = g4 + 831776
	goto dL
a3:
	pi = m.Env.PyUnicode_Format(m, ai, A)
	a = m.M
	X = pi
	goto dN
dO:
	hb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hb {
		goto a4
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hc
	if hc != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a4:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hd
	pj = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[311])))
	pk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(pk)+72))
	if hf == hd {
		goto dP
	}
	pl = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, l1, he)
	a = m.M
	bf = pl
dQ:
	hg = 0
	if bf == hg {
		goto v
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hh {
		goto a5
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hi
	if hi != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a5:
	pn = m.G5
	if bf != pn {
		goto dR
	}
	hj = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[316])))
	ey = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[317])))
	pp = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, po, ey, pp)
	a = m.M
	if ch == 0 {
		goto dS
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hk {
		aj = ch
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hk + 1
	aj = ch
X:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dn
	bg = m.Env.PyNumber_Remainder(m, X, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bg
	hp = 513
	if bg == dn {
		ci = dn
		cj = hp
		ck = X
		cl = aj
		goto m
	}
	hq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	do = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hq <= do {
		goto a6
	}
	if do <= hq>>1 {
		goto a6
	}
	hr = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < hr {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = hr + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = do + 1
	px = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(px+do<<2))) = bg
dU:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+76))
	hs = *(*int32)(unsafe.Add(a, uint32(eA)))
	if hs <= 1073741823 {
		goto dV
	}
	hA = 0
	hB = X
	hC = aj
	goto aR
dP:
	pm = m.Env.PyObject_GetAttr(m, l1, he)
	a = m.M
	bf = pm
	goto dQ
dR:
	pt = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[311])))
	pu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(pu)+72))
	if ho == 0 {
		goto dW
	}
	pv = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, l1, hn)
	a = m.M
	ez = pv
dX:
	if ez == 0 {
		goto v
	}
	aj = ez
	goto X
dS:
	hl = m.Env.PyErr_Occurred(m)
	a = m.M
	if hl == 0 {
		goto dY
	}
	pq = m.G11
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	ps = m.Env.PyErr_GivenExceptionMatches(m, hl, pr)
	a = m.M
	if ps == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dY:
	hm = Fn7466(m, ey)
	a = m.M
	if hm == 0 {
		goto v
	}
	aj = hm
	goto X
dW:
	pw = m.Env.PyObject_GetAttr(m, l1, hn)
	a = m.M
	ez = pw
	goto dX
a6:
	py = m.Env.PyList_Append(m, c, bg)
	a = m.M
	if py == -1 {
		ci = dn
		cj = hp
		ck = X
		cl = aj
		goto m
	}
	goto dU
dV:
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = ht
	aM = 0
	if ht == aM {
		dN = eA
		dO = aM
		dP = X
		dQ = aj
		dR = aM
		dS = aM
		goto s
	}
	av = aM
	aw = X
	ax = aj
	ay = aM
	az = aM
	goto c
a0:
	pC = m.Env.PyList_Append(m, c, bh)
	a = m.M
	if pC == -1 {
		ar = ev
		as = hu
		goto d
	}
	goto dI
dJ:
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = hy
	Y = 0
	if hy != 0 {
		av = Y
		aw = Y
		ax = Y
		ay = Y
		az = Y
		goto c
	}
	dN = eB
	dO = Y
	dP = Y
	dQ = Y
	dR = Y
	dS = Y
	goto s
dh:
	hN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hN {
		goto a7
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hO
	if hO != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a7:
	pQ = m.G31
	if S == pQ {
		goto a8
	}
	pR = m.G30
	if S == pR {
		goto a8
	}
	pS = m.G5
	if S != pS {
		goto dZ
	}
a8:
	pT = m.G31
	hR = base.B2i32(S == pT)
d0:
	hS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hS {
		goto a9
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hT
	if hT != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a9:
	if hR == 0 {
		goto d1
	}
	hU = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[316])))
	eG = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[317])))
	pV = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	co = m.Env.X_PyDict_GetItem_KnownHash(m, pU, eG, pV)
	a = m.M
	if co == 0 {
		goto d2
	}
	hV = 0
	hW = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hW {
		au = hV
		ak = co
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = hW + 1
	au = hV
	ak = co
	goto t
dZ:
	eF = 0
	hP = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if eF <= hP {
		hR = hP
		goto d0
	}
	hQ = 500
	aa = 0
	if S != 0 {
		bS = d
		bT = aa
		bU = hQ
		bV = aa
		bW = aa
		bX = aa
		bY = aa
		bZ = n
		b0 = eF
		b1 = c
		b2 = S
		goto p
	}
	c4 = d
	c5 = aa
	c6 = hQ
	c7 = aa
	c8 = aa
	c9 = aa
	da = aa
	db = n
	dc = eF
	dd = c
	goto h
d1:
	h1 = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[318])))
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[319])))
	if h2 < 1 {
		goto ba
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	if pZ != 28 {
		goto ba
	}
	h3 = m.G1
	h4 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[319]))) = h4
	aO = *(*int32)(unsafe.Add(a, uint32(h3+831140+h4<<2)+2980))
	*(*int32)(unsafe.Add(a, uint32(aO)+24)) = 0
	fL = 0
	*(*int64)(unsafe.Add(a, uint32(aO)+16)) = fL
	*(*int64)(unsafe.Add(a, uint32(aO)+8)) = fL
	*(*int64)(unsafe.Add(a, uint32(aO))) = fL
	p0 = m.Env.PyObject_Init(m, aO, ds)
	a = m.M
	m.Env.PyObject_GC_Track(m, aO)
	a = m.M
	aP = aO
d3:
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = n
	h9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < h9 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = h9 + 1
d4:
	p2 = m.G2
	cp = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[305])))
	p4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[320])))
	p5 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[307])))
	p6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[308])))
	p7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[309])))
	T = Fn7654(m, p3, p2+4261, p4, aP, p5, p6, p7)
	a = m.M
	if T != 0 {
		goto d5
	}
	cq = aP
bb:
	ia = 503
	ib = m.G1
	Fn7465(m, ib+28802, ia, ib+1473)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(cq)))
	if ic <= 1073741823 {
		goto d6
	}
	id = 0
	ct = id
	cu = ia
	cv = id
	goto k
d2:
	hX = m.Env.PyErr_Occurred(m)
	a = m.M
	if hX == 0 {
		goto bc
	}
	pW = m.G11
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_GivenExceptionMatches(m, hX, pX)
	a = m.M
	if pY != 0 {
		goto d7
	}
	hY = 0
	ct = hY
	cu = 501
	cv = hY
	goto k
bc:
	hZ = 0
	h0 = Fn7466(m, eG)
	a = m.M
	if h0 != 0 {
		au = hZ
		ak = h0
		goto t
	}
	ct = hZ
	cu = 501
	cv = 0
	goto k
d7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
w:
	qb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if qb == 0 {
		goto d8
	}
	du = *(*int32)(unsafe.Add(a, uint32(B)+16))
	in = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < in {
		I = du
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = in + 1
	I = du
	goto U
bd:
	if 1073741823 < eH {
		B = dt
		goto w
	}
	im = eH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = im
	if im != 0 {
		B = dt
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	B = dt
	goto w
d9:
	il = m.Env.PySequence_Tuple(m, T)
	a = m.M
	if il != 0 {
		goto ea
	}
	iv = 0
	iw = 503
	ix = T
	goto aO
eb:
	ik = ih + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = ik
	eH = ik
	dt = T
	goto bd
d6:
	ii = ic + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ii
	ij = 503
	aQ = 0
	if ii != 0 {
		cr = aQ
		cs = ij
		goto l
	}
	fy = aQ
	fz = ij
	fA = aQ
	fB = aQ
	fC = aQ
	fD = aQ
	fE = n
	fF = aQ
	fG = c
	fH = d
	fI = cq
	goto N
d5:
	ie = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ie {
		goto be
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ig
	if ig != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
be:
	p8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	p9 = m.G21
	if p8 != p9 {
		goto d9
	}
	ih = *(*int32)(unsafe.Add(a, uint32(T)))
	if ih <= 1073741823 {
		goto eb
	}
	B = T
	goto w
ba:
	p1 = *(*int32)(unsafe.Add(a, uint32(ds)+152))
	h5 = m.T0[p1].(func(*base.Module, int32, int32) int32)(m, ds, 0)
	a = m.M
	if h5 != 0 {
		aP = h5
		goto d3
	}
	h6 = m.G5
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < h7 {
		cq = h6
		goto bb
	}
	h8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(h8))) = h7 + 1
	cq = h8
	goto bb
ea:
	qa = *(*int32)(unsafe.Add(a, uint32(T)))
	eH = qa
	dt = il
	goto bd
d8:
	io = 0
	ip = Fn7624(m, B, io)
	a = m.M
	if ip != 0 {
		I = ip
		goto U
	}
	ct = B
	cu = 504
	cv = io
	goto k
bf:
	if 1073741823 < eJ {
		H = dx
		goto V
	}
	is = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = is
	if is != 0 {
		H = dx
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	H = dx
	goto V
dd:
	qd = m.G36
	if eI != qd {
		goto ec
	}
	qe = m.G36
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+44))
	qg = m.T0[qf].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	dw = qg
bg:
	if dw != 0 {
		goto ed
	}
	iA = I
	iB = 504
	iC = 0
	goto aN
de:
	ir = iq + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = ir
	eJ = ir
	dx = I
	goto bf
ec:
	qh = m.G35
	if eI == qh {
		qi = m.G35
		qj = *(*int32)(unsafe.Add(a, uint32(qi)+44))
		qk = m.T0[qj].(func(*base.Module, int32) int32)(m, I)
		a = m.M
		dw = qk
		goto bg
	}
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[321])))
	qn = m.Env.PyObject_Format(m, I, qm)
	a = m.M
	dw = qn
	goto bg
ed:
	qo = *(*int32)(unsafe.Add(a, uint32(I)))
	eJ = qo
	dx = dw
	goto bf
df:
	iu = Fn7624(m, B, 2)
	a = m.M
	if iu != 0 {
		J = iu
		goto T
	}
	iv = B
	iw = 504
	ix = H
	goto aO
db:
	qr = m.G36
	if eK != qr {
		goto ee
	}
	qs = m.G36
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+44))
	qu = m.T0[qt].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	dz = qu
bh:
	if dz != 0 {
		goto da
	}
	iA = J
	iB = 504
	iC = H
	goto aN
dc:
	iz = iy + 1
	*(*int32)(unsafe.Add(a, uint32(J))) = iz
	eL = iz
	dA = J
	goto aM
ee:
	qv = m.G35
	if eK == qv {
		qw = m.G35
		qx = *(*int32)(unsafe.Add(a, uint32(qw)+44))
		qy = m.T0[qx].(func(*base.Module, int32) int32)(m, J)
		a = m.M
		dz = qy
		goto bh
	}
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[321])))
	qB = m.Env.PyObject_Format(m, J, qA)
	a = m.M
	dz = qB
	goto bh
c4:
	iG = Fn7624(m, B, 1)
	a = m.M
	if iG != 0 {
		K = iG
		goto aK
	}
	bi = 0
	aZ = d
	a0 = bi
	a1 = B
	a2 = 504
	a3 = bi
	a4 = bi
	a5 = bi
	a6 = bi
	a7 = n
	a8 = bi
	a9 = c
	ba = L
	bb = H
	goto j
bi:
	if 1073741823 < eN {
		U = dD
		goto S
	}
	iJ = eN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iJ
	if iJ != 0 {
		U = dD
		goto S
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	U = dD
	goto S
c5:
	qF = m.G36
	if eM != qF {
		goto ef
	}
	qG = m.G36
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+44))
	qI = m.T0[qH].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	dC = qI
bj:
	if dC != 0 {
		goto eg
	}
	eP = K
	eQ = 0
	eR = 504
	eS = L
	eT = H
	goto R
c6:
	iI = iH + 1
	*(*int32)(unsafe.Add(a, uint32(K))) = iI
	dD = K
	eN = iI
	goto bi
ef:
	qJ = m.G35
	if eM == qJ {
		qK = m.G35
		qL = *(*int32)(unsafe.Add(a, uint32(qK)+44))
		qM = m.T0[qL].(func(*base.Module, int32) int32)(m, K)
		a = m.M
		dC = qM
		goto bj
	}
	qN = m.G1
	qO = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[321])))
	qP = m.Env.PyObject_Format(m, K, qO)
	a = m.M
	dC = qP
	goto bj
eg:
	qQ = *(*int32)(unsafe.Add(a, uint32(K)))
	dD = dC
	eN = qQ
	goto bi
c7:
	iL = Fn7624(m, B, 3)
	a = m.M
	if iL == 0 {
		goto aD
	}
	N = iL
	goto aL
c8:
	qT = m.G36
	if eO != qT {
		goto eh
	}
	qU = m.G36
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+44))
	qW = m.T0[qV].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	dF = qW
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dF
	if dF != 0 {
		goto aE
	}
	eP = N
	eQ = U
	eR = 504
	eS = L
	eT = H
	goto R
eh:
	qX = m.G35
	if eO == qX {
		qY = m.G35
		qZ = *(*int32)(unsafe.Add(a, uint32(qY)+44))
		q0 = m.T0[qZ].(func(*base.Module, int32) int32)(m, N)
		a = m.M
		dF = q0
		goto bk
	}
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[321])))
	q3 = m.Env.PyObject_Format(m, N, q2)
	a = m.M
	dF = q3
	goto bk
c3:
	ra = m.G36
	if eW != ra {
		goto ei
	}
	rb = m.G36
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+44))
	rd = m.T0[rc].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	dJ = rd
bl:
	if dJ == 0 {
		goto ay
	}
	aR = dJ
	goto aC
ei:
	re = m.G35
	if eW == re {
		rf = m.G35
		rg = *(*int32)(unsafe.Add(a, uint32(rf)+44))
		rh = m.T0[rg].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		dJ = rh
		goto bl
	}
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[321])))
	rk = m.Env.PyObject_Format(m, A, rj)
	a = m.M
	dJ = rk
	goto bl
aA:
	rm = m.Env.PyList_Append(m, c, dK)
	a = m.M
	if rm == -1 {
		goto ay
	}
	goto c1
c2:
	jj = jh + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jj
	dM = 0
	if jj != 0 {
		av = au
		aw = dM
		ax = dM
		ay = n
		az = ak
		goto c
	}
	dN = eZ
	dO = au
	dP = dM
	dQ = dM
	dR = n
	dS = ak
	goto s
cV:
	rq = m.Env.PyObject_GetAttr(m, l1, jk)
	a = m.M
	aS = rq
	goto cW
cX:
	jm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jm {
		goto bm
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jn
	if jn != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bm:
	e0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e0
	rr = m.G5
	if aS == rr {
		goto ej
	}
	rs = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[302])))
	rt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(rt)+72))
	if jp == 0 {
		goto ek
	}
	ru = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, l1, jo)
	a = m.M
	ab = ru
el:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	jq = 518
	jr = 0
	if ab != 0 {
		goto em
	}
	o = g
	p = jq
	q = e
	r = f
	s = h
	t = i
	u = jr
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
Y:
	o = g
	p = 519
	q = e
	r = f
	s = h
	t = i
	u = bj
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
Z:
	my = 0
	aE = ft
	bu = fu
	bv = g
	bw = fv
	bx = h
	by = i
	bz = fw
	bA = my
	bB = j
	bC = k
	bD = my
	bE = fx
	goto f
x:
	ft = d8
	fu = 0
	fv = d9
	fw = ea
	fx = eb
	goto Z
n:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[294])))
	jV = Fn7656(m, e, r7)
	a = m.M
	if aB <= jV {
		goto en
	}
	o = g
	p = 523
	q = e
	r = f
	s = h
	t = i
	u = l
	v = aB
	w = j
	x = k
	y = c
	z = d
	goto a
bn:
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
	l = jU
	goto n
bo:
	r2 = m.G1
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[322])))
	bl = m.Env.PyUnicode_Concat(m, r3, jI)
	a = m.M
	if bl == 0 {
		goto Y
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jJ = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < jJ {
		goto bp
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = jK
	if jK != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bp:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jL
	jM = m.Env.PyObject_Format(m, bj, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jM
	if jM != 0 {
		goto eo
	}
	d8 = bl
	d9 = 519
	ea = bj
	eb = jL
	goto x
ej:
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[297])))
	bk = m.Env.PyNumber_Multiply(m, rZ, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	jD = 521
	if bk != 0 {
		goto ep
	}
	o = g
	p = jD
	q = e
	r = f
	s = h
	t = i
	u = e0
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
ek:
	rv = m.Env.PyObject_GetAttr(m, l1, jo)
	a = m.M
	ab = rv
	goto el
em:
	e1 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	rw = m.G17
	if e1 != rw {
		goto eq
	}
	js = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < js {
		aA = ab
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = js + 1
	rx = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cz = rx
aa:
	if cz != 0 {
		aA = cz
		goto bq
	}
	o = g
	p = jq
	q = e
	r = f
	s = h
	t = i
	u = jr
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
bq:
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jt = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < jt {
		goto br
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = ju
	if ju != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
br:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jv
	jw = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rJ
	rK = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = rK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	rL = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	jx = 2
	jy = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	jz = Fn7649(m, b+36, 3, rL+jx, jy<<25>>31+int32(uint32(jy)>>(uint(jx)%32))&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jz
	if jz != 0 {
		goto er
	}
	dT = 0
	aE = aA
	bu = dT
	bv = g
	bw = 518
	bx = h
	by = i
	bz = dT
	bA = dT
	bB = j
	bC = k
	bD = dT
	bE = jv
	goto f
eq:
	ry = m.G36
	if e1 == ry {
		rz = m.G36
		rA = *(*int32)(unsafe.Add(a, uint32(rz)+44))
		rB = m.T0[rA].(func(*base.Module, int32) int32)(m, ab)
		a = m.M
		cz = rB
		goto aa
	}
	rC = m.G35
	if e1 == rC {
		rD = m.G35
		rE = *(*int32)(unsafe.Add(a, uint32(rD)+44))
		rF = m.T0[rE].(func(*base.Module, int32) int32)(m, ab)
		a = m.M
		cz = rF
		goto aa
	}
	rG = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[321])))
	rI = m.Env.PyObject_Format(m, ab, rH)
	a = m.M
	cz = rI
	goto aa
er:
	jA = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jA {
		goto bs
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jB
	if jB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bs:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	rM = m.G17
	if e3 != rM {
		goto es
	}
	jC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jC {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = jC + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	jI = f
	goto bo
es:
	rN = m.G36
	if e3 != rN {
		goto eu
	}
	rO = m.G36
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+44))
	rQ = m.T0[rP].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cA = rQ
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	if cA != 0 {
		jI = cA
		goto bo
	}
	goto Y
eu:
	rR = m.G35
	if e3 == rR {
		rS = m.G35
		rT = *(*int32)(unsafe.Add(a, uint32(rS)+44))
		rU = m.T0[rT].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		cA = rU
		goto bt
	}
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[321])))
	rX = m.Env.PyObject_Format(m, f, rW)
	a = m.M
	cA = rX
	goto bt
ep:
	jE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jE <= dU {
		goto bu
	}
	if dU <= jE>>1 {
		goto bu
	}
	jF = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jF {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = jF + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dU + 1
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(r0+dU<<2))) = bk
ew:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jG = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < jG {
		l = 0
		goto n
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = jH
	e5 = 0
	if jH == e5 {
		jT = e4
		jU = e5
		goto bn
	}
	l = e5
	goto n
bu:
	r1 = m.Env.PyList_Append(m, c, bk)
	a = m.M
	if r1 != -1 {
		goto ew
	}
	o = g
	p = jD
	q = e
	r = f
	s = h
	t = i
	u = e0
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
eo:
	jN = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jN {
		goto bv
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jO
	if jO != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bv:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jP <= dW {
		goto bw
	}
	if dW <= jP>>1 {
		goto bw
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jQ {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = jQ + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dW + 1
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(r4+dW<<2))) = dV
ey:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jR = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < jR {
		l = bj
		goto n
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = jS
	if jS != 0 {
		l = bj
		goto n
	}
	jT = e7
	jU = bj
	goto bn
bw:
	r5 = m.Env.PyList_Append(m, c, dV)
	a = m.M
	if r5 == -1 {
		goto Y
	}
	goto ey
en:
	if jV == 0 {
		goto y
	}
	r8 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[299])))
	r9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(r9)+72))
	if jX == 0 {
		goto ez
	}
	sa = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, l1, jW)
	a = m.M
	dX = sa
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dX
	jY = 524
	if dX == 0 {
		o = g
		p = jY
		q = e
		r = f
		s = h
		t = i
		u = l
		v = aB
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	aC = m.Env.PyObject_Repr(m, dX)
	a = m.M
	if aC == 0 {
		o = g
		p = jY
		q = e
		r = f
		s = h
		t = i
		u = l
		v = aB
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jZ = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < jZ {
		goto bx
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = j0
	if j0 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	sc = m.G17
	if e9 != sc {
		goto eB
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j1 {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j1 + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	j2 = e
eD:
	fa = 0
	j3 = 524
	so = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[322])))
	bm = m.Env.PyUnicode_Concat(m, sp, j2)
	a = m.M
	if bm == fa {
		d8 = aC
		d9 = j3
		ea = l
		eb = fa
		goto x
	}
	fb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	j4 = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < j4 {
		goto by
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = j5
	if j5 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
by:
	j6 = m.Env.PyObject_Format(m, aC, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j6
	if j6 == 0 {
		ft = aC
		fu = bm
		fv = j3
		fw = l
		fx = fa
		goto Z
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < j7 {
		goto bz
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = j8
	if j8 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bz:
	j9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < j9 {
		goto bA
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ka
	if ka != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bA:
	sq = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[324])))
	al = Fn7657(m, b+76, sr)
	a = m.M
	if al != 0 {
		goto eE
	}
	o = g
	p = 524
	q = e
	r = f
	s = h
	t = i
	u = l
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
ab:
	cH = d
	cI = fq
	cJ = g
	cK = fr
	cL = h
	cM = i
	cN = l
	cO = 0
	cP = j
	cQ = k
	cR = c
	cS = fs
	goto O
y:
	su = m.G31
	if l2 == su {
		goto bB
	}
	sv = m.G30
	if l2 == sv {
		goto bB
	}
	sw = m.G5
	if l2 != sw {
		goto eF
	}
bB:
	sx = m.G31
	kj = base.B2i32(l2 == sx)
eG:
	kk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kl = base.B2i32(dZ < kk) & base.B2i32(kk>>1 < dZ)
	if kj == 0 {
		goto eH
	}
	sy = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[325])))
	if kl == 0 {
		goto eI
	}
	km = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741824 <= km {
		fe = d0
		goto bC
	}
	fd = d0
	ko = km
eJ:
	*(*int32)(unsafe.Add(a, uint32(fd))) = ko + 1
	fe = fd
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dZ + 1
	sC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sC+dZ<<2))) = fe
bD:
	sD = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[326])))
	sE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kq = *(*int32)(unsafe.Add(a, uint32(sE)+72))
	if kq == 0 {
		goto eK
	}
	sF = m.T0[kq].(func(*base.Module, int32, int32) int32)(m, l1, kp)
	a = m.M
	am = sF
eL:
	kr = 531
	if am == 0 {
		o = g
		p = kr
		q = e
		r = f
		s = h
		t = i
		u = l
		v = aB
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	ks = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ks {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = ks + 1
eM:
	kt = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[316])))
	ff = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[327])))
	sI = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	cC = m.Env.X_PyDict_GetItem_KnownHash(m, sH, ff, sI)
	a = m.M
	if cC == 0 {
		goto eN
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ku {
		bn = cC
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ku + 1
	bn = cC
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bn
	sM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = sM
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[328])))
	kx = 0
	an = m.Env.PyObject_VectorcallMethod(m, sO, b+24, int32(-2147483646), kx)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d2 == kx {
		goto ac
	}
	ky = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < ky {
		goto ac
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = kz
	if kz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < kA {
		goto bF
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = kB
	if kB != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bF:
	kC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kC {
		goto bG
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kD
	if kD != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bG:
	fg = 0
	if an == fg {
		o = g
		p = kr
		q = e
		r = f
		s = h
		t = i
		u = l
		v = fg
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	kE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kE <= d3 {
		goto bH
	}
	if d3 <= kE>>1 {
		goto bH
	}
	kF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kF {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = kF + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d3 + 1
	sP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sP+d3<<2))) = an
eP:
	kG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < kG {
		goto bI
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = kH
	if kH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bI:
	sR = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[329])))
	sS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(sS)+72))
	if kJ == 0 {
		goto eQ
	}
	sT = m.T0[kJ].(func(*base.Module, int32, int32) int32)(m, l1, kI)
	a = m.M
	bo = sT
eR:
	if bo != 0 {
		goto eS
	}
	o = g
	p = 533
	q = e
	r = f
	s = h
	t = i
	u = l
	v = fg
	w = j
	x = k
	y = c
	z = d
	goto a
ez:
	sb = m.Env.PyObject_GetAttr(m, l1, jW)
	a = m.M
	dX = sb
	goto eA
eB:
	sd = m.G36
	if e9 != sd {
		goto eT
	}
	se = m.G36
	sf = *(*int32)(unsafe.Add(a, uint32(se)+44))
	sg = m.T0[sf].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cB = sg
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	if cB != 0 {
		j2 = cB
		goto eD
	}
	d8 = aC
	d9 = 524
	ea = l
	eb = 0
	goto x
eT:
	sh = m.G35
	if e9 == sh {
		si = m.G35
		sj = *(*int32)(unsafe.Add(a, uint32(si)+44))
		sk = m.T0[sj].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		cB = sk
		goto bJ
	}
	sl = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[321])))
	sn = m.Env.PyObject_Format(m, e, sm)
	a = m.M
	cB = sn
	goto bJ
eE:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kb = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < kb {
		goto bK
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = kc
	if kc != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bK:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ke <= dY {
		goto bL
	}
	if dY <= ke>>1 {
		goto bL
	}
	kf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kf {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = kf + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dY + 1
	ss = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(ss+dY<<2))) = al
eV:
	kg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kg {
		goto y
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kh
	if kh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	goto y
bL:
	st = m.Env.PyList_Append(m, c, al)
	a = m.M
	if st != -1 {
		goto eV
	}
	fq = al
	fr = 524
	fs = kd
	goto ab
eF:
	ki = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if 0 <= ki {
		kj = ki
		goto eG
	}
	o = g
	p = 526
	q = e
	r = f
	s = h
	t = i
	u = l
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
eH:
	sA = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[330])))
	if kl == 0 {
		goto eW
	}
	kn = *(*int32)(unsafe.Add(a, uint32(d1)))
	if kn < 1073741824 {
		fd = d1
		ko = kn
		goto eJ
	}
	fe = d1
	goto bC
eI:
	sz = m.Env.PyList_Append(m, c, d0)
	a = m.M
	if sz != -1 {
		goto bD
	}
	o = g
	p = 527
	q = e
	r = f
	s = h
	t = i
	u = l
	v = aB
	w = j
	x = k
	y = c
	z = d
	goto a
eW:
	sB = m.Env.PyList_Append(m, c, d1)
	a = m.M
	if sB != -1 {
		goto bD
	}
	o = g
	p = 529
	q = e
	r = f
	s = h
	t = i
	u = l
	v = aB
	w = j
	x = k
	y = c
	z = d
	goto a
eK:
	sG = m.Env.PyObject_GetAttr(m, l1, kp)
	a = m.M
	am = sG
	goto eL
bM:
	d8 = am
	d9 = 531
	ea = l
	eb = 0
	goto x
eN:
	kv = m.Env.PyErr_Occurred(m)
	a = m.M
	if kv == 0 {
		goto eX
	}
	sJ = m.G11
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)))
	sL = m.Env.PyErr_GivenExceptionMatches(m, kv, sK)
	a = m.M
	if sL == 0 {
		goto bM
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eX:
	kw = Fn7466(m, ff)
	a = m.M
	if kw == 0 {
		goto bM
	}
	bn = kw
	goto bE
bH:
	sQ = m.Env.PyList_Append(m, c, an)
	a = m.M
	if sQ != -1 {
		goto eP
	}
	fq = an
	fr = 531
	fs = 0
	goto ab
eQ:
	sU = m.Env.PyObject_GetAttr(m, l1, kI)
	a = m.M
	bo = sU
	goto eR
eS:
	kK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kK {
		goto bN
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = kL
	if kL != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bN:
	sV = m.G5
	if bo == sV {
		W = 0
		goto o
	}
	sW = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[326])))
	sX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	kN = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if kN == 0 {
		goto eY
	}
	sY = m.T0[kN].(func(*base.Module, int32, int32) int32)(m, l1, kM)
	a = m.M
	aT = sY
eZ:
	if aT == 0 {
		goto bO
	}
	kO = m.Env.PyObject_Size(m, aT)
	a = m.M
	if kO == -1 {
		fp = aT
		goto ad
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kP {
		goto bP
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kQ
	if kQ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bP:
	D = m.Env.PyLong_FromSsize_t(m, kO)
	a = m.M
	if D == 0 {
		goto bO
	}
	kR = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[316])))
	fh = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[327])))
	s1 = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, s0, fh, s1)
	a = m.M
	if cD == 0 {
		goto e0
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kS {
		O = cD
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kS + 1
	O = cD
bQ:
	s5 = m.G5
	if D == s5 {
		goto e1
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s7 = m.G36
	if s6 != s7 {
		goto ae
	}
	kV = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 15 < uint32(kV) {
		goto e2
	}
	kW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if 15 < uint32(kW) {
		goto bR
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	kX = s8 * (1 - kW&3)
	if kX != 0 {
		goto e3
	}
	kY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kY {
		E = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kY + 1
	E = D
e:
	if E != 0 {
		goto e4
	}
	ft = O
	fu = D
	fv = 537
	fw = l
	fx = 0
	goto Z
bO:
	o = g
	p = 537
	q = e
	r = f
	s = h
	t = i
	u = l
	v = 0
	w = j
	x = k
	y = c
	z = d
	goto a
ad:
	fq = fp
	fr = 537
	fs = 0
	goto ab
g:
	aZ = d
	a0 = bq
	a1 = g
	a2 = br
	a3 = h
	a4 = i
	a5 = l
	a6 = bs
	a7 = j
	a8 = k
	a9 = c
	ba = bt
	bb = 0
	goto j
bS:
	fo = 0
	aE = aD
	bu = fo
	bv = g
	bw = 538
	bx = h
	by = i
	bz = l
	bA = C
	bB = j
	bC = k
	bD = fo
	bE = fo
	goto f
o:
	l4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l4
	l5 = 542
	tU = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[297])))
	ac = m.Env.PyUnicode_Join(m, tV, c)
	a = m.M
	if ac == l4 {
		o = g
		p = l5
		q = e
		r = f
		s = h
		t = i
		u = l
		v = W
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < l6 {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = l6 + 1
e5:
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l7
	tW = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = m.Env.PyObject_VectorcallMethod(m, tX, b+24, int32(-2147483647), l7)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < l8 {
		goto af
	}
	fn = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fn
	if fn != 0 {
		ma = fn
		goto e6
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	l9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < l9 {
		goto af
	}
	ma = l9
e6:
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mb
	if mb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	if ad == 0 {
		o = g
		p = l5
		q = e
		r = f
		s = h
		t = i
		u = l
		v = W
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	tY = m.G17
	if mc == tY {
		goto bT
	}
	tZ = m.G5
	if ad == tZ {
		goto bT
	}
	md = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(mc)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = md + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t0
	t1 = m.G10
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)))
	t3 = m.Env.PyErr_Format(m, t2, md+24481, b)
	a = m.M
e7:
	mg = 542
	if ad != 0 {
		bS = d
		bT = g
		bU = mg
		bV = h
		bW = i
		bX = l
		bY = W
		bZ = j
		b0 = k
		b1 = c
		b2 = ad
		goto p
	}
	c4 = d
	c5 = g
	c6 = mg
	c7 = h
	c8 = i
	c9 = l
	da = W
	db = j
	dc = k
	dd = c
	goto h
eY:
	sZ = m.Env.PyObject_GetAttr(m, l1, kM)
	a = m.M
	aT = sZ
	goto eZ
e0:
	kT = m.Env.PyErr_Occurred(m)
	a = m.M
	if kT == 0 {
		goto e8
	}
	s2 = m.G11
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = m.Env.PyErr_GivenExceptionMatches(m, kT, s3)
	a = m.M
	if s4 == 0 {
		fp = D
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e8:
	kU = Fn7466(m, fh)
	a = m.M
	if kU == 0 {
		fp = D
		goto ad
	}
	O = kU
	goto bQ
e1:
	tf = m.G5
	tg = m.Env.PyNumber_Subtract(m, tf, O)
	a = m.M
	E = tg
	goto e
ae:
	te = Fn7658(m, D, O, 0)
	a = m.M
	E = te
	goto e
bR:
	tc = m.G36
	k0 = *(*int32)(unsafe.Add(a, uint32(tc)+48))
	if k0 == 0 {
		goto ae
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	if k1 == 0 {
		goto ae
	}
	td = m.T0[k1].(func(*base.Module, int32, int32) int32)(m, D, O)
	a = m.M
	E = td
	goto e
e2:
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if tb&1 == 0 {
		goto bR
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < kZ {
		E = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = kZ + 1
	E = D
	goto e
e3:
	s9 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	ta = m.Env.PyLong_FromSsize_t(m, s9*(1-kV&3)-kX)
	a = m.M
	E = ta
	goto e
e4:
	k2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < k2 {
		goto bU
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = k3
	if k3 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bU:
	k4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < k4 {
		goto bV
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = k5
	if k5 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bV:
	fi = 537
	k6 = 0
	bp = m.Env.PyLong_FromLong(m, k6)
	a = m.M
	if bp == 0 {
		bq = 0
		br = fi
		bs = k6
		bt = E
		goto g
	}
	k7 = 0
	k8 = Fn7656(m, E, bp)
	a = m.M
	if k8 < k7 {
		bq = bp
		br = fi
		bs = k7
		bt = E
		goto g
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < k9 {
		goto bW
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = la
	if la != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bW:
	if k8 == 0 {
		goto e9
	}
	lb = *(*int32)(unsafe.Add(a, uint32(E)))
	if lb <= 1073741823 {
		goto fa
	}
	C = E
z:
	ti = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[329])))
	tj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(tj)+72))
	if lh == 0 {
		goto fb
	}
	tk = m.T0[lh].(func(*base.Module, int32, int32) int32)(m, l1, lg)
	a = m.M
	aU = tk
fc:
	if aU != 0 {
		goto fd
	}
	o = g
	p = 538
	q = e
	r = f
	s = h
	t = i
	u = l
	v = C
	w = j
	x = k
	y = c
	z = d
	goto a
bX:
	if 1073741823 < fj {
		goto bY
	}
	lf = fj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lf
	if lf != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bY:
	cE = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cE {
		C = ao
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE + 1
	if cE == 1073741823 {
		C = ao
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = cE
	if cE != 0 {
		C = ao
		goto z
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	C = ao
	goto z
e9:
	ld = 0
	le = m.Env.PyLong_FromLong(m, ld)
	a = m.M
	if le != 0 {
		goto fe
	}
	bq = ld
	br = fi
	bs = 0
	bt = E
	goto g
fa:
	lc = lb + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = lc
	fj = lc
	ao = E
	goto bX
fe:
	th = *(*int32)(unsafe.Add(a, uint32(E)))
	fj = th
	ao = le
	goto bX
fb:
	tl = m.Env.PyObject_GetAttr(m, l1, lg)
	a = m.M
	aU = tl
	goto fc
fd:
	li = m.Env.PyObject_Repr(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = li
	if li == 0 {
		cH = d
		cI = aU
		cJ = g
		cK = 538
		cL = h
		cM = i
		cN = l
		cO = C
		cP = j
		cQ = k
		cR = c
		cS = 0
		goto O
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < lj {
		goto bZ
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = lk
	if lk != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bZ:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ll = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ll {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ll + 1
ff:
	lm = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[316])))
	fk = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[332])))
	tn = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, tm, fk, tn)
	a = m.M
	if cF == 0 {
		goto fg
	}
	ln = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ln {
		aV = cF
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ln + 1
	aV = cF
b0:
	lq = 0
	cG = Fn7659(m, aV, C, lq)
	a = m.M
	if cG != 0 {
		goto fh
	}
	aE = aD
	bu = aV
	bv = g
	bw = 538
	bx = h
	by = i
	bz = l
	bA = C
	bB = j
	bC = k
	bD = 0
	bE = lq
	goto f
fg:
	lo = m.Env.PyErr_Occurred(m)
	a = m.M
	if lo == 0 {
		goto fi
	}
	to = m.G11
	tp = *(*int32)(unsafe.Add(a, uint32(to)))
	tq = m.Env.PyErr_GivenExceptionMatches(m, lo, tp)
	a = m.M
	if tq == 0 {
		goto bS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fi:
	lp = Fn7466(m, fk)
	a = m.M
	if lp == 0 {
		goto bS
	}
	aV = lp
	goto b0
fh:
	lr = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < lr {
		goto b1
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ls
	if ls != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cG
	tr = m.G1
	ts = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	P = m.Env.PyObject_VectorcallMethod(m, ts, b+24, int32(-2147483646), int32(0))
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lt {
		goto b2
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lu
	if lu != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
b2:
	lv = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < lv {
		goto b3
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = lw
	if lw != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
b3:
	fl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lx = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < lx {
		goto b4
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = ly
	if ly != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if P == 0 {
		o = g
		p = 538
		q = e
		r = f
		s = h
		t = i
		u = l
		v = C
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	tt = m.G17
	if lz == tt {
		goto b5
	}
	tu = m.G5
	if P == tu {
		goto b5
	}
	lA = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(lz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = lA + 24846
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = tv
	tw = m.G10
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = m.Env.PyErr_Format(m, tx, lA+24481, b+16)
	a = m.M
	lJ = 538
	lK = P
	lL = 0
fj:
	ed = d
	ee = 0
	ef = g
	eg = lJ
	eh = h
	ei = i
	ej = l
	ek = C
	el = j
	em = k
	en = c
	eo = lK
	ep = lL
	goto P
b6:
	lN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < lN {
		goto b7
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = lO
	if lO != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b7:
	if lM == 0 {
		W = C
		goto o
	}
	tJ = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[334])))
	tK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lQ = *(*int32)(unsafe.Add(a, uint32(tK)+72))
	if lQ == 0 {
		goto fk
	}
	tL = m.T0[lQ].(func(*base.Module, int32, int32) int32)(m, l1, lP)
	a = m.M
	aW = tL
fl:
	if aW != 0 {
		goto fm
	}
	o = g
	p = 541
	q = e
	r = f
	s = h
	t = i
	u = l
	v = C
	w = j
	x = k
	y = c
	z = d
	goto a
b5:
	lB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lB <= d4 {
		goto b8
	}
	if d4 <= lB>>1 {
		goto b8
	}
	lC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lC {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = lC + 1
fn:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d4 + 1
	tz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tz+d4<<2))) = P
fo:
	lD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < lD {
		goto b9
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = lE
	if lE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
b9:
	tB = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[334])))
	tC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(tC)+72))
	if lG == 0 {
		goto fp
	}
	tD = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, l1, lF)
	a = m.M
	V = tD
fq:
	if V != 0 {
		goto fr
	}
	o = g
	p = 540
	q = e
	r = f
	s = h
	t = i
	u = l
	v = C
	w = j
	x = k
	y = c
	z = d
	goto a
b8:
	tA = m.Env.PyList_Append(m, c, P)
	a = m.M
	if tA != -1 {
		goto fo
	}
	bq = 0
	br = 538
	bs = C
	bt = P
	goto g
fp:
	tE = m.Env.PyObject_GetAttr(m, l1, lF)
	a = m.M
	V = tE
	goto fq
fr:
	tF = m.G31
	if V == tF {
		goto ca
	}
	tG = m.G30
	if V == tG {
		goto ca
	}
	tH = m.G5
	if V != tH {
		goto fs
	}
ca:
	tI = m.G31
	lM = base.B2i32(V == tI)
	goto b6
fs:
	lH = 0
	lI = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if lH <= lI {
		lM = lI
		goto b6
	}
	lJ = 540
	lK = V
	lL = lH
	goto fj
fk:
	tM = m.Env.PyObject_GetAttr(m, l1, lP)
	a = m.M
	aW = tM
	goto fl
fm:
	tN = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[335])))
	lR = m.Env.PyNumber_Add(m, tO, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lR
	if lR == 0 {
		bq = 0
		br = 541
		bs = C
		bt = aW
		goto g
	}
	lS = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lS {
		goto cb
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lT
	if lT != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
cb:
	tP = m.G1
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	tR = *(*int32)(unsafe.Add(a, uint32(tP)+uint32(_consts[336])))
	ap = m.Env.PyNumber_Add(m, tQ, tR)
	a = m.M
	if ap == 0 {
		o = g
		p = 541
		q = e
		r = f
		s = h
		t = i
		u = l
		v = C
		w = j
		x = k
		y = c
		z = d
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lU = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < lU {
		goto cc
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = lV
	if lV != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
cc:
	lW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lX <= d5 {
		goto cd
	}
	if d5 <= lX>>1 {
		goto cd
	}
	lY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lY {
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = lY + 1
ft:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d5 + 1
	tS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(tS+d5<<2))) = ap
fu:
	lZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lZ {
		W = C
		goto o
	}
	l3 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = l3
	if l3 != 0 {
		W = C
		goto o
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	W = C
	goto o
cd:
	tT = m.Env.PyList_Append(m, c, ap)
	a = m.M
	if tT != -1 {
		goto fu
	}
	bq = lW
	br = 541
	bs = C
	bt = ap
	goto g
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t8
	t9 = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[300])))
	if aY == 0 {
		mr = aX
		ms = ad
		goto fw
	}
	mh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mh {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = mh + 1
fx:
	ua = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[301])))
	d6 = m.Env.PyObject_Vectorcall(m, ub, b+28, int32(-2147483647), aY)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d7 == 0 {
		goto ag
	}
	mi = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < mi {
		goto ag
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = mj
	if mj != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	mk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mk {
		goto ce
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ml
	if ml != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ce:
	mm = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < mm {
		goto cf
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = mn
	if mn != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cf:
	mo = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mo {
		goto cg
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = mp
	if mp != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cg:
	if d6 != 0 {
		goto fy
	}
	mq = 0
	mr = mq
	ms = mq
fw:
	bG = d
	bH = mr
	bI = g
	bJ = 542
	bK = h
	bL = i
	bM = l
	bN = W
	bO = j
	bP = k
	bQ = c
	bR = ms
	goto i
bT:
	t4 = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[298])))
	t5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mf = *(*int32)(unsafe.Add(a, uint32(t5)+72))
	if mf == 0 {
		goto fz
	}
	t6 = m.T0[mf].(func(*base.Module, int32, int32) int32)(m, l0, me)
	a = m.M
	aX = t6
fA:
	if aX != 0 {
		goto fv
	}
	goto e7
fz:
	t7 = m.Env.PyObject_GetAttr(m, l0, me)
	a = m.M
	aX = t7
	goto fA
fy:
	mt = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < mt {
		goto ch
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = mu
	if mu != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
ch:
	mv = m.G5
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < mw {
		fK = mv
		b3 = g
		b4 = e
		b5 = f
		b6 = h
		b7 = i
		b8 = l
		b9 = W
		ca = j
		cb = k
		cc = c
		cd = d
		goto ah
	}
	mx = m.G5
	*(*int32)(unsafe.Add(a, uint32(mx))) = mw + 1
	fK = mx
	b3 = g
	b4 = e
	b5 = f
	b6 = h
	b7 = i
	b8 = l
	b9 = W
	ca = j
	cb = k
	cc = c
	cd = d
	goto ah
}
