//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p38"
	"unsafe"
)

func Fn1708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eI, mi, b, eJ, b2, eK, c6, eL, c7, eM, c8, eN, c9, mj, mk, da int32
	var eO, db, eP, dc, eQ, b3, ml, mm, mn, dd, mo, mp, eR, eS, de, df int32
	var mq, dg, dh, aU, aV, mr, ms, mt, mu, eT, aW, b4, mv, di, b5, mw int32
	var mx, my, eU, mz, aX, r, bh, bi, dj, mA, mB, mC, eV, aC, aD, aE int32
	var mD, Z, bj, mE, dk, dl, dm, eW, dn, eX, eY, eZ, e0, mF, b6, b7 int32
	var b8, b9, e1, f, e, c, e2, e3, e4, e5, mG, e6, mH, aY, e7, e8 int32
	var e9, fa, fb, fc, mI, mJ, aF, do, mK, fd, dp, ca, fe, h, ff, fg int32
	var fh, fi, mL, mM, dq, bk, fj, fk, dr, ds, fl, fm, au, cb, cc, cd int32
	var fn, av, fo, fp, fq, fr, ce, mN, fs, mO, ft, mP, mQ, P, dt, fu int32
	var fv, fw, cf, mR, mS, g, fx, du, fy, fz, fA, fB, i, N, mT, fC int32
	var mU, fD, fE, mV, dv, mW, bl, fF, fG, mX, mY, mZ, m0, m1, fH, ap int32
	var m2, m3, aZ, bm, fI, fJ, dw, dx, fK, fL, cg, aG, ch, ci, m4, m5 int32
	var m6, fM, m7, cj, fN, fO, ck, fP, fQ, aq, m8, cl, fR, m9, na, fS int32
	var fT, nb, cm, nc, fU, nd, cn, aa, dy, fV, fW, fX, ne, d, co, t int32
	var nf, ng, fY, a0, nh, dz, fZ, dA, f0, dB, f1, ni, cp, dC, dD, f2 int32
	var nj, nk, nl, bn, f3, f4, nm, nn, no, f5, np, f6, f7, f8, a1, nq int32
	var f9, nr, ga, ns, nt, Q, gb, nu, gc, nv, nw, nx, ny, nz, aw, gd int32
	var ge, ab, a2, nA, nB, nC, gf, gg, R, gh, gi, gj, dE, a3, dF, dG int32
	var ac, ai, aj, ax, nD, nE, nF, O, gk, gl, gm, K, gn, gp, nG, gq int32
	var nH, gr, nI, nJ, s, a4, gs, gt, dH, gu, cq, gv, gw, gx, gy, nK int32
	var dI, nL, bo, gz, gA, nM, nN, nO, gB, ar, nP, nQ, cr, dJ, gC, gD int32
	var gE, gF, bp, gG, gH, gI, gJ, nR, cs, gK, gL, gM, gN, ct, as, nS int32
	var nT, nU, nV, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, nW, dK, nX int32
	var bq, gY, gZ, nY, nZ, n0, g0, dL, g1, g2, ay, n1, n2, cu, dM, g3 int32
	var g4, g5, g6, br, g7, a5, g8, g9, ak, ha, hb, hc, hd, dN, n3, n4 int32
	var n5, n6, he, hf, hg, hh, hi, hj, hk, dO, hl, hm, ad, a6, n7, hn int32
	var n8, ho, n9, oa, ae, ob, oc, od, oe, hp, hq, hr, hs, ht, af, of int32
	var hu, og, hv, oh, oi, aH, hw, oj, ok, ol, dP, hx, hy, hz, hA, hB int32
	var hC, hD, om, hE, on, hF, oo, op, al, dQ, ag, hG, oq, hH, or, hI int32
	var os, ot, aI, hJ, ou, ov, ow, hK, hL, hM, hN, ox, oy, oz, oA, oB int32
	var hO, dR, oC, oD, oE, oF, oG, oH, hP, hQ, oI, oJ, dS, bs, hR, hS int32
	var dT, dU, hT, hU, aJ, cv, cw, oK, oL, cx, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, oM, h5, cy, dV, h6, h7, S, T, U, V, W, cz int32
	var oN, h8, oO, h9, oP, oQ, aK, ia, dW, oR, ib, oS, ic, oT, oU, aL int32
	var id, ie, ig, ih, dX, oV, ii, ij, ik, il, oW, im, oX, in, oY, oZ int32
	var cA, io, dY, aM, o0, dZ, ip, o1, o2, iq, ir, o3, is, o4, it, o5 int32
	var o6, cB, iu, cC, bt, o7, d0, iv, o8, o9, iw, am, d1, ix, az, iy int32
	var iz, pa, pb, iA, iB, a7, cD, bu, pc, iC, d2, X, aN, pd, pe, iD int32
	var bv, pf, d3, iE, d4, iF, d5, iG, d6, iH, iI, pg, ph, pi, d7, iJ int32
	var iK, iL, cE, pj, iM, iN, iO, iP, pk, d8, iQ, pl, pm, pn, iR, po int32
	var iS, pp, pq, cF, bw, cG, iT, an, iU, pr, ps, bx, iV, iW, d9, iX int32
	var iY, pt, aO, iZ, pu, pv, pw, i0, i1, i2, i3, i4, i5, cH, i6, px int32
	var ea, i7, i8, i9, ja, by, jb, jc, jd, cI, je, jf, a8, ao, jg, jh int32
	var py, ji, pz, jj, pA, pB, cJ, jk, pC, jl, pD, jm, pE, pF, cK, at int32
	var jn, bz, pG, eb, pH, ec, jo, jp, cL, jq, jr, bA, bB, js, jt, a9 int32
	var ju, ba, jv, jw, jx, jy, jz, pI, pJ, bC, bD, jA, jB, ed, ee, jC int32
	var jD, bb, cM, aA, cN, pK, pL, aP, jE, pM, jF, jG, jH, jI, jJ, jK int32
	var jL, ef, jM, jN, jO, eg, bc, bd, be, bf, bg, jP, eh, ei, ej, cO int32
	var cP, cQ, bE, ek, el, em, en, eo, ep, eq, jQ, cR, cS, cT, cU, cV int32
	var jR, jS, jT, jU, jV, jW, jX, er, es, et, eu, ev, bF, bG, bH, jY int32
	var jZ, j0, j1, j2, j3, j4, ew, ex, ey, ez, eA, eB, eC, eD, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km int32
	var kn, ko, kp, kq, kr, bI, ks, kt, ku, kv, kw, kx, ky, aQ, j, kz int32
	var kA, kB, pN, kC, pO, kD, pP, pQ, aR, eE, pR, kE, pS, kF, pT, pU int32
	var aS, kG, kH, kI, kJ, kK, kL, kM, pV, kN, pW, kO, pX, pY, aT, kP int32
	var pZ, kQ, kR, kS, kT, kU, ah, kV, eF, eG, eH, bJ, kW, kX, kY, kZ int32
	var k0, k1, k2, k3, aB, k4, cW, k5, k6, k7, k8, k9, Y, la, lb, lc int32
	var ld, le, lf, L, u, k, l, n, v, w, x, o, p, q, y, z int32
	var A, B, C, D, E, F, G, H, I, J, cX, lg, lh, li, lj, lk int32
	var ll, lm, ln, cY, lo, lp, lq, lr, ls, lt, lu, lv, lw, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, lx, ly, lz int32
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, cZ, l5, l6, c0, l7 int32
	var l8, c1, l9, ma, b0, c2, p0, p1, p2, c3, mb, mc, c4, md, me, c5 int32
	var mf, mg, mh, b1 int32
	var p3, p4 int64
	_, _, _ = mn, nx, p2
	eI = 0
	mi = m.G0
	b = mi - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	eJ = m.G1
	p3 = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p4
	if l3 == eI {
		goto as
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 < 0 {
		goto e
	}
	if b2 == 0 {
		goto as
	}
	eK = l1 + l2<<2
	switch l2 {
	case 0:
		goto bz
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3 + 52713
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b3 + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3 + 20997
	ml = m.G15
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_Format(m, mm, b3+99579, b+16)
	a = m.M
f:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c4 == 0 {
		goto p
	}
	md = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < md {
		goto p
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = me
	if me != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
p:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c5 == 0 {
		goto q
	}
	mf = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mf {
		goto q
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mg
	if mg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
q:
	mh = m.G1
	Fn1535(m, mh+52695, 236, mh+1545)
	a = m.M
	b1 = 0
g:
	m.G0 = b + 144
	return b1
e:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c3 == 0 {
		goto f
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mb {
		goto f
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = mc
	if mc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c2 + 52713
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2 + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c2 + 20997
	p0 = m.G15
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = m.Env.PyErr_Format(m, p1, c2+99579, b+48)
	a = m.M
	goto e
bC:
	b0 = aV + 2
	goto c
bD:
	b0 = aV + 3
	goto c
bE:
	b0 = l2 + df
	goto c
h:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = di
	b5 = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = my
	eU = 242
	mz = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[5])))
	aX = Fn1523(m, mz, b+96, 3)
	a = m.M
	if aX != 0 {
		goto bF
	}
	r = 0
	u = r
	k = r
	l = r
	n = di
	v = r
	w = r
	x = eU
	o = r
	p = r
	q = r
	y = r
	z = r
	A = r
	B = r
	C = r
	D = r
	E = r
	F = r
	G = r
	H = r
	I = r
	J = r
a:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cX == 0 {
		goto r
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lg {
		goto r
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lh
	if lh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	li = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < li {
		goto s
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lj
	if lj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	lk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lk {
		goto t
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ll
	if ll != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	lm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lm {
		goto u
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ln
	if ln != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cY == 0 {
		goto v
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lo {
		goto v
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = lp
	if lp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
v:
	if p == 0 {
		goto w
	}
	lq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lq {
		goto w
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lr
	if lr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	ls = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ls {
		goto x
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lt
	if lt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if n == 0 {
		goto y
	}
	lu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lu {
		goto y
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lv
	if lv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	lw = m.G1
	Fn1535(m, lw+52695, x, lw+1545)
	a = m.M
	bK = 0
	bL = u
	bM = v
	bN = w
	bO = y
	bP = z
	bQ = A
	bR = B
	bS = C
	bT = D
	bU = E
	bV = F
	bW = G
	bX = H
	bY = I
	bZ = J
bG:
	if bZ == 0 {
		goto z
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lx {
		goto z
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ly
	if ly != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
z:
	if bN == 0 {
		goto A
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < lz {
		goto A
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lA
	if lA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
A:
	if bM == 0 {
		goto B
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lB {
		goto B
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lC
	if lC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
B:
	if bY == 0 {
		goto C
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lD {
		goto C
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lE
	if lE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
C:
	if bX == 0 {
		goto D
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < lF {
		goto D
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = lG
	if lG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
D:
	if bW == 0 {
		goto E
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < lH {
		goto E
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lI
	if lI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
E:
	if bV == 0 {
		goto F
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lJ {
		goto F
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lK
	if lK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	if bL == 0 {
		goto G
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lL {
		goto G
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lM
	if lM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
G:
	if bU == 0 {
		goto H
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lN {
		goto H
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lO
	if lO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
H:
	if bT == 0 {
		goto I
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lP {
		goto I
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lQ
	if lQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
I:
	if bS == 0 {
		goto J
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < lR {
		goto J
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = lS
	if lS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
J:
	if bR == 0 {
		goto K
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < lT {
		goto K
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = lU
	if lU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
K:
	if bQ == 0 {
		goto L
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lV {
		goto L
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lW
	if lW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
L:
	if bP == 0 {
		goto M
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < lX {
		goto M
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = lY
	if lY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
M:
	if bO == 0 {
		goto N
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lZ {
		goto N
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = l4
	if l4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
N:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cZ == 0 {
		goto O
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < l5 {
		goto O
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = l6
	if l6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
O:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c0 == 0 {
		goto P
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < l7 {
		goto P
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = l8
	if l8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
P:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c1 == 0 {
		b1 = bK
		goto g
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < l9 {
		b1 = bK
		goto g
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ma
	if ma != 0 {
		b1 = bK
		goto g
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	b1 = bK
	goto g
av:
	eR = 3
	eS = l2 & eR
	if eS == eR {
		dh = l2
		goto bH
	}
	de = b + 80 + l2<<2
	df = 0
bI:
	mq = *(*int32)(unsafe.Add(a, uint32(de)))
	if mq == 0 {
		goto bE
	}
	dg = df + 1
	if eS^dg != 3 {
		de = de + 4
		df = dg
		goto bI
	}
	dh = l2 + dg
bH:
	if uint32(l2) < 3 {
		goto h
	}
	aU = b + 80 + dh<<2
	aV = dh
bJ:
	mr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if mr == 0 {
		b0 = aV
		goto c
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if ms != 0 {
		goto bK
	}
	b0 = aV + 1
	goto c
bz:
	dd = 0
	mo = m.G1
	mp = Fn1673(m, l3, eK, b+96, dd, b+80, l2, b2, mo+52713, dd)
	a = m.M
	if mp < dd {
		goto e
	}
	goto av
as:
	if l2 != 3 {
		goto bB
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	eO = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < eO {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = eO + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < eP {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = eP + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < eQ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = eQ + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	goto h
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eN {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eN + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c8
	c9 = 0
	mj = m.G1
	mk = Fn1673(m, l3, eK, b+96, c9, b+80, l2, b2, mj+52713, c9)
	a = m.M
	if mk < c9 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto av
au:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < eM {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = eM + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	goto at
bA:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < eL {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = eL + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	goto au
bK:
	mt = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	if mt == 0 {
		goto bC
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	if mu == 0 {
		goto bD
	}
	eT = aV + 4
	if eT != 3 {
		aU = aU + 16
		aV = eT
		goto bJ
	}
	goto h
bF:
	bh = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	dj = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mC
	eV = bi
	aC = bi
	aD = bi
	aE = bi
bR:
	mD = *(*int32)(unsafe.Add(a, uint32(b+96+eV<<2)))
	Z = Fn1524(m, aX, mD)
	a = m.M
	if Z == 0 {
		goto bS
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Z)))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	switch mE {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2:
		goto bV
	default:
		dn = bj
		eX = aC
		eY = aD
		eZ = aE
	}
bW:
	if 1073741823 < dn {
		goto aw
	}
	e0 = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e0
	if e0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b6 = mF
	b7 = eX
	b8 = eY
	b9 = eZ
ax:
	e1 = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e1
	if b6 < 2 {
		eV = e1
		aC = b7
		aD = b8
		aE = b9
		goto bR
	}
	f = b7
	e = b8
	c = b9
bX:
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e2 {
		goto ay
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e3
	if e3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ay:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e4
	e5 = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mG
	e6 = 244
	mH = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[7])))
	aY = Fn1523(m, mH, b+96, 1)
	a = m.M
	if aY != 0 {
		goto bY
	}
	e7 = e4
	e8 = f
	e9 = e
	fa = e6
	fb = c
bZ:
	la = e7
	lb = e8
	lc = e9
	ld = fa
	le = 0
	lf = fb
b0:
	L = 0
	u = L
	k = L
	l = L
	n = la
	v = lb
	w = lc
	x = ld
	o = le
	p = L
	q = L
	y = L
	z = L
	A = L
	B = L
	C = L
	D = L
	E = L
	F = L
	G = L
	H = L
	I = L
	J = lf
	goto a
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[6])))
	aF = Fn1524(m, aY, mJ)
	a = m.M
	if aF != 0 {
		goto b1
	}
	la = 0
	lb = f
	lc = e
	ld = e6
	le = fc
	lf = c
	goto b0
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	f = Z
	e = aD
	c = aE
	goto bX
bS:
	e7 = 0
	e8 = aC
	e9 = aD
	fa = eU
	fb = aE
	goto bZ
Q:
	eW = bj + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eW
	dn = eW
	eX = dk
	eY = dl
	eZ = dm
	goto bW
bV:
	if 1073741824 <= bj {
		goto b2
	}
	dk = Z
	dl = aD
	dm = aE
	goto Q
bU:
	if 1073741824 <= bj {
		goto b3
	}
	dk = aC
	dl = Z
	dm = aE
	goto Q
bT:
	if !(1073741824 <= bj) {
		dk = aC
		dl = aD
		dm = Z
		goto Q
	}
	b6 = 0
	b7 = aC
	b8 = aD
	b9 = Z
	goto ax
b3:
	b6 = 1
	b7 = aC
	b8 = Z
	b9 = aE
	goto ax
b1:
	do = *(*int32)(unsafe.Add(a, uint32(aF)))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mK != 0 {
		dp = do
		ca = 0
		goto az
	}
	if do <= 1073741823 {
		goto b4
	}
	h = aF
R:
	ff = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ff {
		goto aA
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fg
	if fg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aA:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fi {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fi + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	mL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mM = m.G23
	if mL != mM {
		au = fh
		cb = -2147483647
		cc = bh
		goto S
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fj {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fj + 1
b6:
	fk = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < fk {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = fk + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = 2
	ds = b + 96
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fl {
		au = bk
		cb = dr
		cc = ds
		goto S
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fm
	if fm != 0 {
		au = bk
		cb = dr
		cc = ds
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	au = bk
	cb = dr
	cc = ds
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fn = 0
	av = Fn1528(m, cd, cc, cb, fn)
	a = m.M
	if au == fn {
		goto T
	}
	fo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fo {
		goto T
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fp
	if fp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	fq = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fq {
		goto aB
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = fr
	if fr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aB:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	if av == ce {
		k4 = ce
		goto aC
	}
	mN = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[8])))
	mO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if ft == 0 {
		goto b8
	}
	mP = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, av, fs)
	a = m.M
	P = mP
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	if P != 0 {
		goto ca
	}
	dt = 0
	k5 = dt
	k6 = ce
	k7 = dt
	k8 = dt
	k9 = av
cb:
	Y = 0
	u = Y
	k = k5
	l = Y
	n = k6
	v = f
	w = e
	x = 246
	o = k7
	p = k8
	q = k9
	y = Y
	z = Y
	A = Y
	B = Y
	C = Y
	D = Y
	E = Y
	F = Y
	G = Y
	H = Y
	I = h
	J = c
	goto a
az:
	if 1073741823 < dp {
		h = ca
		goto R
	}
	fe = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fe
	if fe != 0 {
		h = ca
		goto R
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	h = ca
	goto R
b4:
	fd = do + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fd
	dp = fd
	ca = aF
	goto az
aC:
	cW = 0
	k5 = cW
	k6 = k4
	k7 = cW
	k8 = cW
	k9 = cW
	goto cb
b8:
	mQ = m.Env.PyObject_GetAttr(m, av, fs)
	a = m.M
	P = mQ
	goto b9
ca:
	fu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fu {
		goto aD
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fv
	if fv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	fw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fw {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fw + 1
cc:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	g = m.Env.PyObject_VectorcallMethod(m, mS, b+96, int32(-2147483647), cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	fx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fx {
		goto U
	}
	du = fx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		fz = du
		goto cd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fy {
		goto U
	}
	fz = fy
cd:
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fA
	if fA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fB
	if g == fB {
		k4 = cf
		goto aC
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i == 0 {
		N = 0
		u = N
		k = N
		l = N
		n = cf
		v = f
		w = e
		x = 247
		o = N
		p = N
		q = N
		y = N
		z = N
		A = N
		B = N
		C = N
		D = N
		E = N
		F = N
		G = N
		H = g
		I = h
		J = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	mT = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < fC {
		goto ce
	}
	mU = m.G5
	*(*int32)(unsafe.Add(a, uint32(mU))) = fC + 1
ce:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fD
	fE = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[10])))
	dv = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[11])))
	mW = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, mV, dv, mW)
	a = m.M
	if bl == fD {
		goto cf
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fF {
		ap = bl
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fF + 1
	ap = bl
aE:
	m2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	m3 = m.G23
	if m2 == m3 {
		goto cg
	}
	cg = 0
	aG = ap
	ch = -2147483645
	ci = b + 96 | 4
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	m4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = m4
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = m6
	fM = 0
	m7 = Fn1528(m, aG, ci, ch, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = m7
	cj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cj == fM {
		goto W
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fN {
		goto W
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fO
	if fO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
W:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	fP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fP {
		goto aF
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fQ
	if fQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aF:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m8 = m.G5
	cl = 251
	if aq == 0 {
		eF = ck
		eG = cl
		eH = m8
		goto X
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m9 = m.G31
	if fR == m9 {
		goto ch
	}
	na = m.G32
	if fR != na {
		goto ci
	}
ch:
	fS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fS + 1
cj:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fT
	aa = aq
	dy = fT
ck:
	fV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fV {
		goto aG
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fW
	if fW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fX
	ne = m.G5
	d = ne
	co = fX
Y:
	t = co
cl:
	if dy != 0 {
		goto cm
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ng = m.G31
	fY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if nf != ng {
		goto cn
	}
	if fY <= a0 {
		goto i
	}
	nh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(nh+a0<<2)))
	fZ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if fZ < 1073741824 {
		dB = dz
		f1 = fZ
		goto aH
	}
	cp = dz
	dC = a0
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dC + 1
	j = cp
co:
	if t == 0 {
		goto Z
	}
	kz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kz {
		goto Z
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kA
	if kA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kB
	pN = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[13])))
	pO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if kD == kB {
		goto cp
	}
	pP = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, j, kC)
	a = m.M
	aR = pP
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	eE = 0
	if aR == eE {
		goto aJ
	}
	pR = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[14])))
	pS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if kF == 0 {
		goto cr
	}
	pT = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, j, kE)
	a = m.M
	aS = pT
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	if aS == 0 {
		goto aJ
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kG {
		goto aK
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kH
	if kH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	kI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kI {
		goto aL
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kJ
	if kJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if aR != aS {
		goto ct
	}
	kK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kK {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = kK + 1
cu:
	kL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kL {
		d = j
		co = j
		goto Y
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kM
	if kM != 0 {
		d = j
		co = j
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = j
	co = j
	goto Y
aM:
	aB = 0
	u = aB
	k = kW
	l = kX
	n = kY
	v = f
	w = e
	x = kZ
	o = k0
	p = k1
	q = k2
	y = aB
	z = aB
	A = aB
	B = aB
	C = aB
	D = aB
	E = aB
	F = k3
	G = i
	H = g
	I = h
	J = c
	goto a
X:
	bJ = 0
	kW = bJ
	kX = bJ
	kY = eF
	kZ = eG
	k0 = bJ
	k1 = bJ
	k2 = bJ
	k3 = eH
	goto aM
aN:
	eF = 0
	eG = 251
	eH = kV
	goto X
cf:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cv
	}
	mX = m.G18
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.G5
	m0 = m.Env.PyErr_GivenExceptionMatches(m, fG, mY)
	a = m.M
	if m0 == 0 {
		kV = mZ
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	m1 = m.G5
	fH = Fn1538(m, dv)
	a = m.M
	if fH == 0 {
		kV = m1
		goto aN
	}
	ap = fH
	goto aE
cg:
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fI + 1
cw:
	fJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fJ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fJ + 1
cx:
	dw = 4
	dx = b + 96
	fK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fK {
		cg = aZ
		aG = bm
		ch = dw
		ci = dx
		goto V
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fL
	if fL != 0 {
		cg = aZ
		aG = bm
		ch = dw
		ci = dx
		goto V
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	cg = aZ
	aG = bm
	ch = dw
	ci = dx
	goto V
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	nb = m.G5
	cm = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	if cm == 0 {
		eF = ck
		eG = cl
		eH = nb
		goto X
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(nc)+112))
	nd = m.G5
	if fU != 0 {
		aa = cm
		dy = fU
		goto ck
	}
	cn = 0
	kW = cn
	kX = cm
	kY = ck
	kZ = cl
	k0 = cn
	k1 = cn
	k2 = cn
	k3 = nd
	goto aM
aO:
	ah = 0
	u = j
	k = ah
	l = aa
	n = kT
	v = f
	w = e
	x = kU
	o = ah
	p = ah
	q = ah
	y = ah
	z = ah
	A = ah
	B = ah
	C = ah
	D = ah
	E = ah
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
aJ:
	kT = eE
	kU = 252
	goto aO
cy:
	kT = kS
	kU = 255
	goto aO
aP:
	aQ = 0
	u = t
	k = ks
	l = kt
	n = ku
	v = f
	w = e
	x = kv
	o = kw
	p = kx
	q = ky
	y = aQ
	z = aQ
	A = aQ
	B = aQ
	C = aQ
	D = aQ
	E = aQ
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
i:
	f3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f3 {
		goto aQ
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f4
	if f4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	nm = m.G5
	nn = m.G10
	no = m.G9
	f5 = base.B2i32(d == no) | (base.B2i32(d == nn) | base.B2i32(d == nm))
	if f5 != 1 {
		goto cz
	}
	np = m.G9
	f8 = base.B2i32(d == np)
cA:
	if f8 != 0 {
		goto cB
	}
	a1 = 0
	S = a1
	T = a1
	U = a1
	V = a1
	W = a1
	cz = a1
aa:
	oN = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[15])))
	oO = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if h9 == 0 {
		goto cC
	}
	oP = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, aW, h8)
	a = m.M
	aK = oP
cD:
	ia = 276
	dW = 0
	if aK == dW {
		cP = dW
		cQ = ia
		goto j
	}
	oR = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[16])))
	oS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(oS)+72))
	if ic == 0 {
		goto cE
	}
	oT = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, h, ib)
	a = m.M
	aL = oT
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	if aL == 0 {
		eh = aK
		ei = dW
		ej = ia
		goto ab
	}
	id = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < id {
		goto aR
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ie
	if ie != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aR:
	ig = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ig {
		goto aS
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ih
	if ih != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aS:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dX
	if f5 == dX {
		goto cG
	}
	oV = m.G9
	ij = base.B2i32(d == oV)
cH:
	ik = 0
	if ij != 0 {
		goto cI
	}
	bA = ik
	bB = 0
aT:
	js = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < js {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = js + 1
cJ:
	jt = 298
	a9 = Fn1711(m, i)
	a = m.M
	if a9 != 0 {
		goto cK
	}
	ju = 0
	jv = ju
	jw = ju
cL:
	jx = 0
	u = t
	k = jx
	l = jx
	n = 0
	v = f
	w = e
	x = jt
	o = jv
	p = jw
	q = e
	y = bA
	z = bB
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cm:
	dD = m.T0[dy].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dD
	if dD != 0 {
		j = dD
		goto co
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 == 0 {
		goto i
	}
	nj = m.G27
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = Fn1560(m, f2, nk)
	a = m.M
	if nl != 0 {
		goto cM
	}
	bn = 0
	ks = bn
	kt = aa
	ku = bn
	kv = cl
	kw = bn
	kx = bn
	ky = bn
	goto aP
aH:
	*(*int32)(unsafe.Add(a, uint32(dB))) = f1 + 1
	ni = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cp = dB
	dC = ni
	goto aI
cn:
	if fY <= a0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aa+16+a0<<2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < f0 {
		cp = dA
		dC = a0
		goto aI
	}
	dB = dA
	f1 = f0
	goto aH
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aU:
	bI = 0
	ks = bI
	kt = bI
	ku = kq
	kv = kr
	kw = bI
	kx = bI
	ky = bI
	goto aP
cz:
	f6 = 0
	f7 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if f6 <= f7 {
		f8 = f7
		goto cA
	}
	kq = f6
	kr = 257
	goto aU
aV:
	u = t
	k = kg
	l = aw
	n = kh
	v = f
	w = e
	x = ki
	o = kj
	p = kk
	q = kl
	y = km
	z = kn
	A = ko
	B = kp
	C = K
	D = O
	E = Q
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
aW:
	kg = j7
	kh = j8
	ki = j9
	kj = ka
	kk = kb
	kl = kc
	km = kd
	kn = ke
	ko = kf
	kp = j6
	goto aV
ac:
	j5 = 0
	j6 = ew
	j7 = ex
	j8 = ey
	j9 = ez
	ka = eA
	kb = eB
	kc = eC
	kd = j5
	ke = j5
	kf = eD
	goto aW
aX:
	j4 = 0
	ew = jZ
	ex = j4
	ey = j0
	ez = j1
	eA = j2
	eB = j3
	eC = j4
	eD = R
	goto ac
d:
	jY = 0
	jZ = bF
	j0 = bG
	j1 = bH
	j2 = jY
	j3 = jY
	goto aX
ad:
	bF = s
	bG = ev
	bH = 263
	goto d
ae:
	bF = s
	bG = eu
	bH = 264
	goto d
af:
	jZ = er
	j0 = es
	j1 = et
	j2 = 0
	j3 = ct
	goto aX
k:
	er = ad
	es = 0
	et = 271
	goto af
aY:
	jX = 0
	j6 = ad
	j7 = jR
	j8 = jS
	j9 = jT
	ka = jU
	kb = jV
	kc = jW
	kd = jX
	ke = jX
	kf = af
	goto aW
l:
	jR = cR
	jS = cS
	jT = cT
	jU = cU
	jV = cV
	jW = c
	goto aY
cB:
	nq = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[17])))
	nr = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if ga == 0 {
		goto cN
	}
	ns = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, aW, f9)
	a = m.M
	Q = ns
cO:
	if Q != 0 {
		goto cP
	}
	kq = 0
	kr = 258
	goto aU
cN:
	nt = m.Env.PyObject_GetAttr(m, aW, f9)
	a = m.M
	Q = nt
	goto cO
cP:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gb
	nu = m.G5
	if b4 != nu {
		goto cQ
	}
	gc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gc + 15672
	nv = m.G4
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, gc+99830, b)
	a = m.M
	ge = 259
cR:
	ab = 0
	u = t
	k = ab
	l = ab
	n = gb
	v = f
	w = e
	x = ge
	o = ab
	p = ab
	q = ab
	y = ab
	z = ab
	A = ab
	B = ab
	C = ab
	D = ab
	E = Q
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cS:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	nA = m.G5
	nB = m.G10
	nC = m.G9
	gf = base.B2i32(Q == nC)
	gg = a2
	R = a2
	gh = a2
	gi = a2
	gj = a2
cT:
	dE = gg
	a3 = gh
	dF = gi
	dG = gj
aZ:
	ac = dE
	ai = dF
	aj = dG
a0:
	ax = 0
	nD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	nF = Fn1698(m, aw, nD, b+136, b+132, b+140, nE)
	a = m.M
	switch nF + 1 {
	case 0:
		u = t
		k = ax
		l = aw
		n = ax
		v = f
		w = e
		x = gd
		o = ax
		p = ax
		q = ax
		y = ax
		z = ax
		A = R
		B = ac
		C = ai
		D = aj
		E = Q
		F = d
		G = i
		H = g
		I = h
		J = c
		goto a
	case 1:
		goto cU
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aj == 0 {
		goto ag
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gk {
		goto ag
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gl
	if gl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gm
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ai == gm {
		goto ah
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gn {
		goto ah
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gp
	if gp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ah:
	nG = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[18])))
	nH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if gr == 0 {
		goto cV
	}
	nI = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, K, gq)
	a = m.M
	s = nI
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	if s != 0 {
		goto cX
	}
	a4 = 0
	kg = a4
	kh = ax
	ki = 260
	kj = a4
	kk = a4
	kl = a4
	km = a4
	kn = a4
	ko = R
	kp = ac
	goto aV
cQ:
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[19])))
	aw = Fn1699(m, b4, 0, nz, b+128, b+124)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	gd = 259
	if aw != 0 {
		goto cS
	}
	ge = gd
	goto cR
m:
	n7 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[20])))
	n8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ho = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if ho == 0 {
		goto cY
	}
	n9 = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, K, hn)
	a = m.M
	ae = n9
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ae
	if ae == 0 {
		goto k
	}
	ob = m.G9
	if ae == ob {
		goto a1
	}
	oc = m.G10
	if ae == oc {
		goto a1
	}
	od = m.G5
	if ae != od {
		goto c0
	}
a1:
	oe = m.G9
	hr = base.B2i32(ae == oe)
c1:
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto a2
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a2:
	af = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	if hr != 0 {
		goto c2
	}
	if af == 0 {
		goto k
	}
	of = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[21])))
	og = *(*int32)(unsafe.Add(a, uint32(a6)))
	hv = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if hv == 0 {
		goto c3
	}
	oh = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, K, hu)
	a = m.M
	aH = oh
c4:
	if aH == 0 {
		goto k
	}
	hw = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[21])))
	ol = m.Env.PyDict_SetItem(m, af, ok, aH)
	a = m.M
	if hw <= ol {
		goto c5
	}
	dP = 0
	ew = ad
	ex = dP
	ey = hw
	ez = 271
	eA = dP
	eB = dP
	eC = aH
	eD = R
	goto ac
c6:
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hk {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = hk + 1
c7:
	dO = K + 4
	hl = *(*int32)(unsafe.Add(a, uint32(s)))
	if hl <= 1073741823 {
		goto c8
	}
	ad = O
	a6 = dO
	goto m
a3:
	n1 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	n2 = m.G23
	if n1 == n2 {
		goto c9
	}
	br = ay
	g7 = bh
	a5 = 0
	g8 = -2147483647
da:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	g9 = 0
	ak = Fn1528(m, br, g7, g8, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	if a5 == g9 {
		goto ai
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ha {
		goto ai
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hb
	if hb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ai:
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto a4
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a4:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dN
	if ak == dN {
		eu = dN
		goto ae
	}
	n3 = m.G9
	if ak == n3 {
		goto a5
	}
	n4 = m.G10
	if ak == n4 {
		goto a5
	}
	n5 = m.G5
	if ak != n5 {
		goto db
	}
a5:
	n6 = m.G9
	hg = base.B2i32(ak == n6)
dc:
	hh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hh {
		goto a6
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hi
	if hi != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a6:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hj
	if hg == hj {
		dE = s
		a3 = gW
		dF = K
		dG = O
		goto aZ
	}
	goto c6
cU:
	g1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g1 {
		S = R
		T = ac
		U = ai
		V = aj
		W = Q
		cz = a3
		goto aa
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g2
	if g2 != 0 {
		S = R
		T = ac
		U = ai
		V = aj
		W = Q
		cz = a3
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	S = R
	T = ac
	U = ai
	V = aj
	W = Q
	cz = a3
	goto aa
dd:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gx
	gy = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[10])))
	dI = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[22])))
	nL = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, nK, dI, nL)
	a = m.M
	if bo == gx {
		goto de
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gz {
		ar = bo
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gz + 1
	ar = bo
a7:
	nP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	nQ = m.G23
	if nP == nQ {
		goto df
	}
	bp = ar
	gG = 0
	gH = bh
	gI = -2147483647
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gG
	gJ = 0
	nR = Fn1528(m, bp, gH, gI, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nR
	cs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cs == gJ {
		goto aj
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gK {
		goto aj
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = gL
	if gL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gM {
		goto a8
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gN
	if gN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a8:
	ct = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if as != 0 {
		goto dh
	}
	er = s
	es = 0
	et = 263
	goto af
cV:
	nJ = m.Env.PyObject_GetAttr(m, K, gq)
	a = m.M
	s = nJ
	goto cW
cX:
	if ac == 0 {
		goto ak
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gs {
		goto ak
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gt
	if gt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dH
	gu = m.Env.PyDict_Contains(m, i, O)
	a = m.M
	if gu < dH {
		gw = dH
		goto di
	}
	if gu == 1 {
		ac = s
		ai = K
		aj = O
		goto a0
	}
	cq = 0
	gv = m.Env.PyDict_Contains(m, i, s)
	a = m.M
	if cq <= gv {
		goto dj
	}
	gw = cq
di:
	bF = s
	bG = gw
	bH = 261
	goto d
dj:
	if gv == 1 {
		ac = s
		ai = K
		aj = O
		goto a0
	}
	goto dd
de:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto dk
	}
	nM = m.G18
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, gA, nN)
	a = m.M
	if nO == 0 {
		ev = cq
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	gB = Fn1538(m, dI)
	a = m.M
	if gB == 0 {
		ev = cq
		goto ad
	}
	ar = gB
	goto a7
df:
	cr = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gC + 1
dl:
	gD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gD {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gD + 1
dm:
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gE {
		goto a9
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gF
	if gF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a9:
	bp = dJ
	gG = cr
	gH = b + 96
	gI = 2
	goto dg
dh:
	nS = m.G9
	if as == nS {
		goto ba
	}
	nT = m.G10
	if as == nT {
		goto ba
	}
	nU = m.G5
	if as != nU {
		goto dn
	}
ba:
	nV = m.G9
	gQ = base.B2i32(as == nV)
do:
	gR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gR {
		goto bb
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gS
	if gS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if gQ != 0 {
		goto dp
	}
	if gf|(base.B2i32(Q == nB)|base.B2i32(Q == nA)) != 0 {
		gV = gf
		goto dq
	}
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if gU < gT {
		eu = gT
		goto ae
	}
	gV = gU
dq:
	gW = 1
	if gV == 0 {
		dE = s
		a3 = gW
		dF = K
		dG = O
		goto aZ
	}
	gX = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[10])))
	dK = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[22])))
	nX = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, nW, dK, nX)
	a = m.M
	if bq == 0 {
		goto dr
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gY {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gY + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	ay = bq
	goto a3
dn:
	gO = 0
	gP = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if gP < gO {
		ev = gO
		goto ad
	}
	gQ = gP
	goto do
dp:
	ad = s
	a6 = K + 4
	goto m
dr:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto bc
	}
	nY = m.G18
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_GivenExceptionMatches(m, gZ, nZ)
	a = m.M
	if n0 != 0 {
		goto dt
	}
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g0
	bF = s
	bG = g0
	bH = 264
	goto d
bc:
	dL = Fn1538(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dL
	if dL != 0 {
		ay = dL
		goto a3
	}
	er = s
	es = 0
	et = 264
	goto af
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
c9:
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < g3 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = g3 + 1
du:
	g4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < g4 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = g4 + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	g5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g5 {
		goto bd
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g6
	if g6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bd:
	br = cu
	g7 = b + 96
	a5 = dM
	g8 = 2
	goto da
db:
	he = 0
	hf = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if hf < he {
		eu = he
		goto ae
	}
	hg = hf
	goto dc
c8:
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hm
	if hm != 0 {
		ad = O
		a6 = dO
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ad = O
	a6 = dO
	goto m
cY:
	oa = m.Env.PyObject_GetAttr(m, K, hn)
	a = m.M
	ae = oa
	goto cZ
c0:
	hp = 0
	hq = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if hp <= hq {
		hr = hq
		goto c1
	}
	bF = ad
	bG = hp
	bH = 271
	goto d
n:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	if R == hz {
		goto al
	}
	hA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hA {
		goto al
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hB
	if hB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hD {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hD + 1
dw:
	om = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[23])))
	on = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if hF == 0 {
		goto dx
	}
	oo = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, c, hE)
	a = m.M
	al = oo
dy:
	if al != 0 {
		goto dz
	}
	dQ = 0
	cR = dQ
	cS = dQ
	cT = 273
	cU = dQ
	cV = ct
	goto l
c2:
	if af == 0 {
		goto k
	}
	goto n
c3:
	oi = m.Env.PyObject_GetAttr(m, K, hu)
	a = m.M
	aH = oi
	goto c4
c5:
	hx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hx {
		goto n
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hy
	if hy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto n
dx:
	op = m.Env.PyObject_GetAttr(m, c, hE)
	a = m.M
	al = op
	goto dy
dz:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		hG = 0
		cR = al
		cS = hG
		cT = 273
		cU = hG
		cV = ct
		goto l
	}
	oq = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[24])))
	or = *(*int32)(unsafe.Add(a, uint32(a6)))
	hI = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if hI == 0 {
		goto dA
	}
	os = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, K, hH)
	a = m.M
	aI = os
dB:
	if aI != 0 {
		goto dC
	}
	hK = 0
	hL = ct
dD:
	cR = al
	cS = hK
	cT = 273
	cU = ag
	cV = hL
	goto l
dA:
	ot = m.Env.PyObject_GetAttr(m, K, hH)
	a = m.M
	aI = ot
	goto dB
dE:
	hM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hM {
		goto be
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hN
	if hN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
be:
	ox = m.G5
	if af != ox {
		goto dF
	}
	oy = m.G1
	oz = m.G15
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	m.Env.PyErr_SetString(m, oA, oy+53884)
	a = m.M
	oB = m.G5
	hO = 0
	ew = ad
	ex = al
	ey = hO
	ez = 273
	eA = hO
	eB = ag
	eC = c
	eD = oB
	goto ac
dC:
	hJ = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[24])))
	ow = m.Env.PyDict_SetItem(m, ag, ov, aI)
	a = m.M
	if hJ <= ow {
		goto dE
	}
	hK = aI
	hL = hJ
	goto dD
dF:
	dR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(dR)+84))
	oD = m.G33
	if dR == oD {
		goto bf
	}
	if oC&536870912 != 0 {
		goto bf
	}
	oE = m.G33
	oF = m.Env.PyType_IsSubtype(m, dR, oE)
	a = m.M
	if oF == 0 {
		goto dG
	}
bf:
	oG = Fn1709(m, ag, af)
	a = m.M
	hP = oG
dH:
	hQ = 0
	if hQ <= hP {
		goto dI
	}
	cR = al
	cS = hQ
	cT = 273
	cU = 0
	cV = ag
	goto l
dG:
	oH = Fn1710(m, ag, af)
	a = m.M
	hP = oH
	goto dH
dI:
	oI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oJ = m.G23
	if oI != oJ {
		aJ = c
		cv = -2147483646
		cw = bh
		goto am
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dS
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hR {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = hR + 1
dJ:
	hS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hS {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hS + 1
dK:
	dT = 3
	dU = b + 96
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hT {
		aJ = bs
		cv = dT
		cw = dU
		goto am
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hU
	if hU != 0 {
		aJ = bs
		cv = dT
		cw = dU
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aJ = bs
	cv = dT
	cw = dU
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	oK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oK
	oL = m.Env.PyObject_VectorcallDict(m, aJ, cw, cv, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oL
	cx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cx == 0 {
		goto an
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hV {
		goto an
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hW
	if hW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hX {
		goto bg
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hY
	if hY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bg:
	hZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hZ {
		goto bh
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h0
	if h0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bh:
	h1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h1 {
		goto bi
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h2
	if h2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bi:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if h3 != 0 {
		goto dL
	}
	h5 = 0
dM:
	cy = 0
	jR = cy
	jS = h5
	jT = 272
	jU = cy
	jV = cy
	jW = cy
	goto aY
dN:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	h6 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < h6 {
		goto bj
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = h7
	if h7 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gg = ad
	R = af
	gh = a3
	gi = K
	gj = O
	goto cT
dL:
	h4 = 0
	oM = m.Env.PyDict_SetItem(m, i, ad, h3)
	a = m.M
	if h4 <= oM {
		goto dN
	}
	h5 = h4
	goto dM
cC:
	oQ = m.Env.PyObject_GetAttr(m, aW, h8)
	a = m.M
	aK = oQ
	goto cD
ao:
	jQ = 0
	u = t
	k = ek
	l = el
	n = em
	v = f
	w = e
	x = en
	o = eo
	p = ep
	q = eq
	y = jQ
	z = jQ
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
j:
	bE = 0
	ek = bE
	el = bE
	em = cP
	en = cQ
	eo = bE
	ep = bE
	eq = bE
	goto ao
cE:
	oU = m.Env.PyObject_GetAttr(m, h, ib)
	a = m.M
	aL = oU
	goto cF
ab:
	cO = 0
	ek = cO
	el = eh
	em = ei
	en = ej
	eo = cO
	ep = cO
	eq = cO
	goto ao
cG:
	ii = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ii {
		ij = ii
		goto cH
	}
	cP = dX
	cQ = 279
	goto j
b:
	Fn1505(m, bg)
	a = m.M
	jP = 0
	u = t
	k = bc
	l = bd
	n = az
	v = f
	w = e
	x = 286
	o = jP
	p = be
	q = bf
	y = jP
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cI:
	il = 0
	if base.B2i32(aK != aL)&base.B2i32(cz == il) != 0 {
		bA = ik
		bB = il
		goto aT
	}
	oW = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[25])))
	oX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	in = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if in == 0 {
		goto dO
	}
	oY = m.T0[in].(func(*base.Module, int32, int32) int32)(m, c, im)
	a = m.M
	cA = oY
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA
	io = 283
	dY = 0
	if cA == dY {
		cP = dY
		cQ = io
		goto j
	}
	aM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aM == 0 {
		cP = dY
		cQ = io
		goto j
	}
	o0 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[26])))
	ip = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ip {
		iq = dZ
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ip + 1
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[26])))
	iq = o2
dQ:
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = iq
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ir
	o3 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[14])))
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	it = *(*int32)(unsafe.Add(a, uint32(o4)+72))
	if it == ir {
		goto dR
	}
	o5 = m.T0[it].(func(*base.Module, int32, int32) int32)(m, c, is)
	a = m.M
	cB = o5
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	iu = 284
	cC = 0
	if cB == cC {
		eh = aM
		ei = cC
		ej = iu
		goto ab
	}
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bt == 0 {
		eh = aM
		ei = cC
		ej = iu
		goto ab
	}
	o7 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[27])))
	iv = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < iv {
		iw = d0
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = iv + 1
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[27])))
	iw = o9
dT:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = iw
	am = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	if am != 0 {
		goto dU
	}
	d1 = 0
	ek = d1
	el = aM
	em = cC
	en = 282
	eo = d1
	ep = d1
	eq = bt
	goto ao
dO:
	oZ = m.Env.PyObject_GetAttr(m, c, im)
	a = m.M
	cA = oZ
	goto dP
dR:
	o6 = m.Env.PyObject_GetAttr(m, c, is)
	a = m.M
	cB = o6
	goto dS
dU:
	ix = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(ix)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ix))) = aM
	az = 0
	iy = m.Env.PyList_New(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iy
	if iy == az {
		bc = az
		bd = az
		be = az
		bf = az
		bg = az
		goto b
	}
	iz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pa = m.G31
	if iz == pa {
		goto dV
	}
	pb = m.G32
	if iz != pb {
		goto dW
	}
dV:
	iA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iA {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iA + 1
dX:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iB
	d2 = iB
	X = g
dY:
	aN = 0
dZ:
	if d2 != 0 {
		goto d0
	}
	pd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pe = m.G31
	iD = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if pd != pe {
		goto d1
	}
	if iD <= bv {
		goto o
	}
	pf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(pf+bv<<2)))
	iE = *(*int32)(unsafe.Add(a, uint32(d3)))
	if iE < 1073741824 {
		d5 = d3
		iG = iE
		goto bk
	}
	d6 = d3
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bv + 1
	ao = d6
d2:
	if aN == 0 {
		goto ap
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jg {
		goto ap
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jh
	if jh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ap:
	py = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[28])))
	pz = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if jj == 0 {
		goto d3
	}
	pA = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, ao, ji)
	a = m.M
	cJ = pA
d4:
	if cJ != 0 {
		goto d5
	}
	jk = 0
	jq = jk
	jr = jk
d6:
	bc = jq
	bd = 0
	be = jr
	bf = X
	bg = ao
	goto b
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -1
	a7 = 0
	cD = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if cD == a7 {
		bc = a7
		bd = a7
		be = a7
		bf = a7
		bg = a7
		goto b
	}
	bu = 0
	pc = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(pc)+112))
	if iC == bu {
		bc = bu
		bd = bu
		be = bu
		bf = cD
		bg = bu
		goto b
	}
	d2 = iC
	X = cD
	goto dY
d7:
	jq = at
	jr = 0
	goto d6
o:
	iJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iJ {
		goto bm
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iK
	if iK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bm:
	Fn1505(m, aN)
	a = m.M
	iL = 0
	cE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pj = m.Env.PyObject_RichCompare(m, cE, am, int32(2))
	a = m.M
	iM = Fn1690(m, pj)
	a = m.M
	if iL <= iM {
		goto d8
	}
	je = iL
	jf = 286
d9:
	a8 = 0
	u = t
	k = a8
	l = a8
	n = je
	v = f
	w = e
	x = jf
	o = a8
	p = a8
	q = a8
	y = a8
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
d0:
	iH = m.T0[d2].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if iH != 0 {
		ao = iH
		goto d2
	}
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI == 0 {
		goto o
	}
	pg = m.G27
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = Fn1560(m, iI, ph)
	a = m.M
	if pi != 0 {
		goto ea
	}
	d7 = 0
	bc = d7
	bd = d7
	be = d7
	bf = X
	bg = aN
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(d5))) = iG + 1
	d6 = d5
	goto bl
d1:
	if iD <= bv {
		goto o
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(X+16+bv<<2)))
	iF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iF {
		d6 = d4
		goto bl
	}
	d5 = d4
	iG = iF
	goto bk
ea:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
d8:
	iN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iN {
		goto bn
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iO
	if iO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bn:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iP
	if iM == iP {
		goto eb
	}
	pk = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[29])))
	iQ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < iQ {
		bw = d8
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = iQ + 1
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[29])))
	bw = pm
bo:
	cG = 0
	iT = m.Env.PySequence_Contains(m, b4, bw)
	a = m.M
	if cG <= iT {
		goto ec
	}
	jb = bw
	jc = cG
	jd = 0
ed:
	cI = 0
	u = t
	k = cI
	l = cI
	n = jc
	v = f
	w = e
	x = 294
	o = jd
	p = cI
	q = cI
	y = jb
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
eb:
	pn = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[28])))
	po = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(po)+72))
	if iS == 0 {
		goto ee
	}
	pp = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, d, iR)
	a = m.M
	cF = pp
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cF
	if cF != 0 {
		goto eg
	}
	je = 0
	jf = 291
	goto d9
ee:
	pq = m.Env.PyObject_GetAttr(m, d, iR)
	a = m.M
	cF = pq
	goto ef
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bw = cF
	goto bo
ec:
	an = bw
	iU = iT
eh:
	if iU != 1 {
		goto ei
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[30])))
	bx = m.Env.PyNumber_InPlaceAdd(m, an, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	if bx != 0 {
		goto ej
	}
	i9 = cG
	ja = 295
ek:
	by = 0
	u = t
	k = by
	l = by
	n = i9
	v = f
	w = e
	x = ja
	o = by
	p = by
	q = by
	y = an
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
ei:
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iY {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iY + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	pt = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[31])))
	if aO == 0 {
		i5 = d
		goto em
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iZ {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = iZ + 1
en:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[32])))
	pw = m.Env.PyObject_VectorcallMethod(m, pv, b+96, int32(-2147483647), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pw
	i0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i0 {
		goto bp
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i1
	if i1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bp:
	i2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < i2 {
		goto bq
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = i3
	if i3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bq:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if i4 != 0 {
		goto eo
	}
	i5 = 0
em:
	cH = 0
	u = t
	k = cH
	l = cH
	n = cG
	v = f
	w = e
	x = 296
	o = cH
	p = cH
	q = i5
	y = an
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
ep:
	jb = bx
	jc = 0
	jd = d9
	goto ed
ej:
	iV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iV {
		goto br
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iW
	if iW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
br:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d9
	iX = m.Env.PySequence_Contains(m, b4, bx)
	a = m.M
	if d9 <= iX {
		an = bx
		iU = iX
		goto eh
	}
	goto ep
eo:
	i6 = 0
	px = m.Env.PyDict_SetItem(m, i, an, i4)
	a = m.M
	if !(i6 <= px) {
		i9 = i6
		ja = 296
		goto ek
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+140))
	i7 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < i7 {
		goto bs
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = i8
	if i8 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bA = an
	bB = am
	goto aT
d3:
	pB = m.Env.PyObject_GetAttr(m, ao, ji)
	a = m.M
	cJ = pB
	goto d4
d5:
	pC = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[13])))
	pD = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if jm == 0 {
		goto eq
	}
	pE = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, ao, jl)
	a = m.M
	cK = pE
er:
	if cK != 0 {
		goto es
	}
	jn = 0
et:
	bc = 0
	bd = cJ
	be = jn
	bf = X
	bg = ao
	goto b
eq:
	pF = m.Env.PyObject_GetAttr(m, ao, jl)
	a = m.M
	cK = pF
	goto er
eu:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = cK
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = cJ
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pG = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if pG <= eb {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = eb + 1
	pH = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(pH+eb<<2))) = at
	cL = 0
aq:
	if cL == 0 {
		aN = ao
		goto dZ
	}
	goto d7
es:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at != 0 {
		goto eu
	}
	jn = cK
	goto et
ev:
	ec = m.Env.PyList_Append(m, bz, at)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jo {
		cL = ec
		goto aq
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jp
	if jp != 0 {
		cL = ec
		goto aq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	cL = ec
	goto aq
ew:
	jy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jy {
		goto bt
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jz
	if jz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bt:
	pI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pJ = m.G23
	if pI == pJ {
		goto ex
	}
	bb = 0
	cM = -2147483648
	aA = e
	cN = bh
ar:
	pK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	pL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[33])))
	if aP == 0 {
		jM = bb
		jN = ba
		jO = aA
		goto ey
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jE {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = jE + 1
ez:
	pM = m.Env.PyObject_Vectorcall(m, aA, cN, cM, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pM
	Fn1505(m, bb)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jF {
		goto bu
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jG
	if jG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bu:
	jH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jH {
		goto bv
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jI
	if jI != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bv:
	jJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jJ {
		goto bw
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jK
	if jK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bw:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if jL != 0 {
		goto eA
	}
	ef = 0
	jM = ef
	jN = ef
	jO = ef
ey:
	eg = 0
	u = t
	k = jM
	l = jN
	n = eg
	v = f
	w = e
	x = jt
	o = eg
	p = eg
	q = jO
	y = bA
	z = bB
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cK:
	ba = m.Env.PySequence_List(m, a9)
	a = m.M
	if ba != 0 {
		goto ew
	}
	jv = 0
	jw = a9
	goto cL
ex:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jA {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jA + 1
eB:
	jB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jB {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = jB + 1
eC:
	ed = 1
	ee = b + 96
	jC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jC {
		bb = bD
		cM = ed
		aA = bC
		cN = ee
		goto ar
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jD
	if jD != 0 {
		bb = bD
		cM = ed
		aA = bC
		cN = ee
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bb = bD
	cM = ed
	aA = bC
	cN = ee
	goto ar
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bK = jL
	bL = t
	bM = f
	bN = e
	bO = bA
	bP = bB
	bQ = S
	bR = T
	bS = U
	bT = V
	bU = W
	bV = d
	bW = i
	bX = g
	bY = h
	bZ = c
	goto bG
cp:
	pQ = m.Env.PyObject_GetAttr(m, j, kC)
	a = m.M
	aR = pQ
	goto cq
cr:
	pU = m.Env.PyObject_GetAttr(m, j, kE)
	a = m.M
	aS = pU
	goto cs
ct:
	pV = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[28])))
	pW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(pW)+72))
	if kO == 0 {
		goto eD
	}
	pX = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, j, kN)
	a = m.M
	aT = pX
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	if aT == 0 {
		kS = eE
		goto bx
	}
	kP = 0
	pZ = m.Env.PyDict_SetItem(m, i, aT, j)
	a = m.M
	if pZ < kP {
		kS = kP
		goto bx
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kQ {
		goto by
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kR
	if kR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	t = j
	goto cl
eD:
	pY = m.Env.PyObject_GetAttr(m, j, kN)
	a = m.M
	aT = pY
	goto eE
bx:
	goto cy
}
func Fn4296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, ke, b, au, co, cp, dJ, cq, dK, cr, dL, cs, dM, ct, dN, cu int32
	var dO, cv, dP, cw, dQ, cx, dR, kf, dS, kg, kh, ki, cy, dT, kj, kk int32
	var cz, dU, dV, kl, bu, dW, bv, dX, km, dY, kn, dZ, bw, d0, ko, d1 int32
	var kp, d2, bx, d3, kq, d4, kr, d5, by, d6, ks, d7, kt, d8, bz, ku int32
	var cA, kv, cB, d9, cC, ea, cD, eb, cE, ec, cF, ed, cG, ee, cH, ef int32
	var cI, eg, cJ, eh, kw, kx, cK, ei, ky, kz, cL, ej, ek, kA, bA, el int32
	var cM, em, kB, en, kC, eo, cN, ep, kD, eq, kE, er, cO, es, kF, et int32
	var kG, eu, cP, ev, kH, ew, kI, ex, av, kJ, ey, ez, kK, kL, kM, aa int32
	var ab, B, x, ac, i, d, kN, aj, eA, bB, eB, kO, eC, eD, ak, kP int32
	var kQ, eE, eF, eG, eH, eI, eJ, c, eK, eL, eM, kR, eN, cQ, eO, eP int32
	var kS, cR, kT, aw, eQ, eR, kU, kV, kW, eS, D, kX, kY, kZ, k0, eT int32
	var eU, eV, eW, eX, k1, ax, k2, cS, k3, k4, k5, k6, eY, O, k7, k8 int32
	var k9, la, lb, cT, eZ, e0, e1, e2, e3, cU, e4, e5, lc, cV, ld, ay int32
	var e6, e7, le, lf, lg, e8, E, lh, li, lj, lk, e9, fa, fb, fc, fd int32
	var ll, az, lm, cW, ln, lo, lp, lq, fe, P, lr, ls, lt, lu, lv, cX int32
	var ff, fg, fh, fi, fj, cY, fk, fl, lw, cZ, lx, aA, fm, fn, ly, lz int32
	var lA, fo, F, lB, lC, lD, lE, fp, fq, fr, fs, ft, lF, ad, lG, c0 int32
	var lH, lI, lJ, lK, fu, Q, lL, lM, lN, lO, lP, c1, fv, fw, fx, fy int32
	var lQ, lR, aB, lS, fz, fA, lT, c2, lU, aC, fB, fC, lV, lW, lX, fD int32
	var G, lY, lZ, l4, l5, fE, fF, fG, fH, fI, l6, ae, l7, c3, l8, l9 int32
	var ma, mb, fJ, R, mc, md, me, mf, mg, c4, fK, fL, fM, fN, mh, mi int32
	var aD, mj, fO, mk, al, fP, ml, mm, fQ, Y, fR, fS, fT, mn, mo, fU int32
	var mp, mq, mr, ms, aE, c5, mt, mu, aF, fV, fW, bC, am, fX, fY, bD int32
	var bE, bF, fZ, bG, y, z, A, af, aG, aH, aI, mv, f, aJ, mw, mx int32
	var e, an, my, mz, mA, mB, f0, f1, f2, mC, mD, f3, f4, f5, f6, bH int32
	var mE, c6, f7, mF, mG, j, mH, mI, ao, bI, h, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, mJ, c7, mK, aK, gh, gi, mL, mM, mN, gj, L, mO int32
	var gk, mP, gl, mQ, mR, H, bJ, gm, gn, mS, mT, aL, g, gp, c8, gq int32
	var gr, gs, mU, mV, mW, mX, gt, gu, c9, da, gv, gw, gx, mY, db, mZ int32
	var aM, gy, gz, m0, m1, m2, gA, S, m3, gB, m4, gC, m5, m6, I, gD int32
	var gE, gF, gG, gH, gI, gJ, dc, gK, gL, gM, m7, m8, dd, N, gN, de int32
	var gO, gP, gQ, m9, na, nb, nc, gR, gS, gT, gU, nd, gV, gW, ne, nf int32
	var gX, bK, gY, gZ, g0, g1, ng, nh, ni, nj, g2, g3, g4, g5, nk, df int32
	var nl, aN, g6, g7, nm, nn, no, g8, T, np, g9, nq, ha, nr, ns, U int32
	var dg, hb, hc, nt, nu, dh, di, hd, he, hf, hg, aO, ap, hh, hi, hj int32
	var bL, hk, hl, hm, hn, dj, ho, hp, nv, hq, hr, nw, nx, hs, bM, ht int32
	var hu, hv, hw, hx, ny, dk, nz, aP, hy, hz, nA, nB, nC, hA, V, nD int32
	var nE, dl, dm, hB, hC, hD, hE, aQ, aq, hF, hG, nF, hH, hI, hJ, hK int32
	var hL, hM, bN, hN, nG, dn, nH, aR, hO, hP, nI, nJ, nK, hQ, W, nL int32
	var nM, do, dp, hR, hS, hT, hU, aS, ar, hV, hW, nN, hX, hY, hZ, h0 int32
	var h1, h2, dq, aT, nO, nP, nQ, nR, C, h3, nS, nT, nU, nV, h4, h5 int32
	var h6, h7, h8, nW, nX, aU, h9, nY, nZ, k, ia, ib, ic, id, ie, n0 int32
	var n1, n2, Z, n3, ig, n4, ih, n5, n6, J, ii, ij, ik, n7, n8, bO int32
	var il, dr, im, in, io, ip, iq, ag, ir, n9, ah, is, oa, ob, bP, it int32
	var iu, iv, iw, ix, aV, iy, iz, oc, od, bQ, iA, iB, iC, iD, oe, of int32
	var og, oh, oi, oj, as, iE, iF, iG, iH, ok, ol, bR, iI, iJ, iK, iL int32
	var bS, bT, bU, om, iM, on, ds, oo, aW, iN, iO, op, oq, or, iP, os int32
	var ot, ou, ov, at, ow, ox, X, oy, iQ, oz, iR, oA, oB, K, iS, iT int32
	var iU, oC, oD, bV, iV, dt, iW, iX, iY, iZ, i0, ai, i1, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, i2, i3, du, i4, dv, i5, bW, bX, bY int32
	var bZ, b0, b1, i6, i7, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, dw int32
	var dx, i8, i9, ja, dy, dz, jb, bh, bi, dA, b2, dB, dC, dD, dE, dF int32
	var dG, jc, jd, je, jf, jg, l, n, o, p, q, r, s, t, u, v int32
	var w, jh, bj, bk, bl, b3, bm, bn, bo, bp, bq, br, bs, ji, jj, jk int32
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var jB, b4, jC, jD, b5, jE, jF, b6, jG, jH, b7, jI, jJ, b8, jK, jL int32
	var b9, jM, jN, ca, jO, jP, cb, jQ, jR, cc, jS, jT, jU, cd, oE, oF int32
	var oG, ce, jV, jW, cf, jX, jY, cg, jZ, j0, ch, j1, j2, ci, j3, j4 int32
	var cj, j5, j6, ck, j7, j8, cl, j9, ka, cm, kb, kc, kd, bt int32
	var cn, oH, oI, oJ, oK, oL, dH int64
	_, _, _, _, _ = kJ, kM, kP, ms, oG
	dI = 0
	ke = m.G0
	b = ke - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dI
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	au = m.G1
	oH = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oL
	if l3 == dI {
		goto aj
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto t
	}
	if co == 0 {
		goto aj
	}
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6:
		goto aq
	case 7:
		goto ar
	case 8:
		goto as
	case 9:
		goto bZ
	default:
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 41211
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 20997
	kJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto b1
	}
	ey = av + 4790
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ey
	if l2 < 2 {
		goto b3
	}
	ez = 9
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	kK = m.G15
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_Format(m, kL, av+99579, b)
	a = m.M
h:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cf == 0 {
		goto u
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jX {
		goto u
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jY
	if jY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
u:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cg == 0 {
		goto v
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jZ {
		goto v
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = j0
	if j0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
v:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ch == 0 {
		goto w
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j1 {
		goto w
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j2
	if j2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
w:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ci == 0 {
		goto x
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		goto x
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j4
	if j4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
x:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cj == 0 {
		goto y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < j5 {
		goto y
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = j6
	if j6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
y:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ck == 0 {
		goto z
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < j7 {
		goto z
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = j8
	if j8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
z:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cl == 0 {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j9 {
		goto A
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ka
	if ka != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
A:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cm == 0 {
		goto B
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kb {
		goto B
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kc
	if kc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
B:
	kd = m.G1
	Fn4056(m, kd+41204, 1003, kd+2134)
	a = m.M
	bt = 0
i:
	m.G0 = b + 192
	return bt
t:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ce == 0 {
		goto h
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jV {
		goto h
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jW
	if jW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = jU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd + 41211
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd + 20997
	oE = m.G15
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.Env.PyErr_Format(m, oF, cd+99579, b+48)
	a = m.M
	goto t
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	eA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[41])))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[42])))
	if eB < 1 {
		goto au
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if kO != 24 {
		goto au
	}
	eC = m.G1
	eD = eB + -1
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[42]))) = eD
	ak = *(*int32)(unsafe.Add(a, uint32(eC+871764+eD<<2)+3180))
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = dH
	*(*int64)(unsafe.Add(a, uint32(ak))) = dH
	kP = m.Env.PyObject_Init(m, ak, bB)
	a = m.M
	m.Env.PyObject_GC_Track(m, ak)
	a = m.M
	c = ak
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	eK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eK {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eK + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eL {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eL + 1
b7:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eM + 1
b8:
	kR = m.G5
	if i != kR {
		goto b9
	}
	eN = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[46])))
	eO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= eO {
		f = cQ
		goto e
	}
	aG = eO
	aH = cQ
	aI = eN + 872352
j:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	mv = *(*int32)(unsafe.Add(a, uint32(aI)))
	f = mv
e:
	aJ = 0
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[47])))
	e = Fn4053(m, mx, aJ, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	if e != 0 {
		goto ca
	}
	an = 0
	l = d
	n = an
	o = f
	p = c
	q = aJ
	r = an
	s = an
	t = 1033
	u = an
	v = an
	w = an
a:
	jh = m.G1
	Fn4056(m, jh+41204, t, jh+2134)
	a = m.M
	bj = l
	bk = n
	bl = o
	b3 = p
	bm = q
	bn = r
	bo = 0
	bp = s
	bq = u
	br = v
	bs = w
cb:
	if bl == 0 {
		goto C
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ji {
		goto C
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jj
	if jj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
C:
	if br == 0 {
		goto D
	}
	jk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jk {
		goto D
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jl
	if jl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
D:
	if bq == 0 {
		goto E
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jm {
		goto E
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jn
	if jn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if bp == 0 {
		goto F
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jo {
		goto F
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jp
	if jp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
F:
	if bk == 0 {
		goto G
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jq {
		goto G
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jr
	if jr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
G:
	if bs == 0 {
		goto H
	}
	js = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < js {
		goto H
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jt
	if jt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	if bn == 0 {
		goto I
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ju {
		goto I
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jv
	if jv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
I:
	if bm == 0 {
		goto J
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jw {
		goto J
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jx
	if jx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
J:
	if bj == 0 {
		goto K
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jy {
		goto K
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jz
	if jz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
K:
	jA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jA {
		goto av
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jB
	if jB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b4 == 0 {
		goto L
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jC {
		goto L
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jD
	if jD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b5 == 0 {
		goto M
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jE {
		goto M
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jF
	if jF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b6 == 0 {
		goto N
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jG {
		goto N
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jH
	if jH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b7 == 0 {
		goto O
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jI {
		goto O
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jJ
	if jJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b8 == 0 {
		goto P
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jK {
		goto P
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jL
	if jL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
P:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b9 == 0 {
		goto Q
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jM {
		goto Q
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jN
	if jN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca == 0 {
		goto R
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jO {
		goto R
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jP
	if jP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
R:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cb == 0 {
		goto S
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jQ {
		goto S
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jR
	if jR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cc == 0 {
		bt = bo
		goto i
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jS {
		bt = bo
		goto i
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jT
	if jT != 0 {
		bt = bo
		goto i
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bt = bo
	goto i
aj:
	switch l2 + -2 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		goto cc
	default:
		goto b0
	}
ak:
	kf = m.G1
	dS = 0
	kg = Fn4199(m, l3, l1+l2<<2, b+80, b+128, l2, co, kf+41211, dS)
	a = m.M
	if kg < dS {
		goto t
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if kh != 0 {
		goto cd
	}
	ki = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[39])))
	dT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dT {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dT + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cy
cd:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if kj != 0 {
		goto cf
	}
	kk = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[40])))
	dU = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dU {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dU + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
cf:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dV != 0 {
		bv = dV
		goto ch
	}
	kl = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[40])))
	dW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dW {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dW + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	bv = bu
ch:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dX != 0 {
		bw = dX
		goto cj
	}
	km = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < dY {
		goto ck
	}
	kn = m.G5
	*(*int32)(unsafe.Add(a, uint32(kn))) = dY + 1
ck:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dZ
	bw = dZ
cj:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if d0 != 0 {
		bx = d0
		goto cl
	}
	ko = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < d1 {
		goto cm
	}
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = d1 + 1
cm:
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d2
	bx = d2
cl:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d3 != 0 {
		by = d3
		goto cn
	}
	kq = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < d4 {
		goto co
	}
	kr = m.G5
	*(*int32)(unsafe.Add(a, uint32(kr))) = d4 + 1
co:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d5
	by = d5
cn:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if d6 != 0 {
		bz = d6
		goto cp
	}
	ks = m.G5
	d7 = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < d7 {
		goto cq
	}
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(kt))) = d7 + 1
cq:
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d8
	bz = d8
cp:
	if 1 < uint32(l2) {
		aa = bw
		ab = bx
		B = bv
		x = by
		ac = bz
		goto d
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ku == 0 {
		jU = l2
		goto at
	}
	cA = l2 + 1
	if cA == 2 {
		aa = bw
		ab = bx
		B = bv
		x = by
		ac = bz
		goto d
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b+128+cA<<2)))
	if kv == 0 {
		jU = cA
		goto at
	}
	aa = bw
	ab = bx
	B = bv
	x = by
	ac = bz
	goto d
al:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dR {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dR + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	goto ak
am:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dQ {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dQ + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
	goto al
an:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dP {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dP + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cv
	goto am
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dO {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dO + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cu
	goto an
ap:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dN {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dN + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct
	goto ao
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dM {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dM + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cs
	goto ap
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dL {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dL + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	goto aq
as:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dK {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dK + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cq
	goto ar
bZ:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dJ {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dJ + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	goto as
aw:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eg {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eg + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	eh = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eh {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eh + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	kw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if kw != 0 {
		goto cC
	}
	kx = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[39])))
	ei = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ei {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = ei + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
cC:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ky != 0 {
		goto cE
	}
	kz = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[40])))
	ej = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ej {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ej + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
cE:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ek != 0 {
		cM = ek
		goto cG
	}
	kA = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[40])))
	el = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < el {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = el + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	cM = bA
cG:
	em = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if em != 0 {
		cN = em
		goto cI
	}
	kB = m.G5
	en = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < en {
		goto cJ
	}
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(kC))) = en + 1
cJ:
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eo
	cN = eo
cI:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ep != 0 {
		cO = ep
		goto cK
	}
	kD = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < eq {
		goto cL
	}
	kE = m.G5
	*(*int32)(unsafe.Add(a, uint32(kE))) = eq + 1
cL:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = er
	cO = er
cK:
	es = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if es != 0 {
		cP = es
		goto cM
	}
	kF = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < et {
		goto cN
	}
	kG = m.G5
	*(*int32)(unsafe.Add(a, uint32(kG))) = et + 1
cN:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eu
	cP = eu
cM:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ev != 0 {
		aa = cN
		ab = cO
		B = cM
		x = cP
		ac = ev
		goto d
	}
	kH = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < ew {
		goto cO
	}
	kI = m.G5
	*(*int32)(unsafe.Add(a, uint32(kI))) = ew + 1
cO:
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ex
	aa = cN
	ab = cO
	B = cM
	x = cP
	ac = ex
	goto d
ax:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ef {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ef + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cH
	goto aw
ay:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ee {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ee + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cG
	goto ax
az:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ed {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ed + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cF
	goto ay
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ec {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ec + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	goto az
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < eb {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = eb + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cD
	goto aA
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ea {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ea + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cC
	goto aB
cc:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < d9 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = d9 + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cB
	goto aC
b1:
	ey = av + 5543
	goto b2
b3:
	ez = 2
	goto b4
aD:
	jc = 0
	jd = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jd {
		goto aE
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = je
	if je != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	jf = 0
	l = d
	n = dB
	o = dC
	p = c
	q = jc
	r = jf
	s = dD
	t = dE
	u = dF
	v = dG
	w = jf
	goto a
f:
	dA = 0
	l = d
	n = dA
	o = f
	p = c
	q = bh
	r = dA
	s = h
	t = bi
	u = j
	v = e
	w = dA
	goto a
aF:
	bh = 0
	bi = 1037
	goto f
T:
	jb = 0
	l = d
	n = g
	o = f
	p = c
	q = jb
	r = dy
	s = h
	t = dz
	u = j
	v = e
	w = jb
	goto a
aG:
	dy = ja
	dz = 1039
	goto T
aH:
	i9 = 0
	l = d
	n = g
	o = f
	p = c
	q = aL
	r = i9
	s = h
	t = 1039
	u = j
	v = e
	w = i9
	goto a
U:
	i8 = 0
	l = d
	n = g
	o = f
	p = c
	q = i8
	r = i8
	s = h
	t = dw
	u = j
	v = e
	w = dx
	goto a
aI:
	dy = dd
	dz = 1043
	goto T
g:
	l = bb
	n = a7
	o = a8
	p = c
	q = a9
	r = ba
	s = bc
	t = bd
	u = be
	v = bf
	w = bg
	goto a
aJ:
	i6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i6 {
		a7 = g
		a8 = f
		a9 = bW
		ba = bX
		bb = bY
		bc = h
		bd = bZ
		be = j
		bf = e
		bg = b0
		goto g
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i7
	if i7 != 0 {
		a7 = g
		a8 = f
		a9 = bW
		ba = bX
		bb = bY
		bc = h
		bd = bZ
		be = j
		bf = e
		bg = b0
		goto g
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	a7 = g
	a8 = f
	a9 = bW
	ba = bX
	bb = bY
	bc = h
	bd = bZ
	be = j
	bf = e
	bg = b0
	goto g
V:
	i5 = 0
	l = d
	n = g
	o = f
	p = c
	q = dv
	r = i5
	s = h
	t = 1049
	u = j
	v = e
	w = i5
	goto a
W:
	i4 = 0
	l = d
	n = g
	o = f
	p = c
	q = du
	r = i4
	s = h
	t = 1050
	u = j
	v = e
	w = i4
	goto a
X:
	i2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i2 {
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		bb = d
		bc = a2
		bd = a3
		be = a4
		bf = a5
		bg = a6
		goto g
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i3
	if i3 != 0 {
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		bb = d
		bc = a2
		bd = a3
		be = a4
		bf = a5
		bg = a6
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	l = d
	n = aY
	o = aZ
	p = c
	q = a0
	r = a1
	s = a2
	t = a3
	u = a4
	v = a5
	w = a6
	goto a
c:
	nv = m.G5
	if x == nv {
		goto k
	}
	hq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hq {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hq + 1
cW:
	hr = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	hs = 0
	bM = m.Env.PyObject_VectorcallMethod(m, nx, b+80, int32(-2147483646), hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ht {
		goto aK
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hu
	if hu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	if bM != 0 {
		goto cX
	}
	dy = hs
	dz = 1047
	goto T
cY:
	gK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gK {
		goto aL
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gL
	if gL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aL:
	gM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gM {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = gM + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	dd = 0
	N = m.Env.PyObject_VectorcallMethod(m, m8, b+80, int32(-2147483646), dd)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gN {
		goto Y
	}
	de = gN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		gP = de
		goto c0
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gO {
		goto Y
	}
	gP = gO
c0:
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gQ
	if gQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	if N == 0 {
		ja = dd
		goto aG
	}
	m9 = m.G9
	if N == m9 {
		goto aM
	}
	na = m.G10
	if N == na {
		goto aM
	}
	nb = m.G5
	if N != nb {
		goto c1
	}
aM:
	nc = m.G9
	gS = base.B2i32(N == nc)
c2:
	gT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gT {
		goto aN
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gU
	if gU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	if gS != 0 {
		goto c
	}
	nd = m.G5
	if x == nd {
		goto l
	}
	gV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gV {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gV + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	gW = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	gX = 0
	bK = m.Env.PyObject_VectorcallMethod(m, nf, b+80, int32(-2147483645), gX)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gY {
		goto aO
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gZ
	if gZ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	if bK != 0 {
		goto c4
	}
	dw = 1041
	dx = gX
	goto U
aP:
	dc = 0
	aX = gD
	aY = gE
	aZ = gF
	a0 = dc
	a1 = dc
	a2 = gG
	a3 = gH
	a4 = gI
	a5 = gJ
	a6 = dc
	goto X
c5:
	ge = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ge {
		goto aQ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gf
	if gf != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aQ:
	gg = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[43])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[52])))
	mK = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, c7, mK)
	a = m.M
	if aK == 0 {
		goto c6
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gh {
		L = aK
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = gh + 1
	L = aK
aR:
	mO = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[53])))
	mP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if gl == 0 {
		goto c7
	}
	mQ = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, L, gk)
	a = m.M
	H = mQ
c8:
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if H == 0 {
		goto c9
	}
	if 1073741823 < bJ {
		goto aS
	}
	gm = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gm
	if gm != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aS:
	gn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gn {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = gn + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aL = 0
	g = m.Env.PyObject_VectorcallMethod(m, mT, b+80, int32(-2147483646), aL)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gp {
		goto Z
	}
	c8 = gp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c8
	if c8 != 0 {
		gr = c8
		goto db
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gq {
		goto Z
	}
	gr = gq
db:
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gs
	if gs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if g != 0 {
		goto dc
	}
	bh = aL
	bi = 1037
	goto f
aT:
	gd = 0
	gD = f8
	gE = gd
	gF = f9
	gG = gd
	gH = ga
	gI = gb
	gJ = gc
	goto aP
b:
	af = 0
	l = d
	n = af
	o = af
	p = y
	q = z
	r = af
	s = af
	t = A
	u = af
	v = af
	w = af
	goto a
au:
	kQ = *(*int32)(unsafe.Add(a, uint32(bB)+152))
	eE = m.T0[kQ].(func(*base.Module, int32, int32) int32)(m, bB, 0)
	a = m.M
	if eE != 0 {
		c = eE
		goto b5
	}
	eF = 1003
	eG = 0
	eH = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		y = eH
		z = eG
		A = eF
		goto b
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	y = eJ
	z = eG
	A = eF
	goto b
b9:
	eP = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[43])))
	cR = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[44])))
	kT = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, kS, cR, kT)
	a = m.M
	if aw == 0 {
		goto dd
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eQ {
		D = aw
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eQ + 1
	D = aw
aU:
	kX = m.G9
	if D == kX {
		goto aV
	}
	kY = m.G10
	if D == kY {
		goto aV
	}
	kZ = m.G5
	if D != kZ {
		goto de
	}
aV:
	k0 = m.G9
	eV = base.B2i32(D == k0)
df:
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eW {
		goto aW
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eX
	if eX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aW:
	if eV == 0 {
		goto aX
	}
	k1 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[39])))
	k2 = m.G5
	if ax == k2 {
		goto m
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k3 = m.G34
	if cS == k3 {
		goto m
	}
	k4 = m.G12
	if cS != k4 {
		goto dg
	}
	if i != ax {
		goto m
	}
aY:
	e3 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[55])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741824 <= e4 {
		f = cU
		goto e
	}
	aG = e4
	aH = cU
	aI = e3 + 873732
	goto j
aZ:
	y = c
	z = 0
	A = 1021
	goto b
dd:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto dh
	}
	kU = m.G18
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, eR, kV)
	a = m.M
	if kW == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	eS = Fn4080(m, cR)
	a = m.M
	if eS == 0 {
		goto aZ
	}
	D = eS
	goto aU
n:
	y = c
	z = 0
	A = bG
	goto b
o:
	fZ = 0
	f8 = bD
	f9 = bE
	ga = bF
	gb = fZ
	gc = fZ
	goto aT
de:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eT <= eU {
		eV = eU
		goto df
	}
	bD = D
	bE = eT
	bF = 1021
	goto o
aX:
	e5 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[43])))
	cV = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[45])))
	ld = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, lc, cV, ld)
	a = m.M
	if ay == 0 {
		goto di
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e6 {
		E = ay
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = e6 + 1
	E = ay
a0:
	lh = m.G9
	if E == lh {
		goto a1
	}
	li = m.G10
	if E == li {
		goto a1
	}
	lj = m.G5
	if E != lj {
		goto dj
	}
a1:
	lk = m.G9
	fb = base.B2i32(E == lk)
dk:
	fc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fc {
		goto a2
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fd
	if fd != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	if fb == 0 {
		goto a3
	}
	ll = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[56])))
	lm = m.G5
	if az == lm {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ln = m.G34
	if cW == ln {
		goto p
	}
	lo = m.G12
	if cW != lo {
		goto dl
	}
	if i != az {
		goto p
	}
a4:
	fj = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[57])))
	fk = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741824 <= fk {
		f = cY
		goto e
	}
	aG = fk
	aH = cY
	aI = fj + 873260
	goto j
a5:
	if e2 == 0 {
		goto aX
	}
	goto aY
m:
	eY = 1021
	O = m.Env.PyObject_RichCompare(m, i, ax, int32(2))
	a = m.M
	if O == 0 {
		bG = eY
		goto n
	}
	k7 = m.G9
	if O == k7 {
		goto a6
	}
	k8 = m.G10
	if O == k8 {
		goto a6
	}
	k9 = m.G5
	if O != k9 {
		goto dm
	}
a6:
	la = m.G9
	cT = base.B2i32(O == la)
dn:
	eZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eZ {
		goto a7
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e0
	if e0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	e1 = 0
	if cT < e1 {
		y = c
		z = e1
		A = eY
		goto b
	}
	e2 = cT
	goto a5
dg:
	k5 = m.G14
	if cS != k5 {
		goto m
	}
	if i == ax {
		goto aY
	}
	k6 = m.Env.PyUnicode_Equal(m, i, ax)
	a = m.M
	e2 = base.B2i32(k6 != 0)
	goto a5
dm:
	lb = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	cT = lb
	goto dn
a8:
	y = c
	z = 0
	A = 1023
	goto b
di:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto do
	}
	le = m.G18
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_GivenExceptionMatches(m, e7, lf)
	a = m.M
	if lg == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	e8 = Fn4080(m, cV)
	a = m.M
	if e8 == 0 {
		goto a8
	}
	E = e8
	goto a0
dj:
	e9 = 0
	fa = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if e9 <= fa {
		fb = fa
		goto dk
	}
	bD = E
	bE = e9
	bF = 1023
	goto o
a3:
	fl = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[43])))
	cZ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[58])))
	lx = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cZ, lx)
	a = m.M
	if aA == 0 {
		goto dp
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fm {
		F = aA
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fm + 1
	F = aA
a9:
	lB = m.G9
	if F == lB {
		goto ba
	}
	lC = m.G10
	if F == lC {
		goto ba
	}
	lD = m.G5
	if F != lD {
		goto dq
	}
ba:
	lE = m.G9
	fr = base.B2i32(F == lE)
dr:
	fs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fs {
		goto bb
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ft
	if ft != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bb:
	if fr == 0 {
		goto bc
	}
	lF = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[59])))
	lG = m.G5
	if ad == lG {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lH = m.G34
	if c0 == lH {
		goto q
	}
	lI = m.G12
	if c0 != lI {
		goto ds
	}
	if i != ad {
		goto q
	}
	aB = ad
bd:
	lS = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741824 <= fz {
		f = aB
		goto e
	}
	aG = fz
	aH = aB
	aI = lS + 874444
	goto j
be:
	if fi == 0 {
		goto a3
	}
	goto a4
p:
	fe = 1023
	P = m.Env.PyObject_RichCompare(m, i, az, int32(2))
	a = m.M
	if P == 0 {
		bG = fe
		goto n
	}
	lr = m.G9
	if P == lr {
		goto bf
	}
	ls = m.G10
	if P == ls {
		goto bf
	}
	lt = m.G5
	if P != lt {
		goto dt
	}
bf:
	lu = m.G9
	cX = base.B2i32(P == lu)
du:
	ff = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ff {
		goto bg
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fg
	if fg != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bg:
	fh = 0
	if cX < fh {
		y = c
		z = fh
		A = fe
		goto b
	}
	fi = cX
	goto be
dl:
	lp = m.G14
	if cW != lp {
		goto p
	}
	if i == az {
		goto a4
	}
	lq = m.Env.PyUnicode_Equal(m, i, az)
	a = m.M
	fi = base.B2i32(lq != 0)
	goto be
dt:
	lv = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	cX = lv
	goto du
bh:
	y = c
	z = 0
	A = 1025
	goto b
dp:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto dv
	}
	ly = m.G18
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, fn, lz)
	a = m.M
	if lA == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	fo = Fn4080(m, cZ)
	a = m.M
	if fo == 0 {
		goto bh
	}
	F = fo
	goto a9
dq:
	fp = 0
	fq = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if fp <= fq {
		fr = fq
		goto dr
	}
	bD = F
	bE = fp
	bF = 1025
	goto o
bc:
	fA = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[43])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[60])))
	lU = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, lT, c2, lU)
	a = m.M
	if aC == 0 {
		goto dw
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fB {
		G = aC
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fB + 1
	G = aC
bi:
	lY = m.G9
	if G == lY {
		goto bj
	}
	lZ = m.G10
	if G == lZ {
		goto bj
	}
	l4 = m.G5
	if G != l4 {
		goto dx
	}
bj:
	l5 = m.G9
	fG = base.B2i32(G == l5)
dy:
	fH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fH {
		goto bk
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fI
	if fI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bk:
	if fG == 0 {
		goto bl
	}
	l6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[61])))
	l7 = m.G5
	if ae == l7 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l8 = m.G34
	if c3 == l8 {
		goto r
	}
	l9 = m.G12
	if c3 != l9 {
		goto dz
	}
	if i != ae {
		goto r
	}
	aD = ae
bm:
	mj = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= fO {
		f = aD
		goto e
	}
	aG = fO
	aH = aD
	aI = mj + 874472
	goto j
bn:
	if fy == 0 {
		goto bc
	}
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[59])))
	aB = lR
	goto bd
q:
	fu = 1025
	Q = m.Env.PyObject_RichCompare(m, i, ad, int32(2))
	a = m.M
	if Q == 0 {
		bG = fu
		goto n
	}
	lL = m.G9
	if Q == lL {
		goto bo
	}
	lM = m.G10
	if Q == lM {
		goto bo
	}
	lN = m.G5
	if Q != lN {
		goto dA
	}
bo:
	lO = m.G9
	c1 = base.B2i32(Q == lO)
dB:
	fv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fv {
		goto bp
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fw
	if fw != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bp:
	fx = 0
	if c1 < fx {
		y = c
		z = fx
		A = fu
		goto b
	}
	fy = c1
	goto bn
ds:
	lJ = m.G14
	if c0 != lJ {
		goto q
	}
	if i == ad {
		aB = ad
		goto bd
	}
	lK = m.Env.PyUnicode_Equal(m, i, ad)
	a = m.M
	fy = base.B2i32(lK != 0)
	goto bn
dA:
	lP = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	c1 = lP
	goto dB
bq:
	y = c
	z = 0
	A = 1027
	goto b
dw:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto dC
	}
	lV = m.G18
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_GivenExceptionMatches(m, fC, lW)
	a = m.M
	if lX == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dC:
	fD = Fn4080(m, c2)
	a = m.M
	if fD == 0 {
		goto bq
	}
	G = fD
	goto bi
dx:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if fE <= fF {
		fG = fF
		goto dy
	}
	bD = G
	bE = fE
	bF = 1027
	goto o
bl:
	mk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[62])))
	fP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fP {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fP + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fQ = 0
	Y = m.Env.PyObject_VectorcallMethod(m, mm, b+80, int32(-2147483646), fQ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fR {
		goto br
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fS
	if fS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
br:
	if Y != 0 {
		goto dE
	}
	y = c
	z = fQ
	A = 1031
	goto b
bs:
	if fN == 0 {
		goto bl
	}
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[61])))
	aD = mi
	goto bm
r:
	fJ = 1027
	R = m.Env.PyObject_RichCompare(m, i, ae, int32(2))
	a = m.M
	if R == 0 {
		bG = fJ
		goto n
	}
	mc = m.G9
	if R == mc {
		goto bt
	}
	md = m.G10
	if R == md {
		goto bt
	}
	me = m.G5
	if R != me {
		goto dF
	}
bt:
	mf = m.G9
	c4 = base.B2i32(R == mf)
dG:
	fK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fK {
		goto bu
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fL
	if fL != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bu:
	fM = 0
	if c4 < fM {
		y = c
		z = fM
		A = fJ
		goto b
	}
	fN = c4
	goto bs
dz:
	ma = m.G14
	if c3 != ma {
		goto r
	}
	if i == ae {
		aD = ae
		goto bm
	}
	mb = m.Env.PyUnicode_Equal(m, i, ae)
	a = m.M
	fN = base.B2i32(mb != 0)
	goto bs
dF:
	mg = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	c4 = mg
	goto dG
dE:
	fT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mn = m.G14
	if fT == mn {
		goto dH
	}
	mo = m.G5
	if Y != mo {
		fU = m.G1
		mp = *(*int32)(unsafe.Add(a, uint32(fT)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fU + 21140
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = mp
		mq = m.G15
		mr = *(*int32)(unsafe.Add(a, uint32(mq)))
		ms = m.Env.PyErr_Format(m, mr, fU+20768, b+32)
		a = m.M
		aE = 0
		b2 = Y
		dB = aE
		dC = aE
		dD = aE
		dE = 1031
		dF = aE
		dG = aE
		goto aD
	}
dH:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	mt = m.G26
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	aF = Fn4081(m, mu, b+84, -2147483647, c5)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		goto bv
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bv:
	bC = 1030
	if aF == 0 {
		y = c
		z = c5
		A = bC
		goto b
	}
	am = 0
	Fn4110(m, aF, am, am, am)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fX {
		y = c
		z = am
		A = bC
		goto b
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fY
	if fY != 0 {
		y = c
		z = am
		A = bC
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	y = c
	z = am
	A = bC
	goto b
ca:
	my = m.G9
	if i == my {
		goto bw
	}
	mz = m.G5
	if i == mz {
		goto bw
	}
	mA = m.G10
	if i != mA {
		goto dI
	}
bw:
	mB = m.G9
	f2 = base.B2i32(i == mB)
dJ:
	if f2 == 0 {
		goto dK
	}
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[64])))
	f3 = m.Env.PyUnicode_Concat(m, mD, f)
	a = m.M
	if f3 != 0 {
		j = f3
		goto aa
	}
	f4 = aJ
	f5 = 0
	f6 = 1035
dL:
	bH = 0
	l = d
	n = bH
	o = f
	p = c
	q = f4
	r = f5
	s = bH
	t = f6
	u = bH
	v = e
	w = bH
	goto a
aa:
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[65])))
	ao = m.Env.PyNumber_Add(m, kN, mI)
	a = m.M
	if ao != 0 {
		goto dM
	}
	bI = 0
	l = d
	n = bI
	o = f
	p = c
	q = aJ
	r = bI
	s = bI
	t = 1036
	u = j
	v = e
	w = bI
	goto a
dK:
	mE = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[46])))
	f7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < f7 {
		j = c6
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = f7 + 1
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[46])))
	j = mG
	goto aa
dI:
	f0 = 0
	f1 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if f0 <= f1 {
		f2 = f1
		goto dJ
	}
	f4 = 0
	f5 = f0
	f6 = 1035
	goto dL
dM:
	h = m.Env.PyNumber_Add(m, ao, j)
	a = m.M
	if h != 0 {
		goto c5
	}
	f8 = ao
	f9 = f
	ga = 1036
	gb = j
	gc = e
	goto aT
c6:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto dN
	}
	mL = m.G18
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_GivenExceptionMatches(m, gi, mM)
	a = m.M
	if mN == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	gj = Fn4080(m, c7)
	a = m.M
	if gj == 0 {
		goto aF
	}
	L = gj
	goto aR
c7:
	mR = m.Env.PyObject_GetAttr(m, L, gk)
	a = m.M
	H = mR
	goto c8
bx:
	if gw == 0 {
		goto c
	}
	gx = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[43])))
	db = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[52])))
	mZ = *(*int32)(unsafe.Add(a, uint32(db)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, mY, db, mZ)
	a = m.M
	if aM == 0 {
		goto dO
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gy {
		S = aM
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gy + 1
	S = aM
by:
	m3 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[53])))
	m4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(m4)+72))
	if gC == 0 {
		goto dP
	}
	m5 = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, S, gB)
	a = m.M
	I = m5
dQ:
	if I != 0 {
		goto cY
	}
	gD = S
	gE = g
	gF = f
	gG = h
	gH = 1039
	gI = j
	gJ = e
	goto aP
c9:
	c9 = 1037
	da = 0
	if 1073741823 < bJ {
		bh = da
		bi = c9
		goto f
	}
	gv = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gv
	if gv != 0 {
		bh = da
		bi = c9
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bh = da
	bi = c9
	goto f
dc:
	mU = m.G9
	if g == mU {
		goto bz
	}
	mV = m.G10
	if g == mV {
		goto bz
	}
	mW = m.G5
	if g != mW {
		goto dR
	}
bz:
	mX = m.G9
	gw = base.B2i32(g == mX)
	goto bx
dR:
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if gt <= gu {
		gw = gu
		goto bx
	}
	ja = gt
	goto aG
dO:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto dS
	}
	m0 = m.G18
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_GivenExceptionMatches(m, gz, m1)
	a = m.M
	if m2 == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	gA = Fn4080(m, db)
	a = m.M
	if gA == 0 {
		goto aH
	}
	S = gA
	goto by
dP:
	m6 = m.Env.PyObject_GetAttr(m, S, gB)
	a = m.M
	I = m6
	goto dQ
c1:
	gR = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if 0 <= gR {
		gS = gR
		goto c2
	}
	b2 = N
	dB = g
	dC = f
	dD = h
	dE = 1039
	dF = j
	dG = e
	goto aD
l:
	ng = m.G9
	if B == ng {
		goto bA
	}
	nh = m.G10
	if B == nh {
		goto bA
	}
	ni = m.G5
	if B != ni {
		goto dT
	}
bA:
	nj = m.G9
	g4 = base.B2i32(B == nj)
dU:
	if g4 != 0 {
		goto c
	}
	g5 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[43])))
	df = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[52])))
	nl = *(*int32)(unsafe.Add(a, uint32(df)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, nk, df, nl)
	a = m.M
	if aN == 0 {
		goto dV
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g6 {
		T = aN
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = g6 + 1
	T = aN
bB:
	np = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[66])))
	nq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if ha == 0 {
		goto dW
	}
	nr = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, T, g9)
	a = m.M
	U = nr
dX:
	if U != 0 {
		goto dY
	}
	dg = 0
	bW = dg
	bX = dg
	bY = d
	bZ = 1043
	b0 = dg
	b1 = T
	goto aJ
c4:
	g0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g0 {
		goto l
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g1
	if g1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto l
dT:
	g2 = 0
	g3 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if g2 <= g3 {
		g4 = g3
		goto dU
	}
	dw = 1042
	dx = g2
	goto U
dV:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto dZ
	}
	nm = m.G18
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, g7, nn)
	a = m.M
	if no == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	g8 = Fn4080(m, df)
	a = m.M
	if g8 == 0 {
		goto aI
	}
	T = g8
	goto bB
dW:
	ns = m.Env.PyObject_GetAttr(m, T, g9)
	a = m.M
	U = ns
	goto dX
dY:
	hb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hb {
		goto bC
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hc
	if hc != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bC:
	nt = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nu = m.G23
	if nt == nu {
		goto d0
	}
	aO = U
	ap = 0
	hh = -2147483647
	hi = b + 84
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	hj = 0
	bL = Fn4081(m, aO, hi, hh, hj)
	a = m.M
	if ap == hj {
		goto ab
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hk {
		goto ab
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hl
	if hl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	hm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hm {
		goto bD
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hn
	if hn != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bD:
	if bL != 0 {
		goto d2
	}
	dj = 0
	l = d
	n = g
	o = f
	p = c
	q = dj
	r = dj
	s = h
	t = 1043
	u = j
	v = e
	w = dj
	goto a
d0:
	dh = *(*int32)(unsafe.Add(a, uint32(U)+8))
	di = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hd {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hd + 1
d3:
	he = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < he {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = he + 1
d4:
	hf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hf {
		goto bE
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hg
	if hg != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bE:
	aO = dh
	ap = di
	hh = 2
	hi = b + 80
	goto d1
d2:
	ho = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ho {
		goto c
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hp
	if hp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto c
k:
	hx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[43])))
	dk = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[67])))
	nz = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, ny, dk, nz)
	a = m.M
	if aP == 0 {
		goto d5
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hy {
		V = aP
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hy + 1
	V = aP
bF:
	nD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nE = m.G23
	if nD == nE {
		goto d6
	}
	aQ = V
	aq = 0
	hF = b + 84
	hG = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	nF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nF
	hH = 0
	hI = Fn4081(m, aQ, hF, hG, hH)
	a = m.M
	if aq == hH {
		goto ac
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hJ {
		goto ac
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hK
	if hK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	hL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hL {
		goto bG
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hM
	if hM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bG:
	bN = 0
	if hI == bN {
		dv = bN
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hI
	hN = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[43])))
	dn = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[68])))
	nH = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, nG, dn, nH)
	a = m.M
	if aR == 0 {
		goto d8
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hO {
		W = aR
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hO + 1
	W = aR
bH:
	nL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nM = m.G23
	if nL == nM {
		goto d9
	}
	aS = W
	ar = 0
	hV = b + 84
	hW = -2147483647
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	nN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nN
	hX = 0
	hY = Fn4081(m, aS, hV, hW, hX)
	a = m.M
	if ar == hX {
		goto ad
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hZ {
		goto ad
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h0
	if h0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	h1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < h1 {
		goto bI
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h2
	if h2 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bI:
	dq = 0
	if hY == dq {
		du = dq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hY
	aT = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[69])))
	nP = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[70])))
	nQ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[43])))
	nR = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[71])))
	C = Fn4068(m, aT+714280, nO, c, nP, nQ, nR)
	a = m.M
	if C != 0 {
		goto eb
	}
	h3 = 0
	l = d
	n = g
	o = f
	p = c
	q = dq
	r = h3
	s = h
	t = 1052
	u = j
	v = e
	w = h3
	goto a
