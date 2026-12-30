//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p38"
	"unsafe"
)

func Fn3504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aF, kZ, b, dZ, d0, k0, k1, d, d1, d2, k2, k3, k4, k5, d3, k6 int32
	var k7, cA, D, aG, k8, k9, d4, la, lb, J, aH, lc, a7, d5, ld, le int32
	var lf, cB, a8, lg, lh, aI, d6, d7, d8, li, lj, bD, cC, d9, ea, eb int32
	var ec, ed, a9, cD, ee, aJ, ef, eg, eh, ei, ej, ek, bE, el, em, lk int32
	var en, eo, ll, cE, lm, ba, ep, eq, ln, lo, lp, lq, lr, er, K, ls int32
	var es, lt, et, lu, lv, v, lw, aK, bb, eu, ev, ew, ex, lx, ly, i int32
	var ey, cF, ez, eA, eB, bc, lz, lA, eC, lB, lC, lD, lE, eD, lF, lG int32
	var eE, lH, eF, eG, eH, eI, am, eJ, lI, eK, lJ, lK, cG, cH, eL, eM int32
	var lL, bF, bG, cI, cJ, bd, lM, eN, eO, cK, eP, eQ, be, lN, L, aL int32
	var aa, bH, lO, e, eR, eS, eT, aM, eU, eV, lP, bf, lQ, lR, cL, lS int32
	var lT, lU, lV, eW, eX, lW, cM, eY, lX, lY, eZ, e0, e1, N, lZ, l2 int32
	var l3, l4, l5, cN, e2, e3, e4, e5, l6, bg, l7, l8, cO, l9, ma, mb int32
	var mc, O, md, me, mf, mg, mh, cP, e6, e7, e8, e9, mi, ab, mj, cQ int32
	var an, mk, fa, cR, fb, cS, fc, ml, ac, f, g, fd, fe, mm, cT, mn int32
	var bh, ff, fg, mo, mp, mq, cU, ad, mr, ms, bI, bJ, fh, fi, fj, fk int32
	var bi, aN, fl, fm, aO, fn, fo, fp, fq, fr, fs, ft, fu, cV, fv, fw int32
	var fx, bK, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, bL int32
	var fL, fM, fN, bM, fO, fP, cW, cX, mt, ao, ae, mu, fQ, mv, mw, mx int32
	var my, mz, cY, fR, cZ, fS, mA, fT, c0, fU, mB, mC, c1, fV, fW, bN int32
	var fX, fY, fZ, bO, f0, f1, f2, f3, f4, f5, f6, bP, f7, f8, f9, ga int32
	var bQ, gb, gc, aP, c2, c3, c4, c5, mD, mE, c, aQ, c6, aR, mF, c7 int32
	var ap, mG, gd, c8, ge, c9, gf, mH, aS, P, Q, da, gg, mI, af, gh int32
	var mJ, mK, bR, gi, gj, gk, gl, gm, gn, mL, db, mM, bj, gp, gq, mN int32
	var mO, mP, gr, E, mQ, gs, mR, gt, mS, mT, aq, bS, gu, gv, gw, gx int32
	var gy, gz, mU, mV, mW, mX, j, dc, gA, gB, gC, gD, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, bk, mY, dd, ar, mZ, gM, de, df, gN, r, gO, bT int32
	var gP, gQ, gR, bU, gS, gT, gU, bV, gV, gW, gX, gY, m0, as, ag, m1 int32
	var gZ, m2, m3, m4, m5, m6, dg, g0, g1, dh, m7, g2, di, g3, m8, m9 int32
	var dj, na, g4, at, ah, nb, g5, nc, nd, ne, nf, ng, dk, g6, g7, dl int32
	var nh, g8, dm, g9, ni, nj, dn, nk, ha, au, ai, nl, hb, nm, nn, no int32
	var np, nq, do, hc, hd, dp, nr, he, dq, hf, ns, nt, dr, hg, aT, hh int32
	var hi, nu, ds, nv, bl, hj, hk, nw, nx, ny, hl, k, nz, bW, bX, nA int32
	var nB, nC, hm, F, nD, bY, nE, nF, nG, hn, aj, ho, nH, nI, hp, nJ int32
	var nK, hq, hr, hs, ht, hu, bm, hv, hw, hx, hy, nL, nM, dt, du, hz int32
	var hA, hB, hC, bn, aU, hD, hE, nN, hF, hG, hH, hI, hJ, hK, bo, bZ int32
	var hL, hM, hN, dv, hO, nO, av, s, t, hP, hQ, nP, dw, nQ, bp, hR int32
	var hS, nR, nS, nT, dx, ak, nU, nV, b0, b1, hT, hU, hV, hW, bq, hX int32
	var aV, hY, aW, hZ, h0, h1, h2, h3, h4, h5, h6, h7, b2, h8, h9, ia int32
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, nW, dy, nX, b3, in int32
	var io, b4, ip, iq, ir, b5, is, it, aw, b6, iu, iv, iw, ix, nY, ax int32
	var al, nZ, iy, n0, n1, n2, n3, n4, dz, iz, dA, iA, n5, iB, dB, iC int32
	var n6, n7, dC, b7, n8, dD, n9, br, iD, iE, oa, ob, oc, iF, u, od int32
	var dE, b8, oe, of, og, iG, G, dF, oh, iH, oi, oj, ok, ol, om, on int32
	var oo, op, oq, or, os, b9, iI, ot, ou, ov, iJ, iK, H, dG, ow, iL int32
	var ox, oy, oz, oA, oB, oC, oD, oE, oF, oG, oH, ca, R, dH, oI, oJ int32
	var oK, iM, oL, oM, oN, iN, dI, dJ, dK, dL, iO, bs, iP, iQ, iR, iS int32
	var iT, iU, oO, oP, dM, dN, iV, iW, iX, iY, iZ, aX, bt, i0, oQ, i1 int32
	var i2, i3, i4, i5, i6, bu, cb, i7, i8, i9, ja, jb, jc, cc, cd, ce int32
	var cf, ay, az, aA, aB, aC, jd, cg, je, jf, jg, jh, bv, ji, jj, oR int32
	var ch, jk, oS, oT, oU, jl, dO, oV, jm, oW, oX, oY, oZ, o0, o1, o2 int32
	var o3, o4, o5, o6, ci, I, dP, o7, jn, o8, o9, pa, pb, pc, pd, pe int32
	var pf, pg, ph, pi, cj, S, dQ, pj, aY, pk, pl, jo, pm, pn, po, jp int32
	var dR, dS, dT, dU, jq, bw, jr, js, jt, ju, jv, jw, aD, pp, pq, pr int32
	var ck, cl, jx, jy, jz, jA, jB, aZ, bx, jC, a0, jD, jE, jF, jG, jH int32
	var jI, dV, jJ, cm, jK, jL, a1, a2, jM, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, jV, T, U, V, by, cn, jW, jX, jY, jZ, j0, j1, co, j2, j3 int32
	var j4, W, cp, ps, j5, j6, dW, j7, bz, j8, dX, j9, bA, bB, ka, kb int32
	var kc, kd, cq, ke, kf, kg, kh, ki, kj, a3, cr, cs, pt, pu, ct, kk int32
	var kl, km, kn, ko, kp, dY, aE, kq, cu, kr, ks, kt, ku, kv, kw, kx int32
	var cv, ky, w, x, y, bC, kz, a4, h, l, z, n, A, B, C, o int32
	var p, q, cw, kA, kB, kC, kD, cx, kE, kF, cy, kG, kH, cz, kI, kJ int32
	var kK, kL, kM, kN, kO, kP, kQ, kR, kS, a5, X, Y, Z, a6, kT, kU int32
	var kV, kW, kX, kY int32
	_, _ = lD, pu
	aF = 0
	kZ = m.G0
	b = kZ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aF
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dZ {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dZ + 1
cc:
	d0 = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	d = m.Env.PyObject_VectorcallMethod(m, k1, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d1 {
		goto aL
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d2
	if d2 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aL:
	if d != 0 {
		goto cd
	}
	kz = 338
ce:
	a4 = 0
	h = b
	l = a4
	z = d
	n = 0
	A = kz
	B = a4
	C = a4
	o = a4
	p = a4
	q = a4
d:
	cw = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if cw == 0 {
		goto x
	}
	kA = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kA {
		goto x
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kB
	if kB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
x:
	if l == 0 {
		goto y
	}
	kC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < kC {
		goto y
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = kD
	if kD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if cx == 0 {
		goto z
	}
	kE = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kE {
		goto z
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kF
	if kF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
z:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if cy == 0 {
		goto A
	}
	kG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kG {
		goto A
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kH
	if kH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
A:
	cz = *(*int32)(unsafe.Add(a, uint32(h)+64))
	if cz == 0 {
		goto B
	}
	kI = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kI {
		goto B
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = kJ
	if kJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
B:
	if q == 0 {
		goto C
	}
	kK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kK {
		goto C
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kL
	if kL != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if p == 0 {
		goto D
	}
	kM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kM {
		goto D
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kN
	if kN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if o == 0 {
		goto E
	}
	kO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kO {
		goto E
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kP
	if kP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	if n == 0 {
		goto F
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kQ {
		goto F
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kR
	if kR != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
F:
	kS = m.G1
	Fn3370(m, kS+63767, A, kS+3301)
	a = m.M
	a5 = h
	X = z
	Y = B
	Z = C
	a6 = 0
j:
	if X == 0 {
		goto G
	}
	kT = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kT {
		goto G
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kU
	if kU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
G:
	if Y == 0 {
		goto H
	}
	kV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kV {
		goto H
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kW
	if kW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	if Z == 0 {
		goto I
	}
	kX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kX {
		goto I
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kY
	if kY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	m.G0 = a5 + 80
	return a6
cd:
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[2])))
	k4 = m.Env.PyObject_GetOptionalAttr(m, l0, k3, b+16)
	a = m.M
	if k4 != 0 {
		goto cf
	}
	k5 = m.G5
	d3 = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < d3 {
		goto cg
	}
	k6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(k6))) = d3 + 1
cg:
	k7 = m.G5
	D = k7
ch:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[3])))
	d4 = m.Env.PySequence_Contains(m, d, k9)
	a = m.M
	if aG <= d4 {
		goto ci
	}
	w = aG
	x = 340
	y = D
b:
	bC = 0
	h = b
	l = bC
	z = d
	n = w
	A = x
	B = y
	C = bC
	o = bC
	p = bC
	q = bC
	goto d
cf:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	if cA != 0 {
		D = cA
		goto ch
	}
	kz = 339
	goto ce
ci:
	if d4 != 1 {
		goto cj
	}
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[4])))
	J = Fn3367(m, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aH = 341
	if J == 0 {
		w = aG
		x = aH
		y = D
		goto b
	}
	lc = m.G1
	a7 = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if a7 != 0 {
		goto ck
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	w = d5
	x = aH
	y = D
	goto b
cj:
	lk = m.G5
	if D != lk {
		c = D
		aQ = 0
		goto aM
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = en
	eo = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[5])))
	cE = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[6])))
	lm = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, ll, cE, lm)
	a = m.M
	if ba == en {
		goto cl
	}
	ep = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ep {
		K = ba
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = ep + 1
	K = ba
aN:
	ls = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[7])))
	lt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	et = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if et == 0 {
		goto cm
	}
	lu = m.T0[et].(func(*base.Module, int32, int32) int32)(m, K, es)
	a = m.M
	v = lu
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	lw = m.G5
	aK = 345
	if v != 0 {
		goto co
	}
	bb = 0
	h = b
	l = K
	z = d
	n = bb
	A = aK
	B = lw
	C = bb
	o = bb
	p = bb
	q = bb
	goto d
