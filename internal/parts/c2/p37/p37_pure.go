//go:build !arm64 && !amd64

package p37

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p36"
	"unsafe"
)

func Fn277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+40))
	if c != 0 {
		a = c
	} else {
		e = m.G5
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn1020(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn886(m, kS+51688, A, kS+2447)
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
	J = Fn883(m, lb)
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
	lf = m.G25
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
	lj = m.G22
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
	aJ = Fn895(m, a9, ed, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	Fn871(m, cD)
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
	Fn934(m, aJ, bE, bE, bE)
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
	cB = Fn1021(m, a7, ld)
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
	m2 = Fn900(m, as, ag)
	a = m.M
	dj = m2
aV:
	if dj != 0 {
		goto c
	}
aW:
	na = m.G26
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
	nc = Fn900(m, at, ah)
	a = m.M
	dn = nc
aX:
	if dn != 0 {
		goto c
	}
aY:
	nk = m.G51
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
	nm = Fn900(m, au, ai)
	a = m.M
	dr = nm
aZ:
	if dr == 0 {
		aE = r
		goto f
	}
c:
	hg = m.G1
	Fn886(m, hg+51688, r, hg+2447)
	a = m.M
	Fn887(m, aR, b+76, b+64, b+72)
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
	Fn887(m, by, b+56, b+52, b+48)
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
	ln = m.G17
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
	er = Fn899(m, cE)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = eC + 14935
	lB = m.G4
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, eC+104551, b)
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
	lF = m.G10
	lG = m.G1
	if eD == lF {
		goto cR
	}
	eE = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[14])))
	lH = m.G38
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
	lO = Fn1022(m, aL, eN, b+60, b+68, b+72, eO)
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
	lJ = m.G32
	if eK == lJ {
		goto a8
	}
	lK = m.G37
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
	lS = m.G23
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
	lU = m.G25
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
	lZ = m.G12
	if N == lZ {
		goto bd
	}
	l2 = m.G11
	if N == l2 {
		goto bd
	}
	l3 = m.G5
	if N != l3 {
		goto c4
	}
bd:
	l4 = m.G12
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
	ms = m.G22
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
	aO = Fn895(m, bi, fm, fl)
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
	l9 = m.G23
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
	mb = m.G25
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
	md = m.G12
	if O == md {
		goto bj
	}
	me = m.G11
	if O == me {
		goto bj
	}
	mf = m.G5
	if O != mf {
		goto dj
	}
bj:
	mg = m.G12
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
	mo = m.G17
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, fg, mp)
	a = m.M
	if mq == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	cU = Fn899(m, cT)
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
	mv = Fn900(m, ao, ae)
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
	mB = m.G19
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
	nV = m.G22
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
	aW = Fn895(m, bq, hX, hY)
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
	mN = m.G17
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, gq, mO)
	a = m.M
	if mP != 0 {
		goto dP
	}
	r = 359
	goto e
bx:
	gr = Fn899(m, db)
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
		mW = Fn1023(m, aq, c)
		a = m.M
		j = mW
		goto bw
	}
dQ:
	mX = Fn1024(m, aq, c)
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
	m8 = m.G19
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
	ni = m.G19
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
	ns = m.G19
	dr = base.B2i32(ai == ns)
	goto aZ
cG:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto d5
	}
	nw = m.G17
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = m.Env.PyErr_GivenExceptionMatches(m, hk, nx)
	a = m.M
	if ny == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	hl = Fn899(m, ds)
	a = m.M
	if hl == 0 {
		goto ap
	}
	k = hl
	goto a0
cH:
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[8])))
	nB = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	nC = m.G25
	if nB == nC {
		F = bX
		goto bz
	}
	hm = Fn1021(m, bX, nA)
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
	nG = m.G25
	if nF == nG {
		aj = bY
		goto d6
	}
	hn = Fn1021(m, bY, nE)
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
	bm = Fn1025(m, b+16, 4, nJ+nK+15, hq<<(uint(hr)%32)>>(uint(hs)%32)+int32(uint32(hq)>>(uint(ht)%32))&hu|(hp<<(uint(hr)%32)>>(uint(hs)%32)+int32(uint32(hp)>>(uint(ht)%32))&hu))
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
	nM = m.G22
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
	nN = Fn895(m, bn, hE, hD)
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
	Fn934(m, bo, bZ, bZ, bZ)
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
	ow = m.G25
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
	bs = Fn1025(m, b+16, 6, oL+oM+oN+34, iN<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(iN)>>(uint(dK)%32))&dL|(iM<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(iM)>>(uint(dK)%32))&dL)|(iO<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(iO)>>(uint(dK)%32))&dL))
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
	ot = m.G17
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
	n0 = Fn900(m, ax, al)
	a = m.M
	dC = n0
bN:
	if dC == 0 {
		goto v
	}
aF:
	b7 = m.G1
	Fn886(m, b7+51688, 363, b7+2447)
	a = m.M
	Fn887(m, bk, b+72, b+76, b+64)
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
	og = m.G25
	if of == og {
		G = b8
		goto ei
	}
	iG = Fn1021(m, b8, oe)
	a = m.M
	if iG == 0 {
		goto bK
	}
	G = iG
ei:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oh = m.G25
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
	nR = m.G17
	nS = *(*int32)(unsafe.Add(a, uint32(nR)))
	nT = m.Env.PyErr_GivenExceptionMatches(m, hS, nS)
	a = m.M
	if nT == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	dx = Fn899(m, dw)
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
	n6 = m.G19
	dC = base.B2i32(al == n6)
	goto bN
eh:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto es
	}
	oa = m.G17
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_GivenExceptionMatches(m, iE, ob)
	a = m.M
	if oc == 0 {
		goto bJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
es:
	iF = Fn899(m, dD)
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
	om = m.G23
	if dF == om {
		on = m.G23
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
	iK = Fn899(m, dy)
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
	oB = m.G23
	if dG == oB {
		oC = m.G23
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
	oP = m.G22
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
	oQ = Fn895(m, bt, i0, iZ)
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
	Fn934(m, bu, cb, cb, cb)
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
	oU = m.G25
	if oT != oU {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
eC:
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oV = m.G25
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
	o7 = m.G25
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
	bw = Fn1025(m, b+16, 6, pm+pn+po+44, jp<<(uint(dR)%32)>>(uint(dS)%32)+int32(uint32(jp)>>(uint(dT)%32))&dU|(jo<<(uint(dR)%32)>>(uint(dS)%32)+int32(uint32(jo)>>(uint(dT)%32))&dU)|(jq<<(uint(dR)%32)>>(uint(dS)%32)+int32(uint32(jq)>>(uint(dT)%32))&dU))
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
	jl = Fn1021(m, ch, oS)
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
	o0 = m.G23
	if dO == o0 {
		o1 = m.G23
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
	pc = m.G23
	if dP == pc {
		pd = m.G23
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
	pq = m.G22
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
	a0 = Fn895(m, bx, jC, jB)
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
	Fn934(m, a0, cm, cm, cm)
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
func Fn2832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, lj, b, dW, dX, dY, lk, cN, ll, bm, dZ, d0, lm, ln, lo, d1 int32
	var cO, d2, an, lp, d3, lq, d4, lr, ls, x, d5, d6, d7, d8, lt, lu int32
	var bI, bJ, d9, ea, eb, ec, aT, ed, ee, ef, e, eg, eh, ei, cP, ej int32
	var ek, el, lv, em, lw, en, lx, ly, l, ao, eo, lz, lA, K, ep, cQ int32
	var eq, er, es, bn, lB, et, eu, ap, lC, ev, ew, lD, lE, ex, c, ey int32
	var lF, ez, eA, aq, eB, eC, eD, bK, lG, ar, eE, lH, bL, bM, eF, eG int32
	var eH, eI, bo, eJ, aU, eK, eL, bp, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, bq, br, lI, cR, as, lJ, eW, cS, eX, cT, eY, lK, bs, o int32
	var p, lL, eZ, lM, e0, lN, lO, h, bN, e1, lP, X, e2, lQ, lR, L int32
	var e3, e4, e5, e6, e7, e8, e9, lS, fa, fb, at, lT, fc, fd, lU, lV int32
	var fe, lW, lX, cU, ff, fg, i, fh, lY, fi, fj, au, fk, fl, fm, bO int32
	var lZ, av, fn, l3, bP, bQ, fo, fp, fq, fr, bt, aV, fs, ft, fu, q int32
	var fv, fw, fx, fy, fz, fA, fB, bu, l4, cV, aw, l5, fC, cW, fD, cX int32
	var fE, l6, bR, ax, ay, fF, l7, fG, fH, fI, l8, cY, l9, bv, fJ, fK int32
	var ma, mb, mc, fL, cZ, md, me, c0, fM, fN, Y, c1, Z, mf, mg, bS int32
	var bT, fO, fP, fQ, fR, bw, aW, fS, fT, g, fU, fV, fW, fX, fY, c2 int32
	var bx, c3, mh, fZ, f0, f1, f, bU, f2, mi, mj, N, mk, f3, ml, f4 int32
	var mm, mn, y, f5, f6, mo, f7, mp, f8, mq, mr, aa, ms, mt, bV, bW int32
	var f9, ga, gb, gc, by, c4, gd, ge, mu, ab, gf, gg, gh, gi, gj, gk int32
	var gl, gm, mv, bz, aX, mw, mx, my, mz, mA, mB, mC, gn, az, gp, gq int32
	var mD, mE, ac, mF, mG, gr, mH, gs, mI, mJ, z, gt, gu, mK, mL, aY int32
	var aZ, gv, gw, c5, gx, gy, bA, bX, aA, bY, a0, gz, gA, mM, bB, gB int32
	var gC, bZ, c6, c7, b0, a1, mN, mO, gD, gE, mP, mQ, mR, mS, mT, mU int32
	var a2, gF, mV, mW, mX, b1, r, aB, mY, mZ, m0, c8, m1, gG, m2, gH int32
	var m3, m4, n, gI, gJ, m5, m6, gK, gL, b2, gM, gN, m7, gO, a3, c9 int32
	var gP, gQ, m8, m9, O, bC, bD, na, nb, gR, b3, nc, da, gS, db, gT int32
	var dc, gU, dd, nd, gV, gW, gX, ne, nf, ng, de, gY, gZ, a4, g0, g1 int32
	var nh, ni, nj, nk, g2, g3, g4, df, g5, dg, nl, nm, aC, b4, nn, no int32
	var aD, aE, dh, np, nq, di, g6, g7, dj, g8, g9, dk, ha, nr, dl, ns int32
	var bE, hb, hc, nt, nu, nv, hd, P, nw, nx, b5, dm, he, hf, hg, hh int32
	var hi, bF, a5, hj, a6, hk, hl, hm, hn, ho, dn, ny, hp, hq, hr, hs int32
	var ht, nz, hu, hv, Q, b6, nA, nB, ad, hw, nC, hx, nD, hy, nE, nF int32
	var A, hz, hA, hB, aF, do, nG, nH, aG, hC, hD, hE, b7, nI, aH, nJ int32
	var b8, b9, hF, nK, nL, ca, dp, hG, nM, hH, nN, hI, nO, nP, j, hJ int32
	var nQ, nR, ae, nS, hK, nT, hL, nU, nV, a7, hM, hN, nW, nX, a8, hO int32
	var hP, hQ, hR, hS, hT, nY, aI, hU, nZ, n0, dq, hV, hW, hX, hY, hZ int32
	var n1, dr, h0, h1, n2, n3, cb, cc, h2, h3, h4, h5, ds, h6, bG, h7 int32
	var n4, af, h8, h9, ia, ib, ic, id, ie, ig, cd, ih, n5, ii, n6, ij int32
	var n7, n8, B, ik, dt, il, du, n9, oa, dv, im, in, io, ip, iq, ir int32
	var ce, cf, cg, ch, dw, dx, dy, dz, dA, dB, dC, dD, is, it, iu, iv int32
	var dE, dF, dG, iw, ix, dH, aJ, iy, iz, iA, iB, ob, dI, oc, bH, iC int32
	var iD, od, oe, of, iE, a9, og, oh, ba, iF, iG, iH, iI, iJ, oi, ci int32
	var iK, iL, dJ, dK, bb, cj, ck, cl, dL, s, k, t, u, v, C, aK int32
	var D, cm, iM, iN, iO, cn, iP, iQ, iR, co, iS, iT, iU, cp, iV, iW int32
	var iX, cq, iY, iZ, i0, cr, i1, i2, i3, i4, i5, i6, dM, i7, i8, i9 int32
	var ja, jb, cs, jc, jd, je, dN, dO, dP, bc, E, jf, jg, jh, ji, jj int32
	var oj, ok, ol, om, on, dQ, jk, jl, jm, oo, dR, op, ct, oq, jn, or int32
	var jo, os, ot, ou, jp, ov, ow, ox, oy, aL, jq, jr, oz, js, oA, jt int32
	var ju, jv, cu, bd, be, bf, bg, jw, cv, jx, jy, jz, jA, jB, jC, oB int32
	var oC, cw, jD, jE, jF, jG, oD, jH, oE, jI, oF, F, G, H, I, J int32
	var cx, jJ, jK, jL, cy, jM, jN, jO, cz, jP, jQ, jR, cA, jS, jT, jU int32
	var cB, jV, jW, cC, jX, jY, jZ, cD, j0, j1, j2, bh, bi, bj, aM, oG int32
	var j3, oH, oI, oJ, j4, oK, oL, oM, oN, w, j5, j6, j7, j8, j9, oO int32
	var oP, oQ, oR, oS, dS, ka, kb, oT, dT, kc, cE, kd, ke, kf, kg, kh int32
	var ki, kj, kk, kl, km, kn, ko, kp, kq, kr, cF, ks, kt, ku, kv, kw int32
	var kx, ky, kz, kA, kB, kC, kD, kE, oU, oV, kF, oW, oX, oY, oZ, bk int32
	var kG, kH, kI, kJ, aN, aO, aP, aQ, aR, kK, kL, kM, aS, dU, kN, kO int32
	var kP, kQ, kR, dV, ag, ah, ai, aj, ak, al, am, cG, kS, kT, cH, kU int32
	var kV, cI, kW, kX, cJ, kY, kZ, cK, k0, k1, cL, k2, k3, cM, k4, k5 int32
	var k6, bl, R, S, T, U, V, W, k7, k8, k9, la, lb, lc, ld, le int32
	var lf, lg, lh, li int32
	d = 0
	lj = m.G0
	b = lj - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dW {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dW + 1
bQ:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dX
	dY = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[22])))
	cN = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[23])))
	ll = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	bm = m.Env.X_PyDict_GetItem_KnownHash(m, lk, cN, ll)
	a = m.M
	if bm == dX {
		goto bR
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < dZ {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = dZ + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	an = bm
bT:
	lp = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[24])))
	lq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if d4 == 0 {
		goto bU
	}
	lr = m.T0[d4].(func(*base.Module, int32, int32) int32)(m, an, d3)
	a = m.M
	x = lr
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	d5 = 1634
	if x != 0 {
		goto bW
	}
	kN = 0
	kO = d5
bX:
	kP = 0
	kQ = kN
	kR = kO
bY:
	dV = 0
	ag = l1
	ah = kP
	ai = kQ
	aj = kR
	ak = dV
	al = dV
	am = dV
b:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cG == 0 {
		goto j
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kS {
		goto j
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kT
	if kT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
j:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cH == 0 {
		goto k
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kU {
		goto k
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kV
	if kV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
k:
	cI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cI == 0 {
		goto l
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kW {
		goto l
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kX
	if kX != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
l:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cJ == 0 {
		goto m
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kY {
		goto m
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kZ
	if kZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
m:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cK == 0 {
		goto n
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < k0 {
		goto n
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = k1
	if k1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
n:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cL == 0 {
		goto o
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < k2 {
		goto o
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = k3
	if k3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
o:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cM == 0 {
		goto p
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < k4 {
		goto p
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = k5
	if k5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
p:
	k6 = m.G1
	Fn2460(m, k6+68488, aj, k6+2690)
	a = m.M
	bl = 0
	R = ag
	S = ah
	T = ai
	U = ak
	V = al
	W = am
f:
	if U == 0 {
		goto q
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < k7 {
		goto q
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = k8
	if k8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	if V == 0 {
		goto r
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < k9 {
		goto r
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = la
	if la != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
r:
	if W == 0 {
		goto s
	}
	lb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < lb {
		goto s
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = lc
	if lc != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
s:
	if S == 0 {
		goto t
	}
	ld = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ld {
		goto t
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = le
	if le != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
t:
	if T == 0 {
		goto u
	}
	lf = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < lf {
		goto u
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lg
	if lg != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
u:
	if R == 0 {
		goto v
	}
	lh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < lh {
		goto v
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = li
	if li != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
v:
	m.G0 = b + 96
	return bl
bR:
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 == 0 {
		goto au
	}
	lm = m.G17
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = m.Env.PyErr_GivenExceptionMatches(m, d0, ln)
	a = m.M
	if lo != 0 {
		goto bZ
	}
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d1
	d2 = d1
b0:
	kN = d2
	kO = 1634
	goto bX
au:
	cO = Fn2463(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cO
	if cO != 0 {
		an = cO
		goto bT
	}
	d2 = 0
	goto b0
bZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bU:
	ls = m.Env.PyObject_GetAttr(m, an, d3)
	a = m.M
	x = ls
	goto bV
bW:
	d6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < d6 {
		goto av
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = d7
	if d7 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
av:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d8
	lt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lu = m.G22
	if lt == lu {
		goto b1
	}
	aT = d8
	ed = x
	ee = b + 4
	ef = -2147483646
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = aT
	e = Fn2447(m, ed, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	if aT == 0 {
		goto w
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eg {
		goto w
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eh
	if eh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
w:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ei
	cP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ej = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ej {
		goto aw
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ek
	if ek != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if e != 0 {
		goto b3
	}
	kP = ei
	kQ = 0
	kR = d5
	goto bY
b1:
	bI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < d9 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = d9 + 1
b4:
	ea = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ea {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ea + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto ax
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ec
	if ec != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ax:
	aT = bI
	ed = bJ
	ee = b
	ef = 3
	goto b2
b3:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = el
	lv = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[25])))
	lw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	en = *(*int32)(unsafe.Add(a, uint32(lw)+72))
	if en == el {
		goto b6
	}
	lx = m.T0[en].(func(*base.Module, int32, int32) int32)(m, l0, em)
	a = m.M
	l = lx
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	ao = 1636
	if l != 0 {
		goto b8
	}
	aS = 0
d:
	dU = 0
	ag = l1
	ah = dU
	ai = aS
	aj = ao
	ak = e
	al = dU
	am = dU
	goto b
b6:
	ly = m.Env.PyObject_GetAttr(m, l0, em)
	a = m.M
	l = ly
	goto b7
b8:
	eo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eo {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = eo + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	K = m.Env.PyObject_VectorcallMethod(m, lA, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K
	ep = *(*int32)(unsafe.Add(a, uint32(l)))
	if ep < 1073741824 {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
x:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	if K == bn {
		aS = bn
		goto d
	}
	lB = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[27])))
	ap = m.Env.X_PyType_Lookup(m, et, eu)
	a = m.M
	if ap == 0 {
		goto cb
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(lC)+136))
	if ev != 0 {
		goto cc
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ew {
		c = ap
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ew + 1
	c = ap
ay:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ey
	lF = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[28])))
	aq = m.Env.X_PyType_Lookup(m, ez, eA)
	a = m.M
	if aq == ey {
		goto cd
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+136))
	if eC != 0 {
		goto ce
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eD {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eD + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = aq
	eE = eB
cg:
	lH = m.G22
	if eE == lH {
		goto ch
	}
	bo = ar
	eJ = b + 4
	aU = 0
	eK = -2147483648
ci:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eL
	*(*int32)(unsafe.Add(a, uint32(b))) = aU
	bp = Fn2447(m, bo, eJ, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bp
	if aU == eL {
		goto y
	}
	eM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eM {
		goto y
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = eN
	if eN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < eO {
		goto az
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eP
	if eP != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
az:
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eQ
	if bp == eQ {
		goto z
	}
	eR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < eR {
		goto aA
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = eS
	if eS != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	eT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eT {
		goto aB
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eU
	if eU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aB:
	eV = 4
	bq = b + eV
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	br = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(br)+92))
	cR = lI
cj:
	as = *(*int32)(unsafe.Add(a, uint32(cR)))
	if as == 0 {
		goto ck
	}
	lJ = m.G5
	if as != lJ {
		goto cl
	}
ck:
	eW = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if eW != 0 {
		cR = eW
		goto cj
	}
	cS = 0
	bs = cS
	o = cS
	p = cS
cm:
	lL = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[29])))
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if e0 == 0 {
		goto cn
	}
	lN = m.T0[e0].(func(*base.Module, int32, int32) int32)(m, l0, eZ)
	a = m.M
	h = lN
co:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	bN = 0
	if h == bN {
		Y = bN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	e1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e1 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = e1 + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	lP = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	if X == 0 {
		Y = bN
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e2 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = e2 + 1
cq:
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[31])))
	L = m.Env.PyObject_VectorcallMethod(m, lR, b, int32(-2147483647), X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	e3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e3 {
		goto aC
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e4
	if e4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < e5 {
		goto aD
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = e6
	if e6 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < e7 {
		goto aE
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = e8
	if e8 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aE:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e9
	if L == e9 {
		Y = bN
		goto a
	}
	lS = m.G1
	fa = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fb = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[27])))
	at = m.Env.X_PyType_Lookup(m, fa, fb)
	a = m.M
	if at == 0 {
		goto cr
	}
	lT = *(*int32)(unsafe.Add(a, uint32(at)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(lT)+136))
	if fc != 0 {
		goto cs
	}
	fd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fd {
		i = at
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fd + 1
	i = at
aF:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fh
	lY = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[28])))
	au = m.Env.X_PyType_Lookup(m, fi, fj)
	a = m.M
	if au == fh {
		goto ct
	}
	fk = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)+136))
	if fl != 0 {
		goto cu
	}
	fm = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fm {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fm + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = au
	fn = fk
cw:
	l3 = m.G22
	if fn == l3 {
		goto cx
	}
	bt = av
	aV = 0
	fs = bq
	ft = -2147483648
cy:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	*(*int32)(unsafe.Add(a, uint32(b))) = aV
	q = Fn2447(m, bt, fs, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	if aV == fu {
		goto A
	}
	fv = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fv {
		goto A
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fw
	if fw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fx {
		goto aG
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fy
	if fy != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aG:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fz
	if q == fz {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fA {
		goto aH
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fB
	if fB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	bu = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l4 = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	cV = l4
cz:
	aw = *(*int32)(unsafe.Add(a, uint32(cV)))
	if aw == 0 {
		goto cA
	}
	l5 = m.G5
	if aw != l5 {
		goto cB
	}
cA:
	fC = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if fC != 0 {
		cV = fC
		goto cz
	}
	cW = 0
	bR = cW
	ax = cW
	ay = cW
cC:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fF
	l7 = m.G5
	if q == l7 {
		goto cD
	}
	fG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fG {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fG + 1
cE:
	jv = 0
	cu = q
	bd = l1
	be = jv
	bf = fF
	bg = jv
cF:
	jw = *(*int32)(unsafe.Add(a, uint32(bu)+92))
	cv = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = bR
	if cv == 0 {
		goto C
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jx {
		goto C
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jy
	if jy != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
C:
	if ax == 0 {
		goto D
	}
	jz = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jz {
		goto D
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jA
	if jA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	if ay == 0 {
		goto E
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jB {
		goto E
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jC
	if jC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[32])))
	cw = Fn2496(m, i, oC)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jD {
		goto aI
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jE
	if jE != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aI:
	if cw == 0 {
		F = bd
		G = be
		H = bf
		I = q
		J = bg
		goto F
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jF {
		goto aJ
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jG
	if jG != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aJ:
	Fn2774(m, br, p, bs, o)
	a = m.M
	oD = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[32])))
	oE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(oE)+64))
	if jI != 0 {
		goto cG
	}
	oF = m.Env.PyObject_Call(m, c, jH, int32(0))
	a = m.M
	bk = oF
aK:
	kG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kG {
		goto aL
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kH
	if kH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if bk == 0 {
		ag = bd
		ah = be
		ai = bf
		aj = ao
		ak = e
		al = q
		am = bg
		goto b
	}
	kI = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kI {
		bl = cu
		R = bd
		S = be
		T = bf
		U = e
		V = q
		W = bg
		goto f
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kJ
	if kJ != 0 {
		bl = cu
		R = bd
		S = be
		T = bf
		U = e
		V = q
		W = bg
		goto f
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	bl = cu
	R = bd
	S = be
	T = bf
	U = e
	V = q
	W = bg
	goto f
ca:
	cQ = ep + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cQ
	if cQ == 0 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	er = cQ
cI:
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = es
	if es != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto x
cH:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eq {
		goto x
	}
	er = eq
	goto cI
cc:
	ex = m.T0[ev].(func(*base.Module, int32, int32, int32) int32)(m, ap, K, et)
	a = m.M
	if ex == 0 {
		aS = bn
		goto d
	}
	c = ex
	goto ay
cb:
	lD = m.G4
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	m.Env.PyErr_SetObject(m, lE, eu)
	a = m.M
	aS = bn
	goto d
e:
	kK = m.G5
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < kL {
		bl = kK
		R = aN
		S = aO
		T = aP
		U = e
		V = aQ
		W = aR
		goto f
	}
	kM = m.G5
	*(*int32)(unsafe.Add(a, uint32(kM))) = kL + 1
	bl = kM
	R = aN
	S = aO
	T = aP
	U = e
	V = aQ
	W = aR
	goto f
cG:
	oU = m.G1
	oV = m.Env.Py_EnterRecursiveCall(m, oU+8445)
	a = m.M
	if oV != 0 {
		goto aM
	}
	kF = m.T0[jI].(func(*base.Module, int32, int32, int32) int32)(m, c, jH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kF != 0 {
		bk = kF
		goto aK
	}
	oW = m.Env.PyErr_Occurred(m)
	a = m.M
	if oW != 0 {
		goto aM
	}
	oX = m.G1
	oY = m.G18
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	m.Env.PyErr_SetString(m, oZ, oX+40250)
	a = m.M
aM:
	bk = 0
	goto aK
aN:
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
	aN = kz
	aO = kA
	aP = kB
	aQ = kC
	aR = kD
	goto e
F:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cx == 0 {
		goto G
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < jJ {
		goto G
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jK
	if jK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
G:
	jL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = jL
	cy = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cy == jL {
		goto H
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jM {
		goto H
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jN
	if jN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
H:
	jO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jO
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cz == jO {
		goto I
	}
	jP = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jP {
		goto I
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jQ
	if jQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
I:
	jR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jR
	cA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cA == jR {
		goto J
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jS {
		goto J
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jT
	if jT != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
J:
	jU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = jU
	cB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cB == jU {
		goto K
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jV {
		goto K
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jW
	if jW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
K:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cC == 0 {
		goto L
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jX {
		goto L
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jY
	if jY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
L:
	jZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jZ
	cD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cD == jZ {
		goto M
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j0 {
		goto M
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = j1
	if j1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
M:
	j2 = m.G1
	Fn2460(m, j2+68488, 1637, j2+2690)
	a = m.M
	Fn2770(m, br, b+92, b+80, b+64)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b))) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	aM = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aM == 0 {
		goto N
	}
	oG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j3 = *(*int32)(unsafe.Add(a, uint32(oG)+64))
	if j3 != 0 {
		goto cJ
	}
	oH = m.Env.PyObject_Call(m, c, aM, int32(0))
	a = m.M
	w = oH
aO:
	j5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j5 {
		goto aP
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j6
	if j6 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aP:
	j7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < j7 {
		goto aQ
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = j8
	if j8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aQ:
	j9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j9
	if w == j9 {
		goto N
	}
	oO = m.G12
	if w == oO {
		goto aR
	}
	oP = m.G11
	if w == oP {
		goto aR
	}
	oQ = m.G5
	if w != oQ {
		goto cK
	}
aR:
	oR = m.G12
	dS = base.B2i32(w == oR)
cL:
	ka = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ka {
		goto aS
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kb
	if kb != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aS:
	if dS < 0 {
		goto N
	}
	if dS != 0 {
		goto cM
	}
	oT = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2485(m, oT, bh, bi, bj)
	a = m.M
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dT
N:
	kc = *(*int32)(unsafe.Add(a, uint32(br)+92))
	cE = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kc))) = bs
	if cE == 0 {
		goto O
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kd {
		goto O
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = ke
	if ke != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
O:
	if p == 0 {
		goto P
	}
	kf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kf {
		goto P
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kg
	if kg != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	if o == 0 {
		ag = F
		ah = G
		ai = H
		aj = ao
		ak = e
		al = I
		am = J
		goto b
	}
	kh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kh {
		ag = F
		ah = G
		ai = H
		aj = ao
		ak = e
		al = I
		am = J
		goto b
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ki
	if ki != 0 {
		ag = F
		ah = G
		ai = H
		aj = ao
		ak = e
		al = I
		am = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ag = F
	ah = G
	ai = H
	aj = ao
	ak = e
	al = I
	am = J
	goto b
c:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cm == 0 {
		goto Q
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iM {
		goto Q
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iN
	if iN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
Q:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iO
	cn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cn == iO {
		goto R
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iP {
		goto R
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iQ
	if iQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
R:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iR
	co = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if co == iR {
		goto S
	}
	iS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iS {
		goto S
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iT
	if iT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
S:
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = iU
	cp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cp == iU {
		goto T
	}
	iV = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iV {
		goto T
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iW
	if iW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
T:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iX
	cq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cq == iX {
		goto U
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iY {
		goto U
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = iZ
	if iZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
U:
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i0
	cr = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cr == i0 {
		goto V
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i1 {
		goto V
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = i2
	if i2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
V:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i3
	if C == i3 {
		goto W
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i4 {
		goto W
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i5
	if i5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
W:
	if k == 0 {
		goto h
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i6 {
		goto h
	}
	dM = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dM
	if dM != 0 {
		i8 = dM
		goto cN
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i7 {
		goto h
	}
	i8 = i7
cN:
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i9
	if i9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if D == 0 {
		goto X
	}
	ja = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ja {
		goto X
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jb
	if jb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
X:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cs == 0 {
		goto Y
	}
	jc = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jc {
		goto Y
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jd
	if jd != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
Y:
	je = m.G1
	Fn2460(m, je+68488, aK, je+2690)
	a = m.M
	Fn2770(m, bu, b+64, b+80, b+92)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dP
	bc = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bc
	if bc == 0 {
		goto Z
	}
	E = Fn2496(m, i, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	jf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jf {
		goto aT
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jg
	if jg != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	jh = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < jh {
		goto aU
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ji
	if ji != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aU:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jj
	if E == jj {
		goto Z
	}
	oj = m.G12
	if E == oj {
		goto aV
	}
	ok = m.G11
	if E == ok {
		goto aV
	}
	ol = m.G5
	if E != ol {
		goto cO
	}
aV:
	om = m.G12
	dQ = base.B2i32(E == om)
cP:
	jk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jk {
		goto aW
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jl
	if jl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aW:
	jm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jm
	if dQ < jm {
		goto Z
	}
	if dQ != 0 {
		goto cQ
	}
	oo = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2485(m, oo, dN, dO, dP)
	a = m.M
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dR
Z:
	Fn2774(m, bu, ax, bR, ay)
	a = m.M
	op = m.G5
	F = s
	G = t
	H = u
	I = op
	J = v
	goto F
cR:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c3
	mh = m.G5
	if l2 == mh {
		f = l1
		goto cS
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fZ {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fZ + 1
cT:
	f0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f0 {
		goto aX
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f1
	if f1 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aX:
	f = l2
cS:
	bU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, bU, b+76, b+72, b+68)
	a = m.M
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f2
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[33])))
	N = Fn2441(m, mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	if N == f2 {
		bz = c3
		goto i
	}
	mk = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[34])))
	ml = *(*int32)(unsafe.Add(a, uint32(N)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if f4 == 0 {
		goto cU
	}
	mm = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, N, f3)
	a = m.M
	y = mm
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	if y != 0 {
		goto cW
	}
	bz = N
i:
	Fn2410(m, bz)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aX
	mw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn2410(m, mw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX
	mx = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn2410(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aX
	my = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2410(m, my)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	mz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn2410(m, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aX
	mA = m.G14
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = Fn2772(m, bU, mB)
	a = m.M
	if mC != 0 {
		goto cX
	}
	gF = 1646
cY:
	mV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn2774(m, bU, mV, mW, mX)
	a = m.M
	b1 = 0
	s = f
	k = b1
	t = b1
	u = b1
	v = g
	C = b1
	aK = gF
	D = aX
	goto c
aa:
	bx = 0
	s = l1
	k = bx
	t = bx
	u = bx
	v = bx
	C = bx
	aK = 1641
	D = c2
	goto c
aY:
	mf = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	mg = m.G22
	if mf == mg {
		goto cZ
	}
	bw = Z
	aW = 0
	fS = -2147483647
	fT = bq
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = aW
	g = Fn2447(m, bw, fT, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	if aW == 0 {
		goto ab
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fU {
		goto ab
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fV
	if fV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ab:
	fW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fX {
		goto aZ
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fY
	if fY != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if g != 0 {
		goto cR
	}
	c2 = fW
	goto aa
a:
	c1 = 0
	F = l1
	G = c1
	H = Y
	I = c1
	J = c1
	goto F
z:
	cU = 0
	ff = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ff {
		aS = cU
		goto d
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fg
	if fg != 0 {
		aS = cU
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aS = cU
	goto d
cd:
	lW = m.G4
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	m.Env.PyErr_SetObject(m, lX, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto z
ce:
	bK = m.T0[eC].(func(*base.Module, int32, int32, int32) int32)(m, aq, K, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	if bK == 0 {
		goto z
	}
	lG = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	ar = bK
	eE = lG
	goto cg
ch:
	bL = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < eF {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = eF + 1
c1:
	eG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eG {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eG + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	eH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eH {
		goto a0
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eI
	if eI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a0:
	bo = bM
	eJ = b
	aU = bL
	eK = 1
	goto ci
cl:
	eX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eX {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = eX + 1
c3:
	cT = *(*int32)(unsafe.Add(a, uint32(as)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eY {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = eY + 1
c4:
	lK = m.Env.PyException_GetTraceback(m, as)
	a = m.M
	bs = as
	o = lK
	p = cT
	goto cm
cn:
	lO = m.Env.PyObject_GetAttr(m, l0, eZ)
	a = m.M
	h = lO
	goto co
cs:
	fe = m.T0[fc].(func(*base.Module, int32, int32, int32) int32)(m, at, L, fa)
	a = m.M
	if fe != 0 {
		i = fe
		goto aF
	}
	Y = 0
	goto a
cr:
	lU = m.G4
	lV = *(*int32)(unsafe.Add(a, uint32(lU)))
	m.Env.PyErr_SetObject(m, lV, fb)
	a = m.M
	Y = 0
	goto a
B:
	c0 = 0
	fM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fM {
		Y = c0
		goto a
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fN
	if fN != 0 {
		Y = c0
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	Y = c0
	goto a
ct:
	md = m.G4
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	m.Env.PyErr_SetObject(m, me, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto B
cu:
	bO = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, au, L, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	if bO == 0 {
		goto B
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	av = bO
	fn = lZ
	goto cw
cx:
	bP = *(*int32)(unsafe.Add(a, uint32(av)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fo {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = fo + 1
c5:
	fp = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fp {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fp + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	fq = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fq {
		goto a1
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fr
	if fr != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
a1:
	bt = bQ
	aV = bP
	fs = b
	ft = 1
	goto cy
cB:
	fD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fD {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fD + 1
c7:
	cX = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fE {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fE + 1
c8:
	l6 = m.Env.PyException_GetTraceback(m, aw)
	a = m.M
	bR = aw
	ax = cX
	ay = l6
	goto cC
cD:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fH
	fI = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[22])))
	cY = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[35])))
	l9 = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, l8, cY, l9)
	a = m.M
	if bv == fH {
		goto c9
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fJ {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fJ + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bv
	Z = bv
	goto aY
c9:
	fK = m.Env.PyErr_Occurred(m)
	a = m.M
	if fK == 0 {
		goto a2
	}
	ma = m.G17
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, fK, mb)
	a = m.M
	if mc != 0 {
		goto db
	}
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fL
	c2 = fL
	goto aa
a2:
	cZ = Fn2463(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cZ
	if cZ != 0 {
		Z = cZ
		goto aY
	}
	c2 = 0
	goto aa
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cZ:
	bS = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < fO {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = fO + 1
dc:
	fP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fP {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = fP + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	fQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fQ {
		goto a3
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fR
	if fR != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a3:
	bw = bT
	aW = bS
	fS = 2
	fT = b
	goto c0
de:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aB
	mY = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn2410(m, mY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2410(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn2410(m, m0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	c8 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c8
	if c8 == aB {
		bb = aB
		goto g
	}
	m1 = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[36])))
	m2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if gH == 0 {
		goto df
	}
	m3 = m.T0[gH].(func(*base.Module, int32, int32) int32)(m, f, gG)
	a = m.M
	n = m3
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	gI = 0
	if n == gI {
		bb = gI
		goto g
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m5 = m.G37
	if gJ == m5 {
		goto dh
	}
	m6 = m.G32
	if gJ != m6 {
		goto di
	}
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	gK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gK {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gK + 1
dj:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gL
	a3 = n
	c9 = gL
dk:
	gP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gP {
		goto a4
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gQ
	if gQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a4:
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = 0
	bC = m9
	bD = m8
ac:
	if c9 != 0 {
		goto dl
	}
	na = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	nb = m.G37
	gR = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if na != nb {
		goto dm
	}
	if gR <= b3 {
		goto a5
	}
	nc = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	da = *(*int32)(unsafe.Add(a, uint32(nc+b3<<2)))
	gS = *(*int32)(unsafe.Add(a, uint32(da)))
	if gS < 1073741824 {
		dc = da
		gU = gS
		goto a6
	}
	dd = da
a7:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nd + 1
	aJ = dd
dn:
	if O == 0 {
		goto ad
	}
	iy = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iy {
		goto ad
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iz
	if iz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ad:
	iA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iA {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iA + 1
do:
	iB = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[22])))
	dI = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[37])))
	oc = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, ob, dI, oc)
	a = m.M
	if bH == 0 {
		goto dp
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iC {
		a9 = bH
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = iC + 1
	a9 = bH
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	ba = m.Env.PyObject_VectorcallMethod(m, oh, b, int32(-2147483645), int32(0))
	a = m.M
	iF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iF {
		goto a9
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iG
	if iG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a9:
	iH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iH {
		goto ba
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iI
	if iI != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ba:
	iJ = 0
	if ba != 0 {
		goto dq
	}
	dJ = iJ
	dK = 0
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	bb = aJ
g:
	Fn2410(m, bb)
	a = m.M
	cj = r
	ck = 1653
	cl = aB
ae:
	dL = 0
	s = f
	k = dL
	t = cj
	u = dL
	v = g
	C = dL
	aK = ck
	D = cl
	goto c
cU:
	mn = m.Env.PyObject_GetAttr(m, N, f3)
	a = m.M
	y = mn
	goto cV
cW:
	f5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < f5 {
		goto bc
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = f6
	if f6 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bc:
	mo = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[39])))
	mp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if f8 == 0 {
		goto dr
	}
	mq = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, l0, f7)
	a = m.M
	aa = mq
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	if aa == 0 {
		bz = c3
		goto i
	}
	ms = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mt = m.G22
	if ms == mt {
		goto dt
	}
	by = y
	c4 = 0
	gd = bq
	ge = -2147483647
du:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = c4
	mu = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	if ab != 0 {
		goto dv
	}
	bz = aa
	goto i
dr:
	mr = m.Env.PyObject_GetAttr(m, l0, f7)
	a = m.M
	aa = mr
	goto ds
dt:
	bV = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(y)+8))
	f9 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f9 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f9 + 1
dw:
	ga = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ga {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ga + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	gb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gb {
		goto bd
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gc
	if gc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bd:
	by = bW
	c4 = bV
	gd = b
	ge = 2
	goto du
dv:
	gf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gf {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gf + 1
dy:
	gg = m.Env.PyObject_Vectorcall(m, by, gd, ge, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = gg
	Fn2410(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gh {
		goto be
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gi
	if gi != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gj {
		goto bf
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = gk
	if gk != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gl {
		goto bg
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = gm
	if gm != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if gg != 0 {
		goto de
	}
	mv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bz = mv
	goto i
cX:
	gn = m.G1
	Fn2460(m, gn+68488, 1646, gn+2690)
	a = m.M
	Fn2770(m, bU, b+88, b+80, b+64)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	gp = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gp {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = gp + 1
dz:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gq
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[41])))
	ac = Fn2441(m, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	if ac != 0 {
		goto dA
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c6 = mF
	c7 = gq
bh:
	b0 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a1
	Fn2410(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a1
	mN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2410(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	Fn2410(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a1
	mO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2410(m, mO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	Fn2773(m, b0, b+36, b+32, b+28)
	a = m.M
	Fn2770(m, b0, b+48, b+44, b+40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a1
	gD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gD {
		goto bi
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gE
	if gE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bi:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2774(m, b0, mP, mQ, mR)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2485(m, b0, mS, mT, mU)
	a = m.M
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a2
	gF = 1648
	goto cY
dA:
	mG = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[42])))
	mH = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if gs == 0 {
		goto dB
	}
	mI = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, ac, gr)
	a = m.M
	z = mI
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	if z != 0 {
		goto dD
	}
	bZ = 0
af:
	c6 = bZ
	c7 = 0
	goto bh
dB:
	mJ = m.Env.PyObject_GetAttr(m, ac, gr)
	a = m.M
	z = mJ
	goto dC
dD:
	gt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gt {
		goto bj
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gu
	if gu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	mK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mL = m.G22
	if mK == mL {
		goto dE
	}
	bA = 0
	bX = -2147483647
	aA = z
	bY = bq
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	a0 = Fn2447(m, aA, bY, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a0
	Fn2410(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	gz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gz {
		goto bk
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gA
	if gA != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bk:
	if a0 != 0 {
		goto dF
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c6 = 0
	c7 = mM
	goto bh
dE:
	aY = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < gv {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = gv + 1
dG:
	gw = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gw {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gw + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	c5 = 2
	gx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gx {
		bA = aY
		bX = c5
		aA = aZ
		bY = b
		goto ag
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gy
	if gy != 0 {
		bA = aY
		bX = c5
		aA = aZ
		bY = b
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	bA = aY
	bX = c5
	aA = aZ
	bY = b
	goto ag
dF:
	bB = 0
	Fn2495(m, a0, bB, bB, az)
	a = m.M
	gB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gB {
		bZ = bB
		goto af
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = gC
	if gC != 0 {
		bZ = bB
		goto af
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	bZ = bB
	goto af
df:
	m4 = m.Env.PyObject_GetAttr(m, f, gG)
	a = m.M
	n = m4
	goto dg
di:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	b2 = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	gM = 0
	if b2 == gM {
		bb = gM
		goto g
	}
	gN = 0
	m7 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(m7)+112))
	if gO == gN {
		bb = gN
		goto g
	}
	a3 = b2
	c9 = gO
	goto dk
dI:
	dJ = r
	dK = 0
	goto bb
ah:
	de = *(*int32)(unsafe.Add(a, uint32(b)+88))
	gY = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gY {
		goto bl
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = gZ
	if gZ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn2410(m, O)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	g0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < g0 {
		goto bm
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = g1
	if g1 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	nh = m.G12
	if g == nh {
		goto bn
	}
	ni = m.G11
	if g == ni {
		goto bn
	}
	nj = m.G5
	if g != nj {
		goto dJ
	}
bn:
	nk = m.G12
	g4 = base.B2i32(g == nk)
dK:
	if g4 != 0 {
		goto dL
	}
	Q = a4
dM:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b6
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[43])))
	ad = Fn2441(m, nB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad
	hw = 1661
	if ad == b6 {
		cj = Q
		ck = hw
		cl = b6
		goto ae
	}
	nC = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[44])))
	nD = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(nD)+72))
	if hy == 0 {
		goto dN
	}
	nE = m.T0[hy].(func(*base.Module, int32, int32) int32)(m, ad, hx)
	a = m.M
	A = nE
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = A
	if A == 0 {
		cj = Q
		ck = hw
		cl = b6
		goto ae
	}
	hz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hz {
		goto bo
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hA
	if hA != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bo:
	hB = 0
	aF = m.Env.PyList_New(m, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	if aF != 0 {
		goto dP
	}
	hD = 1663
	hE = 0
dQ:
	b7 = 0
	dw = b7
	dx = b7
	dy = b7
	dz = hD
	dA = hE
	dB = b7
bp:
	Fn2410(m, dy)
	a = m.M
	Fn2410(m, dB)
	a = m.M
	s = f
	k = dw
	t = Q
	u = hB
	v = g
	C = dx
	aK = dz
	D = dA
	goto c
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	goto ah
dl:
	gV = m.T0[c9].(func(*base.Module, int32) int32)(m, a3)
	a = m.M
	if gV != 0 {
		aJ = gV
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bD
	gX = m.Env.PyErr_Occurred(m)
	a = m.M
	if gX == gW {
		goto ah
	}
	ne = m.G27
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = Fn2484(m, gX, nf)
	a = m.M
	if ng != 0 {
		goto dR
	}
	bb = O
	goto g
a6:
	*(*int32)(unsafe.Add(a, uint32(dc))) = gU + 1
	dd = dc
	goto a7
dm:
	if gR <= b3 {
		goto a5
	}
	db = *(*int32)(unsafe.Add(a, uint32(a3+16+b3<<2)))
	gT = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gT {
		dd = db
		goto a7
	}
	dc = db
	gU = gT
	goto a6
dR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
bq:
	dH = 0
	s = f
	k = dH
	t = a4
	u = dH
	v = g
	C = dH
	aK = iw
	D = ix
	goto c
dJ:
	g2 = 0
	g3 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if g2 <= g3 {
		g4 = g3
		goto dK
	}
	iw = 1655
	ix = g2
	goto bq
ai:
	Fn2410(m, dF)
	a = m.M
	Fn2410(m, dE)
	a = m.M
	iw = dG
	ix = 0
	goto bq
br:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = iu
	dE = is
	dF = it
	dG = iv
	goto ai
aj:
	is = di
	it = dj
	iu = dC
	iv = dD
	goto br
bs:
	dC = 0
	dD = 1657
	goto aj
dL:
	df = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = df
	if df == 0 {
		g5 = 0
		dE = g5
		dF = g5
		dG = 1656
		goto ai
	}
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dg
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[45])))
	aC = Fn2676(m, a4, dg, nm, b+20, b+52)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	if aC == 0 {
		dE = 0
		dF = dg
		dG = 1658
		goto ai
	}
	b4 = 0
	Fn2410(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aC
	nn = *(*int32)(unsafe.Add(a, uint32(b)+92))
	no = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aD = b4
	aE = b4
	dh = nn
dS:
	np = *(*int32)(unsafe.Add(a, uint32(b)+20))
	nq = Fn2677(m, aC, np, b+24, b+80, b+56, no)
	a = m.M
	switch nq + 1 {
	case 0:
		is = aD
		it = aE
		iu = dh
		iv = 1658
		goto br
	case 1:
		goto dT
	default:
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aD == 0 {
		goto ak
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < g6 {
		goto ak
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = g7
	if g7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ak:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == 0 {
		goto al
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g8 {
		goto al
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g9
	if g9 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
al:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dk
	ha = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[22])))
	dl = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[46])))
	ns = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	bE = m.Env.X_PyDict_GetItem_KnownHash(m, nr, dl, ns)
	a = m.M
	if bE == dk {
		goto dU
	}
	hb = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hb {
		P = bE
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = hb + 1
	P = bE
bt:
	nw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	nx = m.G22
	if nw == nx {
		goto dV
	}
	hi = -2147483646
	bF = P
	a5 = 0
	hj = bq
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dj
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	a6 = Fn2447(m, bF, hj, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a6
	if a5 == 0 {
		goto am
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hk {
		goto am
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hl
	if hl != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	hm = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < hm {
		goto bu
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = hn
	if hn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bu:
	ho = 1657
	dn = 0
	if a6 == dn {
		dC = dn
		dD = ho
		goto aj
	}
	ny = m.Env.PyDict_SetItem(m, df, di, a6)
	a = m.M
	if ny != 0 {
		dC = dn
		dD = ho
		goto aj
	}
	hp = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hp {
		goto bv
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = hq
	if hq != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bv:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hr
	aD = di
	aE = dj
	dh = hr
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dh
	hs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hs {
		goto bw
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ht
	if ht != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bw:
	Fn2410(m, aE)
	a = m.M
	Fn2410(m, aD)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hu = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hu {
		goto bx
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hv
	if hv != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = nz
	goto dM
dU:
	hc = m.Env.PyErr_Occurred(m)
	a = m.M
	if hc == 0 {
		goto dX
	}
	nt = m.G17
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_GivenExceptionMatches(m, hc, nu)
	a = m.M
	if nv == 0 {
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	hd = Fn2463(m, dl)
	a = m.M
	if hd == 0 {
		goto bs
	}
	P = hd
	goto bt
dV:
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	dm = *(*int32)(unsafe.Add(a, uint32(P)+8))
	he = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < he {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = he + 1
dY:
	hf = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hf {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hf + 1
dZ:
	hg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hg {
		goto by
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hh
	if hh != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
by:
	hi = 3
	bF = dm
	a5 = b5
	hj = b
	goto dW
dN:
	nF = m.Env.PyObject_GetAttr(m, ad, hx)
	a = m.M
	A = nF
	goto dO
d0:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn2410(m, nI)
	a = m.M
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aG
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	b8 = aH
	b9 = aH
d1:
	hF = 0
	nK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	nL = Fn2677(m, aG, nK, b+20, b+84, b+60, nJ)
	a = m.M
	switch nL + 1 {
	case 0:
		dw = hF
		dx = aH
		dy = b8
		dz = hC
		dA = hF
		dB = b9
		goto bp
	case 1:
		goto d2
	default:
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Fn2410(m, b9)
	a = m.M
	dp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2410(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l0
	hG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hG {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hG + 1
d3:
	nM = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[47])))
	nN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if hI == 0 {
		goto d4
	}
	nO = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, f, hH)
	a = m.M
	j = nO
d5:
	if j == 0 {
		goto bz
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hJ {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = hJ + 1
d6:
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[48])))
	ae = Fn2441(m, nR)
	a = m.M
	if ae != 0 {
		goto d7
	}
	ce = j
	cf = aH
	cg = 1667
	ch = 0
an:
	dw = ce
	dx = cf
	dy = dp
	dz = cg
	dA = ch
	dB = ca
	goto bp
dP:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = do
	nG = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[45])))
	aG = Fn2676(m, Q, do, nH, b+24, b+52)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aG
	hC = 1669
	if aG != 0 {
		goto d0
	}
	hD = hC
	hE = do
	goto dQ
bA:
	ir = 0
	ce = ir
	cf = ip
	cg = iq
	ch = ir
	goto an
bz:
	ip = aH
	iq = 1667
	goto bA
d2:
	h0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < h0 {
		goto bB
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = h1
	if h1 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bB:
	Fn2410(m, b8)
	a = m.M
	Fn2410(m, b9)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n3 = m.G22
	if n2 == n3 {
		goto d8
	}
	ds = 0
	h6 = -2147483646
	bG = A
	h7 = b | eV
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	n4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	if af == 0 {
		goto ea
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < h8 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = h8 + 1
eb:
	h9 = m.Env.PyObject_Vectorcall(m, bG, h7, h6, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h9
	Fn2410(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ia {
		goto bC
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ib
	if ib != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ic {
		goto bD
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = id
	if id != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ie {
		goto bE
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = ig
	if ig != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if h9 != 0 {
		goto ec
	}
ea:
	cj = Q
	ck = 1661
	cl = 0
	goto ae
d4:
	nP = m.Env.PyObject_GetAttr(m, f, hH)
	a = m.M
	j = nP
	goto d5
d7:
	nS = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[49])))
	nT = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if hL == 0 {
		goto ed
	}
	nU = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, ae, hK)
	a = m.M
	a7 = nU
ee:
	if a7 != 0 {
		goto ef
	}
	ce = j
	cf = aH
	cg = 1667
	ch = ae
	goto an
ed:
	nV = m.Env.PyObject_GetAttr(m, ae, hK)
	a = m.M
	a7 = nV
	goto ee
ef:
	hM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hM {
		goto bF
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hN
	if hN != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	a8 = m.Env.PyObject_VectorcallMethod(m, nX, b, int32(-2147483645), int32(0))
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hO {
		goto bG
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hP
	if hP != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bG:
	hQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < hQ {
		goto bH
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = hR
	if hR != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bH:
	hS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hS {
		goto bI
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hT
	if hT != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bI:
	if a8 == 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	nY = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[50])))
	if aI != 0 {
		goto eg
	}
	hZ = a8
eh:
	ip = hZ
	iq = 1664
	goto bA
ei:
	n1 = Fn2794(m, aF, dq)
	a = m.M
	if n1 == 0 {
		goto ej
	}
	dr = 0
	ce = dr
	cf = dr
	cg = 1663
	ch = dr
	goto an
eg:
	hU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hU {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hU + 1
ek:
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[51])))
	dq = m.Env.PyObject_VectorcallMethod(m, n0, b, int32(-2147483645), aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dq
	Fn2410(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hV {
		goto bJ
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hW
	if hW != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bJ:
	hX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hX {
		goto bK
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hY
	if hY != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bK:
	if dq != 0 {
		goto ei
	}
	hZ = 0
	goto eh
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	b8 = dp
	b9 = ca
	goto d1
d8:
	cb = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(A)+8))
	h2 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < h2 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = h2 + 1
el:
	h3 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < h3 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = h3 + 1
em:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cc
	h4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < h4 {
		goto bL
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = h5
	if h5 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bL:
	ds = cb
	h6 = 3
	bG = cc
	h7 = b
	goto d9
ec:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ih
	n5 = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[29])))
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(n6)+72))
	if ij == ih {
		goto en
	}
	n7 = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, l0, ii)
	a = m.M
	B = n7
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	ik = 1673
	if B != 0 {
		goto ep
	}
	dt = 0
	s = f
	k = dt
	t = Q
	u = cd
	v = g
	C = dt
	aK = ik
	D = dt
	goto c
en:
	n8 = m.Env.PyObject_GetAttr(m, l0, ii)
	a = m.M
	B = n8
	goto eo
ep:
	il = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < il {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = il + 1
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	du = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[52])))
	dv = m.Env.PyObject_VectorcallMethod(m, oa, b, int32(-2147483646), du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dv
	Fn2410(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = du
	im = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < im {
		goto bM
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = in
	if in != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if dv == 0 {
		io = 0
		s = f
		k = io
		t = Q
		u = cd
		v = g
		C = du
		aK = ik
		D = io
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cu = dv
	bd = f
	be = Q
	bf = cd
	bg = g
	goto cF
bN:
	goto dI
dp:
	iD = m.Env.PyErr_Occurred(m)
	a = m.M
	if iD == 0 {
		goto er
	}
	od = m.G17
	oe = *(*int32)(unsafe.Add(a, uint32(od)))
	of = m.Env.PyErr_GivenExceptionMatches(m, iD, oe)
	a = m.M
	if of == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
er:
	iE = Fn2463(m, dI)
	a = m.M
	if iE == 0 {
		goto bN
	}
	a9 = iE
	goto a8
dq:
	oi = m.Env.PyDict_SetItem(m, c8, aJ, ba)
	a = m.M
	if oi != 0 {
		dJ = iJ
		dK = ba
		goto bb
	}
	ci = 0
	iK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iK {
		O = aJ
		bC = ci
		bD = ci
		goto ac
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iL
	if iL != 0 {
		O = aJ
		bC = 0
		bD = ci
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	O = aJ
	bC = 0
	bD = ci
	goto ac
cQ:
	Fn2410(m, dN)
	a = m.M
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	Fn2410(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ct
	Fn2410(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ct
	Fn2774(m, bu, ax, bR, ay)
	a = m.M
	Fn2410(m, p)
	a = m.M
	Fn2410(m, bs)
	a = m.M
	Fn2410(m, o)
	a = m.M
	oq = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[32])))
	or = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jo = *(*int32)(unsafe.Add(a, uint32(or)+64))
	if jo != 0 {
		goto es
	}
	os = m.Env.PyObject_Call(m, c, jn, int32(0))
	a = m.M
	aL = os
ao:
	jq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jq {
		goto bO
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jr
	if jr != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bO:
	oz = m.G5
	if aL == 0 {
		ag = s
		ah = t
		ai = u
		aj = ao
		ak = e
		al = oz
		am = v
		goto b
	}
	js = *(*int32)(unsafe.Add(a, uint32(aL)))
	oA = m.G5
	if 1073741823 < js {
		aN = s
		aO = t
		aP = u
		aQ = oA
		aR = v
		goto e
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jt
	ju = m.G5
	if jt != 0 {
		aN = s
		aO = t
		aP = u
		aQ = ju
		aR = v
		goto e
	}
	kz = s
	kA = t
	kB = u
	kC = ju
	kD = v
	kE = aL
	goto aN
cO:
	on = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	dQ = on
	goto cP
es:
	ot = m.G1
	ou = m.Env.Py_EnterRecursiveCall(m, ot+8445)
	a = m.M
	if ou != 0 {
		aL = ct
		goto ao
	}
	jp = m.T0[jo].(func(*base.Module, int32, int32, int32) int32)(m, c, jn, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if jp != 0 {
		aL = jp
		goto ao
	}
	ov = m.Env.PyErr_Occurred(m)
	a = m.M
	if ov != 0 {
		goto et
	}
	ow = m.G1
	ox = m.G18
	oy = *(*int32)(unsafe.Add(a, uint32(ox)))
	m.Env.PyErr_SetString(m, oy, ow+40250)
	a = m.M
et:
	aL = 0
	goto ao
cM:
	if bh == 0 {
		goto ap
	}
	kj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kj {
		goto ap
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kk
	if kk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ap:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kl
	if bi == kl {
		goto aq
	}
	km = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < km {
		goto aq
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kn
	if kn != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
aq:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ko
	if bj == ko {
		goto ar
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < kp {
		goto ar
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kq
	if kq != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ar:
	kr = *(*int32)(unsafe.Add(a, uint32(br)+92))
	cF = *(*int32)(unsafe.Add(a, uint32(kr)))
	*(*int32)(unsafe.Add(a, uint32(kr))) = bs
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ks
	if cF == ks {
		goto as
	}
	kt = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kt {
		goto as
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = ku
	if ku != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
as:
	if p == 0 {
		goto at
	}
	kv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kv {
		goto at
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kw
	if kw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	if o == 0 {
		aN = F
		aO = G
		aP = H
		aQ = I
		aR = J
		goto e
	}
	kx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kx {
		aN = F
		aO = G
		aP = H
		aQ = I
		aR = J
		goto e
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ky
	if ky != 0 {
		aN = F
		aO = G
		aP = H
		aQ = I
		aR = J
		goto e
	}
	kz = F
	kA = G
	kB = H
	kC = I
	kD = J
	kE = o
	goto aN
cJ:
	oI = m.G1
	oJ = m.Env.Py_EnterRecursiveCall(m, oI+8445)
	a = m.M
	if oJ != 0 {
		goto bP
	}
	j4 = m.T0[j3].(func(*base.Module, int32, int32, int32) int32)(m, c, aM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if j4 != 0 {
		w = j4
		goto aO
	}
	oK = m.Env.PyErr_Occurred(m)
	a = m.M
	if oK != 0 {
		goto bP
	}
	oL = m.G1
	oM = m.G18
	oN = *(*int32)(unsafe.Add(a, uint32(oM)))
	m.Env.PyErr_SetString(m, oN, oL+40250)
	a = m.M
bP:
	w = 0
	goto aO
cK:
	oS = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	dS = oS
	goto cL
}
func Fn4871(m *base.Module, l0 int32) int32 {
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
	dJ = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[53]))) = l0
	ca = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[54]))) = ca
	cO = 0
	if ca != 0 {
		goto br
	}
	p = b
	q = cO
	r = 1
b:
	rQ = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[53])))
	if kh == 0 {
		goto bs
	}
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[54])))
	if q^1|base.B2i32(rS == 0) != 0 {
		cN = kh
		goto bt
	}
	dG = m.G1
	Fn4889(m, dG+44828, r, dG+2245)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[53])))
	if ki == 0 {
		ac = p
		goto g
	}
	cN = ki
bt:
	rT = m.G1
	*(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[53]))) = 0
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
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[53])))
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
	m.Env.PyErr_SetString(m, kq, ko+102992)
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
	dO = m.Env.PyImport_AddModuleRef(m, dN+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[55]))) = dO
	if dO == 0 {
		p = b
		q = cO
		r = 1
		goto b
	}
	dP = m.G1
	dQ = m.Env.PyImport_AddModuleRef(m, dP+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[56]))) = dQ
	if dQ == 0 {
		p = b
		q = cO
		r = 1
		goto b
	}
	dR = 0
	cP = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[53])))
	ks = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[55])))
	kt = m.Env.PyObject_SetAttrString(m, kr, cP+79008, ks)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cR + 44833
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cR + 43003
	dT = b + 48
	kv = m.Env.PyOS_snprintf(m, dT, int32(200), cR+57353, b+dS)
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
	*(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[57]))) = dW
	if dW == 0 {
		p = b
		q = dV
		r = 1
		goto b
	}
	dX = 0
	dY = m.G1
	dZ = m.Env.PyBytes_FromStringAndSize(m, dY+104795, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[58]))) = dZ
	if dZ == 0 {
		p = b
		q = dX
		r = 1
		goto b
	}
	d0 = 0
	d1 = m.G1
	d2 = m.Env.PyUnicode_FromStringAndSize(m, d1+104795, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[59]))) = d2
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
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(ky+352000+cU))))
	aI = d4
	cb = kz | 65280
	ah = cU + 1
bz:
	if cb&1 == 0 {
		goto bA
	}
	kA = m.G1
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(kA+352000+ah))))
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
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(kF+351280+cf))))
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
	d7 = kC + 352000 + ah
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
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(kD+352000+ah+2))))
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
	m.Env.PyErr_SetString(m, rP, rN+56996)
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
	*(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[60]))) = ef
	if ef == 0 {
		goto j
	}
	kK = m.G1
	eg = m.Env.PyBytes_FromStringAndSize(m, bv+7, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[61]))) = eg
	if eg == 0 {
		goto j
	}
	kL = m.G1
	eh = m.Env.PyBytes_FromStringAndSize(m, bv+12, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[62]))) = eh
	if eh == 0 {
		goto j
	}
	kM = m.G1
	ei = m.Env.PyBytes_FromStringAndSize(m, bv+19, int32(132))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[63]))) = ei
	if ei == 0 {
		goto j
	}
	kN = m.G1
	ej = m.Env.PyBytes_FromStringAndSize(m, bv+151, int32(61))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[64]))) = ej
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
	kP = *(*int32)(unsafe.Add(a, uint32(kO+832628+c2)))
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
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[65]))) = ep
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
	es = Fn4872(m, 0, er+711328, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[66]))) = es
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
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(kI+832628+cf+156))) = ch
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
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[67])))
	if kZ == 0 {
		goto bN
	}
	c3 = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[53])))
	k1 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[68])))
	k2 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[69])))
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
	k5 = m.Env.PyDict_GetItemString(m, c4, k4+44833)
	a = m.M
	if k5 != 0 {
		goto bO
	}
	ew = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[53])))
	k7 = m.Env.PyDict_SetItemString(m, c4, ew+44833, k6)
	a = m.M
	if k7 < 0 {
		goto d
	}
bO:
	B = m.G1
	ci = m.G10
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[70]))) = ci
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[71]))) = ci
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[72]))) = ci
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73]))) = ci
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[74]))) = B + 833484
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75]))) = B + 833336
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[76]))) = B + 833284
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[77]))) = B + 833252
	k8 = Fn4873(m)
	a = m.M
	if k8 < 0 {
		goto d
	}
	k9 = Fn4874(m)
	a = m.M
	if k9 < 0 {
		goto d
	}
	la = Fn4875(m)
	a = m.M
	if la < 0 {
		goto d
	}
	lb = Fn4876(m)
	a = m.M
	if lb < 0 {
		goto d
	}
	N = 1
	bx = 0
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[78])))
	aJ = Fn4877(m, ld, bx, bx, bx, bx)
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
	le = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[54])))
	lf = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[78])))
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
	lh = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lh
	c5 = 0
	li = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[80])))
	ai = Fn4877(m, li, b+48, 1, c5, c5)
	a = m.M
	if ai == 0 {
		p = b
		q = 1
		r = 6
		goto b
	}
	eB = 6
	lj = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[79])))
	aK = Fn4878(m, ai, eC)
	a = m.M
	if aK == 0 {
		cy = ai
		cz = eB
		cA = c5
		goto m
	}
	eD = 0
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[54])))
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
	ln = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ln
	c6 = 0
	lo = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[82])))
	aj = Fn4877(m, lo, b+48, 1, c6, c6)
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
	eK = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[81])))
	aL = Fn4878(m, aj, eK)
	a = m.M
	if aL == 0 {
		cy = aj
		cz = eJ
		cA = c6
		goto m
	}
	eL = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[54])))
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
	lt = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lv
	r0 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = r0
	lw = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ly
	eQ = 8
	lz = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[90])))
	eR = 0
	aM = Fn4877(m, lz, b+48, eQ, eR, eR)
	a = m.M
	if aM == 0 {
		p = b
		q = 1
		r = eQ
		goto b
	}
	ak = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lA
	lB = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lC
	r1 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = r1
	lD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lF
	c7 = 0