cX:
	hv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hv {
		goto k
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hw
	if hw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto k
d5:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto ec
	}
	nA = m.G18
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_GivenExceptionMatches(m, hz, nB)
	a = m.M
	if nC == 0 {
		dv = aL
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	hA = Fn4080(m, dk)
	a = m.M
	if hA == 0 {
		dv = aL
		goto V
	}
	V = hA
	goto bF
d6:
	dl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hB {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hB + 1
ed:
	hC = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hC {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hC + 1
ee:
	hD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hD {
		goto bJ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hE
	if hE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bJ:
	aQ = dl
	aq = dm
	hF = b + 80
	hG = 2
	goto d7
d8:
	hP = m.Env.PyErr_Occurred(m)
	a = m.M
	if hP == 0 {
		goto ef
	}
	nI = m.G18
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_GivenExceptionMatches(m, hP, nJ)
	a = m.M
	if nK == 0 {
		du = bN
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	hQ = Fn4080(m, dn)
	a = m.M
	if hQ == 0 {
		du = bN
		goto W
	}
	W = hQ
	goto bH
d9:
	do = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hR {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = hR + 1
eg:
	hS = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < hS {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = hS + 1
eh:
	hT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hT {
		goto bK
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hU
	if hU != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bK:
	aS = do
	ar = dp
	hV = b + 80
	hW = 2
	goto ea
eb:
	nS = m.G9
	if B == nS {
		goto bL
	}
	nT = m.G10
	if B == nT {
		goto bL
	}
	nU = m.G5
	if B != nU {
		goto ei
	}
bL:
	nV = m.G9
	h6 = base.B2i32(B == nV)
ej:
	h7 = 0
	if h6 == h7 {
		goto ek
	}
	bS = d
	bT = h7
	bU = 0
el:
	om = m.G5
	if ac != om {
		goto em
	}
	ai = h
ae:
	i1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i1 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = i1 + 1
en:
	bj = bS
	bk = g
	bl = f
	b3 = c
	bm = bT
	bn = bU
	bo = ai
	bp = ai
	bq = j
	br = e
	bs = C
	goto cb
ei:
	h4 = 0
	h5 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if h4 <= h5 {
		h6 = h5
		goto ej
	}
	l = d
	n = g
	o = f
	p = c
	q = h4
	r = 0
	s = h
	t = 1061
	u = j
	v = e
	w = C
	goto a
bM:
	l = d
	n = g
	o = f
	p = c
	q = d
	r = k
	s = h
	t = 1065
	u = j
	v = e
	w = C
	goto a
bN:
	l = ag
	n = g
	o = f
	p = c
	q = d
	r = k
	s = h
	t = 1069
	u = j
	v = e
	w = C
	goto a
af:
	l = bS
	n = g
	o = f
	p = c
	q = bT
	r = bU
	s = h
	t = 1072
	u = j
	v = e
	w = C
	goto a
ag:
	oy = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[53])))
	oz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if iR == 0 {
		goto eo
	}
	oA = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, X, iQ)
	a = m.M
	K = oA
ep:
	if K != 0 {
		goto eq
	}
	bW = bT
	bX = bU
	bY = bS
	bZ = 1072
	b0 = C
	b1 = X
	goto aJ
er:
	os = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ou = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn4058(m, aV, os, ot, ou)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn4038(m, ov)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	ow = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn4038(m, ow)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = at
	ox = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn4038(m, ox)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	goto bN
ek:
	h8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h8 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h8 + 1
es:
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[72])))
	aU = m.Env.PyUnicode_Format(m, nX, f)
	a = m.M
	if aU == 0 {
		h9 = 0
		aX = e
		aY = g
		aZ = f
		a0 = h9
		a1 = h9
		a2 = h
		a3 = 1062
		a4 = j
		a5 = e
		a6 = C
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	k = m.Env.PyObject_VectorcallMethod(m, nZ, b+80, int32(-2147483645), int32(0))
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ia {
		goto bO
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ib
	if ib != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bO:
	ic = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ic {
		goto bP
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = id
	if id != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bP:
	if k == 0 {
		dw = 1062
		dx = C
		goto U
	}
	ie = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ie {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ie + 1
et:
	n0 = m.G5
	if ac == n0 {
		ag = d
		goto s
	}
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[52])))
	Z = Fn4060(m, n2)
	a = m.M
	if Z == 0 {
		goto bM
	}
	n3 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[53])))
	n4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if ih == 0 {
		goto eu
	}
	n5 = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, Z, ig)
	a = m.M
	J = n5