ck:
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[8])))
	le = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	lf = m.G26
	if le != lf {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	a8 = a7
cq:
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[9])))
	aI = m.Env.PyUnicode_Concat(m, lh, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aI
	if aI == 0 {
		w = aG
		x = aH
		y = D
		goto b
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < d6 {
		goto aO
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = d7
	if d7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aO:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d8
	li = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lj = m.G27
	if li == lj {
		goto cr
	}
	ed = b + 20
	a9 = J
	cD = d8
	ee = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI
	aJ = Fn3379(m, a9, ed, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	Fn3355(m, cD)
	a = m.M
	ef = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ef {
		goto aP
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eg
	if eg != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aP:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ei {
		goto aQ
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ej
	if ej != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aQ:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ek
	if aJ == ek {
		w = eh
		x = aH
		y = D
		goto b
	}
	bE = 0
	Fn3418(m, aJ, bE, bE, bE)
	a = m.M
	el = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < el {
		goto aR
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = em
	if em != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	w = bE
	x = aH
	y = D
	goto b
cp:
	cB = Fn3505(m, a7, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	if cB == 0 {
		w = aG
		x = aH
		y = D
		goto b
	}
	a8 = cB
	goto cq
cr:
	bD = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < d9 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = d9 + 1
ct:
	ea = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ea {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = ea + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	eb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eb {
		goto aS
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ec
	if ec != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aS:
	ed = b + 16
	a9 = bD
	cD = cC
	ee = 2
	goto cs
aT:
	w = 0
	x = 345
	y = ky
	goto b
aM:
	c6 = b + 12
	aR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mF = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	c7 = mF
cv:
	ap = *(*int32)(unsafe.Add(a, uint32(c7)))
	if ap == 0 {
		goto cw
	}
	mG = m.G5
	if ap != mG {
		goto cx
	}
cw:
	gd = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if gd != 0 {
		c7 = gd
		goto cv
	}
	c8 = 0
	aS = c8
	P = c8
	Q = c8
cy:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = da
	gg = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = mI
	af = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	if af == da {
		goto cz
	}
	gh = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gh {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = gh + 1
cA:
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[12])))
	bR = m.Env.PyObject_Vectorcall(m, mK, b+20, int32(-2147483647), af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gi {
		goto aU
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gj
	if gj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	if bR != 0 {
		goto cB
	}
cz:
	r = 358
e:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gO
	bT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bT == gO {
		goto J
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gP {
		goto J
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = gQ
	if gQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
J:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gR
	bU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bU == gR {
		goto K
	}
	gS = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < gS {
		goto K
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = gT
	if gT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
K:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gU
	bV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bV == gU {
		goto L
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gV {
		goto L
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gW
	if gW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
L:
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	m0 = m.G3
	if gY == gX {
		aE = r
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(m0)))
	if as == ag {
		goto c
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(m1)+84))
	if gZ&67108864 == 0 {
		goto cC
	}
	m2 = Fn3384(m, as, ag)
	a = m.M
	dj = m2
aV:
	if dj != 0 {
		goto c
	}
aW:
	na = m.G17
	g4 = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	if g4 == 0 {
		aE = r
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(na)))
	if at == ah {
		goto c
	}
	nb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(nb)+84))
	if g5&67108864 == 0 {
		goto cD
	}
	nc = Fn3384(m, at, ah)
	a = m.M
	dn = nc
aX:
	if dn != 0 {
		goto c
	}
aY:
	nk = m.G39
	ha = *(*int32)(unsafe.Add(a, uint32(aR)+88))
	if ha == 0 {
		aE = r
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(nk)))
	if au == ai {
		goto c
	}
	nl = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(nl)+84))
	if hb&67108864 == 0 {
		goto cE
	}
	nm = Fn3384(m, au, ai)
	a = m.M
	dr = nm
aZ:
	if dr == 0 {
		aE = r
		goto f
	}
c:
	hg = m.G1
	Fn3370(m, hg+63767, r, hg+3301)
	a = m.M
	Fn3371(m, aR, b+76, b+64, b+72)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hh {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = hh + 1
cF:
	hi = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[5])))
	ds = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[4])))
	nv = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, nu, ds, nv)
	a = m.M
	if bl == 0 {
		goto cG
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hj {
		k = bl
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = hj + 1
	k = bl
a0:
	nz = m.G1
	bW = 0
	bX = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if bX != 0 {
		goto cH
	}
	T = k
	U = 0
	V = bW
k:
	by = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	if T == cn {
		goto M
	}
	jW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jW {
		goto M
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jX
	if jX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
M:
	if U == 0 {
		goto N
	}
	jY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jY {
		goto N
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jZ
	if jZ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
N:
	if V == 0 {
		goto O
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < j0 {
		goto O
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = j1
	if j1 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
O:
	co = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if co == 0 {
		goto P
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < j2 {
		goto P
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = j3
	if j3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
P:
	j4 = *(*int32)(unsafe.Add(a, uint32(by)+92))
	W = *(*int32)(unsafe.Add(a, uint32(j4)))
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(j4))) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	if W == cp {
		goto cI
	}
	ps = m.G5
	if W != ps {
		goto cJ
	}
cI:
	if W == 0 {
		goto Q
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < j5 {
		goto Q
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = j6
	if j6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
Q:
	j9 = 0
	bA = j9
	bB = j9
	ka = cp
cK:
	Fn3371(m, by, b+56, b+52, b+48)
	a = m.M
	kb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kb {
		goto a1
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kc
	if kc != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
a1:
	kd = *(*int32)(unsafe.Add(a, uint32(by)+92))
	cq = *(*int32)(unsafe.Add(a, uint32(kd)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = ka
	if cq == 0 {
		goto R
	}
	ke = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ke {
		goto R
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = kf
	if kf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
R:
	if bA == 0 {
		goto S
	}
	kg = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kg {
		goto S
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = kh
	if kh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
S:
	if bB == 0 {
		goto T
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ki {
		goto T
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kj
	if kj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
T:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cs == 0 {
		goto a2
	}
	pt = *(*int32)(unsafe.Add(a, uint32(cs)+20))
	if pt == a3 {
		goto a2
	}
	pu = m.Env.PyException_SetTraceback(m, cs, a3)
	a = m.M
a2:
	ct = *(*int32)(unsafe.Add(a, uint32(by)+88))
	*(*int32)(unsafe.Add(a, uint32(by)+88)) = cs
	if ct == 0 {
		goto U
	}
	kk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kk {
		goto U
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = kl
	if kl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
U:
	if cr == 0 {
		goto V
	}
	km = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < km {
		goto V
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = kn
	if kn != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
V:
	if a3 == 0 {
		goto W
	}
	ko = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ko {
		goto W
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kp
	if kp != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
W:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dY
	aE = 361
f:
	kq = *(*int32)(unsafe.Add(a, uint32(aR)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kq))) = aS
	if cu == 0 {
		goto X
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kr {
		goto X
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ks
	if ks != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
X:
	if P == 0 {
		goto Y
	}
	kt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < kt {
		goto Y
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ku
	if ku != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	kv = 0
	if Q == kv {
		goto Z
	}
	kw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kw {
		goto Z
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kx
	if kx != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	cv = 0
	h = b
	l = cv
	z = d
	n = kv
	A = aE
	B = c
	C = aQ
	o = cv
	p = cv
	q = cv
	goto d
cl:
	eq = m.Env.PyErr_Occurred(m)
	a = m.M
	if eq == 0 {
		goto cL
	}
	ln = m.G13
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.G5
	lq = m.Env.PyErr_GivenExceptionMatches(m, eq, lo)
	a = m.M
	if lq == 0 {
		ky = lp
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	lr = m.G5
	er = Fn3383(m, cE)
	a = m.M
	if er == 0 {
		ky = lr
		goto aT
	}
	K = er
	goto aN
cm:
	lv = m.Env.PyObject_GetAttr(m, K, es)
	a = m.M
	v = lv
	goto cn
co:
	eu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eu {
		goto a3
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ev
	if ev != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a3:
	ew = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ew {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ew + 1
cM:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ex
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	i = m.Env.PyObject_VectorcallMethod(m, ly, b+16, int32(-2147483647), ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	ey = *(*int32)(unsafe.Add(a, uint32(v)))
	if ey < 1073741824 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
aa:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	lz = m.G5
	if i == bc {
		w = bc
		x = aK
		y = lz
		goto b
	}
	lA = m.G5
	if i != lA {
		goto cO
	}
	eC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eC + 19817
	lB = m.G4
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, eC+122409, b)
	a = m.M
	lE = m.G5
	w = bc
	x = aK
	y = lE
	goto b
cN:
	cF = ey + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cF
	if cF == 0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	eA = cF
cQ:
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto aa
cP:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ez = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ez {
		goto aa
	}
	eA = ez
	goto cQ
cO:
	eD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lF = m.G9
	lG = m.G1
	if eD == lF {
		goto cR
	}
	eE = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[14])))
	lH = m.G33
	if eD != lH {
		goto cS
	}
cR:
	eF = m.Env.PyDict_Size(m, i)
	a = m.M
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	if eG <= 1073741823 {
		goto cT
	}
	cI = eF
	cJ = 1
	bd = i
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bd
	lM = m.G5
	if bd == 0 {
		w = bc
		x = aK
		y = lM
		goto b
	}
	eN = cI
	eO = cJ
	cK = bd
cU:
	eP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eP {
		goto a5
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eQ
	if eQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cK
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	lN = m.G5
	L = lN
	aL = cK
	aa = be
a6:
	bH = 0
	lO = Fn3506(m, aL, eN, b+60, b+68, b+72, eO)
	a = m.M
	switch lO + 1 {
	case 0:
		h = b
		l = bH
		z = d
		n = be
		A = aK
		B = L
		C = aa
		o = bH
		p = bH
		q = bH
		goto d
	case 1:
		goto cV
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eR {
		goto a7
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = eS
	if eS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
a7:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT
	aM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == eT {
		goto ab
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eU {
		goto ab
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eV
	if eV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	lP = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[15])))
	lQ = m.G5
	if bf != lQ {
		goto cW
	}
	lR = m.G5
	if e != lR {
		goto l
	}
a:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = e
	aL = mE
	aa = aM
	goto a6
a8:
	eN = 0
	eO = eI
	cK = am
	goto cU
cS:
	if eE == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	eI = 0
	am = m.Env.PyObject_VectorcallMethod(m, eE, b+16, int32(-2147483647), eI)
	a = m.M
	if am != 0 {
		goto cY
	}
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eJ
	lI = m.G5
	w = eJ
	x = aK
	y = lI
	goto b
cT:
	eH = 1
	*(*int32)(unsafe.Add(a, uint32(i))) = eG + eH
	cI = eF
	cJ = eH
	bd = i
	goto a4
m:
	cI = bF
	cJ = 0
	bd = bG
	goto a4
cX:
	lL = m.Env.PyObject_GetIter(m, i)
	a = m.M
	bF = 0
	bG = lL
	goto m
cY:
	eK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	lJ = m.G29
	if eK == lJ {
		goto a8
	}
	lK = m.G28
	if eK == lK {
		goto a8
	}
	cG = m.Env.PyObject_GetIter(m, am)
	a = m.M
	cH = 0
	eL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eL {
		bF = cH
		bG = cG
		goto m
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eM
	if eM != 0 {
		bF = cH
		bG = cG
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	bF = cH
	bG = cG
	goto m
n:
	a5 = b
	X = d
	Y = e
	Z = aM
	a6 = e
	goto j
a9:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = e
	aL = mD
	aa = aM
	goto a6
ac:
	c5 = 0
	h = b
	l = c5
	z = d
	n = c2
	A = c3
	B = e
	C = aM
	o = c4
	p = c5
	q = c5
	goto d
g:
	c2 = be
	c3 = aP
	c4 = 0
	goto ac
ba:
	if e5 != 0 {
		goto a
	}
	l6 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[16])))
	l7 = m.G5
	if bg != l7 {
		goto cZ
	}
	l8 = m.G5
	if e == l8 {
		goto a
	}
ad:
	O = m.Env.PyObject_RichCompare(m, e, bg, int32(2))
	a = m.M
	if O != 0 {
		goto c0
	}
	aP = 347
	goto g
l:
	N = m.Env.PyObject_RichCompare(m, e, bf, int32(2))
	a = m.M
	if N != 0 {
		goto c1
	}
	aP = 346
	goto g
cV:
	eW = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eW {
		goto bb
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eX
	if eX != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	lW = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[15])))
	eY = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < eY {
		eZ = cM
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = eY + 1
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[15])))
	eZ = lY
c2:
	e0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < e0 {
		goto bc
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e1
	if e1 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bc:
	c = eZ
	aQ = aa
	goto aM
cW:
	cL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lS = m.G25
	if cL == lS {
		goto l
	}
	lT = m.G24
	if cL != lT {
		goto c3
	}
	if e == bf {
		goto a
	}
	goto l
c3:
	lU = m.G26
	if cL != lU {
		goto l
	}
	if e == bf {
		goto a
	}
	lV = m.Env.PyUnicode_Equal(m, e, bf)
	a = m.M
	e5 = base.B2i32(lV != 0)
	goto ba
c1:
	lZ = m.G22
	if N == lZ {
		goto bd
	}
	l2 = m.G21
	if N == l2 {
		goto bd
	}
	l3 = m.G5
	if N != l3 {
		goto c4
	}
bd:
	l4 = m.G22
	cN = base.B2i32(N == l4)
c5:
	e2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e2 {
		goto be
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e3
	if e3 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
be:
	e4 = 0
	if e4 <= cN {
		e5 = cN
		goto ba
	}
	c2 = 0
	c3 = 346
	c4 = e4
	goto ac
c4:
	l5 = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	cN = l5
	goto c5
bf:
	if e9 != 0 {
		goto a
	}
	mi = m.G5
	if aM == mi {
		goto a
	}
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mj = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	cQ = mj
c6:
	an = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if an == 0 {
		goto c7
	}
	mk = m.G5
	if an != mk {
		goto c8
	}
c7:
	fa = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	if fa != 0 {
		cQ = fa
		goto c6
	}
	cR = 0
	ac = cR
	f = cR
	g = cR
c9:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fd
	fe = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[5])))
	cT = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[17])))
	mn = *(*int32)(unsafe.Add(a, uint32(cT)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, mm, cT, mn)
	a = m.M
	if bh == fd {
		goto da
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ff {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = ff + 1
db:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	ad = bh
dc:
	mr = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ms = m.G27
	if mr == ms {
		goto dd
	}
	bi = ad
	aN = 0
	fl = -2147483646
	fm = b + 20
de:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN
	aO = Fn3379(m, bi, fm, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	if aN == 0 {
		goto ae
	}
	fn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fn {
		goto ae
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fo
	if fo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	fp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fp {
		goto bg
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fq
	if fq != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bg:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fr
	if aO == fr {
		goto df
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fs {
		goto bh
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ft
	if ft != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if aO != l0 {
		goto dg
	}
	fu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fu {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fu + 1
dh:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	fv = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fv {
		goto bi
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = fw
	if fw != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bi:
	fx = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = ac
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fy
	if bK == fy {
		goto af
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fz {
		goto af
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fA
	if fA != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
af:
	if f == 0 {
		goto ag
	}
	fB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fB {
		goto ag
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fC
	if fC != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ag:
	if g == 0 {
		goto n
	}
	fD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fD {
		goto n
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fE
	if fE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto n
cZ:
	cO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l9 = m.G25
	if cO == l9 {
		goto ad
	}
	ma = m.G24
	if cO != ma {
		goto di
	}
	if e == bg {
		goto a
	}
	goto ad
di:
	mb = m.G26
	if cO != mb {
		goto ad
	}
	if e == bg {
		goto a
	}
	mc = m.Env.PyUnicode_Equal(m, e, bg)
	a = m.M
	e9 = base.B2i32(mc != 0)
	goto bf
c0:
	md = m.G22
	if O == md {
		goto bj
	}
	me = m.G21
	if O == me {
		goto bj
	}
	mf = m.G5
	if O != mf {
		goto dj
	}
bj:
	mg = m.G22
	cP = base.B2i32(O == mg)
dk:
	e6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e6 {
		goto bk
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e7
	if e7 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bk:
	e8 = 0
	if e8 <= cP {
		e9 = cP
		goto bf
	}
	c2 = 0
	c3 = 347
	c4 = e8
	goto ac
dj:
	mh = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	cP = mh
	goto dk
c8:
	fb = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fb {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fb + 1
dl:
	cS = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fc {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = fc + 1
dm:
	ml = m.Env.PyException_GetTraceback(m, an)
	a = m.M
	ac = an
	f = cS
	g = ml
	goto c9
h:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fN
	bM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bM == fN {
		goto ah
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fO {
		goto ah
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = fP
	if fP != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ah:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	mt = m.G4
	if cX == cW {
		goto o
	}
	ao = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(mt)))
	if ao != ae {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = 0
	bN = cX
do:
	fX = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < fX {
		goto ai
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = fY
	if fY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
ai:
	fZ = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bO = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = ac
	if bO == 0 {
		goto aj
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < f0 {
		goto aj
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = f1
	if f1 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aj:
	if f == 0 {
		goto ak
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f2 {
		goto ak
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f3
	if f3 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ak:
	if g == 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < f4 {
		goto a
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = f5
	if f5 != 0 {
		goto a
	}
	goto a9
da:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto dp
	}
	mo = m.G13
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, fg, mp)
	a = m.M
	if mq == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	cU = Fn3383(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cU
	if cU == 0 {
		goto h
	}
	ad = cU
	goto dc
dd:
	bI = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fh {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fh + 1
dq:
	fi = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fi {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fi + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bJ
	fj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fj {
		goto bl
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fk
	if fk != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bl:
	bi = bJ
	aN = bI
	fl = 3
	fm = b + 16
	goto de
df:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bL == 0 {
		goto h
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fL {
		goto h
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = fM
	if fM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto h
dg:
	if f == 0 {
		goto al
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fF {
		goto al
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fG
	if fG != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	if ac == 0 {
		goto am
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fH {
		goto am
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fI
	if fI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
am:
	if g == 0 {
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fJ {
		goto a
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fK
	if fK != 0 {
		goto a
	}
	goto a9
o:
	f6 = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = ac
	if bP == 0 {
		goto an
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f7 {
		goto an
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f8
	if f8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
an:
	if f == 0 {
		goto ao
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f9 {
		goto ao
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ga
	if ga != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ao:
	bQ = 351
	if g == 0 {
		aP = bQ
		goto g
	}
	gb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gb {
		aP = bQ
		goto g
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gc
	if gc != 0 {
		aP = bQ
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aP = bQ
	goto g
dn:
	mu = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(mu)+84))
	if fQ&67108864 == 0 {
		goto ds
	}
	mv = Fn3384(m, ao, ae)
	a = m.M
	c1 = mv
bm:
	if c1 == 0 {
		goto o
	}
bn:
	fV = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = fW
	if fV == fW {
		goto ai
	}
	bN = fV
	goto do
ds:
	mw = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+84))
	if -1 < mx {
		goto p
	}
	if -1 < fQ {
		goto p
	}
	my = *(*int32)(unsafe.Add(a, uint32(ao)+84))
	if my&1073741824 == 0 {
		goto p
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+87)))
	if mz&64 == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(ao)+172))
	if cY == 0 {
		goto dt
	}
	fR = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if fR < 1 {
		goto o
	}
	cZ = cY + 16
	fS = fR
du:
	mA = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if mA == ae {
		goto bn
	}
	fT = fS + -1
	if fT == 0 {
		goto o
	}
	cZ = cZ + 4
	fS = fT
	goto du
p:
	mC = m.Env.PyErr_GivenExceptionMatches(m, ao, ae)
	a = m.M
	c1 = mC
	goto bm
dt:
	c0 = ao
dv:
	if c0 == 0 {
		goto dw
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c0)+128))
	if fU != ae {
		c0 = fU
		goto dv
	}
	goto bn
dw:
	mB = m.G15
	c1 = base.B2i32(ae == mB)
	goto bm
cx:
	ge = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ge {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ge + 1
dx:
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gf {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gf + 1
dy:
	mH = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	aS = ap
	P = c9
	Q = mH
	goto cy
bo:
	jV = 0
	T = jV
	U = jV
	V = jU
	goto k
ap:
	jU = 0
	goto bo
bp:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hP
	hQ = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[5])))
	dw = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[17])))
	nQ = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, nP, dw, nQ)
	a = m.M
	if bp == hP {
		goto dz
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hR {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hR + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bp
	ak = bp
dB:
	nU = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	nV = m.G27
	if nU == nV {
		goto dC
	}
	bq = ak
	hX = b + 20
	aV = 0
	hY = -2147483646
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = Fn3379(m, bq, hX, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	if aV == 0 {
		goto aq
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hZ {
		goto aq
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = h0
	if h0 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < h1 {
		goto bq
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = h2
	if h2 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bq:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h3
	if aW == h3 {
		goto ar
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < h4 {
		goto br
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h5
	if h5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if aW != l0 {
		goto dE
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h6 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h6 + 1
dF:
	h7 = *(*int32)(unsafe.Add(a, uint32(bk)+92))
	b2 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = av
	if b2 == 0 {
		goto as
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < h8 {
		goto as
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = h9
	if h9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
as:
	if s == 0 {
		goto at
	}
	ia = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ia {
		goto at
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ib
	if ib != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
at:
	if t != 0 {
		goto dG
	}
	a5 = b
	X = d
	Y = c
	Z = j
	a6 = c
	goto j
dH:
	hN = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hN {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = hN + 1
dI:
	dv = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hO {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hO + 1
dJ:
	nO = m.Env.PyException_GetTraceback(m, ar)
	a = m.M
	av = ar
	s = dv
	t = nO
	goto bp
cB:
	gk = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gk {
		goto bs
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = gl
	if gl != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bs:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gm
	gn = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[5])))
	db = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[6])))
	mM = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bj = m.Env.X_PyDict_GetItem_KnownHash(m, mL, db, mM)
	a = m.M
	if bj == gm {
		goto dK
	}
	gp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gp {
		E = bj
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = gp + 1
	E = bj
bt:
	mQ = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[7])))
	mR = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if gt == 0 {
		goto dL
	}
	mS = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, E, gs)
	a = m.M
	aq = mS
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	bS = *(*int32)(unsafe.Add(a, uint32(E)))
	if aq == 0 {
		goto dN
	}
	if 1073741823 < bS {
		goto bu
	}
	gu = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gu
	if gu != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bu:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+52))
	gy = *(*int32)(unsafe.Add(a, uint32(gw)+56))
	if gy == gv {
		goto bv
	}
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+4))
	if gz == 0 {
		goto bv
	}
	mU = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, aq, c)
	a = m.M
	j = mU
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	if j != 0 {
		goto dO
	}
	r = 359
	goto e
dK:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq == 0 {
		goto bx
	}
	mN = m.G13
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, gq, mO)
	a = m.M
	if mP != 0 {
		goto dP
	}
	r = 359
	goto e
bx:
	gr = Fn3383(m, db)
	a = m.M
	if gr != 0 {
		E = gr
		goto bt
	}
	r = 359
	goto e
dP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bx
dL:
	mT = m.Env.PyObject_GetAttr(m, E, gs)
	a = m.M
	aq = mT
	goto dM
dN:
	df = 359
	if 1073741823 < bS {
		r = df
		goto e
	}
	gN = bS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gN
	if gN != 0 {
		r = df
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	r = df
	goto e
bv:
	if gx == 0 {
		goto dQ
	}
	mV = *(*int32)(unsafe.Add(a, uint32(gx)+12))
	if mV != 0 {
		mW = Fn3507(m, aq, c)
		a = m.M
		j = mW
		goto bw
	}
dQ:
	mX = Fn3508(m, aq, c)
	a = m.M
	j = mX
	goto bw
dO:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+64))
	gA = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gA {
		goto by
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = gB
	if gB != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
by:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gC
	if aQ == gC {
		goto au
	}
	gD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gD {
		goto au
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gE
	if gE != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
au:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gF
	if P == gF {
		goto av
	}
	gG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gG {
		goto av
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gH
	if gH != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	if aS == 0 {
		goto aw
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < gI {
		goto aw
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = gJ
	if gJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aw:
	if Q == 0 {
		goto ax
	}
	gK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gK {
		goto ax
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gL
	if gL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ax:
	bk = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(bk)+92))
	dd = mY
dR:
	ar = *(*int32)(unsafe.Add(a, uint32(dd)))
	if ar == 0 {
		goto dS
	}
	mZ = m.G5
	if ar != mZ {
		goto dH
	}
dS:
	gM = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	if gM != 0 {
		dd = gM
		goto dR
	}
	de = 0
	av = de
	s = de
	t = de
	goto bp
cC:
	m3 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+84))
	if -1 < m4 {
		goto q
	}
	if -1 < gZ {
		goto q
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(as)+84))
	if m5&1073741824 == 0 {
		goto q
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+87)))
	if m6&64 == 0 {
		goto q
	}
	dg = *(*int32)(unsafe.Add(a, uint32(as)+172))
	if dg == 0 {
		goto dT
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(dg)+8))
	if g0 < 1 {
		goto aW
	}
	g1 = g0
	dh = dg + 16
dU:
	m7 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if m7 == ag {
		goto c
	}
	g2 = g1 + -1
	if g2 == 0 {
		goto aW
	}
	g1 = g2
	dh = dh + 4
	goto dU
q:
	m9 = m.Env.PyErr_GivenExceptionMatches(m, as, ag)
	a = m.M
	dj = m9
	goto aV
dT:
	di = as
dV:
	if di == 0 {
		goto dW
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(di)+128))
	if g3 != ag {
		di = g3
		goto dV
	}
	goto c
dW:
	m8 = m.G15
	dj = base.B2i32(ag == m8)
	goto aV
cD:
	nd = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+84))
	if -1 < ne {
		goto r
	}
	if -1 < g5 {
		goto r
	}
	nf = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if nf&1073741824 == 0 {
		goto r
	}
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+87)))
	if ng&64 == 0 {
		goto r
	}
	dk = *(*int32)(unsafe.Add(a, uint32(at)+172))
	if dk == 0 {
		goto dX
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	if g6 < 1 {
		goto aY
	}
	g7 = g6
	dl = dk + 16
dY:
	nh = *(*int32)(unsafe.Add(a, uint32(dl)))
	if nh == ah {
		goto c
	}
	g8 = g7 + -1
	if g8 == 0 {
		goto aY
	}
	g7 = g8
	dl = dl + 4
	goto dY
r:
	nj = m.Env.PyErr_GivenExceptionMatches(m, at, ah)
	a = m.M
	dn = nj
	goto aX
dX:
	dm = at
dZ:
	if dm == 0 {
		goto d0
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(dm)+128))
	if g9 != ah {
		dm = g9
		goto dZ
	}
	goto c
d0:
	ni = m.G15
	dn = base.B2i32(ah == ni)
	goto aX
cE:
	nn = *(*int32)(unsafe.Add(a, uint32(au)+4))
	no = *(*int32)(unsafe.Add(a, uint32(nn)+84))
	if -1 < no {
		goto s
	}
	if -1 < hb {
		goto s
	}
	np = *(*int32)(unsafe.Add(a, uint32(au)+84))
	if np&1073741824 == 0 {
		goto s
	}
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+87)))
	if nq&64 == 0 {
		goto s
	}
	do = *(*int32)(unsafe.Add(a, uint32(au)+172))
	if do == 0 {
		goto d1
	}
	hc = *(*int32)(unsafe.Add(a, uint32(do)+8))
	if hc < 1 {
		aE = r
		goto f
	}
	hd = hc
	dp = do + 16
d2:
	nr = *(*int32)(unsafe.Add(a, uint32(dp)))
	if nr == ai {
		goto c
	}
	he = hd + -1
	if he == 0 {
		aE = r
		goto f
	}
	hd = he
	dp = dp + 4
	goto d2
s:
	nt = m.Env.PyErr_GivenExceptionMatches(m, au, ai)
	a = m.M
	dr = nt
	goto aZ
d1:
	dq = au
d3:
	if dq == 0 {
		goto d4
	}
	hf = *(*int32)(unsafe.Add(a, uint32(dq)+128))
	if hf != ai {
		dq = hf
		goto d3
	}
	goto c
d4:
	ns = m.G15
	dr = base.B2i32(ai == ns)
	goto aZ
cG:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto d5
	}
	nw = m.G13
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = m.Env.PyErr_GivenExceptionMatches(m, hk, nx)
	a = m.M
	if ny == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	hl = Fn3383(m, ds)
	a = m.M
	if hl == 0 {
		goto ap
	}
	k = hl
	goto a0
cH:
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[8])))
	nB = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	nC = m.G26
	if nB == nC {
		F = bX
		goto bz
	}
	hm = Fn3505(m, bX, nA)
	a = m.M
	if hm != 0 {
		F = hm
		goto bz
	}
	T = k
	U = 0
	V = bW
	goto k
bz:
	nD = m.G1
	bY = m.Env.PyObject_Str(m, aT)
	a = m.M
	if bY == 0 {
		T = k
		U = F
		V = bW
		goto k
	}
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[8])))
	nF = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	nG = m.G26
	if nF == nG {
		aj = bY
		goto d6
	}
	hn = Fn3505(m, bY, nE)
	a = m.M
	if hn == 0 {
		T = k
		U = F
		V = bW
		goto k
	}
	aj = hn
d6:
	ho = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	hp = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj
	nJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	nK = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	hr = 25
	hs = 31
	ht = 2
	hu = 7
	bm = Fn3509(m, b+16, 4, nJ+nK+15, hq<<(uint(hr)%32)>>(uint(hs)%32)+int32(uint32(hq)>>(uint(ht)%32))&hu|(hp<<(uint(hr)%32)>>(uint(hs)%32)+int32(uint32(hp)>>(uint(ht)%32))&hu))
	a = m.M
	if bm == 0 {
		T = k
		U = F
		V = aj
		goto k
	}
	hv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hv {
		goto bA
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hw
	if hw != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bA:
	hx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hx {
		goto bB
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hy
	if hy != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bB:
	nL = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nM = m.G27
	if nL == nM {
		goto d7
	}
	bn = k
	aU = 0
	hD = -2147483647
	hE = c6
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	nN = Fn3379(m, bn, hE, hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nN
	if aU == 0 {
		goto ay
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hF {
		goto ay
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hG
	if hG != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ay:
	hH = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < hH {
		goto bC
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = hI
	if hI != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bC:
	hJ = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hJ {
		goto bD
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hK
	if hK != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bD:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bo == 0 {
		goto ap
	}
	bZ = 0
	Fn3418(m, bo, bZ, bZ, bZ)
	a = m.M
	hL = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hL {
		goto bE
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hM
	if hM != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jU = bZ
	goto bo
d7:
	dt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	du = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hz {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hz + 1
d9:
	hA = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hA {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hA + 1
ea:
	hB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hB {
		goto bF
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hC
	if hC != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bF:
	bn = dt
	aU = du
	hD = 2
	hE = b + 8
	goto d8
bG:
	jT = 0
	h = b
	l = jT
	z = d
	n = jP
	A = jQ
	B = c
	C = j
	o = jR
	p = jS
	q = jT
	goto d
bH:
	jP = jM
	jQ = jN
	jR = jO
	jS = 0
	goto bG
i:
	jM = a1
	jN = a2
	jO = 0
	goto bH
bI:
	oR = m.G1
	ch = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if ch != 0 {
		goto eb
	}
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jk
	a1 = jk
	a2 = 370
	goto i
t:
	jd = *(*int32)(unsafe.Add(a, uint32(bk)+92))
	cg = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = av
	if cg == 0 {
		goto az
	}
	je = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < je {
		goto az
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jf
	if jf != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
az:
	if s == 0 {
		goto aA
	}
	jg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jg {
		goto aA
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jh
	if jh != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aA:
	bv = 0
	if t == bv {
		h = b
		l = ay
		z = d
		n = bv
		A = az
		B = c
		C = j
		o = aA
		p = aB
		q = aC
		goto d
	}
	ji = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ji {
		h = b
		l = ay
		z = d
		n = bv
		A = az
		B = c
		C = j
		o = aA
		p = aB
		q = aC
		goto d
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jj
	if jj != 0 {
		h = b
		l = ay
		z = d
		n = bv
		A = az
		B = c
		C = j
		o = aA
		p = aB
		q = aC
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = b
	l = ay
	z = d
	n = bv
	A = az
	B = c
	C = j
	o = aA
	p = aB
	q = aC
	goto d
u:
	ay = 0
	az = cc
	aA = cd
	aB = ce
	aC = cf
	goto t
v:
	jc = 0
	cc = 363
	cd = jc
	ce = jc
	cf = aw
	goto u
bJ:
	jb = 0
	cc = 366
	cd = jb
	ce = jb
	cf = aw
	goto u
bK:
	cc = dE
	cd = u
	ce = 0
	cf = aw
	goto u
aB:
	dG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ow = m.G26
	if dG != ow {
		goto ec
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < iL {
		R = l1
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = iL + 1
	R = l1
bL:
	dH = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = oK
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G
	iM = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	oL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	oM = *(*int32)(unsafe.Add(a, uint32(H)+8))
	oN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dI = 25
	dJ = 31
	dK = 2
	dL = 7
	iO = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bs = Fn3509(m, b+16, 6, oL+oM+oN+34, iN<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(iN)>>(uint(dK)%32))&dL|(iM<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(iM)>>(uint(dK)%32))&dL)|(iO<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(iO)>>(uint(dK)%32))&dL))
	a = m.M
	if bs != 0 {
		goto ed
	}
	ay = G
	az = dE
	aA = u
	aB = H
	aC = R
	goto t
ee:
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI == 0 {
		goto bM
	}
	ot = m.G13
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_GivenExceptionMatches(m, iI, ou)
	a = m.M
	if ov != 0 {
		goto ef
	}
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iJ
	a1 = iJ
	a2 = 369
	goto i
ar:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = io
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if b4 == io {
		goto aC
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ip {
		goto aC
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iq
	if iq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aC:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ir
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if b5 == ir {
		goto aD
	}
	is = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < is {
		goto aD
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = it
	if it != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aD:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if b6 == aw {
		goto aE
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iu {
		goto aE
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iv
	if iv != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aE:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(bk)+88))
	nY = m.G4
	if ix == iw {
		goto v
	}
	ax = *(*int32)(unsafe.Add(a, uint32(ix)+4))
	al = *(*int32)(unsafe.Add(a, uint32(nY)))
	if ax == al {
		goto aF
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nZ)+84))
	if iy&67108864 == 0 {
		goto eg
	}
	n0 = Fn3384(m, ax, al)
	a = m.M
	dC = n0
bN:
	if dC == 0 {
		goto v
	}
aF:
	b7 = m.G1
	Fn3370(m, b7+63767, 363, b7+3301)
	a = m.M
	Fn3371(m, bk, b+72, b+76, b+64)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[5])))
	dD = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[4])))
	n9 = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, n8, dD, n9)
	a = m.M
	if br == 0 {
		goto eh
	}
	iD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < iD {
		u = br
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = iD + 1
	u = br
bO:
	od = m.G1
	dE = 366
	b8 = m.Env.PyObject_Repr(m, l0)
	a = m.M
	if b8 == 0 {
		goto bK
	}
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[8])))
	of = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	og = m.G26
	if of == og {
		G = b8
		goto ei
	}
	iG = Fn3505(m, b8, oe)
	a = m.M
	if iG == 0 {
		goto bK
	}
	G = iG
ei:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oh = m.G26
	if dF != oh {
		goto ej
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iH {
		H = c
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iH + 1
	H = c
	goto aB
dz:
	hS = m.Env.PyErr_Occurred(m)
	a = m.M
	if hS == 0 {
		goto ek
	}
	nR = m.G13
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_GivenExceptionMatches(m, hS, nS)
	a = m.M
	if nT == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	dx = Fn3383(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dx
	if dx == 0 {
		goto ar
	}
	ak = dx
	goto dB
dC:
	b0 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	hT = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hT {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = hT + 1
el:
	hU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hU {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = hU + 1
em:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b1
	hV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hV {
		goto bP
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hW
	if hW != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bP:
	bq = b1
	hX = b + 16
	aV = b0
	hY = 3
	goto dD
dE:
	if s == 0 {
		goto aG
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ie {
		goto aG
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ig
	if ig != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aG:
	if av == 0 {
		goto aH
	}
	ih = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ih {
		goto aH
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ii
	if ii != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aH:
	if t == 0 {
		goto aI
	}
	ij = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ij {
		goto aI
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ik
	if ik != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aI:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = il
	im = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[5])))
	dy = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[4])))
	nX = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, nW, dy, nX)
	a = m.M
	if b3 == il {
		goto ee
	}
	in = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < in {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = in + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b3
	goto bI
dG:
	ic = *(*int32)(unsafe.Add(a, uint32(t)))
	if !(ic <= 1073741823) {
		a5 = b
		X = d
		Y = c
		Z = j
		a6 = c
		goto j
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = id
	if id != 0 {
		a5 = b
		X = d
		Y = c
		Z = j
		a6 = c
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	a5 = b
	X = d
	Y = c
	Z = j
	a6 = c
	goto j
eg:
	n1 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+84))
	if -1 < n2 {
		goto w
	}
	if -1 < iy {
		goto w
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(ax)+84))
	if n3&1073741824 == 0 {
		goto w
	}
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+87)))
	if n4&64 == 0 {
		goto w
	}
	dz = *(*int32)(unsafe.Add(a, uint32(ax)+172))
	if dz == 0 {
		goto eo
	}
	iz = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	if iz < 1 {
		goto v
	}
	dA = dz + 16
	iA = iz
ep:
	n5 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if n5 == al {
		goto aF
	}
	iB = iA + -1
	if iB == 0 {
		goto v
	}
	dA = dA + 4
	iA = iB
	goto ep
w:
	n7 = m.Env.PyErr_GivenExceptionMatches(m, ax, al)
	a = m.M
	dC = n7
	goto bN
eo:
	dB = ax
eq:
	if dB == 0 {
		goto er
	}
	iC = *(*int32)(unsafe.Add(a, uint32(dB)+128))
	if iC != al {
		dB = iC
		goto eq
	}
	goto aF
er:
	n6 = m.G15
	dC = base.B2i32(al == n6)
	goto bN
eh:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto es
	}
	oa = m.G13
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_GivenExceptionMatches(m, iE, ob)
	a = m.M
	if oc == 0 {
		goto bJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
es:
	iF = Fn3383(m, dD)
	a = m.M
	if iF == 0 {
		goto bJ
	}
	u = iF
	goto bO
ej:
	oi = m.G24
	if dF != oi {
		goto et
	}
	oj = m.G24
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+44))
	ol = m.T0[ok].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b9 = ol
bQ:
	if b9 != 0 {
		H = b9
		goto aB
	}
	ay = G
	az = 367
	aA = u
	aB = 0
	aC = aw
	goto t
et:
	om = m.G25
	if dF == om {
		on = m.G25
		oo = *(*int32)(unsafe.Add(a, uint32(on)+44))
		op = m.T0[oo].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		b9 = op
		goto bQ
	}
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[8])))
	os = m.Env.PyObject_Format(m, c, or)
	a = m.M
	b9 = os
	goto bQ
bM:
	iK = Fn3383(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iK
	if iK != 0 {
		goto bI
	}
	a1 = 0
	a2 = 369
	goto i
ef:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bM
ec:
	ox = m.G24
	if dG != ox {
		goto eu
	}
	oy = m.G24
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+44))
	oA = m.T0[oz].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	ca = oA
bR:
	if ca != 0 {
		R = ca
		goto bL
	}
	ay = G
	az = 367
	aA = u
	aB = H
	aC = aw
	goto t
eu:
	oB = m.G25
	if dG == oB {
		oC = m.G25
		oD = *(*int32)(unsafe.Add(a, uint32(oC)+44))
		oE = m.T0[oD].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		ca = oE
		goto bR
	}
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[8])))
	oH = m.Env.PyObject_Format(m, l1, oG)
	a = m.M
	ca = oH
	goto bR
ed:
	iP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iP {
		goto bS
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iQ
	if iQ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bS:
	iR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iR {
		goto bT
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = iS
	if iS != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bT:
	iT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iT {
		goto bU
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iU
	if iU != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bU:
	oO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oP = m.G27
	if oO == oP {
		goto ev
	}
	iZ = -2147483647
	aX = 0
	bt = u
	i0 = c6
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aX
	oQ = Fn3379(m, bt, i0, iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oQ
	if aX == 0 {
		goto aJ
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i1 {
		goto aJ
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i2
	if i2 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aJ:
	i3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < i3 {
		goto bV
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = i4
	if i4 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bV:
	i5 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < i5 {
		goto bW
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = i6
	if i6 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bW:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bu != 0 {
		goto ex
	}
	i9 = 0
ey:
	ja = 0
	cc = dE
	cd = i9
	ce = ja
	cf = ja
	goto u
ev:
	dM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	iV = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < iV {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = iV + 1
ez:
	iW = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < iW {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = iW + 1
eA:
	iX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iX {
		goto bX
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iY
	if iY != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bX:
	iZ = 2
	aX = dN
	bt = dM
	i0 = b + 8
	goto ew
ex:
	cb = 0
	Fn3418(m, bu, cb, cb, cb)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < i7 {
		goto bY
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = i8
	if i8 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	i9 = cb
	goto ey
eb:
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[8])))
	oT = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	oU = m.G26
	if oT != oU {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
eC:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oV = m.G26
	if dO != oV {
		goto eD
	}
	jm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jm {
		I = c
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jm + 1
	I = c
bZ:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o7 = m.G26
	if dP != o7 {
		goto eE
	}
	jn = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < jn {
		S = l1
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = jn + 1
	S = l1
b0:
	dQ = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = pj
	aY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aY
	pk = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = pl
	jo = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	pm = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	pn = *(*int32)(unsafe.Add(a, uint32(I)+8))
	po = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(I)+16))
	dR = 25
	dS = 31
	dT = 2
	dU = 7
	jq = *(*int32)(unsafe.Add(a, uint32(S)+16))
	bw = Fn3509(m, b+16, 6, pm+pn+po+44, jp<<(uint(dR)%32)>>(uint(dS)%32)+int32(uint32(jp)>>(uint(dT)%32))&dU|(jo<<(uint(dR)%32)>>(uint(dS)%32)+int32(uint32(jo)>>(uint(dT)%32))&dU)|(jq<<(uint(dR)%32)>>(uint(dS)%32)+int32(uint32(jq)>>(uint(dT)%32))&dU))
	a = m.M
	if bw != 0 {
		goto eF
	}
	jP = S
	jQ = 370
	jR = I
	jS = 0
	goto bG
b1:
	a1 = 0
	a2 = 370
	goto i
eB:
	jl = Fn3505(m, ch, oS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jl
	if jl == 0 {
		goto b1
	}
	goto eC
eD:
	oW = m.G24
	if dO != oW {
		goto eG
	}
	oX = m.G24
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+44))
	oZ = m.T0[oY].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	ci = oZ
b2:
	if ci == 0 {
		goto b1
	}
	I = ci
	goto bZ
eG:
	o0 = m.G25
	if dO == o0 {
		o1 = m.G25
		o2 = *(*int32)(unsafe.Add(a, uint32(o1)+44))
		o3 = m.T0[o2].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		ci = o3
		goto b2
	}
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[8])))
	o6 = m.Env.PyObject_Format(m, c, o5)
	a = m.M
	ci = o6
	goto b2
eE:
	o8 = m.G24
	if dP != o8 {
		goto eH
	}
	o9 = m.G24
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+44))
	pb = m.T0[pa].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	cj = pb
b3:
	if cj != 0 {
		S = cj
		goto b0
	}
	jM = 0
	jN = 370
	jO = I
	goto bH
eH:
	pc = m.G25
	if dP == pc {
		pd = m.G25
		pe = *(*int32)(unsafe.Add(a, uint32(pd)+44))
		pf = m.T0[pe].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		cj = pf
		goto b3
	}
	pg = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[8])))
	pi = m.Env.PyObject_Format(m, l1, ph)
	a = m.M
	cj = pi
	goto b3
eF:
	jr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jr {
		goto b4
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = js
	if js != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	jt = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jt {
		goto b5
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ju
	if ju != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
b5:
	jv = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jv {
		goto b6
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jw
	if jw != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
b6:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	pp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	pq = m.G27
	if pp == pq {
		goto eI
	}
	pr = *(*int32)(unsafe.Add(a, uint32(b)+76))
	jB = -2147483647
	aZ = pr
	bx = aD
	jC = c6
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aZ
	a0 = Fn3379(m, bx, jC, jB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a0
	if aZ == 0 {
		goto aK
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jD {
		goto aK
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jE
	if jE != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	jF = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jF {
		goto b7
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = jG
	if jG != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
b7:
	jH = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jH {
		goto b8
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = jI
	if jI != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
b8:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	jJ = 369
	if a0 == dV {
		a1 = dV
		a2 = jJ
		goto i
	}
	cm = 0
	Fn3418(m, a0, cm, cm, cm)
	a = m.M
	jK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jK {
		goto b9
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jL
	if jL != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a1 = cm
	a2 = jJ
	goto i
eI:
	ck = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	jx = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jx {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = jx + 1
eK:
	jy = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jy {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = jy + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	jz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jz {
		goto ca
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jA
	if jA != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ca:
	jB = 2
	aZ = ck
	bx = cl
	jC = b + 8
	goto eJ
cJ:
	dW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < j7 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = j7 + 1
eM:
	bz = *(*int32)(unsafe.Add(a, uint32(W)+20))
	if bz != 0 {
		goto eN
	}
	dX = 0
cb:
	bA = dW
	bB = dX
	ka = W
	goto cK
eN:
	j8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < j8 {
		dX = bz
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = j8 + 1
	dX = bz
	goto cb
}
func Fn4546(m *base.Module, l0 int32) int32 {
	a := m.M
	var fH, p, fI, cc, fJ, fK, fL, cd, ce, a8, a9, cf, cg, ch, ci, cj int32
	var ck, bz, fM, fN, fO, fP, bA, cl, bB, cm, fQ, cn, bC, fR, bD, fS int32
	var co, bE, cp, cq, bF, cr, cs, bG, r, ax, ct, cu, bH, fT, fU, ah int32
	var ba, aa, fV, fW, cv, cw, fX, cx, cy, bI, ay, fY, fZ, bJ, bb, bK int32
	var bL, bc, bd, bM, be, bN, bO, f0, f1, cz, cA, bf, f2, bg, cB, cC int32
	var f3, cD, cE, f4, F, cF, f5, cG, f6, cH, f7, cI, f8, cJ, f9, cK int32
	var ga, cL, gb, cM, gc, cN, gd, cO, cP, cQ, bP, bh, ge, gf, gg, cR int32
	var bi, gh, cS, gi, cT, gj, cU, gk, gl, cV, az, cW, cX, cY, cZ, gm int32
	var gn, c0, gp, gq, gr, gs, bQ, gt, gu, gv, gw, bR, gx, gy, c1, gz int32
	var gA, gB, gC, gD, K, gE, bS, gF, gG, ai, c2, gH, gI, gJ, c3, c4 int32
	var bT, gK, gL, aj, c5, gM, gN, gO, c6, c7, bU, gP, gQ, ak, c8, gR int32
	var gS, gT, c9, da, bj, gU, gV, al, db, gW, gX, gY, dc, dd, de, gZ int32
	var g0, ab, df, g1, dg, am, dh, g2, g3, g4, di, dj, dk, dl, g5, g6 int32
	var T, g7, dm, g8, dn, g9, ha, ac, do, dp, q, dq, dr, ds, bk, c int32
	var dt, du, dv, dw, d, dx, dy, dz, hb, b, dA, hc, hd, dB, dC, dD int32
	var e, bl, L, bV, dE, he, hf, hg, aA, hh, hi, hj, hk, G, hl, hm int32
	var aB, hn, ho, hp, dF, hq, hr, dG, dH, dI, dJ, aC, t, dK, dL, hs int32
	var ht, hu, bW, dM, hv, hw, hx, aD, hy, hz, hA, hB, H, hC, hD, aE int32
	var hE, hF, hG, dN, hH, hI, dO, dP, dQ, dR, aF, u, dS, dT, hJ, hK int32
	var hL, bX, dU, hM, hN, hO, aG, hP, hQ, hR, hS, N, hT, aH, hU, hV int32
	var hW, dV, hX, hY, dW, dX, dY, dZ, aI, v, d0, d1, hZ, h0, h1, bY int32
	var d2, h2, h3, h4, aJ, h5, h6, h7, h8, O, h9, aK, ia, ib, ic, d3 int32
	var id, ie, d4, d5, d6, d7, aL, w, d8, d9, ig, ih, ii, bZ, ea, ij int32
	var ik, il, aM, im, in, io, ip, P, iq, aN, ir, is, it, eb, iu, iv int32
	var ec, ed, ee, ef, aO, x, eg, eh, iw, ix, iy, b0, ei, iz, iA, iB int32
	var aP, iC, iD, iE, iF, Q, iG, aQ, iH, iI, iJ, ej, iK, iL, ek, el int32
	var em, en, aR, y, eo, ep, iM, iN, iO, b1, eq, iP, iQ, iR, aS, iS int32
	var iT, iU, iV, R, iW, aT, iX, iY, iZ, er, i0, i1, es, et, eu, ev int32
	var i2, i3, U, i4, ew, ex, ey, ez, i5, i6, i7, eA, eB, eC, eD, eE int32
	var eF, eG, eH, z, eI, b2, eJ, i8, i9, ja, b3, eK, jb, jc, jd, aU int32
	var je, jf, jg, jh, V, ji, aV, eL, eM, jj, jk, jl, eN, eO, I, eP int32
	var eQ, eR, jm, jn, jo, eS, eT, jp, jq, jr, aW, js, jt, ju, jv, W int32
	var jw, aX, eU, eV, jx, jy, jz, eW, eX, s, eY, bm, eZ, jA, jB, jC int32
	var e0, e1, jD, jE, jF, b4, e2, jG, jH, jI, aY, jJ, jK, jL, jM, S int32
	var jN, jO, b5, e3, aZ, e4, e5, jP, jQ, jR, e6, e7, an, e8, e9, jS int32
	var jT, jU, fa, fb, a0, a1, a2, fc, fd, fe, ff, fg, X, Y, Z, fh int32
	var ao, ap, aq, fi, A, B, C, D, E, bn, bo, bp, bq, br, bs, g int32
	var f, h, i, j, k, l, fj, fk, ar, as, at, au, av, aw, fl, fm int32
	var a3, a4, a5, a6, a7, bt, bu, bv, bw, bx, fn, fo, ad, ae, af, ag int32
	var fp, fq, fr, fs, ft, fu, fv, b6, b7, fw, fx, jV, jW, jX, b8, b9 int32
	var fy, fz, fA, fB, J, n, o, jY, fC, jZ, j0, ca, fD, by, j1, fE int32
	var fF, j2, j3, j4, j5, j6, j7, fG, cb int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = fQ, hl, hm, hC, hD, hT, h9, iq, iG, iW, i4, ji, jw, jN
	fH = m.G0
	p = fH - 256
	m.G0 = p
	fI = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[22])))
	if cc == 0 {
		goto ai
	}
	if cc != l0 {
		goto aj
	}
	cb = 0
A:
	m.G0 = p + 256
	return cb
ai:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cd {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cd + 1
ak:
	ce = m.G1
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[22]))) = l0
	a8 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[23]))) = a8
	a9 = 0
	if a8 == a9 {
		J = a9
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cf {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cf + 1
al:
	cg = m.G1
	ch = m.Env.PyImport_AddModuleRef(m, cg+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[24]))) = ch
	if ch == 0 {
		J = a9
		goto c
	}
	ci = m.G1
	cj = m.Env.PyImport_AddModuleRef(m, ci+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[25]))) = cj
	if cj == 0 {
		J = a9
		goto c
	}
	ck = 0
	bz = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[22])))
	fN = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[24])))
	fO = m.Env.PyObject_SetAttrString(m, fM, bz+93996, fN)
	a = m.M
	if fO < ck {
		J = ck
		goto c
	}
	fP = m.G7
	bA = *(*int32)(unsafe.Add(a, uint32(fP)))
	if bA&-65536 == 51314688 {
		goto am
	}
	cl = 16
	*(*int32)(unsafe.Add(a, uint32(p+32))) = int32(uint32(bA) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p+36))) = int32(uint32(bA)>>(uint(cl)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 64424509443
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = bB + 47860
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = bB + 53884
	cm = p + 48
	fQ = m.Env.PyOS_snprintf(m, cm, int32(200), bB+71310, p+cl)
	a = m.M
	cn = 1
	bC = 0
	fR = m.Env.PyErr_WarnEx(m, bC, cm, cn)
	a = m.M
	if fR < bC {
		n = cn
		o = bC
		goto b
	}
am:
	bD = 0
	fS = m.G1
	co = m.Env.PyTuple_New(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[26]))) = co
	if co == bD {
		J = bD
		goto c
	}
	bE = 0
	cp = m.G1
	cq = m.Env.PyBytes_FromStringAndSize(m, cp+122704, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[27]))) = cq
	if cq == bE {
		J = bE
		goto c
	}
	bF = 0
	cr = m.G1
	cs = m.Env.PyUnicode_FromStringAndSize(m, cr+122704, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[28]))) = cs
	if cs == bF {
		J = bF
		goto c
	}
	bG = 0
	r = m.Env.PyBytes_FromStringAndSize(m, bG, int32(1869))
	a = m.M
	if r == bG {
		n = 1
		o = bG
		goto b
	}
	ax = r + 16
	ct = 0
	cu = ct
	bH = ct
an:
	fT = m.G1
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(fT+329408+bH))))
	ah = cu
	ba = fU | 65280
	aa = bH + 1
ao:
	if ba&1 == 0 {
		goto ap
	}
	fV = m.G1
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(fV+329408+aa))))
	*(*uint8)(unsafe.Add(a, uint32(ax+ah))) = uint8(fW)
	cv = 1
	bc = ah + cv
	bd = aa + cv
aq:
	if 1869 <= uint32(bc) {
		goto ar
	}
	if ba&512 == 0 {
		cu = bc
		bH = bd
		goto an
	}
	ah = bc
	ba = int32(uint32(ba) >> 1)
	aa = bd
	goto ao
aj:
	fJ = m.G1
	fK = m.G6
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	m.Env.PyErr_SetString(m, fL, fJ+119859)
	a = m.M
	cb = -1
	goto A
f:
	j6 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[22])))
	if j7 != 0 {
		goto as
	}
	fG = -1
at:
	cb = fG
	goto A
b:
	jY = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[22])))
	if fC == 0 {
		goto au
	}
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[23])))
	if o^1|base.B2i32(j0 == 0) != 0 {
		by = fC
		goto av
	}
	ca = m.G1
	Fn4561(m, ca+47855, n, ca+2802)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[22])))
	if fD == 0 {
		goto f
	}
	by = fD