bT:
	eS = *(*int32)(unsafe.Add(a, uint32(b+48+c7)))
	aN = Fn4878(m, aM, eS)
	a = m.M
	if aN == 0 {
		goto R
	}
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[54])))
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
	lJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lL
	c8 = 0
	lM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[94])))
	y = Fn4877(m, lM, b+48, 3, c8, c8)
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
	mv = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[96])))
	fN = 1
	mx = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[97])))
	ap = Fn4877(m, mw, b+48, fN, mx, fN)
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
	eY = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[93])))
	eZ = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[92])))
	aO = 10
	e0 = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[91])))
	aP = Fn4878(m, y, e0)
	a = m.M
	if aP == 0 {
		cy = y
		cz = aO
		cA = c8
		goto m
	}
	e1 = 0
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[54])))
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
	aQ = Fn4878(m, y, eZ)
	a = m.M
	if aQ == 0 {
		R = y
		S = aO
		goto e
	}
	e4 = 0
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[54])))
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
	aR = Fn4878(m, y, eY)
	a = m.M
	if aR == 0 {
		R = y
		S = aO
		goto e
	}
	e7 = 0
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[54])))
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
	lW = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[99])))
	fc = 1
	lY = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[100])))
	al = Fn4877(m, lX, b+48, fc, lY, fc)
	a = m.M
	if al == 0 {
		p = b
		q = 1
		r = 12
		goto b
	}
	fd = 12
	lZ = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[98])))
	aS = Fn4878(m, al, fe)
	a = m.M
	if aS == 0 {
		R = al
		S = fd
		goto e
	}
	ff = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[54])))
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
	l4 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[102])))
	fk = 1
	l6 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[103])))
	am = Fn4877(m, l5, b+48, fk, l6, fk)
	a = m.M
	if am == 0 {
		p = b
		q = 1
		r = 13
		goto b
	}
	fl = 13
	l7 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[101])))
	aT = Fn4878(m, am, fm)
	a = m.M
	if aT == 0 {
		R = am
		S = fl
		goto e
	}
	fn = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[54])))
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
	mb = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[105])))
	fs = 1
	md = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[106])))
	an = Fn4877(m, mc, b+48, fs, md, fs)
	a = m.M
	if an == 0 {
		p = b
		q = 1
		r = 14
		goto b
	}
	ft = 14
	me = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[104])))
	aU = Fn4878(m, an, fu)
	a = m.M
	if aU == 0 {
		R = an
		S = ft
		goto e
	}
	fv = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[54])))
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
	mi = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[78])))
	fA = 1
	mk = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[108])))
	ao = Fn4877(m, mj, b+48, fA, mk, fA)
	a = m.M
	if ao == 0 {
		p = b
		q = 1
		r = 15
		goto b
	}
	fB = 15
	ml = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[107])))
	aV = Fn4878(m, ao, fC)
	a = m.M
	if aV == 0 {
		R = ao
		S = fB
		goto e
	}
	fD = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[54])))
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
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[83])))
	O = Fn4879(m, mq)
	a = m.M
	if O == 0 {
		p = b
		q = 1
		r = 17
		goto b
	}
	mr = m.G12
	if O == mr {
		goto ai
	}
	ms = m.G11
	if O == ms {
		goto ai
	}
	mt = m.G5
	if O != mt {
		goto bW
	}