ev:
	if J != 0 {
		goto ew
	}
	aX = Z
	aY = g
	aZ = f
	a0 = d
	a1 = k
	a2 = h
	a3 = 1065
	a4 = j
	a5 = e
	a6 = C
	goto X
s:
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ir {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ir + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	n9 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[74])))
	if ah == 0 {
		ix = k
		goto ey
	}
	is = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < is {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = is + 1
ez:
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[75])))
	bP = m.Env.PyObject_VectorcallMethod(m, ob, b+80, int32(-2147483645), ah)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < it {
		goto bQ
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iu
	if iu != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bQ:
	iv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iv {
		goto bR
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iw
	if iw != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bR:
	if bP != 0 {
		goto eA
	}
	ix = 0
ey:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Fn4038(m, ix)
	a = m.M
	Fn4205(m, aV, b+176, b+172, b+168)
	a = m.M
	Fn4057(m, aV, b+188, b+184, b+180)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iy {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iy + 1
eB:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iz
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bQ = m.Env.PyObject_VectorcallMethod(m, od, b+80, int32(-2147483647), iz)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iA {
		goto bS
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iB
	if iB != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bS:
	if bQ == 0 {
		goto er
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iC {
		goto bT
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iD
	if iD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bT:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+176))
	of = *(*int32)(unsafe.Add(a, uint32(b)+172))
	og = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn4058(m, aV, oe, of, og)
	a = m.M
	oh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn4101(m, aV, oh, oi, oj)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = as
	l = ag
	n = g
	o = f
	p = c
	q = d
	r = k
	s = h
	t = 1067
	u = j
	v = e
	w = C
	goto a
eu:
	n6 = m.Env.PyObject_GetAttr(m, Z, ig)
	a = m.M
	J = n6
	goto ev
ew:
	ii = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ii {
		goto bU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ij
	if ij != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bU:
	ik = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ik {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ik + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	bO = m.Env.PyObject_VectorcallMethod(m, n8, b+80, int32(-2147483645), int32(0))
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < il {
		goto ah
	}
	dr = il + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dr
	if dr != 0 {
		in = dr
		goto eD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < im {
		goto ah
	}
	in = im
eD:
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = io
	if io != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	if bO == 0 {
		goto bM
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ip {
		ag = bO
		goto s
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iq
	if iq != 0 {
		ag = bO
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = bO
	goto s
eA:
	iE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iE {
		goto bV
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iF
	if iF != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bV:
	iG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iG {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iG + 1
eE:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iH
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bR = m.Env.PyObject_VectorcallMethod(m, ol, b+80, int32(-2147483647), iH)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iI {
		goto bW
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iJ
	if iJ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bW:
	if bR == 0 {
		goto bN
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iK {
		goto bX
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iL
	if iL != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bX:
	bS = ag
	bT = d
	bU = k
	goto el
em:
	iM = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[43])))
	ds = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[52])))
	oo = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, on, ds, oo)
	a = m.M
	if aW == 0 {
		goto eF
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iN {
		X = aW
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = iN + 1
	X = aW
	goto ag
eF:
	iO = m.Env.PyErr_Occurred(m)
	a = m.M
	if iO == 0 {
		goto eG
	}
	op = m.G18
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_GivenExceptionMatches(m, iO, oq)
	a = m.M
	if or == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eG:
	iP = Fn4080(m, ds)
	a = m.M
	if iP != 0 {
		X = iP
		goto ag
	}
	goto af
eo:
	oB = m.Env.PyObject_GetAttr(m, X, iQ)
	a = m.M
	K = oB
	goto ep
eq:
	iS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iS {
		goto bY
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iT
	if iT != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bY:
	iU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iU {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = iU + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	bV = m.Env.PyObject_VectorcallMethod(m, oD, b+80, int32(-2147483646), int32(0))
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iV {
		goto ai
	}
	dt = iV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		iX = dt
		goto eI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iW {
		goto ai
	}
	iX = iW
eI:
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iY
	if iY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	if bV == 0 {
		goto af
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iZ {
		ai = bV
		goto ae
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i0
	if i0 != 0 {
		ai = bV
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ai = bV
	goto ae
aE:
	jg = 0
	l = d
	n = dB
	o = dC
	p = c
	q = jc
	r = jg
	s = dD
	t = dE
	u = dF
	v = dG
	w = jg
	goto a
}
func Fn4961(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4960(m, l0, l1, 0)
	return a
}
func Fn10226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, ks, b, eg, bm, kt, ku, kv, eh, cH, kw, kx, cI, ei, ej, ek int32
	var el, bQ, ky, cJ, aq, kz, em, cK, en, cL, eo, kA, aH, aI, aJ, ep int32
	var kB, cM, bn, kC, kD, eq, er, kE, kF, cN, bR, aK, kG, kH, kI, es int32
	var aL, et, cO, kJ, kK, kL, kM, bo, eu, ev, ew, bS, bp, ex, ey, kN int32
	var kO, kP, kQ, kR, kS, aM, ez, eA, eB, eC, eD, eE, eF, F, eG, c int32
	var bq, kT, kU, kV, kW, eH, eI, eJ, bT, kX, kY, eK, eL, eM, cP, cQ int32
	var eN, kZ, eO, bU, cR, eP, eQ, eR, q, r, ar, ab, k0, k1, eS, k2 int32
	var cS, eT, cT, eU, eV, cU, bV, cV, eW, k3, k4, k5, eX, eY, cW, s int32
	var eZ, e0, k6, k7, e1, e2, cX, e3, k8, e4, cY, e5, e6, br, k9, la int32
	var lb, lc, cZ, e7, e8, e9, ld, le, lf, c0, fa, c1, fb, fc, fd, lg int32
	var G, bW, fe, ff, c2, lh, c3, bX, fg, fh, fi, fj, bY, li, fk, lj int32
	var lk, fl, fm, t, fn, fo, fp, u, fq, fr, fs, ll, ft, lm, ln, aN int32
	var aO, fu, fv, c4, c5, fw, fx, bZ, ac, as, b0, bs, fy, fz, fA, fB int32
	var fC, fD, fE, fF, lo, fG, lp, fH, c6, fI, fJ, lq, lr, ls, bt, lt int32
	var lu, aP, aQ, fK, fL, c7, c8, fM, fN, b1, ad, b2, b3, bu, fO, fP int32
	var fQ, fR, c9, fS, fT, fU, fV, fW, fX, I, fY, fZ, lv, f0, lw, lx int32
	var aR, aS, f1, f2, da, db, f3, f4, at, b4, b5, ae, bv, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, ly, gd, lz, ge, dc, bw, lA, lB, aT, aU, gf int32
	var gg, dd, de, gh, gi, au, b6, b7, af, bx, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, R, lC, lD, aV, b8, df, S, gu, gv, gw, b9, gx int32
	var lE, lF, gy, gz, lG, lH, gA, gB, gC, dg, dh, gD, lI, gE, di, ca int32
	var dj, cb, dk, g, f, h, y, ag, lJ, lK, gF, lL, dl, gG, dm, gH int32
	var gI, dn, cc, do, gJ, lM, lN, lO, gK, gL, v, ah, gM, lP, lQ, gN int32
	var gO, dp, gP, lR, gQ, dq, gR, gS, by, lS, lT, lU, lV, dr, gT, gU int32
	var gV, lW, lX, lY, ds, gW, dt, gX, gY, gZ, lZ, H, cd, g0, g1, g2 int32
	var du, l6, dv, ce, g3, g4, g5, g6, cf, l7, g7, l8, l9, g8, g9, w int32
	var ha, hb, hc, d, hd, he, hf, ma, hg, mb, mc, aW, aX, hh, hi, dw int32
	var dx, hj, hk, av, cg, ai, ch, bz, hl, hm, hn, ho, hp, hq, hr, hs int32
	var md, ht, me, hu, dy, hv, hw, mf, mg, mh, bA, mi, mj, aY, aZ, hx int32
	var hy, dz, dA, hz, hA, aw, aj, ci, cj, bB, hB, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, e, hL, mk, hM, hN, ml, mm, a0, a1, hO, hP, dB int32
	var dC, hQ, hR, ak, ax, ck, cl, ay, hS, hT, hU, hV, bC, hW, hX, mn int32
	var mo, a2, dD, T, hY, hZ, h0, cm, h1, mp, mq, h2, h3, h4, mr, ms int32
	var a3, a4, h5, h6, dE, dF, h7, h8, al, az, cn, co, aA, h9, ia, ib int32
	var ic, bD, id, ie, mt, mu, a5, dG, U, ig, ih, ii, cp, ij, mv, mw int32
	var ik, il, bE, mx, dH, aB, my, im, dI, in, dJ, io, mz, aC, J, K int32
	var mA, am, mB, mC, mD, mE, mF, ip, mG, mH, iq, ir, is, dK, it, iu int32
	var mI, iv, iw, ix, mJ, mK, iy, iz, a6, mL, mM, a7, bF, iA, iB, dL int32
	var dM, iC, iD, aD, bG, cq, cr, a8, iE, iF, iG, iH, dN, iI, iJ, dO int32
	var mN, mO, a9, ba, iK, iL, mP, iM, iN, mQ, dP, mR, mS, dQ, cs, aE int32
	var L, an, mT, mU, iO, mV, dR, iP, dS, iQ, iR, dT, ct, dU, iS, mW int32
	var mX, mY, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, x, i4, i5 int32
	var i6, i7, mZ, i8, m0, m1, bb, bc, i9, ja, dV, dW, jb, jc, ao, aF int32
	var cu, cv, bH, jd, je, jf, jg, jh, ji, jj, jk, m2, jl, m3, jm, jn int32
	var bd, m4, m5, m6, m7, be, bf, jo, jp, dX, dY, jq, jr, ap, aG, cw int32
	var cx, bI, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, V, m8, m9, bg int32
	var dZ, d0, W, jC, jD, jE, cy, jF, na, nb, jG, jH, jI, jJ, jK, jL int32
	var bh, bi, bj, nc, nd, d1, jM, d2, d3, jN, jO, z, A, B, C, D int32
	var jP, cz, jQ, jR, jS, jT, jU, jV, d4, d5, X, Y, Z, aa, jW, bJ int32
	var bK, cA, d6, d7, jX, d8, d9, jY, N, O, P, Q, jZ, i, j, k int32
	var l, n, o, p, j0, j1, bL, ea, bk, eb, ec, bl, ed, ee, ef, cB int32
	var j2, j3, cC, j4, j5, cD, j6, j7, cE, j8, j9, cF, ka, kb, kc, kd int32
	var ke, kf, kg, cG, kh, bM, bN, bO, bP, ki, kj, kk, kl, km, kn, ko int32
	var kp, kq, kr int32
	_, _, _, _, _, _ = lc, lf, ls, lV, lY, mh
	E = 0
	ks = m.G0
	b = ks - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eg {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eg + 1
bB:
	bm = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[79])))
	kv = m.Env.PyObject_HasAttrWithError(m, l0, ku)
	a = m.M
	switch kv + 1 {
	case 0:
		ea = l0
		bk = E
		eb = bm
		ec = 1140
		bl = bm
		ed = bm
		ee = bm
		ef = bm
		goto am
	case 1:
		goto bC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l0
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eh {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eh + 1
bD:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	cI = m.Env.PyObject_VectorcallMethod(m, kx, b+96, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cI
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ei {
		goto an
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ej
	if ej != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if cI != 0 {
		goto bE
	}
	j0 = cH
	j1 = 1141
bF:
	bL = 0
	ea = l0
	bk = j0
	eb = bL
	ec = j1
	bl = bL
	ed = bL
	ee = bL
	ef = bL
am:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cB == 0 {
		goto o
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j2 {
		goto o
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = j3
	if j3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
o:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cC == 0 {
		goto p
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < j4 {
		goto p
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = j5
	if j5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
p:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cD == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
q:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cE == 0 {
		goto r
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < j8 {
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = j9
	if j9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
r:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cF == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ka {
		goto s
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kb
	if kb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
s:
	if bl == 0 {
		goto t
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kc {
		goto t
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kd
	if kd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
t:
	if bk == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
u:
	kg = m.G1
	Fn9973(m, kg+59846, ec, kg+2323)
	a = m.M
	cG = ea
	kh = 0
	bM = eb
	bN = ed
	bO = ee
	bP = ef
bG:
	if bP == 0 {
		goto v
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ki {
		goto v
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kj
	if kj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
v:
	if bO == 0 {
		goto w
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kk {
		goto w
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kl
	if kl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
w:
	if bM == 0 {
		goto x
	}
	km = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < km {
		goto x
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kn
	if kn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
x:
	if bN == 0 {
		goto y
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ko {
		goto y
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kp
	if kp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
y:
	kq = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kq {
		goto ao
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kr
	if kr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ao:
	m.G0 = b + 160
	return kh
ap:
	eG = 0
	c = m.Env.PyList_New(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	if c != 0 {
		goto bH
	}
	bq = 0
	i = eG
	j = bq
	k = 1158
	l = bq
	n = bq
	o = bq
	p = bq
a:
	ea = F
	bk = i
	eb = j
	ec = k
	bl = l
	ed = n
	ee = o
	ef = p
	goto am
bC:
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	cJ = ky
bI:
	aq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if aq == 0 {
		goto bJ
	}
	kz = m.G5
	if aq != kz {
		goto bK
	}
bJ:
	em = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if em != 0 {
		cJ = em
		goto bI
	}
	cK = 0
	aH = cK
	aI = cK
	aJ = cK
bL:
	ep = 1148
	kB = m.Env.PyObject_Size(m, l0)
	a = m.M
	switch kB + 1 {
	case 0:
		bR = ep
		goto aq
	case 1:
		goto ar
	default:
	}
	cM = 0
	bn = Fn10127(m, l0, cM, cM)
	a = m.M
	if bn == cM {
		bR = ep
		goto aq
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if kD&67108864 != 0 {
		goto ar
	}
	kE = m.G15
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	cN = 0
	Fn10006(m, kF, cN, cN, cN)
	a = m.M
	bR = 1149
aq:
	aK = 0
	Fn9935(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	Fn9935(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	kG = m.G15
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = Fn10122(m, bQ, kH)
	a = m.M
	if kI == aK {
		ez = bR
		goto bM
	}
	es = m.G1
	Fn9973(m, es+59846, bR, es+2323)
	a = m.M
	Fn10114(m, bQ, b+156, b+152, b+148)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	et = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < et {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = et + 1
bN:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kK
	kL = m.G15
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	bo = Fn9963(m, kM, b+100, -2147483647)
	a = m.M
	Fn9935(m, cO)
	a = m.M
	if bo == cO {
		goto z
	}
	eu = 0
	Fn10006(m, bo, eu, eu, aL)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ev {
		goto z
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ew
	if ew != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
z:
	bS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	Fn9935(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bp
	Fn9935(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	Fn10227(m, bS, b+124, b+120, b+116)
	a = m.M
	Fn10114(m, bS, b+136, b+132, b+128)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ex {
		goto at
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ey
	if ey != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
at:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10123(m, bS, kN, kO, kP)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn9996(m, bS, kQ, kR, kS)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	ez = 1155
bM:
	Fn10123(m, bQ, aH, aJ, aI)
	a = m.M
	j0 = aK
	j1 = ez
	goto bF
bE:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ek {
		goto au
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = el
	if el != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	F = cI
	goto ap
bK:
	en = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < en {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = en + 1
bO:
	cL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eo {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eo + 1
bP:
	kA = m.Env.PyException_GetTraceback(m, aq)
	a = m.M
	aH = cL
	aI = kA
	aJ = aq
	goto bL
ar:
	if aH == 0 {
		goto A
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eA {
		goto A
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eB
	if eB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
A:
	if aJ == 0 {
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		goto B
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
B:
	if aI == 0 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	F = l0
	goto ap
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kT = m.G9
	if l1 == kT {
		goto av
	}
	kU = m.G10
	if l1 == kU {
		goto av
	}
	kV = m.G5
	if l1 != kV {
		goto bQ
	}
av:
	kW = m.G9
	eJ = base.B2i32(l1 == kW)
bR:
	bT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if eJ != 0 {
		goto bS
	}
	kX = m.G31
	if bT == kX {
		goto bT
	}
	kY = m.G32
	if bT != kY {
		goto bU
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	eK = 0
	eL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eL {
		bU = eK
		cR = eK
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eL + 1
	eM = 0
	bU = eM
	cR = eM
aw:
	eP = b + 100
	eQ = b + 96 | 4
	eR = 0
	q = eR
	r = eR
	ar = cR
bV:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bU != 0 {
		goto bW
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	k1 = m.G31
	eS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if k0 != k1 {
		goto bX
	}
	if eS <= ar {
		goto l
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(k2+ar<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if eT < 1073741824 {
		eV = eT
		cU = cS
		goto ax
	}
	bV = cS
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	s = bV
	eZ = ar + 1
bY:
	e0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k6 = m.G32
	if e0 == k6 {
		goto bZ
	}
	k7 = m.G31
	if e0 != k7 {
		goto b0
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e1 != 2 {
		br = e1
		goto az
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < e3 {
		e4 = e2
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = e3 + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e4 = k8
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < e5 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = e5 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cY
aA:
	fc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fc {
		goto aB
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fd
	if fd != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	t = lg
b3:
	if r == 0 {
		goto D
	}
	fn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fn {
		goto D
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fo
	if fo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fp
	u = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if q == fp {
		goto E
	}
	fq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fq {
		goto E
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fr
	if fr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	fs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+87)))
	if ll&8 == 0 {
		goto b4
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ft {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ft + 1
b5:
	lm = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ln = m.G23
	if lm == ln {
		goto b6
	}
	bZ = eP
	ac = 0
	as = l5
	b0 = -2147483646
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	bs = Fn9963(m, as, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	if ac == 0 {
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fy {
		goto G
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fz
	if fz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fA {
		goto aC
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fB
	if fB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aC:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fC
	if bs != 0 {
		goto b7
	}
	d8 = fC
	d9 = 1162
aD:
	jY = 0
	i = d8
	j = u
	k = d9
	l = jY
	n = jY
	o = t
	p = c
	goto a
c:
	jZ = 0
	i = N
	j = O
	k = P
	l = jZ
	n = jZ
	o = Q
	p = c
	goto a
aE:
	N = 0
	O = q
	P = 1160
	Q = r
	goto c
H:
	jX = 0
	i = d6
	j = u
	k = d7
	l = jX
	n = jX
	o = I
	p = c
	goto a
f:
	cA = 0
	i = bJ
	j = cA
	k = bK
	l = cA
	n = cA
	o = cA
	p = c
	goto a
bQ:
	eH = 0
	eI = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if eH <= eI {
		eJ = eI
		goto bR
	}
	bJ = eH
	bK = 1159
	goto f
aF:
	jW = 0
	i = jW
	j = g
	k = 1172
	l = jW
	n = f
	o = h
	p = c
	goto a
d:
	i = X
	j = Y
	k = Z
	l = 0
	n = f
	o = aa
	p = c
	goto a
I:
	i = d4
	j = d
	k = d5
	l = 0
	n = f
	o = w
	p = c
	goto a
b:
	jP = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = aC
	if cz == 0 {
		goto J
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jQ {
		goto J
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jR
	if jR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
J:
	if J == 0 {
		goto K
	}
	jS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jS {
		goto K
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jT
	if jT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if K == 0 {
		goto L
	}
	jU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jU {
		goto L
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jV
	if jV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	i = z
	j = D
	k = A
	l = B
	n = C
	o = e
	p = c
	goto a
aG:
	z = 0
	A = jN
	B = jO
	C = f
	D = d
	goto b
M:
	z = d2
	A = d3
	B = 0
	C = x
	D = d
	goto b
g:
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[81])))
	d1 = m.Env.PyUnicode_Join(m, nd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	if d1 != 0 {
		goto b8
	}
	jM = 0
	i = jM
	j = bh
	k = 1200
	l = jM
	n = bi
	o = bj
	p = c
	goto a
aH:
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
	bh = jJ
	bi = jK
	bj = jL
	goto g
bS:
	lG = m.G31
	if bT == lG {
		goto b9
	}
	lH = m.G32
	if bT != lH {
		goto ca
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	gA = 0
	gB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gB {
		di = gA
		ca = gA
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gB + 1
	gC = 0
	di = gC
	ca = gC
aI:
	dj = b + 100
	cb = b + 96 | 4
	dk = 0
	g = dk
	f = dk
	h = dk
	y = di
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ca != 0 {
		goto cb
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lK = m.G31
	gF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if lJ != lK {
		goto cc
	}
	if gF <= y {
		goto m
	}
	lL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(lL+y<<2)))
	gG = *(*int32)(unsafe.Add(a, uint32(dl)))
	if gG < 1073741824 {
		gI = gG
		dn = dl
		goto aJ
	}
	cc = dl
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	v = cc
	ah = y + 1
cd:
	gM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lP = m.G32
	if gM == lP {
		goto ce
	}
	lQ = m.G31
	if gM != lQ {
		goto cf
	}
	gN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gN != 2 {
		by = gN
		goto aL
	}
	gO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < gP {
		gQ = gO
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = gP + 1
	lR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gQ = lR
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < gR {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = gR + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dq
aM:
	gY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gY {
		goto aN
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gZ
	if gZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w = lZ
ci:
	if h == 0 {
		goto N
	}
	ha = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ha {
		goto N
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hb
	if hb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hc
	d = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g == hc {
		goto O
	}
	hd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hd {
		goto O
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = he
	if he != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	hf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+87)))
	if ma&8 == 0 {
		goto cj
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hg {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hg + 1
ck:
	mb = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mc = m.G23
	if mb == mc {
		goto cl
	}
	av = l5
	cg = dj
	ai = 0
	ch = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	bz = Fn9963(m, av, cg, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	if ai == 0 {
		goto Q
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hl {
		goto Q
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hm
	if hm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hn {
		goto aO
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ho
	if ho != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aO:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hp
	if bz != 0 {
		goto cm
	}
	d4 = hp
	d5 = 1174
	goto I
bU:
	cP = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cP
	cQ = 0
	eN = 1160
	if cP == cQ {
		bJ = cQ
		bK = eN
		goto f
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(kZ)+112))
	if eO == 0 {
		bJ = cQ
		bK = eN
		goto f
	}
	bU = eO
	cR = -1
	goto aw
l:
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eX {
		bh = q
		bi = 0
		bj = r
		goto g
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eY
	cW = 0
	if eY == cW {
		jI = ab
		jJ = q
		jK = cW
		jL = r
		goto aH
	}
	bh = q
	bi = cW
	bj = r
	goto g
bW:
	cV = m.T0[bU].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cV
	if cV != 0 {
		s = cV
		eZ = ar
		goto bY
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto l
	}
	k3 = m.G27
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = Fn9995(m, eW, k4)
	a = m.M
	if k5 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(cU))) = eV + 1
	bV = cU
	goto ay
bX:
	if eS <= ar {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ab+ar<<2+16)))
	eU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eU {
		bV = cT
		goto ay
	}
	eV = eU
	cU = cT
	goto ax
h:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+87)))
	if lv&8 == fY {
		goto cn
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < f0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = f0 + 1
co:
	lw = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	lx = m.G23
	if lw == lx {
		goto cp
	}
	at = l5
	b4 = eP
	b5 = -2147483646
	ae = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	bv = Fn9963(m, at, b4, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	if ae == 0 {
		goto S
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f5 {
		goto S
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f6
	if f6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f7 {
		goto aP
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f8
	if f8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f9
	if bv != 0 {
		goto cq
	}
	d6 = f9
	d7 = 1167
	goto H
aQ:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	I = fX
	goto h
aR:
	lt = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	lu = m.G23
	if lt == lu {
		goto cr
	}
	b1 = -2147483644
	ad = 0
	b2 = eQ
	b3 = l5
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	bu = Fn9963(m, b3, b2, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	if ad == 0 {
		goto U
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fO {
		goto U
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fP
	if fP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fQ {
		goto aS
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fR
	if fR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fS = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fS {
		goto aT
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = fT
	if fT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aT:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fU
	if bu != 0 {
		goto cs
	}
	d8 = fU
	d9 = 1164
	goto aD
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fh
	fI = m.G1
	if bX != 0 {
		goto cu
	}
	fJ = 20997
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI + fJ
	lq = m.G26
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, fI+42843, b+32)
	a = m.M
	N = bY
	O = q
	P = bW
	Q = r
	goto c
b0:
	G = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	bW = 1160
	if G != 0 {
		goto cw
	}
	N = 0
	O = q
	P = bW
	Q = r
	goto c
cx:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c0
	fa = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fa {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = fa + 1
cy:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c1
	fb = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fb + 1
	goto aA
az:
	if br < 3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	k9 = m.G1
	la = m.G26
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, k9+99663, b)
	a = m.M
	goto aE
bZ:
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e6 == 2 {
		goto cx
	}
	br = e6
	goto az
cz:
	cZ = 0
	e7 = 1160
	if br < cZ {
		N = cZ
		O = q
		P = e7
		Q = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	e8 = m.G1
	if br == 1 {
		goto cA
	}
	e9 = 20997
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e8 + e9
	ld = m.G26
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, e8+42843, b+16)
	a = m.M
	N = cZ
	O = q
	P = e7
	Q = r
	goto c
cA:
	e9 = 100125
	goto cB
cw:
	fe = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fe {
		goto aU
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ff
	if ff != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aU:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c2
	lh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(lh)+112))
	bX = m.T0[c3].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	if bX == c2 {
		fh = c2
		goto cC
	}
	fg = m.T0[c3].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fg
	if fg != 0 {
		goto cD
	}
	fh = 1
cC:
	fi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fi {
		goto aV
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fj
	if fj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aV:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	li = Fn10135(m)
	a = m.M
	if li == bY {
		goto ct
	}
	N = bY
	O = q
	P = bW
	Q = r
	goto c
cD:
	fk = 0
	lj = m.T0[c3].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	lk = Fn10133(m, lj, 2)
	a = m.M
	if lk < fk {
		N = fk
		O = q
		P = bW
		Q = r
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fl {
		goto aW
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fm
	if fm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	t = bX
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fF {
		fG = fs
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = fF + 1
	lo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fG = lo
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	lp = m.G14
	if fG != lp {
		goto cF
	}
	fH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fH {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fH + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	bt = t
	goto aR
b6:
	aN = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fu + 1
cH:
	fv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fv {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fv + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	c4 = 3
	c5 = b + 96
	fw = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fw {
		bZ = c5
		ac = aN
		as = aO
		b0 = c4
		goto F
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fx
	if fx != 0 {
		bZ = c5
		ac = aN
		as = aO
		b0 = c4
		goto F
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	bZ = c5
	ac = aN
	as = aO
	b0 = c4
	goto F
b7:
	fD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fD {
		I = bs
		goto h
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fE
	if fE == 0 {
		fX = bs
		goto aQ
	}
	I = bs
	goto h
cF:
	c6 = m.Env.PyObject_Str(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c6
	if c6 != 0 {
		bt = c6
		goto aR
	}
	d8 = 0
	d9 = 1164
	goto aD
cu:
	fJ = 100125
	goto cv
cr:
	aP = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fK + 1
cJ:
	fL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fL {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fL + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	c7 = 5
	c8 = b + 96
	fM = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fM {
		b1 = c7
		ad = aP
		b2 = c8
		b3 = aQ
		goto T
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fN
	if fN != 0 {
		b1 = c7
		ad = aP
		b2 = c8
		b3 = aQ
		goto T
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	b1 = c7
	ad = aP
	b2 = c8
	b3 = aQ
	goto T
cs:
	fV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fV {
		I = bu
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fW
	if fW != 0 {
		I = bu
		goto h
	}
	fX = bu
	goto aQ
i:
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[82])))
	aV = m.Env.PyNumber_Add(m, I, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	b8 = 0
	df = 1170
	if aV == b8 {
		N = b8
		O = R
		P = df
		Q = I
		goto c
	}
	S = Fn10134(m, aV, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	if S == 0 {
		N = b8
		O = R
		P = df
		Q = I
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gu {
		goto aX
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gv
	if gv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gw <= b9 {
		goto aY
	}
	if b9 <= gw>>1 {
		goto aY
	}
	gx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gx {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gx + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b9 + 1
	lE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lE+b9<<2))) = S
cM:
	gy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gy {
		goto aZ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gz
	if gz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	q = R
	r = I
	ar = eZ
	goto bV
a0:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	R = gt
	goto i
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gc {
		gd = fZ
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = gc + 1
	ly = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gd = ly
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	lz = m.G14
	if gd != lz {
		goto cO
	}
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ge + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	bw = u
cQ:
	lA = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	lB = m.G23
	if lA == lB {
		goto cR
	}
	au = l5
	b6 = -2147483644
	b7 = eQ
	af = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	bx = Fn9963(m, au, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	if af == 0 {
		goto W
	}
	gj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gj {
		goto W
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gk
	if gk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gl {
		goto a1
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gm
	if gm != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gn {
		goto a2
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gp
	if gp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a2:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gq
	if bx != 0 {
		goto cS
	}
	d6 = gq
	d7 = 1169
	goto H
cp:
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f1 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = f1 + 1
cT:
	f2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f2 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = f2 + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	da = 3
	db = b + 96
	f3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < f3 {
		at = aS
		b4 = db
		b5 = da
		ae = aR
		goto R
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = f4
	if f4 != 0 {
		at = aS
		b4 = db
		b5 = da
		ae = aR
		goto R
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	at = aS
	b4 = db
	b5 = da
	ae = aR
	goto R
cq:
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ga {
		R = bv
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gb
	if gb == 0 {
		gt = bv
		goto a0
	}
	R = bv
	goto i
cO:
	dc = m.Env.PyObject_Str(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dc
	if dc != 0 {
		bw = dc
		goto cQ
	}
	d6 = 0
	d7 = 1169
	goto H
cR:
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gf {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gf + 1
cV:
	gg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gg {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gg + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	dd = 5
	de = b + 96
	gh = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gh {
		au = aU
		b6 = dd
		b7 = de
		af = aT
		goto V
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = gi
	if gi != 0 {
		au = aU
		b6 = dd
		b7 = de
		af = aT
		goto V
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	au = aU
	b6 = dd
	b7 = de
	af = aT
	goto V
cS:
	gr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gr {
		R = bx
		goto i
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gs
	if gs != 0 {
		R = bx
		goto i
	}
	gt = bx
	goto a0
aY:
	lF = m.Env.PyList_Append(m, c, S)
	a = m.M
	if lF == -1 {
		N = b8
		O = R
		P = df
		Q = I
		goto c
	}
	goto cM
ca:
	dg = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dg
	dh = 0
	gD = 1172
	if dg == dh {
		bJ = dh
		bK = gD
		goto f
	}
	lI = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(lI)+112))
	if gE == 0 {
		bJ = dh
		bK = gD
		goto f
	}
	di = -1
	ca = gE
	goto aI
m:
	gK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gK {
		bh = g
		bi = f
		bj = h
		goto g
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gL
	if gL != 0 {
		bh = g
		bi = f
		bj = h
		goto g
	}
	jI = ag
	jJ = g
	jK = f
	jL = h
	goto aH
cb:
	do = m.T0[ca].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = do
	if do != 0 {
		v = do
		ah = y
		goto cd
	}
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto m
	}
	lM = m.G27
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = Fn9995(m, gJ, lN)
	a = m.M
	if lO == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aJ:
	*(*int32)(unsafe.Add(a, uint32(dn))) = gI + 1
	cc = dn
	goto aK
cc:
	if gF <= y {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ag+y<<2+16)))
	gH = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gH {
		cc = dm
		goto aK
	}
	gI = gH
	dn = dm
	goto aJ
j:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hL
	mk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if hM&134217728 == hL {
		goto cX
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hN {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hN + 1
cY:
	ml = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mm = m.G23
	if ml == mm {
		goto cZ
	}
	ak = 0
	ax = l5
	ck = dj
	cl = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	ay = Fn9963(m, ax, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	if ak == 0 {
		goto Y
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hS {
		goto Y
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hT
	if hT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hU {
		goto a3
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hV
	if hV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a3:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bC
	if ay != 0 {
		goto c0
	}
	i = bC
	j = d
	k = 1179
	l = 0
	n = f
	o = e
	p = c
	goto a
a4:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = hK
	goto j
a5:
	mi = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mj = m.G23
	if mi == mj {
		goto c1
	}
	aw = l5
	aj = 0
	ci = cb
	cj = -2147483644
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	bB = Fn9963(m, aw, ci, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	if aj == 0 {
		goto aa
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hB {
		goto aa
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hC
	if hC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hD {
		goto a6
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hE
	if hE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hF {
		goto a7
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hG
	if hG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a7:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hH
	if bB != 0 {
		goto c2
	}
	d4 = hH
	d5 = 1176
	goto I
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g4
	hv = m.G1
	if ce != 0 {
		goto c4
	}
	hw = 20997
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hv + hw
	mf = m.G26
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, hv+42843, b+80)
	a = m.M
	i = cf
	j = g
	k = cd
	l = 0
	n = f
	o = h
	p = c
	goto a
cf:
	H = m.Env.PyObject_GetIter(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	cd = 1172
	if H != 0 {
		goto c6
	}
	g0 = 0
	i = g0
	j = g
	k = cd
	l = g0
	n = f
	o = h
	p = c
	goto a
c7:
	ds = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	gW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gW {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gW + 1
c8:
	dt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	gX = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gX + 1
	goto aM
aL:
	if by < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lS = m.G1
	lT = m.G26
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, lS+99663, b+48)
	a = m.M
	goto aF
ce:
	gS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gS == 2 {
		goto c7
	}
	by = gS
	goto aL
c9:
	dr = 0
	gT = 1172
	if by < dr {
		X = dr
		Y = g
		Z = gT
		aa = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	gU = m.G1
	if by == 1 {
		goto da
	}
	gV = 20997
db:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gU + gV
	lW = m.G26
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, gU+42843, b+64)
	a = m.M
	i = dr
	j = g
	k = gT
	l = 0
	n = f
	o = h
	p = c
	goto a
da:
	gV = 100125
	goto db
c6:
	g1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g1 {
		goto a8
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g2
	if g2 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a8:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = du
	l6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(l6)+112))
	ce = m.T0[dv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	if ce == du {
		g4 = du
		goto dc
	}
	g3 = m.T0[dv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g3
	if g3 != 0 {
		goto dd
	}
	g4 = 1
dc:
	g5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g5 {
		goto a9
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g6
	if g6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a9:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cf
	l7 = Fn10135(m)
	a = m.M
	if l7 == cf {
		goto c3
	}
	X = cf
	Y = g
	Z = cd
	aa = h
	goto d
dd:
	g7 = 0
	l8 = m.T0[dv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	l9 = Fn10133(m, l8, 2)
	a = m.M
	if l9 < g7 {
		X = g7
		Y = g
		Z = cd
		aa = h
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g8 {
		goto ba
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g9
	if g9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	w = ce
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hs {
		ht = hf
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hs + 1
	md = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ht = md
de:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l5
	me = m.G14
	if ht != me {
		goto df
	}
	hu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hu {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hu + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	bA = w
	goto a5
cl:
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hh {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hh + 1
dh:
	hi = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hi {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = hi + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	dw = 3
	dx = b + 96
	hj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hj {
		av = aX
		cg = dx
		ai = aW
		ch = dw
		goto P
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hk
	if hk != 0 {
		av = aX
		cg = dx
		ai = aW
		ch = dw
		goto P
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	av = aX
	cg = dx
	ai = aW
	ch = dw
	goto P
cm:
	hq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hq {
		e = bz
		goto j
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hr
	if hr == 0 {
		hK = bz
		goto a4
	}
	e = bz
	goto j
df:
	dy = m.Env.PyObject_Str(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dy
	if dy != 0 {
		bA = dy
		goto a5
	}
	d4 = 0
	d5 = 1176
	goto I
c4:
	hw = 100125
	goto c5
c1:
	aY = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hx {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = hx + 1
dj:
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hy {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hy + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ
	dz = 5
	dA = b + 96
	hz = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hz {
		aw = aZ
		aj = aY
		ci = dA
		cj = dz
		goto Z
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hA
	if hA != 0 {
		aw = aZ
		aj = aY
		ci = dA
		cj = dz
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	aw = aZ
	aj = aY
	ci = dA
	cj = dz
	goto Z
c2:
	hI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hI {
		e = bB
		goto j
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hJ
	if hJ != 0 {
		e = bB
		goto j
	}
	hK = bB
	goto a4
cX:
	if hM&268435456 == 0 {
		goto dl
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < h4 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = h4 + 1
dm:
	mr = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ms = m.G23
	if mr == ms {
		goto dn
	}
	al = 0
	az = l5
	cn = cb
	co = -2147483644
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	aA = Fn9963(m, az, cn, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	if al == 0 {
		goto ac
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h9 {
		goto ac
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ia
	if ia != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ib {
		goto bb
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ic
	if ic != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bb:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bD
	if aA != 0 {
		goto do
	}
	i = bD
	j = d
	k = 1182
	l = 0
	n = f
	o = e
	p = c
	goto a
cZ:
	a0 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hO {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hO + 1
dp:
	hP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hP {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hP + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	dB = 3
	dC = b + 96
	hQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hQ {
		ak = a0
		ax = a1
		ck = dC
		cl = dB
		goto X
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hR
	if hR != 0 {
		ak = a0
		ax = a1
		ck = dC
		cl = dB
		goto X
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ak = a0
	ax = a1
	ck = dC
	cl = dB
	goto X
c0:
	hW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hW {
		goto bc
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hX
	if hX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bc:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[82])))
	a2 = m.Env.PyNumber_Add(m, e, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	dD = 1180
	if a2 == 0 {
		X = bC
		Y = ay
		Z = dD
		aa = e
		goto d
	}
	T = Fn10134(m, a2, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	if T == 0 {
		X = bC
		Y = ay
		Z = dD
		aa = e
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hY {
		goto bd
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hZ
	if hZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h0 <= cm {
		goto be
	}
	if cm <= h0>>1 {
		goto be
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h1 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = h1 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cm + 1
	mp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(mp+cm<<2))) = T
ds:
	h2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h2 {
		goto bf
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h3
	if h3 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	g = ay
	h = e
	y = ah
	goto e
be:
	mq = m.Env.PyList_Append(m, c, T)
	a = m.M
	if mq == -1 {
		X = bC
		Y = ay
		Z = dD
		aa = e
		goto d
	}
	goto ds
dl:
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	dH = mx
dt:
	aB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if aB == 0 {
		goto du
	}
	my = m.G5
	if aB != my {
		goto dv
	}
du:
	im = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if im != 0 {
		dH = im
		goto dt
	}
	dI = 0
	aC = dI
	J = dI
	K = dI
dw:
	mA = m.Env.PyObject_Size(m, d)
	a = m.M
	if mA != -1 {
		goto dx
	}
	am = 0
	Fn9935(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = am
	mB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9935(m, mB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	Fn9935(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	mC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn9935(m, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	mD = m.G15
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = Fn10122(m, bE, mE)
	a = m.M
	if mF != 0 {
		goto dy
	}
	jN = 1187
	jO = am
	goto aG
dn:
	a3 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h5 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = h5 + 1
dz:
	h6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h6 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = h6 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	dE = 5
	dF = b + 96
	h7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < h7 {
		al = a3
		az = a4
		cn = dF
		co = dE
		goto ab
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = h8
	if h8 != 0 {
		al = a3
		az = a4
		cn = dF
		co = dE
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	al = a3
	az = a4
	cn = dF
	co = dE
	goto ab
do:
	id = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < id {
		goto bg
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ie
	if ie != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bg:
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[82])))
	a5 = m.Env.PyNumber_Add(m, e, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	dG = 1183
	if a5 == 0 {
		X = bD
		Y = aA
		Z = dG
		aa = e
		goto d
	}
	U = Fn10134(m, a5, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	if U == 0 {
		X = bD
		Y = aA
		Z = dG
		aa = e
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ig {
		goto bh
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ih
	if ih != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ii <= cp {
		goto bi
	}
	if cp <= ii>>1 {
		goto bi
	}
	ij = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ij {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ij + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp + 1
	mv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(mv+cp<<2))) = U
dC:
	ik = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ik {
		goto bj
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = il
	if il != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	g = aA
	h = e
	y = ah
	goto e
bi:
	mw = m.Env.PyList_Append(m, c, U)
	a = m.M
	if mw == -1 {
		X = bD
		Y = aA
		Z = dG
		aa = e
		goto d
	}
	goto dC
dv:
	in = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < in {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = in + 1
dD:
	dJ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	io = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < io {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = io + 1
dE:
	mz = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	aC = aB
	J = dJ
	K = mz
	goto dw
ad:
	aE = dQ
	L = f
dF:
	an = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cs != 0 {
		goto dG
	}
	mT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	mU = m.G31
	iO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if mT != mU {
		goto dH
	}
	if iO <= aE {
		goto n
	}
	mV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(mV+aE<<2)))
	iP = *(*int32)(unsafe.Add(a, uint32(dR)))
	if iP < 1073741824 {
		iR = iP
		dT = dR
		goto bk
	}
	ct = dR
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	i3 = aE + 1
	x = ct
dI:
	if L == 0 {
		goto ae
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i4 {
		goto ae
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i5
	if i5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+87)))
	if mZ&8 == i6 {
		goto dJ
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < i8 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = i8 + 1
dK:
	m0 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m1 = m.G23
	if m0 == m1 {
		goto dL
	}
	ao = 0
	aF = l5
	cu = dj
	cv = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	bH = Fn9963(m, aF, cu, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	if ao == 0 {
		goto ag
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jd {
		goto ag
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = je
	if je != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	jf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jf {
		goto bm
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jg
	if jg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bm:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jh
	if bH != 0 {
		goto dM
	}
	d2 = jh
	d3 = 1196
	goto M
dy:
	iw = m.G1
	Fn9973(m, iw+59846, 1187, iw+2323)
	a = m.M
	Fn10114(m, bE, b+156, b+144, b+140)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ix {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ix + 1
dN:
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mK = m.G14
	if mJ != mK {
		goto dO
	}
	iy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iy {
		a6 = d
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iy + 1
	a6 = d
bn:
	mL = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mM = m.G23
	if mL == mM {
		goto dP
	}
	aD = l5
	bG = 0
	cq = -2147483644
	cr = cb
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a8 = Fn9963(m, aD, cr, cq)
	a = m.M
	Fn9935(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	iE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iE {
		goto bo
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iF
	if iF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bo:
	iG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iG {
		goto bp
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iH
	if iH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bp:
	dN = 0
	if a8 != 0 {
		goto dQ
	}
	jN = 1190
	jO = dN
	goto aG
dx:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mG = m.G31
	if ip == mG {
		goto dR
	}
	mH = m.G32
	if ip != mH {
		goto dS
	}
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	iq = 0
	ir = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ir {
		dQ = iq
		cs = iq
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ir + 1
	is = 0
	dQ = is
	cs = is
	goto ad
dS:
	dK = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dK
	it = 0
	iu = 1194
	if dK == 0 {
		z = it
		A = iu
		B = 0
		C = f
		D = d
		goto b
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(mI)+112))
	if iv != 0 {
		dQ = -1
		cs = iv
		goto ad
	}
	z = it
	A = iu
	B = 0
	C = f
	D = d
	goto b
dO:
	iz = m.Env.PyObject_Str(m, d)
	a = m.M
	if iz != 0 {
		a6 = iz
		goto bn
	}
	z = l5
	A = 1190
	B = am
	C = f
	D = d
	goto b
dP:
	a7 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	bF = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iA {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = iA + 1
dT:
	iB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iB {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iB + 1
dU:
	dL = 5
	dM = b + 96
	iC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < iC {
		aD = bF
		bG = a7
		cq = dL
		cr = dM
		goto ah
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = iD
	if iD != 0 {
		aD = bF
		bG = a7
		cq = dL
		cr = dM
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	aD = bF
	bG = a7
	cq = dL
	cr = dM
	goto ah
dQ:
	iI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iI {
		goto bq
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iJ
	if iJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bq:
	dO = 1191
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[82])))
	a9 = m.Env.PyNumber_Add(m, e, mO)
	a = m.M
	if a9 == 0 {
		z = 0
		A = dO
		B = dN
		C = f
		D = a8
		goto b
	}
	ba = Fn10134(m, a9, a8)
	a = m.M
	if ba == 0 {
		z = 0
		A = dO
		B = a9
		C = f
		D = a8
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iK {
		goto br
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iL
	if iL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
br:
	mP = Fn10188(m, c, ba)
	a = m.M
	if mP == -1 {
		z = ba
		A = dO
		B = dN
		C = f
		D = a8
		goto b
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iM {
		goto bs
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iN
	if iN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bs:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn9935(m, mQ)
	a = m.M
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dP
	mR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn9935(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dP
	mS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9935(m, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dP
	Fn10123(m, bE, J, aC, K)
	a = m.M
	g = a8
	h = e
	y = ah
	goto e
n:
	iU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iU {
		goto bt
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iV
	if iV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bt:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iW
	if J == iW {
		goto ai
	}
	iX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iX {
		goto ai
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iY
	if iY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	if aC == 0 {
		goto aj
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iZ {
		goto aj
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = i0
	if i0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aj:
	if K == 0 {
		g = d
		f = L
		h = e
		y = ah
		goto e
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < i1 {
		g = d
		f = L
		h = e
		y = ah
		goto e
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = i2
	if i2 != 0 {
		g = d
		f = L
		h = e
		y = ah
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	g = d
	f = L
	h = e
	y = ah
	goto e
dG:
	dU = m.T0[cs].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dU
	if dU != 0 {
		i3 = aE
		x = dU
		goto dI
	}
	iS = m.Env.PyErr_Occurred(m)
	a = m.M
	if iS == 0 {
		goto n
	}
	mW = m.G27
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = Fn9995(m, iS, mX)
	a = m.M
	if mY != 0 {
		goto dV
	}
	iT = 0
	z = iT
	A = 1194
	B = iT
	C = L
	D = d
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(dT))) = iR + 1
	ct = dT
	goto bl
dH:
	if iO <= aE {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(an+aE<<2+16)))
	iQ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < iQ {
		ct = dS
		goto bl
	}
	iR = iQ
	dT = dS
	goto bk
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
k:
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[82])))
	bg = m.Env.PyNumber_Add(m, e, m9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	dZ = 0
	d0 = 1199
	if bg != 0 {
		goto dW
	}
	z = dZ
	A = d0
	B = 0
	C = V
	D = d
	goto b
bu:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	V = jB
	goto k
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	jk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jk {
		jl = i7
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = jk + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jl = m2
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	m3 = m.G14
	if jl != m3 {
		goto dY
	}
	jm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jm {
		bd = x
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jm + 1
	bd = x
bv:
	m4 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m5 = m.G23
	if m4 == m5 {
		goto dZ
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ap = m7
	aG = m6
	cw = cb
	cx = -2147483644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	bI = Fn9963(m, aG, cw, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bI
	if ap == 0 {
		goto al
	}
	js = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < js {
		goto al
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jt
	if jt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ju {
		goto bw
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jv
	if jv != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bw:
	jw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jw {
		goto bx
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jx
	if jx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bx:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jy
	if bI != 0 {
		goto d0
	}
	d2 = jy
	d3 = 1198
	goto M
dL:
	bb = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < i9 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = i9 + 1
d1:
	ja = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ja {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ja + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bc
	dV = 3
	dW = b + 96
	jb = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jb {
		ao = bb
		aF = bc
		cu = dW
		cv = dV
		goto af
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = jc
	if jc != 0 {
		ao = bb
		aF = bc
		cu = dW
		cv = dV
		goto af
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ao = bb
	aF = bc
	cu = dW
	cv = dV
	goto af
dM:
	ji = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ji {
		V = bH
		goto k
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jj
	if jj == 0 {
		jB = bH
		goto bu
	}
	V = bH
	goto k
dY:
	jn = m.Env.PyObject_Str(m, x)
	a = m.M
	if jn != 0 {
		bd = jn
		goto bv
	}
	d2 = 0
	d3 = 1198
	goto M
dZ:
	be = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jo {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = jo + 1
d3:
	jp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jp {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = jp + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	dX = 5
	dY = b + 96
	jq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jq {
		ap = be
		aG = bf
		cw = dY
		cx = dX
		goto ak
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = jr
	if jr != 0 {
		ap = be
		aG = bf
		cw = dY
		cx = dX
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ap = be
	aG = bf
	cw = dY
	cx = dX
	goto ak
d0:
	jz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jz {
		V = bI
		goto k
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jA
	if jA != 0 {
		V = bI
		goto k
	}
	jB = bI
	goto bu
dW:
	W = Fn10134(m, bg, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = W
	if W == 0 {
		z = dZ
		A = d0
		B = 0
		C = V
		D = d
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jC {
		goto by
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jD
	if jD != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jE <= cy {
		goto bz
	}
	if cy <= jE>>1 {
		goto bz
	}
	jF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jF {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = jF + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cy + 1
	na = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(na+cy<<2))) = W
d6:
	jG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jG {
		goto bA
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jH
	if jH != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	aE = i3
	L = V
	goto dF
bz:
	nb = m.Env.PyList_Append(m, c, W)
	a = m.M
	if nb != -1 {
		goto d6
	}
	z = dZ
	A = d0
	B = 0
	C = V
	D = d
	goto b
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cG = F
	kh = d1
	bM = bh
	bN = bi
	bO = bj
	bP = c
	goto bG
L:
	i = z
	j = D
	k = A
	l = B
	n = C
	o = e
	p = c
	goto a
}
func Fn10512(m *base.Module) int32 {
	a := m.M
	var B, iG, b, e, ch, dz, iH, ci, iI, aQ, dA, dB, iJ, iK, iL, cj int32
	var aR, ck, ah, iM, iN, iO, dC, dD, dE, iP, cl, iQ, aS, dF, dG, iR int32
	var iS, iT, cm, aT, cn, iU, iV, iW, dH, dI, dJ, iX, co, iY, aU, dK int32
	var dL, iZ, i0, i1, cp, aV, cq, i2, i3, i4, dM, dN, dO, i5, cr, i6 int32
	var aW, dP, dQ, i7, i8, i9, cs, aX, ct, ja, jb, jc, dR, dS, dT, jd int32
	var cu, je, aY, dU, dV, jf, jg, jh, cv, aZ, cw, ji, jj, jk, dW, dX int32
	var dY, jl, cx, jm, a0, dZ, d0, jn, jo, jp, cy, a1, cz, jq, jr, js int32
	var d1, d2, d3, jt, cA, ju, a2, d4, d5, jv, jw, jx, cB, ai, aj, J int32
	var a3, d6, jy, jz, jA, d7, d8, d9, jB, cC, ea, jC, jD, j, g, eb int32
	var ec, ed, ee, ef, y, z, K, eg, jE, cD, jF, a4, eh, ei, jG, jH int32
	var jI, cE, a5, cF, bG, jJ, jK, jL, ej, ek, el, jM, cG, jN, a6, em int32
	var en, jO, jP, jQ, cH, eo, ep, ak, a7, cI, jR, jS, jT, eq, er, jU int32
	var jV, aE, cJ, jW, jX, jY, es, et, jZ, j0, aF, eu, j1, j2, j3, ev int32
	var ew, aG, j4, j5, h, ex, j6, ey, j7, ez, j8, j9, al, eA, ka, Z int32
	var eB, kb, kc, c, eC, eD, eE, eF, kd, eG, ke, eH, kf, kg, C, L int32
	var cK, a8, aH, eI, kh, ki, kj, eJ, eK, cL, eL, kk, kl, km, cM, eM int32
	var kn, ko, kp, kq, kr, a9, eN, eO, eP, eQ, eR, eS, ks, eT, kt, eU int32
	var ku, kv, am, eV, bH, aa, kw, kx, ab, eW, ky, kz, kA, eX, aI, eY int32
	var eZ, e0, kB, kC, kD, e1, e2, bI, e3, kE, kF, kG, kH, kI, ba, e4 int32
	var e5, e6, e7, e8, e9, kJ, fa, kK, fb, kL, kM, an, fc, cN, ao, cO int32
	var fd, kN, kO, kP, kQ, kR, bb, fe, ff, fg, fh, fi, fj, kS, fk, kT int32
	var fl, kU, kV, ap, aq, cP, G, fm, fn, kW, kX, kY, fo, kZ, k0, k1 int32
	var k2, fp, fq, k3, k4, k5, cQ, fr, k6, k7, k8, k9, la, bc, fs, ft int32
	var fu, fv, fw, fx, fy, bJ, lb, lc, d, ld, fz, le, fA, lf, lg, ar int32
	var f, fB, fC, fD, lh, fE, li, fF, lj, lk, i, cR, fG, ll, fH, lm int32
	var fI, ln, lo, k, lp, fJ, lq, fK, lr, ls, as, fL, fM, fN, fO, fP int32
	var lt, lu, lv, lw, fQ, fR, fS, lx, fT, ly, fU, lz, lA, aJ, cS, cT int32
	var cU, lB, aK, fV, fW, H, fX, lC, cV, fY, fZ, f0, f1, f2, f3, cW int32
	var bK, cX, f4, lD, lE, bd, be, f5, f6, cY, cZ, f7, f8, bL, at, bf int32
	var bM, bg, f9, ga, gb, lF, lG, bN, gc, gd, ge, gf, gg, gh, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, bO, gi, lH, lI, lJ int32
	var gj, gk, gl, lK, lL, lM, lN, gm, gn, gp, gq, lO, gr, lP, gs, lQ int32
	var lR, A, gt, gu, dd, lS, gv, gw, lT, lU, lV, lW, lX, lY, lZ, l0 int32
	var l1, l2, l3, bP, l4, de, bQ, gx, I, gy, l5, l6, l7, gz, aL, gA int32
	var gB, l8, l9, df, bh, gC, gD, gE, gF, dg, gG, bi, gH, gI, bj, ma int32
	var mb, ac, mc, md, bR, bS, gJ, gK, gL, gM, gN, bk, dh, gO, gP, gQ int32
	var gR, gS, gT, bT, me, mf, mg, au, mh, mi, mj, gU, x, gV, gW, di int32
	var mk, gX, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv, bU, bV, D int32
	var mw, gY, mx, gZ, my, mz, av, g0, mA, bW, mB, mC, mD, g1, ad, g2 int32
	var g3, mE, mF, g4, mG, mH, dj, g5, g6, g7, g8, bl, g9, ha, hb, hc int32
	var mI, mJ, hd, bX, he, hf, bY, hg, hh, hi, hj, mK, mL, mM, mN, mO int32
	var aw, hk, mP, hl, mQ, hm, mR, mS, ax, bm, bn, dk, mT, aM, hn, ho int32
	var hp, ae, mU, dl, hq, hr, hs, ht, hu, hv, dm, bZ, dn, hw, mV, mW int32
	var bo, bp, hx, hy, do, dp, hz, hA, b0, ay, bq, b1, br, hB, hC, hD int32
	var mX, mY, b2, hE, hF, hG, hH, hI, hJ, dq, dr, hK, mZ, m0, m1, hL int32
	var hM, hN, hO, hP, hQ, hR, aN, aO, hS, bs, bt, bu, bv, b3, az, hT int32
	var hU, m2, m3, m4, m5, m6, m7, aP, hV, m8, m9, na, hW, hX, hY, hZ int32
	var b4, b5, b6, E, F, aA, aB, aC, b7, af, ag, aD, N, O, P, Q int32
	var R, S, T, U, V, W, X, Y, h0, h1, b8, b9, ca, cb, cc, cd int32
	var ds, dt, du, dv, dw, dx, dy, h2, h3, h4, h5, h6, h7, h8, h9, ia int32
	var ib, ic, l, n, o, p, q, r, s, t, u, v, w, ce, id, ie int32
	var cf, ig, ih, cg, ii, ij, ik, bw, bx, il, by, bz, bA, bB, bC, bD int32
	var bE, bF, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz int32
	var iA, iB, iC, iD, iE, iF int32
	B = 0
	iG = m.G0
	b = iG - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto bb
	}
	ch = 0
	eb = B
	ec = ch
	ed = 938
	ee = ch
	ef = ch
bc:
	b8 = eb
	b9 = ec
	ca = ed
	cb = ee
	cc = ef
	cd = 0
l:
	ds = b8
	dt = b9
	du = ca
	dv = cb
	dw = cc
	dx = cd
	dy = 0
D:
	h2 = 0
	h3 = ds
	h4 = dt
	h5 = du
	h6 = dv
	h7 = dw
	h8 = dx
	h9 = h2
	ia = h2
	ib = dy
bd:
	ic = 0
	l = h3
	n = h4
	o = h5
	p = h6
	q = h7
	r = ic
	s = h8
	t = ic
	u = h9
	v = ia
	w = ib
a:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ce == 0 {
		goto m
	}
	id = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < id {
		goto m
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ie
	if ie != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
m:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cf == 0 {
		goto n
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ig {
		goto n
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = ih
	if ih != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
n:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cg == 0 {
		goto o
	}
	ii = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ii {
		goto o
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ij
	if ij != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
o:
	ik = m.G1
	Fn10278(m, ik+39221, o, ik+2424)
	a = m.M
	bw = l
	bx = n
	il = 0
	by = p
	bz = q
	bA = r
	bB = s
	bC = t
	bD = u
	bE = v
	bF = w
be:
	if bx == 0 {
		goto p
	}
	im = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < im {
		goto p
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = in
	if in != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
p:
	if bw == 0 {
		goto q
	}
	io = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < io {
		goto q
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ip
	if ip != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
q:
	if by == 0 {
		goto r
	}
	iq = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iq {
		goto r
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ir
	if ir != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
r:
	if bz == 0 {
		goto s
	}
	is = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < is {
		goto s
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = it
	if it != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
s:
	if bB == 0 {
		goto t
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iu {
		goto t
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iv
	if iv != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
t:
	if bF == 0 {
		goto u
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iw {
		goto u
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ix
	if ix != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
u:
	if bE == 0 {
		goto v
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < iy {
		goto v
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = iz
	if iz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
v:
	if bD == 0 {
		goto w
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < iA {
		goto w
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = iB
	if iB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	if bC == 0 {
		goto x
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iC {
		goto x
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iD
	if iD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	if bA == 0 {
		goto y
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iE {
		goto y
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = iF
	if iF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
y:
	m.G0 = b + 80
	return il
e:
	h0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if h0 <= 1073741823 {
		goto bf
	}
	l = N
	n = O
	o = P
	p = Q
	q = R
	r = S
	s = Y
	t = U
	u = V
	v = W
	w = X
	goto a
d:
	aD = 0
	N = j
	O = e
	P = af
	Q = aD
	R = aD
	S = ag
	T = g
	U = aD
	V = aD
	W = aD
	X = aD
	Y = aD
	goto e
f:
	b7 = 0
	N = j
	O = e
	P = aA
	Q = g
	R = h
	S = aB
	T = aC
	U = b7
	V = b7
	W = b7
	X = b7
	Y = c
	goto e
c:
	ds = j
	dt = e
	du = E
	dv = g
	dw = h
	dx = c
	dy = F
	goto D
k:
	b6 = 0
	l = j
	n = e
	o = 964
	p = g
	q = h
	r = b6
	s = c
	t = b6
	u = b6
	v = b6
	w = b5
	goto a
E:
	b4 = 0
	l = j
	n = e
	o = 969
	p = g
	q = h
	r = b4
	s = c
	t = b4
	u = b4
	v = b4
	w = hZ
	goto a
F:
	h3 = j
	h4 = e
	h5 = hX
	h6 = g
	h7 = h
	h8 = c
	h9 = bJ
	ia = 0
	ib = hY
	goto bd
G:
	hX = 975
	hY = d
	goto F
H:
	l = j
	n = e
	o = 980
	p = g
	q = h
	r = hW
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
I:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	na = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10280(m, bj, m8, m9, na)
	a = m.M
	l = j
	n = e
	o = hV
	p = g
	q = h
	r = au
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
i:
	b3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	Fn10253(m, az)
	a = m.M
	Fn10253(m, bt)
	a = m.M
	Fn10253(m, bs)
	a = m.M
	Fn10253(m, bu)
	a = m.M
	Fn10253(m, bv)
	a = m.M
	Fn10514(m, b3, b+28, b+24, b+20)
	a = m.M
	Fn10279(m, b3, b+40, b+36, b+32)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hT {
		goto J
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hU
	if hU != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn10280(m, b3, m2, m3, m4)
	a = m.M
	m5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn10306(m, b3, m5, m6, m7)
	a = m.M
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	hV = 992
	goto I
K:
	bs = D
	bt = c
	bu = av
	bv = g0
	goto i
L:
	bw = j
	bx = e
	il = hS
	by = g
	bz = h
	bA = hN
	bB = c
	bC = k
	bD = hO
	bE = f
	bF = d
	goto be
h:
	l = j
	n = e
	o = aN
	p = g
	q = h
	r = aO
	s = c
	t = k
	u = aw
	v = f
	w = d
	goto a
M:
	hP = m.G5
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < hQ {
		hS = hP
		goto L
	}
	hR = m.G5
	*(*int32)(unsafe.Add(a, uint32(hR))) = hQ + 1
	hS = hR
	goto L
N:
	if gl == 0 {
		goto bg
	}
	lK = m.G9
	if k == lK {
		goto O
	}
	lL = m.G10
	if k == lL {
		goto O
	}
	lM = m.G5
	if k != lM {
		goto bh
	}
O:
	lN = m.G9
	gp = base.B2i32(k == lN)
bi:
	if gp != 0 {
		goto P
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	gq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gq {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gq + 1
bj:
	lO = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[83])))
	lP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if gs == 0 {
		goto bk
	}
	lQ = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, d, gr)
	a = m.M
	A = lQ
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	gt = 983
	gu = 0
	if A != 0 {
		goto bm
	}
	l = j
	n = e
	o = gt
	p = g
	q = h
	r = gu
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
Q:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == bO {
		goto bn
	}
	lH = m.G27
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = Fn10305(m, gi, lI)
	a = m.M
	if lJ == 0 {
		N = j
		O = e
		P = fX
		Q = g
		R = h
		S = dc
		T = H
		U = k
		V = i
		W = f
		X = d
		Y = c
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bn:
	gj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gj {
		goto R
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gk
	if gk != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
R:
	hN = dc
	hO = i
	goto M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	N = c0
	O = c1
	P = c2
	Q = c3
	R = c4
	S = c5
	T = c6
	U = c7
	V = c8
	W = c9
	X = da
	Y = db
	goto e
bo:
	eg = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[84])))
	cD = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[85])))
	jF = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, jE, cD, jF)
	a = m.M
	if a4 == 0 {
		goto bp
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eh {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = eh + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = a4
br:
	cF = 0
	bG = 948
	jJ = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[86])))
	jL = m.Env.PyDict_SetItem(m, g, jK, a5)
	a = m.M
	if jL < cF {
		af = bG
		ag = cF
		goto d
	}
	ej = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ej {
		goto S
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ek
	if ek != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
S:
	el = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[84])))
	cG = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[87])))
	jN = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, jM, cG, jN)
	a = m.M
	if a6 == 0 {
		goto bs
	}
	em = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < em {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = em + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	a7 = a6
bu:
	cI = 0
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[88])))
	jT = m.Env.PyDict_SetItem(m, g, jS, a7)
	a = m.M
	if jT < cI {
		af = bG
		ag = cI
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eq {
		goto T
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = er
	if er != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
T:
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[89])))
	aE = Fn10266(m, jV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aE
	if aE != 0 {
		goto bv
	}
	af = 950
	ag = cI
	goto d
b:
	K = 0
	N = K
	O = K
	P = y
	Q = K
	R = K
	S = z
	T = e
	U = K
	V = K
	W = K
	X = K
	Y = K
	goto e
bb:
	dz = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[84])))
	ci = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[90])))
	iI = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	aQ = m.Env.X_PyDict_GetItem_KnownHash(m, iH, ci, iI)
	a = m.M
	if aQ == 0 {
		goto bw
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dA {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dA + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	aR = aQ
by:
	ck = 0
	ah = 938
	iM = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[90])))
	iO = m.Env.PyDict_SetItem(m, e, iN, aR)
	a = m.M
	if iO < ck {
		y = ah
		z = ck
		goto b
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dC {
		goto U
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dD
	if dD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
U:
	dE = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[84])))
	cl = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[91])))
	iQ = *(*int32)(unsafe.Add(a, uint32(cl)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, iP, cl, iQ)
	a = m.M
	if aS == 0 {
		goto bz
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dF {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = dF + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aS
	aT = aS
bB:
	cn = 0
	iU = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[91])))
	iW = m.Env.PyDict_SetItem(m, e, iV, aT)
	a = m.M
	if iW < cn {
		y = ah
		z = cn
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dH {
		goto V
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dI
	if dI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
V:
	dJ = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[84])))
	co = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[92])))
	iY = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, iX, co, iY)
	a = m.M
	if aU == 0 {
		goto bC
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dK {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dK + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aU
	aV = aU
bE:
	cq = 0
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[92])))
	i4 = m.Env.PyDict_SetItem(m, e, i3, aV)
	a = m.M
	if i4 < cq {
		y = ah
		z = cq
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < dM {
		goto W
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = dN
	if dN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
W:
	dO = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[84])))
	cr = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[93])))
	i6 = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, i5, cr, i6)
	a = m.M
	if aW == 0 {
		goto bF
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dP {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dP + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aW
	aX = aW
bH:
	ct = 0
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[93])))
	jc = m.Env.PyDict_SetItem(m, e, jb, aX)
	a = m.M
	if jc < ct {
		y = ah
		z = ct
		goto b
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < dR {
		goto X
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = dS
	if dS != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
X:
	dT = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[84])))
	cu = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[94])))
	je = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, jd, cu, je)
	a = m.M
	if aY == 0 {
		goto bI
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dU + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aY
	aZ = aY
bK:
	cw = 0
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[94])))
	jk = m.Env.PyDict_SetItem(m, e, jj, aZ)
	a = m.M
	if jk < cw {
		y = ah
		z = cw
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < dW {
		goto Y
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = dX
	if dX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Y:
	dY = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[84])))
	cx = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[95])))
	jm = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, jl, cx, jm)
	a = m.M
	if a0 == 0 {
		goto bL
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dZ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dZ + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	a1 = a0
bN:
	cz = 0
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[95])))
	js = m.Env.PyDict_SetItem(m, e, jr, a1)
	a = m.M
	if js < cz {
		y = ah
		z = cz
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < d1 {
		goto Z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = d2
	if d2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Z:
	d3 = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[84])))
	cA = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[96])))
	ju = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, jt, cA, ju)
	a = m.M
	if a2 == 0 {
		goto bO
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < d4 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = d4 + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a2
	a3 = a2
bQ:
	d6 = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[96])))
	jA = m.Env.PyDict_SetItem(m, e, jz, a3)
	a = m.M
	if jA < d6 {
		y = ah
		z = d6
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d7 {
		goto aa
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = d8
	if d8 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aa:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d9
	jB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[97])))
	ea = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ea {
		j = cC
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ea + 1
	jC = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[97])))
	j = jD
bR:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto bo
	}
	eb = j
	ec = e
	ed = 948
	ee = 0
	ef = d9
	goto bc
g:
	J = 0
	c0 = J
	c1 = J
	c2 = ai
	c3 = J
	c4 = J
	c5 = aj
	c6 = e
	c7 = J
	c8 = J
	c9 = J
	da = J
	db = J
	goto z
bw:
	dB = m.Env.PyErr_Occurred(m)
	a = m.M
	if dB == 0 {
		goto ab
	}
	iJ = m.G18
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iL = m.Env.PyErr_GivenExceptionMatches(m, dB, iK)
	a = m.M
	if iL != 0 {
		goto bS
	}
	ai = 938
	aj = 0
	goto g
ab:
	cj = Fn10284(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cj
	if cj != 0 {
		aR = cj
		goto by
	}
	y = 938
	z = 0
	goto b
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ab
bz:
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		goto ac
	}
	iR = m.G18
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	iT = m.Env.PyErr_GivenExceptionMatches(m, dG, iS)
	a = m.M
	if iT != 0 {
		goto bT
	}
	ai = 939
	aj = 0
	goto g
ac:
	cm = Fn10284(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm
	if cm != 0 {
		aT = cm
		goto bB
	}
	y = 939
	z = ck
	goto b
bT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ac
bC:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto ad
	}
	iZ = m.G18
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = m.Env.PyErr_GivenExceptionMatches(m, dL, i0)
	a = m.M
	if i1 != 0 {
		goto bU
	}
	ai = 940
	aj = 0
	goto g
ad:
	cp = Fn10284(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cp
	if cp != 0 {
		aV = cp
		goto bE
	}
	y = 940
	z = cn
	goto b
bU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ad
bF:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto ae
	}
	i7 = m.G18
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, dQ, i8)
	a = m.M
	if i9 != 0 {
		goto bV
	}
	ai = 941
	aj = 0
	goto g
ae:
	cs = Fn10284(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cs
	if cs != 0 {
		aX = cs
		goto bH
	}
	y = 941
	z = cq
	goto b
bV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ae
bI:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto af
	}
	jf = m.G18
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_GivenExceptionMatches(m, dV, jg)
	a = m.M
	if jh != 0 {
		goto bW
	}
	ai = 942
	aj = 0
	goto g
af:
	cv = Fn10284(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cv
	if cv != 0 {
		aZ = cv
		goto bK
	}
	y = 942
	z = ct
	goto b
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto af
bL:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto ag
	}
	jn = m.G18
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_GivenExceptionMatches(m, d0, jo)
	a = m.M
	if jp != 0 {
		goto bX
	}
	ai = 943
	aj = 0
	goto g
ag:
	cy = Fn10284(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cy
	if cy != 0 {
		a1 = cy
		goto bN
	}
	y = 943
	z = cw
	goto b
bX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ag
bO:
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 == 0 {
		goto ah
	}
	jv = m.G18
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	jx = m.Env.PyErr_GivenExceptionMatches(m, d5, jw)
	a = m.M
	if jx != 0 {
		goto bY
	}
	ai = 944
	aj = 0
	goto g
ah:
	cB = Fn10284(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	if cB != 0 {
		a3 = cB
		goto bQ
	}
	y = 944
	z = cz
	goto b
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
ai:
	ak = 0
	c0 = j
	c1 = e
	c2 = eo
	c3 = ak
	c4 = ak
	c5 = ep
	c6 = g
	c7 = ak
	c8 = ak
	c9 = ak
	da = ak
	db = ak
	goto z
bp:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto aj
	}
	jG = m.G18
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = m.Env.PyErr_GivenExceptionMatches(m, ei, jH)
	a = m.M
	if jI != 0 {
		goto bZ
	}
	eo = 948
	ep = 0
	goto ai
aj:
	cE = Fn10284(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cE
	if cE != 0 {
		a5 = cE
		goto br
	}
	af = 948
	ag = 0
	goto d
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
bs:
	en = m.Env.PyErr_Occurred(m)
	a = m.M
	if en == 0 {
		goto ak
	}
	jO = m.G18
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, en, jP)
	a = m.M
	if jQ != 0 {
		goto b0
	}
	eo = 949
	ep = 0
	goto ai
ak:
	cH = Fn10284(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cH
	if cH != 0 {
		a7 = cH
		goto bu
	}
	af = 949
	ag = cF
	goto d
b0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
bv:
	cJ = 0
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[98])))
	jY = m.Env.PyDict_SetItem(m, g, jX, aE)
	a = m.M
	if jY < cJ {
		af = bG
		ag = cJ
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < es {
		goto al
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = et
	if et != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
al:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[99])))
	aF = Fn10266(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if aF == 0 {
		af = 951
		ag = cJ
		goto d
	}
	eu = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[100])))
	j3 = m.Env.PyDict_SetItem(m, g, j2, aF)
	a = m.M
	if j3 < eu {
		af = bG
		ag = eu
		goto d
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ev {
		goto am
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ew
	if ew != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
am:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[101])))
	h = Fn10264(m, j5, aG, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	if h == 0 {
		b8 = j
		b9 = e
		ca = 954
		cb = g
		cc = 0
		cd = aG
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	ex = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ex {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ex + 1
b1:
	j6 = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[102])))
	j7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(j7)+72))
	if ez == 0 {
		goto b2
	}
	j8 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, h, ey)
	a = m.M
	al = j8
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	if al != 0 {
		goto b4
	}
	b8 = j
	b9 = e
	ca = 956
	cb = g
	cc = h
	cd = aG
	goto l
b2:
	j9 = m.Env.PyObject_GetAttr(m, h, ey)
	a = m.M
	al = j9
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h
	eA = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ka
	Z = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	if Z == 0 {
		goto b5
	}
	eB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eB {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = eB + 1
b6:
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[105])))
	c = m.Env.PyObject_VectorcallMethod(m, kc, b+52, int32(-2147483647), Z)
	a = m.M
	Fn10253(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eC {
		goto an
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eD
	if eD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eE {
		goto ao
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eF
	if eF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if c != 0 {
		goto b7
	}
b5:
	b8 = j
	b9 = e
	ca = 955
	cb = g
	cc = h
	cd = aG
	goto l
b7:
	kd = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[106])))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if eH == 0 {
		goto b8
	}
	kf = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, c, eG)
	a = m.M
	C = kf
b9:
	if C != 0 {
		goto ca
	}
	ds = j
	dt = e
	du = 959
	dv = g
	dw = h
	dx = c
	dy = 0
	goto D
b8:
	kg = m.Env.PyObject_GetAttr(m, c, eG)
	a = m.M
	C = kg
	goto b9
ca:
	L = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	cK = 0
	a8 = 960
	if L == cK {
		aA = a8
		aB = cK
		aC = C
		goto f
	}
	aH = Fn10513(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH
	if aH == 0 {
		aA = a8
		aB = cK
		aC = C
		goto f
	}
	eI = 0
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[107])))
	kj = m.Env.PyDict_SetItem(m, L, ki, aH)
	a = m.M
	if kj < eI {
		aA = a8
		aB = eI
		aC = C
		goto f
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eJ {
		goto ap
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eK
	if eK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ap:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cL
	eL = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[108])))
	kl = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[92])))
	km = m.Env.PyDict_SetItem(m, L, kk, kl)
	a = m.M
	if km < cL {
		aA = a8
		aB = cL
		aC = C
		goto f
	}
	cM = 0
	eM = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[109])))
	ko = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[110])))
	kp = m.Env.PyDict_SetItem(m, L, kn, ko)
	a = m.M
	if kp < cM {
		aA = a8
		aB = cM
		aC = C
		goto f
	}
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[111])))
	a9 = Fn10316(m, C, kr, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9
	if a9 == 0 {
		aA = 959
		aB = cM
		aC = C
		goto f
	}
	eN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eN {
		goto aq
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eO
	if eO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aq:
	eP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eP {
		goto ar
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eQ
	if eQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eR {
		goto as
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eS
	if eS != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
as:
	ks = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[106])))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(kt)+72))
	if eU == 0 {
		goto cb
	}
	ku = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, c, eT)
	a = m.M
	am = ku
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	eV = 963
	bH = 0
	if am == bH {
		E = eV
		F = bH
		goto c
	}
	aa = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	if aa == 0 {
		b5 = bH
		goto k
	}
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[112])))
	ab = m.Env.PyUnicode_Join(m, kx, g)
	a = m.M
	if ab == 0 {
		b5 = bH
		goto k
	}
	eW = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = kz
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	kA = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	aI = Fn10450(m, b+52, 3, kA+11, eX<<25>>31+int32(uint32(eX)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	if aI != 0 {
		goto cd
	}
	aA = 964
	aB = 0
	aC = ab
	goto f
cb:
	kv = m.Env.PyObject_GetAttr(m, c, eT)
	a = m.M
	am = kv
	goto cc
cd:
	eY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eY {
		goto at
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eZ
	if eZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
at:
	e0 = 0
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[115])))
	kD = m.Env.PyDict_SetItem(m, aa, kC, aI)
	a = m.M
	if kD < e0 {
		b5 = e0
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e1 {
		goto au
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e2
	if e2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
au:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	e3 = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[109])))
	kF = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[116])))
	kG = m.Env.PyDict_SetItem(m, aa, kE, kF)
	a = m.M
	if kG < bI {
		b5 = bI
		goto k
	}
	kH = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[117])))
	ba = Fn10316(m, am, kI, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	if ba == 0 {
		E = eV
		F = bI
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e4 {
		goto av
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = e5
	if e5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e6 {
		goto aw
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e7
	if e7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e8 {
		goto ax
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e9
	if e9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ax:
	kJ = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[106])))
	kK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fb == 0 {
		goto ce
	}
	kL = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, c, fa)
	a = m.M
	an = kL
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = an
	fc = 968
	cN = 0
	if an == cN {
		E = fc
		F = cN
		goto c
	}
	ao = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	if ao == 0 {
		hZ = cN
		goto E
	}
	cO = 0
	fd = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[109])))
	kO = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[118])))
	kP = m.Env.PyDict_SetItem(m, ao, kN, kO)
	a = m.M
	if kP < cO {
		hZ = cO
		goto E
	}
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[119])))
	bb = Fn10316(m, an, kR, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	if bb == 0 {
		E = fc
		F = cO
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fe {
		goto ay
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ff
	if ff != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	fg = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fg {
		goto az
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fh
	if fh != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fi {
		goto aA
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fj
	if fj != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aA:
	kS = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[106])))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if fl == 0 {
		goto cg
	}
	kU = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, c, fk)
	a = m.M
	ap = kU
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = 971
	cP = 0
	if ap == cP {
		E = aq
		F = cP
		goto c
	}
	G = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	if G == 0 {
		E = aq
		F = cP
		goto c
	}
	fm = 0
	fn = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[115])))
	kX = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[120])))
	kY = m.Env.PyDict_SetItem(m, G, kW, kX)
	a = m.M
	if kY < fm {
		E = aq
		F = fm
		goto c
	}
	fo = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[121])))
	k1 = m.G12
	k2 = m.Env.PyDict_SetItem(m, G, k0, k1)
	a = m.M
	if k2 < fo {
		E = aq
		F = fo
		goto c
	}
	fp = 0
	fq = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[108])))
	k4 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[122])))
	k5 = m.Env.PyDict_SetItem(m, G, k3, k4)
	a = m.M
	if k5 < fp {
		E = aq
		F = fp
		goto c
	}
	cQ = 0
	fr = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[109])))
	k7 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[123])))
	k8 = m.Env.PyDict_SetItem(m, G, k6, k7)
	a = m.M
	if k8 < cQ {
		E = aq
		F = cQ
		goto c
	}
	k9 = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[124])))
	bc = Fn10316(m, ap, la, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	if bc == 0 {
		E = aq
		F = cQ
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fs {
		goto aB
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ft
	if ft != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fu {
		goto aC
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fv
	if fv != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		goto aD
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aD:
	fy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fy {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fy + 1
ci:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[125])))
	d = m.Env.PyObject_VectorcallMethod(m, lc, b+8, int32(-2147483647), bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	Fn10253(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	if d != 0 {
		goto cj
	}
	hX = 974
	hY = 0
	goto F
ce:
	kM = m.Env.PyObject_GetAttr(m, c, fa)
	a = m.M
	an = kM
	goto cf
cg:
	kV = m.Env.PyObject_GetAttr(m, c, fk)
	a = m.M
	ap = kV
	goto ch
cj:
	ld = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[83])))
	le = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(le)+72))
	if fA == 0 {
		goto ck
	}
	lf = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, d, fz)
	a = m.M
	ar = lf
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	if ar == 0 {
		goto G
	}
	f = Fn10420(m, e, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	if f == 0 {
		goto G
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fB {
		goto aE
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fC
	if fC != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aE:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fD
	lh = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[126])))
	li = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(li)+72))
	if fF == fD {
		goto cm
	}
	lj = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, d, fE)
	a = m.M
	i = lj
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cR = 0
	if i != 0 {
		goto co
	}
	fG = 0
	l = j
	n = e
	o = 976
	p = g
	q = h
	r = cR
	s = c
	t = fG
	u = fG
	v = f
	w = d
	goto a
ck:
	lg = m.Env.PyObject_GetAttr(m, d, fz)
	a = m.M
	ar = lg
	goto cl
cm:
	lk = m.Env.PyObject_GetAttr(m, d, fE)
	a = m.M
	i = lk
	goto cn
co:
	ll = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[127])))
	lm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if fI == 0 {
		goto cp
	}
	ln = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, d, fH)
	a = m.M
	k = ln
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	if k != 0 {
		goto cr
	}
	l = j
	n = e
	o = 977
	p = g
	q = h
	r = cR
	s = c
	t = 0
	u = i
	v = f
	w = d
	goto a
cp:
	lo = m.Env.PyObject_GetAttr(m, d, fH)
	a = m.M
	k = lo
	goto cq
cr:
	lp = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[83])))
	lq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if fK == 0 {
		goto cs
	}
	lr = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, d, fJ)
	a = m.M
	as = lr
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	fL = 979
	if as != 0 {
		goto cu
	}
	l = j
	n = e
	o = fL
	p = g
	q = h
	r = cR
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
cs:
	ls = m.Env.PyObject_GetAttr(m, d, fJ)
	a = m.M
	as = ls
	goto ct
cu:
	fM = 0
	fN = m.Env.PySequence_Contains(m, j, as)
	a = m.M
	if !(fM <= fN) {
		l = j
		n = e
		o = fL
		p = g
		q = h
		r = fM
		s = c
		t = k
		u = i
		v = f
		w = d
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fO {
		goto aF
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fP
	if fP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if fN != 1 {
		goto cv
	}
	lt = m.G9
	if i == lt {
		goto aG
	}
	lu = m.G10
	if i == lu {
		goto aG
	}
	lv = m.G5
	if i != lv {
		goto cw
	}
aG:
	lw = m.G9
	gl = base.B2i32(i == lw)
	goto N
cv:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fS
	lx = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[128])))
	ly = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(ly)+72))
	if fU == fS {
		goto cx
	}
	lz = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, d, fT)
	a = m.M
	aJ = lz
cy:
	cS = 996
	cT = 0
	if aJ != 0 {
		goto cz
	}
	l = j
	n = e
	o = cS
	p = g
	q = h
	r = cT
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
cw:
	fQ = 0
	fR = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if fQ <= fR {
		gl = fR
		goto N
	}
	hW = fQ
	goto H
cx:
	lA = m.Env.PyObject_GetAttr(m, d, fT)
	a = m.M
	aJ = lA
	goto cy
cz:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aJ
	lB = m.G49
	aK = Fn10268(m, lB, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	Fn10253(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	fV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fV {
		goto aH
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fW
	if fW != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aH:
	if aK == 0 {
		l = j
		n = e
		o = cS
		p = g
		q = h
		r = cT
		s = c
		t = k
		u = i
		v = f
		w = d
		goto a
	}
	H = m.Env.PyObject_GetIter(m, aK)
	a = m.M
	if H == 0 {
		l = j
		n = e
		o = cS
		p = g
		q = h
		r = cT
		s = c
		t = k
		u = i
		v = f
		w = d
		goto a
	}
	fX = 996
	lC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(lC)+112))
	if cV == 0 {
		N = j
		O = e
		P = fX
		Q = g
		R = h
		S = 0
		T = H
		U = k
		V = i
		W = f
		X = d
		Y = c
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fY {
		goto aI
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fZ
	if fZ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aI:
	f0 = 0
	f1 = m.T0[cV].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if f1 == f0 {
		dc = f0
		goto Q
	}
	f2 = b + 12
	cW = 0
	cX = f1
	f3 = cW
	bK = cX
cA:
	Fn10253(m, f3)
	a = m.M
	f4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f4 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f4 + 1
cB:
	lD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lE = m.G23
	if lD == lE {
		goto cC
	}
	bL = -2147483648
	at = f
	bf = 0
	bM = f2
A:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	bg = Fn10268(m, at, bM, bL)
	a = m.M
	Fn10253(m, bf)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f9 {
		goto aJ
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ga
	if ga != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aJ:
	if bg == 0 {
		goto aK
	}
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gb
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bg
	bN = Fn10268(m, lG, f2, -2147483647)
	a = m.M
	Fn10253(m, gb)
	a = m.M
	gc = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gc {
		goto aL
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gd
	if gd != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aL:
	if bN == 0 {
		goto aK
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ge {
		goto aM
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = gf
	if gf != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aM:
	gg = m.T0[cV].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if gg != 0 {
		cW = bK
		cX = gg
		f3 = cW
		bK = cX
		goto cA
	}
	dc = bK
	goto Q
cD:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gh
	c0 = j
	c1 = e
	c2 = 997
	c3 = g
	c4 = h
	c5 = bK
	c6 = H
	c7 = k
	c8 = i
	c9 = f
	da = d
	db = c
	goto z
cC:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	be = *(*int32)(unsafe.Add(a, uint32(f)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < f5 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = f5 + 1
cE:
	f6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < f6 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = f6 + 1
cF:
	cY = 1
	cZ = b + 8
	f7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f7 {
		bL = cY
		at = bd
		bf = be
		bM = cZ
		goto A
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f8
	if f8 != 0 {
		bL = cY
		at = bd
		bf = be
		bM = cZ
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bL = cY
	at = bd
	bf = be
	bM = cZ
	goto A
aK:
	goto cD
P:
	dg = 0
	gG = m.Env.PyDict_Contains(m, g, i)
	a = m.M
	if dg <= gG {
		goto cG
	}
	l = j
	n = e
	o = 986
	p = g
	q = h
	r = dg
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
bh:
	gm = 0
	gn = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gn < gm {
		hW = gm
		goto H
	}
	gp = gn
	goto bi
bk:
	lR = m.Env.PyObject_GetAttr(m, d, gr)
	a = m.M
	A = lR
	goto bl
bm:
	dd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	lS = m.G14
	if dd != lS {
		goto cH
	}
	gv = *(*int32)(unsafe.Add(a, uint32(A)))
	if gv <= 1073741823 {
		goto cI
	}
	I = A
B:
	gy = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	l7 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(I)+16))
	aL = Fn10450(m, b+52, 3, l7+110, gz<<25>>31+int32(uint32(gz)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	if aL != 0 {
		goto cJ
	}
	N = j
	O = e
	P = 982
	Q = g
	R = h
	S = 0
	T = I
	U = k
	V = i
	W = f
	X = d
	Y = c
	goto e
aN:
	if 1073741823 < de {
		I = bQ
		goto B
	}
	gx = de + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gx
	if gx != 0 {
		I = bQ
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	I = bQ
	goto B
cH:
	lT = m.G12
	if dd != lT {
		goto cK
	}
	lU = m.G12
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+44))
	lW = m.T0[lV].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	bP = lW
aO:
	if bP != 0 {
		goto cL
	}
	l = j
	n = e
	o = gt
	p = g
	q = h
	r = gu
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
cI:
	gw = gv + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = gw
	de = gw
	bQ = A
	goto aN
cK:
	lX = m.G34
	if dd == lX {
		lY = m.G34
		lZ = *(*int32)(unsafe.Add(a, uint32(lY)+44))
		l0 = m.T0[lZ].(func(*base.Module, int32) int32)(m, A)
		a = m.M
		bP = l0
		goto aO
	}
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[132])))
	l3 = m.Env.PyObject_Format(m, A, l2)
	a = m.M
	bP = l3
	goto aO
cL:
	l4 = *(*int32)(unsafe.Add(a, uint32(A)))
	de = l4
	bQ = bP
	goto aN
cJ:
	gA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gA {
		goto aP
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gB
	if gB != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	df = 0
	bh = m.Env.PyObject_VectorcallMethod(m, l9, b+8, int32(-2147483646), df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	Fn10253(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = df
	gC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gC {
		goto aQ
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gD
	if gD != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if bh == 0 {
		l = j
		n = e
		o = 981
		p = g
		q = h
		r = df
		s = c
		t = k
		u = i
		v = f
		w = d
		goto a
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gE {
		goto aR
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gF
	if gF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto P
cG:
	if gG != 1 {
		goto cM
	}
	bi = Fn10420(m, g, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bi
	if bi != 0 {
		goto cN
	}
	l = j
	n = e
	o = 987
	p = g
	q = h
	r = dg
	s = c
	t = k
	u = i
	v = f
	w = d
	goto a
j:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hk
	mP = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[128])))
	mQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if hm == hk {
		goto cO
	}
	mR = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, d, hl)
	a = m.M
	ax = mR
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	bm = 993
	bn = 0
	if ax == bn {
		aN = bm
		aO = bn
		goto h
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ax
	mT = m.G49
	aM = Fn10268(m, mT, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	Fn10253(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dk
	hn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hn {
		goto aS
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ho
	if ho != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aS:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hp
	if aM == hp {
		aN = bm
		aO = bn
		goto h
	}
	ae = m.Env.PyObject_GetIter(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	if ae == 0 {
		aN = bm
		aO = bn
		goto h
	}
	mU = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(mU)+112))
	if dl == 0 {
		aN = bm
		aO = bn
		goto h
	}
	hq = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hq {
		goto aT
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hr
	if hr != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aT:
	hs = 0
	ht = m.T0[dl].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	if ht == hs {
		dq = hs
		goto cQ
	}
	hu = b + 12
	dm = 0
	dn = ht
	hv = dm
	bZ = dn
cR:
	Fn10253(m, hv)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hw {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hw + 1
cS:
	mV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mW = m.G23
	if mV == mW {
		goto cT
	}
	b0 = -2147483646
	ay = f
	bq = 0
	b1 = hu
C:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = Fn10268(m, ay, b1, b0)
	a = m.M
	Fn10253(m, bq)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hB {
		goto aU
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hC
	if hC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aU:
	if br == 0 {
		goto aV
	}
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hD
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	b2 = Fn10268(m, mY, hu, -2147483647)
	a = m.M
	Fn10253(m, hD)
	a = m.M
	hE = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hE {
		goto aW
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hF
	if hF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aW:
	if b2 == 0 {
		goto aV
	}
	hG = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hG {
		goto aX
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hH
	if hH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aX:
	hI = m.T0[dl].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	if hI != 0 {
		dm = bZ
		dn = hI
		hv = dm
		bZ = dn
		goto cR
	}
	dq = bZ
cQ:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dr
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == dr {
		goto cU
	}
	mZ = m.G27
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	m1 = Fn10305(m, hK, m0)
	a = m.M
	if m1 == 0 {
		aN = bm
		aO = dq
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cU:
	hL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hL {
		goto aY
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hM
	if hM != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	hN = dq
	hO = aw
	goto M
cM:
	bj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10275(m, bj, b+72, b+48, b+44)
	a = m.M
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[134])))
	ac = Fn10266(m, mb)
	a = m.M
	if ac == 0 {
		goto aZ
	}
	mc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	md = m.G23
	if mc == md {
		goto cV
	}
	gN = b + 12
	bk = ac
	dh = 0
	gO = -2147483647
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dh
	gP = Fn10268(m, bk, gN, gO)
	a = m.M
	Fn10253(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gQ {
		goto a0
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gR
	if gR != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
a0:
	if gP == 0 {
		goto aZ
	}
	gS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gS {
		goto a1
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gT
	if gT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a1:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	me = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn10253(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	mf = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn10253(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bT
	mg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10253(m, mg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bT
	aw = gP
	goto j
cN:
	gH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gH {
		aw = bi
		goto j
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gI
	if gI != 0 {
		aw = bi
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aw = bi
	goto j
aZ:
	au = 0
	Fn10253(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	Fn10253(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	Fn10253(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	mh = m.G26
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = Fn10277(m, bj, mi)
	a = m.M
	if mj != 0 {
		goto cX
	}
	hV = 990
	goto I
cV:
	bR = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	gJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gJ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gJ + 1
cY:
	gK = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gK {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gK + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bS
	gL = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gL {
		goto a2
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gM
	if gM != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a2:
	gN = b + 8
	bk = bS
	dh = bR
	gO = 2
	goto cW
cX:
	gU = m.G1
	Fn10278(m, gU+39221, 990, gU+2424)
	a = m.M
	Fn10279(m, bj, b+64, b+76, b+68)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gV {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gV + 1
c0:
	gW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gW {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gW + 1
c1:
	di = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mk = m.G14
	if di != mk {
		goto c2
	}
	gX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gX {
		D = x
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gX + 1
	D = x
a3:
	mw = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[126])))
	mx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if gZ == 0 {
		goto c3
	}
	my = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, d, gY)
	a = m.M
	av = my
c4:
	g0 = 0
	if av != 0 {
		goto c5
	}
	bs = D
	bt = c
	bu = 0
	bv = g0
	goto i
c2:
	ml = m.G12
	if di != ml {
		goto c6
	}
	mm = m.G12
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+44))
	mo = m.T0[mn].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	bU = mo
a4:
	bV = 0
	if bU == bV {
		bs = bV
		bt = c
		bu = bV
		bv = bV
		goto i
	}
	D = bU
	goto a3
c6:
	mp = m.G34
	if di == mp {
		mq = m.G34
		mr = *(*int32)(unsafe.Add(a, uint32(mq)+44))
		ms = m.T0[mr].(func(*base.Module, int32) int32)(m, x)
		a = m.M
		bU = ms
		goto a4
	}
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[132])))
	mv = m.Env.PyObject_Format(m, x, mu)
	a = m.M
	bU = mv
	goto a4
c3:
	mz = m.Env.PyObject_GetAttr(m, d, gY)
	a = m.M
	av = mz
	goto c4
c5:
	mA = m.G1
	bW = m.Env.PyObject_Repr(m, av)
	a = m.M
	if bW == 0 {
		goto K
	}
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[132])))
	mC = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	mD = m.G14
	if mC == mD {
		ad = bW
		goto c7
	}
	g1 = Fn10449(m, bW, mB)
	a = m.M
	if g1 == 0 {
		goto K
	}
	ad = g1
c7:
	g2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < g2 {
		goto a5
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = g3
	if g3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a5:
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	g4 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	mG = *(*int32)(unsafe.Add(a, uint32(D)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dj = 2
	g5 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	g6 = 25
	g7 = 31
	g8 = 7
	bl = Fn10450(m, b+52, 3, mG+mH+dj, g5<<(uint(g6)%32)>>(uint(g7)%32)+int32(uint32(g5)>>(uint(dj)%32))&g8|(g4<<(uint(g6)%32)>>(uint(g7)%32)+int32(uint32(g4)>>(uint(dj)%32))&g8))
	a = m.M
	if bl == 0 {
		bs = D
		bt = c
		bu = 0
		bv = ad
		goto i
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < g9 {
		goto a6
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ha
	if ha != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a6:
	hb = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hb {
		goto a7
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hc
	if hc != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bl
	hd = 0
	bX = m.Env.PyObject_VectorcallMethod(m, mJ, b+8, int32(-2147483646), hd)
	a = m.M
	Fn10253(m, c)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < he {
		goto a8
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hf
	if hf != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a8:
	bY = 0
	if bX == bY {
		bs = bY
		bt = hd
		bu = bY
		bv = bY
		goto i
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hg {
		goto a9
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = hh
	if hh != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
a9:
	hi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hi {
		goto ba
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hj
	if hj != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ba:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn10253(m, mK)
	a = m.M
	Fn10253(m, x)
	a = m.M
	mL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn10253(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	mM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn10280(m, bj, mM, mN, mO)
	a = m.M
	aw = i
	goto j
cO:
	mS = m.Env.PyObject_GetAttr(m, d, hl)
	a = m.M
	ax = mS
	goto cP
c8:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hJ
	aN = 994
	aO = bZ
	goto h
cT:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hx {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hx + 1
c9:
	hy = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hy {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = hy + 1
da:
	do = 3
	dp = b + 8
	hz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hz {
		b0 = do
		ay = bo
		bq = bp
		b1 = dp
		goto C
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hA
	if hA != 0 {
		b0 = do
		ay = bo
		bq = bp
		b1 = dp
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b0 = do
	ay = bo
	bq = bp
	b1 = dp
	goto C
aV:
	goto c8
bf:
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h1
	if h1 != 0 {
		l = N
		n = O
		o = P
		p = Q
		q = R
		r = S
		s = Y
		t = U
		u = V
		v = W
		w = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	l = N
	n = O
	o = P
	p = Q
	q = R
	r = S
	s = Y
	t = U
	u = V
	v = W
	w = X
	goto a
}
func Fn11207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bT, l6, b, l7, dq, l8, dr, l9, ma, A, ds, mb, mc, md, me, dt int32
	var du, dv, dw, dx, dy, dz, dA, aQ, mf, mg, mh, dB, dC, dD, bU, cy int32
	var mi, mj, mk, dE, dF, ml, mm, B, dG, dH, dI, dJ, P, mn, mo, bV int32
	var dK, cz, dL, dM, dN, dO, dP, mp, dQ, mq, dR, mr, ms, C, dS, mt int32
	var mu, mv, mw, dT, dU, dV, dW, dX, mx, bW, my, dY, mz, mA, D, dZ int32
	var d0, a4, mB, mC, r, d1, cA, d2, d3, d4, mD, d5, mE, d6, mF, mG int32
	var aA, bX, d7, a5, aR, d8, d9, ea, eb, mH, ec, mI, ed, mJ, mK, ee int32
	var ef, eg, eh, mL, ei, mM, ej, mN, mO, E, ek, el, mP, mQ, bY, bZ int32
	var em, cB, en, eo, ep, eq, er, mR, es, mS, et, mT, mU, Q, cC, mV int32
	var eu, mW, ev, mX, mY, R, mZ, ew, m0, ex, m1, m2, ey, ez, aB, eA int32
	var eB, eC, eD, m3, eE, m4, m5, S, cD, m6, eF, m7, eG, m8, m9, T int32
	var eH, eI, eJ, eK, a6, na, eL, nb, eM, nc, nd, eN, eO, a7, eP, eQ int32
	var eR, eS, eT, eU, eV, c, ne, eW, nf, eX, ng, nh, U, cE, ni, eY int32
	var nj, eZ, nk, nl, V, nm, e0, nn, e1, no, np, e2, e3, e4, e5, e6 int32
	var e7, nq, e8, nr, e9, ns, nt, W, cF, cG, nu, fa, nv, fb, nw, nx int32
	var X, ny, fc, nz, fd, nA, nB, fe, ff, fg, fh, fi, fj, nC, fk, nD int32
	var fl, nE, nF, F, fm, L, nG, nH, nI, nJ, fn, fo, fp, fq, fr, nK int32
	var fs, nL, ft, nM, nN, aC, cH, nO, nP, a8, fu, fv, fw, fx, fy, fz int32
	var cI, nQ, nR, b0, nS, nT, bC, a9, fA, fB, nU, fC, nV, fD, nW, nX int32
	var aD, cJ, cK, nY, nZ, ba, fE, fF, fG, fH, fI, fJ, cL, n0, n1, b1 int32
	var n2, n3, bD, bb, fK, fL, n4, fM, n5, fN, n6, n7, Y, bE, n8, fO int32
	var n9, fP, oa, ob, aE, fQ, fR, oc, od, bc, fS, N, aF, fT, fU, fV int32
	var fW, oe, of, og, oh, fX, fY, aS, fZ, f0, f1, oi, b2, oj, f2, ok int32
	var ol, G, f3, om, on, oo, op, f4, f5, f6, f7, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, gh, gi, gj, cM, oq, gk, Z, or, gl, os, ot, w int32
	var cN, gm, ou, ov, aG, gn, ow, gp, ox, gq, oy, oz, x, gr, gs, gt int32
	var gu, oA, oB, aH, gv, oC, gw, oD, gx, oE, oF, aa, oG, gy, oH, gz int32
	var oI, oJ, aT, gA, gB, oK, gC, oL, gD, oM, oN, ab, gE, oO, gF, oP int32
	var gG, oQ, oR, aI, gH, gI, gJ, gK, oS, gL, oT, gM, oU, oV, ac, gN int32
	var oW, gO, oX, gP, oY, oZ, bd, gQ, gR, o0, o1, cO, cP, gS, gT, gU int32
	var gV, cQ, gW, bF, gX, bG, gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7 int32
	var aJ, o2, o3, b3, g8, g9, ha, hb, cR, hc, hd, o4, he, o5, hf, o6 int32
	var o7, H, cS, hg, b4, o8, o9, aU, hh, cT, hi, hj, hk, pa, hl, pb int32
	var hm, pc, pd, ad, pe, hn, pf, ho, pg, ph, hp, hq, hr, hs, aV, ht int32
	var hu, hv, hw, pi, hx, pj, pk, I, b5, hy, b6, pl, pm, aK, hz, cU int32
	var hA, hB, hC, pn, hD, po, hE, pp, pq, ae, pr, hF, ps, hG, pt, pu int32
	var hH, hI, hJ, hK, hL, hM, pv, hN, pw, hO, px, py, o, b7, b8, hP int32
	var pz, hQ, pA, hR, pB, pC, af, be, pD, hS, pE, hT, pF, pG, bf, bH int32
	var hU, hV, pH, pI, b9, hW, hX, hY, hZ, h0, h1, bI, h2, h3, pJ, h4 int32
	var pK, h5, pL, pM, p, ca, h6, pN, h7, pO, h8, pP, pQ, y, h9, pR int32
	var ia, pS, ib, pT, pU, bg, cb, pV, pW, bJ, ic, id, ie, ig, ih, ii int32
	var pX, pY, cc, ij, ik, il, im, in, io, bK, ip, iq, pZ, ir, p0, is int32
	var p1, p2, q, cd, it, p3, iu, p4, iv, p5, p6, ag, p7, iw, p8, ix int32
	var p9, qa, bh, bL, iy, iz, qb, qc, ce, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, iJ, iK, s, qd, iL, qe, iM, qf, qg, ah, cf, qh, iN, qi int32
	var iO, qj, qk, aL, iP, iQ, ql, iR, qm, iS, qn, qo, aW, qp, iT, iU int32
	var iV, iW, qq, iX, qr, iY, qs, qt, O, bM, qu, iZ, qv, i0, qw, qx int32
	var ai, qy, i1, qz, i2, qA, qB, aM, i3, i4, qC, i5, qD, i6, qE, qF int32
	var aj, qG, i7, qH, i8, qI, qJ, aX, i9, bi, ja, jb, jc, qK, bj, jd int32
	var je, jf, jg, jh, ji, qL, jj, qM, jk, qN, qO, ak, qP, jl, qQ, jm int32
	var qR, qS, qT, qU, jn, jo, jp, jq, jr, js, jt, ju, cV, cW, cX, aY int32
	var jv, bk, cY, cZ, al, c0, c1, c2, c3, c4, c5, jw, jx, jy, jz, c6 int32
	var jA, jB, jC, jD, jE, jF, jG, jH, c7, c8, jI, jJ, jK, aN, jL, jM int32
	var aZ, bN, aO, jN, jO, jP, cg, ch, ci, cj, bl, c9, da, db, J, K int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int32
	var j6, j7, j8, j9, ka, bO, kb, kc, kd, ke, kf, kg, a0, dc, dd, de int32
	var df, dg, bm, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, a1 int32
	var a2, a3, bn, bo, bp, bq, kt, ku, kv, kw, kx, bP, ky, kz, kA, kB int32
	var kC, kD, kE, kF, kG, kH, am, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, kI, br, bs, kJ, kK, kL, aP, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, d, e, t, u, v, f, g, h, i, j, k, l int32
	var n, bt, ck, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, k9, la int32
	var lb, lc, ld, le, lf, lg, lh, li, ax, dh, qV, lj, lk, di, ll, bQ int32
	var lm, dj, ln, ay, az, dk, qW, lo, qX, lp, qY, qZ, z, q0, lq, q1 int32
	var lr, q2, q3, q4, q5, ls, lt, lu, lv, cl, lw, lx, ly, lz, lA, lB int32
	var bu, cm, cn, q6, q7, co, lC, lD, lE, lF, lG, lH, dl, lI, cp, lJ int32
	var lK, lL, lM, lN, lO, cq, lP, lQ, lR, cr, lS, lT, lU, cs, ct, lV int32
	var lW, bR, bS, dm, dn, do, dp, cu, cv, cw, cx, lX, lY, bv, bw, bx int32
	var lZ, by, bz, bA, l2, l3, l4, l5, bB int32
	_ = q7
	bT = 0
	l6 = m.G0
	b = l6 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bT
	l7 = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[136])))
	l8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(l8)+72))
	if dr == bT {
		goto bG
	}
	l9 = m.T0[dr].(func(*base.Module, int32, int32) int32)(m, l1, dq)
	a = m.M
	A = l9
bH:
	if A != 0 {
		goto bI
	}
	ds = 0
	bv = 1371
	bw = ds
	bx = ds
f:
	lZ = m.G1
	Fn10885(m, lZ+51361, bv, lZ+2805)
	a = m.M
	by = 0
	bz = bw
	bA = bx
V:
	if bz == 0 {
		goto n
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < l2 {
		goto n
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = l3
	if l3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
n:
	if bA == 0 {
		bB = by
		goto g
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < l4 {
		bB = by
		goto g
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = l5
	if l5 != 0 {
		bB = by
		goto g
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	bB = by
g:
	m.G0 = b + 48
	return bB
bG:
	ma = m.Env.PyObject_GetAttr(m, l1, dq)
	a = m.M
	A = ma
	goto bH
bI:
	mb = m.G9
	if A == mb {
		goto W
	}
	mc = m.G10
	if A == mc {
		goto W
	}
	md = m.G5
	if A != md {
		goto bJ
	}
W:
	me = m.G9
	dv = base.B2i32(A == me)
bK:
	dw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dw {
		goto X
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dx
	if dx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
X:
	if dv == 0 {
		goto bL
	}
	dy = m.G5
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < dz {
		bB = dy
		goto g
	}
	dA = m.G5
	*(*int32)(unsafe.Add(a, uint32(dA))) = dz + 1
	bB = dA
	goto g
Y:
	lX = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lX {
		bv = cv
		bw = cw
		bx = cx
		goto f
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lY
	if lY != 0 {
		bv = cv
		bw = cw
		bx = cx
		goto f
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	bv = cv
	bw = cw
	bx = cx
	goto f
Z:
	if dm == 0 {
		bv = dn
		bw = do
		bx = dp
		goto f
	}
	cu = dm
	cv = dn
	cw = do
	cx = dp
	goto Y
bJ:
	dt = 0
	du = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dt <= du {
		dv = du
		goto bK
	}
	dm = A
	dn = 1371
	do = 0
	dp = dt
	goto Z
bL:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if aQ != 0 {
		goto bM
	}
	mf = m.G1
	mg = m.G6
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	m.Env.PyErr_SetString(m, mh, mf+41105)
	a = m.M
	br = 0
	bs = 1374
h:
	kJ = br
	kK = bs
	kL = 0
bN:
	aP = 0
	kM = kJ
	kN = aP
	kO = kK
	kP = aP
	kQ = kL
	kR = aP
	kS = aP
	kT = aP
	kU = aP
	kV = aP
	kW = aP
bO:
	kX = 0
	d = kM
	e = kN
	t = kO
	u = kX
	v = kX
	f = kP
	g = kQ
	h = kR
	i = kS
	j = kT
	k = kU
	l = kV
	n = kW
a:
	bt = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck
	if e == ck {
		goto o
	}
	kY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kY {
		goto o
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kZ
	if kZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k0 {
		goto p
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = k1
	if k1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if i == 0 {
		goto q
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k2 {
		goto q
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = k3
	if k3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k4 {
		goto r
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k5
	if k5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if k == 0 {
		goto s
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < k6 {
		goto s
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = k7
	if k7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < k8 {
		goto t
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = k9
	if k9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	la = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < la {
		goto u
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lb
	if lb != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	lc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lc {
		goto v
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ld
	if ld != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	le = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < le {
		goto w
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lf
	if lf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if d == 0 {
		goto x
	}
	lg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lg {
		goto x
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = lh
	if lh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	li = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	ax = *(*int32)(unsafe.Add(a, uint32(li)))
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(li))) = dh
	if ax == dh {
		goto bP
	}
	qV = m.G5
	if ax != qV {
		goto bQ
	}
bP:
	if ax == 0 {
		goto y
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lj {
		goto y
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lk
	if lk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
y:
	ln = 0
	ay = ln
	az = ln
	dk = dh
bR:
	Fn10886(m, bt, b+44, b+40, b+36)
	a = m.M
	qW = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[139])))
	qX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(qX)+72))
	if lp == 0 {
		goto bS
	}
	qY = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, l1, lo)
	a = m.M
	z = qY
bT:
	if z == 0 {
		goto aa
	}
	q0 = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[140])))
	q1 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(q1)+76))
	if lr == 0 {
		goto bU
	}
	q2 = m.G10
	q3 = m.T0[lr].(func(*base.Module, int32, int32, int32) int32)(m, z, lq, q2)
	a = m.M
	ls = q3
bV:
	if ls < 0 {
		goto aa
	}
	lt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lt {
		goto ab
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lu
	if lu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	lv = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	cl = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lv))) = dk
	if cl == 0 {
		goto z
	}
	lw = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lw {
		goto z
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = lx
	if lx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
z:
	if ay == 0 {
		goto A
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ly {
		goto A
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lz
	if lz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	if az == 0 {
		goto B
	}
	lA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lA {
		goto B
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lB
	if lB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
B:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cn == 0 {
		goto ac
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(cn)+20))
	if q6 == bu {
		goto ac
	}
	q7 = m.Env.PyException_SetTraceback(m, cn, bu)
	a = m.M
ac:
	co = *(*int32)(unsafe.Add(a, uint32(bt)+88))
	*(*int32)(unsafe.Add(a, uint32(bt)+88)) = cn
	if co == 0 {
		goto C
	}
	lC = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < lC {
		goto C
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = lD
	if lD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
C:
	if cm == 0 {
		goto D
	}
	lE = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lE {
		goto D
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lF
	if lF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
D:
	if bu == 0 {
		goto E
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < lG {
		goto E
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = lH
	if lH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
E:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dl
	bR = dl
	bS = t
l:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dm = bR
	dn = bS
	do = u
	dp = v
	goto Z
bM:
	dB = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dB {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dB + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	dC = b + 4
	dD = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[137])))
	cy = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[138])))
	if cy != mi {
		goto bX
	}
	dE = 24
bY:
	dF = *(*int32)(unsafe.Add(a, uint32(bU+dE)))
	if dF == 0 {
		goto ad
	}
	ml = m.T0[dF].(func(*base.Module, int32, int32, int32, int32) int32)(m, bU, dC, -2147483646, 0)
	a = m.M
	B = ml
bZ:
	dG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dG {
		goto ae
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dH
	if dH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ae:
	dI = 1374
	if B != 0 {
		goto b0
	}
	br = 0
	bs = dI
	goto h
ad:
	mm = m.Env.PyObject_VectorcallDict(m, bU, dC, int32(-2147483646), int32(0))
	a = m.M
	B = mm
	goto bZ
bX:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+85)))
	if mj&8 == 0 {
		goto ad
	}
	mk = *(*int32)(unsafe.Add(a, uint32(cy)+28))
	dE = mk
	goto bY
b0:
	dJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dJ {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = dJ + 1
b1:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	bV = m.Env.PyObject_VectorcallMethod(m, mo, b, int32(-2147483647), P)
	a = m.M
	dK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dK {
		goto F
	}
	cz = dK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cz
	if cz != 0 {
		dM = cz
		goto b2
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dL {
		goto F
	}
	dM = dL
b2:
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dN
	if dN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if bV == 0 {
		br = P
		bs = dI
		goto h
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < dO {
		goto af
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = dP
	if dP != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
af:
	mp = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[142])))
	mq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(mq)+72))
	if dR == 0 {
		goto b3
	}
	mr = m.T0[dR].(func(*base.Module, int32, int32) int32)(m, l1, dQ)
	a = m.M
	C = mr
b4:
	dS = 1376
	if C == 0 {
		br = P
		bs = dS
		goto h
	}
	mt = m.G9
	if C == mt {
		goto ag
	}
	mu = m.G10
	if C == mu {
		goto ag
	}
	mv = m.G5
	if C != mv {
		goto b5
	}
ag:
	mw = m.G9
	dV = base.B2i32(C == mw)
b6:
	dW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dW {
		goto ah
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dX
	if dX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ah:
	mx = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if dV == 0 {
		goto b7
	}
	my = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[142])))
	if bW == 0 {
		goto b8
	}
	mz = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, l1, dY)
	a = m.M
	D = mz
b9:
	dZ = 1377
	if D == 0 {
		br = P
		bs = dZ
		goto h
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d0 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = d0 + 1
ca:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	r = m.Env.PyObject_VectorcallMethod(m, mC, b, int32(-2147483647), a4)
	a = m.M
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d1 {
		goto G
	}
	cA = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cA
	if cA != 0 {
		d3 = cA
		goto cb
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < d2 {
		goto G
	}
	d3 = d2
cb:
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d4
	if d4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	if r != 0 {
		goto cc
	}
	kJ = 0
	kK = dZ
	kL = a4
	goto bN
b3:
	ms = m.Env.PyObject_GetAttr(m, l1, dQ)
	a = m.M
	C = ms
	goto b4
c:
	kI = 0
	d = am
	e = kI
	t = an
	u = ao
	v = kI
	f = ap
	g = aq
	h = ar
	i = as
	j = at
	k = au
	l = av
	n = aw
	goto a
ai:
	am = ky
	an = kz
	ao = kA
	ap = kB
	aq = kC
	ar = 0
	as = kD
	at = kE
	au = kF
	av = kG
	aw = kH
	goto c
aj:
	bP = 0
	ky = kt
	kz = ku
	kA = kv
	kB = bP
	kC = kw
	kD = kx
	kE = bP
	kF = bP
	kG = bP
	kH = bP
	goto ai
e:
	kt = bn
	ku = bo
	kv = bp
	kw = bq
	kx = 0
	goto aj
d:
	bn = 0
	bo = a1
	bp = a2
	bq = a3
	goto e
ak:
	ks = 0
	d = kh
	e = ki
	t = kj
	u = kk
	v = ks
	f = kl
	g = km
	h = ks
	i = kn
	j = ko
	k = kp
	l = kq
	n = kr
	goto a
H:
	bm = 0
	kh = dc
	ki = dd
	kj = de
	kk = df
	kl = bm
	km = dg
	kn = bm
	ko = bm
	kp = bm
	kq = bm
	kr = bm
	goto ak
al:
	dc = 0
	dd = aA
	de = bX
	df = r
	dg = a4
	goto H
am:
	a0 = 0
	d = kb
	e = kc
	t = kd
	u = ke
	v = a0
	f = a0
	g = kf
	h = kg
	i = a0
	j = a0
	k = a0
	l = a0
	n = a0
	goto a
an:
	bO = 0
	ky = j6
	kz = j7
	kA = j8
	kB = j9
	kC = ka
	kD = bO
	kE = bO
	kF = bO
	kG = bO
	kH = bO
	goto ai
ao:
	j6 = 0
	j7 = j3
	j8 = r
	j9 = j4
	ka = j5
	goto an
ap:
	j2 = 0
	bn = j2
	bo = j0
	bp = j1
	bq = j2
	goto e
aq:
	kM = jQ
	kN = jR
	kO = jS
	kP = jT
	kQ = jU
	kR = 0
	kS = jV
	kT = jW
	kU = jX
	kV = jY
	kW = jZ
	goto bO
i:
	ne = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[144])))
	nf = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(nf)+72))
	if eX == 0 {
		goto cd
	}
	ng = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, l1, eW)
	a = m.M
	U = ng
ce:
	cE = 1383
	if U == 0 {
		J = P
		K = cE
		goto b
	}
	ni = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[145])))
	nj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(nj)+72))
	if eZ == 0 {
		goto cf
	}
	nk = m.T0[eZ].(func(*base.Module, int32, int32) int32)(m, l1, eY)
	a = m.M
	V = nk
cg:
	if V == 0 {
		c9 = P
		da = cE
		db = U
		goto I
	}
	nm = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[146])))
	nn = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(nn)+76))
	if e1 == 0 {
		goto ch
	}
	no = m.T0[e1].(func(*base.Module, int32, int32, int32) int32)(m, V, e0, U)
	a = m.M
	e2 = no
ci:
	e3 = 0
	if e2 < e3 {
		cg = e3
		ch = V
		ci = cE
		cj = U
		goto m
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < e4 {
		goto ar
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = e5
	if e5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ar:
	e6 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < e6 {
		goto as
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = e7
	if e7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
as:
	nq = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[147])))
	nr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if e9 == 0 {
		goto cj
	}
	ns = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, l1, e8)
	a = m.M
	W = ns
ck:
	cF = 1384
	cG = 0
	if W == cG {
		J = cG
		K = cF
		goto b
	}
	nu = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[145])))
	nv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(nv)+72))
	if fb == 0 {
		goto cl
	}
	nw = m.T0[fb].(func(*base.Module, int32, int32) int32)(m, l1, fa)
	a = m.M
	X = nw
cm:
	if X == 0 {
		jN = cG
		jO = W
		jP = cF
		goto at
	}
	ny = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[148])))
	nz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(nz)+76))
	if fd == 0 {
		goto cn
	}
	nA = m.T0[fd].(func(*base.Module, int32, int32, int32) int32)(m, X, fc, W)
	a = m.M
	fe = nA
co:
	ff = 0
	if fe < ff {
		cg = ff
		ch = W
		ci = cF
		cj = X
		goto m
	}
	fg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fg {
		goto au
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fh
	if fh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
au:
	fi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fi {
		goto av
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fj
	if fj != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
av:
	nC = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[149])))
	nD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if fl == 0 {
		goto cp
	}
	nE = m.T0[fl].(func(*base.Module, int32, int32) int32)(m, l1, fk)
	a = m.M
	F = nE
cq:
	fm = 1386
	L = 0
	if F == L {
		bN = fm
		goto j
	}
	nG = m.G9
	if F == nG {
		goto aw
	}
	nH = m.G10
	if F == nH {
		goto aw
	}
	nI = m.G5
	if F != nI {
		goto cr
	}
aw:
	nJ = m.G9
	fp = base.B2i32(F == nJ)
cs:
	fq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fq {
		goto ax
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fr
	if fr != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ax:
	if fp != 0 {
		goto ay
	}
	nK = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[147])))
	nL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(nL)+72))
	if ft == 0 {
		goto ct
	}
	nM = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, l1, fs)
	a = m.M
	aC = nM
cu:
	cH = 1387
	if aC == 0 {
		bN = cH
		goto j
	}
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[150])))
	a8 = Fn10883(m, nP)
	a = m.M
	if a8 == 0 {
		jL = cH
		jM = aC
		goto az
	}
	fu = 0
	fv = Fn11095(m, aC, a8)
	a = m.M
	if fv < fu {
		cg = fu
		ch = a8
		ci = cH
		cj = aC
		goto m
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fw {
		goto aA
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fx
	if fx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aA:
	fy = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fy {
		goto aB
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fz
	if fz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aB:
	if fv == 0 {
		goto cv
	}
	cI = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cI
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = nR
	b0 = 1388
	nS = m.G6
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	bC = Fn10894(m, nT, b+4, -2147483647)
	a = m.M
	if bC == cI {
		J = cI
		K = b0
		goto b
	}
	a9 = 0
	Fn10935(m, bC, a9, a9, a9)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fA {
		J = a9
		K = b0
		goto b
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = fB
	if fB != 0 {
		J = a9
		K = b0
		goto b
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	bn = a9
	bo = b0
	bp = c
	bq = 0
	goto e
aC:
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	c = eU
	goto i
cw:
	na = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[152])))
	nb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(nb)+76))
	if eM == 0 {
		goto cx
	}
	nc = m.T0[eM].(func(*base.Module, int32, int32, int32) int32)(m, T, eL, S)
	a = m.M
	eN = nc
cy:
	eO = 0
	if eO <= eN {
		goto cz
	}
	a7 = 0
	jQ = a7
	jR = S
	jS = cD
	jT = T
	jU = eO
	jV = a7
	jW = a7
	jX = a7
	jY = a7
	jZ = a7
	goto aq
aD:
	a6 = 0
	jQ = eH
	jR = eI
	jS = eJ
	jT = a6
	jU = eK
	jV = a6
	jW = a6
	jX = a6
	jY = a6
	jZ = a6
	goto aq
b5:
	dT = 0
	dU = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if dT <= dU {
		dV = dU
		goto b6
	}
	eH = 0
	eI = C
	eJ = dS
	eK = dT
	goto aD
b7:
	m3 = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[147])))
	if bW == 0 {
		goto cA
	}
	m4 = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, l1, eE)
	a = m.M
	S = m4
cB:
	cD = 1382
	if S == 0 {
		br = P
		bs = cD
		goto h
	}
	m6 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[145])))
	m7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(m7)+72))
	if eG == 0 {
		goto cC
	}
	m8 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, l1, eF)
	a = m.M
	T = m8
cD:
	if T != 0 {
		goto cw
	}
	eH = P
	eI = S
	eJ = cD
	eK = 0
	goto aD
b8:
	mA = m.Env.PyObject_GetAttr(m, l1, dY)
	a = m.M
	D = mA
	goto b9
cc:
	mD = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[153])))
	mE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if d6 == 0 {
		goto cE
	}
	mF = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, l1, d5)
	a = m.M
	aA = mF
cF:
	bX = 1378
	if aA == 0 {
		a1 = bX
		a2 = r
		a3 = a4
		goto d
	}
	d7 = m.Env.PyObject_Size(m, r)
	a = m.M
	if d7 == -1 {
		goto al
	}
	a5 = m.Env.PyLong_FromSsize_t(m, d7)
	a = m.M
	if a5 == 0 {
		goto al
	}
	aR = Fn11205(m, aA, a5)
	a = m.M
	if aR != 0 {
		goto cG
	}
	kb = 0
	kc = aA
	kd = bX
	ke = r
	kf = a4
	kg = a5
	goto am
cE:
	mG = m.Env.PyObject_GetAttr(m, l1, d5)
	a = m.M
	aA = mG
	goto cF
cG:
	d8 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d8 {
		goto aE
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d9
	if d9 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aE:
	ea = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ea {
		goto aF
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eb
	if eb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aF:
	mH = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[153])))
	mI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(mI)+76))
	if ed == 0 {
		goto cH
	}
	mJ = m.T0[ed].(func(*base.Module, int32, int32, int32) int32)(m, l1, ec, aR)
	a = m.M
	ee = mJ
cI:
	ef = 0
	if ee < ef {
		j3 = bX
		j4 = aR
		j5 = ef
		goto ao
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eg {
		goto aG
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eh
	if eh != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aG:
	mL = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[154])))
	mM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if ej == 0 {
		goto cJ
	}
	mN = m.T0[ej].(func(*base.Module, int32, int32) int32)(m, l1, ei)
	a = m.M
	E = mN
cK:
	ek = 1379
	if E == 0 {
		j0 = ek
		j1 = r
		goto ap
	}
	el = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < el {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = el + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	bY = 0
	bZ = m.Env.PyObject_VectorcallMethod(m, mQ, b, int32(-2147483646), bY)
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto J
	}
	cB = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cB
	if cB != 0 {
		eo = cB
		goto cM
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < en {
		goto J
	}
	eo = en
cM:
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ep
	if ep != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if bZ == 0 {
		a1 = ek
		a2 = r
		a3 = bY
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eq {
		goto aH
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = er
	if er != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aH:
	mR = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[153])))
	mS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	et = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if et == 0 {
		goto cN
	}
	mT = m.T0[et].(func(*base.Module, int32, int32) int32)(m, l1, es)
	a = m.M
	Q = mT
cO:
	cC = 1380
	if Q == 0 {
		a1 = cC
		a2 = r
		a3 = bY
		goto d
	}
	mV = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[145])))
	mW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if ev == 0 {
		goto cP
	}
	mX = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, l1, eu)
	a = m.M
	R = mX
cQ:
	if R == 0 {
		j3 = cC
		j4 = Q
		j5 = bY
		goto ao
	}
	mZ = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[152])))
	m0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(m0)+76))
	if ex == 0 {
		goto cR
	}
	m1 = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, R, ew, Q)
	a = m.M
	ey = m1
cS:
	ez = 0
	if ez <= ey {
		goto cT
	}
	aB = 0
	d = aB
	e = R
	t = cC
	u = r
	v = aB
	f = Q
	g = ez
	h = aB
	i = aB
	j = aB
	k = aB
	l = aB
	n = aB
	goto a
cH:
	mK = m.Env.PyObject_SetAttr(m, l1, ec, aR)
	a = m.M
	ee = mK
	goto cI
cJ:
	mO = m.Env.PyObject_GetAttr(m, l1, ei)
	a = m.M
	E = mO
	goto cK
cN:
	mU = m.Env.PyObject_GetAttr(m, l1, es)
	a = m.M
	Q = mU
	goto cO
cP:
	mY = m.Env.PyObject_GetAttr(m, l1, eu)
	a = m.M
	R = mY
	goto cQ
cR:
	m2 = m.Env.PyObject_SetAttr(m, R, ew, Q)
	a = m.M
	ey = m2
	goto cS
cT:
	eA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eA {
		goto aI
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eB
	if eB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aI:
	eC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eC {
		c = r
		goto i
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eD
	if eD == 0 {
		eU = r
		eV = R
		goto aC
	}
	c = r
	goto i
cA:
	m5 = m.Env.PyObject_GetAttr(m, l1, eE)
	a = m.M
	S = m5
	goto cB
cC:
	m9 = m.Env.PyObject_GetAttr(m, l1, eF)
	a = m.M
	T = m9
	goto cD
cx:
	nd = m.Env.PyObject_SetAttr(m, T, eL, S)
	a = m.M
	eN = nd
	goto cy
cz:
	eP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eP {
		goto aJ
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eQ
	if eQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aJ:
	eR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eR {
		c = 0
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eS
	eT = 0
	if eS != 0 {
		c = eT
		goto i
	}
	eU = eT
	eV = T
	goto aC
cd:
	nh = m.Env.PyObject_GetAttr(m, l1, eW)
	a = m.M
	U = nh
	goto ce
b:
	bn = J
	bo = K
	bp = c
	bq = 0
	goto e
cf:
	nl = m.Env.PyObject_GetAttr(m, l1, eY)
	a = m.M
	V = nl
	goto cg
I:
	j6 = c9
	j7 = da
	j8 = c
	j9 = db
	ka = 0
	goto an
ch:
	np = m.Env.PyObject_SetAttr(m, V, e0, U)
	a = m.M
	e2 = np
	goto ci
m:
	bl = 0
	kh = cg
	ki = ch
	kj = ci
	kk = c
	kl = cj
	km = bl
	kn = bl
	ko = bl
	kp = bl
	kq = bl
	kr = bl
	goto ak
cj:
	nt = m.Env.PyObject_GetAttr(m, l1, e8)
	a = m.M
	W = nt
	goto ck
cl:
	nx = m.Env.PyObject_GetAttr(m, l1, fa)
	a = m.M
	X = nx
	goto cm
at:
	dc = jN
	dd = jO
	de = jP
	df = c
	dg = 0
	goto H
cn:
	nB = m.Env.PyObject_SetAttr(m, X, fc, W)
	a = m.M
	fe = nB
	goto co
cp:
	nF = m.Env.PyObject_GetAttr(m, l1, fk)
	a = m.M
	F = nF
	goto cq
j:
	aO = 0
	am = aO
	an = bN
	ao = c
	ap = aO
	aq = aO
	ar = L
	as = aO
	at = aO
	au = aO
	av = aO
	aw = aO
	goto c
cr:
	fn = 0
	fo = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if fo < fn {
		c9 = fn
		da = fm
		db = F
		goto I
	}
	fp = fo
	goto cs
az:
	aZ = 0
	am = aZ
	an = jL
	ao = c
	ap = jM
	aq = aZ
	ar = L
	as = aZ
	at = aZ
	au = aZ
	av = aZ
	aw = aZ
	goto c
ay:
	n4 = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[145])))
	n5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if fN == 0 {
		goto cU
	}
	n6 = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, l1, fM)
	a = m.M
	Y = n6
cV:
	bE = 1393
	if Y == 0 {
		bN = bE
		goto j
	}
	n8 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[156])))
	n9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if fP == 0 {
		goto cW
	}
	oa = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, Y, fO)
	a = m.M
	aE = oa
cX:
	if aE == 0 {
		jL = bE
		jM = Y
		goto az
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fQ {
		goto aK
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fR
	if fR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[157])))
	bc = Fn10883(m, od)
	a = m.M
	if bc != 0 {
		goto cY
	}
	fS = 0
	kb = fS
	kc = aE
	kd = bE
	ke = c
	kf = fS
	kg = L
	goto am
ct:
	nN = m.Env.PyObject_GetAttr(m, l1, fs)
	a = m.M
	aC = nN
	goto cu
cv:
	nU = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[153])))
	nV = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(nV)+72))
	if fD == 0 {
		goto cZ
	}
	nW = m.T0[fD].(func(*base.Module, int32, int32) int32)(m, l1, fC)
	a = m.M
	aD = nW
c0:
	cJ = 1389
	cK = 0
	if aD == cK {
		J = cK
		K = cJ
		goto b
	}
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[150])))
	ba = Fn10883(m, nZ)
	a = m.M
	if ba == 0 {
		jN = cK
		jO = aD
		jP = cJ
		goto at
	}
	fE = 0
	fF = Fn11095(m, aD, ba)
	a = m.M
	if fF < fE {
		cg = fE
		ch = aD
		ci = cJ
		cj = ba
		goto m
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fG {
		goto aL
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fH
	if fH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aL:
	fI = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fI {
		goto aM
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fJ
	if fJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aM:
	if fF == 0 {
		goto ay
	}
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = cL
	n0 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n1
	b1 = 1390
	n2 = m.G6
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)))
	bD = Fn10894(m, n3, b+4, -2147483647)
	a = m.M
	if bD == cL {
		J = cL
		K = b1
		goto b
	}
	bb = 0
	Fn10935(m, bD, bb, bb, bb)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fK {
		J = bb
		K = b1
		goto b
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = fL
	if fL != 0 {
		J = bb
		K = b1
		goto b
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	bn = bb
	bo = b1
	bp = c
	bq = 0
	goto e
cZ:
	nX = m.Env.PyObject_GetAttr(m, l1, fC)
	a = m.M
	aD = nX
	goto c0
cU:
	n7 = m.Env.PyObject_GetAttr(m, l1, fM)
	a = m.M
	Y = n7
	goto cV
cW:
	ob = m.Env.PyObject_GetAttr(m, Y, fO)
	a = m.M
	aE = ob
	goto cX
cY:
	N = Fn11128(m, aE, bc)
	a = m.M
	if N == 0 {
		aF = 0
		d = aF
		e = aE
		t = bE
		u = c
		v = aF
		f = bc
		g = aF
		h = L
		i = aF
		j = aF
		k = aF
		l = aF
		n = aF
		goto a
	}
	fT = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fT {
		goto aN
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fU
	if fU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	fV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fV {
		goto aO
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fW
	if fW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aO:
	oe = m.G9
	if N == oe {
		goto aP
	}
	of = m.G10
	if N == of {
		goto aP
	}
	og = m.G5
	if N != og {
		goto c1
	}
aP:
	oh = m.G9
	fZ = base.B2i32(N == oh)
c2:
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f0 {
		goto aQ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f1
	if f1 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aQ:
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(oi)+72))
	if fZ == 0 {
		goto c3
	}
	oj = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[149])))
	if b2 == 0 {
		goto c4
	}
	ok = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, l1, f2)
	a = m.M
	G = ok
c5:
	f3 = 1395
	if G == 0 {
		bN = f3
		goto j
	}
	om = m.G9
	if G == om {
		goto aR
	}
	on = m.G10
	if G == on {
		goto aR
	}
	oo = m.G5
	if G != oo {
		goto c6
	}
aR:
	op = m.G9
	f6 = base.B2i32(G == op)
c7:
	f7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f7 {
		goto aS
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f8
	if f8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aS:
	if f6 == 0 {
		goto c8
	}
	f9 = m.G1
	ga = f9 + 932264
	gb = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[159])))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	if gc < 1073741824 {
		gh = ga
		gi = gb
		gj = gc
		goto aT
	}
	cM = ga
aU:
	oq = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[154])))
	Z = *(*int32)(unsafe.Add(a, uint32(cM)))
	or = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if gl == 0 {
		goto c9
	}
	os = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, l1, gk)
	a = m.M
	w = os
da:
	cN = 1396
	if w == 0 {
		c7 = cN
		c8 = Z
		goto K
	}
	gm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gm {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gm + 1
db:
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[160])))
	aG = Fn10883(m, ov)
	a = m.M
	if aG != 0 {
		goto dc
	}
	gn = 0
	gr = gn
	gs = gn
dd:
	c3 = gr
	c4 = gs
	c5 = 0
aV:
	jw = c3
	jx = c4
	jy = c5
	jz = 0
de:
	c6 = 0
	jA = jw
	jB = jx
	jC = L
	jD = jy
	jE = jz
	jF = c6
	jG = c6
	jH = c6
df:
	d = jA
	e = w
	t = cN
	u = c
	v = Z
	f = w
	g = jB
	h = jC
	i = jD
	j = jE
	k = jF
	l = jG
	n = jH
	goto a
c1:
	fX = 0
	fY = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if fX <= fY {
		fZ = fY
		goto c2
	}
	aS = 0
	am = fX
	an = bE
	ao = c
	ap = aS
	aq = aS
	ar = N
	as = aS
	at = aS
	au = aS
	av = aS
	aw = aS
	goto c
aW:
	aN = 0
	d = jI
	e = aN
	t = jJ
	u = c
	v = jK
	f = aN
	g = aN
	h = L
	i = aN
	j = aN
	k = aN
	l = aN
	n = aN
	goto a
K:
	jI = 0
	jJ = c7
	jK = c8
	goto aW
L:
	d = c0
	e = w
	t = 1397
	u = c
	v = Z
	f = w
	g = aH
	h = L
	i = x
	j = c1
	k = aT
	l = c2
	n = 0
	goto a
M:
	al = 0
	d = cY
	e = al
	t = cZ
	u = c
	v = Z
	f = al
	g = al
	h = al
	i = al
	j = al
	k = al
	l = al
	n = al
	goto a
aX:
	bk = 0
	am = jv
	an = ca
	ao = c
	ap = bk
	aq = bk
	ar = p
	as = p
	at = bk
	au = bk
	av = bk
	aw = bk
	goto c
k:
	qd = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[139])))
	qe = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(qe)+72))
	if iM == 0 {
		goto dg
	}
	qf = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, l1, iL)
	a = m.M
	ah = qf
