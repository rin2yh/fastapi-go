//go:build !arm64 && !amd64

package p39

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p38"
	"unsafe"
)

func Fn4256(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4121(m, kS+64824, A, kS+3506)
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
	J = Fn4118(m, lb)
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
	lf = m.G27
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
	lj = m.G12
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
	aJ = Fn4130(m, a9, ed, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	Fn4106(m, cD)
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
	Fn4169(m, aJ, bE, bE, bE)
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
	cB = Fn4257(m, a7, ld)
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
	m2 = Fn4135(m, as, ag)
	a = m.M
	dj = m2
aV:
	if dj != 0 {
		goto c
	}
aW:
	na = m.G9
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
	nc = Fn4135(m, at, ah)
	a = m.M
	dn = nc
aX:
	if dn != 0 {
		goto c
	}
aY:
	nk = m.G36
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
	nm = Fn4135(m, au, ai)
	a = m.M
	dr = nm
aZ:
	if dr == 0 {
		aE = r
		goto f
	}
c:
	hg = m.G1
	Fn4121(m, hg+64824, r, hg+3506)
	a = m.M
	Fn4122(m, aR, b+76, b+64, b+72)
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
	Fn4122(m, by, b+56, b+52, b+48)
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
	ln = m.G22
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
	er = Fn4134(m, cE)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = eC + 20102
	lB = m.G4
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, eC+125025, b)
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
	lF = m.G16
	lG = m.G1
	if eD == lF {
		goto cR
	}
	eE = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[14])))
	lH = m.G35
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
	lO = Fn4258(m, aL, eN, b+60, b+68, b+72, eO)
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
	lJ = m.G13
	if eK == lJ {
		goto a8
	}
	lK = m.G14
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
	lS = m.G10
	if cL == lS {
		goto l
	}
	lT = m.G26
	if cL != lT {
		goto c3
	}
	if e == bf {
		goto a
	}
	goto l
c3:
	lU = m.G27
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
	lZ = m.G18
	if N == lZ {
		goto bd
	}
	l2 = m.G17
	if N == l2 {
		goto bd
	}
	l3 = m.G5
	if N != l3 {
		goto c4
	}
bd:
	l4 = m.G18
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
	ms = m.G12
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
	aO = Fn4130(m, bi, fm, fl)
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
	l9 = m.G10
	if cO == l9 {
		goto ad
	}
	ma = m.G26
	if cO != ma {
		goto di
	}
	if e == bg {
		goto a
	}
	goto ad
di:
	mb = m.G27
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
	md = m.G18
	if O == md {
		goto bj
	}
	me = m.G17
	if O == me {
		goto bj
	}
	mf = m.G5
	if O != mf {
		goto dj
	}
bj:
	mg = m.G18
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
	mo = m.G22
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, fg, mp)
	a = m.M
	if mq == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	cU = Fn4134(m, cT)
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
	mv = Fn4135(m, ao, ae)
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
	mB = m.G24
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
	nV = m.G12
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
	aW = Fn4130(m, bq, hX, hY)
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
	mN = m.G22
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, gq, mO)
	a = m.M
	if mP != 0 {
		goto dP
	}
	r = 359
	goto e
bx:
	gr = Fn4134(m, db)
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
		mW = Fn4259(m, aq, c)
		a = m.M
		j = mW
		goto bw
	}
dQ:
	mX = Fn4260(m, aq, c)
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
	m8 = m.G24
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
	ni = m.G24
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
	ns = m.G24
	dr = base.B2i32(ai == ns)
	goto aZ
cG:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto d5
	}
	nw = m.G22
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = m.Env.PyErr_GivenExceptionMatches(m, hk, nx)
	a = m.M
	if ny == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	hl = Fn4134(m, ds)
	a = m.M
	if hl == 0 {
		goto ap
	}
	k = hl
	goto a0
cH:
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[8])))
	nB = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	nC = m.G27
	if nB == nC {
		F = bX
		goto bz
	}
	hm = Fn4257(m, bX, nA)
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
	nG = m.G27
	if nF == nG {
		aj = bY
		goto d6
	}
	hn = Fn4257(m, bY, nE)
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
	bm = Fn4261(m, b+16, 4, nJ+nK+15, hq<<(uint(hr)%32)>>(uint(hs)%32)+int32(uint32(hq)>>(uint(ht)%32))&hu|(hp<<(uint(hr)%32)>>(uint(hs)%32)+int32(uint32(hp)>>(uint(ht)%32))&hu))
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
	nM = m.G12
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
	nN = Fn4130(m, bn, hE, hD)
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
	Fn4169(m, bo, bZ, bZ, bZ)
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
	ow = m.G27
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
	bs = Fn4261(m, b+16, 6, oL+oM+oN+34, iN<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(iN)>>(uint(dK)%32))&dL|(iM<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(iM)>>(uint(dK)%32))&dL)|(iO<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(iO)>>(uint(dK)%32))&dL))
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
	ot = m.G22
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
	n0 = Fn4135(m, ax, al)
	a = m.M
	dC = n0
bN:
	if dC == 0 {
		goto v
	}
aF:
	b7 = m.G1
	Fn4121(m, b7+64824, 363, b7+3506)
	a = m.M
	Fn4122(m, bk, b+72, b+76, b+64)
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
	og = m.G27
	if of == og {
		G = b8
		goto ei
	}
	iG = Fn4257(m, b8, oe)
	a = m.M
	if iG == 0 {
		goto bK
	}
	G = iG
ei:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oh = m.G27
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
	nR = m.G22
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_GivenExceptionMatches(m, hS, nS)
	a = m.M
	if nT == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	dx = Fn4134(m, dw)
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
	n6 = m.G24
	dC = base.B2i32(al == n6)
	goto bN
eh:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto es
	}
	oa = m.G22
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_GivenExceptionMatches(m, iE, ob)
	a = m.M
	if oc == 0 {
		goto bJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
es:
	iF = Fn4134(m, dD)
	a = m.M
	if iF == 0 {
		goto bJ
	}
	u = iF
	goto bO
ej:
	oi = m.G26
	if dF != oi {
		goto et
	}
	oj = m.G26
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
	om = m.G10
	if dF == om {
		on = m.G10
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
	iK = Fn4134(m, dy)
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
	ox = m.G26
	if dG != ox {
		goto eu
	}
	oy = m.G26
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
	oB = m.G10
	if dG == oB {
		oC = m.G10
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
	oP = m.G12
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
	oQ = Fn4130(m, bt, i0, iZ)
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
	Fn4169(m, bu, cb, cb, cb)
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
	oU = m.G27
	if oT != oU {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
eC:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oV = m.G27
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
	o7 = m.G27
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
	bw = Fn4261(m, b+16, 6, pm+pn+po+44, jp<<(uint(dR)%32)>>(uint(dS)%32)+int32(uint32(jp)>>(uint(dT)%32))&dU|(jo<<(uint(dR)%32)>>(uint(dS)%32)+int32(uint32(jo)>>(uint(dT)%32))&dU)|(jq<<(uint(dR)%32)>>(uint(dS)%32)+int32(uint32(jq)>>(uint(dT)%32))&dU))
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
	jl = Fn4257(m, ch, oS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jl
	if jl == 0 {
		goto b1
	}
	goto eC
eD:
	oW = m.G26
	if dO != oW {
		goto eG
	}
	oX = m.G26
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
	o0 = m.G10
	if dO == o0 {
		o1 = m.G10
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
	o8 = m.G26
	if dP != o8 {
		goto eH
	}
	o9 = m.G26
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
	pc = m.G10
	if dP == pc {
		pd = m.G10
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
	pq = m.G12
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
	a0 = Fn4130(m, bx, jC, jB)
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
	Fn4169(m, a0, cm, cm, cm)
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
func Fn8109(m *base.Module, l0 int32) int32 {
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
func Fn8118(m *base.Module, l0 int32) int32 {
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
	dJ = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[22]))) = l0
	ca = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[23]))) = ca
	cO = 0
	if ca != 0 {
		goto br
	}
	p = b
	q = cO
	r = 1
b:
	rQ = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[22])))
	if kh == 0 {
		goto bs
	}
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[23])))
	if q^1|base.B2i32(rS == 0) != 0 {
		cN = kh
		goto bt
	}
	dG = m.G1
	Fn8136(m, dG+56818, r, dG+3286)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[22])))
	if ki == 0 {
		ac = p
		goto g
	}
	cN = ki
bt:
	rT = m.G1
	*(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[22]))) = 0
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
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[22])))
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
	m.Env.PyErr_SetString(m, kq, ko+123065)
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
	dO = m.Env.PyImport_AddModuleRef(m, dN+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[24]))) = dO
	if dO == 0 {
		p = b
		q = cO
		r = 1
		goto b
	}
	dP = m.G1
	dQ = m.Env.PyImport_AddModuleRef(m, dP+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[25]))) = dQ
	if dQ == 0 {
		p = b
		q = cO
		r = 1
		goto b
	}
	dR = 0
	cP = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[22])))
	ks = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[24])))
	kt = m.Env.PyObject_SetAttrString(m, kr, cP+95811, ks)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cR + 56823
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR + 54375
	dT = b + 48
	kv = m.Env.PyOS_snprintf(m, dT, int32(200), cR+72655, b+dS)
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
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[26]))) = dW
	if dW == 0 {
		p = b
		q = dV
		r = 1
		goto b
	}
	dX = 0
	dY = m.G1
	dZ = m.Env.PyBytes_FromStringAndSize(m, dY+125320, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[27]))) = dZ
	if dZ == 0 {
		p = b
		q = dX
		r = 1
		goto b
	}
	d0 = 0
	d1 = m.G1
	d2 = m.Env.PyUnicode_FromStringAndSize(m, d1+125320, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[28]))) = d2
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
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(ky+523968+cU))))
	aI = d4
	cb = kz | 65280
	ah = cU + 1
bz:
	if cb&1 == 0 {
		goto bA
	}
	kA = m.G1
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(kA+523968+ah))))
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
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(kF+523248+cf))))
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
	d7 = kC + 523968 + ah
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
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(kD+523968+ah+2))))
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
	m.Env.PyErr_SetString(m, rP, rN+71636)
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
	*(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[29]))) = ef
	if ef == 0 {
		goto j
	}
	kK = m.G1
	eg = m.Env.PyBytes_FromStringAndSize(m, bv+7, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[30]))) = eg
	if eg == 0 {
		goto j
	}
	kL = m.G1
	eh = m.Env.PyBytes_FromStringAndSize(m, bv+12, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[31]))) = eh
	if eh == 0 {
		goto j
	}
	kM = m.G1
	ei = m.Env.PyBytes_FromStringAndSize(m, bv+19, int32(132))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[32]))) = ei
	if ei == 0 {
		goto j
	}
	kN = m.G1
	ej = m.Env.PyBytes_FromStringAndSize(m, bv+151, int32(61))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[33]))) = ej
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
	kP = *(*int32)(unsafe.Add(a, uint32(kO+1026756+c2)))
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
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[34]))) = ep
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
	es = Fn8119(m, 0, er+886896, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[35]))) = es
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
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(kI+1026756+cf+156))) = ch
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
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[36])))
	if kZ == 0 {
		goto bN
	}
	c3 = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[22])))
	k1 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[37])))
	k2 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[38])))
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
	k5 = m.Env.PyDict_GetItemString(m, c4, k4+56823)
	a = m.M
	if k5 != 0 {
		goto bO
	}
	ew = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[22])))
	k7 = m.Env.PyDict_SetItemString(m, c4, ew+56823, k6)
	a = m.M
	if k7 < 0 {
		goto d
	}
bO:
	B = m.G1
	ci = m.G16
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[39]))) = ci
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[40]))) = ci
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[41]))) = ci
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[42]))) = ci
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[43]))) = B + 1027612
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[44]))) = B + 1027464
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45]))) = B + 1027412
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[46]))) = B + 1027380
	k8 = Fn8120(m)
	a = m.M
	if k8 < 0 {
		goto d
	}
	k9 = Fn8121(m)
	a = m.M
	if k9 < 0 {
		goto d
	}
	la = Fn8122(m)
	a = m.M
	if la < 0 {
		goto d
	}
	lb = Fn8123(m)
	a = m.M
	if lb < 0 {
		goto d
	}
	N = 1
	bx = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[47])))
	aJ = Fn8124(m, ld, bx, bx, bx, bx)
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
	le = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[23])))
	lf = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[47])))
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
	lh = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lh
	c5 = 0
	li = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[49])))
	ai = Fn8124(m, li, b+48, 1, c5, c5)
	a = m.M
	if ai == 0 {
		p = b
		q = 1
		r = 6
		goto b
	}
	eB = 6
	lj = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[48])))
	aK = Fn8125(m, ai, eC)
	a = m.M
	if aK == 0 {
		cy = ai
		cz = eB
		cA = c5
		goto m
	}
	eD = 0
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[23])))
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
	ln = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ln
	c6 = 0
	lo = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[51])))
	aj = Fn8124(m, lo, b+48, 1, c6, c6)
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
	eK = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[50])))
	aL = Fn8125(m, aj, eK)
	a = m.M
	if aL == 0 {
		cy = aj
		cz = eJ
		cA = c6
		goto m
	}
	eL = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[23])))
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
	lt = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lv
	r0 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = r0
	lw = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ly
	eQ = 8
	lz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[59])))
	eR = 0
	aM = Fn8124(m, lz, b+48, eQ, eR, eR)
	a = m.M
	if aM == 0 {
		p = b
		q = 1
		r = eQ
		goto b
	}
	ak = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lC
	r1 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = r1
	lD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lF
	c7 = 0
bT:
	eS = *(*int32)(unsafe.Add(a, uint32(b+48+c7)))
	aN = Fn8125(m, aM, eS)
	a = m.M
	if aN == 0 {
		goto R
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[23])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lL
	c8 = 0
	lM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[63])))
	y = Fn8124(m, lM, b+48, 3, c8, c8)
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
	mv = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[65])))
	fN = 1
	mx = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[66])))
	ap = Fn8124(m, mw, b+48, fN, mx, fN)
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
	eY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[62])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[61])))
	aO = 10
	e0 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[60])))
	aP = Fn8125(m, y, e0)
	a = m.M
	if aP == 0 {
		cy = y
		cz = aO
		cA = c8
		goto m
	}
	e1 = 0
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[23])))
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
	aQ = Fn8125(m, y, eZ)
	a = m.M
	if aQ == 0 {
		R = y
		S = aO
		goto e
	}
	e4 = 0
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[23])))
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
	aR = Fn8125(m, y, eY)
	a = m.M
	if aR == 0 {
		R = y
		S = aO
		goto e
	}
	e7 = 0
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[23])))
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
	lW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[68])))
	fc = 1
	lY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[69])))
	al = Fn8124(m, lX, b+48, fc, lY, fc)
	a = m.M
	if al == 0 {
		p = b
		q = 1
		r = 12
		goto b
	}
	fd = 12
	lZ = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[67])))
	aS = Fn8125(m, al, fe)
	a = m.M
	if aS == 0 {
		R = al
		S = fd
		goto e
	}
	ff = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[23])))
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
	l4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[71])))
	fk = 1
	l6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[72])))
	am = Fn8124(m, l5, b+48, fk, l6, fk)
	a = m.M
	if am == 0 {
		p = b
		q = 1
		r = 13
		goto b
	}
	fl = 13
	l7 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[70])))
	aT = Fn8125(m, am, fm)
	a = m.M
	if aT == 0 {
		R = am
		S = fl
		goto e
	}
	fn = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[23])))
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
	mb = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[74])))
	fs = 1
	md = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[75])))
	an = Fn8124(m, mc, b+48, fs, md, fs)
	a = m.M
	if an == 0 {
		p = b
		q = 1
		r = 14
		goto b
	}
	ft = 14
	me = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[73])))
	aU = Fn8125(m, an, fu)
	a = m.M
	if aU == 0 {
		R = an
		S = ft
		goto e
	}
	fv = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[23])))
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
	mi = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[47])))
	fA = 1
	mk = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[77])))
	ao = Fn8124(m, mj, b+48, fA, mk, fA)
	a = m.M
	if ao == 0 {
		p = b
		q = 1
		r = 15
		goto b
	}
	fB = 15
	ml = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[76])))
	aV = Fn8125(m, ao, fC)
	a = m.M
	if aV == 0 {
		R = ao
		S = fB
		goto e
	}
	fD = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[23])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[52])))
	O = Fn8126(m, mq)
	a = m.M
	if O == 0 {
		p = b
		q = 1
		r = 17
		goto b
	}
	mr = m.G18
	if O == mr {
		goto ai
	}
	ms = m.G17
	if O == ms {
		goto ai
	}
	mt = m.G5
	if O != mt {
		goto bW
	}