ai:
	mu = m.G12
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
	mN = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[54])))
	mO = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[109])))
	mP = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[110])))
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
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[95])))
	aW = Fn4878(m, ap, mz)
	a = m.M
	if aW == 0 {
		R = ap
		S = fO
		goto e
	}
	fP = 0
	fQ = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[54])))
	mB = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[111])))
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
	mD = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[114])))
	mG = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[115])))
	P = Fn4877(m, mF, b+48, 2, mG, 1)
	a = m.M
	if P == 0 {
		p = b
		q = 1
		r = 19
		goto b
	}
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[113])))
	cl = 19
	fX = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[112])))
	aX = Fn4878(m, P, fX)
	a = m.M
	if aX == 0 {
		R = P
		S = cl
		goto e
	}
	fY = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[54])))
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
	aY = Fn4878(m, P, fW)
	a = m.M
	if aY == 0 {
		R = P
		S = cl
		goto e
	}
	f1 = 0
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[54])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[87])))
	ae = Fn4879(m, mS)
	a = m.M
	if ae == 0 {
		p = b
		q = 1
		r = 24
		goto b
	}
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[116])))
	cm = 0
	dg = 24
	mV = m.G37
	aZ = Fn4880(m, mV, mU)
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
	mX = m.G46
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mX
	mY = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mY
	mZ = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mZ
	m0 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m0
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[117])))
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
	a1 = Fn4880(m, ae, a0)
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
	m3 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[54])))
	m4 = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[116])))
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
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[116])))
	a2 = Fn4879(m, m7)
	a = m.M
	if a2 == 0 {
		p = b
		q = 1
		r = 25
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	m8 = m.G25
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
	m9 = m.G10
	a4 = Fn4880(m, m9, a3)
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
	na = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[54])))
	nb = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[117])))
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
	ne = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[79])))
	Q = Fn4879(m, ne)
	a = m.M
	if Q == 0 {
		p = b
		q = 1
		r = 27
		goto b
	}
	gn = 27
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[84])))
	a5 = Fn4879(m, ng)
	a = m.M
	if a5 == 0 {
		dz = gn
		dA = Q
		dB = co
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a5
	aq = Fn4881(m, b+48, 1)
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
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[84])))
	a6 = Fn4879(m, ni)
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
	a8 = Fn4880(m, Q, a7)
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
	nj = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[54])))
	nk = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[118])))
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
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[79])))
	af = Fn4879(m, nn)
	a = m.M
	if af == 0 {
		p = b
		q = 1
		r = 29
		goto b
	}
	gD = 29
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[117])))
	a9 = Fn4879(m, np)
	a = m.M
	if a9 == 0 {
		cv = gD
		cw = cp
		cx = af
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a9
	ba = Fn4881(m, b+48, 1)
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
	z = Fn4880(m, af, bb)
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
	ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[79])))
	C = Fn4879(m, ns)
	a = m.M
	if C == cq {
		jJ = dj
		jK = cq
		jL = z
		goto ar
	}
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[117])))
	ag = Fn4879(m, nu)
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
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[84])))
	bc = Fn4879(m, nw)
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
	bd = Fn4880(m, nx, bc)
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
	be = Fn4881(m, b+48, 2)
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
	bg = Fn4880(m, C, bf)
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
	bh = Fn4882(m, z, bg)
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
	nz = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[54])))
	nA = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[119])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[85])))
	bi = Fn4879(m, nD)
	a = m.M
	if bi == 0 {
		p = b
		q = 1
		r = 31
		goto b
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[120])))
	bj = Fn4880(m, bi, nF)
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
	nG = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[54])))
	nH = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[121])))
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
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[91])))
	bk = Fn4879(m, nK)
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
	d = Fn4883(m, s)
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
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[122])))
	nN = m.G11
	nO = m.Env.PyDict_SetItem(m, e, nM, nN)
	a = m.M
	if nO < 0 {
		t = e
		u = o
		v = s
		w = d
		goto c
	}
	n = Fn4884(m, d, e)
	a = m.M
	if n == 0 {
		t = e
		u = o
		v = s
		w = d
		goto c
	}
	dl = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[123])))
	nP = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[124])))
	nQ = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[125])))
	g = Fn4885(m, n, d, hi, hi, e, nP, nQ)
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
	nS = m.Env.PyDict_SetItemString(m, g, nR+79956, s)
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
	nT = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[126])))
	nU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[127])))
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
	nW = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[128])))
	nX = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[129])))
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
	nZ = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[130])))
	n0 = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[131])))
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
	n2 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[132])))
	n3 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[133])))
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
	n5 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[134])))
	n6 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[133])))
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
	n8 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[135])))
	n9 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[133])))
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
	ob = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[136])))
	oc = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[137])))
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
	oe = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[138])))
	of = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[139])))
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
	oh = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[140])))
	oi = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[141])))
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
	ok = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[142])))
	ol = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[133])))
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
	on = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[143])))
	oo = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[133])))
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
	oq = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[144])))
	or = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[133])))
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
	ot = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[145])))
	ou = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[133])))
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
	ow = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[146])))
	ox = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[133])))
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
	oz = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[147])))
	oA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[133])))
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
	oC = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[148])))
	oD = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[133])))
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
	oF = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[149])))
	oG = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[150])))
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
	oI = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[151])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[152])))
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
	oL = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[153])))
	oM = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[133])))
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
	oO = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[154])))
	oP = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[155])))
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
	oR = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[156])))
	oS = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[157])))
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
	oU = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[158])))
	oV = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[133])))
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
	oX = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[159])))
	oY = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[160])))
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
	o0 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[161])))
	o1 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[162])))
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
	o3 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[163])))
	o4 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[164])))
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
	o6 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[165])))
	o7 = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[166])))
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
	o9 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[167])))
	pa = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[168])))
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
	pc = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[169])))
	pd = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[168])))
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
	pf = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[170])))
	pg = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[171])))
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
	pi = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[172])))
	pj = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[133])))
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
	pl = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[173])))
	pm = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[133])))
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
	po = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[174])))
	pp = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[175])))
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
	pr = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[176])))
	ps = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[133])))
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
	pu = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[177])))
	pv = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[133])))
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
	px = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[178])))
	py = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[179])))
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
	pA = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[180])))
	pB = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[181])))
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
	pD = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[182])))
	pE = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[133])))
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
	pG = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[183])))
	pH = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[184])))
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
	pJ = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[185])))
	pK = *(*int32)(unsafe.Add(a, uint32(hX)+uint32(_consts[133])))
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
	pM = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[186])))
	pN = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[187])))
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
	pP = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[188])))
	pQ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[133])))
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
	pS = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[189])))
	pT = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[133])))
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
	pV = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[190])))
	pW = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[191])))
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
	pY = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[192])))
	pZ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[133])))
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
	p1 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[193])))
	p2 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[133])))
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
	p4 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[194])))
	p5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[133])))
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
	p7 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[195])))
	p8 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[133])))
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
	qa = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[196])))
	qb = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[133])))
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
	qe = m.G10
	qf = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[197])))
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
	qj = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[123])))
	ar = Fn4886(m, n, qj, d, g, e)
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
	ql = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[54])))
	qm = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[123])))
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
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[198])))
	bl = Fn4879(m, qp)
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
	qr = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qr
	as = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[200])))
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
	qs = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[54])))
	qt = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[199])))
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
	qw = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[89])))
	T = Fn4879(m, qw)
	a = m.M
	if T == 0 {
		goto as
	}
	iz = 1219
	qx = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[93])))
	by = Fn4879(m, qy)
	a = m.M
	if by == 0 {
		goto at
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cs
	qz = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qA
	at = Fn4887(m, by, b+52, -2147483647, cs)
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
	qB = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[202])))
	qC = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[123])))
	qD = m.Env.PyDict_SetItem(m, U, qB, qC)
	a = m.M
	if qD < iC {
		du = iC
		goto v
	}
	iE = 0
	iF = m.G1
	qE = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[203])))
	qF = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[204])))
	qG = m.Env.PyDict_SetItem(m, U, qE, qF)
	a = m.M
	if qG < iE {
		du = iE
		goto v
	}
	dn = 0
	bz = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[205])))
	qI = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[124])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[54])))
	qK = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[206])))
	au = Fn4888(m, bz+711264, qH, dn, qI, qJ, qK)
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
	bB = Fn4887(m, at, b+52, -2147483647, iG)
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
	bn = Fn4887(m, T, b+52, -2147483647, iL)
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
	qM = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[54])))
	qN = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[205])))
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
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[89])))
	V = Fn4879(m, qQ)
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
	qR = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[202])))
	qS = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[123])))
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
	qU = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[203])))
	qV = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[204])))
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
	qX = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[205])))
	qY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[124])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[54])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[207])))
	av = Fn4888(m, bC+711280, qX, do, qY, qZ, q0)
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
	bo = Fn4887(m, V, b+52, -2147483647, iY)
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
	q2 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[54])))
	q3 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[205])))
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
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[89])))
	aw = Fn4879(m, q6)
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
	q7 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[202])))
	q8 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[208])))
	q9 = m.Env.PyDict_SetItem(m, W, q7, q8)
	a = m.M
	if q9 < i7 {
		dt = i7
		goto w
	}
	i9 = 0
	ja = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[203])))
	rb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[204])))
	rc = m.Env.PyDict_SetItem(m, W, ra, rb)
	a = m.M
	if rc < i9 {
		dt = i9
		goto w
	}
	dp = 0
	bE = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[205])))
	re = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[124])))
	rf = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[54])))
	rg = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[209])))
	ax = Fn4888(m, bE+711296, rd, dp, re, rf, rg)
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
	bp = Fn4887(m, aw, b+52, -2147483647, jb)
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
	ri = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[54])))
	rj = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[205])))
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
	rl = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[202])))
	rm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[210])))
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
	ro = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[211])))
	rp = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[84])))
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
	rr = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[203])))
	rs = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[204])))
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
	ru = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[205])))
	rv = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[124])))
	rw = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[54])))
	rx = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[212])))
	X = Fn4888(m, bG+711312, ru, dq, rv, rw, rx)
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
	dr = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[213])))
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
	rA = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[54])))
	rB = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[205])))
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
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[98])))
	bq = Fn4879(m, rE)
	a = m.M
	if bq == 0 {
		goto bk
	}
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[68])))
	bI = Fn4879(m, rG)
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
	br = Fn4887(m, bq, b+52, -2147483647, jv)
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
	rH = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[54])))
	rI = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[214])))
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
	rK = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[54])))
	rL = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[215])))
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
	m.Env.PyErr_SetString(m, rX, rV+44828)
	a = m.M
	ac = p
	goto g