dh:
	cf = 1410
	if ah == 0 {
		c7 = cf
		c8 = s
		goto K
	}
	qh = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[161])))
	qi = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(qi)+72))
	if iO == 0 {
		goto di
	}
	qj = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, ah, iN)
	a = m.M
	aL = qj
dj:
	if aL == 0 {
		jt = ah
		ju = cf
		goto aY
	}
	iP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iP {
		goto aZ
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iQ
	if iQ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aZ:
	ql = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[145])))
	qm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(qm)+72))
	if iS == 0 {
		goto dk
	}
	qn = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, l1, iR)
	a = m.M
	aW = qn
dl:
	if aW == 0 {
		jI = aL
		jJ = cf
		jK = s
		goto aW
	}
	qp = Fn11110(m, aL, aW)
	a = m.M
	if qp == -1 {
		cV = aL
		cW = aW
		cX = cf
		goto N
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iT {
		goto a0
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iU
	if iU != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a0:
	iV = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iV {
		goto a1
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iW
	if iW != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a1:
	qq = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[145])))
	qr = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if iY == 0 {
		goto dm
	}
	qs = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, l1, iX)
	a = m.M
	O = qs
dn:
	bM = 1411
	if O == 0 {
		c7 = bM
		c8 = s
		goto K
	}
	qu = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[139])))
	qv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(qv)+72))
	if i0 == 0 {
		goto do
	}
	qw = m.T0[i0].(func(*base.Module, int32, int32) int32)(m, l1, iZ)
	a = m.M
	ai = qw