av:
	j1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[22]))) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fE {
		goto f
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fF
	if fF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	goto f
c:
	n = 1
	o = J
	goto b
ar:
	if bd != 1391 {
		goto aw
	}
	bM = 0
	be = bM
	bN = bM
	bO = bM
ax:
	f0 = m.G1
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(f0+328960+be))))
	cz = f1 & 63
	cA = 0
	bf = m.Env.PyUnicode_DecodeUTF8(m, ax+bN, cz, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = bf
	if bf == cA {
		bg = bf
		goto B
	}
	if uint32(bO) < 17 {
		bg = bf
		goto B
	}
	m.Env.PyUnicode_InternInPlace(m, p+48)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+48))
	bg = f2
B:
	if bg != 0 {
		goto ay
	}
	cB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cB {
		goto C
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cC
	if cC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	J = 0
	goto c
ap:
	cw = aa + 2
	fX = m.G1
	cx = fX + 329408 + aa
	cy = int32(*(*int8)(unsafe.Add(a, uint32(cx))))
	bI = cy & 255
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(cx+1))))
	if cy <= -1 {
		goto az
	}
	bJ = cw
	bb = ay
	bK = bI
D:
	bL = bb + 3
	if bL == 0 {
		goto aA
	}
	base.MemoryCopy(m, ax+ah, ax+(ah-(bK+bb))+-3, bL)
aA:
	bc = bL + ah
	bd = bJ
	goto aq
az:
	if !(base.I32_extend8_s(ay) < 0) {
		bJ = cw
		bb = ay & 31
		bK = ay<<2&384 + bI
		goto D
	}
	fY = m.G1
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY+329408+aa+2))))
	bJ = aa + 3
	bb = fZ
	bK = ay<<7&16256 + bI
	goto D
E:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	n = fA
	o = fB
	goto b
aw:
	jV = m.G1
	jW = m.G6
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	m.Env.PyErr_SetString(m, jX, jV+70322)
	a = m.M
	b8 = 0
	b9 = 1
	fy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fy {
		n = b9
		o = b8
		goto b
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fz
	if fz != 0 {
		n = b9
		o = b8
		goto b
	}
	fA = b9
	fB = b8
	goto E
aB:
	f4 = m.G1
	F = ax + cD
	cF = m.Env.PyBytes_FromStringAndSize(m, F, int32(54))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[29]))) = cF
	if cF == 0 {
		goto d
	}
	f5 = m.G1
	cG = m.Env.PyBytes_FromStringAndSize(m, F+54, int32(200))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[30]))) = cG
	if cG == 0 {
		goto d
	}
	f6 = m.G1
	cH = m.Env.PyBytes_FromStringAndSize(m, F+254, int32(168))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[31]))) = cH
	if cH == 0 {
		goto d
	}
	f7 = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, F+422, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[32]))) = cI
	if cI == 0 {
		goto d
	}
	f8 = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, F+460, int32(37))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+uint32(_consts[33]))) = cJ
	if cJ == 0 {
		goto d
	}
	f9 = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, F+497, int32(94))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[34]))) = cK
	if cK == 0 {
		goto d
	}
	ga = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, F+591, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ga)+uint32(_consts[35]))) = cL
	if cL == 0 {
		goto d
	}
	gb = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, F+599, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[36]))) = cM
	if cM == 0 {
		goto d
	}
	gc = m.G1
	cN = m.Env.PyBytes_FromStringAndSize(m, F+633, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[37]))) = cN
	if cN == 0 {
		goto d
	}
	gd = m.G1
	cO = m.Env.PyBytes_FromStringAndSize(m, F+641, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[38]))) = cO
	if cO == 0 {
		goto d
	}
	cP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cP {
		goto F
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cQ
	if cQ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	bP = 136
aC:
	bh = 0
	ge = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ge+937108+bP)))
	gg = m.Env.PyObject_Hash(m, gf)
	a = m.M
	if gg == -1 {
		J = bh
		goto c
	}
	cR = bP + 4
	if cR != 612 {
		bP = cR
		goto aC
	}
	bi = 1
	gh = m.G1
	cS = m.Env.PyLong_FromLong(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[39]))) = cS
	if cS == 0 {
		n = bi
		o = bh
		goto b
	}
	gi = m.G1
	cT = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[40]))) = cT
	if cT == 0 {
		n = bi
		o = bh
		goto b
	}
	gj = m.G1
	cU = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[41]))) = cU
	if cU == 0 {
		n = bi
		o = bh
		goto b
	}
	gk = m.Env.PyErr_Occurred(m)
	a = m.M
	if gk != 0 {
		goto g
	}
	gl = m.G8
	*(*int32)(unsafe.Add(a, uint32(p))) = gl
	cV = 1
	az = m.Env.PyTuple_Pack(m, cV, p)
	a = m.M
	if az == 0 {
		goto aD
	}
	cW = m.G1
	cX = Fn4547(m, 0, cW+794688, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[42]))) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cY {
		c0 = cX
		goto aE
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cZ
	if cZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aF:
	gm = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[42])))
	c0 = gn
aE:
	if c0 != 0 {
		goto G
	}
aD:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp == 0 {
		goto G
	}
	n = cV
	o = 1
	goto b
ay:
	f3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f3+937108+be+136))) = bg
	cD = bN + cz
	cE = bO + 1
	if cE != 109 {
		be = be + 4
		bN = cD
		bO = cE
		goto ax
	}
	goto aB
d:
	b6 = 0
	b7 = 1
	fw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fw {
		n = b7
		o = b6
		goto b
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fx
	if fx == 0 {
		fA = b7
		fB = b6
		goto E
	}
	n = b7
	o = b6
	goto b
g:
	fv = 1
	n = fv
	o = fv
	goto b
G:
	gq = m.Env.PyErr_Occurred(m)
	a = m.M
	if gq != 0 {
		goto g
	}
	gr = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[43])))
	if gs == 0 {
		goto aG
	}
	bQ = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[22])))
	gu = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[44])))
	gv = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[45])))
	gw = m.Env.PyObject_SetAttr(m, gt, gu, gv)
	a = m.M
	if gw < 0 {
		goto g
	}
aG:
	bR = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bR == 0 {
		goto g
	}
	gx = m.G1
	gy = m.Env.PyDict_GetItemString(m, bR, gx+47860)
	a = m.M
	if gy != 0 {
		goto aH
	}
	c1 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[22])))
	gA = m.Env.PyDict_SetItemString(m, bR, c1+47860, gz)
	a = m.M
	if gA < 0 {
		goto g
	}
aH:
	gB = Fn4548(m)
	a = m.M
	if gB < 0 {
		goto g
	}
	gC = Fn4549(m)
	a = m.M
	if gC < 0 {
		goto g
	}
	gD = Fn4550(m)
	a = m.M
	if gD < 0 {
		goto g
	}
	K = 1
	gE = Fn4551(m)
	a = m.M
	if gE < 0 {
		J = K
		goto c
	}
	bS = 0
	gF = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[46])))
	ai = Fn4552(m, gG, bS, bS)
	a = m.M
	if ai == 0 {
		n = 5
		o = K
		goto b
	}
	c2 = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[23])))
	gI = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[46])))
	gJ = m.Env.PyDict_SetItem(m, gH, gI, ai)
	a = m.M
	if 0 <= gJ {
		goto aI
	}
	ao = 5
	ap = ai
	aq = bS
i:
	fi = 0
	A = ao
	B = ap
	C = aq
	D = fi
	E = fi
e:
	bn = A
	bo = B
	bp = 0
	bq = C
	br = D
	bs = E
k:
	g = bn
	f = bo
	h = bp
	i = 0
	j = bq
	k = br
	l = bs
a:
	fj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fj {
		goto H
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fk
	if fk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if j == 0 {
		a3 = g
		a4 = h
		a5 = i
		a6 = k
		a7 = l
		goto l
	}
	ar = g
	as = h
	at = i
	au = j
	av = k
	aw = l
m:
	fl = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fl {
		a3 = ar
		a4 = as
		a5 = at
		a6 = av
		a7 = aw
		goto l
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fm
	if fm != 0 {
		a3 = ar
		a4 = as
		a5 = at
		a6 = av
		a7 = aw
		goto l
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	a3 = ar
	a4 = as
	a5 = at
	a6 = av
	a7 = aw
l:
	if a6 == 0 {
		ad = a3
		ae = a4
		af = a5
		ag = a7
		goto n
	}
	bt = a3
	bu = a4
	bv = a5
	bw = a6
	bx = a7
aJ:
	fn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fn {
		ad = bt
		ae = bu
		af = bv
		ag = bx
		goto n
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fo
	if fo != 0 {
		ad = bt
		ae = bu
		af = bv
		ag = bx
		goto n
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ad = bt
	ae = bu
	af = bv
	ag = bx
n:
	if ag == 0 {
		goto o
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fp {
		goto o
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fq
	if fq != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	if ae == 0 {
		goto p
	}
	fr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fr {
		goto p
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fs
	if fs != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
p:
	if af == 0 {
		n = ad
		o = K
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ft {
		n = ad
		o = K
		goto b
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fu
	if fu != 0 {
		n = ad
		o = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	n = ad
	o = K
	goto b
aI:
	c3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c3 {
		goto I
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = c4
	if c4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	bT = 0
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[47])))
	aj = Fn4552(m, gL, bT, bT)
	a = m.M
	if aj == 0 {
		n = 6
		o = K
		goto b
	}
	c5 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[23])))
	gN = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[47])))
	gO = m.Env.PyDict_SetItem(m, gM, gN, aj)
	a = m.M
	if !(0 <= gO) {
		ao = 6
		ap = aj
		aq = bT
		goto i
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c6 {
		goto J
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c7
	if c7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	bU = 0
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[48])))
	ak = Fn4552(m, gQ, bU, bU)
	a = m.M
	if ak == 0 {
		n = 7
		o = K
		goto b
	}
	c8 = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[23])))
	gS = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[48])))
	gT = m.Env.PyDict_SetItem(m, gR, gS, ak)
	a = m.M
	if !(0 <= gT) {
		ao = 7
		ap = ak
		aq = bU
		goto i
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c9 {
		goto K
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = da
	if da != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
K:
	bj = 0
	gU = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[49])))
	al = Fn4552(m, gV, bj, bj)
	a = m.M
	if al == 0 {
		n = 8
		o = K
		goto b
	}
	db = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[23])))
	gX = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[49])))
	gY = m.Env.PyDict_SetItem(m, gW, gX, al)
	a = m.M
	if !(0 <= gY) {
		ao = 8
		ap = al
		aq = bj
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dc {
		goto L
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dd
	if dd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	de = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[51])))
	ab = Fn4552(m, g0, p+48, 1)
	a = m.M
	if ab == 0 {
		n = 9
		o = 1
		goto b
	}
	df = 9
	g1 = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[50])))
	am = Fn4553(m, ab, dg)
	a = m.M
	if am == 0 {
		ao = df
		ap = ab
		aq = bj
		goto i
	}
	dh = 0
	g2 = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[23])))
	g4 = m.Env.PyDict_SetItem(m, g3, dg, am)
	a = m.M
	if !(dh <= g4) {
		A = df
		B = ab
		C = am
		D = dh
		E = 0
		goto e
	}
	di = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < di {
		goto M
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dj
	if dj != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
M:
	dk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dk {
		goto N
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dl
	if dl != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
N:
	g5 = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[46])))
	T = Fn4554(m, g6)
	a = m.M
	if T == 0 {
		n = 12
		o = 1
		goto b
	}
	g7 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[52])))
	g8 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(g8)+72))
	if dn == 0 {
		goto aK
	}
	g9 = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, T, dm)
	a = m.M
	ac = g9
aL:
	if ac != 0 {
		goto aM
	}
	ao = 12
	ap = T
	aq = 0
	goto i
aK:
	ha = m.Env.PyObject_GetAttr(m, T, dm)
	a = m.M
	ac = ha
	goto aL
aM:
	do = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < do {
		goto O
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dp
	if dp != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = ac
	q = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if q != 0 {
		goto aN
	}
	a0 = 12
	a1 = ac
	a2 = 0
j:
	fc = a0
	fd = a1
	fe = a2
	ff = 0
aO:
	fg = 0
	ar = fc
	as = fg
	at = fg
	au = fd
	av = fe
	aw = ff
	goto m
h:
	fh = 0
	bt = X
	bu = fh
	bv = Y
	bw = Z
	bx = fh
	goto aJ
aN:
	dq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dq {
		goto P
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dr
	if dr != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
P:
	ds = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ds {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ds + 1
aP:
	bk = 12
	c = Fn4555(m, q)
	a = m.M
	if c == 0 {
		dt = 0
		A = bk
		B = q
		C = q
		D = dt
		E = dt
		goto e
	}
	du = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < du {
		goto Q
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dv
	if dv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	dw = 0
	d = Fn4556(m, c)
	a = m.M
	if d == 0 {
		dx = 0
		bn = bk
		bo = q
		bp = dw
		bq = dx
		br = c
		bs = dx
		goto k
	}
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[53])))
	hb = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[54])))
	b = Fn4557(m, d, c, dz, dz, hb)
	a = m.M
	if b == 0 {
		bn = bk
		bo = q
		bp = dw
		bq = d
		br = c
		bs = 0
		goto k
	}
	if c == q {
		goto aQ
	}
	dA = 0
	hc = m.G1
	hd = m.Env.PyDict_SetItemString(m, b, hc+95045, q)
	a = m.M
	if hd < dA {
		bn = bk
		bo = q
		bp = dA
		bq = d
		br = c
		bs = b
		goto k
	}
aQ:
	dB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dB {
		goto R
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dC
	if dC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
R:
	dD = 0
	e = m.Env.PyList_New(m, dD)
	a = m.M
	if e == 0 {
		ar = 12
		as = dD
		at = 0
		au = d
		av = c
		aw = b
		goto m
	}
	bl = 13
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		A = bl
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	bV = 0
	dE = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[55])))
	hf = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[56])))
	hg = m.Env.PyDict_SetItem(m, L, he, hf)
	a = m.M
	if hg < bV {
		g = bl
		f = e
		h = L
		i = bV
		j = d
		k = c
		l = b
		goto a
	}
	aA = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[57])))
	hi = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[54])))
	hj = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[23])))
	hk = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[58])))
	G = Fn4558(m, aA+794528, hh, hi, hj, hk)
	a = m.M
	if G == 0 {
		g = bl
		f = e
		h = L
		i = bV
		j = d
		k = c
		l = b
		goto a
	}
	hl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	hm = m.Env.PyList_Append(m, e, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+76)) = L
	aB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aB {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB + 1
	if aB == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ho = m.G9
	hp = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[59])))
	if hn != ho {
		goto aR
	}
	hq = m.Env.PyDict_SetItem(m, b, dF, G)
	a = m.M
	dG = hq
aS:
	dH = 0
	if dH <= dG {
		goto aT
	}
	g = bl
	f = e
	h = dH
	i = G
	j = d
	k = c
	l = b
	goto a
aR:
	hr = m.Env.PyObject_SetItem(m, b, dF, G)
	a = m.M
	dG = hr
	goto aS
aT:
	dI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dI {
		goto S
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dJ
	if dJ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
S:
	aC = 20
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		A = aC
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	dK = 0
	dL = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[60])))
	ht = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[61])))
	hu = m.Env.PyDict_SetItem(m, t, hs, ht)
	a = m.M
	if hu < dK {
		g = aC
		f = e
		h = dK
		i = t
		j = d
		k = c
		l = b
		goto a
	}
	bW = 0
	dM = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[55])))
	hw = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[50])))
	hx = m.Env.PyDict_SetItem(m, t, hv, hw)
	a = m.M
	if hx < bW {
		g = aC
		f = e
		h = bW
		i = t
		j = d
		k = c
		l = b
		goto a
	}
	aD = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[62])))
	hz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[54])))
	hA = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[23])))
	hB = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[63])))
	H = Fn4558(m, aD+794544, hy, hz, hA, hB)
	a = m.M
	if H == 0 {
		g = aC
		f = e
		h = bW
		i = t
		j = d
		k = c
		l = b
		goto a
	}
	hC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	hD = m.Env.PyList_Append(m, e, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = t
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE + 1
	if aE == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hF = m.G9
	hG = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[64])))
	if hE != hF {
		goto aU
	}
	hH = m.Env.PyDict_SetItem(m, b, dN, H)
	a = m.M
	dO = hH
aV:
	dP = 0
	if dP <= dO {
		goto aW
	}
	g = aC
	f = e
	h = H
	i = dP
	j = d
	k = c
	l = b
	goto a
aU:
	hI = m.Env.PyObject_SetItem(m, b, dN, H)
	a = m.M
	dO = hI
	goto aV
aW:
	dQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dQ {
		goto T
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dR
	if dR != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	aF = 25
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		A = aF
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	dS = 0
	dT = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[60])))
	hK = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[65])))
	hL = m.Env.PyDict_SetItem(m, u, hJ, hK)
	a = m.M
	if hL < dS {
		g = aF
		f = e
		h = u
		i = dS
		j = d
		k = c
		l = b
		goto a
	}
	bX = 0
	dU = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[55])))
	hN = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[50])))
	hO = m.Env.PyDict_SetItem(m, u, hM, hN)
	a = m.M
	if hO < bX {
		g = aF
		f = e
		h = u
		i = bX
		j = d
		k = c
		l = b
		goto a
	}
	aG = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[66])))
	hQ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[54])))
	hR = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[23])))
	hS = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[67])))
	N = Fn4558(m, aG+794560, hP, hQ, hR, hS)
	a = m.M
	if N == 0 {
		g = aF
		f = e
		h = u
		i = bX
		j = d
		k = c
		l = b
		goto a
	}
	hT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = u
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH + 1
	if aH == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hV = m.G9
	hW = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[68])))
	if hU != hV {
		goto aX
	}
	hX = m.Env.PyDict_SetItem(m, b, dV, N)
	a = m.M
	dW = hX
aY:
	dX = 0
	if dX <= dW {
		goto aZ
	}
	g = aF
	f = e
	h = dX
	i = N
	j = d
	k = c
	l = b
	goto a
aX:
	hY = m.Env.PyObject_SetItem(m, b, dV, N)
	a = m.M
	dW = hY
	goto aY
aZ:
	dY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dY {
		goto U
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dZ
	if dZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	aI = 29
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		A = aI
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	d0 = 0
	d1 = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[60])))
	h0 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[69])))
	h1 = m.Env.PyDict_SetItem(m, v, hZ, h0)
	a = m.M
	if h1 < d0 {
		g = aI
		f = e
		h = d0
		i = v
		j = d
		k = c
		l = b
		goto a
	}
	bY = 0
	d2 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[55])))
	h3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[50])))
	h4 = m.Env.PyDict_SetItem(m, v, h2, h3)
	a = m.M
	if h4 < bY {
		g = aI
		f = e
		h = bY
		i = v
		j = d
		k = c
		l = b
		goto a
	}
	aJ = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[70])))
	h6 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[54])))
	h7 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[23])))
	h8 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[71])))
	O = Fn4558(m, aJ+794576, h5, h6, h7, h8)
	a = m.M
	if O == 0 {
		g = aI
		f = e
		h = bY
		i = v
		j = d
		k = c
		l = b
		goto a
	}
	h9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = v
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	if aK == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	ia = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ib = m.G9
	ic = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[72])))
	if ia != ib {
		goto a0
	}
	id = m.Env.PyDict_SetItem(m, b, d3, O)
	a = m.M
	d4 = id
a1:
	d5 = 0
	if d5 <= d4 {
		goto a2
	}
	g = aI
	f = e
	h = O
	i = d5
	j = d
	k = c
	l = b
	goto a
a0:
	ie = m.Env.PyObject_SetItem(m, b, d3, O)
	a = m.M
	d4 = ie
	goto a1