ai:
	mu = m.G18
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
	mN = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[23])))
	mO = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[78])))
	mP = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[79])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[64])))
	aW = Fn8125(m, ap, mz)
	a = m.M
	if aW == 0 {
		R = ap
		S = fO
		goto e
	}
	fP = 0
	fQ = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[23])))
	mB = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[80])))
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
	mD = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[83])))
	mG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[84])))
	P = Fn8124(m, mF, b+48, 2, mG, 1)
	a = m.M
	if P == 0 {
		p = b
		q = 1
		r = 19
		goto b
	}
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[82])))
	cl = 19
	fX = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[81])))
	aX = Fn8125(m, P, fX)
	a = m.M
	if aX == 0 {
		R = P
		S = cl
		goto e
	}
	fY = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[23])))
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
	aY = Fn8125(m, P, fW)
	a = m.M
	if aY == 0 {
		R = P
		S = cl
		goto e
	}
	f1 = 0
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[23])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[56])))
	ae = Fn8126(m, mS)
	a = m.M
	if ae == 0 {
		p = b
		q = 1
		r = 24
		goto b
	}
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[85])))
	cm = 0
	dg = 24
	mV = m.G14
	aZ = Fn8127(m, mV, mU)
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
	mX = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mX
	mY = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mY
	mZ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mZ
	m0 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[86])))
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
	a1 = Fn8127(m, ae, a0)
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
	m3 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[23])))
	m4 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[85])))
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
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[85])))
	a2 = Fn8126(m, m7)
	a = m.M
	if a2 == 0 {
		p = b
		q = 1
		r = 25
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	m8 = m.G27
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
	m9 = m.G16
	a4 = Fn8127(m, m9, a3)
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
	na = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[23])))
	nb = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[86])))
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
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[48])))
	Q = Fn8126(m, ne)
	a = m.M
	if Q == 0 {
		p = b
		q = 1
		r = 27
		goto b
	}
	gn = 27
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[53])))
	a5 = Fn8126(m, ng)
	a = m.M
	if a5 == 0 {
		dz = gn
		dA = Q
		dB = co
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	aq = Fn8128(m, b+48, 1)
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
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[53])))
	a6 = Fn8126(m, ni)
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
	a8 = Fn8127(m, Q, a7)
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
	nj = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[23])))
	nk = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[87])))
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
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[48])))
	af = Fn8126(m, nn)
	a = m.M
	if af == 0 {
		p = b
		q = 1
		r = 29
		goto b
	}
	gD = 29
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[86])))
	a9 = Fn8126(m, np)
	a = m.M
	if a9 == 0 {
		cv = gD
		cw = cp
		cx = af
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = Fn8128(m, b+48, 1)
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
	z = Fn8127(m, af, bb)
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
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[48])))
	C = Fn8126(m, ns)
	a = m.M
	if C == cq {
		jJ = dj
		jK = cq
		jL = z
		goto ar
	}
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[86])))
	ag = Fn8126(m, nu)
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
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[53])))
	bc = Fn8126(m, nw)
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
	bd = Fn8127(m, nx, bc)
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
	be = Fn8128(m, b+48, 2)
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
	bg = Fn8127(m, C, bf)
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
	bh = Fn8129(m, z, bg)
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
	nz = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[23])))
	nA = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[88])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[54])))
	bi = Fn8126(m, nD)
	a = m.M
	if bi == 0 {
		p = b
		q = 1
		r = 31
		goto b
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[89])))
	bj = Fn8127(m, bi, nF)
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
	nG = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[23])))
	nH = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[90])))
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
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[60])))
	bk = Fn8126(m, nK)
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
	d = Fn8130(m, s)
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
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[91])))
	nN = m.G17
	nO = m.Env.PyDict_SetItem(m, e, nM, nN)
	a = m.M
	if nO < 0 {
		t = e
		u = o
		v = s
		w = d
		goto c
	}
	n = Fn8131(m, d, e)
	a = m.M
	if n == 0 {
		t = e
		u = o
		v = s
		w = d
		goto c
	}
	dl = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[92])))
	nP = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[93])))
	nQ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[94])))
	g = Fn8132(m, n, d, hi, hi, e, nP, nQ)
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
	nS = m.Env.PyDict_SetItemString(m, g, nR+96764, s)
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
	nT = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[95])))
	nU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[96])))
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
	nW = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[97])))
	nX = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[98])))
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
	nZ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[99])))
	n0 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[100])))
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
	n2 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[101])))
	n3 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[102])))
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
	n5 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[103])))
	n6 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[102])))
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
	n8 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[104])))
	n9 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[102])))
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
	ob = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[105])))
	oc = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[106])))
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
	oe = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[107])))
	of = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[108])))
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
	oh = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[109])))
	oi = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[110])))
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
	ok = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[111])))
	ol = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[102])))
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
	on = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[112])))
	oo = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[102])))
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
	oq = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[113])))
	or = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[102])))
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
	ot = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[114])))
	ou = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[102])))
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
	ow = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[115])))
	ox = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[102])))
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
	oz = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[116])))
	oA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[102])))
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
	oC = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[117])))
	oD = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[102])))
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
	oF = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[118])))
	oG = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[119])))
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
	oI = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[120])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[121])))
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
	oL = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[122])))
	oM = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[102])))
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
	oO = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[123])))
	oP = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[124])))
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
	oR = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[125])))
	oS = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[126])))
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
	oU = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[127])))
	oV = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[102])))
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
	oX = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[128])))
	oY = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[129])))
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
	o0 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[130])))
	o1 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[131])))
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
	o3 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[132])))
	o4 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[133])))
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
	o6 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[134])))
	o7 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[135])))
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
	o9 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[136])))
	pa = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[137])))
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
	pc = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[138])))
	pd = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[137])))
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
	pf = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[139])))
	pg = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[140])))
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
	pi = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[141])))
	pj = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[102])))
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
	pl = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[142])))
	pm = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[102])))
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
	po = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[143])))
	pp = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[144])))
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
	pr = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[145])))
	ps = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[102])))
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
	pu = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[146])))
	pv = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[102])))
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
	px = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[147])))
	py = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[148])))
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
	pA = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[149])))
	pB = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[150])))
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
	pD = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[151])))
	pE = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[102])))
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
	pG = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[152])))
	pH = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[153])))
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
	pJ = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[154])))
	pK = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[102])))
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
	pM = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[155])))
	pN = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[156])))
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
	pP = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[157])))
	pQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[102])))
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
	pS = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[158])))
	pT = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[102])))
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
	pV = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[159])))
	pW = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[160])))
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
	pY = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[161])))
	pZ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[102])))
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
	p1 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[162])))
	p2 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[102])))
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
	p4 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[163])))
	p5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[102])))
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
	p7 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[164])))
	p8 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[102])))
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
	qa = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[165])))
	qb = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[102])))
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
	qe = m.G16
	qf = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[166])))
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
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[92])))
	ar = Fn8133(m, n, qj, d, g, e)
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
	ql = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[23])))
	qm = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[92])))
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
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[167])))
	bl = Fn8126(m, qp)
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
	qr = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qr
	as = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[169])))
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
	qs = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[23])))
	qt = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[168])))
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
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[58])))
	T = Fn8126(m, qw)
	a = m.M
	if T == 0 {
		goto as
	}
	iz = 1219
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[62])))
	by = Fn8126(m, qy)
	a = m.M
	if by == 0 {
		goto at
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qA
	at = Fn8134(m, by, b+52, -2147483647, cs)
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
	qB = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[171])))
	qC = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[92])))
	qD = m.Env.PyDict_SetItem(m, U, qB, qC)
	a = m.M
	if qD < iC {
		du = iC
		goto v
	}
	iE = 0
	iF = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[172])))
	qF = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[173])))
	qG = m.Env.PyDict_SetItem(m, U, qE, qF)
	a = m.M
	if qG < iE {
		du = iE
		goto v
	}
	dn = 0
	bz = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[174])))
	qI = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[93])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[23])))
	qK = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[175])))
	au = Fn8135(m, bz+886832, qH, dn, qI, qJ, qK)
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
	bB = Fn8134(m, at, b+52, -2147483647, iG)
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
	bn = Fn8134(m, T, b+52, -2147483647, iL)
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
	qM = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[23])))
	qN = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[174])))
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
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[58])))
	V = Fn8126(m, qQ)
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
	qR = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[171])))
	qS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[92])))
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
	qU = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[172])))
	qV = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[173])))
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
	qX = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[174])))
	qY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[93])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[23])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[176])))
	av = Fn8135(m, bC+886848, qX, do, qY, qZ, q0)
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
	bo = Fn8134(m, V, b+52, -2147483647, iY)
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
	q2 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[23])))
	q3 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[174])))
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
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[58])))
	aw = Fn8126(m, q6)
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
	q7 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[171])))
	q8 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[177])))
	q9 = m.Env.PyDict_SetItem(m, W, q7, q8)
	a = m.M
	if q9 < i7 {
		dt = i7
		goto w
	}
	i9 = 0
	ja = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[172])))
	rb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[173])))
	rc = m.Env.PyDict_SetItem(m, W, ra, rb)
	a = m.M
	if rc < i9 {
		dt = i9
		goto w
	}
	dp = 0
	bE = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[174])))
	re = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[93])))
	rf = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[23])))
	rg = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[178])))
	ax = Fn8135(m, bE+886864, rd, dp, re, rf, rg)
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
	bp = Fn8134(m, aw, b+52, -2147483647, jb)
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
	ri = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[23])))
	rj = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[174])))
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
	rl = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[171])))
	rm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[179])))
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
	ro = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[180])))
	rp = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[53])))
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
	rr = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[172])))
	rs = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[173])))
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
	ru = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[174])))
	rv = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[93])))
	rw = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[23])))
	rx = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[181])))
	X = Fn8135(m, bG+886880, ru, dq, rv, rw, rx)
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
	dr = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[182])))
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
	rA = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[23])))
	rB = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[174])))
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
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[67])))
	bq = Fn8126(m, rE)
	a = m.M
	if bq == 0 {
		goto bk
	}
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[37])))
	bI = Fn8126(m, rG)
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
	br = Fn8134(m, bq, b+52, -2147483647, jv)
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
	rH = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[23])))
	rI = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[183])))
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
	rK = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[23])))
	rL = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[184])))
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
	m.Env.PyErr_SetString(m, rX, rV+56818)
	a = m.M
	ac = p
	goto g
bu:
	kl = 0
	goto bv
}
func Fn8202(m *base.Module, l0 int32) int32 {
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
	dI = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[185])))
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
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[185]))) = l0
	cd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[186]))) = cd
	cz = 0
	if cd != 0 {
		goto bu
	}
	j = cz
	k = 1
b:
	q5 = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[185])))
	if kA == 0 {
		goto bv
	}
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[186])))
	if j^1|base.B2i32(q7 == 0) != 0 {
		cy = kA
		goto bw
	}
	dG = m.G1
	Fn8221(m, dG+17986, k, dG+1717)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[185])))
	if kB == 0 {
		goto g
	}
	cy = kB
bw:
	q8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[185]))) = 0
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
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[185])))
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
	m.Env.PyErr_SetString(m, kJ, kH+119167)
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
	dN = m.Env.PyImport_AddModuleRef(m, dM+19681)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[187]))) = dN
	if dN == 0 {
		j = cz
		k = 1
		goto b
	}
	dO = m.G1
	dP = m.Env.PyImport_AddModuleRef(m, dO+63466)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[188]))) = dP
	if dP == 0 {
		j = cz
		k = 1
		goto b
	}
	dQ = 0
	cA = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[185])))
	kL = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[187])))
	kM = m.Env.PyObject_SetAttrString(m, kK, cA+95811, kL)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC + 17991
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cC + 54375
	dS = b + 48
	kO = m.Env.PyOS_snprintf(m, dS, int32(200), cC+72655, b+dR)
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
	*(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[189]))) = dV
	if dV == 0 {
		j = dU
		k = 1
		goto b
	}
	dW = 0
	dX = m.G1
	dY = m.Env.PyBytes_FromStringAndSize(m, dX+125320, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[190]))) = dY
	if dY == 0 {
		j = dW
		k = 1
		goto b
	}
	dZ = 0
	d0 = m.G1
	d1 = m.Env.PyUnicode_FromStringAndSize(m, d0+125320, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[191]))) = d1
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
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(kR+527808+cF))))
	aP = d3
	ce = kS | 65280
	aF = cF + 1
bC:
	if ce&1 == 0 {
		goto bD
	}
	kT = m.G1
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(kT+527808+aF))))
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
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(kY+527184+ci))))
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
	d6 = kV + 527808 + aF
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
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(kW+527808+aF+2))))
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
	m.Env.PyErr_SetString(m, q4, q2+71636)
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
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[192]))) = ee
	if ee == 0 {
		goto h
	}
	k2 = m.G1
	ef = m.Env.PyBytes_FromStringAndSize(m, aQ+30, int32(49))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[193]))) = ef
	if ef == 0 {
		goto h
	}
	k3 = m.G1
	eg = m.Env.PyBytes_FromStringAndSize(m, aQ+79, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[194]))) = eg
	if eg == 0 {
		goto h
	}
	k4 = m.G1
	eh = m.Env.PyBytes_FromStringAndSize(m, aQ+113, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[195]))) = eh
	if eh == 0 {
		goto h
	}
	k5 = m.G1
	ei = m.Env.PyBytes_FromStringAndSize(m, aQ+135, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[196]))) = ei
	if ei == 0 {
		goto h
	}
	k6 = m.G1
	ej = m.Env.PyBytes_FromStringAndSize(m, aQ+159, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[197]))) = ej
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
	k8 = *(*int32)(unsafe.Add(a, uint32(k7+1027748+cN)))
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
	ep = Fn8203(m, 0, eo+888048, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[198]))) = ep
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
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[198])))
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
	*(*int32)(unsafe.Add(a, uint32(k0+1027748+ci+136))) = ck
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
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[199])))
	if lh == 0 {
		goto bQ
	}
	cO = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[185])))
	lj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[200])))
	lk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[201])))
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
	ln = m.Env.PyDict_GetItemString(m, cP, lm+17991)
	a = m.M
	if ln != 0 {
		goto bR
	}
	et = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[185])))
	lp = m.Env.PyDict_SetItemString(m, cP, et+17991, lo)
	a = m.M
	if lp < 0 {
		goto f
	}