dp:
	if ai == 0 {
		jt = O
		ju = bM
		goto aY
	}
	qy = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[162])))
	qz = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	if i2 == 0 {
		goto dq
	}
	qA = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, ai, i1)
	a = m.M
	aM = qA
dr:
	if aM == 0 {
		cV = ai
		cW = O
		cX = bM
		goto N
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i3 {
		goto a2
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = i4
	if i4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a2:
	qC = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[145])))
	qD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(qD)+72))
	if i6 == 0 {
		goto ds
	}
	qE = m.T0[i6].(func(*base.Module, int32, int32) int32)(m, l1, i5)
	a = m.M
	aj = qE
dt:
	if aj != 0 {
		goto du
	}
	i9 = 0
dv:
	bi = 0
	d = i9
	e = O
	t = bM
	u = c
	v = s
	f = bi
	g = bi
	h = L
	i = bi
	j = bi
	k = bi
	l = bi
	n = aM
	goto a
a3:
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
	s = iK
	goto k
c3:
	pi = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[154])))
	if b2 == 0 {
		goto dw
	}
	pj = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, l1, hx)
	a = m.M
	I = pj
dx:
	b5 = 1404
	if I == 0 {
		bN = b5
		goto j
	}
	hy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hy {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = hy + 1
dy:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b6
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	aK = m.Env.PyObject_VectorcallMethod(m, pm, b, int32(-2147483647), b6)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hz {
		goto O
	}
	cU = hz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cU
	if cU != 0 {
		hB = cU
		goto dz
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	hA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hA {
		goto O
	}
	hB = hA
dz:
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hC
	if hC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
O:
	if aK == 0 {
		a1 = b5
		a2 = c
		a3 = b6
		goto d
	}
	pn = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[139])))
	po = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(po)+72))
	if hE == 0 {
		goto dA
	}
	pp = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, l1, hD)
	a = m.M
	ae = pp