a2:
	d6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d6 {
		goto V
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d7
	if d7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	aL = 41
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		A = aL
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	d8 = 0
	d9 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[60])))
	ih = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[73])))
	ii = m.Env.PyDict_SetItem(m, w, ig, ih)
	a = m.M
	if ii < d8 {
		g = aL
		f = e
		h = w
		i = d8
		j = d
		k = c
		l = b
		goto a
	}
	bZ = 0
	ea = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[55])))
	ik = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[50])))
	il = m.Env.PyDict_SetItem(m, w, ij, ik)
	a = m.M
	if il < bZ {
		g = aL
		f = e
		h = w
		i = bZ
		j = d
		k = c
		l = b
		goto a
	}
	aM = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[74])))
	in = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[54])))
	io = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[23])))
	ip = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[75])))
	P = Fn4558(m, aM+794592, im, in, io, ip)
	a = m.M
	if P == 0 {
		g = aL
		f = e
		h = w
		i = bZ
		j = d
		k = c
		l = b
		goto a
	}
	iq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = w
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN + 1
	if aN == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	ir = *(*int32)(unsafe.Add(a, uint32(b)+4))
	is = m.G9
	it = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[76])))
	if ir != is {
		goto a3
	}
	iu = m.Env.PyDict_SetItem(m, b, eb, P)
	a = m.M
	ec = iu
a4:
	ed = 0
	if ed <= ec {
		goto a5
	}
	g = aL
	f = e
	h = ed
	i = P
	j = d
	k = c
	l = b
	goto a
a3:
	iv = m.Env.PyObject_SetItem(m, b, eb, P)
	a = m.M
	ec = iv
	goto a4
a5:
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ee {
		goto W
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ef
	if ef != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	aO = 44
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		A = aO
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	eg = 0
	eh = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[60])))
	ix = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[77])))
	iy = m.Env.PyDict_SetItem(m, x, iw, ix)
	a = m.M
	if iy < eg {
		g = aO
		f = e
		h = eg
		i = x
		j = d
		k = c
		l = b
		goto a
	}
	b0 = 0
	ei = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[55])))
	iA = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[50])))
	iB = m.Env.PyDict_SetItem(m, x, iz, iA)
	a = m.M
	if iB < b0 {
		g = aO
		f = e
		h = b0
		i = x
		j = d
		k = c
		l = b
		goto a
	}
	aP = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[78])))
	iD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[54])))
	iE = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[23])))
	iF = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[79])))
	Q = Fn4558(m, aP+794608, iC, iD, iE, iF)
	a = m.M
	if Q == 0 {
		g = aO
		f = e
		h = b0
		i = x
		j = d
		k = c
		l = b
		goto a
	}
	iG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = x
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ + 1
	if aQ == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iI = m.G9
	iJ = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[80])))
	if iH != iI {
		goto a6
	}
	iK = m.Env.PyDict_SetItem(m, b, ej, Q)
	a = m.M
	ek = iK
a7:
	el = 0
	if el <= ek {
		goto a8
	}
	g = aO
	f = e
	h = Q
	i = el
	j = d
	k = c
	l = b
	goto a
a6:
	iL = m.Env.PyObject_SetItem(m, b, ej, Q)
	a = m.M
	ek = iL
	goto a7
a8:
	em = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < em {
		goto X
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = en
	if en != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	aR = 47
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		A = aR
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	eo = 0
	ep = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[60])))
	iN = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[81])))
	iO = m.Env.PyDict_SetItem(m, y, iM, iN)
	a = m.M
	if iO < eo {
		g = aR
		f = e
		h = y
		i = eo
		j = d
		k = c
		l = b
		goto a
	}
	b1 = 0
	eq = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[55])))
	iQ = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[50])))
	iR = m.Env.PyDict_SetItem(m, y, iP, iQ)
	a = m.M
	if iR < b1 {
		g = aR
		f = e
		h = y
		i = b1
		j = d
		k = c
		l = b
		goto a
	}
	aS = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[82])))
	iT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[54])))
	iU = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[23])))
	iV = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[83])))
	R = Fn4558(m, aS+794624, iS, iT, iU, iV)
	a = m.M
	if R == 0 {
		g = aR
		f = e
		h = y
		i = b1
		j = d
		k = c
		l = b
		goto a
	}
	iW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = y
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aT + 1
	if aT == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	iX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	iY = m.G9
	iZ = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[84])))
	if iX != iY {
		goto a9
	}
	i0 = m.Env.PyDict_SetItem(m, b, er, R)
	a = m.M
	es = i0
ba:
	et = 0
	if et <= es {
		goto bb
	}
	g = aR
	f = e
	h = et
	i = R
	j = d
	k = c
	l = b
	goto a
a9:
	i1 = m.Env.PyObject_SetItem(m, b, er, R)
	a = m.M
	es = i1
	goto ba
bb:
	eu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eu {
		goto Y
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ev
	if ev != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	i2 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[53])))
	U = Fn4559(m, d, i3, c, b)
	a = m.M
	if U == 0 {
		A = 12
		B = e
		C = d
		D = c
		E = b
		goto e
	}
	i4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	Fn4560(m, e, U)
	a = m.M
	ew = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ew {
		goto Z
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ex
	if ex != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	ey = 0
	ez = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[23])))
	i6 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[53])))
	i7 = m.Env.PyDict_SetItem(m, i5, i6, U)
	a = m.M
	if !(ey <= i7) {
		ar = 12
		as = ey
		at = U
		au = d
		av = c
		aw = b
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eA {
		goto aa
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eB
	if eB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aa:
	eC = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < eC {
		goto ab
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = eD
	if eD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ab:
	eE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eE {
		goto ac
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eF
	if eF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	eG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eG {
		goto ad
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eH
	if eH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		n = 51
		o = 1
		goto b
	}
	eI = 0
	b2 = 51
	eJ = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[85])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[86])))
	ja = m.Env.PyDict_SetItem(m, z, i8, i9)
	a = m.M
	if ja < eI {
		X = b2
		Y = eI
		Z = z
		goto h
	}
	b3 = 0
	eK = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[55])))
	jc = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[87])))
	jd = m.Env.PyDict_SetItem(m, z, jb, jc)
	a = m.M
	if jd < b3 {
		X = b2
		Y = b3
		Z = z
		goto h
	}
	aU = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[88])))
	jf = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[54])))
	jg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[23])))
	jh = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[89])))
	V = Fn4558(m, aU+794640, je, jf, jg, jh)
	a = m.M
	if V == 0 {
		X = b2
		Y = b3
		Z = z
		goto h
	}
	ji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = z
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aV + 1
	if aV == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	eL = 0
	eM = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[23])))
	jk = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[88])))
	jl = m.Env.PyDict_SetItem(m, jj, jk, V)
	a = m.M
	if !(eL <= jl) {
		a0 = 51
		a1 = V
		a2 = eL
		goto j
	}
	eN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eN {
		goto ae
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eO
	if eO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ae:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		n = 62
		o = 1
		goto b
	}
	eP = 0
	eQ = 62
	eR = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[90])))
	jn = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[91])))
	jo = m.Env.PyDict_SetItem(m, I, jm, jn)
	a = m.M
	if jo < eP {
		a0 = eQ
		a1 = I
		a2 = eP
		goto j
	}
	eS = 0
	eT = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[55])))
	jq = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[92])))
	jr = m.Env.PyDict_SetItem(m, I, jp, jq)
	a = m.M
	if jr < eS {
		goto af
	}
	aW = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[93])))
	jt = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[54])))
	ju = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[23])))
	jv = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[94])))
	W = Fn4558(m, aW+794656, js, jt, ju, jv)
	a = m.M
	if W == 0 {
		goto af
	}
	jw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = I
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX + 1
	if aX == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	eU = 0
	eV = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[23])))
	jy = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[93])))
	jz = m.Env.PyDict_SetItem(m, jx, jy, W)
	a = m.M
	if eU <= jz {
		goto bc
	}
	X = 62
	Y = eU
	Z = W
	goto h
af:
	fc = eQ
	fd = I
	fe = 0
	ff = eS
	goto aO
bc:
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eW {
		goto ag
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eX
	if eX != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		n = 92
		o = 1
		goto b
	}
	eY = 0
	bm = 92
	eZ = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[90])))
	jB = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[91])))
	jC = m.Env.PyDict_SetItem(m, s, jA, jB)
	a = m.M
	if jC < eY {
		X = bm
		Y = eY
		Z = s
		goto h
	}
	e0 = 0
	e1 = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[95])))
	jE = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[96])))
	jF = m.Env.PyDict_SetItem(m, s, jD, jE)
	a = m.M
	if jF < e0 {
		X = bm
		Y = e0
		Z = s
		goto h
	}
	b4 = 0
	e2 = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[55])))
	jH = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[97])))
	jI = m.Env.PyDict_SetItem(m, s, jG, jH)
	a = m.M
	if jI < b4 {
		X = bm
		Y = b4
		Z = s
		goto h
	}
	aY = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[98])))
	jK = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[54])))
	jL = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[23])))
	jM = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[99])))
	S = Fn4558(m, aY+794672, jJ, jK, jL, jM)
	a = m.M
	if S == 0 {
		X = bm
		Y = b4
		Z = s
		goto h
	}
	jN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	jO = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = b5
	e3 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < e3 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = e3 + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = s
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ + 1
	if aZ == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	e4 = 0
	e5 = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[23])))
	jQ = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[98])))
	jR = m.Env.PyDict_SetItem(m, jP, jQ, S)
	a = m.M
	if !(e4 <= jR) {
		a0 = 92
		a1 = S
		a2 = e4
		goto j
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e6 {
		goto ah
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = e7
	if e7 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ah:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		goto g
	}
	e8 = 0
	e9 = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[23])))
	jT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[101])))
	jU = m.Env.PyDict_SetItem(m, jS, jT, an)
	a = m.M
	if !(e8 <= jU) {
		a0 = 1
		a1 = an
		a2 = e8
		goto j
	}
	fa = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fa {
		goto f
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fb
	if fb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto f
au:
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 != 0 {
		goto f
	}
	j3 = m.G1
	j4 = m.G3
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	m.Env.PyErr_SetString(m, j5, j3+47855)
	a = m.M
	goto f
as:
	fG = 0
	goto at
}
func Fn7355(m *base.Module, l0 int32) int32 {
	a := m.M
	var km, b, kn, dJ, ko, kp, kq, dK, dL, ca, cO, dM, dN, dO, dP, dQ int32
	var dR, cP, kr, ks, kt, ku, cQ, dS, cR, dT, kv, dU, cS, kw, dV, kx int32
	var dW, dX, dY, dZ, d0, d1, d2, cT, x, bt, d3, d4, cU, ky, kz, aI int32
	var cb, ah, kA, kB, d5, d6, kC, d7, d8, cV, bu, kD, kE, cW, cc, cX int32
	var cY, cd, ce, cZ, cf, c0, c1, kF, kG, d9, ea, cg, kH, ch, eb, ec int32
	var kI, ed, ee, kJ, bv, ef, kK, eg, kL, eh, kM, ei, kN, ej, ek, el int32
	var c2, em, en, kO, kP, kQ, eo, kR, ep, kS, eq, bw, er, es, et, eu int32
	var kT, kU, ev, kV, kW, kX, kY, kZ, c3, k0, k1, k2, k3, c4, k4, k5 int32
	var ew, k6, k7, B, ci, k8, k9, la, lb, N, bx, lc, ld, aJ, ex, le int32
	var lf, lg, ey, ez, eA, lh, c5, li, ai, eB, lj, eC, aK, eD, lk, ll int32
	var lm, eE, eF, eG, eH, eI, ln, c6, lo, aj, eJ, lp, eK, aL, eL, lq int32
	var lr, ls, eM, eN, eO, eP, ad, lt, lu, lv, lw, lx, ly, eQ, lz, eR int32
	var aM, ak, lA, lB, lC, lD, lE, lF, c7, eS, aN, lG, lH, lI, eT, eU int32
	var eV, eW, eX, cj, lJ, lK, lL, c8, lM, y, c9, eY, eZ, aO, e0, aP int32
	var e1, lN, lO, lP, e2, e3, aQ, e4, lQ, lR, lS, e5, e6, aR, e7, lT int32
	var lU, lV, e8, e9, fa, fb, da, lW, lX, fc, lY, al, fd, lZ, fe, aS int32
	var ff, l1, l2, l3, fg, fh, fi, fj, db, l4, l5, fk, l6, am, fl, l7 int32
	var fm, aT, fn, l8, l9, ma, fo, fp, fq, fr, dc, mb, mc, fs, md, an int32
	var ft, me, fu, aU, fv, mf, mg, mh, fw, fx, fy, fz, dd, mi, mj, fA int32
	var mk, ao, fB, ml, fC, aV, fD, mm, mn, mo, fE, fF, fG, fH, mp, mq int32
	var O, mr, ms, mt, mu, fI, fJ, fK, fL, fM, de, mv, mw, fN, mx, ap int32
	var fO, my, mz, aW, fP, fQ, mA, mB, mC, fR, fS, fT, fU, ck, mD, mE int32
	var mF, mG, P, fV, fW, cl, fX, aX, fY, mH, mI, mJ, fZ, f0, aY, f1 int32
	var mK, mL, mM, f2, f3, f4, f5, df, mN, mO, mP, mQ, mR, mS, ae, mT int32
	var mU, cm, dg, mV, aZ, mW, mX, mY, mZ, m0, m1, m2, a0, f6, f7, a1 int32
	var f8, f9, ga, gb, gc, dh, gd, m3, m4, m5, ge, gf, m6, m7, a2, m8 int32
	var a3, gg, gh, m9, a4, cn, gi, gj, co, gk, na, nb, nc, gl, gm, nd int32
	var ne, Q, gn, nf, ng, a5, aq, gp, gq, di, gr, nh, ni, a6, a7, gs int32
	var gt, gu, gv, a8, gw, gx, gy, gz, cp, gA, nj, nk, nl, gB, gC, nm int32
	var nn, af, gD, no, np, a9, ba, gE, gF, nq, bb, gG, gH, z, gI, gJ int32
	var gK, gL, dj, cq, nr, ns, C, nt, nu, ag, nv, nw, bc, nx, bd, gM int32
	var gN, be, gO, gP, gQ, gR, ny, bf, gS, gT, gU, bg, gV, gW, gX, gY int32
	var bh, gZ, g0, g1, g2, dk, g3, nz, nA, nB, g4, g5, nC, nD, bi, nE int32
	var nF, bj, g6, g7, cr, g8, nG, nH, nI, g9, ha, nJ, nK, bk, hb, s int32
	var hc, hd, he, d, hf, hg, hh, e, o, nL, nM, nN, nO, n, dl, hi int32
	var nP, nQ, g, nR, nS, hj, hk, c, hl, nT, nU, nV, hm, nW, nX, nY int32
	var hn, nZ, n0, n1, ho, n2, n3, n4, hp, n5, n6, n7, hq, n8, n9, oa int32
	var hr, ob, oc, od, hs, oe, of, og, ht, oh, oi, oj, hu, ok, ol, om int32
	var hv, on, oo, op, hw, oq, or, os, hx, ot, ou, ov, hy, ow, ox, oy int32
	var hz, oz, oA, oB, hA, oC, oD, oE, hB, oF, oG, oH, hC, oI, oJ, oK int32
	var hD, oL, oM, oN, hE, oO, oP, oQ, hF, oR, oS, oT, hG, oU, oV, oW int32
	var hH, oX, oY, oZ, hI, o0, o1, o2, hJ, o3, o4, o5, hK, o6, o7, o8 int32
	var hL, o9, pa, pb, hM, pc, pd, pe, hN, pf, pg, ph, hO, pi, pj, pk int32
	var hP, pl, pm, pn, hQ, po, pp, pq, hR, pr, ps, pt, hS, pu, pv, pw int32
	var hT, px, py, pz, hU, pA, pB, pC, hV, pD, pE, pF, hW, pG, pH, pI int32
	var hX, pJ, pK, pL, hY, pM, pN, pO, hZ, pP, pQ, pR, h0, pS, pT, pU int32
	var h1, pV, pW, pX, h2, pY, pZ, p0, h3, p1, p2, p3, h4, p4, p5, p6 int32
	var h5, p7, p8, p9, h6, qa, qb, qc, qd, qe, qf, h7, qg, qh, h8, h9 int32
	var ia, qi, qj, ar, qk, ib, ql, qm, qn, ic, id, ie, ig, ih, ii, ij int32
	var ik, il, im, qo, qp, bl, dm, qq, in, qr, as, io, bm, ip, iq, ir int32
	var is, it, iu, iv, iw, qs, qt, qu, ix, iy, qv, qw, T, iz, qx, qy int32
	var by, cs, qz, qA, at, iA, iB, U, iC, iD, qB, qC, qD, iE, iF, qE int32
	var qF, qG, dn, bz, qH, qI, qJ, qK, au, qL, bA, iG, bB, iH, iI, iJ int32
	var iK, iL, bn, iM, iN, iO, iP, iQ, iR, qM, qN, qO, iS, iT, qP, qQ int32
	var V, ct, D, iU, iV, qR, qS, qT, iW, iX, qU, qV, qW, do, bC, qX int32
	var qY, qZ, q0, av, q1, bD, iY, bo, iZ, i0, i1, i2, i3, i4, q2, q3 int32
	var q4, i5, i6, q5, q6, aw, W, i7, i8, q7, q8, q9, i9, ja, ra, rb int32
	var rc, dp, bE, rd, re, rf, rg, ax, rh, bF, jb, bp, jc, jd, je, jf int32
	var jg, jh, ri, rj, rk, ji, jj, A, jk, cu, jl, rl, rm, rn, jm, jn int32
	var ro, rp, rq, jo, jp, rr, rs, rt, dq, bG, ru, rv, rw, rx, X, ry int32
	var rz, dr, jq, bH, jr, js, rA, rB, rC, jt, ju, rD, rE, bq, rF, rG int32
	var bI, ds, jv, br, jw, jx, jy, jz, jA, jB, rH, rI, rJ, jC, jD, bs int32
	var jE, jF, rK, rL, rM, jG, jH, E, F, G, jI, dt, du, jJ, jK, jL int32
	var jM, jN, jO, jP, jQ, cv, cw, cx, dv, dw, dx, dy, jR, dz, dA, dB int32
	var jS, R, S, jT, t, u, v, w, jU, cy, cz, cA, Y, Z, aa, ab int32
	var jV, f, h, i, j, k, l, jW, jX, H, I, J, K, L, jY, jZ int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, ay, bS, j0, j1, cB, cC, cD int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, j2, j3, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, j4, j5, b5, b6, b7, b8, b9, az, aA int32
	var aB, aC, aD, j6, j7, aE, aF, aG, aH, j8, j9, ka, dC, dD, kb, kc int32
	var rN, rO, rP, dE, dF, kd, ke, kf, kg, p, q, r, rQ, kh, rR, rS int32
	var dG, ki, cN, rT, kj, kk, rU, rV, rW, rX, ac, rY, rZ, kl, dH, dI int32
	var r0, r1 int64
	_, _, _, _, _, _ = kv, qk, qL, q1, rh, ry
	km = m.G0
	b = km - 256
	m.G0 = b
	kn = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[102])))
	if dJ == 0 {
		goto bo
	}
	if dJ != l0 {
		goto bp
	}
	dH = 0
	dI = b
B:
	m.G0 = dI + 256
	return dH
bo:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dK {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dK + 1
bq:
	dL = m.G1
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[102]))) = l0
	ca = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[103]))) = ca
	cO = 0
	if ca != 0 {
		goto br
	}
	p = b
	q = cO
	r = 1
b:
	rQ = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[102])))
	if kh == 0 {
		goto bs
	}
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[103])))
	if q^1|base.B2i32(rS == 0) != 0 {
		cN = kh
		goto bt
	}
	dG = m.G1
	Fn7373(m, dG+56212, r, dG+3081)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[102])))
	if ki == 0 {
		ac = p
		goto g
	}
	cN = ki
bt:
	rT = m.G1
	*(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[102]))) = 0
	kj = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kj {
		ac = p
		goto g
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kk
	if kk != 0 {
		ac = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
	ac = p
g:
	rY = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[102])))
	if rZ != 0 {
		goto bu
	}
	kl = -1
bv:
	dH = kl
	dI = ac
	goto B
bp:
	ko = m.G1
	kp = m.G6
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	m.Env.PyErr_SetString(m, kq, ko+120687)
	a = m.M
	dH = -1
	dI = b
	goto B
br:
	dM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dM {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dM + 1
bw:
	dN = m.G1
	dO = m.Env.PyImport_AddModuleRef(m, dN+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[104]))) = dO
	if dO == 0 {
		p = b
		q = cO
		r = 1
		goto b
	}
	dP = m.G1
	dQ = m.Env.PyImport_AddModuleRef(m, dP+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[105]))) = dQ
	if dQ == 0 {
		p = b
		q = cO
		r = 1
		goto b
	}
	dR = 0
	cP = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[102])))
	ks = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[104])))
	kt = m.Env.PyObject_SetAttrString(m, kr, cP+93996, ks)
	a = m.M
	if !(dR <= kt) {
		p = b
		q = dR
		r = 1
		goto b
	}
	ku = m.G7
	cQ = *(*int32)(unsafe.Add(a, uint32(ku)))
	if cQ&-65536 == 51314688 {
		goto bx
	}
	dS = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cQ) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cQ)>>(uint(dS)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cR + 56217
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR + 53884
	dT = b + 48
	kv = m.Env.PyOS_snprintf(m, dT, int32(200), cR+71310, b+dS)
	a = m.M
	dU = 1
	cS = 0
	kw = m.Env.PyErr_WarnEx(m, cS, dT, dU)
	a = m.M
	if kw < cS {
		p = b
		q = cS
		r = dU
		goto b
	}
bx:
	dV = 0
	kx = m.G1
	dW = m.Env.PyTuple_New(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[106]))) = dW
	if dW == 0 {
		p = b
		q = dV
		r = 1
		goto b
	}
	dX = 0
	dY = m.G1
	dZ = m.Env.PyBytes_FromStringAndSize(m, dY+122704, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[107]))) = dZ
	if dZ == 0 {
		p = b
		q = dX
		r = 1
		goto b
	}
	d0 = 0
	d1 = m.G1
	d2 = m.Env.PyUnicode_FromStringAndSize(m, d1+122704, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[108]))) = d2
	if d2 == 0 {
		p = b
		q = d0
		r = 1
		goto b
	}
	cT = 0
	x = m.Env.PyBytes_FromStringAndSize(m, cT, int32(3213))
	a = m.M
	if x == cT {
		p = b
		q = cT
		r = 1
		goto b
	}
	bt = x + 16
	d3 = 0
	d4 = d3
	cU = d3
by:
	ky = m.G1
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(ky+470112+cU))))
	aI = d4
	cb = kz | 65280
	ah = cU + 1
bz:
	if cb&1 == 0 {
		goto bA
	}
	kA = m.G1
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(kA+470112+ah))))
	*(*uint8)(unsafe.Add(a, uint32(bt+aI))) = uint8(kB)
	d5 = 1
	cd = aI + d5
	ce = ah + d5
bB:
	if 3213 <= uint32(cd) {
		goto bC
	}
	if cb&512 == 0 {
		d4 = cd
		cU = ce
		goto by
	}
	aI = cd
	cb = int32(uint32(cb) >> 1)
	ah = ce
	goto bz
bC:
	if ce != 2082 {
		goto bD
	}
	cZ = 0
	cf = cZ
	c0 = cZ
	c1 = cZ
bE:
	kF = m.G1
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(kF+469392+cf))))
	d9 = kG & 127
	ea = 0
	cg = m.Env.PyUnicode_DecodeUTF8(m, bt+c0, d9, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg
	if cg == ea {
		ch = cg
		goto C
	}
	if uint32(c1) < 45 {
		ch = cg
		goto C
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ch = kH
C:
	if ch != 0 {
		goto bF
	}
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto D
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	p = b
	q = 0
	r = 1
	goto b
bA:
	d6 = ah + 2
	kC = m.G1
	d7 = kC + 470112 + ah
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(d7))))
	cV = d8 & 255
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(d7+1))))
	if d8 <= -1 {
		goto bG
	}
	cW = d6
	cc = bu
	cX = cV
E:
	cY = cc + 3
	if cY == 0 {
		goto bH
	}
	base.MemoryCopy(m, bt+aI, bt+(aI-(cX+cc))+-3, cY)
bH:
	cd = cY + aI
	ce = cW
	goto bB
bG:
	if !(base.I32_extend8_s(bu) < 0) {
		cW = d6
		cc = bu & 31
		cX = bu<<2&384 + cV
		goto E
	}
	kD = m.G1
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(kD+470112+ah+2))))
	cW = ah + 3
	cc = kE
	cX = bu<<7&16256 + cV
	goto E
F:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = b
	q = kf
	r = kg
	goto b
bD:
	rN = m.G1
	rO = m.G6
	rP = *(*int32)(unsafe.Add(a, uint32(rO)))
	m.Env.PyErr_SetString(m, rP, rN+70322)
	a = m.M
	dE = 1
	dF = 0
	kd = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kd {
		p = b
		q = dF
		r = dE
		goto b
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ke
	if ke != 0 {
		p = b
		q = dF
		r = dE
		goto b
	}
	kf = dF
	kg = dE
	goto F
bI:
	kJ = m.G1
	bv = bt + ed
	ef = m.Env.PyBytes_FromStringAndSize(m, bv, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[109]))) = ef
	if ef == 0 {
		goto j
	}
	kK = m.G1
	eg = m.Env.PyBytes_FromStringAndSize(m, bv+7, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[110]))) = eg
	if eg == 0 {
		goto j
	}
	kL = m.G1
	eh = m.Env.PyBytes_FromStringAndSize(m, bv+12, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[111]))) = eh
	if eh == 0 {
		goto j
	}
	kM = m.G1
	ei = m.Env.PyBytes_FromStringAndSize(m, bv+19, int32(132))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[112]))) = ei
	if ei == 0 {
		goto j
	}
	kN = m.G1
	ej = m.Env.PyBytes_FromStringAndSize(m, bv+151, int32(61))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[113]))) = ej
	if ej == 0 {
		goto j
	}
	ek = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ek {
		goto G
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = el
	if el != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
G:
	c2 = 156
bJ:
	em = 1
	en = 0
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO+967012+c2)))
	kQ = m.Env.PyObject_Hash(m, kP)
	a = m.M
	if kQ == -1 {
		p = b
		q = en
		r = em
		goto b
	}
	eo = c2 + 4
	if eo != 896 {
		c2 = eo
		goto bJ
	}
	kR = m.G1
	ep = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[114]))) = ep
	if ep == 0 {
		p = b
		q = en
		r = em
		goto b
	}
	kS = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = kS
	eq = 1
	bw = m.Env.PyTuple_Pack(m, eq, b)
	a = m.M
	if bw == 0 {
		goto bK
	}
	er = m.G1
	es = Fn7356(m, 0, er+837312, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[115]))) = es
	et = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < et {
		ev = es
		goto bL
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = eu
	if eu != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bM:
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[115])))
	ev = kU
bL:
	if ev != 0 {
		goto H
	}
bK:
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV == 0 {
		goto H
	}
	p = b
	q = eq
	r = 1
	goto b
bF:
	kI = m.G1
	*(*int32)(unsafe.Add(a, uint32(kI+967012+cf+156))) = ch
	ed = c0 + d9
	ee = c1 + 1
	if ee != 180 {
		cf = cf + 4
		c0 = ed
		c1 = ee
		goto bE
	}
	goto bI
j:
	dC = 1
	dD = 0
	kb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kb {
		p = b
		q = dD
		r = dC
		goto b
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kc
	if kc == 0 {
		kf = dD
		kg = dC
		goto F
	}
	p = b
	q = dD
	r = dC
	goto b
H:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW != 0 {
		goto d
	}
	kX = m.Env.PyErr_Occurred(m)
	a = m.M
	if kX != 0 {
		goto d
	}
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[116])))
	if kZ == 0 {
		goto bN
	}
	c3 = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[102])))
	k1 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[117])))
	k2 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[118])))
	k3 = m.Env.PyObject_SetAttr(m, k0, k1, k2)
	a = m.M
	if k3 < 0 {
		goto d
	}
bN:
	c4 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c4 == 0 {
		goto d
	}
	k4 = m.G1
	k5 = m.Env.PyDict_GetItemString(m, c4, k4+56217)
	a = m.M
	if k5 != 0 {
		goto bO
	}
	ew = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[102])))
	k7 = m.Env.PyDict_SetItemString(m, c4, ew+56217, k6)
	a = m.M
	if k7 < 0 {
		goto d
	}
bO:
	B = m.G1
	ci = m.G9
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[119]))) = ci
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[120]))) = ci
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[121]))) = ci
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[122]))) = ci
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[123]))) = B + 967868
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[124]))) = B + 967720
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[125]))) = B + 967668
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[126]))) = B + 967636
	k8 = Fn7357(m)
	a = m.M
	if k8 < 0 {
		goto d
	}
	k9 = Fn7358(m)
	a = m.M
	if k9 < 0 {
		goto d
	}
	la = Fn7359(m)
	a = m.M
	if la < 0 {
		goto d
	}
	lb = Fn7360(m)
	a = m.M
	if lb < 0 {
		goto d
	}
	N = 1
	bx = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[127])))
	aJ = Fn7361(m, ld, bx, bx, bx, bx)
	a = m.M
	if aJ != 0 {
		goto bP
	}
	p = b
	q = N
	r = 5
	goto b
d:
	ka = 1
	p = b
	q = ka
	r = ka
	goto b