bu:
	kl = 0
	goto bv
}
func Fn6091(m *base.Module, l0 int32) int32 {
	a := m.M
	var kp, p, kq, dh, kr, ks, kt, di, dj, bU, cc, dk, dl, dm, dn, do int32
	var dp, cd, ku, kv, kw, kx, ce, dq, cf, dr, ky, ds, cg, kz, dt, kA int32
	var du, dv, dw, dx, dy, dz, dA, ch, Y, bx, dB, dC, ci, kB, kC, aZ int32
	var bV, aD, kD, kE, dD, dE, kF, dF, dG, cj, by, kG, kH, ck, bW, cl int32
	var cm, bX, bY, cn, bZ, co, cp, kI, dH, dI, b0, kJ, b1, dJ, dK, kK int32
	var dL, dM, kL, aE, dN, kM, dO, kN, dP, kO, dQ, kP, dR, kQ, dS, kR int32
	var dT, dU, dV, cq, kS, kT, kU, dW, kV, kW, dX, bz, dY, dZ, d0, d1 int32
	var kX, kY, d2, kZ, k0, k1, k2, cr, k3, k4, k5, k6, cs, k7, k8, d3 int32
	var k9, la, ap, ct, lb, lc, ld, d4, le, aw, lf, aF, d5, lg, d6, a0 int32
	var d7, lh, li, lj, d8, d9, ea, eb, b2, lk, ll, lm, Q, b3, ec, ed int32
	var ee, ax, ef, a1, eg, ln, lo, lp, eh, ei, a2, ej, lq, lr, ls, ek int32
	var el, a3, em, lt, lu, lv, en, eo, a4, ep, lw, lx, ly, eq, er, es int32
	var et, cu, lz, lA, Z, cv, eu, ev, a5, ew, a6, ex, lB, lC, lD, ey int32
	var ez, a7, eA, lE, lF, lG, eB, eC, a8, eD, lH, lI, lJ, eE, eF, eG int32
	var eH, eI, lK, lL, aG, eJ, lM, eK, a9, eL, lN, lO, lP, eM, eN, eO int32
	var eP, eQ, lQ, lR, aH, eR, lS, eS, ba, eT, lT, lU, lV, eU, eV, eW int32
	var eX, cw, lW, lX, lY, lZ, cx, l1, l2, l3, l4, l5, l6, bb, cy, eY int32
	var K, eZ, e0, e1, L, cz, e2, e3, W, ay, cA, e4, l7, l8, R, cB int32
	var e5, l9, ma, e6, e7, ab, e8, e9, mb, mc, md, fa, fb, me, mf, mg int32
	var mh, mi, mj, fc, mk, ml, fd, fe, ff, fg, mm, mn, aI, mo, fh, fi int32
	var mp, mq, mr, fj, fk, fl, fm, fn, fo, fp, fq, ms, mt, bc, mu, mv int32
	var bd, cC, fr, fs, b4, ft, mw, mx, my, fu, fv, mz, mA, be, fw, N int32
	var fx, fy, fz, S, cD, fA, fB, aa, fC, b5, cE, fD, mB, mC, V, fE int32
	var mD, mE, fF, fG, X, fH, fI, mF, mG, mH, fJ, fK, mI, mJ, mK, fL int32
	var fM, mL, mM, mN, fN, fO, mO, mP, mQ, fP, fQ, mR, mS, mT, fR, fS int32
	var mU, mV, mW, cF, fT, mX, mY, mZ, bA, m0, m1, m2, m3, aq, m4, bB int32
	var m5, m6, m7, fU, m8, m9, fV, fW, fX, fY, na, nb, aJ, nc, fZ, f0 int32
	var nd, ne, nf, f1, f2, f3, f4, f5, f6, f7, f8, ng, nh, bf, O, f9 int32
	var ga, gb, gc, b6, w, gd, ge, gf, cG, y, cH, gg, ni, nj, q, cI int32
	var cJ, cK, cL, cM, gh, gi, nk, nl, gj, gk, ar, gl, gm, gn, nm, nn int32
	var no, np, nq, nr, gp, ns, nt, gq, gr, gs, gt, ac, gu, cN, gv, nu int32
	var nv, nw, cO, gw, nx, ny, nz, bC, nA, nB, nC, nD, as, nE, bD, nF int32
	var nG, nH, gx, nI, nJ, gy, gz, gA, gB, b7, ad, gC, gD, nK, nL, nM int32
	var cP, gE, nN, nO, nP, bE, nQ, nR, nS, nT, at, nU, bF, nV, nW, nX int32
	var gF, nY, nZ, gG, gH, gI, gJ, ae, gK, cQ, gL, n0, n1, n2, cR, gM int32
	var n3, n4, n5, bG, n6, n7, n8, n9, au, oa, bH, ob, oc, od, gN, oe int32
	var of, gO, gP, gQ, gR, gS, og, oh, aK, oi, gT, gU, oj, ok, ol, gV int32
	var gW, gX, gY, gZ, g0, g1, g2, om, on, aL, g3, cS, oo, op, bg, P int32
	var g4, g5, g6, g7, g8, t, g9, ha, hb, x, hc, cT, hd, oq, or, u int32
	var he, os, ot, hf, hg, av, v, hh, ou, ov, ow, ox, hi, oy, oz, oA int32
	var oB, hj, oC, oD, oE, oF, hk, oG, oH, oI, oJ, hl, oK, oL, oM, oN int32
	var hm, oO, oP, oQ, oR, cU, oS, oT, oU, oV, E, hn, aj, ho, oW, oX int32
	var oY, hp, hq, oZ, o0, o1, hr, hs, o2, o3, o4, ht, hu, o5, o6, o7 int32
	var hv, hw, o8, o9, pa, hx, hy, pb, pc, pd, hz, hA, pe, pf, pg, hB int32
	var hC, ph, pi, pj, hD, pk, pl, pm, bI, pn, po, pp, pq, ak, pr, hE int32
	var hF, hG, hH, hI, hJ, ps, pt, pu, hK, pv, pw, hL, hM, hN, hO, px int32
	var py, aM, hP, pz, hQ, hR, pA, pB, pC, hS, hT, hU, hV, hW, hX, hY int32
	var hZ, pD, pE, aN, h0, cV, pF, pG, bh, T, h1, h2, h3, h4, h5, z int32
	var h6, h7, h8, F, cW, h9, pH, pI, A, ia, pJ, pK, ib, ic, az, B int32
	var id, ie, pL, pM, pN, pO, ig, pP, pQ, pR, pS, ih, pT, pU, pV, pW int32
	var ii, pX, pY, pZ, p0, ij, p1, p2, p3, p4, cX, p5, p6, p7, p8, I int32
	var ik, aA, il, p9, qa, qb, im, in, qc, qd, qe, io, ip, qf, qg, qh int32
	var iq, ir, qi, qj, qk, is, it, ql, qm, qn, iu, iv, qo, qp, qq, iw int32
	var ix, qr, qs, qt, iy, qu, qv, qw, bJ, qx, qy, qz, qA, al, qB, iz int32
	var iA, iB, iC, iD, iE, qC, qD, qE, iF, qF, qG, iG, iH, iI, iJ, qH int32
	var qI, aO, iK, qJ, iL, iM, qK, qL, qM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, iV, iW, cY, qN, qO, qP, qQ, qR, qS, aP, iX, cZ, qT, qU, bi int32
	var U, iY, iZ, i0, i1, i2, C, i3, i4, G, c0, i5, qV, qW, D, i6 int32
	var i7, qX, qY, i8, i9, aQ, H, ja, qZ, q0, q1, q2, jb, q3, q4, q5 int32
	var q6, jc, q7, q8, q9, ra, jd, rb, rc, rd, re, c1, rf, rg, rh, ri int32
	var J, je, aB, jf, rj, rk, rl, jg, jh, rm, rn, ro, ji, jj, rp, rq int32
	var rr, jk, jl, rs, rt, ru, jm, jn, rv, rw, rx, jo, jp, ry, rz, rA int32
	var jq, rB, rC, rD, bK, rE, rF, rG, rH, am, rI, jr, js, jt, ju, jv int32
	var jw, rJ, rK, rL, jx, rM, rN, jy, jz, jA, jB, rO, rP, aR, jC, rQ int32
	var jD, jE, rR, rS, rT, jF, jG, jH, jI, jJ, jK, jL, jM, bj, jN, jO int32
	var rU, rV, rW, jP, jQ, jR, c2, c3, c4, aS, aT, aU, aV, jS, bk, bl int32
	var bm, bn, jT, aC, c5, c6, c7, c8, c9, af, ag, ah, ai, da, an, ao int32
	var b8, b9, ca, jU, jV, jW, jX, jY, jZ, j0, c, d, e, f, b, g int32
	var h, j1, j2, i, j, k, l, n, o, j3, j4, bL, bM, bN, bO, bP int32
	var bo, bp, bq, br, bs, j5, j6, bQ, bR, bS, bT, bt, bu, bv, bw, j7 int32
	var j8, aW, aX, aY, j9, ka, kb, kc, kd, db, dc, ke, kf, rX, rY, rZ int32
	var dd, de, kg, kh, ki, kj, r, s, r0, kk, r1, r2, df, kl, cb, r3 int32
	var km, kn, r4, r5, r6, r7, r8, r9, ko, dg int32
	var sa, sb int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = ky, mo, m4, nc, nE, nU, oa, oi, pr, pz, qB, qJ, rI, rQ
	kp = m.G0
	p = kp - 256
	m.G0 = p
	kq = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[216])))
	if dh == 0 {
		goto bb
	}
	if dh != l0 {
		goto bc
	}
	dg = 0
z:
	m.G0 = p + 256
	return dg
bb:
	di = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < di {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = di + 1
bd:
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[216]))) = l0
	bU = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[217]))) = bU
	cc = 0
	if bU != 0 {
		goto be
	}
	r = cc
	s = 1
c:
	r0 = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[216])))
	if kk == 0 {
		goto bf
	}
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[217])))
	if r^1|base.B2i32(r2 == 0) != 0 {
		cb = kk
		goto bg
	}
	df = m.G1
	Fn6105(m, df+38843, s, df+2765)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[216])))
	if kl == 0 {
		goto g
	}
	cb = kl
bg:
	r3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[216]))) = 0
	km = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < km {
		goto g
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kn
	if kn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
g:
	r8 = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[216])))
	if r9 != 0 {
		goto bh
	}
	ko = -1
bi:
	dg = ko
	goto z
bc:
	kr = m.G1
	ks = m.G6
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	m.Env.PyErr_SetString(m, kt, kr+102756)
	a = m.M
	dg = -1
	goto z
be:
	dk = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < dk {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = dk + 1
bj:
	dl = m.G1
	dm = m.Env.PyImport_AddModuleRef(m, dl+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[218]))) = dm
	if dm == 0 {
		r = cc
		s = 1
		goto c
	}
	dn = m.G1
	do = m.Env.PyImport_AddModuleRef(m, dn+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[219]))) = do
	if do == 0 {
		r = cc
		s = 1
		goto c
	}
	dp = 0
	cd = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[216])))
	kv = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[218])))
	kw = m.Env.PyObject_SetAttrString(m, ku, cd+79008, kv)
	a = m.M
	if !(dp <= kw) {
		r = dp
		s = 1
		goto c
	}
	kx = m.G7
	ce = *(*int32)(unsafe.Add(a, uint32(kx)))
	if ce&-65536 == 51314688 {
		goto bk
	}
	dq = 16
	*(*int32)(unsafe.Add(a, uint32(p+32))) = int32(uint32(ce) >> 24)
	*(*int32)(unsafe.Add(a, uint32(p+36))) = int32(uint32(ce)>>(uint(dq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 64424509443
	cf = m.G1
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cf + 38848
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = cf + 43003
	dr = p + 48
	ky = m.Env.PyOS_snprintf(m, dr, int32(200), cf+57353, p+dq)
	a = m.M
	ds = 1
	cg = 0
	kz = m.Env.PyErr_WarnEx(m, cg, dr, ds)
	a = m.M
	if kz < cg {
		r = cg
		s = ds
		goto c
	}
bk:
	dt = 0
	kA = m.G1
	du = m.Env.PyTuple_New(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[220]))) = du
	if du == 0 {
		r = dt
		s = 1
		goto c
	}
	dv = 0
	dw = m.G1
	dx = m.Env.PyBytes_FromStringAndSize(m, dw+104795, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[221]))) = dx
	if dx == 0 {
		r = dv
		s = 1
		goto c
	}
	dy = 0
	dz = m.G1
	dA = m.Env.PyUnicode_FromStringAndSize(m, dz+104795, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[222]))) = dA
	if dA == 0 {
		r = dy
		s = 1
		goto c
	}
	ch = 0
	Y = m.Env.PyBytes_FromStringAndSize(m, ch, int32(2181))
	a = m.M
	if Y == ch {
		r = ch
		s = 1
		goto c
	}
	bx = Y + 16
	dB = 0
	dC = dB
	ci = dB
bl:
	kB = m.G1
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(kB+482096+ci))))
	aZ = dC
	bV = kC | 65280
	aD = ci + 1
bm:
	if bV&1 == 0 {
		goto bn
	}
	kD = m.G1
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(kD+482096+aD))))
	*(*uint8)(unsafe.Add(a, uint32(bx+aZ))) = uint8(kE)
	dD = 1
	bX = aZ + dD
	bY = aD + dD
bo:
	if 2181 <= uint32(bX) {
		goto bp
	}
	if bV&512 == 0 {
		dC = bX
		ci = bY
		goto bl
	}
	aZ = bX
	bV = int32(uint32(bV) >> 1)
	aD = bY
	goto bm
bp:
	if bY != 1245 {
		goto bq
	}
	cn = 0
	bZ = cn
	co = cn
	cp = cn
br:
	kI = m.G1
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(kI+481664+bZ))))
	dI = 0
	b0 = m.Env.PyUnicode_DecodeUTF8(m, bx+co, dH, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = b0
	if b0 == dI {
		b1 = b0
		goto A
	}
	if uint32(cp) < 19 {
		b1 = b0
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, p+48)
	a = m.M
	kJ = *(*int32)(unsafe.Add(a, uint32(p)+48))
	b1 = kJ
A:
	if b1 != 0 {
		goto bs
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dJ {
		goto r
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dK
	if dK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
r:
	r = 0
	s = 1
	goto c
bn:
	dE = aD + 2
	kF = m.G1
	dF = kF + 482096 + aD
	dG = int32(*(*int8)(unsafe.Add(a, uint32(dF))))
	cj = dG & 255
	by = int32(*(*uint8)(unsafe.Add(a, uint32(dF+1))))
	if dG <= -1 {
		goto bt
	}
	ck = dE
	bW = by
	cl = cj
B:
	cm = bW + 3
	if cm == 0 {
		goto bu
	}
	base.MemoryCopy(m, bx+aZ, bx+(aZ-(cl+bW))+-3, cm)
bu:
	bX = cm + aZ
	bY = ck
	goto bo
bt:
	if !(base.I32_extend8_s(by) < 0) {
		ck = dE
		bW = by & 31
		cl = by<<2&384 + cj
		goto B
	}
	kG = m.G1
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(kG+482096+aD+2))))
	ck = aD + 3
	bW = kH
	cl = by<<7&16256 + cj
	goto B
C:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	r = ki
	s = kj
	goto c
bq:
	rX = m.G1
	rY = m.G6
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	m.Env.PyErr_SetString(m, rZ, rX+56996)
	a = m.M
	dd = 0
	de = 1
	kg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < kg {
		r = dd
		s = de
		goto c
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kh
	if kh != 0 {
		r = dd
		s = de
		goto c
	}
	ki = dd
	kj = de
	goto C
bv:
	kL = m.G1
	aE = bx + dL
	dN = m.Env.PyBytes_FromStringAndSize(m, aE, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[223]))) = dN
	if dN == 0 {
		goto i
	}
	kM = m.G1
	dO = m.Env.PyBytes_FromStringAndSize(m, aE+33, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[224]))) = dO
	if dO == 0 {
		goto i
	}
	kN = m.G1
	dP = m.Env.PyBytes_FromStringAndSize(m, aE+71, int32(43))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[225]))) = dP
	if dP == 0 {
		goto i
	}
	kO = m.G1
	dQ = m.Env.PyBytes_FromStringAndSize(m, aE+114, int32(35))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[226]))) = dQ
	if dQ == 0 {
		goto i
	}
	kP = m.G1
	dR = m.Env.PyBytes_FromStringAndSize(m, aE+149, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[227]))) = dR
	if dR == 0 {
		goto i
	}
	kQ = m.G1
	dS = m.Env.PyBytes_FromStringAndSize(m, aE+162, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[228]))) = dS
	if dS == 0 {
		goto i
	}
	kR = m.G1
	dT = m.Env.PyBytes_FromStringAndSize(m, aE+174, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[229]))) = dT
	if dT == 0 {
		goto i
	}
	dU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dU {
		goto D
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dV
	if dV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	cq = 120
bw:
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS+847748+cq)))
	kU = m.Env.PyObject_Hash(m, kT)
	a = m.M
	if kU == -1 {
		goto r
	}
	dW = cq + 4
	if dW != 576 {
		cq = dW
		goto bw
	}
	kV = m.Env.PyErr_Occurred(m)
	a = m.M
	if kV != 0 {
		goto f
	}
	kW = m.G8
	*(*int32)(unsafe.Add(a, uint32(p))) = kW
	dX = 1
	bz = m.Env.PyTuple_Pack(m, dX, p)
	a = m.M
	if bz == 0 {
		goto bx
	}
	dY = m.G1
	dZ = Fn6092(m, 0, dY+731120, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[230]))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d0 {
		d2 = dZ
		goto by
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = d1
	if d1 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bz:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[230])))
	d2 = kY
by:
	if d2 != 0 {
		goto E
	}
bx:
	kZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if kZ == 0 {
		goto E
	}
	r = 1
	s = dX
	goto c
bs:
	kK = m.G1
	*(*int32)(unsafe.Add(a, uint32(kK+847748+bZ+120))) = b1
	dL = co + dH
	dM = cp + 1
	if dM != 107 {
		bZ = bZ + 4
		co = dL
		cp = dM
		goto br
	}
	goto bv
i:
	db = 0
	dc = 1
	ke = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ke {
		r = db
		s = dc
		goto c
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = kf
	if kf == 0 {
		ki = db
		kj = dc
		goto C
	}
	r = db
	s = dc
	goto c
f:
	kd = 1
	r = kd
	s = kd
	goto c
E:
	k0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k0 != 0 {
		goto f
	}
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[231])))
	if k2 == 0 {
		goto bA
	}
	cr = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[216])))
	k4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[232])))
	k5 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[233])))
	k6 = m.Env.PyObject_SetAttr(m, k3, k4, k5)
	a = m.M
	if k6 < 0 {
		goto f
	}
bA:
	cs = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cs == 0 {
		goto f
	}
	k7 = m.G1
	k8 = m.Env.PyDict_GetItemString(m, cs, k7+38848)
	a = m.M
	if k8 != 0 {
		goto bB
	}
	d3 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[216])))
	la = m.Env.PyDict_SetItemString(m, cs, d3+38848, k9)
	a = m.M
	if la < 0 {
		goto f
	}
bB:
	ap = m.G1
	ct = m.G10
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[234]))) = ct
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[235]))) = ct
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[236]))) = ct
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[237]))) = ap + 848292
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[238]))) = ap + 848220
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[239]))) = ap + 848184
	lb = Fn6093(m)
	a = m.M
	if lb < 0 {
		goto f
	}
	lc = Fn6094(m)
	a = m.M
	if lc < 0 {
		goto f
	}
	ld = Fn6095(m)
	a = m.M
	if ld < 0 {
		goto f
	}
	d4 = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = le
	aw = 1
	lf = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[241])))
	aF = Fn6096(m, lf, p+48, aw)
	a = m.M
	if aF == 0 {
		r = aw
		s = 5
		goto c
	}
	d5 = 5
	lg = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[240])))
	a0 = Fn6097(m, aF, d6)
	a = m.M
	if a0 == 0 {
		an = d5
		ao = aF
		goto e
	}
	d7 = 0
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[217])))
	lj = m.Env.PyDict_SetItem(m, li, d6, a0)
	a = m.M
	if lj < d7 {
		af = d5
		ag = a0
		ah = d7
		ai = aF
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d8 {
		goto F
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d9
	if d9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
F:
	ea = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
G:
	b2 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = lk
	sa = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[243])))
	*(*int64)(unsafe.Add(a, uint32(p)+52)) = sa
	ll = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[245])))
	Q = Fn6096(m, lm, p+48, 4)
	a = m.M
	if Q != 0 {
		goto bC
	}
	r = aw
	s = 6
	goto c