dB:
	if ae == 0 {
		bn = aK
		bo = b5
		bp = c
		bq = b6
		goto e
	}
	pr = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[164])))
	ps = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(ps)+76))
	if hG == 0 {
		goto dC
	}
	pt = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, ae, hF, aK)
	a = m.M
	hH = pt
dD:
	hI = 0
	if hH < hI {
		dc = aK
		dd = ae
		de = b5
		df = c
		dg = hI
		goto H
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hJ {
		goto a4
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hK
	if hK != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a4:
	hL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hL {
		goto a5
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hM
	if hM != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a5:
	pv = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[154])))
	pw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if hO == 0 {
		goto dE
	}
	px = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, l1, hN)
	a = m.M
	o = px
dF:
	b7 = 1405
	b8 = 0
	if o == b8 {
		a1 = b7
		a2 = c
		a3 = b8
		goto d
	}
	hP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hP {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = hP + 1
dG:
	pz = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[145])))
	pA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(pA)+72))
	if hR == 0 {
		goto dH
	}
	pB = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, l1, hQ)
	a = m.M
	af = pB
dI:
	if af != 0 {
		goto dJ
	}
	be = 0
	am = o
	an = b7
	ao = c
	ap = be
	aq = b8
	ar = o
	as = be
	at = be
	au = be
	av = be
	aw = be
	goto c