bP:
	ex = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[103])))
	lf = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[127])))
	lg = m.Env.PyDict_SetItem(m, le, lf, aJ)
	a = m.M
	if 0 <= lg {
		goto bQ
	}
	Y = aJ
	Z = 5
	aa = bx
	ab = 0
h:
	jV = 0
	f = Y
	h = Z
	i = aa
	j = jV
	k = jV
	l = ab
a:
	jW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jW {
		goto I
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jX
	if jX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if j == 0 {
		bJ = h
		bK = i
		bL = k
		bM = l
		goto p
	}
	H = h
	I = i
	J = j
	K = k
	L = l
i:
	jY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jY {
		bJ = H
		bK = I
		bL = K
		bM = L
		goto p
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jZ
	if jZ != 0 {
		bJ = H
		bK = I
		bL = K
		bM = L
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bJ = H
	bK = I
	bL = K
	bM = L
p:
	bN = 0
	if bL == bN {
		cB = bN
		cC = bJ
		cD = bK
		cE = bN
		cF = bM
		goto J
	}
	bO = bJ
	bP = bK
	bQ = bN
	bR = bN
	ay = bL
	bS = bM
k:
	j0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < j0 {
		goto K
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = j1
	if j1 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	cB = bR
	cC = bO
	cD = bP
	cE = bQ
	cF = bS
J:
	if cF == 0 {
		bT = cB
		bU = b
		bV = N
		bW = cC
		bX = cD
		bY = cE
		goto q
	}
	cG = cB
	cH = b
	cI = N
	cJ = cC
	cK = cD
	cL = cE
	cM = cF
bR:
	j2 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < j2 {
		bT = cG
		bU = cH
		bV = cI
		bW = cJ
		bX = cK
		bY = cL
		goto q
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = j3
	if j3 != 0 {
		bT = cG
		bU = cH
		bV = cI
		bW = cJ
		bX = cK
		bY = cL
		goto q
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	bT = cG
	bU = cH
	bV = cI
	bW = cJ
	bX = cK
	bY = cL
q:
	if bX == 0 {
		b5 = bT
		b6 = bU
		b7 = bV
		b8 = bW
		b9 = bY
		goto r
	}
	bZ = bT
	b0 = bU
	b1 = bV
	b2 = bW
	b3 = bX
	b4 = bY
L:
	j4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < j4 {
		b5 = bZ
		b6 = b0
		b7 = b1
		b8 = b2
		b9 = b4
		goto r
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = j5
	if j5 != 0 {
		b5 = bZ
		b6 = b0
		b7 = b1
		b8 = b2
		b9 = b4
		goto r
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	b5 = bZ
	b6 = b0
	b7 = b1
	b8 = b2
	b9 = b4
r:
	if b5 == 0 {
		aE = b6
		aF = b7
		aG = b8
		aH = b9
		goto s
	}
	az = b5
	aA = b6
	aB = b7
	aC = b8
	aD = b9
l:
	j6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < j6 {
		aE = aA
		aF = aB
		aG = aC
		aH = aD
		goto s
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = j7
	if j7 != 0 {
		aE = aA
		aF = aB
		aG = aC
		aH = aD
		goto s
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	aE = aA
	aF = aB
	aG = aC
	aH = aD
s:
	if aH == 0 {
		p = aE
		q = aF
		r = aG
		goto b
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < j8 {
		p = aE
		q = aF
		r = aG
		goto b
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = j9
	if j9 != 0 {
		p = aE
		q = aF
		r = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	p = aE
	q = aF
	r = aG
	goto b
bQ:
	ey = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ey {
		goto M
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ez
	if ez != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
M:
	eA = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lh
	c5 = 0
	li = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[129])))
	ai = Fn7361(m, li, b+48, 1, c5, c5)
	a = m.M
	if ai == 0 {
		p = b
		q = 1
		r = 6
		goto b
	}
	eB = 6
	lj = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[128])))
	aK = Fn7362(m, ai, eC)
	a = m.M
	if aK == 0 {
		cy = ai
		cz = eB
		cA = c5
		goto m
	}
	eD = 0
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[103])))
	lm = m.Env.PyDict_SetItem(m, ll, eC, aK)
	a = m.M
	if lm < eD {
		t = ai
		u = eB
		v = eD
		w = aK
		goto c
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eE {
		goto N
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eF
	if eF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
N:
	eG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eG {
		goto O
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eH
	if eH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
O:
	eI = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ln
	c6 = 0
	lo = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[131])))
	aj = Fn7361(m, lo, b+48, 1, c6, c6)
	a = m.M
	if aj != 0 {
		goto bS
	}
	p = b
	q = 1
	r = 7
	goto b
m:
	Y = cy
	Z = cz
	aa = cA
	ab = 0
	goto h
c:
	jU = 0
	f = t
	h = u
	i = v
	j = w
	k = jU
	l = jU
	goto a
bS:
	eJ = 7
	lp = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[130])))
	aL = Fn7362(m, aj, eK)
	a = m.M
	if aL == 0 {
		cy = aj
		cz = eJ
		cA = c6
		goto m
	}
	eL = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[103])))
	ls = m.Env.PyDict_SetItem(m, lr, eK, aL)
	a = m.M
	if ls < eL {
		t = aj
		u = eJ
		v = eL
		w = aL
		goto c
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eM {
		goto P
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eN
	if eN != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
P:
	eO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eO {
		goto Q
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eP
	if eP != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Q:
	ad = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lv
	r0 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = r0
	lw = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ly
	eQ = 8
	lz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[139])))
	eR = 0
	aM = Fn7361(m, lz, b+48, eQ, eR, eR)
	a = m.M
	if aM == 0 {
		p = b
		q = 1
		r = eQ
		goto b
	}
	ak = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lC
	r1 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = r1
	lD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lF
	c7 = 0
bT:
	eS = *(*int32)(unsafe.Add(a, uint32(b+48+c7)))
	aN = Fn7362(m, aM, eS)
	a = m.M
	if aN == 0 {
		goto R
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[103])))
	lI = m.Env.PyDict_SetItem(m, lH, eS, aN)
	a = m.M
	if lI < 0 {
		goto R
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eT {
		goto S
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU
	if eU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
S:
	eV = c7 + 4
	if eV != 32 {
		c7 = eV
		goto bT
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eW {
		goto T
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eX
	if eX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
T:
	cj = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lL
	c8 = 0
	lM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[143])))
	y = Fn7361(m, lM, b+48, 3, c8, c8)
	a = m.M
	if y != 0 {
		goto bU
	}
	p = b
	q = 1
	r = 10
	goto b
e:
	jT = 0
	Y = R
	Z = S
	aa = jT
	ab = jT
	goto h
U:
	fL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fL {
		goto V
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fM
	if fM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	if fK == 0 {
		goto n
	}
	de = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[145])))
	fN = 1
	mx = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[146])))
	ap = Fn7361(m, mw, b+48, fN, mx, fN)
	a = m.M
	if ap != 0 {
		goto bV
	}
	p = b
	q = 1
	r = 18
	goto b
R:
	t = aM
	u = 8
	v = 0
	w = aN
	goto c
bU:
	c9 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[142])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[141])))
	aO = 10
	e0 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[140])))
	aP = Fn7362(m, y, e0)
	a = m.M
	if aP == 0 {
		cy = y
		cz = aO
		cA = c8
		goto m
	}
	e1 = 0
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[103])))
	lP = m.Env.PyDict_SetItem(m, lO, e0, aP)
	a = m.M
	if lP < e1 {
		t = y
		u = aO
		v = e1
		w = aP
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < e2 {
		goto W
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = e3
	if e3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
W:
	aQ = Fn7362(m, y, eZ)
	a = m.M
	if aQ == 0 {
		R = y
		S = aO
		goto e
	}
	e4 = 0
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[103])))
	lS = m.Env.PyDict_SetItem(m, lR, eZ, aQ)
	a = m.M
	if lS < e4 {
		t = y
		u = aO
		v = e4
		w = aQ
		goto c
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e5 {
		goto X
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e6
	if e6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
X:
	aR = Fn7362(m, y, eY)
	a = m.M
	if aR == 0 {
		R = y
		S = aO
		goto e
	}
	e7 = 0
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[103])))
	lV = m.Env.PyDict_SetItem(m, lU, eY, aR)
	a = m.M
	if lV < e7 {
		t = y
		u = aO
		v = e7
		w = aR
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e8 {
		goto Y
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e9
	if e9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
Y:
	fa = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fa {
		goto Z
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fb
	if fb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	da = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[148])))
	fc = 1
	lY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[149])))
	al = Fn7361(m, lX, b+48, fc, lY, fc)
	a = m.M
	if al == 0 {
		p = b
		q = 1
		r = 12
		goto b
	}
	fd = 12
	lZ = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[147])))
	aS = Fn7362(m, al, fe)
	a = m.M
	if aS == 0 {
		R = al
		S = fd
		goto e
	}
	ff = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[103])))
	l3 = m.Env.PyDict_SetItem(m, l2, fe, aS)
	a = m.M
	if l3 < ff {
		t = al
		u = fd
		v = ff
		w = aS
		goto c
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < fg {
		goto aa
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = fh
	if fh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aa:
	fi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fi {
		goto ab
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fj
	if fj != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ab:
	db = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[151])))
	fk = 1
	l6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[152])))
	am = Fn7361(m, l5, b+48, fk, l6, fk)
	a = m.M
	if am == 0 {
		p = b
		q = 1
		r = 13
		goto b
	}
	fl = 13
	l7 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[150])))
	aT = Fn7362(m, am, fm)
	a = m.M
	if aT == 0 {
		R = am
		S = fl
		goto e
	}
	fn = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[103])))
	ma = m.Env.PyDict_SetItem(m, l9, fm, aT)
	a = m.M
	if ma < fn {
		t = am
		u = fl
		v = fn
		w = aT
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fo {
		goto ac
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fp
	if fp != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ac:
	fq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fq {
		goto ad
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fr
	if fr != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ad:
	dc = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[154])))
	fs = 1
	md = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[155])))
	an = Fn7361(m, mc, b+48, fs, md, fs)
	a = m.M
	if an == 0 {
		p = b
		q = 1
		r = 14
		goto b
	}
	ft = 14
	me = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[153])))
	aU = Fn7362(m, an, fu)
	a = m.M
	if aU == 0 {
		R = an
		S = ft
		goto e
	}
	fv = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[103])))
	mh = m.Env.PyDict_SetItem(m, mg, fu, aU)
	a = m.M
	if mh < fv {
		t = an
		u = ft
		v = fv
		w = aU
		goto c
	}
	fw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fw {
		goto ae
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fx
	if fx != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ae:
	fy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fy {
		goto af
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fz
	if fz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
af:
	dd = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[127])))
	fA = 1
	mk = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[157])))
	ao = Fn7361(m, mj, b+48, fA, mk, fA)
	a = m.M
	if ao == 0 {
		p = b
		q = 1
		r = 15
		goto b
	}
	fB = 15
	ml = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[156])))
	aV = Fn7362(m, ao, fC)
	a = m.M
	if aV == 0 {
		R = ao
		S = fB
		goto e
	}
	fD = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[103])))
	mo = m.Env.PyDict_SetItem(m, mn, fC, aV)
	a = m.M
	if mo < fD {
		t = ao
		u = fB
		v = fD
		w = aV
		goto c
	}
	fE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fE {
		goto ag
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fF
	if fF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ag:
	fG = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fG {
		goto ah
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fH
	if fH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ah:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[132])))
	O = Fn7363(m, mq)
	a = m.M
	if O == 0 {
		p = b
		q = 1
		r = 17
		goto b
	}
	mr = m.G22
	if O == mr {
		goto ai
	}
	ms = m.G21
	if O == ms {
		goto ai
	}
	mt = m.G5
	if O != mt {
		goto bW
	}
ai:
	mu = m.G22
	fK = base.B2i32(O == mu)
	goto U
bW:
	fI = 0
	fJ = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if fI <= fJ {
		fK = fJ
		goto U
	}
	Y = O
	Z = 17
	aa = fI
	ab = 0
	goto h
n:
	df = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[103])))
	mO = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[158])))
	mP = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[159])))
	mQ = m.Env.PyDict_SetItem(m, mN, mO, mP)
	a = m.M
	if 0 <= mQ {
		goto bX
	}
	p = b
	q = 1
	r = 21
	goto b
bV:
	fO = 18
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[144])))
	aW = Fn7362(m, ap, mz)
	a = m.M
	if aW == 0 {
		R = ap
		S = fO
		goto e
	}
	fP = 0
	fQ = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[103])))
	mB = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[160])))
	mC = m.Env.PyDict_SetItem(m, mA, mB, aW)
	a = m.M
	if mC < fP {
		t = ap
		u = fO
		v = fP
		w = aW
		goto c
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fR {
		goto aj
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fS
	if fS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aj:
	fT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fT {
		goto ak
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fU
	if fU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ak:
	ck = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[163])))
	mG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[164])))
	P = Fn7361(m, mF, b+48, 2, mG, 1)
	a = m.M
	if P == 0 {
		p = b
		q = 1
		r = 19
		goto b
	}
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[162])))
	cl = 19
	fX = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[161])))
	aX = Fn7362(m, P, fX)
	a = m.M
	if aX == 0 {
		R = P
		S = cl
		goto e
	}
	fY = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[103])))
	mJ = m.Env.PyDict_SetItem(m, mI, fX, aX)
	a = m.M
	if mJ < fY {
		t = P
		u = cl
		v = fY
		w = aX
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fZ {
		goto al
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = f0
	if f0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
al:
	aY = Fn7362(m, P, fW)
	a = m.M
	if aY == 0 {
		R = P
		S = cl
		goto e
	}
	f1 = 0
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[103])))
	mM = m.Env.PyDict_SetItem(m, mL, fW, aY)
	a = m.M
	if mM < f1 {
		t = P
		u = cl
		v = f1
		w = aY
		goto c
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f2 {
		goto am
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = f3
	if f3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
am:
	f4 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < f4 {
		goto n
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = f5
	if f5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto n
bX:
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[136])))
	ae = Fn7363(m, mS)
	a = m.M
	if ae == 0 {
		p = b
		q = 1
		r = 24
		goto b
	}
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[165])))
	cm = 0
	dg = 24
	mV = m.G28
	aZ = Fn7364(m, mV, mU)
	a = m.M
	if aZ == cm {
		cy = ae
		cz = dg
		cA = cm
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ
	mW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mW
	mX = m.G42
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mX
	mY = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mY
	mZ = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mZ
	m0 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = m2
	a0 = m.Env.PyTuple_FromArray(m, b+48, int32(7))
	a = m.M
	if a0 == 0 {
		t = ae
		u = dg
		v = cm
		w = aZ
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f6 {
		goto an
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f7
	if f7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
an:
	a1 = Fn7364(m, ae, a0)
	a = m.M
	if a1 == 0 {
		f8 = 0
		f = ae
		h = dg
		i = cm
		j = f8
		k = a0
		l = f8
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f9 {
		goto ao
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ga
	if ga != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ao:
	gb = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gb {
		goto ap
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gc
	if gc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ap:
	dh = 0
	gd = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[103])))
	m4 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[165])))
	m5 = m.Env.PyDict_SetItem(m, m3, m4, a1)
	a = m.M
	if dh <= m5 {
		goto bY
	}
	E = 24
	F = a1
	G = dh
f:
	jI = 0
	H = E
	I = jI
	J = F
	K = G
	L = jI
	goto i
t:
	jS = 0
	H = dz
	I = jS
	J = dA
	K = jS
	L = dB
	goto i
u:
	jR = 0
	bO = dv
	bP = jR
	bQ = dw
	bR = dx
	ay = dy
	bS = jR
	goto k
o:
	dv = cv
	dw = cw
	dx = 0
	dy = cx
	goto u
aq:
	jQ = 0
	bO = jN
	bP = jQ
	bQ = jO
	bR = jQ
	ay = af
	bS = jP
	goto k
ar:
	jM = 0
	H = jJ
	I = jK
	J = jL
	K = jM
	L = jM
	goto i
as:
	p = b
	q = 1
	r = 1218
	goto b
at:
	cv = iz
	cw = 0
	cx = T
	goto o
v:
	bO = 1218
	bP = du
	bQ = U
	bR = at
	ay = T
	bS = 0
	goto k
au:
	p = b
	q = 1
	r = 1223
	goto b
av:
	p = b
	q = 1
	r = 1227
	goto b
w:
	dv = 1227
	dw = dt
	dx = aw
	dy = W
	goto u
bY:
	ge = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ge {
		goto aw
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gf
	if gf != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aw:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[165])))
	a2 = Fn7363(m, m7)
	a = m.M
	if a2 == 0 {
		p = b
		q = 1
		r = 25
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	m8 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m8
	a3 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if a3 == 0 {
		E = 25
		F = a2
		G = dh
		goto f
	}
	gg = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gg {
		goto ax
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gh
	if gh != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ax:
	m9 = m.G9
	a4 = Fn7364(m, m9, a3)
	a = m.M
	if a4 == 0 {
		cn = 0
		bO = 25
		bP = cn
		bQ = cn
		bR = cn
		ay = a3
		bS = cn
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gi {
		goto ay
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gj
	if gj != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ay:
	co = 0
	gk = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[103])))
	nb = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[166])))
	nc = m.Env.PyDict_SetItem(m, na, nb, a4)
	a = m.M
	if !(co <= nc) {
		dz = 25
		dA = a4
		dB = co
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gl {
		goto az
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gm
	if gm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
az:
	nd = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[128])))
	Q = Fn7363(m, ne)
	a = m.M
	if Q == 0 {
		p = b
		q = 1
		r = 27
		goto b
	}
	gn = 27
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[133])))
	a5 = Fn7363(m, ng)
	a = m.M
	if a5 == 0 {
		dz = gn
		dA = Q
		dB = co
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	aq = Fn7365(m, b+48, 1)
	a = m.M
	if aq == 0 {
		H = gn
		I = 0
		J = Q
		K = a5
		L = co
		goto i
	}
	gp = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gp {
		goto aA
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gq
	if gq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aA:
	di = 0
	gr = 27
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[133])))
	a6 = Fn7363(m, ni)
	a = m.M
	if a6 == di {
		t = aq
		u = gr
		v = di
		w = Q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	a7 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if a7 == 0 {
		f = aq
		h = gr
		i = di
		j = Q
		k = a6
		l = 0
		goto a
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gs {
		goto aB
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gt
	if gt != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aB:
	gu = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gu {
		goto aC
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gv
	if gv != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aC:
	a8 = Fn7364(m, Q, a7)
	a = m.M
	if a8 == 0 {
		dz = 27
		dA = Q
		dB = a7
		goto t
	}
	gw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gw {
		goto aD
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gx
	if gx != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aD:
	gy = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gy {
		goto aE
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gz
	if gz != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aE:
	cp = 0
	gA = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[103])))
	nk = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[167])))
	nl = m.Env.PyDict_SetItem(m, nj, nk, a8)
	a = m.M
	if !(cp <= nl) {
		cv = 27
		cw = cp
		cx = a8
		goto o
	}
	gB = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gB {
		goto aF
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gC
	if gC != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aF:
	nm = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[128])))
	af = Fn7363(m, nn)
	a = m.M
	if af == 0 {
		p = b
		q = 1
		r = 29
		goto b
	}
	gD = 29
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[166])))
	a9 = Fn7363(m, np)
	a = m.M
	if a9 == 0 {
		cv = gD
		cw = cp
		cx = af
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = Fn7365(m, b+48, 1)
	a = m.M
	if ba == 0 {
		jN = gD
		jO = cp
		jP = a9
		goto aq
	}
	gE = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gE {
		goto aG
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gF
	if gF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aG:
	nq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	bb = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bb == 0 {
		E = 29
		F = ba
		G = af
		goto f
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gG {
		goto aH
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gH
	if gH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aH:
	z = Fn7364(m, af, bb)
	a = m.M
	if z == 0 {
		jN = 29
		jO = 0
		jP = bb
		goto aq
	}
	gI = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gI {
		goto aI
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gJ
	if gJ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aI:
	gK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gK {
		goto aJ
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gL
	if gL != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aJ:
	dj = 29
	cq = 0
	nr = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[128])))
	C = Fn7363(m, ns)
	a = m.M
	if C == cq {
		jJ = dj
		jK = cq
		jL = z
		goto ar
	}
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[166])))
	ag = Fn7363(m, nu)
	a = m.M
	if ag == 0 {
		H = dj
		I = cq
		J = z
		K = 0
		L = C
		goto i
	}
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[133])))
	bc = Fn7363(m, nw)
	a = m.M
	if bc == 0 {
		H = dj
		I = cq
		J = z
		K = ag
		L = C
		goto i
	}
	nx = m.G8
	bd = Fn7364(m, nx, bc)
	a = m.M
	if bd == 0 {
		f = bc
		h = 29
		i = 0
		j = z
		k = ag
		l = C
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gM {
		goto aK
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gN
	if gN != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	be = Fn7365(m, b+48, 2)
	a = m.M
	if be == 0 {
		H = 29
		I = bd
		J = z
		K = ag
		L = C
		goto i
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gO {
		goto aL
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gP
	if gP != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aL:
	gQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gQ {
		goto aM
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gR
	if gR != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aM:
	ny = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ny
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be
	bf = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bf == 0 {
		gS = 0
		f = be
		h = 29
		i = gS
		j = z
		k = gS
		l = C
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gT {
		goto aN
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gU
	if gU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aN:
	bg = Fn7364(m, C, bf)
	a = m.M
	if bg == 0 {
		H = 29
		I = bf
		J = z
		K = 0
		L = C
		goto i
	}
	gV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gV {
		goto aO
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gW
	if gW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aO:
	gX = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gX {
		goto aP
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gY
	if gY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aP:
	bh = Fn7366(m, z, bg)
	a = m.M
	if bh == 0 {
		t = bg
		u = 29
		v = 0
		w = z
		goto c
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gZ {
		goto aQ
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g0
	if g0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aQ:
	g1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g1 {
		goto aR
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g2
	if g2 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aR:
	dk = 0
	g3 = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[103])))
	nA = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[168])))
	nB = m.Env.PyDict_SetItem(m, nz, nA, bh)
	a = m.M
	if !(dk <= nB) {
		bZ = 0
		b0 = b
		b1 = N
		b2 = 29
		b3 = bh
		b4 = dk
		goto L
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < g4 {
		goto aS
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = g5
	if g5 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aS:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[134])))
	bi = Fn7363(m, nD)
	a = m.M
	if bi == 0 {
		p = b
		q = 1
		r = 31
		goto b
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[169])))
	bj = Fn7364(m, bi, nF)
	a = m.M
	if bj == 0 {
		bZ = 0
		b0 = b
		b1 = N
		b2 = 31
		b3 = bi
		b4 = dk
		goto L
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < g6 {
		goto aT
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = g7
	if g7 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aT:
	cr = 0
	g8 = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[103])))
	nH = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[170])))
	nI = m.Env.PyDict_SetItem(m, nG, nH, bj)
	a = m.M
	if !(cr <= nI) {
		Y = bj
		Z = 31
		aa = 0
		ab = cr
		goto h
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g9 {
		goto aU
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ha
	if ha != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aU:
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[140])))
	bk = Fn7363(m, nK)
	a = m.M
	if bk == 0 {
		p = b
		q = 1
		r = 34
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bk
	hb = 34
	s = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if s == 0 {
		Y = bk
		Z = hb
		aa = 0
		ab = cr
		goto h
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hc {
		goto aV
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hd
	if hd != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aV:
	he = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < he {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = he + 1
bZ:
	d = Fn7367(m, s)
	a = m.M
	if d == 0 {
		hf = 0
		f = s
		h = hb
		i = s
		j = hf
		k = hf
		l = cr
		goto a
	}
	hg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hg {
		goto aW
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hh
	if hh != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aW:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		jJ = 34
		jK = s
		jL = d
		goto ar
	}
	o = 34
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[171])))
	nN = m.G21
	nO = m.Env.PyDict_SetItem(m, e, nM, nN)
	a = m.M
	if nO < 0 {
		t = e
		u = o
		v = s
		w = d
		goto c
	}
	n = Fn7368(m, d, e)
	a = m.M
	if n == 0 {
		t = e
		u = o
		v = s
		w = d
		goto c
	}
	dl = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[172])))
	nP = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[173])))
	nQ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[174])))
	g = Fn7369(m, n, d, hi, hi, e, nP, nQ)
	a = m.M
	if g == 0 {
		f = e
		h = o
		i = s
		j = d
		k = 0
		l = n
		goto a
	}
	if d == s {
		goto b0
	}
	nR = m.G1
	nS = m.Env.PyDict_SetItemString(m, g, nR+95045, s)
	a = m.M
	if nS < 0 {
		f = e
		h = o
		i = s
		j = d
		k = g
		l = n
		goto a
	}
b0:
	hj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hj {
		goto aX
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hk
	if hk != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aX:
	c = m.Env.X_PyDict_NewPresized(m, int32(48))
	a = m.M
	if c == 0 {
		f = e
		h = o
		i = 0
		j = d
		k = g
		l = n
		goto a
	}
	hl = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[175])))
	nU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[176])))
	nV = m.Env.PyDict_SetItem(m, c, nT, nU)
	a = m.M
	if nV < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hm = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[177])))
	nX = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[178])))
	nY = m.Env.PyDict_SetItem(m, c, nW, nX)
	a = m.M
	if nY < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hn = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[179])))
	n0 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[180])))
	n1 = m.Env.PyDict_SetItem(m, c, nZ, n0)
	a = m.M
	if n1 < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	ho = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[181])))
	n3 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[182])))
	n4 = m.Env.PyDict_SetItem(m, c, n2, n3)
	a = m.M
	if n4 < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hp = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[183])))
	n6 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[182])))
	n7 = m.Env.PyDict_SetItem(m, c, n5, n6)
	a = m.M
	if n7 < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hq = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[184])))
	n9 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[182])))
	oa = m.Env.PyDict_SetItem(m, c, n8, n9)
	a = m.M
	if oa < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hr = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[185])))
	oc = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[186])))
	od = m.Env.PyDict_SetItem(m, c, ob, oc)
	a = m.M
	if od < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hs = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[187])))
	of = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[188])))
	og = m.Env.PyDict_SetItem(m, c, oe, of)
	a = m.M
	if og < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	ht = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[189])))
	oi = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[190])))
	oj = m.Env.PyDict_SetItem(m, c, oh, oi)
	a = m.M
	if oj < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hu = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[191])))
	ol = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[182])))
	om = m.Env.PyDict_SetItem(m, c, ok, ol)
	a = m.M
	if om < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hv = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[192])))
	oo = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[182])))
	op = m.Env.PyDict_SetItem(m, c, on, oo)
	a = m.M
	if op < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hw = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[193])))
	or = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[182])))
	os = m.Env.PyDict_SetItem(m, c, oq, or)
	a = m.M
	if os < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hx = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[194])))
	ou = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[182])))
	ov = m.Env.PyDict_SetItem(m, c, ot, ou)
	a = m.M
	if ov < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hy = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[195])))
	ox = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[182])))
	oy = m.Env.PyDict_SetItem(m, c, ow, ox)
	a = m.M
	if oy < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hz = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[196])))
	oA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[182])))
	oB = m.Env.PyDict_SetItem(m, c, oz, oA)
	a = m.M
	if oB < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hA = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[197])))
	oD = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[182])))
	oE = m.Env.PyDict_SetItem(m, c, oC, oD)
	a = m.M
	if oE < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hB = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[198])))
	oG = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[199])))
	oH = m.Env.PyDict_SetItem(m, c, oF, oG)
	a = m.M
	if oH < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hC = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[200])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[201])))
	oK = m.Env.PyDict_SetItem(m, c, oI, oJ)
	a = m.M
	if oK < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hD = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[202])))
	oM = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[182])))
	oN = m.Env.PyDict_SetItem(m, c, oL, oM)
	a = m.M
	if oN < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hE = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[203])))
	oP = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[204])))
	oQ = m.Env.PyDict_SetItem(m, c, oO, oP)
	a = m.M
	if oQ < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hF = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[205])))
	oS = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[206])))
	oT = m.Env.PyDict_SetItem(m, c, oR, oS)
	a = m.M
	if oT < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hG = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[207])))
	oV = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[182])))
	oW = m.Env.PyDict_SetItem(m, c, oU, oV)
	a = m.M
	if oW < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hH = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[208])))
	oY = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[209])))
	oZ = m.Env.PyDict_SetItem(m, c, oX, oY)
	a = m.M
	if oZ < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hI = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[210])))
	o1 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[211])))
	o2 = m.Env.PyDict_SetItem(m, c, o0, o1)
	a = m.M
	if o2 < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hJ = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[212])))
	o4 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[213])))
	o5 = m.Env.PyDict_SetItem(m, c, o3, o4)
	a = m.M
	if o5 < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hK = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[214])))
	o7 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[215])))
	o8 = m.Env.PyDict_SetItem(m, c, o6, o7)
	a = m.M
	if o8 < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hL = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[216])))
	pa = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[217])))
	pb = m.Env.PyDict_SetItem(m, c, o9, pa)
	a = m.M
	if pb < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hM = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[218])))
	pd = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[217])))
	pe = m.Env.PyDict_SetItem(m, c, pc, pd)
	a = m.M
	if pe < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hN = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[219])))
	pg = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[220])))
	ph = m.Env.PyDict_SetItem(m, c, pf, pg)
	a = m.M
	if ph < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hO = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[221])))
	pj = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[182])))
	pk = m.Env.PyDict_SetItem(m, c, pi, pj)
	a = m.M
	if pk < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hP = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[222])))
	pm = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[182])))
	pn = m.Env.PyDict_SetItem(m, c, pl, pm)
	a = m.M
	if pn < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hQ = m.G1
	po = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[223])))
	pp = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[224])))
	pq = m.Env.PyDict_SetItem(m, c, po, pp)
	a = m.M
	if pq < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hR = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[225])))
	ps = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[182])))
	pt = m.Env.PyDict_SetItem(m, c, pr, ps)
	a = m.M
	if pt < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hS = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[226])))
	pv = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[182])))
	pw = m.Env.PyDict_SetItem(m, c, pu, pv)
	a = m.M
	if pw < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hT = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[227])))
	py = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[228])))
	pz = m.Env.PyDict_SetItem(m, c, px, py)
	a = m.M
	if pz < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hU = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[229])))
	pB = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[230])))
	pC = m.Env.PyDict_SetItem(m, c, pA, pB)
	a = m.M
	if pC < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hV = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[231])))
	pE = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[182])))
	pF = m.Env.PyDict_SetItem(m, c, pD, pE)
	a = m.M
	if pF < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hW = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[232])))
	pH = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[233])))
	pI = m.Env.PyDict_SetItem(m, c, pG, pH)
	a = m.M
	if pI < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hX = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[234])))
	pK = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[182])))
	pL = m.Env.PyDict_SetItem(m, c, pJ, pK)
	a = m.M
	if pL < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hY = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[235])))
	pN = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[236])))
	pO = m.Env.PyDict_SetItem(m, c, pM, pN)
	a = m.M
	if pO < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	hZ = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[237])))
	pQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[182])))
	pR = m.Env.PyDict_SetItem(m, c, pP, pQ)
	a = m.M
	if pR < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	h0 = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[238])))
	pT = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[182])))
	pU = m.Env.PyDict_SetItem(m, c, pS, pT)
	a = m.M
	if pU < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	h1 = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[239])))
	pW = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[240])))
	pX = m.Env.PyDict_SetItem(m, c, pV, pW)
	a = m.M
	if pX < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	h2 = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[241])))
	pZ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[182])))
	p0 = m.Env.PyDict_SetItem(m, c, pY, pZ)
	a = m.M
	if p0 < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	h3 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[242])))
	p2 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[182])))
	p3 = m.Env.PyDict_SetItem(m, c, p1, p2)
	a = m.M
	if p3 < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	h4 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[243])))
	p5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[182])))
	p6 = m.Env.PyDict_SetItem(m, c, p4, p5)
	a = m.M
	if p6 < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	h5 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[244])))
	p8 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[182])))
	p9 = m.Env.PyDict_SetItem(m, c, p7, p8)
	a = m.M
	if p9 < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	h6 = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[245])))
	qb = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[182])))
	qc = m.Env.PyDict_SetItem(m, c, qa, qb)
	a = m.M
	if qc < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	qd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	qe = m.G9
	qf = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[246])))
	if qd != qe {
		goto b1
	}
	qg = m.Env.PyDict_SetItem(m, g, h7, c)
	a = m.M
	h8 = qg