l:
	if aY == 0 {
		goto s
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < j9 {
		goto s
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ka
	if ka != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	if aX == 0 {
		r = aw
		s = aW
		goto c
	}
	kb = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kb {
		r = aw
		s = aW
		goto c
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kc
	if kc != 0 {
		r = aw
		s = aW
		goto c
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	r = aw
	s = aW
	goto c
m:
	j7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < j7 {
		aW = bt
		aX = bu
		aY = bv
		goto l
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = j8
	if j8 != 0 {
		aW = bt
		aX = bu
		aY = bv
		goto l
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	aW = bt
	aX = bu
	aY = bv
	goto l
n:
	if bT == 0 {
		aW = bQ
		aX = bR
		aY = bS
		goto l
	}
	bt = bQ
	bu = bR
	bv = bS
	bw = bT
	goto m
o:
	j5 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < j5 {
		bQ = bo
		bR = bp
		bS = bq
		bT = bs
		goto n
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = j6
	if j6 != 0 {
		bQ = bo
		bR = bp
		bS = bq
		bT = bs
		goto n
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	bQ = bo
	bR = bp
	bS = bq
	bT = bs
	goto n
p:
	if bO == 0 {
		bQ = bL
		bR = bM
		bS = bN
		bT = bP
		goto n
	}
	bo = bL
	bp = bM
	bq = bN
	br = bO
	bs = bP
	goto o
b:
	j3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < j3 {
		bL = i
		bM = k
		bN = l
		bO = n
		bP = o
		goto p
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = j4
	if j4 != 0 {
		bL = i
		bM = k
		bN = l
		bO = n
		bP = o
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bL = i
	bM = k
	bN = l
	bO = n
	bP = o
	goto p
a:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j1 {
		goto H
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j2
	if j2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
H:
	if d == 0 {
		bL = c
		bM = e
		bN = f
		bO = g
		bP = h
		goto p
	}
	i = c
	j = d
	k = e
	l = f
	n = g
	o = h
	goto b
I:
	j0 = 0
	c = jV
	d = j0
	e = jW
	f = jX
	b = jY
	g = j0
	h = jZ
	goto a
q:
	jU = 0
	jV = b8
	jW = b9
	jX = jU
	jY = ca
	jZ = jU
	goto I
e:
	b8 = an
	b9 = 0
	ca = ao
	goto q
d:
	da = 0
	c = af
	d = ag
	e = ah
	f = da
	b = ai
	g = da
	h = da
	goto a
bC:
	b3 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[244])))
	ed = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[246])))
	ee = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[243])))
	ax = 6
	ef = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[242])))
	a1 = Fn6097(m, Q, ef)
	a = m.M
	if a1 == 0 {
		an = ax
		ao = Q
		goto e
	}
	eg = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[217])))
	lp = m.Env.PyDict_SetItem(m, lo, ef, a1)
	a = m.M
	if lp < eg {
		af = ax
		ag = a1
		ah = eg
		ai = Q
		goto d
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eh {
		goto J
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ei
	if ei != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
J:
	a2 = Fn6097(m, Q, ee)
	a = m.M
	if a2 == 0 {
		an = ax
		ao = Q
		goto e
	}
	ej = 0
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[217])))
	ls = m.Env.PyDict_SetItem(m, lr, ee, a2)
	a = m.M
	if ls < ej {
		af = ax
		ag = a2
		ah = ej
		ai = Q
		goto d
	}
	ek = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ek {
		goto K
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = el
	if el != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
K:
	a3 = Fn6097(m, Q, ed)
	a = m.M
	if a3 == 0 {
		an = ax
		ao = Q
		goto e
	}
	em = 0
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[217])))
	lv = m.Env.PyDict_SetItem(m, lu, ed, a3)
	a = m.M
	if lv < em {
		af = ax
		ag = a3
		ah = em
		ai = Q
		goto d
	}
	en = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < en {
		goto L
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eo
	if eo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
L:
	a4 = Fn6097(m, Q, ec)
	a = m.M
	if a4 == 0 {
		an = ax
		ao = Q
		goto e
	}
	ep = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[217])))
	ly = m.Env.PyDict_SetItem(m, lx, ec, a4)
	a = m.M
	if ly < ep {
		af = ax
		ag = a4
		ah = ep
		ai = Q
		goto d
	}
	eq = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eq {
		goto M
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = er
	if er != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
M:
	es = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < es {
		goto N
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = et
	if et != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	cu = m.G1
	sb = *(*int64)(unsafe.Add(a, uint32(cu)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(p)+48)) = sb
	lz = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(p)+56)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[249])))
	Z = Fn6096(m, lA, p+48, 3)
	a = m.M
	if Z == 0 {
		r = aw
		s = 8
		goto c
	}
	cv = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[248])))
	ev = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[250])))
	a5 = 8
	ew = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[247])))
	a6 = Fn6097(m, Z, ew)
	a = m.M
	if a6 == 0 {
		an = a5
		ao = Z
		goto e
	}
	ex = 0
	lB = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[217])))
	lD = m.Env.PyDict_SetItem(m, lC, ew, a6)
	a = m.M
	if lD < ex {
		af = a5
		ag = a6
		ah = ex
		ai = Z
		goto d
	}
	ey = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ey {
		goto O
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ez
	if ez != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
O:
	a7 = Fn6097(m, Z, ev)
	a = m.M
	if a7 == 0 {
		an = a5
		ao = Z
		goto e
	}
	eA = 0
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[217])))
	lG = m.Env.PyDict_SetItem(m, lF, ev, a7)
	a = m.M
	if lG < eA {
		af = a5
		ag = a7
		ah = eA
		ai = Z
		goto d
	}
	eB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eB {
		goto P
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eC
	if eC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
P:
	a8 = Fn6097(m, Z, eu)
	a = m.M
	if a8 == 0 {
		an = a5
		ao = Z
		goto e
	}
	eD = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[217])))
	lJ = m.Env.PyDict_SetItem(m, lI, eu, a8)
	a = m.M
	if lJ < eD {
		af = a5
		ag = a8
		ah = eD
		ai = Z
		goto d
	}
	eE = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eE {
		goto Q
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eF
	if eF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
Q:
	eG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eG {
		goto R
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eH
	if eH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
R:
	eI = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = lK
	lL = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[252])))
	aG = Fn6096(m, lL, p+48, 1)
	a = m.M
	if aG == 0 {
		r = 1
		s = 9
		goto c
	}
	eJ = 9
	lM = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[251])))
	a9 = Fn6097(m, aG, eK)
	a = m.M
	if a9 == 0 {
		an = eJ
		ao = aG
		goto e
	}
	eL = 0
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[217])))
	lP = m.Env.PyDict_SetItem(m, lO, eK, a9)
	a = m.M
	if lP < eL {
		af = eJ
		ag = a9
		ah = eL
		ai = aG
		goto d
	}
	eM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eM {
		goto S
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eN
	if eN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
S:
	eO = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eO {
		goto T
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eP
	if eP != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
T:
	eQ = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[254])))
	aH = Fn6096(m, lR, p+48, 1)
	a = m.M
	if aH == 0 {
		r = 1
		s = 11
		goto c
	}
	eR = 11
	lS = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[253])))
	ba = Fn6097(m, aH, eS)
	a = m.M
	if ba == 0 {
		an = eR
		ao = aH
		goto e
	}
	eT = 0
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[217])))
	lV = m.Env.PyDict_SetItem(m, lU, eS, ba)
	a = m.M
	if lV < eT {
		af = eR
		ag = ba
		ah = eT
		ai = aH
		goto d
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = eV
	if eV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
U:
	eW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eW {
		goto V
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eX
	if eX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
V:
	cw = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[217])))
	lX = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[255])))
	lY = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[256])))
	lZ = m.Env.PyDict_SetItem(m, lW, lX, lY)
	a = m.M
	if !(0 <= lZ) {
		r = 1
		s = 13
		goto c
	}
	cx = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[217])))
	l2 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[257])))
	l3 = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[258])))
	l4 = m.Env.PyDict_SetItem(m, l1, l2, l3)
	a = m.M
	if !(0 <= l4) {
		r = 1
		s = 24
		goto c
	}
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[246])))
	bb = Fn6098(m, l6)
	a = m.M
	if bb == 0 {
		r = 1
		s = 27
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = bb
	cy = 0
	eY = 27
	K = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if K == cy {
		b8 = eY
		b9 = cy
		ca = bb
		goto q
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eZ {
		goto W
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e0
	if e0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
W:
	e1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = e1 + 1
bD:
	L = Fn6099(m, K)
	a = m.M
	if L == 0 {
		cz = 0
		c = eY
		d = K
		e = cy
		f = cz
		b = K
		g = cz
		h = cz
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e2 {
		goto X
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e3
	if e3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	W = Fn6100(m, L)
	a = m.M
	if W != 0 {
		goto bE
	}
	aS = 27
	aT = K
	aU = L
	aV = 0
j:
	jS = 0
	i = aS
	j = aT
	k = jS
	l = jS
	n = aU
	o = aV
	goto b
t:
	c9 = 0
	c = c5
	d = c9
	e = c9
	f = c9
	b = c6
	g = c7
	h = c8
	goto a
h:
	c = 40
	d = V
	e = aC
	f = 0
	b = aa
	g = X
	h = S
	goto a
k:
	jT = 0
	i = bk
	j = bl
	k = jT
	l = bm
	n = jT
	o = bn
	goto b
bE:
	ay = 27
	cA = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[259])))
	l7 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[260])))
	l8 = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[261])))
	R = Fn6101(m, W, L, e4, e4, l7, l8)
	a = m.M
	if R == 0 {
		cB = 0
		c = ay
		d = K
		e = cB
		f = cB
		b = W
		g = L
		h = cB
		goto a
	}
	if L == K {
		goto bF
	}
	e5 = 0
	l9 = m.G1
	ma = m.Env.PyDict_SetItemString(m, R, l9+79956, K)
	a = m.M
	if !(e5 <= ma) {
		c = ay
		d = K
		e = e5
		f = 0
		b = W
		g = L
		h = R
		goto a
	}
bF:
	e6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e6 {
		goto Y
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e7
	if e7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
Y:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		c5 = ay
		c6 = W
		c7 = L
		c8 = R
		goto t
	}
	e8 = 0
	e9 = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[262])))
	mc = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[263])))
	md = m.Env.PyDict_SetItem(m, ab, mb, mc)
	a = m.M
	if !(e8 <= md) {
		c = ay
		d = ab
		e = e8
		f = 0
		b = W
		g = L
		h = R
		goto a
	}
	fa = 0
	fb = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[264])))
	mf = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[263])))
	mg = m.Env.PyDict_SetItem(m, ab, me, mf)
	a = m.M
	if !(fa <= mg) {
		c = ay
		d = ab
		e = fa
		f = 0
		b = W
		g = L
		h = R
		goto a
	}
	mh = *(*int32)(unsafe.Add(a, uint32(R)+4))
	mi = m.G10
	mj = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[265])))
	if mh != mi {
		goto bG
	}
	mk = m.Env.PyDict_SetItem(m, R, fc, ab)
	a = m.M
	fd = mk
bH:
	fe = 0
	if fe <= fd {
		goto bI
	}
	c = ay
	d = ab
	e = fe
	f = 0
	b = W
	g = L
	h = R
	goto a
bG:
	ml = m.Env.PyObject_SetItem(m, R, fc, ab)
	a = m.M
	fd = ml
	goto bH
bI:
	ff = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ff {
		goto Z
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fg
	if fg != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[259])))
	aI = Fn6102(m, W, mn, L, R)
	a = m.M
	if aI == 0 {
		c5 = ay
		c6 = W
		c7 = L
		c8 = R
		goto t
	}
	mo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	fh = 0
	fi = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[217])))
	mq = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[259])))
	mr = m.Env.PyDict_SetItem(m, mp, mq, aI)
	a = m.M
	if !(fh <= mr) {
		c = ay
		d = aI
		e = fh
		f = 0
		b = W
		g = L
		h = R
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fj {
		goto aa
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fk
	if fk != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aa:
	fl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fl {
		goto ab
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fm
	if fm != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	fn = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fn {
		goto ac
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fo
	if fo != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ac:
	fp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fp {
		goto ad
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fq
	if fq != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ad:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[243])))
	bc = Fn6098(m, mt)
	a = m.M
	if bc == 0 {
		r = 1
		s = 34
		goto c
	}
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[266])))
	bd = Fn6103(m, bc, mv)
	a = m.M
	if bd == 0 {
		cC = 0
		bo = 34
		bp = cC
		bq = cC
		br = bc
		bs = cC
		goto o
	}
	fr = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fr {
		goto ae
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fs
	if fs != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ae:
	b4 = 0
	ft = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[217])))
	mx = *(*int32)(unsafe.Add(a, uint32(ft)+uint32(_consts[267])))
	my = m.Env.PyDict_SetItem(m, mw, mx, bd)
	a = m.M
	if !(b4 <= my) {
		b8 = 34
		b9 = b4
		ca = bd
		goto q
	}
	fu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fu {
		goto af
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fv
	if fv != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
af:
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[251])))
	be = Fn6098(m, mA)
	a = m.M
	if be == 0 {
		r = 1
		s = 37
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = be
	fw = 37
	N = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if N == 0 {
		b8 = fw
		b9 = b4
		ca = be
		goto q
	}
	fx = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fx {
		goto ag
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fy
	if fy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ag:
	fz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fz {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = fz + 1
bJ:
	S = Fn6099(m, N)
	a = m.M
	if S == 0 {
		cD = 0
		c = fw
		d = cD
		e = b4
		f = cD
		b = N
		g = N
		h = cD
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fA {
		goto ah
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fB
	if fB != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ah:
	aa = Fn6100(m, S)
	a = m.M
	if aa == 0 {
		fC = 0
		bo = 37
		bp = fC
		bq = fC
		br = N
		bs = S
		goto o
	}
	b5 = 37
	cE = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[268])))
	mB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[260])))
	mC = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[269])))
	V = Fn6101(m, aa, S, fD, fD, mB, mC)
	a = m.M
	if V == 0 {
		c5 = b5
		c6 = aa
		c7 = N
		c8 = S
		goto t
	}
	if S == N {
		goto bK
	}
	fE = 0
	mD = m.G1
	mE = m.Env.PyDict_SetItemString(m, V, mD+79956, N)
	a = m.M
	if !(fE <= mE) {
		c = b5
		d = V
		e = fE
		f = 0
		b = aa
		g = N
		h = S
		goto a
	}
bK:
	fF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fF {
		goto ai
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fG
	if fG != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ai:
	X = m.Env.PyDict_New(m)
	a = m.M
	if X != 0 {
		goto bL
	}
	cI = 40
	cJ = V
	cK = 0
	cL = aa
	cM = S
aj:
	gh = 0
	c = cI
	d = cJ
	e = cK
	f = gh
	b = cL
	g = gh
	h = cM
	goto a
bM:
	if w == O {
		goto ak
	}
	gi = 0
	nk = m.G1
	nl = m.Env.PyDict_SetItemString(m, q, nk+79956, O)
	a = m.M
	if gi <= nl {
		goto ak
	}
	c = b6
	d = w
	e = gi
	f = q
	b = O
	g = 0
	h = y
	goto a
bL:
	fH = 0
	fI = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[270])))
	mG = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[250])))
	mH = m.Env.PyDict_SetItem(m, X, mF, mG)
	a = m.M
	if mH < fH {
		aC = fH
		goto h
	}
	fJ = 0
	fK = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[271])))
	mJ = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[242])))
	mK = m.Env.PyDict_SetItem(m, X, mI, mJ)
	a = m.M
	if mK < fJ {
		aC = fJ
		goto h
	}
	fL = 0
	fM = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[272])))
	mM = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[259])))
	mN = m.Env.PyDict_SetItem(m, X, mL, mM)
	a = m.M
	if mN < fL {
		aC = fL
		goto h
	}
	fN = 0
	fO = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[273])))
	mP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[267])))
	mQ = m.Env.PyDict_SetItem(m, X, mO, mP)
	a = m.M
	if mQ < fN {
		aC = fN
		goto h
	}
	fP = 0
	fQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[274])))
	mS = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[275])))
	mT = m.Env.PyDict_SetItem(m, X, mR, mS)
	a = m.M
	if mT < fP {
		aC = fP
		goto h
	}
	fR = 0
	fS = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[276])))
	mV = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[277])))
	mW = m.Env.PyDict_SetItem(m, X, mU, mV)
	a = m.M
	if mW < fR {
		aC = fR
		goto h
	}
	cF = 0
	fT = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[278])))
	mY = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[258])))
	mZ = m.Env.PyDict_SetItem(m, X, mX, mY)
	a = m.M
	if mZ < cF {
		aC = cF
		goto h
	}
	bA = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[279])))
	m1 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[260])))
	m2 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[217])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[280])))
	aq = Fn6104(m, bA+731008, m0, m1, m2, m3)
	a = m.M
	if aq == 0 {
		aC = cF
		goto h
	}
	m4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = X
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB + 1
	if bB == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bB
	if bB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	m5 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m6 = m.G10
	m7 = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[281])))
	if m5 != m6 {
		goto bN
	}
	m8 = m.Env.PyDict_SetItem(m, V, fU, aq)
	a = m.M
	fV = m8
bO:
	fW = 0
	if fW <= fV {
		goto bP
	}
	c = 40
	d = V
	e = fW
	f = aq
	b = aa
	g = 0
	h = S
	goto a
bN:
	m9 = m.Env.PyObject_SetItem(m, V, fU, aq)
	a = m.M
	fV = m9
	goto bO
bP:
	fX = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fX {
		goto al
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fY
	if fY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
al:
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[268])))
	aJ = Fn6102(m, aa, nb, S, V)
	a = m.M
	if aJ == 0 {
		cI = b5
		cJ = V
		cK = 0
		cL = aa
		cM = S
		goto aj
	}
	nc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	fZ = 0
	f0 = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[217])))
	ne = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[268])))
	nf = m.Env.PyDict_SetItem(m, nd, ne, aJ)
	a = m.M
	if !(fZ <= nf) {
		c = b5
		d = V
		e = fZ
		f = aJ
		b = aa
		g = 0
		h = S
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f1 {
		goto am
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f2
	if f2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
am:
	f3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < f3 {
		goto an
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f4
	if f4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	f5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f5 {
		goto ao
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f6
	if f6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ao:
	f7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f7 {
		goto ap
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f8
	if f8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[251])))
	bf = Fn6098(m, nh)
	a = m.M
	if bf == 0 {
		r = 1
		s = 72
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = bf
	O = m.Env.PyTuple_FromArray(m, p+48, int32(1))
	a = m.M
	if O == 0 {
		f9 = 0
		bt = 72
		bu = f9
		bv = f9
		bw = bf
		goto m
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ga {
		goto aq
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gb
	if gb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aq:
	gc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gc {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = gc + 1
bQ:
	b6 = 72
	w = Fn6099(m, O)
	a = m.M
	if w == 0 {
		gd = 0
		jV = b6
		jW = gd
		jX = gd
		jY = O
		jZ = O
		goto I
	}
	ge = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ge {
		goto ar
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gf
	if gf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ar:
	cG = 0
	y = Fn6100(m, w)
	a = m.M
	if y == cG {
		af = b6
		ag = w
		ah = cG
		ai = O
		goto d
	}
	cH = m.G1
	gg = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[282])))
	ni = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[260])))
	nj = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[283])))
	q = Fn6101(m, y, w, gg, gg, ni, nj)
	a = m.M
	if q != 0 {
		goto bM
	}
	cI = b6
	cJ = w
	cK = cG
	cL = O
	cM = y
	goto aj
ak:
	gj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gj {
		goto as
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gk
	if gk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
as:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		bk = 72
		bl = w
		bm = q
		bn = y
		goto k
	}
	gl = 0
	gm = 72
	gn = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[284])))
	nn = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[285])))
	no = m.Env.PyDict_SetItem(m, ar, nm, nn)
	a = m.M
	if !(gl <= no) {
		c = gm
		d = w
		e = gl
		f = q
		b = ar
		g = 0
		h = y
		goto a
	}
	np = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nq = m.G10
	nr = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[265])))
	if np != nq {
		goto bR
	}
	ns = m.Env.PyDict_SetItem(m, q, gp, ar)
	a = m.M
	gq = ns
bS:
	gr = 0
	if gr <= gq {
		goto bT
	}
	c = gm
	d = w
	e = gr
	f = q
	b = ar
	g = 0
	h = y
	goto a
bR:
	nt = m.Env.PyObject_SetItem(m, q, gp, ar)
	a = m.M
	gq = nt
	goto bS
bT:
	gs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gs {
		goto at
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gt
	if gt != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
at:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		bk = 82
		bl = w
		bm = q
		bn = y
		goto k
	}
	gu = 0
	cN = 82
	gv = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[286])))
	nv = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[242])))
	nw = m.Env.PyDict_SetItem(m, ac, nu, nv)
	a = m.M
	if !(gu <= nw) {
		c = cN
		d = w
		e = gu
		f = q
		b = ac
		g = 0
		h = y
		goto a
	}
	cO = 0
	gw = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[278])))
	ny = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[287])))
	nz = m.Env.PyDict_SetItem(m, ac, nx, ny)
	a = m.M
	if !(cO <= nz) {
		c = cN
		d = w
		e = cO
		f = q
		b = ac
		g = 0
		h = y
		goto a
	}
	bC = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[288])))
	nB = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[260])))
	nC = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[217])))
	nD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[289])))
	as = Fn6104(m, bC+731024, nA, nB, nC, nD)
	a = m.M
	if as == 0 {
		c = cN
		d = w
		e = cO
		f = q
		b = ac
		g = 0
		h = y
		goto a
	}
	nE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+76)) = ac
	bD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bD {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD + 1
	if bD == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bD
	if bD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
v:
	nF = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nG = m.G10
	nH = m.G1
	gx = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[290])))
	if nF != nG {
		goto bU
	}
	nI = m.Env.PyDict_SetItem(m, q, gx, as)
	a = m.M
	gy = nI
bV:
	gz = 0
	if gz <= gy {
		goto bW
	}
	i = 82
	j = w
	k = gz
	l = q
	n = as
	o = y
	goto b
bU:
	nJ = m.Env.PyObject_SetItem(m, q, gx, as)
	a = m.M
	gy = nJ
	goto bV
bW:
	gA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
au:
	b7 = 90
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		bk = b7
		bl = w
		bm = q
		bn = y
		goto k
	}
	gC = 0
	gD = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[291])))
	nL = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[248])))
	nM = m.Env.PyDict_SetItem(m, ad, nK, nL)
	a = m.M
	if nM < gC {
		i = b7
		j = w
		k = gC
		l = q
		n = ad
		o = y
		goto b
	}
	cP = 0
	gE = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[278])))
	nO = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[287])))
	nP = m.Env.PyDict_SetItem(m, ad, nN, nO)
	a = m.M
	if nP < cP {
		i = b7
		j = w
		k = cP
		l = q
		n = ad
		o = y
		goto b
	}
	bE = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[292])))
	nR = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[260])))
	nS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[217])))
	nT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[293])))
	at = Fn6104(m, bE+731040, nQ, nR, nS, nT)
	a = m.M
	if at == 0 {
		i = b7
		j = w
		k = cP
		l = q
		n = ad
		o = y
		goto b
	}
	nU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = ad
	bF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bF {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF + 1
	if bF == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bF
	if bF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
w:
	nV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	nW = m.G10
	nX = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[294])))
	if nV != nW {
		goto bX
	}
	nY = m.Env.PyDict_SetItem(m, q, gF, at)
	a = m.M
	gG = nY
bY:
	gH = 0
	if gH <= gG {
		goto bZ
	}
	c = 90
	d = w
	e = gH
	f = q
	b = at
	g = 0
	h = y
	goto a