c4:
	ol = m.Env.PyObject_GetAttr(m, l1, f2)
	a = m.M
	G = ol
	goto c5
c6:
	f4 = 0
	f5 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if f5 < f4 {
		c9 = f4
		da = f3
		db = G
		goto I
	}
	f6 = f5
	goto c7
aT:
	*(*int32)(unsafe.Add(a, uint32(gi))) = gj + 1
	cM = gh
	goto aU
c8:
	gd = m.G1
	ge = gd + 932260
	gf = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[165])))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < gg {
		cM = ge
		goto aU
	}
	gh = ge
	gi = gf
	gj = gg
	goto aT
c9:
	ot = m.Env.PyObject_GetAttr(m, l1, gk)
	a = m.M
	w = ot
	goto da
dK:
	gt = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gt {
		goto a6
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gu
	if gu != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a6:
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[166])))
	aH = Fn10883(m, oB)
	a = m.M
	if aH != 0 {
		goto dL
	}
	gv = 0
	c3 = gv
	c4 = gv
	c5 = x
	goto aV
dc:
	ow = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[167])))
	ox = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(ox)+72))
	if gq == 0 {
		goto dM
	}
	oy = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, aG, gp)
	a = m.M
	x = oy
dN:
	if x != 0 {
		goto dK
	}
	gr = 0
	gs = aG
	goto dd