b2:
	if h8 < 0 {
		f = e
		h = o
		i = c
		j = d
		k = g
		l = n
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h9 {
		goto aY
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ia
	if ia != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[172])))
	ar = Fn7370(m, n, qj, d, g, e)
	a = m.M
	if ar != 0 {
		goto b3
	}
	f = e
	h = o
	i = 0
	j = d
	k = g
	l = n
	goto a
b1:
	qh = m.Env.PyObject_SetItem(m, g, h7, c)
	a = m.M
	h8 = qh
	goto b2
b3:
	qk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	ib = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[103])))
	qm = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[172])))
	qn = m.Env.PyDict_SetItem(m, ql, qm, ar)
	a = m.M
	if qn < 0 {
		f = e
		h = o
		i = ar
		j = d
		k = g
		l = n
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ic {
		goto aZ
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = id
	if id != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aZ:
	ie = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ie {
		goto a0
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ig
	if ig != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a0:
	ih = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ih {
		goto a1
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ii
	if ii != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a1:
	ij = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ij {
		goto a2
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ik
	if ik != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a2:
	il = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < il {
		goto a3
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = im
	if im != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a3:
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[247])))
	bl = Fn7363(m, qp)
	a = m.M
	if bl == 0 {
		p = b
		q = 1
		r = 1215
		goto b
	}
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dm
	qq = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qq
	in = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qr
	as = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[249])))
	if as == dm {
		it = bl
		goto b4
	}
	io = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < io {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = io + 1
b5:
	bm = m.Env.PyObject_Vectorcall(m, bl, b+52, int32(-2147483647), as)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ip {
		goto a4
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iq
	if iq != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a4:
	ir = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ir {
		goto a5
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = is
	if is != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a5:
	if bm != 0 {
		goto b6
	}
	it = 0
b4:
	iu = 0
	cB = iu
	cC = 1215
	cD = iu
	cE = dm
	cF = it
	goto J
b6:
	iv = 0
	iw = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[103])))
	qt = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[248])))
	qu = m.Env.PyDict_SetItem(m, qs, qt, bm)
	a = m.M
	if !(iv <= qu) {
		E = 1215
		F = bm
		G = iv
		goto f
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ix {
		goto a6
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iy
	if iy != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
a6:
	qv = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[138])))
	T = Fn7363(m, qw)
	a = m.M
	if T == 0 {
		goto as
	}
	iz = 1219
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[142])))
	by = Fn7363(m, qy)
	a = m.M
	if by == 0 {
		goto at
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qA
	at = Fn7371(m, by, b+52, -2147483647, cs)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iA {
		goto a7
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iB
	if iB != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a7:
	if at == 0 {
		cv = iz
		cw = cs
		cx = T
		goto o
	}
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		dv = 1218
		dw = cs
		dx = at
		dy = T
		goto u
	}
	iC = 0
	iD = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[251])))
	qC = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[172])))
	qD = m.Env.PyDict_SetItem(m, U, qB, qC)
	a = m.M
	if qD < iC {
		du = iC
		goto v
	}
	iE = 0
	iF = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[252])))
	qF = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[253])))
	qG = m.Env.PyDict_SetItem(m, U, qE, qF)
	a = m.M
	if qG < iE {
		du = iE
		goto v
	}
	dn = 0
	bz = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[254])))
	qI = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[173])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[103])))
	qK = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[255])))
	au = Fn7372(m, bz+837248, qH, dn, qI, qJ, qK)
	a = m.M
	if au == dn {
		du = dn
		goto v
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = U
	bA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bA {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bA + 1
	if bA == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iG
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = au
	bB = Fn7371(m, at, b+52, -2147483647, iG)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iH {
		goto a8
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iI
	if iI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a8:
	iJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iJ {
		goto a9
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iK
	if iK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
a9:
	if bB == 0 {
		goto at
	}
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	bn = Fn7371(m, T, b+52, -2147483647, iL)
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iM {
		goto ba
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = iN
	if iN != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ba:
	iO = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iO {
		goto bb
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iP
	if iP != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bb:
	if bn == 0 {
		goto as
	}
	iQ = 0
	iR = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[103])))
	qN = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[254])))
	qO = m.Env.PyDict_SetItem(m, qM, qN, bn)
	a = m.M
	if !(iQ <= qO) {
		E = 1218
		F = bn
		G = iQ
		goto f
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iS {
		goto bc
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iT
	if iT != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bc:
	qP = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[138])))
	V = Fn7363(m, qQ)
	a = m.M
	if V == 0 {
		goto au
	}
	ct = 1223
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		R = V
		S = ct
		goto e
	}
	iU = 0
	iV = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[251])))
	qS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[172])))
	qT = m.Env.PyDict_SetItem(m, D, qR, qS)
	a = m.M
	if qT < iU {
		Y = V
		Z = ct
		aa = iU
		ab = D
		goto h
	}
	iW = 0
	iX = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[252])))
	qV = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[253])))
	qW = m.Env.PyDict_SetItem(m, D, qU, qV)
	a = m.M
	if qW < iW {
		Y = V
		Z = ct
		aa = iW
		ab = D
		goto h
	}
	do = 0
	bC = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[254])))
	qY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[173])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[103])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[256])))
	av = Fn7372(m, bC+837264, qX, do, qY, qZ, q0)
	a = m.M
	if av == do {
		Y = V
		Z = ct
		aa = do
		ab = D
		goto h
	}
	q1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = D
	bD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bD {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bD + 1
	if bD == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	bo = Fn7371(m, V, b+52, -2147483647, iY)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iZ {
		goto bd
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i0
	if i0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bd:
	i1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i1 {
		goto be
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = i2
	if i2 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
be:
	if bo == 0 {
		goto au
	}
	i3 = 0
	i4 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[103])))
	q3 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[254])))
	q4 = m.Env.PyDict_SetItem(m, q2, q3, bo)
	a = m.M
	if !(i3 <= q4) {
		E = 1223
		F = bo
		G = i3
		goto f
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < i5 {
		goto bf
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = i6
	if i6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bf:
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[138])))
	aw = Fn7363(m, q6)
	a = m.M
	if aw == 0 {
		goto av
	}
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		az = aw
		aA = b
		aB = N
		aC = 1227
		aD = 0
		goto l
	}
	i7 = 0
	i8 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[251])))
	q8 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[257])))
	q9 = m.Env.PyDict_SetItem(m, W, q7, q8)
	a = m.M
	if q9 < i7 {
		dt = i7
		goto w
	}
	i9 = 0
	ja = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[252])))
	rb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[253])))
	rc = m.Env.PyDict_SetItem(m, W, ra, rb)
	a = m.M
	if rc < i9 {
		dt = i9
		goto w
	}
	dp = 0
	bE = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[254])))
	re = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[173])))
	rf = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[103])))
	rg = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[258])))
	ax = Fn7372(m, bE+837280, rd, dp, re, rf, rg)
	a = m.M
	if ax == dp {
		dt = dp
		goto w
	}
	rh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+76)) = W
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bF + 1
	if bF == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bF
	if bF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jb
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	bp = Fn7371(m, aw, b+52, -2147483647, jb)
	a = m.M
	jc = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jc {
		goto bg
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jd
	if jd != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bg:
	je = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < je {
		goto bh
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jf
	if jf != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bh:
	if bp == 0 {
		goto av
	}
	jg = 0
	jh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[103])))
	rj = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[254])))
	rk = m.Env.PyDict_SetItem(m, ri, rj, bp)
	a = m.M
	if !(jg <= rk) {
		E = 1227
		F = bp
		G = jg
		goto f
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ji {
		goto bi
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jj
	if jj != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bi:
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		p = b
		q = 1
		r = 1231
		goto b
	}
	jk = 0
	cu = 1231
	jl = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[251])))
	rm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[259])))
	rn = m.Env.PyDict_SetItem(m, A, rl, rm)
	a = m.M
	if rn < jk {
		E = cu
		F = A
		G = jk
		goto f
	}
	jm = 0
	jn = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[260])))
	rp = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[133])))
	rq = m.Env.PyDict_SetItem(m, A, ro, rp)
	a = m.M
	if rq < jm {
		E = cu
		F = A
		G = jm
		goto f
	}
	jo = 0
	jp = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[252])))
	rs = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[253])))
	rt = m.Env.PyDict_SetItem(m, A, rr, rs)
	a = m.M
	if rt < jo {
		E = cu
		F = A
		G = jo
		goto f
	}
	dq = 0
	bG = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[254])))
	rv = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[173])))
	rw = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[103])))
	rx = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[261])))
	X = Fn7372(m, bG+837296, ru, dq, rv, rw, rx)
	a = m.M
	if X == dq {
		E = cu
		F = A
		G = dq
		goto f
	}
	ry = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	rz = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = dr
	jq = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < jq {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = jq + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = A
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH + 1
	if bH == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bH
	if bH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	jr = 0
	js = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[103])))
	rB = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[254])))
	rC = m.Env.PyDict_SetItem(m, rA, rB, X)
	a = m.M
	if !(jr <= rC) {
		az = X
		aA = b
		aB = N
		aC = 1231
		aD = jr
		goto l
	}
	jt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < jt {
		goto bj
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ju
	if ju != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bj:
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[147])))
	bq = Fn7363(m, rE)
	a = m.M
	if bq == 0 {
		goto bk
	}
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[117])))
	bI = Fn7363(m, rG)
	a = m.M
	if bI != 0 {
		goto b8
	}
	ds = 0
	cG = ds
	cH = b
	cI = N
	cJ = 1295
	cK = ds
	cL = ds
	cM = bq
	goto bR
bk:
	p = b
	q = 1
	r = 1295
	goto b
b8:
	jv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jv
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	br = Fn7371(m, bq, b+52, -2147483647, jv)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jw {
		goto bl
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jx
	if jx != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bl:
	jy = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jy {
		goto bm
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jz
	if jz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bm:
	if br == 0 {
		goto bk
	}
	jA = 0
	jB = m.G1
	rH = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[103])))
	rI = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[263])))
	rJ = m.Env.PyDict_SetItem(m, rH, rI, br)
	a = m.M
	if !(jA <= rJ) {
		az = br
		aA = b
		aB = N
		aC = 1295
		aD = jA
		goto l
	}
	jC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jC {
		goto bn
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jD
	if jD != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bn:
	bs = m.Env.PyDict_New(m)
	a = m.M
	if bs == 0 {
		goto d
	}
	jE = 0
	jF = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[103])))
	rL = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[264])))
	rM = m.Env.PyDict_SetItem(m, rK, rL, bs)
	a = m.M
	if !(jE <= rM) {
		az = bs
		aA = b
		aB = N
		aC = 1
		aD = jE
		goto l
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jG {
		ac = b
		goto g
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jH
	if jH != 0 {
		ac = b
		goto g
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	ac = b
	goto g
bs:
	rU = m.Env.PyErr_Occurred(m)
	a = m.M
	if rU != 0 {
		ac = p
		goto g
	}
	rV = m.G1
	rW = m.G3
	rX = *(*int32)(unsafe.Add(a, uint32(rW)))
	m.Env.PyErr_SetString(m, rX, rV+56212)
	a = m.M
	ac = p
	goto g
bu:
	kl = 0
	goto bv
}
func Fn7439(m *base.Module, l0 int32) int32 {
	a := m.M
	var kF, b, kG, dI, kH, kI, kJ, dJ, dK, cd, cz, dL, dM, dN, dO, dP int32
	var dQ, cA, kK, kL, kM, kN, cB, dR, cC, dS, kO, dT, cD, kP, dU, kQ int32
	var dV, dW, dX, dY, dZ, d0, d1, cE, W, bl, d2, d3, cF, kR, kS, aP int32
	var ce, aF, kT, kU, d4, d5, kV, d6, d7, cG, bm, kW, kX, cH, cf, cI int32
	var cJ, cg, ch, cK, ci, cL, cM, kY, d8, d9, cj, kZ, ck, ea, eb, k0 int32
	var ec, ed, k1, aQ, ee, k2, ef, k3, eg, k4, eh, k5, ei, k6, ej, ek int32
	var el, cN, k7, k8, k9, em, la, lb, en, bn, eo, ep, eq, er, lc, ld int32
	var es, le, lf, lg, lh, cO, li, lj, lk, ll, cP, lm, ln, et, lo, lp int32
	var lq, lr, ls, aR, lt, cQ, lu, cR, lv, X, cS, eu, ev, aS, ew, aT int32
	var ex, lw, lx, ly, ey, ez, aU, eA, lz, lA, lB, eB, eC, aV, eD, lC int32
	var lD, lE, eE, eF, eG, eH, eI, lF, cT, lG, aG, eJ, lH, eK, aW, eL int32
	var lI, lJ, lK, eM, eN, eO, eP, eQ, lL, cU, lM, aH, eR, lN, eS, aX int32
	var eT, lO, lP, lQ, eU, eV, eW, eX, eY, lR, cV, lS, aI, eZ, lT, e0 int32
	var aY, e1, lU, lV, lW, e2, e3, e4, e5, cW, lX, lY, e6, lZ, aJ, e7 int32
	var l1, e8, aZ, e9, l2, l3, l4, fa, fb, fc, fd, cX, l5, l6, fe, l7 int32
	var aK, ff, l8, fg, a0, fh, l9, ma, mb, fi, fj, fk, fl, cY, mc, md int32
	var me, mf, mg, mh, a1, cZ, fm, Y, fn, fo, c0, mi, fp, fq, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, cl, mu, cm, c1, fr, aj, fs int32
	var mv, mw, mx, ft, fu, a2, fv, fw, c2, fx, my, mz, mA, fy, fz, mB int32
	var mC, a3, mD, mE, a4, fA, fB, fC, fD, mF, mG, mH, fE, fF, fG, cn int32
	var mI, fH, mJ, mK, z, a5, Z, fI, fJ, mL, mM, mN, fK, fL, mO, mP int32
	var mQ, fM, fN, mR, mS, mT, c3, bo, mU, mV, mW, mX, as, mY, bp, mZ int32
	var m0, m1, fO, m2, m3, fP, fQ, fR, fS, co, at, fT, fU, m4, m5, m6 int32
	var c4, bq, m7, m8, m9, na, au, nb, br, nc, nd, ne, fV, nf, ng, fW int32
	var fX, fY, fZ, f0, nh, ni, f1, nj, aL, nk, f2, f3, nl, nm, nn, f4 int32
	var f5, f6, f7, no, np, a6, nq, nr, c5, f8, E, f9, ga, gb, aa, gc int32
	var gd, ak, cp, c6, ge, ns, nt, av, c7, gf, nu, nv, gg, gh, nw, nx int32
	var aM, ny, gi, gj, nz, nA, nB, gk, gl, gm, gn, gp, gq, gr, gs, nC int32
	var nD, a7, nE, nF, F, gt, gu, gv, cq, p, cr, gw, gx, gy, s, c8 int32
	var gz, nG, nH, o, gA, gB, gC, gD, gE, gF, gG, nI, nJ, gH, gI, gJ int32
	var C, a8, ab, gK, gL, nK, nL, nM, gM, gN, nN, nO, nP, gO, gP, nQ int32
	var nR, nS, c9, bs, nT, nU, nV, nW, al, nX, nY, bt, nZ, n0, n1, gQ int32
	var n2, n3, gR, gS, gT, gU, a9, ah, gV, gW, n4, n5, n6, gX, n7, n8 int32
	var n9, bu, oa, ob, oc, od, az, oe, bv, aN, gY, gZ, of, og, oh, g0 int32
	var oi, oj, g1, g2, g3, g4, ok, ol, aA, g5, om, g6, g7, g8, g9, on int32
	var oo, op, ha, hb, hc, hd, he, hf, hg, hh, oq, or, ba, os, ot, G int32
	var hi, hj, hk, hl, A, hm, hn, ho, bb, da, N, db, hp, ou, ov, D int32
	var hq, ow, ox, hr, hs, dc, ad, ai, ht, hu, oy, oz, oA, hv, hw, oB int32
	var oC, oD, bw, oE, oF, oG, oH, am, oI, oJ, bx, oK, oL, oM, hx, oN int32
	var oO, hy, hz, hA, oP, oQ, aB, oR, hB, hC, hD, hE, oS, oT, oU, hF int32
	var hG, hH, hI, hJ, hK, hL, hM, oV, oW, bc, hN, hO, H, by, bz, bA int32
	var hP, hQ, hR, I, hS, hT, Q, cs, dd, hU, oX, oY, O, hV, hW, oZ int32
	var o0, hX, hY, de, an, aw, hZ, o1, o2, o3, h0, o4, o5, o6, bB, h1 int32
	var o7, o8, o9, pa, ao, pb, pc, bC, pd, pe, pf, h2, pg, ph, h3, h4 int32
	var h5, h6, pi, pj, aC, pk, h7, h8, h9, ia, pl, pm, pn, ib, ic, id int32
	var ie, ig, ih, ii, ij, po, pp, bd, J, ik, il, im, df, K, dg, in int32
	var io, dh, R, di, ip, pq, pr, P, iq, ps, pt, ir, is, ct, dj, ap int32
	var ax, it, iu, pu, pv, pw, iv, iw, px, py, pz, dk, bD, pA, pB, pC int32
	var pD, aq, pE, pF, bE, pG, pH, pI, ix, pJ, pK, iy, iz, iA, iB, pL int32
	var pM, aD, pN, iC, iD, iE, iF, pO, pP, pQ, iG, iH, iI, iJ, iK, iL int32
	var iM, iN, pR, pS, be, iO, L, iP, iQ, iR, n, iS, iT, iU, q, dl int32
	var iV, pT, pU, l, iW, pV, pW, iX, iY, dm, r, iZ, ay, i0, i1, pX int32
	var pY, pZ, p0, p1, p2, i2, p3, p4, i3, i4, i5, i6, aO, B, i7, i8 int32
	var p5, p6, p7, i9, ja, p8, p9, qa, jb, jc, qb, qc, qd, jd, je, qe int32
	var qf, qg, jf, jg, qh, qi, qj, jh, ji, qk, ql, qm, qn, qo, qp, jj int32
	var qq, qr, jk, jl, jm, jn, bf, ac, jo, jp, qs, qt, qu, jq, jr, qv int32
	var qw, qx, js, jt, qy, qz, qA, dn, bF, qB, qC, qD, qE, ar, qF, qG int32
	var bG, qH, qI, qJ, ju, qK, qL, jv, jw, jx, jy, qM, qN, aE, qO, jz int32
	var jA, jB, jC, qP, qQ, qR, jD, jE, jF, jG, jH, jI, jJ, jK, qS, qT int32
	var bg, qU, qV, bH, bh, jL, jM, jN, jO, jP, jQ, qW, qX, qY, jR, jS int32
	var bi, jT, jU, qZ, q0, q1, jV, jW, cu, cv, do, jX, jY, jZ, j0, j1 int32
	var j2, j3, j4, j5, j6, j7, j8, j9, ka, kb, kc, dp, dq, dr, ds, dt int32
	var du, dv, dw, kd, bj, bk, S, T, U, V, dx, dy, dz, dA, dB, ke int32
	var ae, af, ag, kf, bI, bJ, bK, bL, bM, kg, d, e, f, g, c, h int32
	var i, kh, ki, t, u, v, w, x, y, kj, kk, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, kl, km, bX, bY, bZ, b0, b1, b2, b3, b4, kn int32
	var ko, b5, b6, b7, b8, b9, ca, kp, kq, cb, cc, cw, cx, kr, ks, kt int32
	var dC, dD, ku, kv, q2, q3, q4, dE, dF, kw, kx, ky, kz, j, k, q5 int32
	var kA, q6, q7, dG, kB, cy, q8, kC, kD, q9, ra, rb, rc, rd, re, kE int32
	var dH int32
	var rf int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kO, mY, nb, nk, ny, nX, nY, oe, om, oI, oJ, oR, pb, pc, pk, pE
	_, _, _, _, _ = pF, pN, qF, qG, qO
	kF = m.G0
	b = kF - 256
	m.G0 = b
	kG = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[265])))
	if dI == 0 {
		goto br
	}
	if dI != l0 {
		goto bs
	}
	dH = 0
I:
	m.G0 = b + 256
	return dH
br:
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dJ {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dJ + 1
bt:
	dK = m.G1
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[265]))) = l0
	cd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[266]))) = cd
	cz = 0
	if cd != 0 {
		goto bu
	}
	j = cz
	k = 1
b:
	q5 = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[265])))
	if kA == 0 {
		goto bv
	}
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[266])))
	if j^1|base.B2i32(q7 == 0) != 0 {
		cy = kA
		goto bw
	}
	dG = m.G1
	Fn7458(m, dG+17840, k, dG+1523)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[265])))
	if kB == 0 {
		goto g
	}
	cy = kB
bw:
	q8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[265]))) = 0
	kC = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kC {
		goto g
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kD
	if kD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
g:
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[265])))
	if re != 0 {
		goto bx
	}
	kE = -1
by:
	dH = kE
	goto I
bs:
	kH = m.G1
	kI = m.G6
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	m.Env.PyErr_SetString(m, kJ, kH+116957)
	a = m.M
	dH = -1
	goto I
bu:
	dL = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dL {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dL + 1
bz:
	dM = m.G1
	dN = m.Env.PyImport_AddModuleRef(m, dM+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[267]))) = dN
	if dN == 0 {
		j = cz
		k = 1
		goto b
	}
	dO = m.G1
	dP = m.Env.PyImport_AddModuleRef(m, dO+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[268]))) = dP
	if dP == 0 {
		j = cz
		k = 1
		goto b
	}
	dQ = 0
	cA = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[265])))
	kL = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[267])))
	kM = m.Env.PyObject_SetAttrString(m, kK, cA+93996, kL)
	a = m.M
	if !(dQ <= kM) {
		j = dQ
		k = 1
		goto b
	}
	kN = m.G7
	cB = *(*int32)(unsafe.Add(a, uint32(kN)))
	if cB&-65536 == 51314688 {
		goto bA
	}
	dR = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cB) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cB)>>(uint(dR)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC + 17845
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cC + 53884
	dS = b + 48
	kO = m.Env.PyOS_snprintf(m, dS, int32(200), cC+71310, b+dR)
	a = m.M
	dT = 1
	cD = 0
	kP = m.Env.PyErr_WarnEx(m, cD, dS, dT)
	a = m.M
	if kP < cD {
		j = cD
		k = dT
		goto b
	}
bA:
	dU = 0
	kQ = m.G1
	dV = m.Env.PyTuple_New(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[269]))) = dV
	if dV == 0 {
		j = dU
		k = 1
		goto b
	}
	dW = 0
	dX = m.G1
	dY = m.Env.PyBytes_FromStringAndSize(m, dX+122704, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[270]))) = dY
	if dY == 0 {
		j = dW
		k = 1
		goto b
	}
	dZ = 0
	d0 = m.G1
	d1 = m.Env.PyUnicode_FromStringAndSize(m, d0+122704, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[271]))) = d1
	if d1 == 0 {
		j = dZ
		k = 1
		goto b
	}
	cE = 0
	W = m.Env.PyBytes_FromStringAndSize(m, cE, int32(3807))
	a = m.M
	if W == cE {
		j = cE
		k = 1
		goto b
	}
	bl = W + 16
	d2 = 0
	d3 = d2
	cF = d2
bB:
	kR = m.G1
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(kR+473952+cF))))
	aP = d3
	ce = kS | 65280
	aF = cF + 1
bC:
	if ce&1 == 0 {
		goto bD
	}
	kT = m.G1
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(kT+473952+aF))))
	*(*uint8)(unsafe.Add(a, uint32(bl+aP))) = uint8(kU)
	d4 = 1
	cg = aP + d4
	ch = aF + d4
bE:
	if 3807 <= uint32(cg) {
		goto bF
	}
	if ce&512 == 0 {
		d3 = cg
		cF = ch
		goto bB
	}
	aP = cg
	ce = int32(uint32(ce) >> 1)
	aF = ch
	goto bC
bF:
	if ch != 2194 {
		goto bG
	}
	cK = 0
	ci = cK
	cL = cK
	cM = cK
bH:
	kY = m.G1
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(kY+473328+ci))))
	d9 = 0
	cj = m.Env.PyUnicode_DecodeUTF8(m, bl+cL, d8, d9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	if cj == d9 {
		ck = cj
		goto J
	}
	if uint32(cM) < 76 {
		ck = cj
		goto J
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ck = kZ
J:
	if ck != 0 {
		goto bI
	}
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto q
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
q:
	j = 0
	k = 1
	goto b
bD:
	d5 = aF + 2
	kV = m.G1
	d6 = kV + 473952 + aF
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(d6))))
	cG = d7 & 255
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(d6+1))))
	if d7 <= -1 {
		goto bJ
	}
	cH = d5
	cf = bm
	cI = cG
K:
	cJ = cf + 3
	if cJ == 0 {
		goto bK
	}
	base.MemoryCopy(m, bl+aP, bl+(aP-(cI+cf))+-3, cJ)
bK:
	cg = cJ + aP
	ch = cH
	goto bE
bJ:
	if !(base.I32_extend8_s(bm) < 0) {
		cH = d5
		cf = bm & 31
		cI = bm<<2&384 + cG
		goto K
	}
	kW = m.G1
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(kW+473952+aF+2))))
	cH = aF + 3
	cf = kX
	cI = bm<<7&16256 + cG
	goto K
L:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	j = ky
	k = kz
	goto b