bX:
	nZ = m.Env.PyObject_SetItem(m, q, gF, at)
	a = m.M
	gG = nZ
	goto bY
bZ:
	gI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gI {
		goto av
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gJ
	if gJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
av:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		bk = 98
		bl = w
		bm = q
		bn = y
		goto k
	}
	gK = 0
	cQ = 98
	gL = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[295])))
	n1 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[296])))
	n2 = m.Env.PyDict_SetItem(m, ae, n0, n1)
	a = m.M
	if !(gK <= n2) {
		c = cQ
		d = w
		e = gK
		f = q
		b = ae
		g = 0
		h = y
		goto a
	}
	cR = 0
	gM = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[278])))
	n4 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[287])))
	n5 = m.Env.PyDict_SetItem(m, ae, n3, n4)
	a = m.M
	if !(cR <= n5) {
		c = cQ
		d = w
		e = cR
		f = q
		b = ae
		g = 0
		h = y
		goto a
	}
	bG = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[297])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[260])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[217])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[298])))
	au = Fn6104(m, bG+731056, n6, n7, n8, n9)
	a = m.M
	if au == 0 {
		c = cQ
		d = w
		e = cR
		f = q
		b = ae
		g = 0
		h = y
		goto a
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = ae
	bH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bH {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH + 1
	if bH == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
x:
	ob = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oc = m.G10
	od = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[299])))
	if ob != oc {
		goto b0
	}
	oe = m.Env.PyDict_SetItem(m, q, gN, au)
	a = m.M
	gO = oe
b1:
	gP = 0
	if gP <= gO {
		goto b2
	}
	i = 98
	j = w
	k = gP
	l = q
	n = au
	o = y
	goto b
b0:
	of = m.Env.PyObject_SetItem(m, q, gN, au)
	a = m.M
	gO = of
	goto b1
b2:
	gQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gQ {
		goto aw
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gR
	if gR != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aw:
	gS = 72
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[282])))
	aK = Fn6102(m, y, oh, w, q)
	a = m.M
	if aK == 0 {
		bk = gS
		bl = w
		bm = q
		bn = y
		goto k
	}
	oi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	gT = 0
	gU = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[217])))
	ok = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[282])))
	ol = m.Env.PyDict_SetItem(m, oj, ok, aK)
	a = m.M
	if ol < gT {
		i = gS
		j = w
		k = gT
		l = q
		n = aK
		o = y
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gV {
		goto ax
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gW
	if gW != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ax:
	gX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gX {
		goto ay
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gY
	if gY != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ay:
	gZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gZ {
		goto az
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g0
	if g0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
az:
	g1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < g1 {
		goto aA
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = g2
	if g2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aA:
	om = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[282])))
	aL = Fn6098(m, on)
	a = m.M
	if aL == 0 {
		r = 1
		s = 107
		goto c
	}
	g3 = 107
	cS = 0
	oo = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[251])))
	bg = Fn6098(m, op)
	a = m.M
	if bg == cS {
		c2 = g3
		c3 = aL
		c4 = cS
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = bg
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aL
	P = m.Env.PyTuple_FromArray(m, p+48, int32(2))
	a = m.M
	if P == 0 {
		aS = g3
		aT = aL
		aU = cS
		aV = bg
		goto j
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < g4 {
		goto aB
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = g5
	if g5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aB:
	g6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < g6 {
		goto aC
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g7
	if g7 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aC:
	g8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g8 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = g8 + 1
b3:
	t = Fn6099(m, P)
	a = m.M
	if t != 0 {
		goto b4
	}
	bt = 107
	bu = 0
	bv = P
	bw = P
	goto m
y:
	aS = c2
	aT = c3
	aU = c4
	aV = 0
	goto j
b4:
	g9 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g9 {
		goto aD
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ha
	if ha != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aD:
	hb = 0
	x = Fn6100(m, t)
	a = m.M
	if x == 0 {
		hc = 0
		i = 107
		j = t
		k = hb
		l = P
		n = hc
		o = hc
		goto b
	}
	cT = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[300])))
	oq = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[260])))
	or = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[301])))
	u = Fn6101(m, x, t, hd, hd, oq, or)
	a = m.M
	if u == 0 {
		i = 107
		j = t
		k = hb
		l = P
		n = 0
		o = x
		goto b
	}
	if t == P {
		goto b5
	}
	he = 0
	os = m.G1
	ot = m.Env.PyDict_SetItemString(m, u, os+79956, P)
	a = m.M
	if !(he <= ot) {
		i = 107
		j = t
		k = he
		l = P
		n = u
		o = x
		goto b
	}
b5:
	hf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hf {
		goto aE
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hg
	if hg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aE:
	av = 110
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		aS = av
		aT = t
		aU = u
		aV = x
		goto j
	}
	hh = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[302])))
	ow = m.G5
	ox = m.Env.PyDict_SetItem(m, v, ov, ow)
	a = m.M
	if ox < hh {
		i = av
		j = t
		k = hh
		l = v
		n = u
		o = x
		goto b
	}
	hi = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[303])))
	oA = m.G5
	oB = m.Env.PyDict_SetItem(m, v, oz, oA)
	a = m.M
	if oB < hi {
		i = av
		j = t
		k = hi
		l = v
		n = u
		o = x
		goto b
	}
	hj = 0
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[304])))
	oE = m.G5
	oF = m.Env.PyDict_SetItem(m, v, oD, oE)
	a = m.M
	if oF < hj {
		i = av
		j = t
		k = hj
		l = v
		n = u
		o = x
		goto b
	}
	hk = 0
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[305])))
	oI = m.G5
	oJ = m.Env.PyDict_SetItem(m, v, oH, oI)
	a = m.M
	if oJ < hk {
		i = av
		j = t
		k = hk
		l = v
		n = u
		o = x
		goto b
	}
	hl = 0
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[306])))
	oM = m.G5
	oN = m.Env.PyDict_SetItem(m, v, oL, oM)
	a = m.M
	if oN < hl {
		i = av
		j = t
		k = hl
		l = v
		n = u
		o = x
		goto b
	}
	hm = 0
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[307])))
	oQ = m.G5
	oR = m.Env.PyDict_SetItem(m, v, oP, oQ)
	a = m.M
	if oR < hm {
		i = av
		j = t
		k = hm
		l = v
		n = u
		o = x
		goto b
	}
	cU = 0
	oS = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[308])))
	oU = m.G5
	oV = m.Env.PyDict_SetItem(m, v, oT, oU)
	a = m.M
	if oV < cU {
		i = av
		j = t
		k = cU
		l = v
		n = u
		o = x
		goto b
	}
	E = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if E == 0 {
		i = av
		j = t
		k = cU
		l = v
		n = u
		o = x
		goto b
	}
	hn = 0
	aj = 110
	ho = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[309])))
	oX = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[242])))
	oY = m.Env.PyDict_SetItem(m, E, oW, oX)
	a = m.M
	if oY < hn {
		c = aj
		d = t
		e = hn
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hp = 0
	hq = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[302])))
	o0 = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[310])))
	o1 = m.Env.PyDict_SetItem(m, E, oZ, o0)
	a = m.M
	if o1 < hp {
		c = aj
		d = t
		e = hp
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hr = 0
	hs = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[303])))
	o3 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[311])))
	o4 = m.Env.PyDict_SetItem(m, E, o2, o3)
	a = m.M
	if o4 < hr {
		c = aj
		d = t
		e = hr
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	ht = 0
	hu = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[304])))
	o6 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[310])))
	o7 = m.Env.PyDict_SetItem(m, E, o5, o6)
	a = m.M
	if o7 < ht {
		c = aj
		d = t
		e = ht
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hv = 0
	hw = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[305])))
	o9 = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[312])))
	pa = m.Env.PyDict_SetItem(m, E, o8, o9)
	a = m.M
	if pa < hv {
		c = aj
		d = t
		e = hv
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hx = 0
	hy = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[306])))
	pc = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[312])))
	pd = m.Env.PyDict_SetItem(m, E, pb, pc)
	a = m.M
	if pd < hx {
		c = aj
		d = t
		e = hx
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hz = 0
	hA = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[307])))
	pf = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[310])))
	pg = m.Env.PyDict_SetItem(m, E, pe, pf)
	a = m.M
	if pg < hz {
		c = aj
		d = t
		e = hz
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hB = 0
	hC = m.G1
	ph = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[308])))
	pi = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[310])))
	pj = m.Env.PyDict_SetItem(m, E, ph, pi)
	a = m.M
	if pj < hB {
		c = aj
		d = t
		e = hB
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	hD = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[278])))
	pl = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[287])))
	pm = m.Env.PyDict_SetItem(m, E, pk, pl)
	a = m.M
	if !(0 <= pm) {
		c = aj
		d = t
		e = 0
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	bI = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[313])))
	po = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[260])))
	pp = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[217])))
	pq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[314])))
	ak = Fn6104(m, bI+731072, pn, po, pp, pq)
	a = m.M
	if ak == 0 {
		c = aj
		d = t
		e = 0
		f = v
		b = E
		g = u
		h = x
		goto a
	}
	pr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+68)) = v
	hE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hE {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = hE + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = E
	hF = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hF {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = hF + 1
b7:
	hG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hG {
		goto aF
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hH
	if hH != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aF:
	hI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hI {
		goto aG
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hJ
	if hJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aG:
	ps = *(*int32)(unsafe.Add(a, uint32(u)+4))
	pt = m.G10
	pu = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[284])))
	if ps != pt {
		goto b8
	}
	pv = m.Env.PyDict_SetItem(m, u, hK, ak)
	a = m.M
	hL = pv
b9:
	hM = 0
	if hM <= hL {
		goto ca
	}
	i = 110
	j = t
	k = ak
	l = hM
	n = u
	o = x
	goto b
b8:
	pw = m.Env.PyObject_SetItem(m, u, hK, ak)
	a = m.M
	hL = pw
	goto b9
ca:
	hN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hN {
		goto aH
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hO
	if hO != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aH:
	px = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[300])))
	aM = Fn6102(m, x, py, t, u)
	a = m.M
	if aM == 0 {
		hP = 0
		i = 107
		j = t
		k = hP
		l = hP
		n = u
		o = x
		goto b
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	hQ = 0
	hR = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[217])))
	pB = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[300])))
	pC = m.Env.PyDict_SetItem(m, pA, pB, aM)
	a = m.M
	if !(hQ <= pC) {
		i = 107
		j = t
		k = aM
		l = hQ
		n = u
		o = x
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hS {
		goto aI
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hT
	if hT != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aI:
	hU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hU {
		goto aJ
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hV
	if hV != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aJ:
	hW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hW {
		goto aK
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hX
	if hX != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	hY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hY {
		goto aL
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hZ
	if hZ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aL:
	pD = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[282])))
	aN = Fn6098(m, pE)
	a = m.M
	if aN == 0 {
		r = 1
		s = 137
		goto c
	}
	h0 = 137
	cV = 0
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[251])))
	bh = Fn6098(m, pG)
	a = m.M
	if bh == cV {
		c2 = h0
		c3 = aN
		c4 = cV
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = bh
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aN
	T = m.Env.PyTuple_FromArray(m, p+48, int32(2))
	a = m.M
	if T == 0 {
		aS = h0
		aT = aN
		aU = cV
		aV = bh
		goto j
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < h1 {
		goto aM
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = h2
	if h2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aM:
	h3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < h3 {
		goto aN
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = h4
	if h4 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aN:
	h5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h5 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = h5 + 1
cb:
	z = Fn6099(m, T)
	a = m.M
	if z == 0 {
		h6 = 0
		bo = 137
		bp = h6
		bq = h6
		br = T
		bs = T
		goto o
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h7 {
		goto aO
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h8
	if h8 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aO:
	F = Fn6100(m, z)
	a = m.M
	if F != 0 {
		goto cc
	}
	jR = 0
cd:
	i = 137
	j = z
	k = 0
	l = 0
	n = T
	o = jR
	goto b
cc:
	cW = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[315])))
	pH = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[260])))
	pI = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[316])))
	A = Fn6101(m, F, z, h9, h9, pH, pI)
	a = m.M
	if A == 0 {
		jR = F
		goto cd
	}
	if z == T {
		goto aP
	}
	ia = 0
	pJ = m.G1
	pK = m.Env.PyDict_SetItemString(m, A, pJ+79956, T)
	a = m.M
	if ia <= pK {
		goto aP
	}
	iN = ia
	iO = T
ce:
	i = 137
	j = z
	k = A
	l = iN
	n = iO
	o = F
	goto b
aQ:
	c = aA
	d = z
	e = A
	f = 0
	b = I
	g = B
	h = F
	goto a
cf:
	iP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iP {
		goto aR
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iQ
	if iQ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aR:
	iR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iR {
		goto aS
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iS
	if iS != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aS:
	iT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iT {
		goto aT
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iU
	if iU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aT:
	iV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iV {
		goto aU
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iW
	if iW != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aU:
	cY = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[217])))
	qO = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[317])))
	qP = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[318])))
	qQ = m.Env.PyDict_SetItem(m, qN, qO, qP)
	a = m.M
	if 0 <= qQ {
		goto cg
	}
	r = 1
	s = 165
	goto c
aP:
	ib = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ib {
		goto aV
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ic
	if ic != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aV:
	az = 140
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		id = 0
		i = az
		j = z
		k = A
		l = id
		n = id
		o = F
		goto b
	}
	ie = 0
	pL = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[302])))
	pN = m.G5
	pO = m.Env.PyDict_SetItem(m, B, pM, pN)
	a = m.M
	if !(ie <= pO) {
		i = az
		j = z
		k = A
		l = ie
		n = B
		o = F
		goto b
	}
	ig = 0
	pP = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[303])))
	pR = m.G5
	pS = m.Env.PyDict_SetItem(m, B, pQ, pR)
	a = m.M
	if !(ig <= pS) {
		i = az
		j = z
		k = A
		l = ig
		n = B
		o = F
		goto b
	}
	ih = 0
	pT = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[305])))
	pV = m.G5
	pW = m.Env.PyDict_SetItem(m, B, pU, pV)
	a = m.M
	if !(ih <= pW) {
		i = az
		j = z
		k = A
		l = ih
		n = B
		o = F
		goto b
	}
	ii = 0
	pX = m.G1
	pY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[306])))
	pZ = m.G5
	p0 = m.Env.PyDict_SetItem(m, B, pY, pZ)
	a = m.M
	if !(ii <= p0) {
		i = az
		j = z
		k = A
		l = ii
		n = B
		o = F
		goto b
	}
	ij = 0
	p1 = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[307])))
	p3 = m.G5
	p4 = m.Env.PyDict_SetItem(m, B, p2, p3)
	a = m.M
	if !(ij <= p4) {
		i = az
		j = z
		k = A
		l = ij
		n = B
		o = F
		goto b
	}
	cX = 0
	p5 = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[308])))
	p7 = m.G5
	p8 = m.Env.PyDict_SetItem(m, B, p6, p7)
	a = m.M
	if !(cX <= p8) {
		i = az
		j = z
		k = A
		l = cX
		n = B
		o = F
		goto b
	}
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		i = az
		j = z
		k = A
		l = cX
		n = B
		o = F
		goto b
	}
	ik = 0
	aA = 140
	il = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[309])))
	qa = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[319])))
	qb = m.Env.PyDict_SetItem(m, I, p9, qa)
	a = m.M
	if !(ik <= qb) {
		c = aA
		d = z
		e = A
		f = ik
		b = I
		g = B
		h = F
		goto a
	}
	im = 0
	in = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[302])))
	qd = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[310])))
	qe = m.Env.PyDict_SetItem(m, I, qc, qd)
	a = m.M
	if !(im <= qe) {
		c = aA
		d = z
		e = A
		f = im
		b = I
		g = B
		h = F
		goto a
	}
	io = 0
	ip = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[303])))
	qg = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[311])))
	qh = m.Env.PyDict_SetItem(m, I, qf, qg)
	a = m.M
	if !(io <= qh) {
		c = aA
		d = z
		e = A
		f = io
		b = I
		g = B
		h = F
		goto a
	}
	iq = 0
	ir = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[305])))
	qj = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[312])))
	qk = m.Env.PyDict_SetItem(m, I, qi, qj)
	a = m.M
	if !(iq <= qk) {
		c = aA
		d = z
		e = A
		f = iq
		b = I
		g = B
		h = F
		goto a
	}
	is = 0
	it = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[306])))
	qm = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[312])))
	qn = m.Env.PyDict_SetItem(m, I, ql, qm)
	a = m.M
	if !(is <= qn) {
		c = aA
		d = z
		e = A
		f = is
		b = I
		g = B
		h = F
		goto a
	}
	iu = 0
	iv = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[307])))
	qp = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[310])))
	qq = m.Env.PyDict_SetItem(m, I, qo, qp)
	a = m.M
	if !(iu <= qq) {
		c = aA
		d = z
		e = A
		f = iu
		b = I
		g = B
		h = F
		goto a
	}
	iw = 0
	ix = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[308])))
	qs = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[310])))
	qt = m.Env.PyDict_SetItem(m, I, qr, qs)
	a = m.M
	if !(iw <= qt) {
		c = aA
		d = z
		e = A
		f = iw
		b = I
		g = B
		h = F
		goto a
	}
	iy = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[278])))
	qv = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[287])))
	qw = m.Env.PyDict_SetItem(m, I, qu, qv)
	a = m.M
	if qw < 0 {
		goto aQ
	}
	bJ = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[320])))
	qy = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[260])))
	qz = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[217])))
	qA = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[321])))
	al = Fn6104(m, bJ+731088, qx, qy, qz, qA)
	a = m.M
	if al == 0 {
		goto aQ
	}
	qB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+68)) = B
	iz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iz {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iz + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(al)+76)) = I
	iA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iA {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = iA + 1
ci:
	iB = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iB {
		goto aW
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iC
	if iC != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aW:
	iD = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iD {
		goto aX
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = iE
	if iE != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aX:
	qC = *(*int32)(unsafe.Add(a, uint32(A)+4))
	qD = m.G10
	qE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[284])))
	if qC != qD {
		goto cj
	}
	qF = m.Env.PyDict_SetItem(m, A, iF, al)
	a = m.M
	iG = qF
ck:
	iH = 0
	if iH <= iG {
		goto cl
	}
	i = 140
	j = z
	k = A
	l = al
	n = iH
	o = F
	goto b
cj:
	qG = m.Env.PyObject_SetItem(m, A, iF, al)
	a = m.M
	iG = qG
	goto ck
cl:
	iI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iI {
		goto aY
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iJ
	if iJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aY:
	qH = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[315])))
	aO = Fn6102(m, F, qI, z, A)
	a = m.M
	if aO == 0 {
		iK = 0
		i = 137
		j = z
		k = A
		l = iK
		n = iK
		o = F
		goto b
	}
	qJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	iL = 0
	iM = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[217])))
	qL = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[315])))
	qM = m.Env.PyDict_SetItem(m, qK, qL, aO)
	a = m.M
	if iL <= qM {
		goto cf
	}
	iN = aO
	iO = iL
	goto ce
cg:
	qR = m.G1
	qS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[282])))
	aP = Fn6098(m, qS)
	a = m.M
	if aP == 0 {
		r = 1
		s = 168
		goto c
	}
	iX = 168
	cZ = 0
	qT = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[251])))
	bi = Fn6098(m, qU)
	a = m.M
	if bi == cZ {
		c2 = iX
		c3 = aP
		c4 = cZ
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p)+52)) = bi
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = aP
	U = m.Env.PyTuple_FromArray(m, p+48, int32(2))
	a = m.M
	if U == 0 {
		aS = iX
		aT = aP
		aU = cZ
		aV = bi
		goto j
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iY {
		goto aZ
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iZ
	if iZ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aZ:
	i0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < i0 {
		goto a0
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = i1
	if i1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a0:
	i2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i2 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = i2 + 1
cm:
	C = Fn6099(m, U)
	a = m.M
	if C == 0 {
		bt = 168
		bu = U
		bv = 0
		bw = U
		goto m
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i3 {
		goto a1
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i4
	if i4 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	G = Fn6100(m, C)
	a = m.M
	if G != 0 {
		goto cn
	}
	i6 = 0
co:
	i = 168
	j = C
	k = U
	l = 0
	n = 0
	o = i6
	goto b
cp:
	if C == U {
		goto a2
	}
	i7 = 0
	qX = m.G1
	qY = m.Env.PyDict_SetItemString(m, D, qX+79956, U)
	a = m.M
	if i7 <= qY {
		goto a2
	}
	i = 168
	j = C
	k = U
	l = D
	n = i7
	o = G
	goto b
cn:
	c0 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[322])))
	qV = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[260])))
	qW = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[323])))
	D = Fn6101(m, G, C, i5, i5, qV, qW)
	a = m.M
	if D != 0 {
		goto cp
	}
	i6 = G
	goto co