dM:
	oz = m.Env.PyObject_GetAttr(m, aG, gp)
	a = m.M
	x = oz
	goto dN
dL:
	oC = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[145])))
	oD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(oD)+72))
	if gx == 0 {
		goto dO
	}
	oE = m.T0[gx].(func(*base.Module, int32, int32) int32)(m, l1, gw)
	a = m.M
	aa = oE
dP:
	if aa != 0 {
		goto dQ
	}
	c3 = 0
	c4 = aH
	c5 = x
	goto aV
dO:
	oF = m.Env.PyObject_GetAttr(m, l1, gw)
	a = m.M
	aa = oF
	goto dP
dQ:
	oG = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[146])))
	oH = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(oH)+72))
	if gz == 0 {
		goto dR
	}
	oI = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, aa, gy)
	a = m.M
	aT = oI
dS:
	if aT != 0 {
		goto dT
	}
	jw = 0
	jx = aH
	jy = x
	jz = aa
	goto de
dR:
	oJ = m.Env.PyObject_GetAttr(m, aa, gy)
	a = m.M
	aT = oJ
	goto dS
dT:
	gA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gA {
		goto a7
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gB
	if gB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a7:
	oK = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[145])))
	oL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if gD == 0 {
		goto dU
	}
	oM = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, l1, gC)
	a = m.M
	ab = oM
dV:
	if ab != 0 {
		goto dW
	}
	gE = 0
	gH = gE
	gI = gE
dX:
	c0 = gH
	c1 = gI
	c2 = 0
	goto L
dU:
	oN = m.Env.PyObject_GetAttr(m, l1, gC)
	a = m.M
	ab = oN
	goto dV
dY:
	gJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gJ {
		goto a8
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gK
	if gK != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a8:
	oS = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[145])))
	oT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(oT)+72))
	if gM == 0 {
		goto dZ
	}
	oU = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, l1, gL)
	a = m.M
	ac = oU
d0:
	if ac != 0 {
		goto d1
	}
	gN = 0
	c0 = gN
	c1 = gN
	c2 = aI
	goto L
dW:
	oO = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[152])))
	oP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(oP)+72))
	if gG == 0 {
		goto d2
	}
	oQ = m.T0[gG].(func(*base.Module, int32, int32) int32)(m, ab, gF)
	a = m.M
	aI = oQ
d3:
	if aI != 0 {
		goto dY
	}
	gH = 0
	gI = ab
	goto dX
d2:
	oR = m.Env.PyObject_GetAttr(m, ab, gF)
	a = m.M
	aI = oR
	goto d3
dZ:
	oV = m.Env.PyObject_GetAttr(m, l1, gL)
	a = m.M
	ac = oV
	goto d0
d1:
	oW = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[148])))
	oX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if gP == 0 {
		goto d4
	}
	oY = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, ac, gO)
	a = m.M
	bd = oY
d5:
	if bd != 0 {
		goto d6
	}
	c0 = 0
	c1 = ac
	c2 = aI
	goto L
d4:
	oZ = m.Env.PyObject_GetAttr(m, ac, gO)
	a = m.M
	bd = oZ
	goto d5
d6:
	gQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gQ {
		goto a9
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gR
	if gR != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a9:
	o0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	o1 = m.G23
	if o0 == o1 {
		goto d7
	}
	cQ = 0
	gW = b | 4
	bF = x
	gX = -2147483643
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(b))) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	bG = Fn10894(m, bF, gW, gX)
	a = m.M
	Fn10863(m, cQ)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gY {
		goto ba
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gZ
	if gZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ba:
	g0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g0 {
		goto bb
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g1
	if g1 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bb:
	g2 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < g2 {
		goto bc
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = g3
	if g3 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bc:
	g4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < g4 {
		goto bd
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = g5
	if g5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bd:
	g6 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < g6 {
		goto be
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = g7
	if g7 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
be:
	if bG != 0 {
		goto d9
	}
	aJ = 0
	jA = aJ
	jB = aJ
	jC = aJ
	jD = aJ
	jE = aJ
	jF = aJ
	jG = aJ
	jH = aJ
	goto df
d7:
	cO = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gS {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gS + 1
ea:
	gT = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gT {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = gT + 1
eb:
	gU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gU {
		goto bf
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gV
	if gV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	cQ = cP
	gW = b
	bF = cO
	gX = 6
	goto d8
d9:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	b3 = m.Env.PyObject_VectorcallMethod(m, o3, b, int32(-2147483646), int32(0))
	a = m.M
	Fn10863(m, w)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g8 {
		goto bg
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g9
	if g9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bg:
	ha = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ha {
		goto bh
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hb
	if hb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bh:
	cR = 0
	if b3 == cR {
		cY = cR
		cZ = cN
		goto M
	}
	hc = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hc {
		goto bi
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hd
	if hd != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bi:
	o4 = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[154])))
	o5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if hf == 0 {
		goto ec
	}
	o6 = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, l1, he)
	a = m.M
	H = o6
ed:
	cS = 1398
	if H == 0 {
		cY = cR
		cZ = cS
		goto M
	}
	hg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hg {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = hg + 1
ee:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	aU = m.Env.PyObject_VectorcallMethod(m, o9, b, int32(-2147483647), b4)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hh {
		goto P
	}
	cT = hh + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cT
	if cT != 0 {
		hj = cT
		goto ef
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	hi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hi {
		goto P
	}
	hj = hi
ef:
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hk
	if hk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	if aU == 0 {
		cY = b4
		cZ = cS
		goto M
	}
	pa = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[139])))
	pb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if hm == 0 {
		goto eg
	}
	pc = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, l1, hl)
	a = m.M
	ad = pc
eh:
	if ad != 0 {
		goto ei
	}
	hr = b4
	hs = 0
ej:
	aV = 0
	d = hr
	e = aV
	t = cS
	u = c
	v = Z
	f = aV
	g = hs
	h = aU
	i = aV
	j = aV
	k = aV
	l = aV
	n = aV
	goto a
ec:
	o7 = m.Env.PyObject_GetAttr(m, l1, he)
	a = m.M
	H = o7
	goto ed
eg:
	pd = m.Env.PyObject_GetAttr(m, l1, hl)
	a = m.M
	ad = pd
	goto eh
ek:
	ht = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ht {
		goto bj
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hu
	if hu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bj:
	hv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hv {
		s = Z
		goto k
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hw
	if hw == 0 {
		iJ = ad
		iK = Z
		goto a3
	}
	s = Z
	goto k
ei:
	pe = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[164])))
	pf = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(pf)+76))
	if ho == 0 {
		goto el
	}
	pg = m.T0[ho].(func(*base.Module, int32, int32, int32) int32)(m, ad, hn, aU)
	a = m.M
	hp = pg
em:
	hq = 0
	if hq <= hp {
		goto ek
	}
	hr = ad
	hs = hq
	goto ej
el:
	ph = m.Env.PyObject_SetAttr(m, ad, hn, aU)
	a = m.M
	hp = ph
	goto em
dw:
	pk = m.Env.PyObject_GetAttr(m, l1, hx)
	a = m.M
	I = pk
	goto dx
dA:
	pq = m.Env.PyObject_GetAttr(m, l1, hD)
	a = m.M
	ae = pq
	goto dB
dC:
	pu = m.Env.PyObject_SetAttr(m, ae, hF, aK)
	a = m.M
	hH = pu
	goto dD
dE:
	py = m.Env.PyObject_GetAttr(m, l1, hN)
	a = m.M
	o = py
	goto dF
dH:
	pC = m.Env.PyObject_GetAttr(m, l1, hQ)
	a = m.M
	af = pC
	goto dI
dJ:
	pD = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[168])))
	pE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(pE)+72))
	if hT == 0 {
		goto en
	}
	pF = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, af, hS)
	a = m.M
	bf = pF
eo:
	if bf != 0 {
		goto ep
	}
	bH = 0
	am = o
	an = b7
	ao = c
	ap = af
	aq = b8
	ar = o
	as = bH
	at = bH
	au = bH
	av = bH
	aw = bH
	goto c
en:
	pG = m.Env.PyObject_GetAttr(m, af, hS)
	a = m.M
	bf = pG
	goto eo
ep:
	hU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hU {
		goto bk
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hV
	if hV != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	b9 = m.Env.PyObject_VectorcallMethod(m, pI, b, int32(-2147483646), int32(0))
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hW {
		goto bl
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hX
	if hX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bl:
	hY = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hY {
		goto bm
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hZ
	if hZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bm:
	h0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < h0 {
		goto bn
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = h1
	if h1 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bn:
	bI = 0
	if b9 == bI {
		J = bI
		K = b7
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h2 {
		goto bo
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = h3
	if h3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bo:
	pJ = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[154])))
	pK = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if h5 == 0 {
		goto eq
	}
	pL = m.T0[h5].(func(*base.Module, int32, int32) int32)(m, l1, h4)
	a = m.M
	p = pL
er:
	ca = 1406
	if p == 0 {
		J = bI
		K = ca
		goto b
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < h6 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = h6 + 1
es:
	pN = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[145])))
	pO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if h8 == 0 {
		goto et
	}
	pP = m.T0[h8].(func(*base.Module, int32, int32) int32)(m, l1, h7)
	a = m.M
	y = pP
eu:
	if y == 0 {
		jv = bI
		goto aX
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h9 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h9 + 1
ev:
	pR = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[149])))
	pS = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if ib == 0 {
		goto ew
	}
	pT = m.T0[ib].(func(*base.Module, int32, int32) int32)(m, l1, ia)
	a = m.M
	bg = pT
ex:
	if bg != 0 {
		goto ey
	}
	cb = 0
	am = bI
	an = ca
	ao = c
	ap = y
	aq = cb
	ar = p
	as = p
	at = cb
	au = cb
	av = cb
	aw = y
	goto c
eq:
	pM = m.Env.PyObject_GetAttr(m, l1, h4)
	a = m.M
	p = pM
	goto er
et:
	pQ = m.Env.PyObject_GetAttr(m, l1, h7)
	a = m.M
	y = pQ
	goto eu
ew:
	pU = m.Env.PyObject_GetAttr(m, l1, ia)
	a = m.M
	bg = pU
	goto ex
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	bJ = m.Env.PyObject_VectorcallMethod(m, pW, b, int32(-2147483646), int32(0))
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ic {
		goto bp
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = id
	if id != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bp:
	ie = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ie {
		goto bq
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = ig
	if ig != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bq:
	ih = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ih {
		goto br
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ii
	if ii != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
br:
	if bJ == 0 {
		jv = 0
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	cc = m.Env.PyObject_VectorcallMethod(m, pY, b, int32(-2147483646), int32(0))
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ij {
		goto bs
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ik
	if ik != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bs:
	il = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < il {
		goto bt
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = im
	if im != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bt:
	in = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < in {
		goto bu
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = io
	if io != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bu:
	bK = 0
	if cc == bK {
		a1 = ca
		a2 = c
		a3 = bK
		goto d
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ip {
		goto bv
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iq
	if iq != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bv:
	pZ = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[154])))
	p0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	is = *(*int32)(unsafe.Add(a, uint32(p0)+72))
	if is == 0 {
		goto ez
	}
	p1 = m.T0[is].(func(*base.Module, int32, int32) int32)(m, l1, ir)
	a = m.M
	q = p1
eA:
	cd = 1407
	if q == 0 {
		a1 = cd
		a2 = c
		a3 = bK
		goto d
	}
	it = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < it {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = it + 1
eB:
	p3 = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[139])))
	p4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(p4)+72))
	if iv == 0 {
		goto eC
	}
	p5 = m.T0[iv].(func(*base.Module, int32, int32) int32)(m, l1, iu)
	a = m.M
	ag = p5
eD:
	if ag != 0 {
		goto eE
	}
	kt = q
	ku = cd
	kv = c
	kw = bK
	kx = q
	goto aj
ez:
	p2 = m.Env.PyObject_GetAttr(m, l1, ir)
	a = m.M
	q = p2
	goto eA
eC:
	p6 = m.Env.PyObject_GetAttr(m, l1, iu)
	a = m.M
	ag = p6
	goto eD
eE:
	p7 = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[164])))
	p8 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(p8)+72))
	if ix == 0 {
		goto eF
	}
	p9 = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, ag, iw)
	a = m.M
	bh = p9
eG:
	if bh != 0 {
		goto eH
	}
	bL = 0
	am = q
	an = cd
	ao = c
	ap = bL
	aq = bK
	ar = ag
	as = q
	at = bL
	au = bL
	av = bL
	aw = bL
	goto c
eF:
	qa = m.Env.PyObject_GetAttr(m, ag, iw)
	a = m.M
	bh = qa
	goto eG
eH:
	iy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iy {
		goto bw
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = iz
	if iz != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	qb = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	ce = m.Env.PyObject_VectorcallMethod(m, qc, b, int32(-2147483646), int32(0))
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iA {
		goto bx
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iB
	if iB != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bx:
	iC = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iC {
		goto by
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iD
	if iD != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
by:
	iE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iE {
		goto bz
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iF
	if iF != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bz:
	if ce == 0 {
		j0 = cd
		j1 = c
		goto ap
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iG {
		s = 0
		goto k
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iH
	iI = 0
	if iH != 0 {
		s = iI
		goto k
	}
	iJ = ce
	iK = iI
	goto a3
dg:
	qg = m.Env.PyObject_GetAttr(m, l1, iL)
	a = m.M
	ah = qg
	goto dh
di:
	qk = m.Env.PyObject_GetAttr(m, ah, iN)
	a = m.M
	aL = qk
	goto dj
N:
	aY = 0
	d = cV
	e = cW
	t = cX
	u = c
	v = s
	f = aY
	g = aY
	h = L
	i = aY
	j = aY
	k = aY
	l = aY
	n = aY
	goto a
aY:
	cV = 0
	cW = jt
	cX = ju
	goto N
dk:
	qo = m.Env.PyObject_GetAttr(m, l1, iR)
	a = m.M
	aW = qo
	goto dl
dm:
	qt = m.Env.PyObject_GetAttr(m, l1, iX)
	a = m.M
	O = qt
	goto dn
do:
	qx = m.Env.PyObject_GetAttr(m, l1, iZ)
	a = m.M
	ai = qx
	goto dp
dq:
	qB = m.Env.PyObject_GetAttr(m, ai, i1)
	a = m.M
	aM = qB
	goto dr
ds:
	qF = m.Env.PyObject_GetAttr(m, l1, i5)
	a = m.M
	aj = qF
	goto dt
eI:
	ja = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ja {
		goto bA
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = jb
	if jb != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bA:
	jc = 0
	qK = m.Env.PyObject_SetItem(m, aM, aX, O)
	a = m.M
	if jc <= qK {
		goto eJ
	}
	bj = 0
	d = jc
	e = O
	t = bM
	u = c
	v = s
	f = bj
	g = bj
	h = bj
	i = aX
	j = bj
	k = bj
	l = bj
	n = aM
	goto a
du:
	qG = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[171])))
	qH = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(qH)+72))
	if i8 == 0 {
		goto eK
	}
	qI = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, aj, i7)
	a = m.M
	aX = qI
eL:
	if aX != 0 {
		goto eI
	}
	i9 = aj
	goto dv
eK:
	qJ = m.Env.PyObject_GetAttr(m, aj, i7)
	a = m.M
	aX = qJ
	goto eL
eJ:
	jd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jd {
		goto bB
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = je
	if je != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bB:
	jf = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jf {
		goto bC
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jg
	if jg != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bC:
	jh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jh {
		goto bD
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ji
	if ji != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bD:
	qL = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[139])))
	qM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(qM)+72))
	if jk == 0 {
		goto eM
	}
	qN = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, l1, jj)
	a = m.M
	ak = qN
eN:
	if ak != 0 {
		goto eO
	}
	bv = 1413
	bw = c
	bx = s
	goto f
eM:
	qO = m.Env.PyObject_GetAttr(m, l1, jj)
	a = m.M
	ak = qO
	goto eN
eO:
	qP = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[140])))
	qQ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(qQ)+76))
	if jm == 0 {
		goto eP
	}
	qR = m.G10
	qS = m.T0[jm].(func(*base.Module, int32, int32, int32) int32)(m, ak, jl, qR)
	a = m.M
	jn = qS
eQ:
	if 0 <= jn {
		goto eR
	}
	cu = ak
	cv = 1413
	cw = c
	cx = s
	goto Y
eP:
	qT = m.G10
	qU = m.Env.PyObject_SetAttr(m, ak, jl, qT)
	a = m.M
	jn = qU
	goto eQ
eR:
	jo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jo {
		goto bE
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jp
	if jp != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bE:
	jq = m.G5
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < jr {
		by = jq
		bz = c
		bA = s
		goto V
	}
	js = m.G5
	*(*int32)(unsafe.Add(a, uint32(js))) = jr + 1
	by = js
	bz = c
	bA = s
	goto V
bQ:
	di = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < ll {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = ll + 1
eS:
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)+20))
	if bQ != 0 {
		goto eT
	}
	dj = 0
bF:
	ay = di
	az = dj
	dk = ax
	goto bR
eT:
	lm = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lm {
		dj = bQ
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lm + 1
	dj = bQ
	goto bF
bS:
	qZ = m.Env.PyObject_GetAttr(m, l1, lo)
	a = m.M
	z = qZ
	goto bT
aa:
	lI = *(*int32)(unsafe.Add(a, uint32(bt)+92))
	cp = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lI))) = dk
	if cp == 0 {
		goto Q
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < lJ {
		goto Q
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lK
	if lK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
Q:
	if ay == 0 {
		goto R
	}
	lL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lL {
		goto R
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lM
	if lM != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
R:
	if az == 0 {
		goto S
	}
	lN = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lN {
		goto S
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = lO
	if lO != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
S:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cq == 0 {
		goto T
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lP {
		goto T
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lQ
	if lQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
T:
	lR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lR
	cr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cr == lR {
		goto U
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lS {
		goto U
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lT
	if lT != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
U:
	lU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lU
	cs = 1413
	ct = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ct == lU {
		bR = z
		bS = cs
		goto l
	}
	lV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lV {
		bR = z
		bS = cs
		goto l
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lW
	if lW != 0 {
		bR = z
		bS = cs
		goto l
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	bR = z
	bS = cs
	goto l
bU:
	q4 = m.G10
	q5 = m.Env.PyObject_SetAttr(m, z, lq, q4)
	a = m.M
	ls = q5
	goto bV
}