bG:
	q2 = m.G1
	q3 = m.G6
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)))
	m.Env.PyErr_SetString(m, q4, q2+70322)
	a = m.M
	dE = 0
	dF = 1
	kw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kw {
		j = dE
		k = dF
		goto b
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kx
	if kx != 0 {
		j = dE
		k = dF
		goto b
	}
	ky = dE
	kz = dF
	goto L
bL:
	k1 = m.G1
	aQ = bl + ec
	ee = m.Env.PyBytes_FromStringAndSize(m, aQ, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[272]))) = ee
	if ee == 0 {
		goto h
	}
	k2 = m.G1
	ef = m.Env.PyBytes_FromStringAndSize(m, aQ+30, int32(49))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[273]))) = ef
	if ef == 0 {
		goto h
	}
	k3 = m.G1
	eg = m.Env.PyBytes_FromStringAndSize(m, aQ+79, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[274]))) = eg
	if eg == 0 {
		goto h
	}
	k4 = m.G1
	eh = m.Env.PyBytes_FromStringAndSize(m, aQ+113, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[275]))) = eh
	if eh == 0 {
		goto h
	}
	k5 = m.G1
	ei = m.Env.PyBytes_FromStringAndSize(m, aQ+135, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[276]))) = ei
	if ei == 0 {
		goto h
	}
	k6 = m.G1
	ej = m.Env.PyBytes_FromStringAndSize(m, aQ+159, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[277]))) = ej
	if ej == 0 {
		goto h
	}
	ek = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ek {
		goto M
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = el
	if el != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	cN = 136
bM:
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7+968004+cN)))
	k9 = m.Env.PyObject_Hash(m, k8)
	a = m.M
	if k9 == -1 {
		goto q
	}
	em = cN + 4
	if em != 780 {
		cN = em
		goto bM
	}
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la != 0 {
		goto f
	}
	lb = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = lb
	en = 1
	bn = m.Env.PyTuple_Pack(m, en, b)
	a = m.M
	if bn == 0 {
		goto bN
	}
	eo = m.G1
	ep = Fn7440(m, 0, eo+838464, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[278]))) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eq {
		es = ep
		goto bO
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = er
	if er != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bP:
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[278])))
	es = ld
bO:
	if es != 0 {
		goto N
	}
bN:
	le = m.Env.PyErr_Occurred(m)
	a = m.M
	if le == 0 {
		goto N
	}
	j = 1
	k = en
	goto b
bI:
	k0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(k0+968004+ci+136))) = ck
	ec = cL + d8
	ed = cM + 1
	if ed != 155 {
		ci = ci + 4
		cL = ec
		cM = ed
		goto bH
	}
	goto bL
h:
	dC = 0
	dD = 1
	ku = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ku {
		j = dC
		k = dD
		goto b
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kv
	if kv == 0 {
		ky = dC
		kz = dD
		goto L
	}
	j = dC
	k = dD
	goto b
f:
	kt = 1
	j = kt
	k = kt
	goto b
N:
	lf = m.Env.PyErr_Occurred(m)
	a = m.M
	if lf != 0 {
		goto f
	}
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[279])))
	if lh == 0 {
		goto bQ
	}
	cO = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[265])))
	lj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[280])))
	lk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[281])))
	ll = m.Env.PyObject_SetAttr(m, li, lj, lk)
	a = m.M
	if ll < 0 {
		goto f
	}
bQ:
	cP = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cP == 0 {
		goto f
	}
	lm = m.G1
	ln = m.Env.PyDict_GetItemString(m, cP, lm+17845)
	a = m.M
	if ln != 0 {
		goto bR
	}
	et = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[265])))
	lp = m.Env.PyDict_SetItemString(m, cP, et+17845, lo)
	a = m.M
	if lp < 0 {
		goto f
	}
bR:
	lq = Fn7441(m)
	a = m.M
	if lq < 0 {
		goto f
	}
	lr = Fn7442(m)
	a = m.M
	if lr < 0 {
		goto f
	}
	ls = Fn7443(m)
	a = m.M
	if ls < 0 {
		goto f
	}
	aR = 1
	lt = Fn7444(m)
	a = m.M
	if !(0 <= lt) {
		j = aR
		k = 1
		goto b
	}
	cQ = m.G1
	rf = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = rf
	lu = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lu
	cR = 0
	lv = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[284])))
	X = Fn7445(m, lv, b+48, 3, cR, cR)
	a = m.M
	if X == 0 {
		j = aR
		k = 5
		goto b
	}
	cS = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[283])))
	ev = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[285])))
	aS = 5
	ew = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[282])))
	aT = Fn7446(m, X, ew)
	a = m.M
	if aT == 0 {
		ae = aS
		af = cR
		ag = X
		goto e
	}
	ex = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[266])))
	ly = m.Env.PyDict_SetItem(m, lx, ew, aT)
	a = m.M
	if ly < ex {
		S = aS
		T = aT
		U = ex
		V = X
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ey {
		goto O
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ez
	if ez != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
O:
	aU = Fn7446(m, X, ev)
	a = m.M
	if aU == 0 {
		bj = aS
		bk = X
		goto i
	}
	eA = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[266])))
	lB = m.Env.PyDict_SetItem(m, lA, ev, aU)
	a = m.M
	if lB < eA {
		S = aS
		T = aU
		U = eA
		V = X
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eB {
		goto P
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eC
	if eC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
P:
	aV = Fn7446(m, X, eu)
	a = m.M
	if aV == 0 {
		bj = aS
		bk = X
		goto i
	}
	eD = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[266])))
	lE = m.Env.PyDict_SetItem(m, lD, eu, aV)
	a = m.M
	if lE < eD {
		S = aS
		T = aV
		U = eD
		V = X
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eE {
		goto Q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eF
	if eF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
Q:
	eG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eG {
		goto R
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eH
	if eH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
R:
	eI = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lF
	cT = 0
	lG = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[287])))
	aG = Fn7445(m, lG, b+48, 1, cT, cT)
	a = m.M
	if aG != 0 {
		goto bS
	}
	j = 1
	k = 7
	goto b
S:
	kr = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kr {
		j = aR
		k = cw
		goto b
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ks
	if ks != 0 {
		j = aR
		k = cw
		goto b
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
	j = aR
	k = cw
	goto b
k:
	if cc == 0 {
		j = aR
		k = cb
		goto b
	}
	cw = cb
	cx = cc
	goto S
r:
	kp = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kp {
		cb = b8
		cc = b9
		goto k
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = kq
	if kq != 0 {
		cb = b8
		cc = b9
		goto k
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	cb = b8
	cc = b9
	goto k
l:
	if b7 == 0 {
		cb = b5
		cc = b6
		goto k
	}
	b8 = b5
	b9 = b6
	ca = b7
	goto r
s:
	kn = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < kn {
		b5 = b1
		b6 = b2
		b7 = b3
		goto l
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ko
	if ko != 0 {
		b5 = b1
		b6 = b2
		b7 = b3
		goto l
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	b5 = b1
	b6 = b2
	b7 = b3
	goto l
m:
	if b0 == 0 {
		b5 = bX
		b6 = bY
		b7 = bZ
		goto l
	}
	b1 = bX
	b2 = bY
	b3 = bZ
	b4 = b0
	goto s
t:
	kl = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kl {
		bX = bS
		bY = bT
		bZ = bU
		b0 = bW
		goto m
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = km
	if km != 0 {
		bX = bS
		bY = bT
		bZ = bU
		b0 = bW
		goto m
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	bX = bS
	bY = bT
	bZ = bU
	b0 = bW
	goto m
n:
	if bQ == 0 {
		bX = bN
		bY = bO
		bZ = bP
		b0 = bR
		goto m
	}
	bS = bN
	bT = bO
	bU = bP
	bV = bQ
	bW = bR
	goto t
c:
	kj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kj {
		bN = t
		bO = v
		bP = w
		bQ = x
		bR = y
		goto n
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kk
	if kk != 0 {
		bN = t
		bO = v
		bP = w
		bQ = x
		bR = y
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bN = t
	bO = v
	bP = w
	bQ = x
	bR = y
	goto n
a:
	kh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kh {
		goto T
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ki
	if ki != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if e == 0 {
		bN = d
		bO = f
		bP = g
		bQ = h
		bR = i
		goto n
	}
	t = d
	u = e
	v = f
	w = g
	x = h
	y = i
	goto c
j:
	kg = 0
	d = bI
	e = kg
	f = bJ
	g = bK
	c = bL
	h = kg
	i = bM
	goto a
e:
	kf = 0
	bI = ae
	bJ = af
	bK = kf
	bL = ag
	bM = kf
	goto j
u:
	ke = 0
	d = dx
	e = dy
	f = dz
	g = dA
	c = dB
	h = ke
	i = ke
	goto a
d:
	dx = S
	dy = T
	dz = U
	dA = 0
	dB = V
	goto u
i:
	ae = bj
	af = 0
	ag = bk
	goto e
bS:
	eJ = 7
	lH = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[286])))
	aW = Fn7446(m, aG, eK)
	a = m.M
	if aW == 0 {
		ae = eJ
		af = cT
		ag = aG
		goto e
	}
	eL = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[266])))
	lK = m.Env.PyDict_SetItem(m, lJ, eK, aW)
	a = m.M
	if lK < eL {
		S = eJ
		T = aW
		U = eL
		V = aG
		goto d
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eM {
		goto U
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eN
	if eN != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
U:
	eO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eO {
		goto V
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eP
	if eP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
V:
	eQ = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lL
	cU = 0
	lM = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[289])))
	aH = Fn7445(m, lM, b+48, 1, cU, cU)
	a = m.M
	if aH == 0 {
		j = 1
		k = 8
		goto b
	}
	eR = 8
	lN = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[288])))
	aX = Fn7446(m, aH, eS)
	a = m.M
	if aX == 0 {
		ae = eR
		af = cU
		ag = aH
		goto e
	}
	eT = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[266])))
	lQ = m.Env.PyDict_SetItem(m, lP, eS, aX)
	a = m.M
	if lQ < eT {
		S = eR
		T = aX
		U = eT
		V = aH
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eU {
		goto W
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eV
	if eV != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
W:
	eW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eW {
		goto X
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eX
	if eX != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
X:
	eY = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lR
	cV = 0
	lS = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[291])))
	aI = Fn7445(m, lS, b+48, 1, cV, cV)
	a = m.M
	if aI == 0 {
		j = 1
		k = 10
		goto b
	}
	eZ = 10
	lT = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[290])))
	aY = Fn7446(m, aI, e0)
	a = m.M
	if aY == 0 {
		ae = eZ
		af = cV
		ag = aI
		goto e
	}
	e1 = 0
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[266])))
	lW = m.Env.PyDict_SetItem(m, lV, e0, aY)
	a = m.M
	if lW < e1 {
		S = eZ
		T = aY
		U = e1
		V = aI
		goto d
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e2 {
		goto Y
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e3
	if e3 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
Y:
	e4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e4 {
		goto Z
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e5
	if e5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	cW = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[293])))
	e6 = 1
	lZ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[294])))
	aJ = Fn7445(m, lY, b+48, e6, lZ, e6)
	a = m.M
	if aJ == 0 {
		j = 1
		k = 12
		goto b
	}
	e7 = 12
	l1 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[292])))
	aZ = Fn7446(m, aJ, e8)
	a = m.M
	if aZ == 0 {
		bj = e7
		bk = aJ
		goto i
	}
	e9 = 0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[266])))
	l4 = m.Env.PyDict_SetItem(m, l3, e8, aZ)
	a = m.M
	if l4 < e9 {
		S = e7
		T = aZ
		U = e9
		V = aJ
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fa {
		goto aa
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fb
	if fb != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aa:
	fc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fc {
		goto ab
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fd
	if fd != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ab:
	cX = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[296])))
	fe = 1
	l7 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[297])))
	aK = Fn7445(m, l6, b+48, fe, l7, fe)
	a = m.M
	if aK == 0 {
		j = 1
		k = 13
		goto b
	}
	ff = 13
	l8 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[295])))
	a0 = Fn7446(m, aK, fg)
	a = m.M
	if a0 == 0 {
		bj = ff
		bk = aK
		goto i
	}
	fh = 0
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[266])))
	mb = m.Env.PyDict_SetItem(m, ma, fg, a0)
	a = m.M
	if mb < fh {
		S = ff
		T = a0
		U = fh
		V = aK
		goto d
	}
	fi = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fi {
		goto ac
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fj
	if fj != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ac:
	fk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fk {
		goto ad
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fl
	if fl != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ad:
	cY = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[266])))
	md = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[298])))
	me = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[299])))
	mf = m.Env.PyDict_SetItem(m, mc, md, me)
	a = m.M
	if !(0 <= mf) {
		j = 1
		k = 15
		goto b
	}
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[295])))
	a1 = Fn7447(m, mh)
	a = m.M
	if a1 == 0 {
		j = 1
		k = 28
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cZ = 0
	fm = 28
	Y = Fn7448(m, a1, b+48|4, -2147483648)
	a = m.M
	if Y == cZ {
		ae = fm
		af = cZ
		ag = a1
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fn {
		goto ae
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fo
	if fo != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ae:
	c0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mi = m.G26
	if c0 != mi {
		goto bT
	}
	fp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fp <= 1073741823 {
		goto bU
	}
	aj = Y
v:
	fs = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	mx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ft = 31
	fu = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	a2 = Fn7449(m, b+48, 3, mx+ft, fu<<25>>(uint(ft)%32)+int32(uint32(fu)>>2)&7)
	a = m.M
	if a2 == 0 {
		ae = fm
		af = cZ
		ag = aj
		goto e
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fv {
		goto af
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fw
	if fw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
af:
	c2 = 0
	fx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[266])))
	mz = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[302])))
	mA = m.Env.PyDict_SetItem(m, my, mz, a2)
	a = m.M
	if c2 <= mA {
		goto bV
	}
	by = 28
	bz = a2
	bA = c2
o:
	jX = by
	jY = bz
	jZ = bA
	j0 = 0
bW:
	j1 = 0
	t = jX
	u = jY
	v = j1
	w = j1
	x = jZ
	y = j0
	goto c
w:
	kd = 0
	d = ds
	e = kd
	f = dt
	g = du
	c = dv
	h = dw
	i = kd
	goto a
x:
	ds = dp
	dt = dq
	du = 0
	dv = z
	dw = dr
	goto w
ag:
	kc = 0
	bS = j9
	bT = ka
	bU = kc
	bV = kb
	bW = kc
	goto t
ah:
	j8 = 0
	d = j7
	e = o
	f = j8
	g = j8
	c = C
	h = s
	i = p
	goto a
ai:
	j6 = 0
	t = j2
	u = j3
	v = j6
	w = j4
	x = j5
	y = j6
	goto c
bX:
	hP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hP {
		goto aj
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hQ
	if hQ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aj:
	hR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hR {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = hR + 1
bY:
	I = Fn7454(m, H)
	a = m.M
	if I != 0 {
		goto bZ
	}
	jX = hN
	jY = H
	jZ = hO
	j0 = H
	goto bW
ak:
	if 1073741823 < c1 {
		aj = cm
		goto v
	}
	fr = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fr
	if fr != 0 {
		aj = cm
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aj = cm
	goto v
bT:
	mj = m.G24
	if c0 != mj {
		goto b0
	}
	mk = m.G24
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+44))
	mm = m.T0[ml].(func(*base.Module, int32) int32)(m, Y)
	a = m.M
	cl = mm
al:
	if cl != 0 {
		goto b1
	}
	by = 28
	bz = Y
	bA = 0
	goto o
bU:
	fq = fp + 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fq
	cm = Y
	c1 = fq
	goto ak
b0:
	mn = m.G25
	if c0 == mn {
		mo = m.G25
		mp = *(*int32)(unsafe.Add(a, uint32(mo)+44))
		mq = m.T0[mp].(func(*base.Module, int32) int32)(m, Y)
		a = m.M
		cl = mq
		goto al
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[271])))
	mt = m.Env.PyObject_Format(m, Y, ms)
	a = m.M
	cl = mt
	goto al
b1:
	mu = *(*int32)(unsafe.Add(a, uint32(Y)))
	cm = cl
	c1 = mu
	goto ak
bV:
	fy = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fy {
		goto am
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fz
	if fz != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
am:
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[283])))
	a3 = Fn7447(m, mC)
	a = m.M
	if a3 == 0 {
		j = 1
		k = 29
		goto b
	}
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[303])))
	a4 = Fn7450(m, a3, mE)
	a = m.M
	if a4 == 0 {
		by = 29
		bz = a3
		bA = c2
		goto o
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fA {
		goto an
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fB
	if fB != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
an:
	fC = 0
	fD = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[266])))
	mG = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[304])))
	mH = m.Env.PyDict_SetItem(m, mF, mG, a4)
	a = m.M
	if !(fC <= mH) {
		ae = 29
		af = fC
		ag = a4
		goto e
	}
	fE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fE {
		goto ao
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fF
	if fF != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ao:
	fG = 0
	cn = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[269])))
	fH = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[305])))
	mJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[306])))
	mK = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[307])))
	z = Fn7451(m, fG, mI, fH, fH, mJ, mK)
	a = m.M
	if z == 0 {
		j = 1
		k = 82
		goto b
	}
	a5 = 90
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		ae = a5
		af = fG
		ag = z
		goto e
	}
	fI = 0
	fJ = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[308])))
	mM = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[309])))
	mN = m.Env.PyDict_SetItem(m, Z, mL, mM)
	a = m.M
	if mN < fI {
		S = a5
		T = Z
		U = fI
		V = z
		goto d
	}
	fK = 0
	fL = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[310])))
	mP = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[311])))
	mQ = m.Env.PyDict_SetItem(m, Z, mO, mP)
	a = m.M
	if mQ < fK {
		S = a5
		T = Z
		U = fK
		V = z
		goto d
	}
	fM = 0
	fN = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[312])))
	mS = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[313])))
	mT = m.Env.PyDict_SetItem(m, Z, mR, mS)
	a = m.M
	if mT < fM {
		S = a5
		T = Z
		U = fM
		V = z
		goto d
	}
	c3 = 0
	bo = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[314])))
	mV = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[306])))
	mW = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[266])))
	mX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[315])))
	as = Fn7452(m, bo+838336, c3, mU, mV, mW, mX)
	a = m.M
	if as == c3 {
		S = a5
		T = Z
		U = c3
		V = z
		goto d
	}
	mY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = Z
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bp + 1
	if bp == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
y:
	mZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	m0 = m.G9
	m1 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[316])))
	if mZ != m0 {
		goto b2
	}
	m2 = m.Env.PyDict_SetItem(m, z, fO, as)
	a = m.M
	fP = m2
b3:
	fQ = 0
	if fP < fQ {
		dp = a5
		dq = fQ
		dr = as
		goto x
	}
	fR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fR {
		goto ap
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fS
	if fS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ap:
	co = 94
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		bj = co
		bk = z
		goto i
	}
	fT = 0
	fU = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[312])))
	m5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[309])))
	m6 = m.Env.PyDict_SetItem(m, at, m4, m5)
	a = m.M
	if m6 < fT {
		dp = co
		dq = fT
		dr = at
		goto x
	}
	c4 = 0
	bq = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[317])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[306])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[266])))
	na = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[318])))
	au = Fn7452(m, bq+838352, c4, m7, m8, m9, na)
	a = m.M
	if au == c4 {
		dp = co
		dq = c4
		dr = at
		goto x
	}
	nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = at
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < br {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = br + 1
	if br == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
z:
	nc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	nd = m.G9
	ne = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[319])))
	if nc != nd {
		goto b4
	}
	nf = m.Env.PyDict_SetItem(m, z, fV, au)
	a = m.M
	fW = nf
b5:
	fX = 0
	if fW < fX {
		S = co
		T = au
		U = fX
		V = z
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fY {
		goto aq
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fZ
	if fZ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aq:
	f0 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[269])))
	ni = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[305])))
	f1 = 82
	nj = m.G8
	aL = Fn7453(m, nj, ni, nh, z)
	a = m.M
	if aL == 0 {
		bj = f1
		bk = z
		goto i
	}
	nk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	f2 = 0
	f3 = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[266])))
	nm = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[305])))
	nn = m.Env.PyDict_SetItem(m, nl, nm, aL)
	a = m.M
	if nn < f2 {
		S = f1
		T = aL
		U = f2
		V = z
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f4 {
		goto ar
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f5
	if f5 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ar:
	f6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f6 {
		goto as
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f7
	if f7 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
as:
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[305])))
	a6 = Fn7447(m, np)
	a = m.M
	if a6 != 0 {
		goto b6
	}
	j = 1
	k = 101
	goto b
b2:
	m3 = m.Env.PyObject_SetItem(m, z, fO, as)
	a = m.M
	fP = m3
	goto b3
b4:
	ng = m.Env.PyObject_SetItem(m, z, fV, au)
	a = m.M
	fW = ng
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a6
	nq = m.G6
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nr
	c5 = 0
	f8 = 101
	E = m.Env.PyTuple_FromArray(m, b+40, int32(2))
	a = m.M
	if E == c5 {
		ae = f8
		af = c5
		ag = a6
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < f9 {
		goto at
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ga
	if ga != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
at:
	gb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gb {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gb + 1
b7:
	aa = Fn7454(m, E)
	a = m.M
	if aa == 0 {
		dx = f8
		dy = E
		dz = c5
		dA = 0
		dB = E
		goto u
	}
	gc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gc {
		goto au
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gd
	if gd != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
au:
	ak = Fn7455(m, aa)
	a = m.M
	if ak == 0 {
		by = 101
		bz = E
		bA = aa
		goto o
	}
	cp = 101
	c6 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[320])))
	ns = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[306])))
	nt = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[321])))
	av = Fn7451(m, ak, aa, ge, ge, ns, nt)
	a = m.M
	if av == 0 {
		c7 = 0
		d = cp
		e = E
		f = c7
		g = c7
		c = ak
		h = aa
		i = c7
		goto a
	}
	if aa == E {
		goto b8
	}
	gf = 0
	nu = m.G1
	nv = m.Env.PyDict_SetItemString(m, av, nu+95045, E)
	a = m.M
	if !(gf <= nv) {
		d = cp
		e = E
		f = gf
		g = 0
		c = ak
		h = aa
		i = av
		goto a
	}
b8:
	gg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gg {
		goto av
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gh
	if gh != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
av:
	nw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[320])))
	aM = Fn7453(m, ak, nx, aa, av)
	a = m.M
	if aM != 0 {
		goto b9
	}
	gA = cp
	gB = 0
	gC = ak
	gD = aa
	gE = av
ca:
	gF = 0
	d = gA
	e = gF
	f = gB
	g = gF
	c = gC
	h = gD
	i = gE
	goto a
cb:
	if p == F {
		goto aw
	}
	gG = 0
	nI = m.G1
	nJ = m.Env.PyDict_SetItemString(m, o, nI+95045, F)
	a = m.M
	if gG <= nJ {
		goto aw
	}
	d = cq
	e = o
	f = gG
	g = 0
	c = F
	h = s
	i = p
	goto a
b9:
	ny = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	gi = 0
	gj = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[266])))
	nA = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[320])))
	nB = m.Env.PyDict_SetItem(m, nz, nA, aM)
	a = m.M
	if !(gi <= nB) {
		d = cp
		e = aM
		f = gi
		g = 0
		c = ak
		h = aa
		i = av
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gk {
		goto ax
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gl
	if gl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ax:
	gm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gm {
		goto ay
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gn
	if gn != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ay:
	gp = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gp {
		goto az
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gq
	if gq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	gr = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gr {
		goto aA
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gs
	if gs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aA:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[305])))
	a7 = Fn7447(m, nD)
	a = m.M
	if a7 == 0 {
		j = 1
		k = 105
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	nE = m.G11
	nF = *(*int32)(unsafe.Add(a, uint32(nE)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nF
	F = m.Env.PyTuple_FromArray(m, b+40, int32(2))
	a = m.M
	if F == 0 {
		j9 = 105
		ka = 0
		kb = a7
		goto ag
	}
	gt = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gt {
		goto aB
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gu
	if gu != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aB:
	gv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gv {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gv + 1
cc:
	cq = 105
	p = Fn7454(m, F)
	a = m.M
	if p == 0 {
		cr = 0
		d = cq
		e = cr
		f = cr
		g = cr
		c = F
		h = F
		i = cr
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gw {
		goto aC
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gx
	if gx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aC:
	gy = 0
	s = Fn7455(m, p)
	a = m.M
	if s == 0 {
		bI = cq
		bJ = gy
		bK = 0
		bL = F
		bM = p
		goto j
	}
	c8 = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[322])))
	nG = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[306])))
	nH = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[323])))
	o = Fn7451(m, s, p, gz, gz, nG, nH)
	a = m.M
	if o != 0 {
		goto cb
	}
	gA = cq
	gB = gy
	gC = F
	gD = s
	gE = p
	goto ca
aw:
	gH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gH {
		goto aD
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gI
	if gI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aD:
	gJ = 0
	C = m.Env.PyList_New(m, gJ)
	a = m.M
	if C == 0 {
		t = 105
		u = o
		v = 0
		w = gJ
		x = s
		y = p
		goto c
	}
	a8 = 113
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		j7 = a8
		goto ah
	}
	gK = 0
	gL = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[324])))
	nL = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[325])))
	nM = m.Env.PyDict_SetItem(m, ab, nK, nL)
	a = m.M
	if nM < gK {
		d = a8
		e = o
		f = gK
		g = ab
		c = C
		h = s
		i = p
		goto a
	}
	gM = 0
	gN = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[308])))
	nO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[309])))
	nP = m.Env.PyDict_SetItem(m, ab, nN, nO)
	a = m.M
	if nP < gM {
		d = a8
		e = o
		f = gM
		g = ab
		c = C
		h = s
		i = p
		goto a
	}
	gO = 0
	gP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[312])))
	nR = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[313])))
	nS = m.Env.PyDict_SetItem(m, ab, nQ, nR)
	a = m.M
	if nS < gO {
		d = a8
		e = o
		f = gO
		g = ab
		c = C
		h = s
		i = p
		goto a
	}
	c9 = 0
	bs = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[326])))
	nU = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[306])))
	nV = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[266])))
	nW = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[327])))
	al = Fn7452(m, bs+838368, c9, nT, nU, nV, nW)
	a = m.M
	if al == c9 {
		d = a8
		e = o
		f = c9
		g = ab
		c = C
		h = s
		i = p
		goto a
	}
	nX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	nY = m.Env.PyList_Append(m, C, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = ab
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
	if bt == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt
	if bt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
A:
	nZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	n0 = m.G9
	n1 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[316])))
	if nZ != n0 {
		goto cd
	}
	n2 = m.Env.PyDict_SetItem(m, o, gQ, al)
	a = m.M
	gR = n2
ce:
	gS = 0
	if gS <= gR {
		goto cf
	}
	d = a8
	e = o
	f = al
	g = gS
	c = C
	h = s
	i = p
	goto a
cd:
	n3 = m.Env.PyObject_SetItem(m, o, gQ, al)
	a = m.M
	gR = n3
	goto ce
cf:
	gT = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gT {
		goto aE
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gU
	if gU != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aE:
	a9 = 117
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		j7 = a9
		goto ah
	}
	gV = 0
	gW = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[328])))
	n5 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[329])))
	n6 = m.Env.PyDict_SetItem(m, ah, n4, n5)
	a = m.M
	if n6 < gV {
		d = a9
		e = o
		f = ah
		g = gV
		c = C
		h = s
		i = p
		goto a
	}
	gX = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[312])))
	n8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[286])))
	n9 = m.Env.PyDict_SetItem(m, ah, n7, n8)
	a = m.M
	if !(0 <= n9) {
		d = a9
		e = o
		f = ah
		g = 0
		c = C
		h = s
		i = p
		goto a
	}
	bu = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[330])))
	ob = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[306])))
	oc = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[266])))
	od = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[331])))
	az = Fn7452(m, bu+838384, 2, oa, ob, oc, od)
	a = m.M
	if az == 0 {
		d = a9
		e = o
		f = ah
		g = 0
		c = C
		h = s
		i = p
		goto a
	}
	oe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ah
	bv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bv {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bv + 1
	if bv == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bv
	if bv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	aN = Fn7456(m, az)
	a = m.M
	if aN == 0 {
		d = a9
		e = o
		f = 0
		g = az
		c = C
		h = s
		i = p
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gY {
		goto aF
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gZ
	if gZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aF:
	of = *(*int32)(unsafe.Add(a, uint32(o)+4))
	og = m.G9
	oh = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[332])))
	if of != og {
		goto cg
	}
	oi = m.Env.PyDict_SetItem(m, o, g0, aN)
	a = m.M
	g1 = oi
ch:
	g2 = 0
	if g1 < g2 {
		d = a9
		e = o
		f = aN
		g = g2
		c = C
		h = s
		i = p
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g3 {
		goto aG
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = g4
	if g4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aG:
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[322])))
	aA = Fn7453(m, s, ol, p, o)
	a = m.M
	if aA != 0 {
		goto ci
	}
	g5 = 0
	d = 105
	e = o
	f = g5
	g = g5
	c = C
	h = s
	i = p
	goto a