bR:
	lq = Fn8204(m)
	a = m.M
	if lq < 0 {
		goto f
	}
	lr = Fn8205(m)
	a = m.M
	if lr < 0 {
		goto f
	}
	ls = Fn8206(m)
	a = m.M
	if ls < 0 {
		goto f
	}
	aR = 1
	lt = Fn8207(m)
	a = m.M
	if !(0 <= lt) {
		j = aR
		k = 1
		goto b
	}
	cQ = m.G1
	rf = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = rf
	lu = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lu
	cR = 0
	lv = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[204])))
	X = Fn8208(m, lv, b+48, 3, cR, cR)
	a = m.M
	if X == 0 {
		j = aR
		k = 5
		goto b
	}
	cS = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[203])))
	ev = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[205])))
	aS = 5
	ew = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[202])))
	aT = Fn8209(m, X, ew)
	a = m.M
	if aT == 0 {
		ae = aS
		af = cR
		ag = X
		goto e
	}
	ex = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[186])))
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
	aU = Fn8209(m, X, ev)
	a = m.M
	if aU == 0 {
		bj = aS
		bk = X
		goto i
	}
	eA = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[186])))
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
	aV = Fn8209(m, X, eu)
	a = m.M
	if aV == 0 {
		bj = aS
		bk = X
		goto i
	}
	eD = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[186])))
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
	lF = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lF
	cT = 0
	lG = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[207])))
	aG = Fn8208(m, lG, b+48, 1, cT, cT)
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
	eK = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[206])))
	aW = Fn8209(m, aG, eK)
	a = m.M
	if aW == 0 {
		ae = eJ
		af = cT
		ag = aG
		goto e
	}
	eL = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[186])))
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
	lL = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lL
	cU = 0
	lM = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[209])))
	aH = Fn8208(m, lM, b+48, 1, cU, cU)
	a = m.M
	if aH == 0 {
		j = 1
		k = 8
		goto b
	}
	eR = 8
	lN = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[208])))
	aX = Fn8209(m, aH, eS)
	a = m.M
	if aX == 0 {
		ae = eR
		af = cU
		ag = aH
		goto e
	}
	eT = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[186])))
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
	lR = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lR
	cV = 0
	lS = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[211])))
	aI = Fn8208(m, lS, b+48, 1, cV, cV)
	a = m.M
	if aI == 0 {
		j = 1
		k = 10
		goto b
	}
	eZ = 10
	lT = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[210])))
	aY = Fn8209(m, aI, e0)
	a = m.M
	if aY == 0 {
		ae = eZ
		af = cV
		ag = aI
		goto e
	}
	e1 = 0
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[186])))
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
	lX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[213])))
	e6 = 1
	lZ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[214])))
	aJ = Fn8208(m, lY, b+48, e6, lZ, e6)
	a = m.M
	if aJ == 0 {
		j = 1
		k = 12
		goto b
	}
	e7 = 12
	l1 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[212])))
	aZ = Fn8209(m, aJ, e8)
	a = m.M
	if aZ == 0 {
		bj = e7
		bk = aJ
		goto i
	}
	e9 = 0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[186])))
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
	l5 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[216])))
	fe = 1
	l7 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[217])))
	aK = Fn8208(m, l6, b+48, fe, l7, fe)
	a = m.M
	if aK == 0 {
		j = 1
		k = 13
		goto b
	}
	ff = 13
	l8 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[215])))
	a0 = Fn8209(m, aK, fg)
	a = m.M
	if a0 == 0 {
		bj = ff
		bk = aK
		goto i
	}
	fh = 0
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[186])))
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
	mc = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[186])))
	md = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[218])))
	me = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[219])))
	mf = m.Env.PyDict_SetItem(m, mc, md, me)
	a = m.M
	if !(0 <= mf) {
		j = 1
		k = 15
		goto b
	}
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[215])))
	a1 = Fn8210(m, mh)
	a = m.M
	if a1 == 0 {
		j = 1
		k = 28
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cZ = 0
	fm = 28
	Y = Fn8211(m, a1, b+48|4, -2147483648)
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
	mi = m.G27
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
	mv = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	mx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ft = 31
	fu = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	a2 = Fn8212(m, b+48, 3, mx+ft, fu<<25>>(uint(ft)%32)+int32(uint32(fu)>>2)&7)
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
	my = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[186])))
	mz = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[222])))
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
	I = Fn8217(m, H)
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
	mj = m.G26
	if c0 != mj {
		goto b0
	}
	mk = m.G26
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
	mn = m.G10
	if c0 == mn {
		mo = m.G10
		mp = *(*int32)(unsafe.Add(a, uint32(mo)+44))
		mq = m.T0[mp].(func(*base.Module, int32) int32)(m, Y)
		a = m.M
		cl = mq
		goto al
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[191])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[203])))
	a3 = Fn8210(m, mC)
	a = m.M
	if a3 == 0 {
		j = 1
		k = 29
		goto b
	}
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[223])))
	a4 = Fn8213(m, a3, mE)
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
	mF = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[186])))
	mG = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[224])))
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
	mI = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[189])))
	fH = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[225])))
	mJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[226])))
	mK = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[227])))
	z = Fn8214(m, fG, mI, fH, fH, mJ, mK)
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
	mL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[228])))
	mM = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[229])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[230])))
	mP = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[231])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[232])))
	mS = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[233])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[234])))
	mV = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[226])))
	mW = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[186])))
	mX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[235])))
	as = Fn8215(m, bo+887920, c3, mU, mV, mW, mX)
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
	m0 = m.G16
	m1 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[236])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[232])))
	m5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[229])))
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
	m7 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[237])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[226])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[186])))
	na = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[238])))
	au = Fn8215(m, bq+887936, c4, m7, m8, m9, na)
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
	nd = m.G16
	ne = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[239])))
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
	nh = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[189])))
	ni = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[225])))
	f1 = 82
	nj = m.G8
	aL = Fn8216(m, nj, ni, nh, z)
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
	nl = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[186])))
	nm = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[225])))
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
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[225])))
	a6 = Fn8210(m, np)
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
	aa = Fn8217(m, E)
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
	ak = Fn8218(m, aa)
	a = m.M
	if ak == 0 {
		by = 101
		bz = E
		bA = aa
		goto o
	}
	cp = 101
	c6 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[240])))
	ns = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[226])))
	nt = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[241])))
	av = Fn8214(m, ak, aa, ge, ge, ns, nt)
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
	nv = m.Env.PyDict_SetItemString(m, av, nu+96764, E)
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
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[240])))
	aM = Fn8216(m, ak, nx, aa, av)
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
	nJ = m.Env.PyDict_SetItemString(m, o, nI+96764, F)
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
	nz = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[186])))
	nA = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[240])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[225])))
	a7 = Fn8210(m, nD)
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
	p = Fn8217(m, F)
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
	s = Fn8218(m, p)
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
	gz = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[242])))
	nG = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[226])))
	nH = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[243])))
	o = Fn8214(m, s, p, gz, gz, nG, nH)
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
	nK = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[244])))
	nL = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[245])))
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
	nN = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[228])))
	nO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[229])))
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
	nQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[232])))
	nR = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[233])))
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
	nT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[246])))
	nU = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[226])))
	nV = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[186])))
	nW = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[247])))
	al = Fn8215(m, bs+887952, c9, nT, nU, nV, nW)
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
	n0 = m.G16
	n1 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[236])))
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
	n4 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[248])))
	n5 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[249])))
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
	n7 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[232])))
	n8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[206])))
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
	oa = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[250])))
	ob = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[226])))
	oc = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[186])))
	od = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[251])))
	az = Fn8215(m, bu+887968, 2, oa, ob, oc, od)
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
	aN = Fn8219(m, az)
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
	og = m.G16
	oh = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[252])))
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
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[242])))
	aA = Fn8216(m, s, ol, p, o)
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
	Fn8220(m, C, aA)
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
	on = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[186])))
	oo = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[242])))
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
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[225])))
	ba = Fn8210(m, or)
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
	A = Fn8217(m, G)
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
	N = Fn8218(m, A)
	a = m.M
	if N == da {
		j2 = bb
		j3 = A
		j4 = da
		j5 = G
		goto ai
	}
	db = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[253])))
	ou = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[226])))
	ov = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[254])))
	D = Fn8214(m, N, A, hp, hp, ou, ov)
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
	ox = m.Env.PyDict_SetItemString(m, D, ow+96764, G)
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
	oy = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[228])))
	oz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[229])))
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
	oB = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[232])))
	oC = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[233])))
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
	oE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[255])))
	oF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[226])))
	oG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[186])))
	oH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[256])))
	am = Fn8215(m, bw+887984, 0, oE, oF, oG, oH)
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
	oL = m.G16
	oM = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[236])))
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
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[253])))
	aB = Fn8216(m, N, oQ, A, D)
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
	Fn8220(m, ad, aB)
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
	oS = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[186])))
	oT = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[253])))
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
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[240])))
	bc = Fn8210(m, oW)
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
	Q = Fn8218(m, I)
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
	hU = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[257])))
	oX = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[226])))
	oY = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[258])))
	O = Fn8214(m, Q, I, hU, hU, oX, oY)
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
	o0 = m.Env.PyDict_SetItemString(m, O, oZ+96764, H)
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
	o1 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[228])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[229])))
	o3 = m.Env.PyDict_SetItem(m, aw, o1, o2)
	a = m.M
	if o3 < 0 {
		goto D
	}
	h0 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[232])))
	o5 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[233])))
	o6 = m.Env.PyDict_SetItem(m, aw, o4, o5)
	a = m.M
	if o6 < 0 {
		goto D
	}
	bB = m.G1
	h1 = 0
	o7 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[259])))
	o8 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[226])))
	o9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[186])))
	pa = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[260])))
	ao = Fn8215(m, bB+888000, h1, o7, o8, o9, pa)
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
	pe = m.G16
	pf = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[236])))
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
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[257])))
	aC = Fn8216(m, Q, pj, I, O)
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
	Fn8220(m, an, aC)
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
	pl = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[186])))
	pm = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[257])))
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
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[240])))
	bd = Fn8210(m, pp)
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
	K = Fn8217(m, J)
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
	R = Fn8218(m, K)
	a = m.M
	if R == dh {
		j2 = df
		j3 = J
		j4 = K
		j5 = dh
		goto ai
	}
	di = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[261])))
	pq = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[226])))
	pr = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[262])))
	P = Fn8214(m, R, K, ip, ip, pq, pr)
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
	pt = m.Env.PyDict_SetItemString(m, P, ps+96764, J)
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
	pu = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[228])))
	pv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[229])))
	pw = m.Env.PyDict_SetItem(m, ax, pu, pv)
	a = m.M
	if pw < it {
		do = it
		goto F
	}
	iv = 0
	iw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[232])))
	py = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[233])))
	pz = m.Env.PyDict_SetItem(m, ax, px, py)
	a = m.M
	if pz < iv {
		do = iv
		goto F
	}
	dk = 0
	bD = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[263])))
	pB = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[226])))
	pC = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[186])))
	pD = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[264])))
	aq = Fn8215(m, bD+888016, dk, pA, pB, pC, pD)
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
	pH = m.G16
	pI = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[236])))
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
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[261])))
	aD = Fn8216(m, R, pM, K, P)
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
	Fn8220(m, ap, aD)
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
	pO = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[186])))
	pP = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[261])))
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
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[240])))
	be = Fn8210(m, pS)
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
	n = Fn8217(m, L)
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
	q = Fn8218(m, n)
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
	iV = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[265])))
	pT = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[226])))
	pU = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[266])))
	l = Fn8214(m, q, n, iV, iV, pT, pU)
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
	pW = m.Env.PyDict_SetItemString(m, l, pV+96764, L)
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
	pX = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[267])))
	pY = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[268])))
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
	p1 = m.G16
	p2 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[269])))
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
	p5 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[270])))
	p6 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[271])))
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
	p8 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[272])))
	p9 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[273])))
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
	qb = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[274])))
	qc = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[275])))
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
	qe = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[276])))
	qf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[277])))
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
	qh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[278])))
	qi = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[279])))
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
	qk = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[280])))
	ql = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[281])))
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
	qo = m.G16
	qp = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[267])))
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
	qs = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[282])))
	qt = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[208])))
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
	qv = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[283])))
	qw = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[202])))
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
	qy = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[232])))
	qz = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[233])))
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
	qB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[284])))
	qC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[226])))
	qD = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[186])))
	qE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[285])))
	ar = Fn8215(m, bF+888032, dn, qB, qC, qD, qE)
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
	qI = m.G16
	qJ = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[236])))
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
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[265])))
	aE = Fn8216(m, q, qN, n, l)
	a = m.M
	if aE == 0 {
		cu = r
		cv = 0
		goto p
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	Fn8220(m, r, aE)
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
	qP = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[186])))
	qQ = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[265])))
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
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[212])))
	bg = Fn8210(m, qT)
	a = m.M
	if bg == 0 {
		goto bn
	}
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[200])))
	bH = Fn8210(m, qV)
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
	bh = Fn8211(m, bg, b+44, -2147483647)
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
	qW = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[186])))
	qX = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[286])))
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
	qZ = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[186])))
	q0 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[287])))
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
	m.Env.PyErr_SetString(m, rc, ra+17986)
	a = m.M
	goto g
bx:
	kE = 0
	goto by
}
func Fn8725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bR, fZ, b, bS, aw, bT, ba, bU, bb, bV, bc, bW, f0, f1, bd, bX int32
	var be, bY, bf, bZ, ax, f2, f3, f4, f5, f6, b0, b1, bg, bh, f7, bi int32
	var bj, R, S, f8, f9, ga, gb, b2, v, gc, bk, b3, ay, b4, gd, b5 int32
	var b6, ae, ge, gf, b7, b8, b9, ca, cb, cc, c, cd, ce, gg, bl, gh int32
	var af, cf, cg, gi, gj, gk, ch, bm, B, gl, ci, gm, cj, gn, gp, w int32
	var k, ck, cl, gq, gr, az, bn, cm, cn, co, cp, cq, ag, cr, cs, ct int32
	var gs, aA, cu, cv, aB, cw, cx, y, gt, cy, cz, C, gu, cA, cB, gv int32
	var gw, cC, g, cD, gx, cE, cF, D, cG, cH, cI, aC, gy, E, cJ, gz int32
	var aD, aE, cK, cL, cM, cN, ah, T, cO, cP, cQ, aF, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, aG, aH, gA, bo, F, gB, c0, bp, c1, bq, c2 int32
	var gC, G, i, j, c3, gD, br, gE, ai, c4, c5, gF, gG, gH, bs, gI int32
	var gJ, bt, c6, c7, H, gK, c8, gL, c9, gM, gN, q, da, db, dc, gO int32
	var bu, gP, aj, dd, de, gQ, gR, gS, bv, ak, gT, gU, aI, bw, df, dg int32
	var dh, di, al, U, dj, dk, gV, gW, am, dl, dm, dn, do, dp, dq, dr int32
	var ds, dt, du, gX, gY, aJ, aK, dv, dw, dx, dy, V, dz, an, dA, bx int32
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, gZ, dM, g0, dN, g1 int32
	var aL, aM, dO, dP, l, aN, dQ, dR, ao, aO, dS, dT, dU, W, X, Y int32
	var Z, g2, dV, g3, g4, g5, dW, g6, g7, g8, g9, n, dX, dY, dZ, d0 int32
	var ha, hb, hc, hd, he, by, d1, d2, hf, bz, d3, aP, d4, d5, d6, d7 int32
	var ap, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, aQ, ej, ek, el int32
	var em, en, eo, ep, hg, hh, eq, hi, hj, hk, hl, aa, er, es, et, eu int32
	var ev, o, aR, aS, aq, hm, hn, ho, hp, bA, I, hq, bB, hr, hs, ht int32
	var ew, ex, bC, ey, hu, bD, hv, ar, ez, eA, hw, hx, hy, eB, bE, eC int32
	var J, hz, eD, hA, eE, hB, hC, h, eF, eG, eH, eI, hD, bF, hE, as int32
	var eJ, eK, hF, hG, hH, eL, x, hI, eM, hJ, eN, hK, hL, p, bG, eO int32
	var eP, eQ, aT, at, hM, hN, hO, hP, K, hQ, eR, hR, hS, hT, hU, hV int32
	var bH, bI, eS, eT, eU, eV, ab, L, eW, eX, hW, hX, N, eY, hY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, hZ, h0, h1, aU, bJ, e8, e9, fa int32
	var fb, fc, ac, fd, fe, h2, O, ff, h3, aV, fg, fh, bK, fi, fj, fk int32
	var fl, fm, fn, fo, fp, bL, bM, bN, fq, fr, fs, bO, bP, d, e, f int32
	var aW, r, z, s, A, t, u, P, aX, ft, fu, aY, fv, fw, aZ, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, bQ, a0, a1, a2, fI, fJ int32
	var Q, ad, fK, fL, a3, fM, fN, a4, fO, fP, a5, fQ, fR, au, a6, h4 int32
	var h5, h6, a7, fS, fT, a8, fU, fV, a9, fW, fX, fY, av int32
	var h7, h8 int64
	_, _, _, _ = f4, ge, hT, h6
	bR = 0
	fZ = m.G0
	b = fZ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	bS = m.G1
	h7 = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h8
	if l3 == bR {
		goto S
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aw < 0 {
		goto f
	}
	if aw == 0 {
		goto S
	}
	bT = l1 + l2<<2
	switch l2 {
	case 0:
		goto aN
	case 1:
		goto T
	case 2:
		goto U
	case 3:
		goto aO
	default:
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ax + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax + 27635
	f2 = m.G15
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = m.Env.PyErr_Format(m, f3, ax+124861, b+16)
	a = m.M
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a8 == 0 {
		goto k
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fU {
		goto k
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fV
	if fV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a9 == 0 {
		goto l
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fW {
		goto l
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fX
	if fX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
l:
	fY = m.G1
	Fn8573(m, fY+108750, 842, fY+1635)
	a = m.M
	av = 0
h:
	m.G0 = b + 128
	return av
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a7 == 0 {
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fS {
		goto g
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fT
	if fT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a6 + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6 + 27635
	h4 = m.G15
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	h6 = m.Env.PyErr_Format(m, h5, a6+124861, b+48)
	a = m.M
	goto f
aQ:
	au = S + 2
	goto e
aR:
	au = S + 3
	goto e
aS:
	au = l2 + bh
	goto e
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	gc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	b3 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[290])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[291])))
	if b4 < 1 {
		goto V
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if gd != 12 {
		goto V
	}
	b5 = m.G1
	b6 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[291]))) = b6
	ae = *(*int32)(unsafe.Add(a, uint32(b5+1031220+b6<<2)+1808))
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(ae))) = 0
	ge = m.Env.PyObject_Init(m, ae, ay)
	a = m.M
	m.Env.PyObject_GC_Track(m, ae)
	a = m.M
	c = ae
aT:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[292])))
	bl = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[293])))
	gh = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	af = m.Env.X_PyDict_GetItem_KnownHash(m, gg, bl, gh)
	a = m.M
	if af == cd {
		goto aU
	}
	cf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cf {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cf + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	B = af
aW:
	gl = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[294])))
	gm = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(gm)+72))
	if cj == 0 {
		goto aX
	}
	gn = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, B, ci)
	a = m.M
	w = gn
aY:
	k = 844
	if w == 0 {
		bP = k
		goto m
	}
	ck = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ck {
		goto W
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cl
	if cl != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	gq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gr = m.G12
	if gq == gr {
		goto aZ
	}
	cq = 0
	ag = w
	cr = b + 84
	cs = -2147483648
a0:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cq
	gs = Fn8566(m, ag, cr, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gs
	aA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aA == ct {
		goto n
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cu {
		goto n
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cv
	if cv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
n:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto X
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx
	if cx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
X:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if y == 0 {
		d = aB
		e = c
		f = k
		goto a
	}
	gt = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[295])))
	C = m.Env.X_PyType_Lookup(m, cy, cz)
	a = m.M
	if C == 0 {
		goto a1
	}
	gu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(gu)+136))
	if cA != 0 {
		goto a2
	}
	cB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cB {
		g = C
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cB + 1
	g = C
Y:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cD
	gx = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[296])))
	D = m.Env.X_PyType_Lookup(m, cE, cF)
	a = m.M
	if D == cD {
		goto a3
	}
	cG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+136))
	if cH != 0 {
		goto a4
	}
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = cI + 1
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	E = D
	cJ = cG
a6:
	gz = m.G12
	if cJ == gz {
		goto a7
	}
	ah = E
	T = 0
	cO = b + 84
	cP = -2147483648
a8:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	aF = Fn8566(m, ah, cO, cP)
	a = m.M
	if T == cQ {
		goto o
	}
	cR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cR {
		goto o
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cS
	if cS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cT {
		goto Z
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cU
	if cU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
Z:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	if aF == cV {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cW {
		goto aa
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = cX
	if cX != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aa:
	cY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cY {
		goto ab
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cZ
	if cZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ab:
	aG = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	aH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	bo = gA
a9:
	F = *(*int32)(unsafe.Add(a, uint32(bo)))
	if F == 0 {
		goto ba
	}
	gB = m.G5
	if F != gB {
		goto bb
	}
ba:
	c0 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if c0 != 0 {
		bo = c0
		goto a9
	}
	bp = 0
	G = bp
	i = bp
	j = bp
bc:
	c3 = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[292])))
	br = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[293])))
	gE = *(*int32)(unsafe.Add(a, uint32(br)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gD, br, gE)
	a = m.M
	if ai == 0 {
		goto bd
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < c4 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = c4 + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	H = ai
bf:
	gK = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[297])))
	gL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gL)+72))
	if c9 == 0 {
		goto bg
	}
	gM = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, H, c8)
	a = m.M
	q = gM
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	if q != 0 {
		goto bi
	}
	ao = 845
j:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aO == 0 {
		goto q
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < dS {
		goto q
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = dT
	if dT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
q:
	dU = m.G1
	Fn8573(m, dU+108750, ao, dU+1635)
	a = m.M
	Fn8707(m, aH, b+124, b+116, b+120)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = m.Env.PyTuple_FromArray(m, b+80, int32(3))
	a = m.M
	if Z == 0 {
		goto r
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(g2)+64))
	if dV != 0 {
		goto bj
	}
	g3 = m.Env.PyObject_Call(m, g, Z, int32(0))
	a = m.M
	n = g3
ac:
	dX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dX {
		goto ad
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dY
	if dY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	dZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dZ {
		goto ae
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = d0
	if d0 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ae:
	if n == 0 {
		goto r
	}
	ha = m.G18
	if n == ha {
		goto af
	}
	hb = m.G17
	if n == hb {
		goto af
	}
	hc = m.G5
	if n != hc {
		goto bk
	}
af:
	hd = m.G18
	by = base.B2i32(n == hd)
bl:
	d1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d1 {
		goto ag
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = d2
	if d2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ag:
	if by < 0 {
		goto r
	}
	if by != 0 {
		goto bm
	}
	hf = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn8598(m, hf, W, X, Y)
	a = m.M
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bz
r:
	d3 = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	aP = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = G
	if aP == 0 {
		goto s
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d4 {
		goto s
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = d5
	if d5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < d6 {
		goto t
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = d7
	if d7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	ap = 0
	if i == ap {
		d = ap
		e = c
		f = k
		goto a
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d8 {
		d = ap
		e = c
		f = k
		goto a
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d9
	if d9 != 0 {
		d = ap
		e = c
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = ap
	e = c
	f = k
a:
	aW = 0
	r = d
	z = e
	s = aW
	A = aW
	t = aW
	u = aW
	P = f
c:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aX == 0 {
		goto u
	}
	ft = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ft {
		goto u
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fu
	if fu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
u:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aY == 0 {
		goto v
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fv {
		goto v
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fw
	if fw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
v:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aZ == 0 {
		goto w
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fx {
		goto w
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fy
	if fy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
w:
	if t == 0 {
		goto x
	}
	fz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fz {
		goto x
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fA
	if fA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if u == 0 {
		goto y
	}
	fB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fB {
		goto y
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fC
	if fC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	if s == 0 {
		goto z
	}
	fD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fD {
		goto z
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fE
	if fE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	if r == 0 {
		goto A
	}
	fF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fF {
		goto A
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fG
	if fG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	fH = m.G1
	Fn8573(m, fH+108750, P, fH+1635)
	a = m.M
	bQ = 0
	if A == bQ {
		Q = bQ
		ad = z
		goto B
	}
	a0 = bQ
	a1 = z
	a2 = A
bn:
	fI = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fI {
		Q = a0
		ad = a1
		goto B
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fJ
	if fJ != 0 {
		Q = a0
		ad = a1
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	Q = a0
	ad = a1
B:
	fK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fK {
		goto ah
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fL
	if fL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a3 == 0 {
		goto C
	}
	fM = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fM {
		goto C
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fN
	if fN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a4 == 0 {
		goto D
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fO {
		goto D
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fP
	if fP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if a5 == 0 {
		av = Q
		goto h
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fQ {
		av = Q
		goto h
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fR
	if fR != 0 {
		av = Q
		goto h
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	av = Q
	goto h
ai:
	b0 = 3
	b1 = l2 & b0
	if b1 == b0 {
		bj = l2
		goto bo
	}
	bg = b + 104 + l2<<2
	bh = 0
bp:
	f7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if f7 == 0 {
		goto aS
	}
	bi = bh + 1
	if b1^bi != 3 {
		bg = bg + 4
		bh = bi
		goto bp
	}
	bj = l2 + bi
bo:
	if uint32(l2) < 3 {
		goto i
	}
	R = b + 104 + bj<<2
	S = bj
bq:
	f8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if f8 == 0 {
		au = S
		goto e
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if f9 != 0 {
		goto br
	}
	au = S + 1
	goto e
aN:
	f5 = m.G1
	f6 = Fn8678(m, l3, bT, b+80, b+104, l2, aw, f5+109833)
	a = m.M
	if f6 < 0 {
		goto f
	}
	goto ai
S:
	if l2 != 3 {
		goto aP
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l1)))
	bX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < bX {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = bX + 1
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < bY {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = bY + 1
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bZ {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = bZ + 1
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bf
	goto i
T:
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bW = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bW {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = bW + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bc
	f0 = m.G1
	f1 = Fn8678(m, l3, bT, b+80, b+104, l2, aw, f0+109833)
	a = m.M
	if f1 < 0 {
		goto f
	}
	if 2 < uint32(l2) {
		goto i
	}
	goto ai
U:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bV {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = bV + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bb
	goto T
aO:
	ba = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bU {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = bU + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ba
	goto U
br:
	ga = *(*int32)(unsafe.Add(a, uint32(R+8)))
	if ga == 0 {
		goto aQ
	}
	gb = *(*int32)(unsafe.Add(a, uint32(R+12)))
	if gb == 0 {
		goto aR
	}
	b2 = S + 4
	if b2 != 3 {
		R = R + 16
		S = b2
		goto bq
	}
	goto i
V:
	gf = *(*int32)(unsafe.Add(a, uint32(ay)+152))
	b7 = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, ay, 0)
	a = m.M
	if b7 != 0 {
		c = b7
		goto aT
	}
	b8 = 0
	b9 = 842
	ca = m.G5
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < cb {
		d = b8
		e = ca
		f = b9
		goto a
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = cb + 1
	d = b8
	e = cc
	f = b9
	goto a
aU:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto aj
	}
	gi = m.G22
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gk = m.Env.PyErr_GivenExceptionMatches(m, cg, gj)
	a = m.M
	if gk != 0 {
		goto by
	}
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ch
	d = ch
	e = c
	f = 844
	goto a
aj:
	bm = Fn8576(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bm
	if bm != 0 {
		B = bm
		goto aW
	}
	d = 0
	e = c
	f = 844
	goto a
by:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aj
aX:
	gp = m.Env.PyObject_GetAttr(m, B, ci)
	a = m.M
	w = gp
	goto aY
m:
	d = 0
	e = c
	f = bP
	goto a
aZ:
	az = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = az
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cm {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = cm + 1
bz:
	cn = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < cn {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = cn + 1
bA:
	co = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < co {
		goto ak
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cp
	if cp != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	cq = az
	ag = bn
	cr = b + 80
	cs = 1
	goto a0
a2:
	cC = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, C, y, cy)
	a = m.M
	if cC == 0 {
		d = aB
		e = c
		f = k
		goto a
	}
	g = cC
	goto Y
a1:
	gv = m.G4
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	m.Env.PyErr_SetObject(m, gw, cz)
	a = m.M
	d = aB
	e = c
	f = k
	goto a
d:
	o = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	aR = 847
	if o == 0 {
		bP = aR
		goto m
	}
	aS = 0
	aq = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[298])))
	hn = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[299])))
	ho = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[292])))
	hp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[300])))
	bA = Fn8563(m, aq+897168, aS, hm, c, hn, ho, hp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bA
	if bA == aS {
		d = aS
		e = c
		f = aR
		goto a
	}
	I = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	if I == 0 {
		d = aS
		e = c
		f = aR
		goto a
	}
	hq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(hq))) = bA
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bB
	hr = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[301])))
	ht = m.Env.PyDict_SetItem(m, o, hs, I)
	a = m.M
	if ht < bB {
		d = bB
		e = c
		f = aR
		goto a
	}
	ew = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ew {
		goto al
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ex
	if ex != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bC
	ey = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[292])))
	bD = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[302])))
	hv = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	ar = m.Env.X_PyDict_GetItem_KnownHash(m, hu, bD, hv)
	a = m.M
	if ar == bC {
		goto bB
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ez {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ez + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ar
	J = ar
bD:
	hz = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[303])))
	hA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(hA)+72))
	if eE == 0 {
		goto bE
	}
	hB = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, J, eD)
	a = m.M
	h = hB
bF:
	if h != 0 {
		goto bG
	}
	fr = 0
	fs = 848
bH:
	bO = 0
	r = fr
	z = c
	s = bO
	A = o
	t = bO
	u = bO
	P = fs
	goto c
am:
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
	goto d
E:
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < er {
		goto an
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = es
	if es != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	if aa == 0 {
		bP = k
		goto m
	}
	et = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < et {
		goto d
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eu
	if eu != 0 {
		goto d
	}
	ev = aa
	goto am
bI:
	hg = m.G1
	hh = m.Env.Py_EnterRecursiveCall(m, hg+12782)
	a = m.M
	if hh != 0 {
		goto ao
	}
	eq = m.T0[dN].(func(*base.Module, int32, int32, int32) int32)(m, g, dM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eq != 0 {
		aa = eq
		goto E
	}
	hi = m.Env.PyErr_Occurred(m)
	a = m.M
	if hi != 0 {
		goto ao
	}
	hj = m.G1
	hk = m.G20
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	m.Env.PyErr_SetString(m, hl, hj+51519)
	a = m.M
ao:
	aa = 0
	goto E
b:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aN == 0 {
		ao = l
		goto j
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dQ {
		ao = l
		goto j
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dR
	if dR != 0 {
		ao = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	ao = l
	goto j
p:
	bt = 0
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < c6 {
		d = bt
		e = c
		f = k
		goto a
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = c7
	if c7 != 0 {
		d = bt
		e = c
		f = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = bt
	e = c
	f = k
	goto a
a3:
	gI = m.G4
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	m.Env.PyErr_SetObject(m, gJ, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	goto p
a4:
	aC = m.T0[cH].(func(*base.Module, int32, int32, int32) int32)(m, D, y, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	if aC == 0 {
		goto p
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	E = aC
	cJ = gy
	goto a6
a7:
	aD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cK {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cK + 1
bJ:
	cL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < cL {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = cL + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		goto ap
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	ah = aE
	T = aD
	cO = b + 80
	cP = 1
	goto a8
bb:
	c1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c1 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = c1 + 1
bL:
	bq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < c2 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = c2 + 1
bM:
	gC = m.Env.PyException_GetTraceback(m, F)
	a = m.M
	G = F
	i = gC
	j = bq
	goto bc
bd:
	c5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c5 == 0 {
		goto aq
	}
	gF = m.G22
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_GivenExceptionMatches(m, c5, gG)
	a = m.M
	if gH != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	l = 845
	goto b
aq:
	bs = Fn8576(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bs
	if bs != 0 {
		H = bs
		goto bf
	}
	l = 845
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aq
bg:
	gN = m.Env.PyObject_GetAttr(m, H, c8)
	a = m.M
	q = gN
	goto bh
bi:
	da = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < da {
		goto ar
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = db
	if db != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ar:
	dc = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[292])))
	bu = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[304])))
	gP = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	aj = m.Env.X_PyDict_GetItem_KnownHash(m, gO, bu, gP)
	a = m.M
	if aj == 0 {
		goto bO
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dd {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = dd + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	ak = aj
bQ:
	gT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	gU = m.G12
	if gT == gU {
		goto bR
	}
	al = q
	U = 0
	dj = aG
	dk = -2147483646
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	gV = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gW
	am = Fn8566(m, al, dj, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = am
	if U == 0 {
		goto F
	}
	dl = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dl {
		goto F
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dm
	if dm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
F:
	dn = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dn {
		goto as
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = do
	if do != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	dp = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dp {
		goto at
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dq
	if dq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
at:
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dr
	if am == dr {
		goto bT
	}
	ds = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ds {
		goto au
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dt
	if dt != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
au:
	du = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < du {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = du + 1
bU:
	gX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	gY = m.G12
	if gX == gY {
		goto bV
	}
	V = 0
	dz = -2147483647
	an = v
	dA = aG
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gc
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	bx = Fn8566(m, an, dA, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bx
	if V == 0 {
		goto G
	}
	dB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dB {
		goto G
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dC
	if dC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dD {
		goto av
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dE
	if dE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bx != 0 {
		goto bX
	}
	l = 846
	goto b
bO:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto aw
	}
	gQ = m.G22
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = m.Env.PyErr_GivenExceptionMatches(m, de, gR)
	a = m.M
	if gS != 0 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	l = 845
	goto b
aw:
	bv = Fn8576(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	if bv != 0 {
		ak = bv
		goto bQ
	}
	l = 845
	goto b
bY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
bR:
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(q)+12))
	df = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < df {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = df + 1
bZ:
	dg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dg {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dg + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aI
	dh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dh {
		goto ax
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = di
	if di != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ax:
	al = aI
	U = bw
	dj = b + 80
	dk = 3
	goto bS
bT:
	aL = 845
	aM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aM == 0 {
		l = aL
		goto b
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dO {
		l = aL
		goto b
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dP
	if dP != 0 {
		l = aL
		goto b
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	l = aL
	goto b
bV:
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dv {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dv + 1
b1:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dw {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dw + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	dx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dx {
		goto ay
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dy
	if dy != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ay:
	V = aJ
	dz = 2
	an = aK
	dA = b + 80
	goto bW
bX:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bx
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dF
	if j == dF {
		goto H
	}
	dG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dG {
		goto H
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dH
	if dH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if G == 0 {
		goto I
	}
	dI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dI {
		goto I
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dJ
	if dJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
I:
	if i == 0 {
		goto J
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dK {
		goto J
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dL
	if dL != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	gZ = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[306])))
	g0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(g0)+64))
	if dN != 0 {
		goto bI
	}
	g1 = m.Env.PyObject_Call(m, g, dM, int32(0))
	a = m.M
	aa = g1
	goto E
bm:
	if W == 0 {
		goto K
	}
	ea = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ea {
		goto K
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = eb
	if eb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
K:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ec
	if X == ec {
		goto L
	}
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ed {
		goto L
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ee
	if ee != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ef
	if Y == ef {
		goto M
	}
	eg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eg {
		goto M
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eh
	if eh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
M:
	ei = *(*int32)(unsafe.Add(a, uint32(aH)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = G
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ej
	if aQ == ej {
		goto N
	}
	ek = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ek {
		goto N
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = el
	if el != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
N:
	if j == 0 {
		goto O
	}
	em = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < em {
		goto O
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = en
	if en != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	if i == 0 {
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eo {
		goto d
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ep
	if ep == 0 {
		ev = i
		goto am
	}
	goto d
bj:
	g4 = m.G1
	g5 = m.Env.Py_EnterRecursiveCall(m, g4+12782)
	a = m.M
	if g5 != 0 {
		goto az
	}
	dW = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, g, Z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if dW != 0 {
		n = dW
		goto ac
	}
	g6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g6 != 0 {
		goto az
	}
	g7 = m.G1
	g8 = m.G20
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	m.Env.PyErr_SetString(m, g9, g7+51519)
	a = m.M
az:
	n = 0
	goto ac
bk:
	he = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	by = he
	goto bl
bB:
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA == 0 {
		goto aA
	}
	hw = m.G22
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = m.Env.PyErr_GivenExceptionMatches(m, eA, hx)
	a = m.M
	if hy != 0 {
		goto b3
	}
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eB
	eC = eB
b4:
	fr = eC
	fs = 848
	goto bH
aA:
	bE = Fn8576(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	if bE != 0 {
		J = bE
		goto bD
	}
	eC = 0
	goto b4
b3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aA
bE:
	hC = m.Env.PyObject_GetAttr(m, J, eD)
	a = m.M
	h = hC
	goto bF
bG:
	eF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eF {
		goto aB
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eG
	if eG != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aB:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eH
	eI = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[292])))
	bF = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[302])))
	hE = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, hD, bF, hE)
	a = m.M
	if as == eH {
		goto b5
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eJ {
		x = as
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eJ + 1
	x = as
aC:
	hI = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[307])))
	hJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if eN == 0 {
		goto b6
	}
	hK = m.T0[eN].(func(*base.Module, int32, int32) int32)(m, x, eM)
	a = m.M
	p = hK
b7:
	bG = 850
	if p != 0 {
		goto b8
	}
	eO = 0
	r = eO
	z = c
	s = x
	A = o
	t = h
	u = eO
	P = bG
	goto c
P:
	fq = 0
	r = bL
	z = c
	s = fq
	A = o
	t = bM
	u = fq
	P = bN
	goto c
aD:
	bL = 0
	bM = h
	bN = 850
	goto P
b5:
	eK = m.Env.PyErr_Occurred(m)
	a = m.M
	if eK == 0 {
		goto b9
	}
	hF = m.G22
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = m.Env.PyErr_GivenExceptionMatches(m, eK, hG)
	a = m.M
	if hH == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b9:
	eL = Fn8576(m, bF)
	a = m.M
	if eL == 0 {
		goto aD
	}
	x = eL
	goto aC
b6:
	hL = m.Env.PyObject_GetAttr(m, x, eM)
	a = m.M
	p = hL
	goto b7
b8:
	eP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eP {
		goto aE
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = eQ
	if eQ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aE:
	aT = 0
	at = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[298])))
	hN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[299])))
	hO = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[292])))
	hP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[308])))
	K = Fn8563(m, at+897184, aT, hM, aT, hN, hO, hP)
	a = m.M
	if K == 0 {
		r = p
		z = c
		s = 0
		A = o
		t = h
		u = aT
		P = 851
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hQ == 0 {
		eR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = eR + 81380
		hR = m.G41
		hS = *(*int32)(unsafe.Add(a, uint32(hR)))
		hT = m.Env.PyErr_Format(m, hS, eR+9038, b)
		a = m.M
		r = p
		z = c
		s = K
		A = o
		t = h
		u = aT
		P = 851
		goto c
	}
	hU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hV = m.G12
	if hU == hV {
		goto ca
	}
	ab = p
	L = 0
	eW = -2147483648
	eX = aG
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	hW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hW
	hX = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[309])))
	if N == 0 {
		r = ab
		z = c
		s = K
		A = o
		t = h
		u = L
		P = bG
		goto c
	}
	eY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eY {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = eY + 1
cc:
	hY = m.Env.PyObject_Vectorcall(m, ab, eX, eW, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hY
	if L == 0 {
		goto Q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eZ {
		goto Q
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = e0
	if e0 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto aF
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e2
	if e2 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	e3 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e3 {
		goto aG
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e4
	if e4 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aG:
	e5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < e5 {
		goto aH
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = e6
	if e6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aH:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if e7 != 0 {
		goto cd
	}
	bL = 0
	bM = h
	bN = bG
	goto P
ca:
	bH = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(p)+12))
	eS = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eS {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eS + 1
ce:
	eT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eT {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = eT + 1
cf:
	eU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eU {
		goto aI
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eV
	if eV != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aI:
	ab = bH
	L = bI
	eW = 1
	eX = b + 80
	goto cb
cd:
	hZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h0 = m.G12
	if hZ == h0 {
		goto cg
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fc = h1
	ac = h
	fd = -2147483648
	fe = aG
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e7
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fc
	h2 = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[310])))
	if O == 0 {
		fp = ac
		goto ci
	}
	ff = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ff {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ff + 1
cj:
	h3 = m.Env.PyObject_Vectorcall(m, ac, fe, fd, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h3
	aV = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aV == 0 {
		goto R
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fg {
		goto R
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fh
	if fh != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fi = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < fi {
		goto aJ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = fj
	if fj != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fk {
		goto aK
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fl
	if fl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aK:
	fm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fm {
		goto aL
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fn
	if fn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aL:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if fo != 0 {
		goto ck
	}
	fp = 0
ci:
	bL = 0
	bM = fp
	bN = 848
	goto P
cg:
	aU = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aU
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < e8 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = e8 + 1
cl:
	e9 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < e9 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = e9 + 1
cm:
	fa = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fa {
		goto aM
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fb
	if fb != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	fc = aU
	ac = bJ
	fd = 1
	fe = b + 80
	goto ch
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	a0 = fo
	a1 = c
	a2 = o
	goto bn
}
func Fn9043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var mK, b, dY, mL, cF, fA, dZ, fB, d0, fC, d1, fD, d2, fE, mM, mN int32
	var d3, fF, d4, fG, d5, fH, d6, fI, cG, mO, mP, mQ, mR, mS, fJ, fK int32
	var d7, fL, d8, mT, fM, fN, d9, bq, br, mU, mV, mW, mX, fO, fP, t int32
	var p, n, fQ, ea, mY, mZ, fR, m0, bs, m1, m2, bO, fS, bt, fT, fU int32
	var d, fV, fW, fX, eb, m3, m4, fY, m5, bu, fZ, f0, f1, m6, m7, bP int32
	var f2, f3, f4, aq, f5, bv, f6, f7, g, f8, f9, ga, gb, m8, ec, m9 int32
	var c, cH, gc, gd, bQ, na, nb, nc, ge, gf, nd, ed, ne, cI, cJ, gg int32
	var gh, bR, gi, gj, gk, bS, gl, gm, nf, ee, ng, l, cK, gn, gp, nh int32
	var bT, ef, gq, gr, ni, nj, nk, nl, gs, gt, nm, bU, nn, eg, gu, gv int32
	var gw, no, np, eh, bV, gx, gy, ei, ej, gz, gA, aM, cL, cM, nq, I int32
	var nr, bw, gB, gC, ns, aN, nt, nu, ek, nv, gD, nw, nx, ny, nz, nA int32
	var nB, nC, nD, nE, nF, nG, cN, nH, gE, gF, nI, nJ, gG, cO, gH, gI int32
	var nK, bx, gJ, gK, gL, gM, gN, e, f, cP, nL, nM, gO, nN, gP, nO int32
	var gQ, nP, nQ, aO, gR, nR, nS, nT, gS, gT, el, gU, gV, gW, nU, nV int32
	var bW, bX, gX, gY, em, en, gZ, g0, cQ, ay, aP, cR, am, g1, g2, g3 int32
	var g4, cS, nW, nX, nY, nZ, g5, g6, g7, g8, g9, n0, cT, n1, cU, n2 int32
	var n3, s, n4, ha, n5, hb, n6, hc, n7, n8, ad, cV, eo, n9, hd, oa int32
	var ob, oc, od, oe, of, og, oh, oi, oj, ok, cW, cX, ol, om, ep, he int32
	var hf, hg, on, oo, bY, eq, hh, hi, hj, op, oq, an, hk, hl, hm, hn int32
	var or, os, ot, ou, ho, hp, cY, hq, hr, hs, ht, hu, hv, hw, hx, hy int32
	var ai, by, hz, er, ov, ow, hA, hB, cZ, aQ, h, i, hC, ox, oy, bZ int32
	var hD, oz, hE, oA, hF, oB, oC, ar, es, hG, hH, hI, oD, oE, et, eu int32
	var hJ, hK, hL, hM, b0, hN, ev, hO, b1, hP, hQ, hR, oF, oG, c0, hS int32
	var hT, hU, hV, hW, hX, hY, hZ, oH, oI, h0, j, h1, h2, h3, oJ, oK int32
	var h4, h5, oL, oM, h6, h7, oN, oO, oP, oQ, h8, oR, oS, h9, ia, oT int32
	var oU, oV, oW, ib, ic, oX, oY, id, q, ie, ig, ew, ih, ae, oZ, o0 int32
	var ii, o1, ij, o2, o3, aj, o4, o5, o6, o7, ik, il, im, in, io, o8 int32
	var ip, o9, iq, pa, pb, as, ir, pc, pd, is, pe, pf, pg, at, it, iu int32
	var ph, iv, pi, iw, pj, pk, r, ix, iy, pl, pm, pn, po, iz, iA, iB int32
	var pp, pq, pr, ps, iC, iD, iE, ex, pt, pu, pv, pw, b2, c1, iF, iG int32
	var iH, au, px, py, pz, pA, iI, iJ, iK, iL, iM, iN, iO, iP, J, o int32
	var pB, pC, pD, pE, pF, pG, iQ, pH, pI, iR, c2, iS, iT, iU, iV, k int32
	var b3, pJ, iW, pK, pL, iX, c3, iY, iZ, i0, pM, ey, pN, pO, az, pP int32
	var i1, pQ, i2, pR, pS, av, i3, i4, pT, pU, ez, eA, i5, i6, i7, i8 int32
	var i9, b4, eB, ja, aA, jb, jc, pV, jd, pW, je, pX, pY, aR, jf, jg int32
	var jh, c4, ji, jj, aB, c5, pZ, p0, Q, c6, p1, p2, ao, p3, p4, c7 int32
	var p5, p6, eC, p7, eD, eE, jk, jl, jm, eF, p8, p9, qa, aC, qb, qc int32
	var jn, qd, qe, jo, jp, jq, jr, js, jt, qf, qg, eG, eH, ju, jv, jw int32
	var jx, eI, jy, b5, jz, qh, ak, eJ, jA, jB, jC, jD, jE, jF, jG, jH int32
	var qi, qj, eK, b6, jI, jJ, eL, eM, eN, jK, jL, c8, b7, c9, qk, da int32
	var eO, jM, jN, jO, jP, jQ, db, jR, ql, qm, af, qn, qo, aw, dc, jS int32
	var qp, qq, eP, dd, qr, aD, qs, jT, qt, qu, b8, jU, jV, jW, jX, qv int32
	var qw, eQ, eR, jY, jZ, j0, j1, j2, j3, b9, qx, R, qy, j4, j5, j6 int32
	var j7, j8, j9, ka, qz, qA, ca, cb, kb, kc, eS, eT, kd, ke, de, df int32
	var aS, cc, dg, kf, kg, kh, ki, kj, kk, qB, kl, qC, qD, qE, qF, qG int32
	var qH, qI, qJ, qK, qL, qM, ah, km, kn, qN, qO, qP, ko, kp, kq, kr int32
	var ks, qQ, qR, qS, cd, eU, kt, ku, kv, kw, dh, kx, ky, kz, ax, kA int32
	var eV, eW, al, di, qT, qU, qV, kB, qW, qX, qY, qZ, kC, kD, kE, aT int32
	var aU, kF, kG, kH, kI, kJ, eX, eY, kK, kL, kM, kN, eZ, ce, cf, cg int32
	var ch, ci, cj, ck, cl, cm, cn, co, cp, kO, kP, kQ, kR, kS, kT, kU int32
	var kV, kW, kX, kY, kZ, k0, k1, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, k2, k3, e0, k4, e1, q0, k5, q1, k6, q2 int32
	var q3, S, e2, q4, e3, q5, k7, k8, q6, q7, q8, q9, ra, rb, rc, rd int32
	var re, rf, rg, dj, rh, e4, ri, e5, dk, k9, ap, e6, la, rj, rk, lb int32
	var lc, rl, rm, rn, ld, le, lf, lg, cq, e7, e8, lh, li, lj, lk, ro int32
	var rp, cr, ll, lm, rq, e9, fa, ln, rr, lo, lp, lq, u, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, lr, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC, lD int32
	var lE, lF, lG, lH, lI, lJ, lK, fk, fl, fm, ba, bb, bc, bd, be, bf int32
	var lL, aE, aF, aG, aH, aI, aJ, aK, aL, fn, lM, lN, lO, lP, bz, fo int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, v, w, x, y, z, A int32
	var B, C, D, E, F, G, H, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, lQ, T, U, V, W, X, Y, K, ag, Z, aa int32
	var ab, ac, L, N, O, P, dO, lR, lS, lT, lU, lV, lW, lX, lY, lZ int32
	var l4, l5, l6, l7, fz, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC int32
	var l8, l9, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, ma, mb, mc, md int32
	var me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, dP, ms int32
	var mt, dQ, mu, mv, dR, mw, mx, dS, my, mz, cD, dT, rs, rt, ru, dU int32
	var mA, mB, dV, mC, mD, dW, mE, mF, dX, mG, mH, mI, cE int32
	var mJ, rv, rw int64
	_, _ = mQ, ru
	mK = m.G0
	b = mK - 128
	m.G0 = b
	mJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mJ
	dY = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mL
	rv = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = rw
	if l3 == 0 {
		goto aj
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cF < 0 {
		goto m
	}
	if cF == 0 {
		goto aj
	}
	fA = l1 + l2<<2
	switch l2 {
	case 0:
		goto bN
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto bO
	default:
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cG + 77518
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG + 27635
	mO = m.G15
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_Format(m, mP, cG+124861, b)
	a = m.M
n:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dV == 0 {
		goto w
	}
	mC = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < mC {
		goto w
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = mD
	if mD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
w:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dW == 0 {
		goto x
	}
	mE = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < mE {
		goto x
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = mF
	if mF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
x:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dX == 0 {
		goto y
	}
	mG = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < mG {
		goto y
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = mH
	if mH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
y:
	mI = m.G1
	Fn8765(m, mI+77478, 1775, mI+3787)
	a = m.M
	cE = 0
o:
	m.G0 = b + 128
	return cE
m:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dU == 0 {
		goto n
	}
	mA = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < mA {
		goto n
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = mB
	if mB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	goto n
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	dT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT + 77518
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT + 27635
	rs = m.G15
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_Format(m, rt, dT+124861, b+32)
	a = m.M
	goto m
bQ:
	cD = br + 2
	goto i
bR:
	cD = br + 3
	goto i
p:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	p = *(*int32)(unsafe.Add(a, uint32(b)+104))
	n = *(*int32)(unsafe.Add(a, uint32(b)+100))
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fQ
	ea = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[315])))
	fR = 1
	m0 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[316])))
	bs = Fn8750(m, mZ, b+64, fR, m0, fR)
	a = m.M
	if bs != 0 {
		goto bS
	}
	fZ = fQ
	f0 = 0
	f1 = 1787
bT:
	lM = fZ
	lN = f0
	lO = 0
	lP = f1
bU:
	bz = 0
	fo = lM
	fp = bz
	fq = lN
	fr = lO
	fs = bz
	ft = lP
	fu = bz
	fv = bz
	fw = bz
	fx = bz
an:
	fy = 0
	v = fo
	w = fp
	x = fq
	y = fy
	z = fr
	A = fs
	B = ft
	C = fu
	D = fv
	E = fw
	F = fx
	G = fy
	H = fy
a:
	bA = v
	bB = w
	bC = x
	bD = y
	bE = z
	bF = A
	bG = B
	bH = C
	bI = D
	bJ = E
	bK = F
	bL = 0
	bM = G
	bN = H
j:
	lQ = 0
	T = bA
	U = bB
	V = bC
	W = bD
	X = bE
	Y = bF
	K = lQ
	ag = bG
	Z = bH
	aa = bI
	ab = bJ
	ac = bK
	L = bL
	N = bM
	O = bN
	P = lQ
b:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dO == 0 {
		goto z
	}
	lR = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < lR {
		goto z
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = lS
	if lS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
z:
	if N == 0 {
		goto A
	}
	lT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lT {
		goto A
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lU
	if lU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
A:
	if O == 0 {
		goto B
	}
	lV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < lV {
		goto B
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = lW
	if lW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
B:
	if L == 0 {
		goto C
	}
	lX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lX {
		goto C
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lY
	if lY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	if K == 0 {
		goto D
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lZ {
		goto D
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = l4
	if l4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if P == 0 {
		goto E
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < l5 {
		goto E
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = l6
	if l6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	l7 = m.G1
	Fn8765(m, l7+77478, ag, l7+3787)
	a = m.M
	fz = 0
	if T == fz {
		bg = U
		bh = V
		bi = fz
		bj = W
		bk = X
		bl = Y
		bm = Z
		bn = aa
		bo = ab
		bp = ac
		goto F
	}
	cs = T
	ct = U
	cu = V
	cv = fz
	cw = W
	cx = X
	cy = Y
	cz = Z
	cA = aa
	cB = ab
	cC = ac
ao:
	l8 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < l8 {
		bg = ct
		bh = cu
		bi = cv
		bj = cw
		bk = cx
		bl = cy
		bm = cz
		bn = cA
		bo = cB
		bp = cC
		goto F
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = l9
	if l9 != 0 {
		bg = ct
		bh = cu
		bi = cv
		bj = cw
		bk = cx
		bl = cy
		bm = cz
		bn = cA
		bo = cB
		bp = cC
		goto F
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
	bg = ct
	bh = cu
	bi = cv
	bj = cw
	bk = cx
	bl = cy
	bm = cz
	bn = cA
	bo = cB
	bp = cC
F:
	if bh == 0 {
		goto G
	}
	ma = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ma {
		goto G
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mb
	if mb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
G:
	if bk == 0 {
		goto H
	}
	mc = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mc {
		goto H
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = md
	if md != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
H:
	if bm == 0 {
		goto I
	}
	me = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < me {
		goto I
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = mf
	if mf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
I:
	if bn == 0 {
		goto J
	}
	mg = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < mg {
		goto J
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = mh
	if mh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
J:
	if bo == 0 {
		goto K
	}
	mi = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < mi {
		goto K
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = mj
	if mj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
K:
	if bl == 0 {
		goto L
	}
	mk = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mk {
		goto L
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ml
	if ml != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
L:
	if bp == 0 {
		goto M
	}
	mm = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < mm {
		goto M
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = mn
	if mn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
M:
	if bg == 0 {
		goto N
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mo {
		goto N
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mp
	if mp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
N:
	if bj == 0 {
		goto O
	}
	mq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mq {
		goto O
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = mr
	if mr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
O:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if dP == 0 {
		goto P
	}
	ms = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < ms {
		goto P
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = mt
	if mt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
P:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if dQ == 0 {
		goto Q
	}
	mu = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < mu {
		goto Q
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = mv
	if mv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if dR == 0 {
		goto R
	}
	mw = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < mw {
		goto R
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = mx
	if mx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
R:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if dS == 0 {
		cE = bi
		goto o
	}
	my = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < my {
		cE = bi
		goto o
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mz
	if mz != 0 {
		cE = bi
		goto o
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
	cE = bi
	goto o
ap:
	fJ = 0
	fK = (fJ - l2) & 3
	if fK == fJ {
		d9 = l2
		goto bV
	}
	d7 = b + 96 + l2<<2
	fL = fK
	d8 = l2
bW:
	mT = *(*int32)(unsafe.Add(a, uint32(d7)))
	if mT == 0 {
		cD = d8
		goto i
	}
	fM = d8 + 1
	fN = fL + -1
	if fN != 0 {
		d7 = d7 + 4
		fL = fN
		d8 = fM
		goto bW
	}
	d9 = fM
bV:
	if uint32(l2+-1) < 3 {
		goto p
	}
	bq = b + 96 + d9<<2
	br = d9
bX:
	mU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if mU == 0 {
		cD = br
		goto i
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bq+4)))
	if mV != 0 {
		goto bY
	}
	cD = br + 1
	goto i
bN:
	mR = m.G1
	mS = Fn8903(m, l3, fA, b+64, b+96, l2, cF, mR+77518)
	a = m.M
	if mS < 0 {
		goto m
	}
	goto ap
aj:
	if l2 != 4 {
		goto bP
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fF = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < fF {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = fF + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < fG {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = fG + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < fH {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = fH + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < fI {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = fI + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d6
	goto p
ak:
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fE = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < fE {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = fE + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d2
	mM = m.G1
	mN = Fn8903(m, l3, fA, b+64, b+96, l2, cF, mM+77518)
	a = m.M
	if mN < 0 {
		goto m
	}
	if 3 < uint32(l2) {
		goto p
	}
	goto ap
al:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < fD {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = fD + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d1
	goto ak
am:
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < fC {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = fC + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d0
	goto al
bO:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fB {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fB + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dZ
	goto am
bY:
	mW = *(*int32)(unsafe.Add(a, uint32(bq+8)))
	if mW == 0 {
		goto bQ
	}
	mX = *(*int32)(unsafe.Add(a, uint32(bq+12)))
	if mX == 0 {
		goto bR
	}
	fO = 4
	fP = br + fO
	if fP != fO {
		bq = bq + 16
		br = fP
		goto bX
	}
	goto p
c:
	fn = 0
	v = d
	w = aE
	x = g
	y = aF
	z = aG
	A = aH
	B = aI
	C = aJ
	D = aK
	E = aL
	F = fn
	G = fn
	H = fn
	goto a
e:
	lL = 0
	aE = ba
	aF = bb
	aG = bc
	aH = lL
	aI = bd
	aJ = be
	aK = bf
	aL = lL
	goto c
S:
	ba = fl
	bb = l
	bc = I
	bd = e2
	be = fm
	bf = 0
	goto e
aq:
	fk = 0
	bA = d
	bB = lC
	bC = g
	bD = lD
	bE = lE
	bF = lF
	bG = lG
	bH = lH
	bI = lI
	bJ = lJ
	bK = fk
	bL = lK
	bM = fk
	bN = fk
	goto j
ar:
	v = d
	w = ls
	x = g
	y = lt
	z = lu
	A = lv
	B = lw
	C = lx
	D = ly
	E = lz
	F = lA
	G = 0
	H = lB
	goto a
T:
	ls = fb
	lt = fc
	lu = fd
	lv = fe
	lw = ff
	lx = fg
	ly = fh
	lz = fi
	lA = 0
	lB = fj
	goto ar
q:
	lr = 0
	T = dA
	U = dB
	V = dC
	W = dD
	X = dE
	Y = dF
	K = lr
	ag = dG
	Z = dH
	aa = dI
	ab = dJ
	ac = dK
	L = dL
	N = dM
	O = lr
	P = dN
	goto b
r:
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	dA = dl
	dB = dm
	dC = dn
	dD = dp
	dE = dq
	dF = dr
	dG = ds
	dH = dt
	dI = du
	dJ = dv
	dK = dw
	dL = dx
	dM = dy
	dN = dz
	goto q
as:
	q0 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[317])))
	q1 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	k6 = *(*int32)(unsafe.Add(a, uint32(q1)+72))
	if k6 == 0 {
		goto b7
	}
	q2 = m.T0[k6].(func(*base.Module, int32, int32) int32)(m, I, k5)
	a = m.M
	S = q2
b8:
	e2 = 1795
	q4 = m.G5
	if S == 0 {
		fl = q4
		fm = bw
		goto S
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	q5 = m.G27
	if e3 != q5 {
		goto b9
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if k7 <= 1073741823 {
		goto ca
	}
	ap = S
U:
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	la = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rk
	lb = *(*int32)(unsafe.Add(a, uint32(e6)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	lc = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	rl = *(*int32)(unsafe.Add(a, uint32(e6)+8))
	rm = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	rn = m.G5
	ld = 25
	le = 31
	lf = 2
	lg = 7
	cq = Fn8938(m, b+64, 4, rl+rm+44, lc<<(uint(ld)%32)>>(uint(le)%32)+int32(uint32(lc)>>(uint(lf)%32))&lg|(lb<<(uint(ld)%32)>>(uint(le)%32)+int32(uint32(lb)>>(uint(lf)%32))&lg))
	a = m.M
	if cq != 0 {
		goto cb
	}
	e7 = 0
	lC = rn
	lD = l
	lE = I
	lF = e7
	lG = e2
	lH = bw
	lI = e7
	lJ = e7
	lK = ap
	goto aq
at:
	e1 = 0
	aE = c
	aF = e
	aG = f
	aH = e1
	aI = k4
	aJ = e1
	aK = e1
	aL = cP
	goto c
k:
	k2 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < k2 {
		dA = aV
		dB = aW
		dC = aX
		dD = aZ
		dE = a0
		dF = a1
		dG = a2
		dH = a3
		dI = a4
		dJ = a5
		dK = a6
		dL = a7
		dM = a8
		dN = a9
		goto q
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = k3
	e0 = 0
	if k3 == e0 {
		dl = aV
		dm = aW
		dn = aX
		do = aY
		dp = aZ
		dq = a0
		dr = a1
		ds = a2
		dt = a3
		du = a4
		dv = a5
		dw = a6
		dx = a7
		dy = a8
		dz = a9
		goto r
	}
	T = aV
	U = aW
	V = aX
	W = aZ
	X = a0
	Y = a1
	K = e0
	ag = a2
	Z = a3
	aa = a4
	ab = a5
	ac = a6
	L = a7
	N = a8
	O = e0
	P = a9
	goto b
au:
	k1 = 0
	aV = kO
	aW = kP
	aX = kQ
	aY = kR
	aZ = kS
	a0 = kT
	a1 = kU
	a2 = kV
	a3 = kW
	a4 = kX
	a5 = kY
	a6 = kZ
	a7 = k1
	a8 = k0
	a9 = k1
	goto k
l:
	kO = ce
	kP = cf
	kQ = cg
	kR = ch
	kS = ci
	kT = cj
	kU = ck
	kV = cl
	kW = cm
	kX = cn
	kY = co
	kZ = cp
	k0 = 0
	goto au
cc:
	f5 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f5 {
		g = bP
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = f5 + 1
	bv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	f6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f6 {
		g = bv
		goto V
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f7
	if f7 != 0 {
		g = bv
		goto V
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	g = bv
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	f8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f8 {
		goto av
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f9
	if f9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	ga = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ga {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ga + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	gb = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m8
	ec = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[321])))
	c = m.Env.PyObject_VectorcallMethod(m, m9, b+64, int32(-2147483646), ec)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cH == ec {
		goto W
	}
	gc = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < gc {
		goto W
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = gd
	if gd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if c != 0 {
		goto ce
	}
	lM = d
	lN = g
	lO = ec
	lP = 1790
	goto bU
aw:
	aq = 0
	ce = f2
	cf = aq
	cg = aq
	ch = f3
	ci = aq
	cj = aq
	ck = aq
	cl = f4
	cm = aq
	cn = aq
	co = aq
	cp = aq
	goto l
cf:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[322])))
	bP = Fn8751(m, bu, m7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bP
	if bP != 0 {
		goto cc
	}
	f2 = d
	f3 = bu
	f4 = 1788
	goto aw
bS:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[314])))
	bO = Fn8751(m, bs, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bO
	if bO == 0 {
		f2 = 0
		f3 = bs
		f4 = 1787
		goto aw
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fS {
		d = bO
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = fS + 1
	bt = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fT = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fT {
		d = bt
		goto X
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fU
	if fU != 0 {
		d = bt
		goto X
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	d = bt
X:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < fW {
		goto ax
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fX
	if fX != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ax:
	eb = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[323])))
	fY = 1
	m5 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[324])))
	bu = Fn8750(m, m4, b+64, fY, m5, fY)
	a = m.M
	if bu != 0 {
		goto cf
	}
	fZ = d
	f0 = fV
	f1 = 1788
	goto bT
ce:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bQ < 1073741824 {
		goto cg
	}
	na = m.G5
	if c != na {
		goto Y
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = t
	gl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gl {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gl + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	gm = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nf
	ee = 0
	ng = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[321])))
	l = m.Env.PyObject_VectorcallMethod(m, ng, b+64, int32(-2147483646), ee)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cK == ee {
		goto Z
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gn {
		goto Z
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = gp
	if gp != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	nh = m.G5
	if l != 0 {
		goto ci
	}
	bT = 0
	fo = d
	fp = nh
	fq = g
	fr = ee
	fs = bT
	ft = 1792
	fu = bT
	fv = bT
	fw = bT
	fx = bT
	goto an
f:
	cP = 0
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[320])))
	gO = m.Env.PySequence_Contains(m, n, nM)
	a = m.M
	if cP <= gO {
		goto cj
	}
	k4 = 1797
	goto at
az:
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
	e = gM
	f = gN
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	ge = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ge {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ge + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	gf = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nd
	ed = 0
	ne = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[326])))
	cI = m.Env.PyObject_VectorcallMethod(m, ne, b+64, int32(-2147483645), ed)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if cJ == ed {
		goto aa
	}
	gg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gg {
		goto aa
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gh
	if gh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if cI != 0 {
		goto cl
	}
	bR = 0
	fo = d
	fp = c
	fq = g
	fr = ed
	fs = bR
	ft = 1791
	fu = bR
	fv = bR
	fw = bR
	fx = bR
	goto an
cg:
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
	if bQ == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	nb = m.G5
	if c == nb {
		goto ay
	}
	goto Y
aA:
	nc = m.G5
	if c == nc {
		goto ay
	}
	goto Y
cl:
	gi = *(*int32)(unsafe.Add(a, uint32(cI)))
	if !(gi <= 1073741823) {
		gj = 0
		e = gj
		f = gj
		goto f
	}
	gk = gi + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = gk
	bS = 0
	if gk == bS {
		gL = cI
		gM = bS
		gN = bS
		goto az
	}
	e = bS
	f = bS
	goto f
ci:
	ef = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ef {
		gr = ef
		goto cm
	}
	gq = ef + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = gq
	gr = gq
cm:
	ni = m.G18
	if l == ni {
		goto aB
	}
	nj = m.G17
	if l == nj {
		goto aB
	}
	nk = m.G5
	if l != nk {
		goto cn
	}
aB:
	nl = m.G18
	eg = gr
	gu = base.B2i32(l != nl)
co:
	if 1073741823 < eg {
		goto aC
	}
	gv = eg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gv
	if gv != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aC:
	if gu == 0 {
		goto cp
	}
	e = l
	f = 0
	goto f
cn:
	gs = 0
	gt = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	nm = m.G5
	if !(gs <= gt) {
		bU = 0
		ce = d
		cf = nm
		cg = g
		ch = l
		ci = l
		cj = gs
		ck = bU
		cl = 1792
		cm = bU
		cn = bU
		co = bU
		cp = bU
		goto l
	}
	nn = *(*int32)(unsafe.Add(a, uint32(l)))
	eg = nn
	gu = base.B2i32(gt == 0)
	goto co
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gw {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gw + 1
cq:
	no = *(*int32)(unsafe.Add(a, uint32(l)+4))
	np = m.G12
	if no == np {
		goto cr
	}
	aM = l
	cL = b + 68
	cM = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	nq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nq
	I = Fn8758(m, aM, cL, cM)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8733(m, nr)
	a = m.M
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bw
	gB = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gB {
		goto aD
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gC
	if gC != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aD:
	ns = m.G5
	if I != 0 {
		goto cs
	}
	aN = 0
	v = d
	w = ns
	x = g
	y = l
	z = aN
	A = aN
	B = 1793
	C = bw
	D = aN
	E = aN
	F = aN
	G = aN
	H = aN
	goto a
cr:
	eh = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eh
	bV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < gx {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = gx + 1
ct:
	gy = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gy {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = gy + 1
cu:
	ei = 2
	ej = b + 64
	gz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gz {
		aM = bV
		cL = ej
		cM = ei
		goto ab
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gA
	if gA != 0 {
		aM = bV
		cL = ej
		cM = ei
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	aM = bV
	cL = ej
	cM = ei
	goto ab
cs:
	nt = *(*int32)(unsafe.Add(a, uint32(I)+4))
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(nt)+87)))
	if nu&16 != 0 {
		goto cv
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nv = m.G27
	if ek != nv {
		goto cw
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gD {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gD + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	goto as
cv:
	gE = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gE {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gE + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	gF = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	gG = 0
	cO = m.Env.PyObject_VectorcallMethod(m, nJ, b+64, int32(-2147483645), gG)
	a = m.M
	gH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gH {
		goto aE
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gI
	if gI != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aE:
	nK = m.G5
	if cO != 0 {
		goto cz
	}
	bx = 0
	v = d
	w = nK
	x = g
	y = l
	z = I
	A = bx
	B = 1796
	C = gG
	D = bx
	E = bx
	F = bx
	G = bx
	H = bx
	goto a
cw:
	nw = m.G26
	if ek != nw {
		goto cA
	}
	nx = m.G26
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+44))
	nz = m.T0[ny].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	cN = nz
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cN
	nH = m.G5
	if cN != 0 {
		goto as
	}
	ba = nH
	bb = l
	bc = I
	bd = 1795
	be = bw
	bf = 0
	goto e
cA:
	nA = m.G10
	if ek == nA {
		nB = m.G10
		nC = *(*int32)(unsafe.Add(a, uint32(nB)+44))
		nD = m.T0[nC].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		cN = nD
		goto aF
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[327])))
	nG = m.Env.PyObject_Format(m, l, nF)
	a = m.M
	cN = nG
	goto aF
cz:
	gJ = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gJ {
		e = l
		f = I
		goto f
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = gK
	if gK != 0 {
		e = l
		f = I
		goto f
	}
	gL = cO
	gM = l
	gN = I
	goto az
cj:
	if gO != 0 {
		goto s
	}
	nN = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[328])))
	nO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(nO)+72))
	if gQ == 0 {
		goto cB
	}
	nP = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, p, gP)
	a = m.M
	aO = nP
cC:
	if aO != 0 {
		goto cD
	}
	k4 = 1798
	goto at
aG:
	eZ = 0
	ce = d
	cf = c
	cg = g
	ch = kK
	ci = e
	cj = f
	ck = eZ
	cl = kL
	cm = kM
	cn = kN
	co = eZ
	cp = eZ
	goto l
s:
	if p != g {
		goto cE
	}
	el = 0
	gU = m.G5
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	if gV < 1073741824 {
		hv = gV
		hw = el
		goto aH
	}
	aQ = el
	h = gU
	i = el
g:
	if aQ == 0 {
		goto t
	}
	hC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hC {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = hC + 1
cF:
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[329])))
	bZ = Fn8752(m, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bZ
	hD = 1815
	if bZ == 0 {
		eX = cP
		goto aI
	}
	oz = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[330])))
	oA = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if hF == 0 {
		goto cG
	}
	oB = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, bZ, hE)
	a = m.M
	ar = oB
cH:
	if ar == 0 {
		eX = cP
		goto aI
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hG = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < hG {
		goto aJ
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = hH
	if hH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
aJ:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hI
	oD = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	oE = m.G12
	if oD == oE {
		goto cI
	}
	b0 = ar
	hN = b + 68
	ev = hI
	hO = -2147483647
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ev
	b1 = Fn8758(m, b0, hN, hO)
	a = m.M
	Fn8733(m, ev)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < hP {
		goto aK
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = hQ
	if hQ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aK:
	if b1 != 0 {
		goto cK
	}
	eX = 0
aI:
	eY = 0
	v = d
	w = c
	x = g
	y = e
	z = f
	A = eY
	B = hD
	C = h
	D = i
	E = eX
	F = eY
	G = n
	H = eY
	goto a
cB:
	nQ = m.Env.PyObject_GetAttr(m, p, gP)
	a = m.M
	aO = nQ
	goto cC
cD:
	gR = 0
	nR = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[320])))
	nT = m.Env.PyObject_SetItem(m, n, nS, aO)
	a = m.M
	if !(gR <= nT) {
		kK = aO
		kL = 1798
		kM = gR
		kN = 0
		goto aG
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gS {
		goto s
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gT
	if gT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	goto s
aL:
	aE = c
	aF = e
	aG = f
	aH = kG
	aI = kH
	aJ = kI
	aK = kJ
	aL = 0
	goto c
aM:
	cZ = 0
	v = d
	w = c
	x = g
	y = e
	z = f
	A = cZ
	B = cV
	C = cS
	D = s
	E = cZ
	F = cZ
	G = cZ
	H = s
	goto a
aN:
	hz = m.G18
	er = base.B2i32(ai == hz)
	if ai == hz {
		aQ = er
		h = ai
		i = by
		goto g
	}
	ov = m.G17
	if ai == ov {
		aQ = er
		h = ai
		i = by
		goto g
	}
	ow = m.G5
	if ai == ow {
		aQ = er
		h = ai
		i = by
		goto g
	}
	hA = 0
	hB = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	if hA <= hB {
		aQ = hB
		h = ai
		i = by
		goto g
	}
	kG = hA
	kH = 1814
	kI = ai
	kJ = by
	goto aL
cL:
	hy = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hy {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hy + 1
cM:
	ai = s
	by = s
	goto aN
aH:
	hx = m.G5
	*(*int32)(unsafe.Add(a, uint32(hx))) = hv + 1
	aQ = 0
	h = hx
	i = hw
	goto g
cE:
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gW {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gW + 1
cN:
	nU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nV = m.G12
	if nU == nV {
		goto cO
	}
	cQ = b + 68
	ay = 0
	aP = d
	cR = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	am = Fn8758(m, aP, cQ, cR)
	a = m.M
	if ay == 0 {
		goto ad
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g1 {
		goto ad
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g2
	if g2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	g3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < g3 {
		goto aO
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = g4
	if g4 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aO:
	cS = 0
	if am != 0 {
		goto cP
	}
	ba = c
	bb = e
	bc = f
	bd = 1803
	be = cS
	bf = 0
	goto e
cO:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gX {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gX + 1
cQ:
	gY = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gY {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gY + 1
cR:
	em = 2
	en = b + 64
	gZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gZ {
		cQ = en
		ay = bX
		aP = bW
		cR = em
		goto ac
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g0
	if g0 != 0 {
		cQ = en
		ay = bX
		aP = bW
		cR = em
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cQ = en
	ay = bX
	aP = bW
	cR = em
	goto ac
cP:
	nW = m.G18
	if am == nW {
		goto aP
	}
	nX = m.G17
	if am == nX {
		goto aP
	}
	nY = m.G5
	if am != nY {
		goto cS
	}
aP:
	nZ = m.G18
	g7 = base.B2i32(am == nZ)
cT:
	g8 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g8 {
		goto aQ
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g9
	if g9 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	n0 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[331])))
	n1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(n1)+72))
	if g7 == 0 {
		goto cU
	}
	if cU == 0 {
		goto cV
	}
	n2 = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, p, cT)
	a = m.M
	s = n2
cW:
	if s != 0 {
		goto cX
	}
	ba = c
	bb = e
	bc = f
	bd = 1809
	be = cS
	bf = 0
	goto e
cS:
	g5 = 0
	g6 = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if g5 <= g6 {
		g7 = g6
		goto cT
	}
	kK = am
	kL = 1803
	kM = 0
	kN = g5
	goto aG
aR:
	ht = m.G5
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741824 <= hu {
		aQ = 0
		h = ht
		i = s
		goto g
	}
	hv = hu
	hw = s
	goto aH
aS:
	hf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hf {
		goto aT
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hg
	if hg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aT:
	on = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[332])))
	bY = Fn8935(m, b+124, oo)
	a = m.M
	if bY == 0 {
		goto aM
	}
	eq = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hh = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < hh {
		goto aU
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = hi
	if hi != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aU:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hj
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bY
	op = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	an = m.Env.PyObject_VectorcallMethod(m, oq, b+64, int32(-2147483646), hj)
	a = m.M
	hk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hk {
		goto aV
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hl
	if hl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aV:
	hm = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hm {
		goto aW
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = hn
	if hn != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aW:
	if an != 0 {
		goto cY
	}
	ba = c
	bb = e
	bc = f
	bd = cV
	be = 0
	bf = s
	goto e
cU:
	if cU == 0 {
		goto cZ
	}
	ol = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, p, cT)
	a = m.M
	ep = ol
c0:
	he = 0
	if ep == he {
		goto c1
	}
	ai = ep
	by = 0
	goto aN
cV:
	n3 = m.Env.PyObject_GetAttr(m, p, cT)
	a = m.M
	s = n3
	goto cW
cX:
	n4 = m.G5
	if s == n4 {
		goto aR
	}
	ha = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ha {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ha + 1
c2:
	n5 = m.G1
	hb = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[328])))
	n6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if hc == 0 {
		goto c3
	}
	n7 = m.T0[hc].(func(*base.Module, int32, int32) int32)(m, p, hb)
	a = m.M
	ad = n7
c4:
	cV = 1810
	if ad == 0 {
		goto aM
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	n9 = m.G27
	if eo != n9 {
		goto c5
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hd {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = hd + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	goto aS
c3:
	n8 = m.Env.PyObject_GetAttr(m, p, hb)
	a = m.M
	ad = n8
	goto c4
c5:
	oa = m.G26
	if eo != oa {
		goto c7
	}
	ob = m.G26
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+44))
	od = m.T0[oc].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	cW = od
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cW
	if cW != 0 {
		goto aS
	}
	cX = 0
	bA = d
	bB = c
	bC = g
	bD = e
	bE = f
	bF = cX
	bG = cV
	bH = cS
	bI = s
	bJ = cX
	bK = cX
	bL = ad
	bM = cX
	bN = s
	goto j
c7:
	oe = m.G10
	if eo == oe {
		of = m.G10
		og = *(*int32)(unsafe.Add(a, uint32(of)+44))
		oh = m.T0[og].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		cW = oh
		goto aX
	}
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[327])))
	ok = m.Env.PyObject_Format(m, ad, oj)
	a = m.M
	cW = ok
	goto aX
cZ:
	om = m.Env.PyObject_GetAttr(m, p, cT)
	a = m.M
	ep = om
	goto c0
c1:
	ba = c
	bb = e
	bc = f
	bd = 1812
	be = he
	bf = 0
	goto e
cY:
	or = m.G18
	if an == or {
		goto aY
	}
	os = m.G17
	if an == os {
		goto aY
	}
	ot = m.G5
	if an != ot {
		goto c8
	}
aY:
	ou = m.G18
	hq = base.B2i32(an == ou)
c9:
	hr = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hr {
		goto aZ
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hs
	if hs != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aZ:
	if hq == 0 {
		goto cL
	}
	goto aR
c8:
	ho = 0
	hp = m.Env.PyObject_IsTrue(m, an)
	a = m.M
	if ho <= hp {
		hq = hp
		goto c9
	}
	cY = 0
	v = d
	w = c
	x = g
	y = e
	z = f
	A = cY
	B = cV
	C = ho
	D = s
	E = cY
	F = cY
	G = an
	H = cY
	goto a
t:
	hY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hY {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hY + 1
da:
	hZ = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	h0 = 0
	j = m.Env.PyObject_VectorcallMethod(m, oI, b+64, int32(-2147483646), h0)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h1 {
		goto a0
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = h2
	if h2 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a0:
	if j != 0 {
		goto db
	}
	kG = h0
	kH = 1817
	kI = h
	kJ = i
	goto aL
cG:
	oC = m.Env.PyObject_GetAttr(m, bZ, hE)
	a = m.M
	ar = oC
	goto cH
cI:
	et = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < hJ {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = hJ + 1
dc:
	hK = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < hK {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = hK + 1
dd:
	hL = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hL {
		goto a1
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hM
	if hM != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a1:
	b0 = et
	hN = b + 64
	ev = eu
	hO = 2
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b1
	hR = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c0 = m.Env.PyObject_VectorcallMethod(m, oG, b+64, int32(-2147483645), int32(0))
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hS {
		goto a2
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hT
	if hT != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a2:
	hU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hU {
		goto a3
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hV
	if hV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a3:
	if c0 == 0 {
		ba = c
		bb = e
		bc = f
		bd = hD
		be = h
		bf = i
		goto e
	}
	hW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < hW {
		goto t
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = hX
	if hX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
	goto t
db:
	h3 = 0
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[336])))
	h4 = m.Env.PySequence_Contains(m, n, oK)
	a = m.M
	if !(h3 <= h4) {
		aE = c
		aF = e
		aG = f
		aH = h3
		aI = 1818
		aJ = h
		aK = i
		aL = j
		goto c
	}
	if h4 != 0 {
		goto u
	}
	h5 = 0
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[337])))
	h6 = Fn8929(m, j, oM)
	a = m.M
	if h5 <= h6 {
		goto de
	}
	aE = c
	aF = e
	aG = f
	aH = h5
	aI = 1819
	aJ = h
	aK = i
	aL = j
	goto c
u:
	ib = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ib {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ib + 1
df:
	ic = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	id = 0
	q = m.Env.PyObject_VectorcallMethod(m, oY, b+64, int32(-2147483646), id)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ie {
		goto a4
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ig
	if ig != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
a4:
	if q != 0 {
		goto dg
	}
	ew = 0
	v = d
	w = c
	x = g
	y = e
	z = f
	A = ew
	B = 1824
	C = h
	D = i
	E = j
	F = id
	G = ew
	H = ew
	goto a
de:
	if h6 == 0 {
		goto dh
	}
	h7 = 0
	oN = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[336])))
	oP = m.G18
	oQ = m.Env.PyObject_SetItem(m, n, oO, oP)
	a = m.M
	if h7 <= oQ {
		goto u
	}
	aE = c
	aF = e
	aG = f
	aH = h7
	aI = 1820
	aJ = h
	aK = i
	aL = j
	goto c
dh:
	h8 = 0
	oR = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[339])))
	h9 = Fn8929(m, j, oS)
	a = m.M
	if !(h8 <= h9) {
		aE = c
		aF = e
		aG = f
		aH = h8
		aI = 1821
		aJ = h
		aK = i
		aL = j
		goto c
	}
	if h9 == 0 {
		goto u
	}
	ia = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[336])))
	oV = m.G17
	oW = m.Env.PyObject_SetItem(m, n, oU, oV)
	a = m.M
	if ia <= oW {
		goto u
	}
	aE = c
	aF = e
	aG = f
	aH = ia
	aI = 1822
	aJ = h
	aK = i
	aL = j
	goto c
dg:
	ih = 1825
	ae = 0
	oZ = m.Env.PyObject_IsSubclass(m, p, g)
	a = m.M
	switch oZ + 1 {
	case 0:
		T = d
		U = c
		V = g
		W = e
		X = f
		Y = q
		K = ae
		ag = ih
		Z = h
		aa = i
		ab = j
		ac = ae
		L = ae
		N = ae
		O = ae
		P = ae
		goto b
	case 1:
		J = q
		o = ae
		goto ae
	default:
	}
	o0 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[340])))
	o1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(o1)+72))
	if ij == 0 {
		goto di
	}
	o2 = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, p, ii)
	a = m.M
	aj = o2
dj:
	if aj == 0 {
		fb = c
		fc = e
		fd = f
		fe = q
		ff = ih
		fg = h
		fh = i
		fi = j
		fj = ae
		goto T
	}
	o4 = m.G18
	if aj == o4 {
		goto a5
	}
	o5 = m.G17
	if aj == o5 {
		goto a5
	}
	o6 = m.G5
	if aj != o6 {
		goto dk
	}
a5:
	o7 = m.G18
	im = base.B2i32(aj == o7)
dl:
	in = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < in {
		goto a6
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = io
	if io != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	if im != 0 {
		goto dm
	}
	J = q
	o = 0
ae:
	pB = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[341])))
	pD = m.Env.PyObject_IsInstance(m, J, pC)
	a = m.M
	if pD != 0 {
		goto a7
	}
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[342])))
	pG = m.Env.PyObject_IsInstance(m, J, pF)
	a = m.M
	if pG != 0 {
		goto a7
	}
	k = J
af:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+87)))
	if pJ&32 == 0 {
		goto dn
	}
	iW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iW {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iW + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	iX = 0
	c3 = m.Env.PyObject_VectorcallMethod(m, pL, b+64, int32(-2147483646), iX)
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iY {
		goto a8
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iZ
	if iZ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a8:
	if c3 != 0 {
		goto dp
	}
	aT = 1840
	aU = iX
h:
	v = d
	w = c
	x = g
	y = e
	z = f
	A = k
	B = aT
	C = h
	D = i
	E = j
	F = o
	G = aU
	H = 0
	goto a
di:
	o3 = m.Env.PyObject_GetAttr(m, p, ii)
	a = m.M
	aj = o3
	goto dj
dk:
	ik = 0
	il = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if ik <= il {
		im = il
		goto dl
	}
	ce = d
	cf = c
	cg = g
	ch = aj
	ci = e
	cj = f
	ck = q
	cl = 1825
	cm = h
	cn = i
	co = j
	cp = ik
	goto l
dm:
	o8 = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[344])))
	o9 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if iq == 0 {
		goto dq
	}
	pa = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, p, ip)
	a = m.M
	as = pa
dr:
	if as != 0 {
		goto ds
	}
	fb = c
	fc = e
	fd = f
	fe = q
	ff = 1826
	fg = h
	fh = i
	fi = j
	fj = ae
	goto T
dq:
	pb = m.Env.PyObject_GetAttr(m, p, ip)
	a = m.M
	as = pb
	goto dr
ds:
	ir = *(*int32)(unsafe.Add(a, uint32(as)+4))
	pc = m.G16
	pd = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[345])))
	if ir == pc {
		goto dt
	}
	pe = m.G35
	if ir != pe {
		goto du
	}
dt:
	pf = Fn8924(m, as, is)
	a = m.M
	at = pf
dv:
	if at != 0 {
		goto dw
	}
	ce = d
	cf = c
	cg = g
	ch = as
	ci = e
	cj = f
	ck = q
	cl = 1826
	cm = h
	cn = i
	co = j
	cp = 0
	goto l
du:
	pg = m.Env.PyObject_GetItem(m, as, is)
	a = m.M
	at = pg
	goto dv
dw:
	it = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < it {
		goto a9
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iu
	if iu != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a9:
	ph = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[338])))
	pi = *(*int32)(unsafe.Add(a, uint32(at)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if iw == 0 {
		goto dx
	}
	pj = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, at, iv)
	a = m.M
	r = pj
dy:
	if r != 0 {
		goto dz
	}
	lC = c
	lD = e
	lE = f
	lF = q
	lG = 1826
	lH = h
	lI = i
	lJ = j
	lK = at
	goto aq
dx:
	pk = m.Env.PyObject_GetAttr(m, at, iv)
	a = m.M
	r = pk
	goto dy
dz:
	ix = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ix {
		goto ba
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iy
	if iy != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ba:
	pl = m.G18
	if q == pl {
		goto bb
	}
	pm = m.G17
	if q == pm {
		goto bb
	}
	pn = m.G5
	if q != pn {
		goto dA
	}
bb:
	po = m.G18
	iB = base.B2i32(q == po)
dB:
	if iB == 0 {
		goto bc
	}
	pp = m.G18
	if r == pp {
		goto bd
	}
	pq = m.G17
	if r == pq {
		goto bd
	}
	pr = m.G5
	if r != pr {
		goto dC
	}
bd:
	ps = m.G18
	iE = base.B2i32(r == ps)
dD:
	if iE == 0 {
		goto bc
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pu
	pv = m.G9
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	b2 = Fn8758(m, pw, b+68, -2147483647)
	a = m.M
	if b2 == ex {
		iO = ex
		goto be
	}
	c1 = 0
	Fn8800(m, b2, c1, c1, c1)
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iF {
		iO = c1
		goto be
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iG
	iH = 1828
	au = 0
	if iG == au {
		dl = d
		dm = c
		dn = g
		do = b2
		dp = e
		dq = f
		dr = q
		ds = iH
		dt = h
		du = i
		dv = j
		dw = r
		dx = au
		dy = au
		dz = au
		goto r
	}
	T = d
	U = c
	V = g
	W = e
	X = f
	Y = q
	K = au
	ag = iH
	Z = h
	aa = i
	ab = j
	ac = r
	L = au
	N = au
	O = au
	P = au
	goto b
bf:
	v = d
	w = c
	x = g
	y = e
	z = f
	A = q
	B = 1827
	C = h
	D = i
	E = j
	F = r
	G = iP
	H = 0
	goto a
dA:
	iz = 0
	iA = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if iA < iz {
		iP = iz
		goto bf
	}
	iB = iA
	goto dB
be:
	v = d
	w = c
	x = g
	y = e
	z = f
	A = q
	B = 1828
	C = h
	D = i
	E = j
	F = r
	G = iO
	H = 0
	goto a
bc:
	px = m.G18
	if r == px {
		goto bg
	}
	py = m.G17
	if r == py {
		goto bg
	}
	pz = m.G5
	if r != pz {
		goto dE
	}
bg:
	pA = m.G18
	iK = base.B2i32(r == pA)
dF:
	if iK == 0 {
		J = q
		o = r
		goto ae
	}
	iL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iL {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iL + 1
dG:
	iM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iM {
		goto bh
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iN
	if iN != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bh:
	J = r
	o = r
	goto ae
dC:
	iC = 0
	iD = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if iD < iC {
		iP = iC
		goto bf
	}
	iE = iD
	goto dD
dE:
	iI = 0
	iJ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if iI <= iJ {
		iK = iJ
		goto dF
	}
	v = d
	w = c
	x = g
	y = e
	z = f
	A = q
	B = 1832
	C = h
	D = i
	E = j
	F = r
	G = iI
	H = 0
	goto a
a7:
	iQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iQ {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = iQ + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	iR = 0
	c2 = m.Env.PyObject_VectorcallMethod(m, pI, b+64, int32(-2147483646), iR)
	a = m.M
	iS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iS {
		goto bi
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iT
	if iT != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bi:
	if c2 == 0 {
		v = d
		w = c
		x = g
		y = e
		z = f
		A = J
		B = 1837
		C = h
		D = i
		E = j
		F = o
		G = iR
		H = 0
		goto a
	}
	iU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iU {
		k = c2
		goto af
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iV
	if iV != 0 {
		k = c2
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	k = c2
	goto af
bj:
	ls = c
	lt = e
	lu = f
	lv = k
	lw = kF
	lx = h
	ly = i
	lz = j
	lA = o
	lB = ae
	goto ar
bk:
	T = d
	U = c
	V = g
	W = e
	X = f
	Y = k
	K = 0
	ag = aB
	Z = h
	aa = i
	ab = j
	ac = o
	L = Q
	N = ao
	O = c7
	P = c5
	goto b
d:
	di = 0
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[348])))
	qV = m.Env.PyObject_HasAttrWithError(m, p, qU)
	a = m.M
	switch qV + 1 {
	case 0:
		T = d
		U = c
		V = g
		W = e
		X = f
		Y = al
		K = di
		ag = 1853
		Z = h
		aa = i
		ab = j
		ac = o
		L = di
		N = di
		O = ae
		P = di
		goto b
	case 1:
		goto bl
	default:
	}
	kB = 0
	qW = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[349])))
	qY = m.G18
	qZ = m.Env.PyObject_SetItem(m, n, qX, qY)
	a = m.M
	if kB <= qZ {
		goto bl
	}
	v = d
	w = c
	x = g
	y = e
	z = f
	A = al
	B = 1854
	C = h
	D = i
	E = j
	F = o
	G = kB
	H = 0
	goto a
ag:
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	al = eW
	goto d
dI:
	kA = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = kA
	if kA != 0 {
		al = k
		goto d
	}
	eV = c3
	eW = k
	goto ag
dn:
	pM = *(*int32)(unsafe.Add(a, uint32(b3)+64))
	if pM == 0 {
		goto dJ
	}
	ey = 1842
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[350])))
	az = Fn8752(m, pO)
	a = m.M
	if az == 0 {
		kF = ey
		goto bj
	}
	pP = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[351])))
	pQ = *(*int32)(unsafe.Add(a, uint32(az)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(pQ)+72))
	if i2 == 0 {
		goto dK
	}
	pR = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, az, i1)
	a = m.M
	av = pR
dL:
	if av != 0 {
		goto dM
	}
	v = d
	w = c
	x = g
	y = e
	z = f
	A = k
	B = ey
	C = h
	D = i
	E = j
	F = o
	G = az
	H = ae
	goto a
dp:
	i0 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if i0 <= 1073741823 {
		goto dI
	}
	al = k
	goto d
dJ:
	kk = m.G5
	if k == kk {
		al = kk
		goto d
	}
	qB = m.G27
	if b3 != qB {
		goto dN
	}
	kl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kl {
		ah = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kl + 1
	ah = k
v:
	km = 1850
	if ah == 0 {
		kF = km
		goto bj
	}
	kn = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qN
	qO = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	qP = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ko = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	kp = Fn8938(m, b+64, 3, qP+70, ko<<25>>31+int32(uint32(ko)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kp
	if kp != 0 {
		goto dO
	}
	bA = d
	bB = c
	bC = g
	bD = e
	bE = f
	bF = k
	bG = km
	bH = h
	bI = i
	bJ = j
	bK = o
	bL = ah
	bM = 0
	bN = ae
	goto j
dK:
	pS = m.Env.PyObject_GetAttr(m, az, i1)
	a = m.M
	av = pS
	goto dL
dM:
	i3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < i3 {
		goto bm
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = i4
	if i4 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bm:
	pT = *(*int32)(unsafe.Add(a, uint32(av)+4))
	pU = m.G12
	if pT == pU {
		goto dP
	}
	i9 = b + 68
	b4 = av
	eB = 0
	ja = -2147483647
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eB
	aA = Fn8758(m, b4, i9, ja)
	a = m.M
	Fn8733(m, eB)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jb {
		goto bn
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jc
	if jc != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bn:
	if aA != 0 {
		goto dR
	}
	aT = ey
	aU = 0
	goto h
dP:
	ez = *(*int32)(unsafe.Add(a, uint32(av)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(av)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < i5 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = i5 + 1
dS:
	i6 = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < i6 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = i6 + 1
dT:
	i7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < i7 {
		goto bo
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = i8
	if i8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bo:
	i9 = b + 64
	b4 = ez
	eB = eA
	ja = 2
	goto dQ
dR:
	pV = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[354])))
	pW = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	je = *(*int32)(unsafe.Add(a, uint32(pW)+72))
	if je == 0 {
		goto dU
	}
	pX = m.T0[je].(func(*base.Module, int32, int32) int32)(m, aA, jd)
	a = m.M
	aR = pX
dV:
	if aR != 0 {
		goto dW
	}
	kO = d
	kP = c
	kQ = g
	kR = aA
	kS = e
	kT = f
	kU = k
	kV = 1842
	kW = h
	kX = i
	kY = j
	kZ = o
	k0 = 0
	goto au
dU:
	pY = m.Env.PyObject_GetAttr(m, aA, jd)
	a = m.M
	aR = pY
	goto dV
dW:
	jf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jf {
		goto bp
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jg
	if jg != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bp:
	jh = m.Env.PyObject_Size(m, aR)
	a = m.M
	if jh == -1 {
		c4 = 0
		T = d
		U = c
		V = g
		W = e
		X = f
		Y = k
		K = aR
		ag = 1842
		Z = h
		aa = i
		ab = j
		ac = o
		L = c4
		N = c4
		O = c4
		P = c4
		goto b
	}
	ji = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ji {
		goto bq
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jj
	if jj != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bq:
	if jh < 2 {
		goto dX
	}
	aB = 1843
	c5 = 0
	pZ = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[355])))
	Q = Fn8752(m, p0)
	a = m.M
	if Q != 0 {
		goto dY
	}
	c6 = 0
	T = d
	U = c
	V = g
	W = e
	X = f
	Y = k
	K = c6
	ag = aB
	Z = h
	aa = i
	ab = j
	ac = o
	L = c6
	N = c6
	O = c6
	P = c5
	goto b
dX:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = db
	jR = 1846
	ql = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[355])))
	af = Fn8752(m, qm)
	a = m.M
	if af == db {
		aT = jR
		aU = db
		goto h
	}
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[356])))
	aw = Fn8752(m, qo)
	a = m.M
	if aw != 0 {
		goto dZ
	}
	bA = d
	bB = c
	bC = g
	bD = e
	bE = f
	bF = k
	bG = jR
	bH = h
	bI = i
	bJ = j
	bK = o
	bL = af
	bM = db
	bN = 0
	goto j
dY:
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[356])))
	ao = Fn8752(m, p2)
	a = m.M
	if ao == 0 {
		dA = d
		dB = c
		dC = g
		dD = e
		dE = f
		dF = k
		dG = aB
		dH = h
		dI = i
		dJ = j
		dK = o
		dL = Q
		dM = 0
		dN = c5
		goto q
	}
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[357])))
	c7 = Fn8752(m, p4)
	a = m.M
	if c7 == 0 {
		dA = d
		dB = c
		dC = g
		dD = e
		dE = f
		dF = k
		dG = aB
		dH = h
		dI = i
		dJ = j
		dK = o
		dL = Q
		dM = ao
		dN = c5
		goto q
	}
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[358])))
	eC = Fn8752(m, p6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eC
	if eC == 0 {
		goto bk
	}
	p7 = m.G8
	eD = Fn8753(m, p7, eC)
	a = m.M
	if eD == 0 {
		goto bk
	}
	eE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jk = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < jk {
		goto br
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = jl
	if jl != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
br:
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jm
	eF = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eF
	if eF == 0 {
		T = d
		U = c
		V = g
		W = e
		X = f
		Y = k
		K = jm
		ag = aB
		Z = h
		aa = i
		ab = j
		ac = o
		L = Q
		N = ao
		O = c7
		P = eD
		goto b
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	*(*int32)(unsafe.Add(a, uint32(p8))) = c7
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)+12))
	*(*int32)(unsafe.Add(a, uint32(qa)+4)) = eD
	aC = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aC == 0 {
		bA = d
		bB = c
		bC = g
		bD = e
		bE = f
		bF = k
		bG = aB
		bH = h
		bI = i
		bJ = j
		bK = o
		bL = Q
		bM = ao
		bN = 0
		goto j
	}
	qb = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = qb
	qc = m.G5
	jn = *(*int32)(unsafe.Add(a, uint32(qc)))
	if 1073741823 < jn {
		goto d0
	}
	qd = m.G5
	*(*int32)(unsafe.Add(a, uint32(qd))) = jn + 1
d0:
	qe = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = qe
	jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jo
	jp = Fn8753(m, ao, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jp
	if jp == 0 {
		T = d
		U = c
		V = g
		W = e
		X = f
		Y = k
		K = jo
		ag = aB
		Z = h
		aa = i
		ab = j
		ac = o
		L = Q
		N = ao
		O = 0
		P = aC
		goto b
	}
	jq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jq {
		goto bs
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jr
	if jr != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bs:
	js = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < js {
		goto bt
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jt
	if jt != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bt:
	qf = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	qg = m.G12
	if qf == qg {
		goto d1
	}
	eI = 0
	jy = b + 68
	b5 = Q
	jz = -2147483646
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	qh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qh
	ak = Fn8758(m, b5, jy, jz)
	a = m.M
	Fn8733(m, eI)
	a = m.M
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jA = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < jA {
		goto bu
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = jB
	if jB != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bu:
	jC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jC
	jD = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jD {
		goto bv
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jE
	if jE != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bv:
	if ak == 0 {
		aT = aB
		aU = jC
		goto h
	}
	jF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jF {
		goto bw
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = jG
	if jG != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bw:
	jH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jH {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = jH + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ak
	qi = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	qj = m.G12
	if qi == qj {
		goto d4
	}
	c8 = b + 68
	b7 = 0
	c9 = -2147483646
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	qk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	da = Fn8758(m, qk, c8, c9)
	a = m.M
	Fn8733(m, b7)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jM = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < jM {
		goto bx
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = jN
	if jN != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bx:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jO
	if da != 0 {
		goto d5
	}
	v = d
	w = c
	x = g
	y = e
	z = f
	A = ak
	B = 1844
	C = h
	D = i
	E = j
	F = o
	G = jO
	H = 0
	goto a
d1:
	eG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ju = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < ju {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = ju + 1
d6:
	jv = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < jv {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = jv + 1
d7:
	jw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < jw {
		goto by
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jx
	if jx != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
by:
	eI = eH
	jy = b + 64
	b5 = eG
	jz = 3
	goto d2
d4:
	eK = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	jI = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jI {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = jI + 1
d8:
	jJ = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < jJ {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = jJ + 1
d9:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eK
	eM = 3
	eN = b + 64
	jK = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < jK {
		c8 = eN
		b7 = b6
		c9 = eM
		goto ah
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = jL
	if jL != 0 {
		c8 = eN
		b7 = b6
		c9 = eM
		goto ah
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
	c8 = eN
	b7 = b6
	c9 = eM
	goto ah
d5:
	jP = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < jP {
		al = ak
		goto d
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = jQ
	if jQ == 0 {
		eV = da
		eW = ak
		goto ag
	}
	al = ak
	goto d
dZ:
	dc = 1846
	jS = 0
	qp = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[357])))
	eP = Fn8752(m, qq)
	a = m.M
	if eP == 0 {
		aV = d
		aW = c
		aX = g
		aY = aw
		aZ = e
		a0 = f
		a1 = k
		a2 = dc
		a3 = h
		a4 = i
		a5 = j
		a6 = o
		a7 = af
		a8 = 0
		a9 = jS
		goto k
	}
	dd = m.Env.PyList_New(m, int32(1))
	a = m.M
	if dd == 0 {
		aV = d
		aW = c
		aX = g
		aY = aw
		aZ = e
		a0 = f
		a1 = k
		a2 = dc
		a3 = h
		a4 = i
		a5 = j
		a6 = o
		a7 = af
		a8 = 0
		a9 = eP
		goto k
	}
	qr = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	*(*int32)(unsafe.Add(a, uint32(qr))) = eP
	aD = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aD == 0 {
		aV = d
		aW = c
		aX = g
		aY = aw
		aZ = e
		a0 = f
		a1 = k
		a2 = dc
		a3 = h
		a4 = i
		a5 = j
		a6 = o
		a7 = af
		a8 = dd
		a9 = jS
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = dd
	qs = m.G5
	jT = *(*int32)(unsafe.Add(a, uint32(qs)))
	if 1073741823 < jT {
		goto ea
	}
	qt = m.G5
	*(*int32)(unsafe.Add(a, uint32(qt))) = jT + 1
ea:
	qu = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = qu
	b8 = Fn8753(m, aw, aD)
	a = m.M
	if b8 == 0 {
		aV = d
		aW = c
		aX = g
		aY = aw
		aZ = e
		a0 = f
		a1 = k
		a2 = dc
		a3 = h
		a4 = i
		a5 = j
		a6 = o
		a7 = af
		a8 = 0
		a9 = aD
		goto k
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < jU {
		goto bz
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = jV
	if jV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bz:
	jW = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jW {
		goto bA
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jX
	if jX != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bA:
	qv = *(*int32)(unsafe.Add(a, uint32(af)+4))
	qw = m.G12
	if qv == qw {
		goto eb
	}
	j2 = b + 68
	j3 = -2147483646
	b9 = af
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	qx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	R = Fn8758(m, b9, j2, j3)
	a = m.M
	qy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn8733(m, qy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < j4 {
		goto bB
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = j5
	if j5 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bB:
	j6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < j6 {
		goto bC
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = j7
	if j7 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bC:
	if R != 0 {
		goto ed
	}
	aT = 1846
	aU = 0
	goto h
eb:
	eQ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(af)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jY {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jY + 1
ee:
	jZ = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < jZ {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = jZ + 1
ef:
	j0 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < j0 {
		goto bD
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = j1
	if j1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bD:
	j2 = b + 64
	j3 = 3
	b9 = eR
	goto ec
ed:
	j8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < j8 {
		goto bE
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = j9
	if j9 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bE:
	ka = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ka {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ka + 1
eg:
	qz = *(*int32)(unsafe.Add(a, uint32(R)+4))
	qA = m.G12
	if qz == qA {
		goto eh
	}
	de = b + 68
	df = -2147483647
	aS = R
	cc = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cc
	dg = Fn8758(m, aS, de, df)
	a = m.M
	Fn8733(m, cc)
	a = m.M
	kf = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kf {
		goto bF
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kg
	if kg != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bF:
	if dg != 0 {
		goto ei
	}
	kh = 0
	v = d
	w = c
	x = g
	y = e
	z = f
	A = R
	B = 1847
	C = h
	D = i
	E = j
	F = o
	G = kh
	H = kh
	goto a
eh:
	ca = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(R)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kb {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = kb + 1
ej:
	kc = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < kc {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = kc + 1
ek:
	eS = 2
	eT = b + 64
	kd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kd {
		de = eT
		df = eS
		aS = ca
		cc = cb
		goto ai
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ke
	if ke != 0 {
		de = eT
		df = eS
		aS = ca
		cc = cb
		goto ai
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	de = eT
	df = eS
	aS = ca
	cc = cb
	goto ai
ei:
	ki = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ki {
		al = R
		goto d
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = kj
	if kj == 0 {
		eV = dg
		eW = R
		goto ag
	}
	al = R
	goto d
dN:
	qC = m.G26
	if b3 == qC {
		qD = m.G26
		qE = *(*int32)(unsafe.Add(a, uint32(qD)+44))
		qF = m.T0[qE].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ah = qF
		goto v
	}
	qG = m.G10
	if b3 == qG {
		qH = m.G10
		qI = *(*int32)(unsafe.Add(a, uint32(qH)+44))
		qJ = m.T0[qI].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ah = qJ
		goto v
	}
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[327])))
	qM = m.Env.PyObject_Format(m, k, qL)
	a = m.M
	ah = qM
	goto v
dO:
	kq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kq {
		goto bG
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kr
	if kr != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bG:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ks
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = qQ
	qR = m.G9
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	cd = Fn8758(m, qS, b+120, -2147483647)
	a = m.M
	eU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kt = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < kt {
		goto bH
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = ku
	if ku != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bH:
	kv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kv
	kw = 1849
	if cd == kv {
		aT = kw
		aU = ks
		goto h
	}
	dh = 0
	Fn8800(m, cd, dh, dh, dh)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kx {
		aT = kw
		aU = dh
		goto h
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = ky
	kz = 1849
	ax = 0
	if ky == ax {
		dl = d
		dm = c
		dn = g
		do = cd
		dp = e
		dq = f
		dr = k
		ds = kz
		dt = h
		du = i
		dv = j
		dw = o
		dx = ax
		dy = ax
		dz = ax
		goto r
	}
	T = d
	U = c
	V = g
	W = e
	X = f
	Y = k
	K = ax
	ag = kz
	Z = h
	aa = i
	ab = j
	ac = o
	L = ax
	N = ax
	O = ax
	P = ax
	goto b
bl:
	kC = m.G5
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < kD {
		cs = d
		ct = c
		cu = g
		cv = kC
		cw = e
		cx = f
		cy = al
		cz = h
		cA = i
		cB = j
		cC = o
		goto ao
	}
	kE = m.G5
	*(*int32)(unsafe.Add(a, uint32(kE))) = kD + 1
	cs = d
	ct = c
	cu = g
	cv = kE
	cw = e
	cx = f
	cy = al
	cz = h
	cA = i
	cB = j
	cC = o
	goto ao
b7:
	q3 = m.Env.PyObject_GetAttr(m, I, k5)
	a = m.M
	S = q3
	goto b8
bI:
	if 1073741823 < e5 {
		ap = dk
		goto U
	}
	k9 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = k9
	if k9 != 0 {
		ap = dk
		goto U
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ap = dk
	goto U
b9:
	q6 = m.G26
	if e3 != q6 {
		goto el
	}
	q7 = m.G26
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+44))
	q9 = m.T0[q8].(func(*base.Module, int32) int32)(m, S)
	a = m.M
	dj = q9
bJ:
	rh = m.G5
	if dj != 0 {
		goto em
	}
	e4 = 0
	fb = rh
	fc = l
	fd = I
	fe = e4
	ff = e2
	fg = bw
	fh = e4
	fi = e4
	fj = S
	goto T
ca:
	k8 = k7 + 1
	*(*int32)(unsafe.Add(a, uint32(S))) = k8
	e5 = k8
	dk = S
	goto bI
el:
	ra = m.G10
	if e3 == ra {
		rb = m.G10
		rc = *(*int32)(unsafe.Add(a, uint32(rb)+44))
		rd = m.T0[rc].(func(*base.Module, int32) int32)(m, S)
		a = m.M
		dj = rd
		goto bJ
	}
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[327])))
	rg = m.Env.PyObject_Format(m, S, rf)
	a = m.M
	dj = rg
	goto bJ
em:
	ri = *(*int32)(unsafe.Add(a, uint32(S)))
	e5 = ri
	dk = dj
	goto bI
cb:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	lh = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < lh {
		goto bK
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = li
	if li != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	lj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lj {
		goto bL
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lk
	if lk != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cq
	ro = m.G15
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	cr = Fn8758(m, rp, b+120, -2147483647)
	a = m.M
	ll = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ll {
		goto bM
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = lm
	if lm != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bM:
	rq = m.G5
	e9 = 0
	if cr == e9 {
		fl = rq
		fm = e9
		goto S
	}
	fa = 0
	Fn8800(m, cr, fa, fa, fa)
	a = m.M
	ln = *(*int32)(unsafe.Add(a, uint32(cr)))
	rr = m.G5
	if 1073741823 < ln {
		fl = rr
		fm = e9
		goto S
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lo
	lp = 1795
	lq = m.G5
	u = 0
	if lo != 0 {
		T = d
		U = lq
		V = g
		W = l
		X = I
		Y = u
		K = u
		ag = lp
		Z = u
		aa = u
		ab = u
		ac = u
		L = u
		N = u
		O = u
		P = u
		goto b
	}
	dl = d
	dm = lq
	dn = g
	do = cr
	dp = l
	dq = I
	dr = u
	ds = lp
	dt = u
	du = u
	dv = u
	dw = u
	dx = u
	dy = u
	dz = u
	goto r
}