a2:
	i8 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < i8 {
		goto a3
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = i9
	if i9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a3:
	aQ = 171
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		bk = aQ
		bl = C
		bm = D
		bn = G
		goto k
	}
	ja = 0
	qZ = m.G1
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[302])))
	q1 = m.G5
	q2 = m.Env.PyDict_SetItem(m, H, q0, q1)
	a = m.M
	if q2 < ja {
		i = aQ
		j = C
		k = H
		l = D
		n = ja
		o = G
		goto b
	}
	jb = 0
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[303])))
	q5 = m.G5
	q6 = m.Env.PyDict_SetItem(m, H, q4, q5)
	a = m.M
	if q6 < jb {
		i = aQ
		j = C
		k = H
		l = D
		n = jb
		o = G
		goto b
	}
	jc = 0
	q7 = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(q7)+uint32(_consts[305])))
	q9 = m.G5
	ra = m.Env.PyDict_SetItem(m, H, q8, q9)
	a = m.M
	if ra < jc {
		i = aQ
		j = C
		k = H
		l = D
		n = jc
		o = G
		goto b
	}
	jd = 0
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[307])))
	rd = m.G5
	re = m.Env.PyDict_SetItem(m, H, rc, rd)
	a = m.M
	if re < jd {
		i = aQ
		j = C
		k = H
		l = D
		n = jd
		o = G
		goto b
	}
	c1 = 0
	rf = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[308])))
	rh = m.G5
	ri = m.Env.PyDict_SetItem(m, H, rg, rh)
	a = m.M
	if ri < c1 {
		i = aQ
		j = C
		k = H
		l = D
		n = c1
		o = G
		goto b
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		i = aQ
		j = C
		k = H
		l = D
		n = c1
		o = G
		goto b
	}
	je = 0
	aB = 171
	jf = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[309])))
	rk = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[317])))
	rl = m.Env.PyDict_SetItem(m, J, rj, rk)
	a = m.M
	if rl < je {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = je
		h = G
		goto a
	}
	jg = 0
	jh = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[302])))
	rn = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[310])))
	ro = m.Env.PyDict_SetItem(m, J, rm, rn)
	a = m.M
	if ro < jg {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = jg
		h = G
		goto a
	}
	ji = 0
	jj = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[303])))
	rq = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[311])))
	rr = m.Env.PyDict_SetItem(m, J, rp, rq)
	a = m.M
	if rr < ji {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = ji
		h = G
		goto a
	}
	jk = 0
	jl = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[305])))
	rt = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[312])))
	ru = m.Env.PyDict_SetItem(m, J, rs, rt)
	a = m.M
	if ru < jk {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = jk
		h = G
		goto a
	}
	jm = 0
	jn = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[307])))
	rw = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[310])))
	rx = m.Env.PyDict_SetItem(m, J, rv, rw)
	a = m.M
	if rx < jm {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = jm
		h = G
		goto a
	}
	jo = 0
	jp = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[308])))
	rz = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[310])))
	rA = m.Env.PyDict_SetItem(m, J, ry, rz)
	a = m.M
	if rA < jo {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = jo
		h = G
		goto a
	}
	jq = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[278])))
	rC = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[287])))
	rD = m.Env.PyDict_SetItem(m, J, rB, rC)
	a = m.M
	if !(0 <= rD) {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = 0
		h = G
		goto a
	}
	bK = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[324])))
	rF = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[260])))
	rG = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[217])))
	rH = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[325])))
	am = Fn6104(m, bK+731104, rE, rF, rG, rH)
	a = m.M
	if am == 0 {
		c = aB
		d = C
		e = H
		f = D
		b = J
		g = 0
		h = G
		goto a
	}
	rI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+68)) = H
	jr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jr {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = jr + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(am)+76)) = J
	js = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < js {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = js + 1
cr:
	jt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jt {
		goto a4
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ju
	if ju != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a4:
	jv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jv {
		goto a5
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jw
	if jw != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a5:
	rJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	rK = m.G10
	rL = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[284])))
	if rJ != rK {
		goto cs
	}
	rM = m.Env.PyDict_SetItem(m, D, jx, am)
	a = m.M
	jy = rM
ct:
	jz = 0
	if jz <= jy {
		goto cu
	}
	i = 171
	j = C
	k = jz
	l = D
	n = am
	o = G
	goto b
cs:
	rN = m.Env.PyObject_SetItem(m, D, jx, am)
	a = m.M
	jy = rN
	goto ct
cu:
	jA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < jA {
		goto a6
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = jB
	if jB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a6:
	rO = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[322])))
	aR = Fn6102(m, G, rP, C, D)
	a = m.M
	if aR == 0 {
		jC = 0
		i = 168
		j = C
		k = jC
		l = D
		n = jC
		o = G
		goto b
	}
	rQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	jD = 0
	jE = m.G1
	rR = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[217])))
	rS = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[322])))
	rT = m.Env.PyDict_SetItem(m, rR, rS, aR)
	a = m.M
	if !(jD <= rT) {
		i = 168
		j = C
		k = jD
		l = D
		n = aR
		o = G
		goto b
	}
	jF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jF {
		goto a7
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jG
	if jG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
a7:
	jH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jH {
		goto a8
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jI
	if jI != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a8:
	jJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jJ {
		goto a9
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jK
	if jK != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a9:
	jL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jL {
		goto ba
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jM
	if jM != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ba:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		goto f
	}
	jN = 0
	jO = m.G1
	rU = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[217])))
	rV = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[326])))
	rW = m.Env.PyDict_SetItem(m, rU, rV, bj)
	a = m.M
	if !(jN <= rW) {
		aS = 1
		aT = bj
		aU = jN
		aV = 0
		goto j
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jP {
		goto g
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jQ
	if jQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	goto g
bf:
	r4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if r4 != 0 {
		goto g
	}
	r5 = m.G1
	r6 = m.G3
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	m.Env.PyErr_SetString(m, r7, r5+38843)
	a = m.M
	goto g
bh:
	ko = 0
	goto bi
}
func Fn8608(m *base.Module) int32 {
	a := m.M
	var a6, b, ab, d, N, a7, a8, a9, ba, ac, O, bb, bc, bd, be, ad int32
	var P, bf, bg, bh, bi, ae, Q, bj, bk, bl, bm, af, R, bn, bo, bp int32
	var bq, ag, S, br, bs, bt, bu, ah, T, bv, bw, bx, by, ai, E, bz int32
	var bA, bB, bC, bD, aj, U, bE, bF, bG, bH, ak, h, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, al, V, bY, bZ int32
	var b0, b1, am, F, b2, an, b3, b4, b5, ao, c, b6, Y, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, ap, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, aq, ar, as, cP, cQ, cR int32
	var cS, cT, at, G, cU, cV, cW, cX, cY, au, W, cZ, c0, c1, c2, av int32
	var u, c3, c4, c5, c6, c7, c8, c9, da, db, aw, i, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ax, x, ds, dt int32
	var ay, du, dv, dw, dx, dy, az, A, dz, dA, dB, dC, dD, dE, dF, aA int32
	var B, dG, dH, dI, dJ, dK, dL, dM, aB, k, dN, dO, dP, dQ, dR, dS int32
	var dT, dU, dV, dW, dX, aC, j, dY, dZ, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ea, eb, ec, aD, H, ed, ee, ef, eg, eh, aE, C, ei int32
	var ej, ek, el, em, en, eo, aF, l, ep, eq, er, es, et, eu, ev, ew int32
	var ex, ey, ez, aG, p, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, aH int32
	var v, eK, eL, eM, eN, eO, eP, eQ, eR, eS, aI, q, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, aJ, n, e3, e4, e5, e6, e7, e8, e9, fa int32
	var fb, fc, fd, aK, r, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, aL int32
	var y, fo, fp, fq, fr, fs, ft, fu, fv, aM, z, fw, fx, fy, fz, fA int32
	var fB, fC, fD, aN, w, fE, fF, fG, fH, fI, fJ, fK, fL, fM, aO, I int32
	var fN, fO, fP, fQ, fR, aP, g, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, aQ, f5, f6, f7, aR, J, f8, f9, ga, gb, gc, aS int32
	var K, gd, ge, gf, gg, gh, aT, o, gi, gj, gk, gl, gm, gn, gp, gq int32
	var gr, gs, gt, aU, L, gu, gv, gw, gx, gy, aV, D, gz, gA, gB, gC int32
	var gD, gE, aW, s, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO, aX, t int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, aY, f, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int32
	var hj, hk, hl, aZ, e, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw int32
	var hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, a0, a1, a2 int32
	var Z, a3, aa, a4, a5, X int32
	var hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int64
	var h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig int64
	var ih, ii, ij, ik, il, im, in, io, ip, iq, ir, is, it, iu int64
	a6 = m.G0
	b = a6 - 592
	m.G0 = b
	ab = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		X = ab
		goto b
	}
	N = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = a7
	hK = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = hK
	a8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[329])))
	a9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[330])))
	ba = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[331])))
	ac = Fn8638(m, b+344, b+352, a8, a9, ba, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[332]))) = ac
	if ac == 0 {
		goto a
	}
	O = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bb
	hL = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = hL
	bc = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[329])))
	bd = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[335])))
	be = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[336])))
	ad = Fn8638(m, b+336, b+352, bc, bd, be, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[337]))) = ad
	if ad == 0 {
		goto a
	}
	P = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bf
	hM = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[339])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = hM
	bg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[329])))
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[340])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[341])))
	ae = Fn8638(m, b+328, b+352, bg, bh, bi, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[342]))) = ae
	if ae == 0 {
		goto a
	}
	Q = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bj
	hN = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[343])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = hN
	bk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[329])))
	bl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[344])))
	bm = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[345])))
	af = Fn8638(m, b+320, b+352, bk, bl, bm, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[346]))) = af
	if af == 0 {
		goto a
	}
	R = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bn
	hO = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = hO
	bo = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[329])))
	bp = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[344])))
	bq = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[349])))
	ag = Fn8638(m, b+312, b+352, bo, bp, bq, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[350]))) = ag
	if ag == 0 {
		goto a
	}
	S = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = br
	hP = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[352])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = hP
	bs = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[329])))
	bt = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[335])))
	bu = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[353])))
	ah = Fn8638(m, b+304, b+352, bs, bt, bu, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[354]))) = ah
	if ah == 0 {
		goto a
	}
	T = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bv
	hQ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[356])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = hQ
	bw = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[329])))
	bx = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[357])))
	by = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[358])))
	ai = Fn8638(m, b+296, b+352, bw, bx, by, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[359]))) = ai
	if ai == 0 {
		goto a
	}
	E = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bA
	hR = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = hR
	bB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[329])))
	bC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[335])))
	bD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[363])))
	aj = Fn8638(m, b+288, b+352, bB, bC, bD, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[364]))) = aj
	if aj == 0 {
		goto a
	}
	U = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bE
	hS = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[366])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = hS
	bF = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[329])))
	bG = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[367])))
	bH = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[368])))
	ak = Fn8638(m, b+280, b+352, bF, bG, bH, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[369]))) = ak
	if ak == 0 {
		goto a
	}
	h = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = bQ
	hT = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = hT
	bR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = bU
	hU = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[382])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = hU
	bV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[329])))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[383])))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[384])))
	al = Fn8638(m, b+272, b+352, bV, bW, bX, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[385]))) = al
	if al == 0 {
		goto a
	}
	V = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = bY
	hV = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[387])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = hV
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[329])))
	b0 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[388])))
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[389])))
	am = Fn8638(m, b+264, b+352, bZ, b0, b1, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[390]))) = am
	if am == 0 {
		goto a
	}
	F = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b2
	an = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = an
	hW = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = hW
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[329])))
	b4 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[393])))
	b5 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[394])))
	ao = Fn8638(m, b+256, b+352, b3, b4, b5, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[395]))) = ao
	if ao == 0 {
		goto a
	}
	c = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = b6
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = Y
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[407])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[408])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[411])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[412])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[415])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = cs
	ap = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = ap
	ct = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[419])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[420])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[430])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[439])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = cO
	aq = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = as
	cP = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[442])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[443])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[444])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[329])))
	hX = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[445])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = hX
	at = Fn8638(m, b+248, b+352, cT, cS, cR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[446]))) = at
	if at == 0 {
		goto a
	}
	G = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = cV
	hY = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[448])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = hY
	cW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[329])))
	cX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[449])))
	cY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[450])))
	au = Fn8638(m, b+240, b+352, cW, cX, cY, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[451]))) = au
	if au == 0 {
		goto a
	}
	W = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = cZ
	hZ = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[453])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = hZ
	c0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[329])))
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[344])))
	c2 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[454])))
	av = Fn8638(m, b+232, b+352, c0, c1, c2, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[455]))) = av
	if av == 0 {
		goto a
	}
	u = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = c8
	h0 = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[462])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h0
	c9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[329])))
	da = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[463])))
	db = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[464])))
	aw = Fn8638(m, b+224, b+352, c9, da, db, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[465]))) = aw
	if aw == 0 {
		goto a
	}
	i = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = de
	df = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = do
	h1 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[474])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h1
	dp = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[329])))
	dq = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[475])))
	dr = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[476])))
	ax = Fn8638(m, b+216, b+352, dp, dq, dr, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[477]))) = ax
	if ax == 0 {
		goto a
	}
	x = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dt
	ay = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ay
	du = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dv
	h2 = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[479])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h2
	dw = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[329])))
	dx = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[480])))
	dy = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[481])))
	az = Fn8638(m, b+208, b+352, dw, dx, dy, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[482]))) = az
	if az == 0 {
		goto a
	}
	A = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dC
	h3 = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[484])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h3
	dD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[329])))
	dE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[485])))
	dF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[486])))
	aA = Fn8638(m, b+200, b+352, dD, dE, dF, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[487]))) = aA
	if aA == 0 {
		goto a
	}
	B = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dJ
	h4 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[490])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h4
	dK = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[329])))
	dL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[491])))
	dM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[492])))
	aB = Fn8638(m, b+192, b+352, dK, dL, dM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[493]))) = aB
	if aB == 0 {
		goto a
	}
	k = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[329])))
	dW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[495])))
	dX = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[496])))
	h5 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[497])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h5
	aC = Fn8638(m, b+184, b+352, dV, dW, dX, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[498]))) = aC
	if aC == 0 {
		goto a
	}
	j = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[494])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[500])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = d9
	h6 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[502])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h6
	ea = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[329])))
	eb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[503])))
	ec = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[504])))
	aD = Fn8638(m, b+176, b+352, ea, eb, ec, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[505]))) = aD
	if aD == 0 {
		goto a
	}
	H = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ee
	h7 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h7
	ef = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[329])))
	eg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[507])))
	eh = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[508])))
	aE = Fn8638(m, b+168, b+352, ef, eg, eh, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[509]))) = aE
	if aE == 0 {
		goto a
	}
	C = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = el
	h8 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[510])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h8
	em = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[329])))
	en = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[511])))
	eo = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[512])))
	aF = Fn8638(m, b+160, b+352, em, en, eo, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[513]))) = aF
	if aF == 0 {
		goto a
	}
	l = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = er
	es = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = es
	et = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[329])))
	ey = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[519])))
	ez = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[520])))
	h9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[521])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h9
	aG = Fn8638(m, b+152, b+352, ex, ey, ez, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[522]))) = aG
	if aG == 0 {
		goto a
	}
	p = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[518])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[329])))
	eI = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[524])))
	eJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[525])))
	ia = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[526])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ia
	aH = Fn8638(m, b+144, b+352, eH, eI, eJ, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[527]))) = aH
	if aH == 0 {
		goto a
	}
	v = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eP
	ib = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[529])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ib
	eQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[329])))
	eR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[530])))
	eS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[531])))
	aI = Fn8638(m, b+136, b+352, eQ, eR, eS, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[532]))) = aI
	if aI == 0 {
		goto a
	}
	q = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[534])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[329])))
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[535])))
	e2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[536])))
	ic = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[537])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ic
	aJ = Fn8638(m, b+128, b+352, e0, e1, e2, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[538]))) = aJ
	if aJ == 0 {
		goto a
	}
	n = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[329])))
	fc = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[540])))
	fd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[541])))
	id = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[542])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = id
	aK = Fn8638(m, b+120, b+352, fb, fc, fd, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[543]))) = aK
	if aK == 0 {
		goto a
	}
	r = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fk
	fl = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[329])))
	fm = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[545])))
	fn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[546])))
	ie = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[547])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ie
	aL = Fn8638(m, b+112, b+352, fl, fm, fn, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[548]))) = aL
	if aL == 0 {
		goto a
	}
	y = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fs
	ig = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[552])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ig
	ft = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[329])))
	fu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[553])))
	fv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[554])))
	aM = Fn8638(m, b+104, b+352, ft, fu, fv, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[555]))) = aM
	if aM == 0 {
		goto a
	}
	z = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[501])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fA
	ih = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[557])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ih
	fB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[329])))
	fC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[558])))
	fD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[559])))
	aN = Fn8638(m, b+96, b+352, fB, fC, fD, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[560]))) = aN
	if aN == 0 {
		goto a
	}
	w = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fJ
	ii = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[564])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ii
	fK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[329])))
	fL = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[565])))
	fM = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[566])))
	aO = Fn8638(m, b+88, b+352, fK, fL, fM, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[567]))) = aO
	if aO == 0 {
		goto a
	}
	I = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fO
	ij = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[568])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ij
	fP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[329])))
	fQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[569])))
	fR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[570])))
	aP = Fn8638(m, b+80, b+352, fP, fQ, fR, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[571]))) = aP
	if aP == 0 {
		goto a
	}
	g = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = fT
	fU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = fU
	fV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[572])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = f1
	ik = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ik
	f2 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = f4
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = aQ
	il = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[575])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = il
	f5 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[329])))
	f6 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[576])))
	f7 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[577])))
	aR = Fn8638(m, b+72, b+352, f5, f6, f7, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[578]))) = aR
	if aR == 0 {
		goto a
	}
	J = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = f9
	im = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[580])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = im
	ga = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[329])))
	gb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[581])))
	gc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[582])))
	aS = Fn8638(m, b+64, b+352, ga, gb, gc, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[583]))) = aS
	if aS == 0 {
		goto a
	}
	K = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[579])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = ge
	in = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[584])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = in
	gf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[329])))
	gg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[585])))
	gh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[586])))
	aT = Fn8638(m, b+56, b+352, gf, gg, gh, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[587]))) = aT
	if aT == 0 {
		goto a
	}
	o = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[329])))
	gs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[589])))
	gt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[590])))
	io = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[591])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = io
	aU = Fn8638(m, b+48, b+352, gr, gs, gt, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[592]))) = aU
	if aU == 0 {
		goto a
	}
	L = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[593])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gv
	ip = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[594])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ip
	gw = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[329])))
	gx = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[595])))
	gy = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[596])))
	aV = Fn8638(m, b+40, b+352, gw, gx, gy, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[597]))) = aV
	if aV == 0 {
		goto a
	}
	D = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gB
	iq = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[598])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = iq
	gC = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[329])))
	gD = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[599])))
	gE = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[600])))
	aW = Fn8638(m, b+32, b+352, gC, gD, gE, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[601]))) = aW
	if aW == 0 {
		goto a
	}
	s = m.G1
	gF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gG
	gH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[329])))
	gN = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[609])))
	gO = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[610])))
	ir = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[611])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ir
	aX = Fn8638(m, b+24, b+352, gM, gN, gO, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[612]))) = aX
	if aX == 0 {
		goto a
	}
	t = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[329])))
	gX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[609])))
	gY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[613])))
	is = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[614])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = is
	aY = Fn8638(m, b+16, b+352, gW, gX, gY, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[615]))) = aY
	if aY == 0 {
		goto a
	}
	f = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[605])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[606])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[616])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[424])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[617])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[618])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[619])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[620])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[621])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[622])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[624])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[625])))
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[609])))
	hl = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[329])))
	it = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[626])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = it
	aZ = Fn8638(m, b+8, b+352, hl, hk, hj, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[627]))) = aZ
	if aZ == 0 {
		goto a
	}
	e = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[629])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = hq
	hr = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[630])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[632])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[633])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[635])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[416])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[636])))
	hI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[637])))
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[329])))
	iu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[638])))
	*(*int64)(unsafe.Add(a, uint32(b))) = iu
	a0 = Fn8638(m, b, b+352, hJ, hI, hH, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[639]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		X = 0
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	Z = 0
	if a2 == Z {
		a5 = Z
		goto c
	}
	X = Z
b:
	m.G0 = b + 592
	return X
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	X = a5
	goto b
a:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		X = ab
		goto b
	}
	aa = -1
	a4 = a3 + aa
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		X = aa
		goto b
	}
	a5 = aa
	goto c
}