cg:
	oj = m.Env.PyObject_SetItem(m, o, g0, aN)
	a = m.M
	g1 = oj
	goto ch
ci:
	om = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	Fn7457(m, C, aA)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g6 {
		goto aH
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g7
	if g7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aH:
	g8 = 0
	g9 = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[266])))
	oo = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[322])))
	op = m.Env.PyDict_SetItem(m, on, oo, aA)
	a = m.M
	if !(g8 <= op) {
		t = 105
		u = o
		v = aA
		w = g8
		x = s
		y = p
		goto c
	}
	ha = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ha {
		goto aI
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hb
	if hb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aI:
	hc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hc {
		goto aJ
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hd
	if hd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	he = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < he {
		goto aK
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hf
	if hf != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aK:
	hg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hg {
		goto aL
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hh
	if hh != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aL:
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[305])))
	ba = Fn7447(m, or)
	a = m.M
	if ba == 0 {
		j = 1
		k = 130
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ba
	os = m.G3
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ot
	G = m.Env.PyTuple_FromArray(m, b+40, int32(2))
	a = m.M
	if G == 0 {
		hi = 0
		b1 = 130
		b2 = hi
		b3 = hi
		b4 = ba
		goto s
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hj {
		goto aM
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hk
	if hk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aM:
	hl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hl {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hl + 1
cj:
	A = Fn7454(m, G)
	a = m.M
	if A == 0 {
		hm = 0
		bS = 130
		bT = hm
		bU = hm
		bV = G
		bW = G
		goto t
	}
	hn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hn {
		goto aN
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ho
	if ho != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aN:
	bb = 130
	da = 0
	N = Fn7455(m, A)
	a = m.M
	if N == da {
		j2 = bb
		j3 = A
		j4 = da
		j5 = G
		goto ai
	}
	db = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[333])))
	ou = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[306])))
	ov = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[334])))
	D = Fn7451(m, N, A, hp, hp, ou, ov)
	a = m.M
	if D == 0 {
		t = bb
		u = A
		v = 0
		w = da
		x = G
		y = N
		goto c
	}
	if A == G {
		goto ck
	}
	hq = 0
	ow = m.G1
	ox = m.Env.PyDict_SetItemString(m, D, ow+95045, G)
	a = m.M
	if ox < hq {
		t = bb
		u = A
		v = D
		w = hq
		x = G
		y = N
		goto c
	}
ck:
	hr = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hr {
		goto aO
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hs
	if hs != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aO:
	dc = 0
	ad = m.Env.PyList_New(m, dc)
	a = m.M
	if ad == 0 {
		t = bb
		u = A
		v = D
		w = dc
		x = 0
		y = N
		goto c
	}
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		t = 137
		u = A
		v = D
		w = dc
		x = ad
		y = N
		goto c
	}
	ht = 0
	hu = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[308])))
	oz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[309])))
	oA = m.Env.PyDict_SetItem(m, ai, oy, oz)
	a = m.M
	if !(ht <= oA) {
		d = 137
		e = A
		f = D
		g = ht
		c = ai
		h = ad
		i = N
		goto a
	}
	hv = 0
	hw = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[312])))
	oC = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[313])))
	oD = m.Env.PyDict_SetItem(m, ai, oB, oC)
	a = m.M
	if !(hv <= oD) {
		d = 137
		e = A
		f = D
		g = hv
		c = ai
		h = ad
		i = N
		goto a
	}
	bw = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[335])))
	oF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[306])))
	oG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[266])))
	oH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[336])))
	am = Fn7452(m, bw+838400, 0, oE, oF, oG, oH)
	a = m.M
	if am == 0 {
		d = 137
		e = A
		f = D
		g = 0
		c = ai
		h = ad
		i = N
		goto a
	}
	oI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	oJ = m.Env.PyList_Append(m, ad, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = ai
	bx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bx {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bx + 1
	if bx == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bx
	if bx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	oK = *(*int32)(unsafe.Add(a, uint32(D)+4))
	oL = m.G9
	oM = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[316])))
	if oK != oL {
		goto cl
	}
	oN = m.Env.PyDict_SetItem(m, D, hx, am)
	a = m.M
	hy = oN
cm:
	if 0 <= hy {
		goto cn
	}
	t = 137
	u = A
	v = D
	w = am
	x = ad
	y = N
	goto c
cl:
	oO = m.Env.PyObject_SetItem(m, D, hx, am)
	a = m.M
	hy = oO
	goto cm
cn:
	hz = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hz {
		goto aP
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = hA
	if hA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aP:
	oP = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[333])))
	aB = Fn7453(m, N, oQ, A, D)
	a = m.M
	if aB == 0 {
		t = bb
		u = A
		v = D
		w = 0
		x = ad
		y = N
		goto c
	}
	oR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	Fn7457(m, ad, aB)
	a = m.M
	hB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hB {
		goto aQ
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hC
	if hC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aQ:
	hD = 0
	hE = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[266])))
	oT = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[333])))
	oU = m.Env.PyDict_SetItem(m, oS, oT, aB)
	a = m.M
	if oU < hD {
		t = bb
		u = A
		v = D
		w = aB
		x = hD
		y = N
		goto c
	}
	hF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hF {
		goto aR
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hG
	if hG != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aR:
	hH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hH {
		goto aS
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hI
	if hI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aS:
	hJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hJ {
		goto aT
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hK
	if hK != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aT:
	hL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hL {
		goto aU
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hM
	if hM != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aU:
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[320])))
	bc = Fn7447(m, oW)
	a = m.M
	if bc == 0 {
		j = 1
		k = 141
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bc
	hN = 141
	hO = 0
	H = m.Env.PyTuple_FromArray(m, b+40, int32(1))
	a = m.M
	if H != 0 {
		goto bX
	}
	by = hN
	bz = bc
	bA = hO
	goto o
bZ:
	hS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hS {
		goto aV
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hT
	if hT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aV:
	Q = Fn7455(m, I)
	a = m.M
	if Q == 0 {
		b1 = 141
		b2 = I
		b3 = 0
		b4 = H
		goto s
	}
	cs = 141
	dd = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[337])))
	oX = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[306])))
	oY = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[338])))
	O = Fn7451(m, Q, I, hU, hU, oX, oY)
	a = m.M
	if O == 0 {
		hV = 0
		t = cs
		u = Q
		v = I
		w = hV
		x = hV
		y = H
		goto c
	}
	if I == H {
		goto co
	}
	hW = 0
	oZ = m.G1
	o0 = m.Env.PyDict_SetItemString(m, O, oZ+95045, H)
	a = m.M
	if o0 < hW {
		t = cs
		u = Q
		v = I
		w = O
		x = hW
		y = H
		goto c
	}
co:
	hX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hX {
		goto aW
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hY
	if hY != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aW:
	de = 0
	an = m.Env.PyList_New(m, de)
	a = m.M
	if an == 0 {
		t = cs
		u = Q
		v = I
		w = O
		x = de
		y = 0
		goto c
	}
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		t = 148
		u = Q
		v = I
		w = O
		x = de
		y = an
		goto c
	}
	hZ = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[308])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[309])))
	o3 = m.Env.PyDict_SetItem(m, aw, o1, o2)
	a = m.M
	if o3 < 0 {
		goto D
	}
	h0 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[312])))
	o5 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[313])))
	o6 = m.Env.PyDict_SetItem(m, aw, o4, o5)
	a = m.M
	if o6 < 0 {
		goto D
	}
	bB = m.G1
	h1 = 0
	o7 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[339])))
	o8 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[306])))
	o9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[266])))
	pa = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[340])))
	ao = Fn7452(m, bB+838416, h1, o7, o8, o9, pa)
	a = m.M
	if ao == h1 {
		goto D
	}
	pb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	pc = m.Env.PyList_Append(m, an, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = aw
	bC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bC {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bC + 1
	if bC == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bC
	if bC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
E:
	pd = *(*int32)(unsafe.Add(a, uint32(O)+4))
	pe = m.G9
	pf = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[316])))
	if pd != pe {
		goto cp
	}
	pg = m.Env.PyDict_SetItem(m, O, h2, ao)
	a = m.M
	h3 = pg
cq:
	h4 = 0
	if h4 <= h3 {
		goto cr
	}
	d = 148
	e = Q
	f = I
	g = O
	c = ao
	h = h4
	i = an
	goto a
D:
	t = 148
	u = Q
	v = I
	w = O
	x = aw
	y = an
	goto c
cp:
	ph = m.Env.PyObject_SetItem(m, O, h2, ao)
	a = m.M
	h3 = ph
	goto cq
cr:
	h5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < h5 {
		goto aX
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = h6
	if h6 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aX:
	pi = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[337])))
	aC = Fn7453(m, Q, pj, I, O)
	a = m.M
	if aC == 0 {
		t = cs
		u = Q
		v = I
		w = O
		x = 0
		y = an
		goto c
	}
	pk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	Fn7457(m, an, aC)
	a = m.M
	h7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < h7 {
		goto aY
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h8
	if h8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	h9 = 0
	ia = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[266])))
	pm = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[337])))
	pn = m.Env.PyDict_SetItem(m, pl, pm, aC)
	a = m.M
	if !(h9 <= pn) {
		d = 141
		e = Q
		f = I
		g = O
		c = aC
		h = 0
		i = h9
		goto a
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ib {
		goto aZ
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ic
	if ic != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aZ:
	id = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < id {
		goto a0
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ie
	if ie != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a0:
	ig = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ig {
		goto a1
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ih
	if ih != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a1:
	ii = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ii {
		goto a2
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ij
	if ij != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a2:
	po = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[320])))
	bd = Fn7447(m, pp)
	a = m.M
	if bd == 0 {
		j = 1
		k = 152
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	J = m.Env.PyTuple_FromArray(m, b+40, int32(1))
	a = m.M
	if J == 0 {
		cw = 152
		cx = bd
		goto S
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ik {
		goto a3
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = il
	if il != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
a3:
	im = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < im {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = im + 1
cs:
	df = 152
	K = Fn7454(m, J)
	a = m.M
	if K == 0 {
		dg = 0
		t = df
		u = J
		v = J
		w = dg
		x = dg
		y = dg
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < in {
		goto a4
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = io
	if io != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a4:
	dh = 0
	R = Fn7455(m, K)
	a = m.M
	if R == dh {
		j2 = df
		j3 = J
		j4 = K
		j5 = dh
		goto ai
	}
	di = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[341])))
	pq = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[306])))
	pr = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[342])))
	P = Fn7451(m, R, K, ip, ip, pq, pr)
	a = m.M
	if P == 0 {
		t = df
		u = J
		v = R
		w = K
		x = dh
		y = 0
		goto c
	}
	if K == J {
		goto ct
	}
	iq = 0
	ps = m.G1
	pt = m.Env.PyDict_SetItemString(m, P, ps+95045, J)
	a = m.M
	if !(iq <= pt) {
		d = 152
		e = J
		f = R
		g = K
		c = P
		h = 0
		i = iq
		goto a
	}
ct:
	ir = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ir {
		goto a5
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = is
	if is != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a5:
	ct = 0
	dj = 152
	ap = m.Env.PyList_New(m, ct)
	a = m.M
	if ap == ct {
		bI = dj
		bJ = R
		bK = K
		bL = P
		bM = ct
		goto j
	}
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		d = 159
		e = ap
		f = R
		g = K
		c = P
		h = 0
		i = ct
		goto a
	}
	it = 0
	iu = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[308])))
	pv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[309])))
	pw = m.Env.PyDict_SetItem(m, ax, pu, pv)
	a = m.M
	if pw < it {
		do = it
		goto F
	}
	iv = 0
	iw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[312])))
	py = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[313])))
	pz = m.Env.PyDict_SetItem(m, ax, px, py)
	a = m.M
	if pz < iv {
		do = iv
		goto F
	}
	dk = 0
	bD = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[343])))
	pB = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[306])))
	pC = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[266])))
	pD = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[344])))
	aq = Fn7452(m, bD+838432, dk, pA, pB, pC, pD)
	a = m.M
	if aq == dk {
		do = dk
		goto F
	}
	pE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	pF = m.Env.PyList_Append(m, ap, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = ax
	bE = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bE {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bE + 1
	if bE == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bE
	if bE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
G:
	pG = *(*int32)(unsafe.Add(a, uint32(P)+4))
	pH = m.G9
	pI = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[316])))
	if pG != pH {
		goto cu
	}
	pJ = m.Env.PyDict_SetItem(m, P, ix, aq)
	a = m.M
	iy = pJ
cv:
	iz = 0
	if iz <= iy {
		goto cw
	}
	d = 159
	e = ap
	f = R
	g = K
	c = P
	h = aq
	i = iz
	goto a
F:
	d = 159
	e = ap
	f = R
	g = K
	c = P
	h = do
	i = ax
	goto a
cu:
	pK = m.Env.PyObject_SetItem(m, P, ix, aq)
	a = m.M
	iy = pK
	goto cv
cw:
	iA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iA {
		goto a6
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iB
	if iB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a6:
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[341])))
	aD = Fn7453(m, R, pM, K, P)
	a = m.M
	if aD == 0 {
		dx = dj
		dy = ap
		dz = R
		dA = K
		dB = P
		goto u
	}
	pN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	Fn7457(m, ap, aD)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iC {
		goto a7
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iD
	if iD != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a7:
	iE = 0
	iF = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[266])))
	pP = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[341])))
	pQ = m.Env.PyDict_SetItem(m, pO, pP, aD)
	a = m.M
	if !(iE <= pQ) {
		d = dj
		e = 0
		f = R
		g = K
		c = P
		h = aD
		i = iE
		goto a
	}
	iG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iG {
		goto a8
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iH
	if iH != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a8:
	iI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iI {
		goto a9
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iJ
	if iJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
a9:
	iK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iK {
		goto ba
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iL
	if iL != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ba:
	iM = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iM {
		goto bb
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iN
	if iN != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bb:
	pR = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[320])))
	be = Fn7447(m, pS)
	a = m.M
	if be == 0 {
		j = 1
		k = 163
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	iO = 163
	L = m.Env.PyTuple_FromArray(m, b+40, int32(1))
	a = m.M
	if L == 0 {
		b8 = iO
		b9 = 0
		ca = be
		goto r
	}
	iP = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iP {
		goto bc
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iQ
	if iQ != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bc:
	iR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iR {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = iR + 1
cx:
	n = Fn7454(m, L)
	a = m.M
	if n == 0 {
		b8 = iO
		b9 = L
		ca = L
		goto r
	}
	iS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iS {
		goto bd
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iT
	if iT != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bd:
	iU = 0
	q = Fn7455(m, n)
	a = m.M
	if q == 0 {
		bI = 163
		bJ = L
		bK = 0
		bL = n
		bM = iU
		goto j
	}
	dl = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[345])))
	pT = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[306])))
	pU = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[346])))
	l = Fn7451(m, q, n, iV, iV, pT, pU)
	a = m.M
	if l == 0 {
		bI = 163
		bJ = L
		bK = q
		bL = n
		bM = iU
		goto j
	}
	if n == L {
		goto cy
	}
	iW = 0
	pV = m.G1
	pW = m.Env.PyDict_SetItemString(m, l, pV+95045, L)
	a = m.M
	if pW < iW {
		cu = L
		cv = iW
		goto p
	}
cy:
	iX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iX {
		goto be
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iY
	if iY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
be:
	dm = 0
	r = m.Env.PyList_New(m, dm)
	a = m.M
	if r != 0 {
		goto cz
	}
	iZ = 0
	d = 163
	e = iZ
	f = iZ
	g = q
	c = n
	h = l
	i = dm
	goto a
p:
	d = 163
	e = 0
	f = cu
	g = q
	c = n
	h = l
	i = cv
	goto a
cz:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		cu = r
		cv = dm
		goto p
	}
	i0 = 0
	i1 = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[347])))
	pY = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[348])))
	pZ = m.Env.PyDict_SetItem(m, ay, pX, pY)
	a = m.M
	if !(i0 <= pZ) {
		d = 163
		e = ay
		f = r
		g = q
		c = n
		h = l
		i = i0
		goto a
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	p1 = m.G9
	p2 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[349])))
	if p0 != p1 {
		goto cA
	}
	p3 = m.Env.PyDict_SetItem(m, l, i2, ay)
	a = m.M
	i3 = p3
cB:
	i4 = 0
	if i4 <= i3 {
		goto cC
	}
	d = 163
	e = ay
	f = r
	g = q
	c = n
	h = l
	i = i4
	goto a
cA:
	p4 = m.Env.PyObject_SetItem(m, l, i2, ay)
	a = m.M
	i3 = p4
	goto cB
cC:
	i5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i5 {
		goto bf
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i6
	if i6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bf:
	aO = 167
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		ds = aO
		dt = r
		du = q
		dv = n
		dw = l
		goto w
	}
	i7 = 0
	i8 = m.G1
	p5 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[350])))
	p6 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[351])))
	p7 = m.Env.PyDict_SetItem(m, B, p5, p6)
	a = m.M
	if p7 < i7 {
		d = aO
		e = B
		f = r
		g = q
		c = n
		h = l
		i = i7
		goto a
	}
	i9 = 0
	ja = m.G1
	p8 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[352])))
	p9 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[353])))
	qa = m.Env.PyDict_SetItem(m, B, p8, p9)
	a = m.M
	if qa < i9 {
		d = aO
		e = B
		f = r
		g = q
		c = n
		h = l
		i = i9
		goto a
	}
	jb = 0
	jc = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[354])))
	qc = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[355])))
	qd = m.Env.PyDict_SetItem(m, B, qb, qc)
	a = m.M
	if qd < jb {
		d = aO
		e = B
		f = r
		g = q
		c = n
		h = l
		i = jb
		goto a
	}
	jd = 0
	je = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[356])))
	qf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[357])))
	qg = m.Env.PyDict_SetItem(m, B, qe, qf)
	a = m.M
	if qg < jd {
		d = aO
		e = B
		f = r
		g = q
		c = n
		h = l
		i = jd
		goto a
	}
	jf = 0
	jg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[358])))
	qi = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[359])))
	qj = m.Env.PyDict_SetItem(m, B, qh, qi)
	a = m.M
	if qj < jf {
		d = aO
		e = B
		f = r
		g = q
		c = n
		h = l
		i = jf
		goto a
	}
	jh = 0
	ji = m.G1
	qk = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[360])))
	ql = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[361])))
	qm = m.Env.PyDict_SetItem(m, B, qk, ql)
	a = m.M
	if qm < jh {
		d = aO
		e = B
		f = r
		g = q
		c = n
		h = l
		i = jh
		goto a
	}
	qn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qo = m.G9
	qp = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[347])))
	if qn != qo {
		goto cD
	}
	qq = m.Env.PyDict_SetItem(m, l, jj, B)
	a = m.M
	jk = qq
cE:
	jl = 0
	if jl <= jk {
		goto cF
	}
	d = 166
	e = B
	f = r
	g = q
	c = n
	h = l
	i = jl
	goto a
cD:
	qr = m.Env.PyObject_SetItem(m, l, jj, B)
	a = m.M
	jk = qr
	goto cE
cF:
	jm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jm {
		goto bg
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jn
	if jn != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bg:
	bf = 175
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		ds = bf
		dt = r
		du = q
		dv = n
		dw = l
		goto w
	}
	jo = 0
	jp = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[362])))
	qt = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[288])))
	qu = m.Env.PyDict_SetItem(m, ac, qs, qt)
	a = m.M
	if qu < jo {
		d = bf
		e = ac
		f = r
		g = q
		c = n
		h = l
		i = jo
		goto a
	}
	jq = 0
	jr = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[363])))
	qw = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[282])))
	qx = m.Env.PyDict_SetItem(m, ac, qv, qw)
	a = m.M
	if qx < jq {
		d = bf
		e = ac
		f = r
		g = q
		c = n
		h = l
		i = jq
		goto a
	}
	js = 0
	jt = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[312])))
	qz = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[313])))
	qA = m.Env.PyDict_SetItem(m, ac, qy, qz)
	a = m.M
	if qA < js {
		d = bf
		e = ac
		f = r
		g = q
		c = n
		h = l
		i = js
		goto a
	}
	dn = 0
	bF = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[364])))
	qC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[306])))
	qD = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[266])))
	qE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[365])))
	ar = Fn7452(m, bF+838448, dn, qB, qC, qD, qE)
	a = m.M
	if ar == dn {
		d = bf
		e = ac
		f = r
		g = q
		c = n
		h = l
		i = dn
		goto a
	}
	qF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	qG = m.Env.PyList_Append(m, r, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = ac
	bG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bG {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bG + 1
	if bG == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	qH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	qI = m.G9
	qJ = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[316])))
	if qH != qI {
		goto cG
	}
	qK = m.Env.PyDict_SetItem(m, l, ju, ar)
	a = m.M
	jv = qK
cH:
	jw = 0
	if jw <= jv {
		goto cI
	}
	d = bf
	e = jw
	f = r
	g = q
	c = n
	h = l
	i = ar
	goto a
cG:
	qL = m.Env.PyObject_SetItem(m, l, ju, ar)
	a = m.M
	jv = qL
	goto cH
cI:
	jx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jx {
		goto bh
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jy
	if jy != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bh:
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[345])))
	aE = Fn7453(m, q, qN, n, l)
	a = m.M
	if aE == 0 {
		cu = r
		cv = 0
		goto p
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	Fn7457(m, r, aE)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jz {
		goto bi
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jA
	if jA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bi:
	jB = 0
	jC = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[266])))
	qQ = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[345])))
	qR = m.Env.PyDict_SetItem(m, qP, qQ, aE)
	a = m.M
	if qR < jB {
		cu = jB
		cv = aE
		goto p
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jD {
		goto bj
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jE
	if jE != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bj:
	jF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jF {
		goto bk
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jG
	if jG != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bk:
	jH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jH {
		goto bl
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jI
	if jI != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bl:
	jJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jJ {
		goto bm
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jK
	if jK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bm:
	qS = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[292])))
	bg = Fn7447(m, qT)
	a = m.M
	if bg == 0 {
		goto bn
	}
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[280])))
	bH = Fn7447(m, qV)
	a = m.M
	if bH != 0 {
		goto cJ
	}
	j9 = 185
	ka = 0
	kb = bg
	goto ag
bn:
	j = 1
	k = 185
	goto b
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bH
	bh = Fn7448(m, bg, b+44, -2147483647)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jL {
		goto bo
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jM
	if jM != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bo:
	jN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jN {
		goto bp
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jO
	if jO != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bp:
	if bh == 0 {
		goto bn
	}
	jP = 0
	jQ = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[266])))
	qX = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[366])))
	qY = m.Env.PyDict_SetItem(m, qW, qX, bh)
	a = m.M
	if !(jP <= qY) {
		ae = 185
		af = jP
		ag = bh
		goto e
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jR {
		goto bq
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jS
	if jS != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bq:
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		goto f
	}
	jT = 0
	jU = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[266])))
	q0 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[367])))
	q1 = m.Env.PyDict_SetItem(m, qZ, q0, bi)
	a = m.M
	if !(jT <= q1) {
		ae = 1
		af = jT
		ag = bi
		goto e
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jV {
		goto g
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jW
	if jW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto g
bv:
	q9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q9 != 0 {
		goto g
	}
	ra = m.G1
	rb = m.G3
	rc = *(*int32)(unsafe.Add(a, uint32(rb)))
	m.Env.PyErr_SetString(m, rc, ra+17840)
	a = m.M
	goto g
bx:
	kE = 0
	goto by
}
func Fn7710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	lk = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[368])))
	cO = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[369])))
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
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[370])))
	af = Fn7536(m, lr)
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
	Fn7562(m, kQ+58859, s, kQ+2283)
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
	lm = m.G13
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
	bV = Fn7565(m, cO)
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
	lz = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[368])))
	cY = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[371])))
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
	lF = m.G27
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
	lG = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lG
	ai = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[373])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[374])))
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
	lQ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[368])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[375])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[368])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[376])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[377])))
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
	lt = m.G27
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
	lu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lv
	ag = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[380])))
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
	Fn7518(m, cR)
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
	Fn7596(m, aU, eu, eu)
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
	lK = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[368])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[381])))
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
	lB = m.G13
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_GivenExceptionMatches(m, eC, lC)
	a = m.M
	if lD != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto h
aX:
	cZ = Fn7565(m, cY)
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
	lM = m.G13
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_GivenExceptionMatches(m, fh, lN)
	a = m.M
	if lO != 0 {
		goto cB
	}
	aR = 591
	goto o
aZ:
	fi = Fn7565(m, c2)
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
	lS = m.G13
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, fl, lT)
	a = m.M
	if lU == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	c5 = Fn7565(m, c4)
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
	ft = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[374])))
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
	lX = m.G13
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, fs, lY)
	a = m.M
	if lZ == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	l3 = Fn7565(m, c6)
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
	me = m.G21
	mf = m.G22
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
	fC = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[382])))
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
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[383])))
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
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[384])))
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
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[385])))
	fH = m.G22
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
	mv = m.G22
	if f == mv {
		goto a4
	}
	mw = m.G21
	if f == mw {
		goto a4
	}
	mx = m.G5
	if f != mx {
		goto cN
	}
a4:
	my = m.G22
	fK = base.B2i32(f == my)
cO:
	if fK != 0 {
		goto Z
	}
	fL = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[368])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[386])))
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
	mI = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[368])))
	de = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[386])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[387])))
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
	m9 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[368])))
	dk = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[386])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[387])))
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
	mC = m.G13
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
	da = Fn7565(m, c9)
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
	mK = m.G13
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
	b3 = Fn7565(m, de)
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
	f2 = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[388])))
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
	Fn7518(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	aB = b6
	aC = b6
c9:
	gf = 1
	m3 = Fn7693(m, g, m2, b+32, b+68, b+72, gf)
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
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[389])))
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
	oP = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[368])))
	dz = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[386])))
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
	id = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[390])))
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
	nH = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[368])))
	do = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[391])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[392])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[368])))
	dr = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[386])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[393])))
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
	oa = m.G27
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
	ob = Fn7547(m, aJ, cd, ce, hu)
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
	hz = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[382])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[382])))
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
	nb = m.G13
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
	dl = Fn7565(m, dk)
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
	gI = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[382])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[377])))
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
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[394])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[394])))
	nF = m.G22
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
	nJ = m.G13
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
	dp = Fn7565(m, do)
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
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[395])))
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
	nW = m.G13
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
	ds = Fn7565(m, dr)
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
	hE = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[382])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[377])))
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
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[394])))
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
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[394])))
	oy = m.G22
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
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[396])))
	oC = m.G5
	K = Fn7692(m, l1, oB, oC)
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
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[397])))
	oL = m.G5
	P = Fn7692(m, l1, oK, oL)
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
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[396])))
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
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[397])))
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
	oR = m.G13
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
	dA = Fn7565(m, dz)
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
	oZ = m.G25
	if ij != oZ {
		goto d2
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o0 = m.G25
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
	pF = m.G27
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
	i7 = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[377])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[398])))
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
	pi = m.G24
	if ij != pi {
		goto eb
	}
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pj = m.G24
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
	o1 = m.G24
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
	o5 = m.G25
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
	o6 = m.G32
	iu = m.T0[it].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if o6 != iu {
		aO = iu
		goto i
	}
	o7 = m.G32
	iv = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < iv {
		goto r
	}
	o8 = m.G32
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(o8))) = iw
	if iw != 0 {
		goto r
	}
	o9 = m.G32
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
	pf = m.G10
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = m.Env.PyErr_Format(m, pg, pe+122549, b)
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
	pr = m.G32
	iO = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if pr != iO {
		aO = iO
		goto i
	}
	ps = m.G32
	iP = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < iP {
		goto s
	}
	pt = m.G32
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(pt))) = iQ
	if iQ != 0 {
		goto s
	}
	pu = m.G32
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
	pA = m.G10
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_Format(m, pB, pz+122549, b+16)
	a = m.M
	goto b
ec:
	po = m.G25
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
	pn = m.G24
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
	jg = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[399])))
	pQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(pQ)+76))
	if jh == 0 {
		goto en
	}
	pR = m.G22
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
	pT = m.G22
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
	p0 = m.G15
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
	p6 = m.G15
	if a5 == p6 {
		bK = cA
		goto m
	}
	goto l
cu:
	jM = m.G1
	Fn7562(m, jM+58859, 586, jM+2283)
	a = m.M
	Fn7707(m, aw, b+72, b+68, b+76)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jN {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = jN + 1
eD:
	jO = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[368])))
	d4 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[400])))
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
	jS = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[401])))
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
	qk = m.G27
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
	bO = Fn7547(m, aQ, cD, cE, jY)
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
	Fn7596(m, bO, j5, j5)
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
	Fn7707(m, bQ, b+64, b+60, b+56)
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
	qc = m.G13
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_GivenExceptionMatches(m, jQ, qd)
	a = m.M
	if qe != 0 {
		goto eL
	}
	X = 0
	goto j
bQ:
	jR = Fn7565(m, d4)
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
