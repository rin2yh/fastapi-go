//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p49"
	"unsafe"
)

func Fn513(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e8, k5, b, k6, dO, dP, e9, k7, k8, aH, cS, k9, la, lb, cT, fa int32
	var c, d, fb, cU, lc, ld, le, fc, fd, fe, lf, dQ, lg, bY, ff, fg int32
	var lh, li, lj, fh, E, lk, fi, ll, fj, lm, ln, aI, fk, dR, fl, lo int32
	var dS, lp, bZ, fm, fn, lq, lr, ls, fo, bi, lt, lu, dT, dU, fp, fq int32
	var fr, fs, ft, b0, bj, fu, P, fv, fw, fx, fy, fz, fA, fB, fC, cV int32
	var lv, lw, lx, ly, fD, fE, fF, fG, fH, lz, fI, lA, fJ, lB, lC, ad int32
	var lD, fK, lE, fL, lF, lG, F, fM, fN, lH, lI, lJ, lK, fO, fP, fQ int32
	var lL, dV, lM, b1, fR, fS, lN, lO, lP, fT, G, lQ, fU, lR, fV, lS int32
	var lT, aJ, b2, aK, b3, lU, fW, lV, lW, lX, fX, lY, lZ, l4, l5, dW int32
	var dX, fY, fZ, f0, f1, b4, f2, bk, f3, Q, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, l6, l7, l8, l9, gc, gd, ge, gf, gg, cW, gh, ma, dY, mb int32
	var b5, gi, gj, mc, md, me, gk, w, gl, mf, mg, gm, gn, gp, gq, dZ int32
	var cX, mh, gr, d0, mi, cY, d1, cZ, c0, gs, e, c1, b6, c2, x, y int32
	var z, j, at, mj, mk, gt, ml, d2, gu, d3, gv, gw, d4, d5, gx, gy int32
	var mm, mn, mo, gz, gA, f, d6, gB, mp, mq, gC, gD, c3, gE, mr, d7 int32
	var c4, gF, ms, gG, d8, gH, gI, b7, mt, mu, mv, mw, d9, gJ, gK, gL int32
	var mx, my, mz, c5, gM, c6, gN, ea, gO, eb, gP, gQ, gR, b8, b9, ca int32
	var gS, gT, A, gU, gV, mA, gW, mB, c7, bl, mC, bm, mD, cb, gX, mE int32
	var mF, gY, gZ, g0, g1, g2, g3, H, I, J, g4, g5, g6, g7, g8, g9 int32
	var mG, ha, mH, hb, mI, mJ, aL, hc, mK, mL, hd, mM, mN, he, aM, hf int32
	var hg, hh, hi, mO, hj, mP, o, p, q, r, hk, mQ, ec, mR, cc, hl int32
	var hm, mS, mT, mU, hn, C, mV, ho, mW, hp, mX, mY, au, ed, c8, hq int32
	var mZ, ee, m0, cd, hr, hs, m1, m2, m3, ht, bn, m4, m5, ef, eg, hu int32
	var hv, hw, hx, hy, ce, bo, hz, R, hA, hB, hC, hD, hE, hF, hG, hH int32
	var bp, hI, m6, m7, m8, m9, hJ, hK, hL, hM, hN, na, hO, nb, hP, nc int32
	var nd, aN, ne, hQ, hR, hS, nf, ng, D, hT, nh, ni, hU, hV, hW, c9 int32
	var nj, hX, nk, da, eh, db, dc, hY, g, dd, cf, k, l, n, i, av int32
	var nl, nm, hZ, nn, ei, h0, ej, h1, ek, h2, el, h3, h4, no, np, nq int32
	var h5, h6, h, em, h7, nr, ns, h8, h9, de, ia, nt, en, df, ib, nu int32
	var ic, eo, id, ie, cg, nv, nw, nx, ny, ep, ig, ih, ii, nz, nA, nB int32
	var dg, ij, dh, ik, eq, il, er, im, in, io, ch, ci, cj, ip, iq, B int32
	var ir, is, nC, nD, di, bq, it, nE, br, nF, ck, iu, nG, nH, iv, iw int32
	var ix, iy, iz, iA, S, T, U, iB, iC, iD, iE, iF, iG, nI, iH, nJ int32
	var iI, nK, nL, aO, iJ, nM, nN, iK, nO, nP, iL, iM, aP, iN, iO, iP int32
	var iQ, iR, nQ, iS, nR, iT, es, et, eu, iU, iV, nS, nT, nU, nV, nW int32
	var s, t, u, v, nX, iW, nY, iX, nZ, n0, bs, iY, iZ, i0, n1, n2 int32
	var i1, n3, i2, n4, n5, ae, n6, i3, n7, i4, n8, n9, K, i5, i6, oa int32
	var ob, oc, od, i7, i8, i9, ja, jb, oe, jc, of, jd, og, oh, aQ, je int32
	var oi, oj, ok, jf, jg, ol, jh, om, ji, on, oo, af, op, jj, oq, jk int32
	var or, os, L, jl, jm, ot, ou, ov, ow, jn, jo, jp, jq, jr, js, ox int32
	var jt, oy, ju, oz, oA, ag, oB, jv, oC, jw, oD, oE, aR, jx, jy, oF int32
	var dj, jz, jA, jB, jC, oG, jD, oH, jE, oI, oJ, aS, oK, oL, oM, oN int32
	var jF, oO, oP, jG, N, jH, jI, oQ, oR, oS, oT, jJ, jK, jL, oU, ev int32
	var oV, cl, jM, jN, oW, oX, oY, jO, ah, oZ, o0, ew, ex, jP, jQ, jR int32
	var jS, jT, bt, cm, jU, dk, jV, jW, jX, jY, jZ, j0, j1, j2, aw, ax int32
	var dl, dm, dn, do, dp, dq, ey, ez, eA, eB, eC, eD, eE, j3, eF, eG int32
	var eH, j4, j5, o1, o2, o3, o4, o5, bu, bv, bw, bx, by, bz, bA, bB int32
	var j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, bC, kh, ki, kj, o6 int32
	var kk, o7, kl, o8, o9, ai, pa, km, pb, kn, pc, pd, aT, ko, kp, pe int32
	var dr, kq, kr, ks, kt, ku, kv, cn, kw, kx, ky, kz, kA, kB, eI, eJ int32
	var eK, ds, co, cp, cq, cr, cs, ct, cu, dt, eL, cv, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, kC, kD, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, kE, kF, cw, cx, cy, cz, cA, cB, cC, cD, cE, bN, bO, bP, bQ int32
	var bR, bS, bT, bU, bV, eV, eW, eX, eY, du, eZ, e0, e1, e2, e3, e4 int32
	var e5, kG, ay, az, aA, aB, aC, aD, aE, aF, aG, kH, kI, cF, cG, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, dv, dw, dx, dy, dz, dA, dB, dC, dD int32
	var dE, kJ, kK, aj, ak, al, am, an, ao, ap, aq, ar, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, kL, kM, a3, a4, a5, a6, a7, a8, a9, ba, cP int32
	var kN, kO, kP, bW, bX, dF, V, W, X, Y, O, Z, aa, ab, kQ, pf int32
	var e6, dG, dH, dI, dJ, dK, e7, dL, dM, kR, bb, bc, bd, be, bf, bg int32
	var bh, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, as, ac, dN, k2, k3 int32
	var k4, cQ, cR int32
	var pg int64
	_, _, _, _, _, _, _, _ = lb, le, mw, mz, ny, nB, nW, o5
	e8 = 0
	k5 = m.G0
	b = k5 - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e8
	k6 = m.G1
	pg = *(*int64)(unsafe.Add(a, uint32(k6)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = pg
	if l3 == e8 {
		goto ac
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dO < 0 {
		goto d
	}
	if dO == 0 {
		goto ac
	}
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	cU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cU + 15894
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cU + 104833
	lc = m.G12
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, cU+104287, b+96)
	a = m.M
d:
	k4 = m.G1
	Fn868(m, k4+15875, 289, k4+2649)
	a = m.M
	cQ = 0
	cR = b
n:
	m.G0 = cR + 176
	return cQ
e:
	dN = *(*int32)(unsafe.Add(a, uint32(ac)+156))
	if dN == 0 {
		cQ = as
		cR = ac
		goto n
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < k2 {
		cQ = as
		cR = ac
		goto n
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = k3
	if k3 != 0 {
		cQ = as
		cR = ac
		goto n
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	cQ = as
	cR = ac
	goto n
bC:
	fe = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[1])))
	dQ = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[2])))
	lg = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, lf, dQ, lg)
	a = m.M
	if bY == 0 {
		goto bD
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ff {
		E = bY
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ff + 1
	E = bY
ae:
	lk = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[3])))
	ll = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if fj == 0 {
		goto bE
	}
	lm = m.T0[fj].(func(*base.Module, int32, int32) int32)(m, c, fi)
	a = m.M
	aI = lm
bF:
	fk = 296
	dR = 0
	if aI == dR {
		eW = E
		eX = dR
		eY = fk
		goto y
	}
	fl = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	dS = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[4])))
	lp = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, lo, dS, lp)
	a = m.M
	if bZ == 0 {
		goto bG
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fm {
		bi = bZ
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fm + 1
	bi = bZ
af:
	lt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	lu = m.G21
	if lt == lu {
		goto bH
	}
	ft = b + 164
	b0 = E
	bj = 0
	fu = -2147483646
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	P = Fn878(m, b0, ft, fu)
	a = m.M
	if bj == 0 {
		goto z
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fv {
		goto z
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fw
	if fw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
z:
	fx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fx {
		goto ag
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fy
	if fy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ag:
	fz = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fz {
		goto ah
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fA
	if fA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ah:
	fB = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fB {
		goto ai
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = fC
	if fC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ai:
	cV = 0
	if P == cV {
		kP = cV
		goto aj
	}
	lv = m.G9
	if P == lv {
		goto ak
	}
	lw = m.G10
	if P == lw {
		goto ak
	}
	lx = m.G5
	if P != lx {
		goto bJ
	}
ak:
	ly = m.G9
	fF = base.B2i32(P == ly)
bK:
	fG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fG {
		goto al
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fH
	if fH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
al:
	if fF == 0 {
		goto bL
	}
	lz = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[5])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fJ == 0 {
		goto bM
	}
	lB = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, c, fI)
	a = m.M
	ad = lB
bN:
	if ad != 0 {
		goto bO
	}
	bW = cV
	bX = 298
h:
	dF = 0
	V = dF
	W = b
	X = bW
	Y = dF
	O = d
	Z = bX
	aa = dF
	ab = dF
a:
	kQ = m.G1
	Fn868(m, kQ+15875, Z, kQ+2649)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(O)))
	e6 = pf
	dG = V
	dH = 0
	dI = W
	dJ = X
	dK = Y
	e7 = O
	dL = aa
	dM = ab
bP:
	if 1073741823 < e6 {
		bb = dG
		bc = dH
		bd = dI
		be = dJ
		bf = dK
		bg = dL
		bh = dM
		goto A
	}
	kR = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = kR
	if kR != 0 {
		bb = dG
		bc = dH
		bd = dI
		be = dJ
		bf = dK
		bg = dL
		bh = dM
		goto A
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	bb = dG
	bc = dH
	bd = dI
	be = dJ
	bf = dK
	bg = dL
	bh = dM
A:
	if be == 0 {
		goto B
	}
	kS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < kS {
		goto B
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = kT
	if kT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
B:
	if bf == 0 {
		goto C
	}
	kU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < kU {
		goto C
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = kV
	if kV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
C:
	if bb == 0 {
		goto D
	}
	kW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < kW {
		goto D
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = kX
	if kX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
D:
	if bg == 0 {
		goto E
	}
	kY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kY {
		goto E
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kZ
	if kZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
E:
	if bh == 0 {
		as = bc
		ac = bd
		goto e
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < k0 {
		as = bc
		ac = bd
		goto e
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = k1
	if k1 != 0 {
		as = bc
		ac = bd
		goto e
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	as = bc
	ac = bd
	goto e
bQ:
	if aH == 0 {
		goto d
	}
	fc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < fc {
		goto d
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = fd
	if fd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto d
F:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto bC
	}
	fb = m.G1
	Fn868(m, fb+15875, 294, fb+2649)
	a = m.M
	as = 0
	ac = b
	goto e
ac:
	if l2 != 1 {
		goto bB
	}
	cT = *(*int32)(unsafe.Add(a, uint32(l1)))
	fa = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fa {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fa + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cT
	c = cT
	goto F
ad:
	k7 = m.G1
	k8 = Fn1009(m, l3, l1+l2<<2, b+160, b+156, l2, dO, k7+15894)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if k8 < 0 {
		goto bQ
	}
	if l2 != 0 {
		c = aH
		goto F
	}
	if aH != 0 {
		c = aH
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cS + 15894
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cS + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cS + 104833
	k9 = m.G12
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, cS+104287, b+128)
	a = m.M
	goto d
bA:
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	e9 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < e9 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = e9 + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dP
	goto ad
aj:
	bW = kP
	bX = 296
	goto h
am:
	kP = 0
	goto aj
bD:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto bT
	}
	lh = m.G16
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_GivenExceptionMatches(m, fg, li)
	a = m.M
	if lj == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bT:
	fh = Fn871(m, dQ)
	a = m.M
	if fh == 0 {
		goto am
	}
	E = fh
	goto ae
bE:
	ln = m.Env.PyObject_GetAttr(m, c, fi)
	a = m.M
	aI = ln
	goto bF
o:
	cP = 0
	if ba == cP {
		V = a3
		W = a4
		X = a5
		Y = a6
		O = a7
		Z = a8
		aa = a9
		ab = cP
		goto a
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kN {
		V = a3
		W = a4
		X = a5
		Y = a6
		O = a7
		Z = a8
		aa = a9
		ab = cP
		goto a
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kO
	if kO != 0 {
		V = a3
		W = a4
		X = a5
		Y = a6
		O = a7
		Z = a8
		aa = a9
		ab = cP
		goto a
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	V = a3
	W = a4
	X = a5
	Y = a6
	O = a7
	Z = a8
	aa = a9
	ab = cP
	goto a
i:
	kL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kL {
		a3 = aV
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = aZ
		a8 = a0
		a9 = a1
		ba = a2
		goto o
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kM
	if kM != 0 {
		a3 = aV
		a4 = aW
		a5 = aX
		a6 = aY
		a7 = aZ
		a8 = a0
		a9 = a1
		ba = a2
		goto o
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	a3 = aV
	a4 = aW
	a5 = aX
	a6 = aY
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
	goto o
b:
	if aj == 0 {
		a3 = ak
		a4 = al
		a5 = am
		a6 = an
		a7 = ao
		a8 = ap
		a9 = aq
		ba = ar
		goto o
	}
	aU = aj
	aV = ak
	aW = al
	aX = am
	aY = an
	aZ = ao
	a0 = ap
	a1 = aq
	a2 = ar
	goto i
an:
	kJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < kJ {
		aj = dv
		ak = dw
		al = dx
		am = dy
		an = dz
		ao = dA
		ap = dC
		aq = dD
		ar = dE
		goto b
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = kK
	if kK != 0 {
		aj = dv
		ak = dw
		al = dx
		am = dy
		an = dz
		ao = dA
		ap = dC
		aq = dD
		ar = dE
		goto b
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	aj = dv
	ak = dw
	al = dx
	am = dy
	an = dz
	ao = dA
	ap = dC
	aq = dD
	ar = dE
	goto b
p:
	if cL == 0 {
		aj = cF
		ak = cG
		al = cH
		am = cI
		an = cJ
		ao = cK
		ap = cM
		aq = cN
		ar = cO
		goto b
	}
	dv = cF
	dw = cG
	dx = cH
	dy = cI
	dz = cJ
	dA = cK
	dB = cL
	dC = cM
	dD = cN
	dE = cO
	goto an
f:
	kH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < kH {
		cF = ay
		cG = az
		cH = b
		cI = aB
		cJ = aC
		cK = d
		cL = aD
		cM = aE
		cN = aF
		cO = aG
		goto p
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = kI
	if kI != 0 {
		cF = ay
		cG = az
		cH = b
		cI = aB
		cJ = aC
		cK = d
		cL = aD
		cM = aE
		cN = aF
		cO = aG
		goto p
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	cF = ay
	cG = az
	cH = b
	cI = aB
	cJ = aC
	cK = d
	cL = aD
	cM = aE
	cN = aF
	cO = aG
	goto p
G:
	kG = 0
	ay = kG
	az = eZ
	aA = e0
	aB = e1
	aC = e2
	aD = e3
	aE = e4
	aF = e5
	aG = kG
	goto f
y:
	du = 0
	eZ = du
	e0 = eW
	e1 = eX
	e2 = du
	e3 = du
	e4 = eY
	e5 = du
	goto G
ao:
	eV = 0
	eZ = eV
	e0 = E
	e1 = dR
	e2 = eV
	e3 = aI
	e4 = fk
	e5 = eV
	goto G
bG:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto bU
	}
	lq = m.G16
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_GivenExceptionMatches(m, fn, lr)
	a = m.M
	if ls == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bU:
	fo = Fn871(m, dS)
	a = m.M
	if fo == 0 {
		goto ao
	}
	bi = fo
	goto af
bH:
	dT = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fp = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fp {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = fp + 1
bV:
	fq = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < fq {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = fq + 1
bW:
	fr = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fr {
		goto ap
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fs
	if fs != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	ft = b + 160
	b0 = dT
	bj = dU
	fu = 3
	goto bI
j:
	if bP == 0 {
		cF = bN
		cG = bO
		cH = b
		cI = bQ
		cJ = bR
		cK = d
		cL = bS
		cM = bT
		cN = bU
		cO = bV
		goto p
	}
	ay = bN
	az = bO
	aA = bP
	aB = bQ
	aC = bR
	aD = bS
	aE = bT
	aF = bU
	aG = bV
	goto f
k:
	bN = cw
	bO = cD
	bP = cx
	bQ = cA
	bR = cC
	bS = cy
	bT = cz
	bU = cE
	bV = cB
	goto j
H:
	if bF == 0 {
		cw = bD
		cx = bE
		cy = bG
		cz = bH
		cA = bI
		cB = bJ
		cC = bK
		cD = bL
		cE = bM
		goto k
	}
	kE = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < kE {
		cw = bD
		cx = bE
		cy = bG
		cz = bH
		cA = bI
		cB = bJ
		cC = bK
		cD = bL
		cE = bM
		goto k
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = kF
	if kF != 0 {
		cw = bD
		cx = bE
		cy = bG
		cz = bH
		cA = bI
		cB = bJ
		cC = bK
		cD = bL
		cE = bM
		goto k
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	cw = bD
	cx = bE
	cy = bG
	cz = bH
	cA = bI
	cB = bJ
	cC = bK
	cD = bL
	cE = bM
	goto k
I:
	kC = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < kC {
		goto aq
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = kD
	if kD != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aq:
	bD = eL
	bE = eM
	bF = eN
	bG = eO
	bH = eP
	bI = eQ
	bJ = eR
	bK = eS
	bL = eT
	bM = eU
	goto H
l:
	dt = 0
	eL = dt
	cv = co
	eM = dt
	eN = cp
	eO = dt
	eP = cq
	eQ = cr
	eR = dt
	eS = cs
	eT = ct
	eU = cu
	goto I
J:
	ds = 0
	co = eI
	cp = ds
	cq = eJ
	cr = eK
	cs = ds
	ct = ds
	cu = ds
	goto l
bJ:
	fD = 0
	fE = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if fD <= fE {
		fF = fE
		goto bK
	}
	eI = P
	eJ = 296
	eK = fD
	goto J
ar:
	e6 = kw
	dG = kx
	dH = d
	dI = b
	dJ = ky
	dK = kz
	e7 = d
	dL = kA
	dM = kB
	goto bP
as:
	ki = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ki {
		goto at
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kj
	if kj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
at:
	if kh == 0 {
		goto q
	}
	o6 = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[5])))
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(o7)+72))
	if kl == 0 {
		goto bX
	}
	o8 = m.T0[kl].(func(*base.Module, int32, int32) int32)(m, c, kk)
	a = m.M
	ai = o8
bY:
	if ai != 0 {
		goto bZ
	}
	bW = 0
	bX = 299
	goto h
au:
	bC = 0
	bN = bC
	bO = bC
	bP = ke
	bQ = bC
	bR = bC
	bS = bC
	bT = kf
	bU = bC
	bV = kg
	goto j
bL:
	fQ = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[1])))
	dV = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[2])))
	lM = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, lL, dV, lM)
	a = m.M
	if b1 == 0 {
		goto b0
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fR {
		G = b1
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fR + 1
	G = b1
av:
	lQ = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[3])))
	lR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(lR)+72))
	if fV == 0 {
		goto b1
	}
	lS = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, c, fU)
	a = m.M
	aJ = lS
b2:
	if aJ != 0 {
		goto b3
	}
	b2 = 0
	aU = G
	aV = b2
	aW = b
	aX = b2
	aY = b2
	aZ = d
	a0 = 302
	a1 = b2
	a2 = b2
	goto i
bM:
	lC = m.Env.PyObject_GetAttr(m, c, fI)
	a = m.M
	ad = lC
	goto bN
bO:
	lD = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[6])))
	lE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(lE)+72))
	if fL == 0 {
		goto b4
	}
	lF = m.T0[fL].(func(*base.Module, int32, int32) int32)(m, ad, fK)
	a = m.M
	F = lF
b5:
	if F != 0 {
		goto b6
	}
	eI = ad
	eJ = 298
	eK = 0
	goto J
b4:
	lG = m.Env.PyObject_GetAttr(m, ad, fK)
	a = m.M
	F = lG
	goto b5
b6:
	fM = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fM {
		goto aw
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fN
	if fN != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aw:
	lH = m.G9
	if F == lH {
		goto ax
	}
	lI = m.G10
	if F == lI {
		goto ax
	}
	lJ = m.G5
	if F != lJ {
		goto b7
	}
ax:
	lK = m.G9
	kh = base.B2i32(F == lK)
	goto as
b7:
	fO = 0
	fP = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if fO <= fP {
		kh = fP
		goto as
	}
	ke = F
	kf = 298
	kg = fO
	goto au
ay:
	bW = cV
	bX = 302
	goto h
b0:
	fS = m.Env.PyErr_Occurred(m)
	a = m.M
	if fS == 0 {
		goto b8
	}
	lN = m.G16
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_GivenExceptionMatches(m, fS, lO)
	a = m.M
	if lP == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	fT = Fn871(m, dV)
	a = m.M
	if fT == 0 {
		goto ay
	}
	G = fT
	goto av
b1:
	lT = m.Env.PyObject_GetAttr(m, c, fU)
	a = m.M
	aJ = lT
	goto b2
b3:
	aK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aK == 0 {
		b3 = 0
		dv = G
		dw = b3
		dx = b
		dy = b3
		dz = b3
		dA = d
		dB = aJ
		dC = 302
		dD = b3
		dE = b3
		goto an
	}
	lU = m.G27
	fW = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < fW {
		goto b9
	}
	lV = m.G27
	*(*int32)(unsafe.Add(a, uint32(lV))) = fW + 1
b9:
	lW = m.G27
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = lW
	lX = m.G35
	fX = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < fX {
		goto ca
	}
	lY = m.G35
	*(*int32)(unsafe.Add(a, uint32(lY))) = fX + 1
ca:
	lZ = m.G35
	*(*int32)(unsafe.Add(a, uint32(aK)+20)) = lZ
	l4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	l5 = m.G21
	if l4 == l5 {
		goto cb
	}
	b4 = G
	f2 = b + 164
	bk = 0
	f3 = -2147483646
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bk
	Q = Fn878(m, b4, f2, f3)
	a = m.M
	if bk == 0 {
		goto K
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < f4 {
		goto K
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = f5
	if f5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
K:
	f6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f6 {
		goto az
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = f7
	if f7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
az:
	f8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < f8 {
		goto aA
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = f9
	if f9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aA:
	ga = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < ga {
		goto aB
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gb
	if gb != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
aB:
	if Q != 0 {
		goto cd
	}
	bW = 0
	bX = 302
	goto h
cb:
	dW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(G)+12))
	fY = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < fY {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = fY + 1
ce:
	fZ = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < fZ {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = fZ + 1
cf:
	f0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < f0 {
		goto aC
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = f1
	if f1 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	b4 = dW
	f2 = b + 160
	bk = dX
	f3 = 3
	goto cc
cd:
	l6 = m.G9
	if Q == l6 {
		goto aD
	}
	l7 = m.G10
	if Q == l7 {
		goto aD
	}
	l8 = m.G5
	if Q != l8 {
		goto cg
	}
aD:
	l9 = m.G9
	ge = base.B2i32(Q == l9)
ch:
	gf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gf {
		goto aE
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gg
	if gg != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aE:
	if ge != 0 {
		goto ci
	}
	cW = 0
	o = cW
	p = cW
	q = cW
	r = cW
cj:
	hk = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[1])))
	ec = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[2])))
	mR = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, mQ, ec, mR)
	a = m.M
	if cc == 0 {
		goto ck
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < hl {
		C = cc
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = hl + 1
	C = cc
aF:
	mV = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[3])))
	mW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if hp == 0 {
		goto cl
	}
	mX = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, c, ho)
	a = m.M
	au = mX
cm:
	ed = 307
	c8 = 0
	if au == c8 {
		ey = c8
		ez = o
		eA = C
		eB = p
		eC = q
		eD = ed
		eE = r
		goto L
	}
	hq = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[1])))
	ee = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[7])))
	m0 = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, mZ, ee, m0)
	a = m.M
	if cd == 0 {
		goto cn
	}
	hr = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hr {
		bn = cd
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = hr + 1
	bn = cd
aG:
	m4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m5 = m.G21
	if m4 == m5 {
		goto co
	}
	hy = b + 164
	ce = C
	bo = 0
	hz = -2147483646
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bo
	R = Fn878(m, ce, hy, hz)
	a = m.M
	if bo == 0 {
		goto M
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < hA {
		goto M
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = hB
	if hB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
M:
	hC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hC {
		goto aH
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hD
	if hD != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	hE = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < hE {
		goto aI
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = hF
	if hF != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aI:
	hG = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hG {
		goto aJ
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = hH
	if hH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aJ:
	bp = 0
	hI = 307
	if R == bp {
		V = o
		W = b
		X = p
		Y = q
		O = d
		Z = hI
		aa = r
		ab = bp
		goto a
	}
	m6 = m.G9
	if R == m6 {
		goto aK
	}
	m7 = m.G10
	if R == m7 {
		goto aK
	}
	m8 = m.G5
	if R != m8 {
		goto cq
	}
aK:
	m9 = m.G9
	hL = base.B2i32(R == m9)
cr:
	hM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hM {
		goto aL
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hN
	if hN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aL:
	if hL == 0 {
		goto aM
	}
	na = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[3])))
	nb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if hP == 0 {
		goto cs
	}
	nc = m.T0[hP].(func(*base.Module, int32, int32) int32)(m, c, hO)
	a = m.M
	aN = nc
ct:
	if aN == 0 {
		V = o
		W = b
		X = p
		Y = q
		O = d
		Z = hI
		aa = r
		ab = bp
		goto a
	}
	ne = m.G47
	hQ = m.Env.PyObject_IsSubclass(m, aN, ne)
	a = m.M
	if hQ != -1 {
		goto cu
	}
	aU = aN
	aV = o
	aW = b
	aX = p
	aY = q
	aZ = d
	a0 = 307
	a1 = r
	a2 = 0
	goto i
cg:
	gc = 0
	gd = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if gc <= gd {
		ge = gd
		goto ch
	}
	ke = Q
	kf = 302
	kg = gc
	goto au
aN:
	bW = 0
	bX = 303
	goto h
aO:
	ay = j6
	az = j7
	aA = j8
	aB = j9
	aC = ka
	aD = kb
	aE = kc
	aF = kd
	aG = 0
	goto f
g:
	j6 = bu
	j7 = bA
	j8 = bv
	j9 = by
	ka = bz
	kb = bw
	kc = bx
	kd = bB
	goto aO
N:
	j4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < j4 {
		goto aP
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = j5
	if j5 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aP:
	o1 = Fn1018(m)
	a = m.M
	if o1 != 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eG
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eF
	o2 = m.G1
	o3 = m.G22
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o5 = m.Env.PyErr_Format(m, o4, o2+45284, b+80)
	a = m.M
cv:
	bD = e
	bE = 0
	bF = bl
	bG = eH
	bH = 303
	bI = y
	bJ = 0
	bK = z
	bL = x
	bM = j
	goto H
aQ:
	V = o
	W = b
	X = p
	Y = q
	O = d
	Z = 307
	aa = r
	ab = 0
	goto a
L:
	j3 = 0
	ay = ey
	az = ez
	aA = eA
	aB = eB
	aC = eC
	aD = j3
	aE = eD
	aF = eE
	aG = j3
	goto f
ci:
	gh = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[1])))
	dY = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[8])))
	mb = *(*int32)(unsafe.Add(a, uint32(dY)+12))
	b5 = m.Env.X_PyDict_GetItem_KnownHash(m, ma, dY, mb)
	a = m.M
	if b5 == 0 {
		goto cw
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gi {
		w = b5
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gi + 1
	w = b5
aR:
	gl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	mf = m.G32
	if gl == mf {
		goto cx
	}
	mg = m.G31
	if gl != mg {
		goto cy
	}
cx:
	gm = *(*int32)(unsafe.Add(a, uint32(w)))
	if gm <= 1073741823 {
		goto cz
	}
	e = w
	c1 = 0
	b6 = 0
O:
	c2 = 0
	x = c2
	y = c2
	z = c2
	j = c2
	at = c1
aS:
	if b6 != 0 {
		goto cA
	}
	mj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	mk = m.G32
	gt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if mj != mk {
		goto cB
	}
	if gt <= at {
		goto r
	}
	ml = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d2 = *(*int32)(unsafe.Add(a, uint32(ml+at<<2)))
	gu = *(*int32)(unsafe.Add(a, uint32(d2)))
	if gu < 1073741824 {
		gw = gu
		d4 = d2
		goto aT
	}
	d5 = d2
aU:
	f = d5
	d6 = at + 1
cC:
	gB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mp = m.G31
	if gB == mp {
		goto cD
	}
	mq = m.G32
	if gB != mq {
		goto cE
	}
	gC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gC != 3 {
		b7 = gC
		goto aV
	}
	gD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gE {
		d7 = gD
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = gE + 1
	mr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d7 = mr
cF:
	c4 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < gF {
		gG = d7
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = gF + 1
	ms = *(*int32)(unsafe.Add(a, uint32(f)+12))
	gG = ms
cG:
	d8 = *(*int32)(unsafe.Add(a, uint32(gG)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(d8)))
	if gH <= 1073741823 {
		eb = d8
		gP = c3
		gQ = c4
		gR = gH
		goto aW
	}
	b8 = d8
	b9 = c3
	ca = c4
aX:
	gS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gS {
		H = b8
		I = b9
		J = ca
		goto s
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gT
	if gT == 0 {
		g0 = b8
		g1 = f
		g2 = b9
		g3 = ca
		goto aY
	}
	H = b8
	I = b9
	J = ca
s:
	if y == 0 {
		goto P
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < g4 {
		goto P
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g5
	if g5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
P:
	if z == 0 {
		goto Q
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < g6 {
		goto Q
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = g7
	if g7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	if x == 0 {
		goto R
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < g8 {
		goto R
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = g9
	if g9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
R:
	mG = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[5])))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hb = *(*int32)(unsafe.Add(a, uint32(mH)+72))
	if hb == 0 {
		goto cH
	}
	mI = m.T0[hb].(func(*base.Module, int32, int32) int32)(m, c, ha)
	a = m.M
	aL = mI
cI:
	hc = 0
	if aL != 0 {
		goto cJ
	}
	aj = e
	ak = H
	al = b
	am = I
	an = J
	ao = d
	ap = 304
	aq = j
	ar = hc
	goto b
cw:
	gj = m.Env.PyErr_Occurred(m)
	a = m.M
	if gj == 0 {
		goto cK
	}
	mc = m.G16
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	me = m.Env.PyErr_GivenExceptionMatches(m, gj, md)
	a = m.M
	if me == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cK:
	gk = Fn871(m, dY)
	a = m.M
	if gk == 0 {
		goto aN
	}
	w = gk
	goto aR
aZ:
	if 1073741823 < d1 {
		e = cY
		c1 = cZ
		b6 = c0
		goto O
	}
	gs = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gs
	if gs != 0 {
		e = cY
		c1 = cZ
		b6 = c0
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = cY
	c1 = cZ
	b6 = c0
	goto O
cy:
	gq = 303
	dZ = 0
	cX = m.Env.PyObject_GetIter(m, w)
	a = m.M
	if cX == dZ {
		eW = w
		eX = dZ
		eY = gq
		goto y
	}
	mh = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(mh)+112))
	if gr != 0 {
		goto cL
	}
	d0 = 0
	ey = cX
	ez = d0
	eA = w
	eB = dZ
	eC = d0
	eD = gq
	eE = d0
	goto L
cz:
	gn = gm + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = gn
	gp = 0
	cY = w
	d1 = gn
	cZ = gp
	c0 = gp
	goto aZ
cL:
	mi = *(*int32)(unsafe.Add(a, uint32(w)))
	cY = cX
	d1 = mi
	cZ = -1
	c0 = gr
	goto aZ
cM:
	aj = e
	ak = H
	al = b
	am = I
	an = J
	ao = d
	ap = 306
	aq = aM
	ar = hj
	goto b
r:
	gz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gz {
		goto a0
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gA
	if gA != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	o = x
	p = y
	q = z
	r = j
	goto cj
cA:
	gx = m.T0[b6].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if gx != 0 {
		f = gx
		d6 = at
		goto cC
	}
	gy = m.Env.PyErr_Occurred(m)
	a = m.M
	if gy == 0 {
		goto r
	}
	mm = m.G23
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = Fn893(m, gy, mn)
	a = m.M
	if mo != 0 {
		goto cN
	}
	aU = e
	aV = x
	aW = b
	aX = y
	aY = z
	aZ = d
	a0 = 303
	a1 = j
	a2 = 0
	goto i
aT:
	*(*int32)(unsafe.Add(a, uint32(d4))) = gw + 1
	d5 = d4
	goto aU
cB:
	if gt <= at {
		goto r
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(e+16+at<<2)))
	gv = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < gv {
		d5 = d3
		goto aU
	}
	gw = gv
	d4 = d3
	goto aT
cN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
aY:
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
	H = g0
	I = g2
	J = g3
	goto s
cO:
	gU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gU {
		goto a1
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gV
	if gV != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a1:
	mA = m.G1
	gW = 0
	mB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(mB)+112))
	bl = m.T0[c7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bl != 0 {
		goto cP
	}
	eF = mA + 21920
	eG = 0
	eH = gW
	goto N
a2:
	bu = e
	bv = f
	bw = 0
	bx = 303
	by = y
	bz = z
	bA = x
	bB = j
	goto g
cE:
	A = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if A != 0 {
		goto cO
	}
	goto a2
aW:
	*(*int32)(unsafe.Add(a, uint32(eb))) = gR + 1
	b8 = eb
	b9 = gP
	ca = gQ
	goto aX
cQ:
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gM = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < gM {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = gM + 1
cR:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gN {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = gN + 1
cS:
	ea = *(*int32)(unsafe.Add(a, uint32(f)+24))
	gO = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741824 <= gO {
		b8 = ea
		b9 = c5
		ca = c6
		goto aX
	}
	eb = ea
	gP = c5
	gQ = c6
	gR = gO
	goto aW
aV:
	if b7 < 4 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	mt = m.G1
	mu = m.G22
	mv = *(*int32)(unsafe.Add(a, uint32(mu)))
	mw = m.Env.PyErr_Format(m, mv, mt+104371, b+48)
	a = m.M
	goto a2
cD:
	gI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gI == 3 {
		goto cQ
	}
	b7 = gI
	goto aV
cT:
	d9 = 0
	gJ = 303
	if b7 < d9 {
		bu = e
		bv = f
		bw = d9
		bx = gJ
		by = y
		bz = z
		bA = x
		bB = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b7
	gK = m.G1
	if b7 == 1 {
		goto cU
	}
	gL = 21920
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gK + gL
	mx = m.G22
	my = *(*int32)(unsafe.Add(a, uint32(mx)))
	mz = m.Env.PyErr_Format(m, my, gK+45284, b+64)
	a = m.M
	bu = e
	bv = f
	bw = d9
	bx = gJ
	by = y
	bz = z
	bA = x
	bB = j
	goto g
cU:
	gL = 104833
	goto cV
cP:
	mC = m.G1
	bm = m.T0[c7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bm == 0 {
		eF = mC + 104833
		eG = 1
		eH = gW
		goto N
	}
	mD = m.G1
	cb = m.T0[c7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cb == 0 {
		eF = mD + 21920
		eG = 2
		eH = bm
		goto N
	}
	gX = 0
	mE = m.T0[c7].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	mF = Fn1016(m, mE, 3)
	a = m.M
	if !(gX <= mF) {
		eL = e
		cv = cb
		eM = gX
		eN = bl
		eO = bm
		eP = 303
		eQ = y
		eR = A
		eS = z
		eT = x
		eU = j
		goto I
	}
	gY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gY {
		H = cb
		I = bl
		J = bm
		goto s
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gZ
	if gZ != 0 {
		H = cb
		I = bl
		J = bm
		goto s
	}
	g0 = cb
	g1 = A
	g2 = bl
	g3 = bm
	goto aY
cH:
	mJ = m.Env.PyObject_GetAttr(m, c, ha)
	a = m.M
	aL = mJ
	goto cI
cJ:
	mK = m.Env.PyObject_GetOptionalAttr(m, aL, I, b+160)
	a = m.M
	if mK != 0 {
		goto cW
	}
	mL = m.G5
	hd = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < hd {
		goto cX
	}
	mM = m.G5
	*(*int32)(unsafe.Add(a, uint32(mM))) = hd + 1
cX:
	mN = m.G5
	aM = mN
cY:
	hf = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hf {
		goto a3
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hg
	if hg != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a3:
	if j == 0 {
		goto S
	}
	hh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hh {
		goto S
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hi
	if hi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	mO = m.Env.PyObject_IsInstance(m, aM, J)
	a = m.M
	switch mO + 1 {
	case 0:
		aj = e
		ak = H
		al = b
		am = I
		an = J
		ao = d
		ap = 305
		aq = aM
		ar = hc
		goto b
	case 1:
		x = H
		y = I
		z = J
		j = aM
		at = d6
		goto aS
	default:
	}
	hj = 0
	mP = m.Env.PyDict_SetItem(m, d, H, aM)
	a = m.M
	if hj <= mP {
		x = H
		y = I
		z = J
		j = aM
		at = d6
		goto aS
	}
	goto cM
cW:
	he = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if he != 0 {
		aM = he
		goto cY
	}
	j6 = e
	j7 = H
	j8 = aL
	j9 = I
	ka = J
	kb = 0
	kc = 304
	kd = j
	goto aO
ck:
	hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if hm == 0 {
		goto cZ
	}
	mS = m.G16
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_GivenExceptionMatches(m, hm, mT)
	a = m.M
	if mU == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cZ:
	hn = Fn871(m, ec)
	a = m.M
	if hn == 0 {
		goto aQ
	}
	C = hn
	goto aF
cl:
	mY = m.Env.PyObject_GetAttr(m, c, ho)
	a = m.M
	au = mY
	goto cm
cn:
	hs = m.Env.PyErr_Occurred(m)
	a = m.M
	if hs == 0 {
		goto a4
	}
	m1 = m.G16
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)))
	m3 = m.Env.PyErr_GivenExceptionMatches(m, hs, m2)
	a = m.M
	if m3 != 0 {
		goto c0
	}
	ay = c8
	az = o
	aA = C
	aB = p
	aC = q
	aD = au
	aE = ed
	aF = r
	aG = 0
	goto f
a4:
	ht = Fn871(m, ee)
	a = m.M
	if ht != 0 {
		bn = ht
		goto aG
	}
	ay = c8
	az = o
	aA = C
	aB = p
	aC = q
	aD = au
	aE = ed
	aF = r
	aG = 0
	goto f
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
co:
	ef = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < hu {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = hu + 1
c1:
	hv = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hv {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = hv + 1
c2:
	hw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hw {
		goto a5
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hx
	if hx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a5:
	hy = b + 160
	ce = ef
	bo = eg
	hz = 3
	goto cp
cq:
	hJ = 0
	hK = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if hJ <= hK {
		hL = hK
		goto cr
	}
	aj = R
	ak = o
	al = b
	am = p
	an = q
	ao = d
	ap = 307
	aq = r
	ar = hJ
	goto b
t:
	eZ = dp
	e0 = dl
	e1 = dn
	e2 = do
	e3 = 0
	e4 = dm
	e5 = dq
	goto G
u:
	nX = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[5])))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if iX == 0 {
		goto c3
	}
	nZ = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, c, iW)
	a = m.M
	bs = nZ
c4:
	iY = 312
	if bs == 0 {
		aw = iY
		ax = bp
		goto c
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iZ {
		goto a6
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = i0
	if i0 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a6:
	n1 = m.G5
	if bs == n1 {
		goto m
	}
	n2 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[5])))
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if i2 == 0 {
		goto c5
	}
	n4 = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, c, i1)
	a = m.M
	ae = n4
c6:
	if ae == 0 {
		aw = iY
		ax = bp
		goto c
	}
	n6 = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[9])))
	n7 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if i4 == 0 {
		goto c7
	}
	n8 = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, ae, i3)
	a = m.M
	K = n8
c8:
	if K != 0 {
		goto c9
	}
	dl = ae
	dm = 312
	dn = s
	do = t
	dp = u
	dq = v
	goto t
aM:
	s = p
	t = q
	u = o
	v = r
	goto u
cs:
	nd = m.Env.PyObject_GetAttr(m, c, hO)
	a = m.M
	aN = nd
	goto ct
cu:
	hR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hR {
		goto a7
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hS
	if hS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a7:
	if hQ != 0 {
		goto aM
	}
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[10])))
	D = Fn856(m, ng)
	a = m.M
	if D == 0 {
		V = o
		W = b
		X = p
		Y = q
		O = d
		Z = 308
		aa = r
		ab = 0
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nh = m.G32
	if hT == nh {
		goto da
	}
	ni = m.G31
	if hT != ni {
		goto db
	}
da:
	hU = *(*int32)(unsafe.Add(a, uint32(D)))
	if hU <= 1073741823 {
		goto dc
	}
	g = D
	dd = 0
	cf = 0
T:
	k = o
	l = p
	n = q
	i = r
	av = dd
a8:
	if cf != 0 {
		goto dd
	}
	nl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nm = m.G32
	hZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if nl != nm {
		goto de
	}
	if hZ <= av {
		goto v
	}
	nn = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(nn+av<<2)))
	h0 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if h0 < 1073741824 {
		ek = ei
		h2 = h0
		goto a9
	}
	el = ei
ba:
	h = el
	em = av + 1
df:
	h7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nr = m.G31
	if h7 == nr {
		goto dg
	}
	ns = m.G32
	if h7 != ns {
		goto dh
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if h8 != 3 {
		cg = h8
		goto bb
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	de = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < ia {
		en = h9
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = ia + 1
	nt = *(*int32)(unsafe.Add(a, uint32(h)+12))
	en = nt
di:
	df = *(*int32)(unsafe.Add(a, uint32(en)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < ib {
		ic = en
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = ib + 1
	nu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ic = nu
dj:
	eo = *(*int32)(unsafe.Add(a, uint32(ic)+8))
	id = *(*int32)(unsafe.Add(a, uint32(eo)))
	if id <= 1073741823 {
		er = eo
		im = de
		in = df
		io = id
		goto bc
	}
	ch = eo
	ci = de
	cj = df
bd:
	ip = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ip {
		S = ch
		T = ci
		U = cj
		goto w
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iq
	if iq == 0 {
		ix = h
		iy = ch
		iz = ci
		iA = cj
		goto be
	}
	S = ch
	T = ci
	U = cj
w:
	if l == 0 {
		goto U
	}
	iB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < iB {
		goto U
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = iC
	if iC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
U:
	if n == 0 {
		goto V
	}
	iD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iD {
		goto V
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iE
	if iE != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if k == 0 {
		goto W
	}
	iF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iF {
		goto W
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iG
	if iG != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	nI = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[5])))
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if iI == 0 {
		goto dk
	}
	nK = m.T0[iI].(func(*base.Module, int32, int32) int32)(m, c, iH)
	a = m.M
	aO = nK
dl:
	iJ = 0
	if aO != 0 {
		goto dm
	}
	iM = 0
dn:
	bN = iM
	bO = S
	bP = g
	bQ = T
	bR = U
	bS = 0
	bT = 309
	bU = i
	bV = iJ
	goto j
bf:
	if 1073741823 < eh {
		g = da
		dd = db
		cf = dc
		goto T
	}
	hY = eh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hY
	if hY != 0 {
		g = da
		dd = db
		cf = dc
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = da
	dd = db
	cf = dc
	goto T
db:
	c9 = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if c9 != 0 {
		goto do
	}
	aU = D
	aV = o
	aW = b
	aX = p
	aY = q
	aZ = d
	a0 = 308
	a1 = r
	a2 = 0
	goto i
dc:
	hV = hU + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = hV
	hW = 0
	da = D
	eh = hV
	db = hW
	dc = hW
	goto bf
do:
	nj = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(nj)+112))
	if hX == 0 {
		ey = D
		ez = o
		eA = c9
		eB = p
		eC = q
		eD = 308
		eE = r
		goto L
	}
	nk = *(*int32)(unsafe.Add(a, uint32(D)))
	da = c9
	eh = nk
	db = -1
	dc = hX
	goto bf
X:
	iU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iU {
		goto bg
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iV
	if iV != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bg:
	nS = Fn1018(m)
	a = m.M
	if nS != 0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eu
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = es
	nT = m.G1
	nU = m.G22
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_Format(m, nV, nT+45284, b+32)
	a = m.M
dp:
	bD = 0
	bE = g
	bF = bq
	bG = et
	bH = 308
	bI = l
	bJ = 0
	bK = n
	bL = k
	bM = i
	goto H
dq:
	iT = 0
	bN = iT
	bO = S
	bP = g
	bQ = T
	bR = U
	bS = iT
	bT = 311
	bU = aP
	bV = iS
	goto j
v:
	h5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h5 {
		s = l
		t = n
		u = k
		v = i
		goto u
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = h6
	if h6 != 0 {
		s = l
		t = n
		u = k
		v = i
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	s = l
	t = n
	u = k
	v = i
	goto u
dd:
	h3 = m.T0[cf].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if h3 != 0 {
		h = h3
		em = av
		goto df
	}
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto v
	}
	no = m.G23
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	nq = Fn893(m, h4, np)
	a = m.M
	if nq != 0 {
		goto dr
	}
	dl = g
	dm = 308
	dn = l
	do = n
	dp = k
	dq = i
	goto t
a9:
	*(*int32)(unsafe.Add(a, uint32(ek))) = h2 + 1
	el = ek
	goto ba
de:
	if hZ <= av {
		goto v
	}
	ej = *(*int32)(unsafe.Add(a, uint32(g+16+av<<2)))
	h1 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < h1 {
		el = ej
		goto ba
	}
	ek = ej
	h2 = h1
	goto a9
dr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
be:
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
	S = iy
	T = iz
	U = iA
	goto w
ds:
	ir = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ir {
		goto bh
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = is
	if is != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bh:
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	di = *(*int32)(unsafe.Add(a, uint32(nD)+112))
	bq = m.T0[di].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if bq != 0 {
		goto dt
	}
	it = 0
	es = nC + 21920
	et = it
	eu = it
	goto X
bi:
	bu = h
	bv = g
	bw = 0
	bx = 308
	by = l
	bz = n
	bA = k
	bB = i
	goto g
dh:
	B = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if B != 0 {
		goto ds
	}
	goto bi
bc:
	*(*int32)(unsafe.Add(a, uint32(er))) = io + 1
	ch = er
	ci = im
	cj = in
	goto bd
du:
	dg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ij = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ij {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = ij + 1
dv:
	dh = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ik = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ik {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = ik + 1
dw:
	eq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	il = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741824 <= il {
		ch = eq
		ci = dg
		cj = dh
		goto bd
	}
	er = eq
	im = dg
	in = dh
	io = il
	goto bc
bb:
	if cg < 4 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	nv = m.G1
	nw = m.G22
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = m.Env.PyErr_Format(m, nx, nv+104371, b)
	a = m.M
	goto bi
dg:
	ie = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ie == 3 {
		goto du
	}
	cg = ie
	goto bb
dx:
	ep = 0
	ig = 308
	if cg < ep {
		bu = h
		bv = g
		bw = ep
		bx = ig
		by = l
		bz = n
		bA = k
		bB = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cg
	ih = m.G1
	if cg == 1 {
		goto dy
	}
	ii = 21920
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ih + ii
	nz = m.G22
	nA = *(*int32)(unsafe.Add(a, uint32(nz)))
	nB = m.Env.PyErr_Format(m, nA, ih+45284, b+16)
	a = m.M
	bu = h
	bv = g
	bw = ep
	bx = ig
	by = l
	bz = n
	bA = k
	bB = i
	goto g
dy:
	ii = 104833
	goto dz
dt:
	nE = m.G1
	br = m.T0[di].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if br == 0 {
		es = nE + 104833
		et = 0
		eu = 1
		goto X
	}
	nF = m.G1
	ck = m.T0[di].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	if ck == 0 {
		es = nF + 21920
		et = br
		eu = 2
		goto X
	}
	iu = 0
	nG = m.T0[di].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	nH = Fn1016(m, nG, 3)
	a = m.M
	if !(iu <= nH) {
		eL = iu
		cv = ck
		eM = g
		eN = bq
		eO = br
		eP = 308
		eQ = l
		eR = B
		eS = n
		eT = k
		eU = i
		goto I
	}
	iv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iv {
		S = ck
		T = bq
		U = br
		goto w
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iw
	if iw != 0 {
		S = ck
		T = bq
		U = br
		goto w
	}
	ix = B
	iy = ck
	iz = bq
	iA = br
	goto be
dk:
	nL = m.Env.PyObject_GetAttr(m, c, iH)
	a = m.M
	aO = nL
	goto dl
bj:
	iN = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iN {
		goto bk
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iO
	if iO != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bk:
	if i == 0 {
		goto Y
	}
	iP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iP {
		goto Y
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iQ
	if iQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	iR = 0
	nQ = m.Env.PyObject_IsInstance(m, aP, U)
	a = m.M
	switch nQ + 1 {
	case 0:
		bN = iR
		bO = S
		bP = g
		bQ = T
		bR = U
		bS = iR
		bT = 310
		bU = aP
		bV = iJ
		goto j
	case 1:
		k = S
		l = T
		n = U
		i = aP
		av = em
		goto a8
	default:
	}
	iS = 0
	nR = m.Env.PyDict_SetItem(m, d, S, aP)
	a = m.M
	if iS <= nR {
		k = S
		l = T
		n = U
		i = aP
		av = em
		goto a8
	}
	goto dq
dm:
	nM = m.Env.PyObject_GetOptionalAttr(m, aO, T, b+160)
	a = m.M
	if nM != 0 {
		goto dA
	}
	nN = m.G5
	iK = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < iK {
		goto dB
	}
	nO = m.G5
	*(*int32)(unsafe.Add(a, uint32(nO))) = iK + 1
dB:
	nP = m.G5
	aP = nP
	goto bj
dA:
	iL = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if iL != 0 {
		aP = iL
		goto bj
	}
	iM = aO
	goto dn
c3:
	n0 = m.Env.PyObject_GetAttr(m, c, iW)
	a = m.M
	bs = n0
	goto c4
c:
	V = u
	W = b
	X = s
	Y = t
	O = d
	Z = aw
	aa = v
	ab = ax
	goto a
m:
	ol = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[5])))
	om = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(om)+72))
	if ji == 0 {
		goto dC
	}
	on = m.T0[ji].(func(*base.Module, int32, int32) int32)(m, c, jh)
	a = m.M
	af = on
dD:
	if af != 0 {
		goto dE
	}
	aw = 314
	ax = bp
	goto c
c5:
	n5 = m.Env.PyObject_GetAttr(m, c, i1)
	a = m.M
	ae = n5
	goto c6
c7:
	n9 = m.Env.PyObject_GetAttr(m, ae, i3)
	a = m.M
	K = n9
	goto c8
c9:
	i5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < i5 {
		goto bl
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = i6
	if i6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bl:
	oa = m.G9
	if K == oa {
		goto bm
	}
	ob = m.G10
	if K == ob {
		goto bm
	}
	oc = m.G5
	if K != oc {
		goto dF
	}
bm:
	od = m.G9
	i9 = base.B2i32(K == od)
dG:
	ja = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ja {
		goto bn
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jb
	if jb != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bn:
	if i9 == 0 {
		goto m
	}
	oe = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[11])))
	of = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if jd == 0 {
		goto dH
	}
	og = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, c, jc)
	a = m.M
	aQ = og
dI:
	if aQ != 0 {
		goto dJ
	}
	aw = 313
	ax = 0
	goto c
dF:
	i7 = 0
	i8 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if i7 <= i8 {
		i9 = i8
		goto dG
	}
	co = K
	cp = i7
	cq = 312
	cr = s
	cs = t
	ct = u
	cu = v
	goto l
dH:
	oh = m.Env.PyObject_GetAttr(m, c, jc)
	a = m.M
	aQ = oh
	goto dI
dJ:
	je = 0
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[9])))
	ok = m.Env.PyDict_SetItem(m, d, oj, aQ)
	a = m.M
	if !(je <= ok) {
		co = aQ
		cp = je
		cq = 313
		cr = s
		cs = t
		ct = u
		cu = v
		goto l
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jf {
		goto m
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jg
	if jg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto m
dC:
	oo = m.Env.PyObject_GetAttr(m, c, jh)
	a = m.M
	af = oo
	goto dD
dE:
	op = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[6])))
	oq = *(*int32)(unsafe.Add(a, uint32(af)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(oq)+72))
	if jk == 0 {
		goto dK
	}
	or = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, af, jj)
	a = m.M
	L = or
dL:
	if L != 0 {
		goto dM
	}
	co = af
	cp = 0
	cq = 314
	cr = s
	cs = t
	ct = u
	cu = v
	goto l
dK:
	os = m.Env.PyObject_GetAttr(m, af, jj)
	a = m.M
	L = os
	goto dL
dM:
	jl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jl {
		goto bo
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jm
	if jm != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bo:
	ot = m.G9
	if L == ot {
		goto bp
	}
	ou = m.G10
	if L == ou {
		goto bp
	}
	ov = m.G5
	if L != ov {
		goto dN
	}
bp:
	ow = m.G9
	jq = base.B2i32(L == ow)
dO:
	jr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < jr {
		goto bq
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = js
	if js != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bq:
	if jq == 0 {
		goto x
	}
	ox = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[5])))
	oy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(oy)+72))
	if ju == 0 {
		goto dP
	}
	oz = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, c, jt)
	a = m.M
	ag = oz
dQ:
	if ag != 0 {
		goto dR
	}
	aw = 315
	ax = 0
	goto c
dN:
	jn = 0
	jo = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if jn <= jo {
		jq = jo
		goto dO
	}
	jp = 0
	cw = jp
	cx = L
	cy = jp
	cz = 314
	cA = s
	cB = jn
	cC = t
	cD = u
	cE = v
	goto k
x:
	oG = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[12])))
	oH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(oH)+72))
	if jE == 0 {
		goto dS
	}
	oI = m.T0[jE].(func(*base.Module, int32, int32) int32)(m, c, jD)
	a = m.M
	aS = oI
dT:
	if aS != 0 {
		goto dU
	}
	aw = 316
	ax = 0
	goto c
dP:
	oA = m.Env.PyObject_GetAttr(m, c, jt)
	a = m.M
	ag = oA
	goto dQ
dR:
	oB = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[6])))
	oC = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(oC)+72))
	if jw == 0 {
		goto dV
	}
	oD = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, ag, jv)
	a = m.M
	aR = oD
dW:
	if aR != 0 {
		goto dX
	}
	dl = ag
	dm = 315
	dn = s
	do = t
	dp = u
	dq = v
	goto t
dV:
	oE = m.Env.PyObject_GetAttr(m, ag, jv)
	a = m.M
	aR = oE
	goto dW
dX:
	jx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jx {
		goto br
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jy
	if jy != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
br:
	oF = m.G1
	dj = Fn1017(m, oF+878576, d, aR)
	a = m.M
	if dj == 0 {
		co = aR
		cp = 0
		cq = 315
		cr = s
		cs = t
		ct = u
		cu = v
		goto l
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jz {
		goto bs
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jA
	if jA != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bs:
	jB = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < jB {
		goto x
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = jC
	if jC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
	goto x
dS:
	oJ = m.Env.PyObject_GetAttr(m, c, jD)
	a = m.M
	aS = oJ
	goto dT
dU:
	oK = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[13])))
	oM = m.Env.PyObject_GetOptionalAttr(m, aS, oL, b+160)
	a = m.M
	if oM != 0 {
		goto dY
	}
	oN = m.G5
	jF = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < jF {
		goto dZ
	}
	oO = m.G5
	*(*int32)(unsafe.Add(a, uint32(oO))) = jF + 1
dZ:
	oP = m.G5
	N = oP
d0:
	jH = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jH {
		goto bt
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jI
	if jI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bt:
	oQ = m.G9
	if N == oQ {
		goto bu
	}
	oR = m.G10
	if N == oR {
		goto bu
	}
	oS = m.G5
	if N != oS {
		goto d1
	}
bu:
	oT = m.G9
	jK = base.B2i32(N == oT)
d2:
	if jK == 0 {
		goto Z
	}
	jL = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	ev = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[14])))
	oV = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, oU, ev, oV)
	a = m.M
	if cl == 0 {
		goto d3
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jM {
		ah = cl
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = jM + 1
	ah = cl
bv:
	oZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	o0 = m.G21
	if oZ == o0 {
		goto d4
	}
	jT = b + 160 | 4
	bt = 0
	cm = ah
	jU = -2147483645
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bt
	dk = Fn878(m, cm, jT, jU)
	a = m.M
	if bt == 0 {
		goto aa
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jV {
		goto aa
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jW
	if jW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aa:
	jX = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jX {
		goto bw
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jY
	if jY != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bw:
	if dk == 0 {
		goto ab
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < jZ {
		goto Z
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = j0
	if j0 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
Z:
	j1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if j1 <= 1073741823 {
		goto d6
	}
	bb = u
	bc = d
	bd = b
	be = s
	bf = t
	bg = v
	bh = N
	goto A
dY:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if jG != 0 {
		N = jG
		goto d0
	}
	dl = aS
	dm = 316
	dn = s
	do = t
	dp = u
	dq = v
	goto t
d1:
	jJ = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if 0 <= jJ {
		jK = jJ
		goto d2
	}
	aw = 317
	ax = N
	goto c
ab:
	aw = 318
	ax = N
	goto c
d3:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN == 0 {
		goto d7
	}
	oW = m.G16
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	oY = m.Env.PyErr_GivenExceptionMatches(m, jN, oX)
	a = m.M
	if oY == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	jO = Fn871(m, ev)
	a = m.M
	if jO == 0 {
		goto ab
	}
	ah = jO
	goto bv
d4:
	ew = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < jP {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = jP + 1
d8:
	jQ = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < jQ {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = jQ + 1
d9:
	jR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jR {
		goto bx
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jS
	if jS != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bx:
	jT = b + 160
	bt = ex
	cm = ew
	jU = 4
	goto d5
d6:
	j2 = j1 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = j2
	kw = j2
	kx = u
	ky = s
	kz = t
	kA = v
	kB = N
	goto ar
q:
	ku = *(*int32)(unsafe.Add(a, uint32(d)))
	if ku <= 1073741823 {
		goto ea
	}
	as = d
	ac = b
	goto e
bX:
	o9 = m.Env.PyObject_GetAttr(m, c, kk)
	a = m.M
	ai = o9
	goto bY
bZ:
	pa = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[6])))
	pb = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(pb)+72))
	if kn == 0 {
		goto eb
	}
	pc = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, ai, km)
	a = m.M
	aT = pc
ec:
	if aT != 0 {
		goto ed
	}
	eW = ai
	eX = 0
	eY = 299
	goto y
eb:
	pd = m.Env.PyObject_GetAttr(m, ai, km)
	a = m.M
	aT = pd
	goto ec
ed:
	ko = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ko {
		goto by
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kp
	if kp != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
by:
	pe = m.G1
	dr = Fn1017(m, pe+878576, d, aT)
	a = m.M
	if dr == 0 {
		eI = aT
		eJ = 299
		eK = 0
		goto J
	}
	kq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kq {
		goto bz
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kr
	if kr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bz:
	ks = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < ks {
		goto q
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = kt
	if kt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	goto q
ea:
	kv = ku + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = kv
	cn = 0
	kw = kv
	kx = cn
	ky = cn
	kz = cn
	kA = cn
	kB = cn
	goto ar
}
func Fn1508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var lB, c, fj, lC, cG, fk, dY, fl, dZ, fm, lD, lE, d0, fn, d1, fo int32
	var cH, lF, lG, lH, lI, lJ, fp, d2, d3, fq, lK, fr, fs, d4, aG, aH int32
	var lL, lM, lN, lO, ft, u, h, cI, G, lP, d5, W, lQ, fu, d6, fv int32
	var d7, fw, lR, X, w, x, fx, fy, lS, lT, bF, fz, fA, fB, fC, fD int32
	var fE, fF, fG, L, fH, bG, fI, bH, fJ, C, s, fK, lU, d8, lV, bI int32
	var fL, fM, lW, lX, lY, fN, t, lZ, l4, l5, l6, fO, l7, fP, d9, fQ int32
	var ea, eb, fR, fS, ec, fT, l8, bJ, fU, ed, ee, fV, l9, fW, ef, aI int32
	var ma, mb, mc, cJ, eg, fX, eh, fY, md, fZ, ei, f0, me, f1, bK, ej int32
	var mf, cK, f2, f3, mg, mh, cL, f4, f5, f6, f7, f8, f9, ek, cM, ga int32
	var gb, gc, gd, ge, cN, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq int32
	var cO, gr, gs, gt, gu, gv, gw, gx, N, gy, i, gz, el, mi, mj, O int32
	var gA, gB, bL, gC, gD, gE, mk, ml, mm, mn, mo, em, gF, mp, mq, v int32
	var gG, gH, gI, gJ, mr, ms, gK, gL, cP, gM, mt, gN, en, gO, gP, bM int32
	var mu, mv, mw, mx, eo, gQ, gR, gS, my, mz, mA, cQ, gT, ep, gU, eq int32
	var gV, gW, bN, bO, gX, gY, y, gZ, g0, mB, er, Y, bP, g1, mC, mD int32
	var Z, g2, g3, g4, g5, g6, b, d, g7, mE, g8, mF, mG, mH, mI, bQ int32
	var es, g9, ha, mJ, hb, mK, mL, mM, mN, mO, hc, mP, hd, mQ, bR, he int32
	var mR, hf, mS, hg, mT, mU, mV, bS, et, hh, hi, mW, hj, mX, mY, mZ int32
	var m0, m1, hk, m2, hl, m3, bT, hm, m4, hn, m5, ho, m6, m7, m8, bU int32
	var eu, hp, hq, m9, hr, na, nb, nc, nd, ne, hs, nf, ht, ng, bV, hu int32
	var hv, nh, hw, ni, nj, nk, hx, hy, nl, nm, nn, cR, hz, hA, no, aa int32
	var np, hB, nq, ev, nr, bW, hC, hD, ns, nt, nu, hE, H, nv, hF, nw int32
	var hG, nx, ny, I, ew, ex, ey, ez, eA, hH, hI, hJ, nz, nA, bX, bY int32
	var hK, hL, eB, eC, hM, hN, ab, P, cS, cT, eD, bZ, hO, hP, hQ, hR int32
	var hS, eE, hT, hU, hV, b0, hW, hX, nB, nC, nD, b1, eF, hY, eG, hZ int32
	var h0, h1, h2, b2, h3, eH, eI, eJ, nE, nF, eK, h4, nG, nH, eL, h5 int32
	var nI, nJ, b3, h6, cU, h7, nK, nL, nM, h8, nN, nO, eM, Q, h9, aJ int32
	var ia, ib, ic, id, ie, ig, nP, nQ, nR, ih, ii, nS, nT, cV, nU, aK int32
	var ac, eN, eO, ij, ik, b4, nV, nW, nX, il, nY, nZ, eP, im, cW, in int32
	var io, ip, j, n0, eQ, n1, iq, n2, ir, is, z, A, eR, it, n3, iu int32
	var iv, n4, n5, iw, n6, ix, iy, n7, n8, iz, n9, iA, iB, iC, oa, ob int32
	var iD, iE, oc, iF, od, iG, oe, iH, of, og, oh, oi, oj, ok, ol, om int32
	var on, oo, op, D, b5, iI, iJ, oq, eS, iK, or, os, e, f, aL, g int32
	var ot, iL, ou, iM, ov, ow, aM, iN, iO, iP, ox, oy, iQ, oz, iR, oA int32
	var oB, ad, iS, iT, iU, iV, oC, oD, R, oE, iW, oF, iX, oG, oH, E int32
	var iY, iZ, oI, i0, oJ, i1, oK, oL, ae, i2, i3, i4, i5, i6, i7, i8 int32
	var eT, oM, oN, eU, eV, i9, ja, jb, jc, aN, jd, je, cX, oO, af, jf int32
	var b6, jg, jh, ji, jj, jk, jl, eW, jm, jn, jo, jp, eX, jq, jr, eY int32
	var js, oP, jt, oQ, ju, oR, oS, aO, jv, jw, jx, oT, oU, jy, oV, jz int32
	var oW, oX, ag, jA, jB, jC, jD, oY, oZ, S, o0, jE, o1, jF, o2, o3 int32
	var F, jG, jH, o4, jI, o5, jJ, o6, o7, ah, o8, o9, eZ, e0, jK, jL int32
	var jM, jN, cY, jO, jP, aP, pa, ai, jQ, b7, jR, jS, jT, jU, jV, jW int32
	var e1, jX, jY, jZ, j0, e2, j1, j2, e3, j3, pb, j4, pc, j5, pd, pe int32
	var aQ, j6, j7, j8, pf, pg, j9, ph, ka, pi, pj, aR, kb, kc, pk, pl int32
	var kd, pm, ke, pn, po, T, pp, kf, pq, kg, pr, ps, aj, B, cZ, kh int32
	var ki, kj, kk, kl, pt, pu, U, pv, km, pw, kn, px, py, J, e4, ko int32
	var kp, pz, pA, e5, e6, kq, kr, ks, kt, ku, kv, c0, aS, pB, ak, kw int32
	var b8, kx, ky, kz, kA, kB, kC, kD, e7, kE, kF, kG, kH, c1, c2, c3 int32
	var c4, c5, c6, k, l, n, o, p, q, r, kI, e8, kJ, kK, kL, kM int32
	var kN, kO, kP, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj int32
	var kQ, kR, b9, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var kS, kT, e9, fa, fb, fc, fd, kU, kV, kW, kX, kY, dk, fe, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, kZ, k0, k1, pC int32
	var k2, k3, pD, pE, pF, al, ff, fg, V, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, k4, k5, bk, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var k6, k7, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, k8, k9, cl, cm, cn, co, cp, cq int32
	var cr, cs, ct, cu, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, la, lb int32
	var cv, cw, cx, cy, cz, cA, cB, cC, dS, lc, fh, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, ld, le, az, K, aA, aB, aC, aD, aE, aF, lf, lg int32
	var lh, li, lj, lk, ll, lm, ln, lo, lp, lq, dT, lr, ls, dU, lt, lu int32
	var cD, dV, pG, pH, pI, dW, lv, lw, dX, lx, ly, lz, cE, cF int32
	var pJ int64
	var lA, fi, pK float64
	_, _, _, _, _, _, _, _ = lH, mh, mo, mx, mA, on, pF, pI
	lB = m.G0
	c = lB - 160
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 0
	fj = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = lC
	pJ = *(*int64)(unsafe.Add(a, uint32(fj)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = pJ
	if l3 == 0 {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cG < 0 {
		goto n
	}
	if cG == 0 {
		goto ar
	}
	fk = l1 + l2<<2
	switch l2 {
	case 0:
		goto bz
	case 1:
		goto as
	case 2:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(c+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 2
	cH = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cH + 52982
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = cH + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = cH + 21920
	lF = m.G12
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	lH = m.Env.PyErr_Format(m, lG, cH+104287, c+80)
	a = m.M
o:
	dX = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if dX == 0 {
		goto G
	}
	lx = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < lx {
		goto G
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ly
	if ly != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
G:
	lz = m.G1
	Fn1222(m, lz+52668, 702, lz+1806)
	a = m.M
	cE = c
	cF = 0
p:
	m.G0 = cE + 160
	return cF
n:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if dW == 0 {
		goto o
	}
	lv = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < lv {
		goto o
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = lw
	if lw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
	goto o
g:
	*(*int32)(unsafe.Add(a, uint32(c+128))) = cD
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 2
	dV = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dV + 52982
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = dV + 3020
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dV + 21920
	pG = m.G12
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	pI = m.Env.PyErr_Format(m, pH, dV+104287, c+112)
	a = m.M
	goto n
bC:
	cD = aG + 2
	goto g
bD:
	cD = aG + 3
	goto g
q:
	u = *(*int32)(unsafe.Add(a, uint32(c)+156))
	h = *(*int32)(unsafe.Add(a, uint32(c)+152))
	cI = c + 140
	G = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(G)+92))
	d5 = lP
bE:
	W = *(*int32)(unsafe.Add(a, uint32(d5)))
	if W == 0 {
		goto bF
	}
	lQ = m.G5
	if W != lQ {
		goto bG
	}
bF:
	fu = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if fu != 0 {
		d5 = fu
		goto bE
	}
	d6 = 0
	X = d6
	w = d6
	x = d6
bH:
	fx = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fx {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fx + 1
bI:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = fy
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = u
	bF = m.Env.PyObject_VectorcallMethod(m, lT, c+136, int32(-2147483647), fy)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fz {
		goto at
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fA
	if fA != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
at:
	if bF == 0 {
		goto bJ
	}
	if w == 0 {
		goto H
	}
	fB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fB {
		goto H
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fC
	if fC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if X == 0 {
		goto I
	}
	fD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fD {
		goto I
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fE
	if fE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	if x == 0 {
		i = bF
		goto e
	}
	fF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fF {
		i = bF
		goto e
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fG
	if fG != 0 {
		i = bF
		goto e
	}
	gy = bF
bK:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = gy
e:
	gz = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gz {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gz + 1
bL:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = el
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = i
	O = m.Env.PyObject_VectorcallMethod(m, mj, c+136, int32(-2147483647), el)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
au:
	if O != 0 {
		goto bM
	}
	bL = 0
	k = bL
	l = 708
	n = el
	o = bL
	p = bL
	q = bL
	r = bL
a:
	kI = m.G1
	Fn1222(m, kI+52668, l, kI+1806)
	a = m.M
	bw = k
	bx = c
	by = 0
	bz = i
	bA = n
	bB = o
	bC = p
	bD = q
	bE = r
J:
	ld = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ld {
		az = bw
		K = bx
		aA = by
		aB = bA
		aC = bB
		aD = bC
		aE = bD
		aF = bE
		goto K
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = le
	if le != 0 {
		az = bw
		K = bx
		aA = by
		aB = bA
		aC = bB
		aD = bC
		aE = bD
		aF = bE
		goto K
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	az = bw
	K = bx
	aA = by
	aB = bA
	aC = bB
	aD = bC
	aE = bD
	aF = bE
K:
	if aF == 0 {
		goto L
	}
	lf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lf {
		goto L
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lg
	if lg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
L:
	if az == 0 {
		goto M
	}
	lh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lh {
		goto M
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = li
	if li != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
M:
	if aC == 0 {
		goto N
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lj {
		goto N
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lk
	if lk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
N:
	if aE == 0 {
		goto O
	}
	ll = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < ll {
		goto O
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = lm
	if lm != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
O:
	if aD == 0 {
		goto P
	}
	ln = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ln {
		goto P
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lo
	if lo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
P:
	if aB == 0 {
		goto Q
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lp {
		goto Q
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lq
	if lq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
Q:
	dT = *(*int32)(unsafe.Add(a, uint32(K)+152))
	if dT == 0 {
		goto R
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < lr {
		goto R
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = ls
	if ls != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
R:
	dU = *(*int32)(unsafe.Add(a, uint32(K)+156))
	if dU == 0 {
		cE = K
		cF = aA
		goto p
	}
	lt = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < lt {
		cE = K
		cF = aA
		goto p
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = lu
	if lu != 0 {
		cE = K
		cF = aA
		goto p
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
	cE = K
	cF = aA
	goto p
av:
	fp = (2 - l2) & 3
	if fp == 0 {
		d4 = l2
		goto bN
	}
	d2 = l2
	d3 = c + 152 + l2<<2
	fq = fp
bO:
	lK = *(*int32)(unsafe.Add(a, uint32(d3)))
	if lK == 0 {
		cD = d2
		goto g
	}
	fr = d2 + 1
	fs = fq + -1
	if fs != 0 {
		d2 = fr
		d3 = d3 + 4
		fq = fs
		goto bO
	}
	d4 = fr
bN:
	if uint32(l2+1) < 3 {
		goto q
	}
	aG = d4
	aH = c + 152 + d4<<2
bP:
	lL = *(*int32)(unsafe.Add(a, uint32(aH)))
	if lL == 0 {
		cD = aG
		goto g
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aH+4)))
	if lM != 0 {
		goto bQ
	}
	cD = aG + 1
	goto g
bz:
	lI = m.G1
	lJ = Fn1434(m, l3, fk, c+136, c+152, l2, cG, lI+52982)
	a = m.M
	if lJ < 0 {
		goto n
	}
	goto av
ar:
	if l2 != 2 {
		goto bB
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	fn = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < fn {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = fn + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < fo {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = fo + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = d1
	goto q
as:
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	fm = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < fm {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = fm + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = dZ
	lD = m.G1
	lE = Fn1434(m, l3, fk, c+136, c+152, l2, cG, lD+52982)
	a = m.M
	if lE < 0 {
		goto n
	}
	if 1 < uint32(l2) {
		goto q
	}
	goto av
bA:
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < fl {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = fl + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = dY
	goto as
bQ:
	lN = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	if lN == 0 {
		goto bC
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	if lO == 0 {
		goto bD
	}
	ft = aG + 4
	if ft != 2 {
		aG = ft
		aH = aH + 16
		goto bP
	}
	goto q
bG:
	fv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fv {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = fv + 1
bV:
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < fw {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = fw + 1
bW:
	lR = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	X = W
	w = d7
	x = lR
	goto bH
r:
	lc = m.G1
	Fn1222(m, lc+52668, dS, lc+1806)
	a = m.M
	fh = 0
	if cx == fh {
		az = cv
		K = cw
		aA = fh
		aB = cy
		aC = cz
		aD = cA
		aE = cB
		aF = cC
		goto K
	}
	bw = cv
	bx = cw
	by = fh
	bz = cx
	bA = cy
	bB = cz
	bC = cA
	bD = cB
	bE = cC
	goto J
aw:
	la = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < la {
		cv = dI
		cw = dJ
		cx = dK
		cy = dL
		cz = dM
		cA = dN
		cB = dO
		cC = dP
		dS = dQ
		goto r
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = lb
	if lb != 0 {
		cv = dI
		cw = dJ
		cx = dK
		cy = dL
		cz = dM
		cA = dN
		cB = dO
		cC = dP
		dS = dQ
		goto r
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
	cv = dI
	cw = dJ
	cx = dK
	cy = dL
	cz = dM
	cA = dN
	cB = dO
	cC = dP
	dS = dQ
	goto r
s:
	if cu == 0 {
		cv = cl
		cw = cm
		cx = cn
		cy = co
		cz = cp
		cA = cq
		cB = cr
		cC = cs
		dS = ct
		goto r
	}
	dI = cl
	dJ = cm
	dK = cn
	dL = co
	dM = cp
	dN = cq
	dO = cr
	dP = cs
	dQ = ct
	dR = cu
	goto aw
ax:
	k8 = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < k8 {
		cl = dx
		cm = dy
		cn = dz
		co = dA
		cp = dB
		cq = dC
		cr = dD
		cs = dE
		ct = dF
		cu = dH
		goto s
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = k9
	if k9 != 0 {
		cl = dx
		cm = dy
		cn = dz
		co = dA
		cp = dB
		cq = dC
		cr = dD
		cs = dE
		ct = dF
		cu = dH
		goto s
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	cl = dx
	cm = dy
	cn = dz
	co = dA
	cp = dB
	cq = dC
	cr = dD
	cs = dE
	ct = dF
	cu = dH
	goto s
t:
	if cj == 0 {
		cl = ca
		cm = cb
		cn = cc
		co = cd
		cp = ce
		cq = cf
		cr = cg
		cs = ch
		ct = ci
		cu = ck
		goto s
	}
	dx = ca
	dy = cb
	dz = cc
	dA = cd
	dB = ce
	dC = cf
	dD = cg
	dE = ch
	dF = ci
	dG = cj
	dH = ck
	goto ax
ay:
	k6 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < k6 {
		ca = dl
		cb = dn
		cc = do
		cd = dp
		ce = dq
		cf = dr
		cg = ds
		ch = dt
		ci = du
		cj = dv
		ck = dw
		goto t
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = k7
	if k7 != 0 {
		ca = dl
		cb = dn
		cc = do
		cd = dp
		ce = dq
		cf = dr
		cg = ds
		ch = dt
		ci = du
		cj = dv
		ck = dw
		goto t
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	ca = dl
	cb = dn
	cc = do
	cd = dp
	ce = dq
	cf = dr
	cg = ds
	ch = dt
	ci = du
	cj = dv
	ck = dw
	goto t
h:
	if bl == 0 {
		ca = bk
		cb = bm
		cc = bn
		cd = bo
		ce = bp
		cf = bq
		cg = br
		ch = bs
		ci = bt
		cj = bu
		ck = bv
		goto t
	}
	dl = bk
	dm = bl
	dn = bm
	do = bn
	dp = bo
	dq = bp
	dr = bq
	ds = br
	dt = bs
	du = bt
	dv = bu
	dw = bv
	goto ay
i:
	k4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < k4 {
		bk = am
		bl = ao
		bm = ap
		bn = aq
		bo = ar
		bp = as
		bq = at
		br = au
		bs = av
		bt = aw
		bu = ax
		bv = ay
		goto h
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = k5
	if k5 != 0 {
		bk = am
		bl = ao
		bm = ap
		bn = aq
		bo = ar
		bp = as
		bq = at
		br = au
		bs = av
		bt = aw
		bu = ax
		bv = ay
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	bk = am
	bl = ao
	bm = ap
	bn = aq
	bo = ar
	bp = as
	bq = at
	br = au
	bs = av
	bt = aw
	bu = ax
	bv = ay
	goto h
S:
	V = 0
	am = V
	an = v
	ao = ff
	ap = c
	aq = i
	ar = V
	as = V
	at = V
	au = V
	av = V
	aw = fg
	ax = V
	ay = V
	goto i
az:
	k0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k0 {
		goto aA
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = k1
	if k1 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aA:
	pC = Fn1232(m)
	a = m.M
	if pC != 0 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = kZ
	k2 = m.G1
	if Y != 0 {
		goto bY
	}
	k3 = 21920
bZ:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = k2 + k3
	pD = m.G22
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_Format(m, pE, k2+45284, c+64)
	a = m.M
bX:
	al = 0
	bk = al
	bl = Y
	bm = c
	bn = i
	bo = al
	bp = al
	bq = al
	br = al
	bs = al
	bt = 708
	bu = al
	bv = 0
	goto h
j:
	if a8 == 0 {
		bk = a7
		bl = a9
		bm = ba
		bn = bb
		bo = bc
		bp = bd
		bq = be
		br = bf
		bs = bg
		bt = bh
		bu = bi
		bv = bj
		goto h
	}
	am = a7
	an = a8
	ao = a9
	ap = ba
	aq = bb
	ar = bc
	as = bd
	at = be
	au = bf
	av = bg
	aw = bh
	ax = bi
	ay = bj
	goto i
T:
	a6 = 0
	a7 = b
	a8 = b
	a9 = a6
	ba = c
	bb = i
	bc = a6
	bd = a6
	be = a6
	bf = fe
	bg = d
	bh = 709
	bi = a6
	bj = a6
	goto j
aB:
	dk = 0
	am = b
	an = kU
	ao = kV
	ap = c
	aq = i
	ar = dk
	as = dk
	at = dk
	au = dk
	av = d
	aw = kW
	ax = kX
	ay = kY
	goto i
U:
	fd = 0
	kU = j
	kV = fd
	kW = 714
	kX = fd
	kY = fd
	goto aB
V:
	fc = 0
	am = b
	an = e9
	ao = fa
	ap = c
	aq = i
	ar = fc
	as = e
	at = g
	au = f
	av = d
	aw = fb
	ax = fc
	ay = fc
	goto i
u:
	kS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kS {
		a7 = aT
		a8 = aU
		a9 = aV
		ba = c
		bb = aW
		bc = aX
		bd = aY
		be = aZ
		bf = a0
		bg = a2
		bh = a3
		bi = a4
		bj = a5
		goto j
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kT
	if kT != 0 {
		a7 = aT
		a8 = aU
		a9 = aV
		ba = c
		bb = aW
		bc = aX
		bd = aY
		be = aZ
		bf = a0
		bg = a2
		bh = a3
		bi = a4
		bj = a5
		goto j
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	a7 = aT
	a8 = aU
	a9 = aV
	ba = c
	bb = aW
	bc = aX
	bd = aY
	be = aZ
	bf = a0
	bg = a2
	bh = a3
	bi = a4
	bj = a5
	goto j
aC:
	b9 = 0
	aT = b
	aU = b9
	aV = b9
	aW = i
	aX = b9
	aY = e
	aZ = g
	a0 = f
	a1 = kQ
	a2 = d
	a3 = kR
	a4 = b9
	a5 = b9
	goto u
W:
	if df == 0 {
		a7 = c7
		a8 = c8
		a9 = c9
		ba = c
		bb = da
		bc = db
		bd = dc
		be = dd
		bf = de
		bg = dg
		bh = dh
		bi = di
		bj = dj
		goto j
	}
	aT = c7
	aU = c8
	aV = c9
	aW = da
	aX = db
	aY = dc
	aZ = dd
	a0 = de
	a1 = df
	a2 = dg
	a3 = dh
	a4 = di
	a5 = dj
	goto u
bJ:
	L = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = 0
	if L != 0 {
		goto b0
	}
	fH = 0
	C = fH
	s = fH
X:
	fK = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[19])))
	d8 = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[20])))
	lV = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, lU, d8, lV)
	a = m.M
	if bI == 0 {
		goto b1
	}
	fL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fL {
		t = bI
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fL + 1
	t = bI
aD:
	if s == t {
		cK = 1
		goto Y
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+84))
	if -1 < l4 {
		goto Z
	}
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+87)))
	if l5&64 == 0 {
		goto Z
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(l6)+84))
	if -1 < fO {
		goto aE
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if l7&64 == 0 {
		goto aE
	}
	fP = 1
	if s == t {
		bJ = fP
		goto k
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if d9 == 0 {
		goto b2
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	if 1 <= fQ {
		goto b3
	}
	fU = 0
b4:
	cK = fU
Y:
	f2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < f2 {
		goto aF
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = f3
	if f3 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aF:
	if L == 0 {
		goto aG
	}
	mg = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if mg == C {
		goto aG
	}
	mh = m.Env.PyException_SetTraceback(m, L, C)
	a = m.M
aG:
	cL = *(*int32)(unsafe.Add(a, uint32(G)+88))
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = L
	if cL == 0 {
		goto aa
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < f4 {
		goto aa
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = f5
	if f5 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aa:
	if s == 0 {
		goto ab
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f6 {
		goto ab
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f7
	if f7 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ab:
	if C == 0 {
		goto ac
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f8 {
		goto ac
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f9
	if f9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ac:
	if cK != 0 {
		goto b5
	}
	ek = 0
	gl = ek
	gm = ek
	gn = ek
	gp = 705
b6:
	gq = *(*int32)(unsafe.Add(a, uint32(G)+92))
	cO = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = X
	if cO == 0 {
		goto ad
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < gr {
		goto ad
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = gs
	if gs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ad:
	if w == 0 {
		goto ae
	}
	gt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gt {
		goto ae
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gu
	if gu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ae:
	gv = 0
	if x == gv {
		goto af
	}
	gw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gw {
		goto af
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gx
	if gx != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
af:
	N = 0
	c7 = N
	c8 = gl
	c9 = gm
	da = gv
	db = N
	dc = N
	dd = N
	de = N
	df = gn
	dg = N
	dh = gp
	di = N
	dj = N
	goto W
b0:
	bG = *(*int32)(unsafe.Add(a, uint32(L)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fI {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fI + 1
b7:
	bH = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if bH == 0 {
		C = 0
		s = bG
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fJ {
		C = bH
		s = bG
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fJ + 1
	C = bH
	s = bG
	goto X
b1:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto b8
	}
	lW = m.G16
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_GivenExceptionMatches(m, fM, lX)
	a = m.M
	if lY == 0 {
		goto b9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b8:
	fN = Fn1225(m, d8)
	a = m.M
	if fN != 0 {
		t = fN
		goto aD
	}
b9:
	gl = L
	gm = C
	gn = s
	gp = 706
	goto b6
Z:
	mf = m.Env.PyErr_GivenExceptionMatches(m, s, t)
	a = m.M
	cK = mf
	goto Y
aE:
	if fO&67108864 == 0 {
		goto Z
	}
	ed = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if 1 <= ed {
		goto ca
	}
	ej = 0
aH:
	cK = ej
	goto Y
k:
	fU = bJ
	goto b4
b2:
	ec = s
cb:
	if ec == 0 {
		goto cc
	}
	fT = *(*int32)(unsafe.Add(a, uint32(ec)+128))
	if fT != t {
		ec = fT
		goto cb
	}
	bJ = fP
	goto k
b3:
	ea = d9 + 16
	eb = fQ + -1
cd:
	fR = *(*int32)(unsafe.Add(a, uint32(ea)))
	fS = base.B2i32(fR == t)
	if fR == t {
		bJ = fS
		goto k
	}
	if eb != 0 {
		ea = ea + 4
		eb = eb + -1
		goto cd
	}
	bJ = fS
	goto k
cc:
	l8 = m.G18
	bJ = base.B2i32(t == l8)
	goto k
ca:
	ee = t + 16
	fV = ed
ce:
	l9 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if s == l9 {
		goto cf
	}
	fW = fV + -1
	if fW != 0 {
		ee = ee + 4
		fV = fW
		goto ce
	}
	ef = 0
cg:
	aI = *(*int32)(unsafe.Add(a, uint32(t+16+ef<<2)))
	ma = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+84))
	if -1 < mb {
		goto l
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+87)))
	if mc&64 == 0 {
		goto l
	}
	cJ = 1
	if s == aI {
		bK = cJ
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if eg == 0 {
		goto ch
	}
	fX = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if fX < 1 {
		goto l
	}
	eh = eg + 16
	fY = fX
ci:
	md = *(*int32)(unsafe.Add(a, uint32(eh)))
	if md == aI {
		bK = cJ
		goto m
	}
	fZ = fY + -1
	if fZ == 0 {
		goto l
	}
	eh = eh + 4
	fY = fZ
	goto ci
cf:
	ej = 1
	goto aH
m:
	ej = bK
	goto aH
cj:
	bK = 0
	goto m
l:
	f1 = ef + 1
	if f1 != ed {
		ef = f1
		goto cg
	}
	goto cj
ch:
	ei = s
ck:
	if ei == 0 {
		goto cl
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(ei)+128))
	if f0 != aI {
		ei = f0
		goto ck
	}
	bK = cJ
	goto m
cl:
	me = m.G18
	if aI == me {
		bK = cJ
		goto m
	}
	goto l
b5:
	cM = *(*int32)(unsafe.Add(a, uint32(G)+88))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(G)+88)) = ga
	if cM == ga {
		goto ag
	}
	gb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gb {
		goto ag
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = gc
	if gc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ag:
	gd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gd {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = gd + 1
cm:
	ge = *(*int32)(unsafe.Add(a, uint32(G)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = X
	if cN == 0 {
		goto ah
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < gf {
		goto ah
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = gg
	if gg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ah:
	if w == 0 {
		goto ai
	}
	gh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gh {
		goto ai
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gi
	if gi != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ai:
	if x == 0 {
		i = u
		goto e
	}
	gj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gj {
		i = u
		goto e
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gk
	if gk == 0 {
		gy = u
		goto bK
	}
	i = u
	goto e
aI:
	c7 = b
	c8 = kK
	c9 = kL
	da = i
	db = 0
	dc = e
	dd = g
	de = f
	df = kM
	dg = d
	dh = kN
	di = kO
	dj = kP
	goto W
aJ:
	kJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kJ {
		bw = b
		bx = c
		by = u
		bz = i
		bA = e8
		bB = e
		bC = g
		bD = f
		bE = d
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = kJ + 1
	bw = b
	bx = c
	by = u
	bz = i
	bA = e8
	bB = e
	bC = g
	bD = f
	bE = d
	goto J
aK:
	e8 = 0
	goto aJ
bM:
	gC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+56))
	if gD == 0 {
		goto cn
	}
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	if gE != 0 {
		goto co
	}
cn:
	mk = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = mk
	ml = m.G1
	mm = m.G12
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	mo = m.Env.PyErr_Format(m, mn, ml+61493, c)
	a = m.M
	em = 0
	ew = em
	ex = O
	ey = em
	ez = em
	eA = 708
aL:
	hH = 0
	i2 = ew
	i3 = ex
	i4 = ey
	i5 = hH
	i6 = hH
	i7 = ez
	i8 = eA
cp:
	eT = 0
	dl = i2
	dm = i3
	dn = c
	do = i
	dp = eT
	dq = i4
	dr = i5
	ds = i6
	dt = i7
	du = i8
	dv = eT
	dw = eT
	goto ay
v:
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	k = b
	l = c1
	n = c3
	o = c4
	p = c5
	q = c6
	r = d
	goto a
aM:
	oP = m.G1
	jt = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[21])))
	oQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if ju == 0 {
		goto cq
	}
	oR = m.T0[ju].(func(*base.Module, int32, int32) int32)(m, h, jt)
	a = m.M
	aO = oR
cr:
	jv = 732
	if aO == 0 {
		k = b
		l = jv
		n = aL
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jw {
		goto aN
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jx
	if jx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aN:
	oT = m.G5
	if aO == oT {
		goto aO
	}
	oU = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[21])))
	oV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(oV)+72))
	if jz == 0 {
		goto cs
	}
	oW = m.T0[jz].(func(*base.Module, int32, int32) int32)(m, h, jy)
	a = m.M
	ag = oW
ct:
	if ag == 0 {
		k = b
		l = jv
		n = aL
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	jA = 0
	jB = Fn1514(m, f, ag)
	a = m.M
	if jA <= jB {
		goto cu
	}
	e9 = ag
	fa = jA
	fb = 732
	goto V
cv:
	oM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	oN = m.G21
	if oM == oN {
		goto cw
	}
	aN = E
	jd = -2147483648
	je = cI
	cX = 0
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cX
	oO = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[22])))
	if af == 0 {
		jm = aN
		jn = ae
		jo = cX
		goto cy
	}
	jf = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < jf {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = jf + 1
cz:
	b6 = m.Env.PyObject_Vectorcall(m, aN, je, jd, af)
	a = m.M
	Fn1174(m, cX)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jg {
		goto aP
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jh
	if jh != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aP:
	ji = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ji {
		goto aQ
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = jj
	if jj != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aQ:
	jk = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jk {
		goto aR
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jl
	if jl != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aR:
	if b6 != 0 {
		goto cA
	}
	eW = 0
	jm = eW
	jn = eW
	jo = eW
cy:
	jp = 0
	kK = jp
	kL = jm
	kM = jn
	kN = 730
	kO = jo
	kP = jp
	goto aI
d:
	aL = 0
	g = Fn1513(m, e, f)
	a = m.M
	if g != 0 {
		goto cB
	}
	k = b
	l = 727
	n = aL
	o = e
	p = 0
	q = f
	r = d
	goto a
w:
	iI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iI {
		goto aS
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iJ
	if iJ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	oq = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[23])))
	iK = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < iK {
		e = b5
		f = eS
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = iK + 1
	or = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[23])))
	e = b5
	f = os
	goto d
c:
	if D == 0 {
		goto U
	}
	b5 = D
	goto w
cC:
	oo = m.G5
	op = m.Env.PyNumber_Add(m, oo, b)
	a = m.M
	D = op
	goto c
aj:
	iD = *(*int32)(unsafe.Add(a, uint32(eQ)+48))
	if iD == 0 {
		goto x
	}
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	if iE == 0 {
		goto x
	}
	oc = m.G37
	iF = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, j, b)
	a = m.M
	if oc != iF {
		D = iF
		goto c
	}
	od = m.G37
	iG = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < iG {
		goto x
	}
	oe = m.G37
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = iH
	if iH != 0 {
		goto x
	}
	of = m.G37
	m.Env.X_Py_Dealloc(m, of)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 43
	og = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(og)+12))
	oi = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oj
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = oh
	ok = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 136
	ol = m.G12
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_Format(m, om, ok+104678, c+16)
	a = m.M
	goto U
ak:
	pK = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ob = m.Env.PyFloat_FromDouble(m, base.F64_add(fi, pK))
	a = m.M
	D = ob
	goto c
cD:
	fi = base.F64_convert_i32_s(iA)
	goto ak
cE:
	lA = m.Env.PyLong_AsDouble(m, j)
	a = m.M
	if base.F64_ne(lA, float64(-1)) != 0 {
		fi = lA
		goto ak
	}
	oa = m.Env.PyErr_Occurred(m)
	a = m.M
	if oa == 0 {
		fi = float64(-1)
		goto ak
	}
	goto U
aT:
	*(*int32)(unsafe.Add(a, uint32(b))) = iC + 1
	b5 = b
	goto w
cF:
	n8 = m.G29
	if eQ != n8 {
		goto aj
	}
	iz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(iz) {
		goto cE
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	iA = n9 * (1 - iz&3)
	if iA != 0 {
		goto cD
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= iB {
		b5 = b
		goto w
	}
	iC = iB
	goto aT
aU:
	n6 = m.G28
	ix = *(*int32)(unsafe.Add(a, uint32(n6)+48))
	if ix == 0 {
		goto aj
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	if iy == 0 {
		goto aj
	}
	n7 = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, j, b)
	a = m.M
	D = n7
	goto c
cG:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if n5&1 == 0 {
		goto aU
	}
	iw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iw {
		D = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iw + 1
	D = j
	goto c
cH:
	it = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(it) {
		goto aU
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	iu = n3 * (1 - it&3)
	if iu != 0 {
		goto cI
	}
	iv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iv {
		D = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = iv + 1
	D = j
	goto c
b:
	eR = 0
	k = b
	l = z
	n = A
	o = eR
	p = eR
	q = eR
	r = d
	goto a
y:
	in = 0
	io = 714
	ip = m.Env.PyObject_Size(m, d)
	a = m.M
	if ip == -1 {
		z = io
		A = in
		goto b
	}
	j = m.Env.PyLong_FromSsize_t(m, ip)
	a = m.M
	if j == 0 {
		z = io
		A = in
		goto b
	}
	n0 = m.G5
	if j == n0 {
		goto cC
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n1 = m.G28
	if eQ != n1 {
		goto cF
	}
	iq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 15 < uint32(iq) {
		goto cG
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ir = n2 * (1 - iq&3)
	if ir != 0 {
		goto cH
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)))
	if is < 1073741824 {
		iC = is
		goto aT
	}
	b5 = b
	goto w
aV:
	z = 710
	A = 0
	goto b
aW:
	if h7 != 0 {
		goto y
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nL = m.G28
	if nK != nL {
		goto cJ
	}
	nM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if nM&2 != 0 {
		goto cK
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h8 {
		Q = b
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h8 + 1
	Q = b
aX:
	h9 = m.Env.PyObject_Size(m, d)
	a = m.M
	if h9 == -1 {
		goto aY
	}
	aJ = m.Env.PyLong_FromSsize_t(m, h9)
	a = m.M
	if aJ == 0 {
		goto aY
	}
	ia = 0
	ib = Fn1512(m, Q, aJ)
	a = m.M
	if ia <= ib {
		goto cL
	}
	kU = aJ
	kV = ia
	kW = 722
	kX = Q
	kY = 0
	goto aB
z:
	h7 = int32(uint32(cU^-1) >> 31)
	goto aW
al:
	if b3 == 0 {
		goto y
	}
	if b1&2 != 0 {
		goto cM
	}
	h6 = b3
cN:
	cU = h6
	goto z
cO:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	nJ = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	b3 = nI - nJ
	goto al
aZ:
	h5 = 0
	if h5 <= eL {
		h7 = eL
		goto aW
	}
	z = 712
	A = h5
	goto b
a0:
	nG = m.Env.PyObject_RichCompare(m, b, aa, int32(5))
	a = m.M
	nH = Fn1459(m, nG)
	a = m.M
	eL = nH
	goto aZ
cP:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nB = m.G29
	if hX != nB {
		goto cQ
	}
	nC = Fn1510(m, b, aa)
	a = m.M
	eL = nC
	goto aZ
cR:
	hI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hI {
		goto a1
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hJ
	if hJ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a1:
	nz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	nA = m.G21
	if nz == nA {
		goto cS
	}
	ab = I
	P = 0
	cS = -2147483648
	cT = cI
am:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = eD
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = P
	bZ = Fn1211(m, ab, cT, cS, eD)
	a = m.M
	if P == eD {
		goto an
	}
	hO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hO {
		goto an
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hP
	if hP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
an:
	hQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hQ {
		goto a2
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hR
	if hR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a2:
	hS = 710
	eE = 0
	if bZ == eE {
		z = hS
		A = eE
		goto b
	}
	hT = 0
	Fn1263(m, bZ, hT, hT)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < hU {
		z = hS
		A = eE
		goto b
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = hV
	b0 = 0
	hW = 710
	if hV != 0 {
		z = hW
		A = b0
		goto b
	}
	c1 = hW
	c2 = bZ
	c3 = b0
	c4 = b0
	c5 = b0
	c6 = b0
	goto v
co:
	gF = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[24])))
	v = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, O, mq)
	a = m.M
	if v == 0 {
		gG = 0
		ew = gG
		ex = O
		ey = gF
		ez = gG
		eA = 708
		goto aL
	}
	gH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gH {
		goto a3
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gI
	if gI != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a3:
	gJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	mr = m.G31
	if gJ == mr {
		goto cT
	}
	ms = m.G32
	if gJ != ms {
		goto cU
	}
	gK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gK != 2 {
		bM = gK
		goto a4
	}
	gL = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < gM {
		gN = gL
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = gM + 1
	mt = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gN = mt
cV:
	en = *(*int32)(unsafe.Add(a, uint32(gN)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(en)))
	if gO <= 1073741823 {
		eq = en
		gV = gO
		gW = cP
		goto a5
	}
	bN = en
	bO = cP
a6:
	gX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gX {
		b = bN
		d = bO
		goto A
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gY
	if gY == 0 {
		g4 = bN
		g5 = v
		g6 = bO
		goto a7
	}
	b = bN
	d = bO
A:
	g7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g7 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g7 + 1
cW:
	mE = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[25])))
	if b == g8 {
		goto f
	}
	mF = m.G5
	if b == mF {
		goto cX
	}
	mG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mH = m.G27
	if mG != mH {
		goto cY
	}
	mI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if mI != 1 {
		goto ao
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	es = bQ & 32
	g9 = int32(uint32(bQ)>>2) & 7
	if g9 == 1 {
		goto cZ
	}
	if g9 != 2 {
		goto c0
	}
	if es == 0 {
		goto c1
	}
	if bQ&64 != 0 {
		goto c2
	}
	ha = 28
c3:
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(b+ha))))
	bR = mJ
B:
	if bR != 70 {
		goto ao
	}
f:
	hx = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hx {
		goto ap
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hy
	if hy != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ap:
	hB = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[19])))
	ev = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[26])))
	nr = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, nq, ev, nr)
	a = m.M
	if bW == 0 {
		goto c4
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < hC {
		H = bW
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = hC + 1
	H = bW
a8:
	nv = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[27])))
	nw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if hG == 0 {
		goto c5
	}
	nx = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, H, hF)
	a = m.M
	I = nx
c6:
	if I != 0 {
		goto cR
	}
	ew = b
	ex = H
	ey = gF
	ez = d
	eA = 710
	goto aL
a7:
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	b = g4
	d = g6
	goto A
c7:
	gZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gZ {
		goto a9
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g0
	if g0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a9:
	mB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	er = *(*int32)(unsafe.Add(a, uint32(mB)+112))
	Y = m.T0[er].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if Y != 0 {
		goto c8
	}
	kZ = 0
	goto az
ba:
	ff = 0
	fg = 708
	goto S
cU:
	y = m.Env.PyObject_GetIter(m, v)
	a = m.M
	if y != 0 {
		goto c7
	}
	goto ba
a5:
	*(*int32)(unsafe.Add(a, uint32(eq))) = gV + 1
	bN = eq
	bO = gW
	goto a6
c9:
	cQ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < gT {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = gT + 1
da:
	ep = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gU = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741824 <= gU {
		bN = ep
		bO = cQ
		goto a6
	}
	eq = ep
	gV = gU
	gW = cQ
	goto a5
a4:
	if bM < 3 {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	mu = m.G1
	mv = m.G22
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_Format(m, mw, mu+104371, c+32)
	a = m.M
	goto ba
cT:
	gP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gP == 2 {
		goto c9
	}
	bM = gP
	goto a4
db:
	eo = 0
	gQ = 708
	if bM < eo {
		ff = eo
		fg = gQ
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bM
	gR = m.G1
	if bM == 1 {
		goto dc
	}
	gS = 21920
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gR + gS
	my = m.G22
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_Format(m, mz, gR+45284, c+48)
	a = m.M
	ff = eo
	fg = gQ
	goto S
dc:
	gS = 104833
	goto dd
c8:
	bP = m.T0[er].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bP == 0 {
		kZ = 1
		goto az
	}
	g1 = 0
	mC = m.T0[er].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	mD = Fn1496(m, mC)
	a = m.M
	if !(g1 <= mD) {
		Z = 0
		aT = Z
		aU = Z
		aV = Y
		aW = i
		aX = Z
		aY = Z
		aZ = Z
		a0 = Z
		a1 = bP
		a2 = g1
		a3 = 708
		a4 = y
		a5 = Z
		goto u
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if !(g2 <= 1073741823) {
		b = bP
		d = Y
		goto A
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = g3
	if g3 != 0 {
		b = bP
		d = Y
		goto A
	}
	g4 = bP
	g5 = y
	g6 = Y
	goto a7
C:
	hz = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hz {
		goto bb
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hA
	if hA != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
bb:
	if cR != 0 {
		goto ap
	}
	no = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[23])))
	np = m.G5
	if aa == np {
		goto a0
	}
	if b != aa {
		goto cP
	}
	goto y
de:
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[28])))
	nn = m.G5
	cR = base.B2i32(nm == nn)
	goto C
cX:
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[29])))
	nk = m.G5
	if nj != nk {
		goto de
	}
	goto f
ao:
	mS = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[29])))
	if b == hg {
		goto f
	}
	mT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mU = m.G27
	if mT != mU {
		goto df
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if mV != 1 {
		goto aq
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	et = bS & 32
	hh = int32(uint32(bS)>>2) & 7
	if hh == 1 {
		goto dg
	}
	if hh != 2 {
		goto dh
	}
	if et == 0 {
		goto di
	}
	if bS&64 != 0 {
		goto dj
	}
	hi = 28
dk:
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(b+hi))))
	bT = mW
D:
	if bT != 110 {
		goto aq
	}
	goto f
cY:
	he = 0
	mR = m.Env.PyObject_RichCompare(m, b, g8, int32(2))
	a = m.M
	hf = Fn1459(m, mR)
	a = m.M
	if hf < he {
		fe = he
		goto T
	}
	if hf != 0 {
		goto f
	}
	goto ao
c0:
	if es == 0 {
		goto dl
	}
	if bQ&64 != 0 {
		goto dm
	}
	hc = 28
dn:
	hd = b + hc
do:
	mQ = *(*int32)(unsafe.Add(a, uint32(hd)))
	bR = mQ
	goto B
c1:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(mN))))
	bR = mO
	goto B
cZ:
	if es == 0 {
		goto dp
	}
	if bQ&64 != 0 {
		goto dq
	}
	hb = 28
dr:
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(b+hb))))
	bR = mK
	goto B
c2:
	ha = 20
	goto c3
dp:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(mL))))
	bR = mM
	goto B
dq:
	hb = 20
	goto dr
dl:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hd = mP
	goto do
dm:
	hc = 20
	goto dn
aq:
	m5 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[28])))
	if b != ho {
		goto ds
	}
	cR = 1
	goto C
df:
	hm = 0
	m4 = m.Env.PyObject_RichCompare(m, b, hg, int32(2))
	a = m.M
	hn = Fn1459(m, m4)
	a = m.M
	if hn < hm {
		fe = hm
		goto T
	}
	if hn != 0 {
		goto f
	}
	goto aq
dh:
	if et == 0 {
		goto dt
	}
	if bS&64 != 0 {
		goto du
	}
	hk = 28
dv:
	hl = b + hk
dw:
	m3 = *(*int32)(unsafe.Add(a, uint32(hl)))
	bT = m3
	goto D
di:
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(m0))))
	bT = m1
	goto D
dg:
	if et == 0 {
		goto dx
	}
	if bS&64 != 0 {
		goto dy
	}
	hj = 28
dz:
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(b+hj))))
	bT = mX
	goto D
dj:
	hi = 20
	goto dk
dx:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(mY))))
	bT = mZ
	goto D
dy:
	hj = 20
	goto dz
dt:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hl = m2
	goto dw
du:
	hk = 20
	goto dv
ds:
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m7 = m.G27
	if m6 != m7 {
		goto dA
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if m8 != 1 {
		goto dB
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	eu = bU & 32
	hp = int32(uint32(bU)>>2) & 7
	if hp == 1 {
		goto dC
	}
	if hp != 2 {
		goto dD
	}
	if eu == 0 {
		goto dE
	}
	if bU&64 != 0 {
		goto dF
	}
	hq = 28
dG:
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(b+hq))))
	bV = m9
E:
	if bV == 78 {
		hu = 1
		goto dH
	}
dB:
	hu = 0
dH:
	cR = hu
	goto C
dA:
	hv = 0
	nh = m.Env.PyObject_RichCompare(m, b, ho, int32(2))
	a = m.M
	hw = Fn1459(m, nh)
	a = m.M
	if hw < hv {
		fe = hv
		goto T
	}
	cR = hw
	goto C
dD:
	if eu == 0 {
		goto dI
	}
	if bU&64 != 0 {
		goto dJ
	}
	hs = 28
dK:
	ht = b + hs
dL:
	ng = *(*int32)(unsafe.Add(a, uint32(ht)))
	bV = ng
	goto E
dE:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ne = int32(*(*uint16)(unsafe.Add(a, uint32(nd))))
	bV = ne
	goto E
dC:
	if eu == 0 {
		goto dM
	}
	if bU&64 != 0 {
		goto dN
	}
	hr = 28
dO:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(b+hr))))
	bV = na
	goto E
dF:
	hq = 20
	goto dG
dM:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(nb))))
	bV = nc
	goto E
dN:
	hr = 20
	goto dO
dI:
	nf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ht = nf
	goto dL
dJ:
	hs = 20
	goto dK
c4:
	hD = m.Env.PyErr_Occurred(m)
	a = m.M
	if hD == 0 {
		goto dP
	}
	ns = m.G16
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_GivenExceptionMatches(m, hD, nt)
	a = m.M
	if nu == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dP:
	hE = Fn1225(m, ev)
	a = m.M
	if hE == 0 {
		goto aV
	}
	H = hE
	goto a8
c5:
	ny = m.Env.PyObject_GetAttr(m, H, hF)
	a = m.M
	I = ny
	goto c6
cS:
	bX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < hK {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = hK + 1
dQ:
	hL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < hL {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = hL + 1
dR:
	eB = 1
	eC = c + 136
	hM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hM {
		ab = bX
		P = bY
		cS = eB
		cT = eC
		goto am
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hN
	if hN != 0 {
		ab = bX
		P = bY
		cS = eB
		cT = eC
		goto am
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	ab = bX
	P = bY
	cS = eB
	cT = eC
	goto am
cQ:
	nD = m.G28
	if hX != nD {
		goto a0
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if b1 != eF {
		goto dS
	}
	b2 = int32(uint32(b1) >> 3)
dT:
	if b2 == 0 {
		goto y
	}
	if b2 == 1 {
		goto cO
	}
	h3 = b2<<2 + 8
	eH = b + h3
	eI = b2
	eJ = aa + h3
dU:
	nE = *(*int32)(unsafe.Add(a, uint32(eH)))
	nF = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = nE - nF
	if uint32(eI) < 2 {
		b3 = eK
		goto al
	}
	h4 = -4
	if eK == 0 {
		eH = eH + h4
		eI = eI + -1
		eJ = eJ + h4
		goto dU
	}
	b3 = eK
	goto al
dS:
	hY = 3
	eG = b1 & hY
	hZ = eF & hY
	if !(uint32(eG) <= uint32(hZ)) {
		cU = -1
		goto z
	}
	if !(uint32(hZ) <= uint32(eG)) {
		cU = 1
		goto z
	}
	h0 = 3
	h1 = int32(uint32(b1) >> (uint(h0) % 32))
	h2 = (h1 - int32(uint32(eF)>>(uint(h0)%32))) * (1 - eG)
	if h2 != 0 {
		cU = h2
		goto z
	}
	b2 = h1
	goto dT
cM:
	h6 = 0 - b3
	goto cN
bc:
	if eM != 0 {
		Q = eM
		goto aX
	}
	z = 722
	A = 0
	goto b
cJ:
	nO = m.Env.PyNumber_Absolute(m, b)
	a = m.M
	eM = nO
	goto bc
cK:
	nN = Fn1511(m, b)
	a = m.M
	eM = nN
	goto bc
aY:
	cW = 0
	dx = b
	dy = c
	dz = i
	dA = cW
	dB = cW
	dC = cW
	dD = cW
	dE = d
	dF = 722
	dG = Q
	dH = 0
	goto ax
cL:
	ic = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ic {
		goto bd
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = id
	if id != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bd:
	ie = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ie {
		goto be
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ig
	if ig != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
be:
	if ib == 0 {
		goto dV
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nQ = m.G28
	if nP != nQ {
		goto dW
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if nR&2 != 0 {
		goto dX
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ih {
		e = b
		f = b
		goto d
	}
	ii = ih + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = ii
	aK = ii
	ac = b
dY:
	if 1073741823 < aK {
		goto F
	}
	eN = aK + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eN
	if aK == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 2
	if 1073741821 < aK {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eN
	if eN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
F:
	e = ac
	f = ac
	goto d
dV:
	eO = 0
	ij = 725
	ik = m.Env.PyObject_Size(m, d)
	a = m.M
	if ik == -1 {
		z = ij
		A = eO
		goto b
	}
	b4 = m.Env.PyLong_FromSsize_t(m, ik)
	a = m.M
	if b4 == 0 {
		z = ij
		A = eO
		goto b
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nW = m.G28
	if nV != nW {
		goto dZ
	}
	nX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if nX&2 != 0 {
		goto d0
	}
	il = *(*int32)(unsafe.Add(a, uint32(b)))
	if il <= 1073741823 {
		goto d1
	}
	e = b4
	f = b
	goto d
bf:
	if cV != 0 {
		goto d2
	}
	z = 723
	A = 0
	goto b
dW:
	nT = m.Env.PyNumber_Absolute(m, b)
	a = m.M
	cV = nT
	goto bf
dX:
	nS = Fn1511(m, b)
	a = m.M
	cV = nS
	goto bf
d2:
	nU = *(*int32)(unsafe.Add(a, uint32(cV)))
	aK = nU
	ac = cV
	goto dY
bg:
	if eP != 0 {
		e = b4
		f = eP
		goto d
	}
	im = 0
	k = b
	l = 726
	n = eO
	o = b4
	p = im
	q = im
	r = d
	goto a
dZ:
	nZ = m.Env.PyNumber_Absolute(m, b)
	a = m.M
	eP = nZ
	goto bg
d0:
	nY = Fn1511(m, b)
	a = m.M
	eP = nY
	goto bg
d1:
	*(*int32)(unsafe.Add(a, uint32(b))) = il + 1
	e = b4
	f = b
	goto d
cI:
	n4 = m.Env.PyLong_FromSsize_t(m, iu+ir)
	a = m.M
	D = n4
	goto c
cB:
	ot = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[30])))
	ou = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(ou)+72))
	if iM == 0 {
		goto d3
	}
	ov = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, h, iL)
	a = m.M
	aM = ov
d4:
	iN = 729
	if aM == 0 {
		k = b
		l = iN
		n = aL
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < iO {
		goto bh
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = iP
	if iP != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bh:
	ox = m.G5
	if aM == ox {
		goto aM
	}
	oy = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[30])))
	oz = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if iR == 0 {
		goto d5
	}
	oA = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, h, iQ)
	a = m.M
	ad = oA
d6:
	if ad == 0 {
		k = b
		l = iN
		n = aL
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	iS = 0
	iT = Fn1514(m, e, ad)
	a = m.M
	if iS <= iT {
		goto d7
	}
	e9 = ad
	fa = iS
	fb = 729
	goto V
d3:
	ow = m.Env.PyObject_GetAttr(m, h, iL)
	a = m.M
	aM = ow
	goto d4
d5:
	oB = m.Env.PyObject_GetAttr(m, h, iQ)
	a = m.M
	ad = oB
	goto d6
d7:
	iU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < iU {
		goto bi
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = iV
	if iV != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bi:
	if iT == 0 {
		goto aM
	}
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[26])))
	R = Fn1209(m, oD)
	a = m.M
	if R == 0 {
		k = b
		l = 730
		n = 0
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	oE = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[31])))
	oF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(oF)+72))
	if iX == 0 {
		goto d8
	}
	oG = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, R, iW)
	a = m.M
	E = oG
d9:
	if E != 0 {
		goto ea
	}
	kQ = R
	kR = 730
	goto aC
d8:
	oH = m.Env.PyObject_GetAttr(m, R, iW)
	a = m.M
	E = oH
	goto d9
ea:
	iY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iY {
		goto bj
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iZ
	if iZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bj:
	oI = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[30])))
	oJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i1 = *(*int32)(unsafe.Add(a, uint32(oJ)+72))
	if i1 == 0 {
		goto eb
	}
	oK = m.T0[i1].(func(*base.Module, int32, int32) int32)(m, h, i0)
	a = m.M
	ae = oK
ec:
	if ae != 0 {
		goto cv
	}
	i2 = b
	i3 = E
	i4 = e
	i5 = g
	i6 = f
	i7 = d
	i8 = 730
	goto cp
eb:
	oL = m.Env.PyObject_GetAttr(m, h, i0)
	a = m.M
	ae = oL
	goto ec
cw:
	eU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i9 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < i9 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = i9 + 1
ed:
	ja = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < ja {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = ja + 1
ee:
	jb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jb {
		goto bk
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jc
	if jc != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bk:
	aN = eU
	jd = 1
	je = c + 136
	cX = eV
	goto cx
cA:
	eX = 0
	Fn1263(m, b6, eX, eX)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(b6)))
	if !(jq <= 1073741823) {
		k = b
		l = 730
		n = eX
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jr
	eY = 0
	js = 730
	if jr == eY {
		c1 = js
		c2 = b6
		c3 = eY
		c4 = e
		c5 = g
		c6 = f
		goto v
	}
	k = b
	l = js
	n = eY
	o = e
	p = g
	q = f
	r = d
	goto a
cq:
	oS = m.Env.PyObject_GetAttr(m, h, jt)
	a = m.M
	aO = oS
	goto cr
aO:
	pb = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[30])))
	pc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(pc)+72))
	if j5 == 0 {
		goto ef
	}
	pd = m.T0[j5].(func(*base.Module, int32, int32) int32)(m, h, j4)
	a = m.M
	aQ = pd
eg:
	j6 = 735
	if aQ == 0 {
		k = b
		l = j6
		n = aL
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < j7 {
		goto bl
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = j8
	if j8 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bl:
	pf = m.G5
	if aQ == pf {
		goto aK
	}
	pg = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[21])))
	ph = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(ph)+72))
	if ka == 0 {
		goto eh
	}
	pi = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, h, j9)
	a = m.M
	aR = pi
ei:
	if aR != 0 {
		goto ej
	}
	k = b
	l = j6
	n = 0
	o = e
	p = g
	q = f
	r = d
	goto a
cs:
	oX = m.Env.PyObject_GetAttr(m, h, jy)
	a = m.M
	ag = oX
	goto ct
cu:
	jC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jC {
		goto bm
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jD
	if jD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bm:
	if jB == 0 {
		goto aO
	}
	oY = m.G1
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[26])))
	S = Fn1209(m, oZ)
	a = m.M
	if S == 0 {
		k = b
		l = 733
		n = 0
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	o0 = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[32])))
	o1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(o1)+72))
	if jF == 0 {
		goto ek
	}
	o2 = m.T0[jF].(func(*base.Module, int32, int32) int32)(m, S, jE)
	a = m.M
	F = o2
el:
	if F != 0 {
		goto em
	}
	dI = b
	dJ = c
	dK = i
	dL = 0
	dM = e
	dN = g
	dO = f
	dP = d
	dQ = 733
	dR = S
	goto aw
ek:
	o3 = m.Env.PyObject_GetAttr(m, S, jE)
	a = m.M
	F = o3
	goto el
em:
	jG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jG {
		goto bn
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jH
	if jH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bn:
	o4 = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[21])))
	o5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(o5)+72))
	if jJ == 0 {
		goto en
	}
	o6 = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, h, jI)
	a = m.M
	ah = o6
eo:
	if ah != 0 {
		goto ep
	}
	kQ = F
	kR = 733
	goto aC
en:
	o7 = m.Env.PyObject_GetAttr(m, h, jI)
	a = m.M
	ah = o7
	goto eo
ep:
	o8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	o9 = m.G21
	if o8 == o9 {
		goto eq
	}
	cY = 0
	jO = -2147483648
	jP = cI
	aP = F
er:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = cY
	pa = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[33])))
	if ai == 0 {
		jX = cY
		jY = aP
		jZ = ah
		goto es
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jQ {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = jQ + 1
et:
	b7 = m.Env.PyObject_Vectorcall(m, aP, jP, jO, ai)
	a = m.M
	Fn1174(m, cY)
	a = m.M
	jR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jR {
		goto bo
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jS
	if jS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	jT = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < jT {
		goto bp
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = jU
	if jU != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bp:
	jV = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jV {
		goto bq
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jW
	if jW != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bq:
	if b7 != 0 {
		goto eu
	}
	e1 = 0
	jX = e1
	jY = e1
	jZ = e1
es:
	j0 = 0
	kK = j0
	kL = jX
	kM = jY
	kN = 733
	kO = j0
	kP = jZ
	goto aI
eq:
	eZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	jK = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < jK {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = jK + 1
ev:
	jL = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < jL {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = jL + 1
ew:
	jM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jM {
		goto br
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jN
	if jN != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
br:
	cY = e0
	jO = 1
	jP = c + 136
	aP = eZ
	goto er
eu:
	e2 = 0
	Fn1263(m, b7, e2, e2)
	a = m.M
	j1 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if !(j1 <= 1073741823) {
		k = b
		l = 733
		n = e2
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = j2
	e3 = 0
	j3 = 733
	if j2 == e3 {
		c1 = j3
		c2 = b7
		c3 = e3
		c4 = e
		c5 = g
		c6 = f
		goto v
	}
	k = b
	l = j3
	n = e3
	o = e
	p = g
	q = f
	r = d
	goto a
ef:
	pe = m.Env.PyObject_GetAttr(m, h, j4)
	a = m.M
	aQ = pe
	goto eg
eh:
	pj = m.Env.PyObject_GetAttr(m, h, j9)
	a = m.M
	aR = pj
	goto ei
ej:
	kb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kb {
		goto bs
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kc
	if kc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bs:
	pk = m.G5
	if aR == pk {
		goto aK
	}
	pl = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[30])))
	pm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ke = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if ke == 0 {
		goto ex
	}
	pn = m.T0[ke].(func(*base.Module, int32, int32) int32)(m, h, kd)
	a = m.M
	T = pn
ey:
	if T != 0 {
		goto ez
	}
	k = b
	l = 736
	n = 0
	o = e
	p = g
	q = f
	r = d
	goto a
ex:
	po = m.Env.PyObject_GetAttr(m, h, kd)
	a = m.M
	T = po
	goto ey
ez:
	pp = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[21])))
	pq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(pq)+72))
	if kg == 0 {
		goto eA
	}
	pr = m.T0[kg].(func(*base.Module, int32, int32) int32)(m, h, kf)
	a = m.M
	aj = pr
eB:
	if aj != 0 {
		goto eC
	}
	e9 = T
	fa = 0
	fb = 736
	goto V
eA:
	ps = m.Env.PyObject_GetAttr(m, h, kf)
	a = m.M
	aj = ps
	goto eB
eC:
	B = Fn1513(m, T, aj)
	a = m.M
	if B == 0 {
		cZ = 0
		aT = b
		aU = T
		aV = cZ
		aW = i
		aX = cZ
		aY = e
		aZ = g
		a0 = f
		a1 = aj
		a2 = d
		a3 = 736
		a4 = cZ
		a5 = cZ
		goto u
	}
	kh = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kh {
		goto bt
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ki
	if ki != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bt:
	kj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kj {
		goto bu
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kk
	if kk != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bu:
	kl = Fn1514(m, g, B)
	a = m.M
	if !(0 <= kl) {
		k = b
		l = 737
		n = B
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	if kl == 0 {
		e8 = B
		goto aJ
	}
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[26])))
	U = Fn1209(m, pu)
	a = m.M
	if U == 0 {
		k = b
		l = 738
		n = B
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	pv = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[34])))
	pw = *(*int32)(unsafe.Add(a, uint32(U)+4))
	kn = *(*int32)(unsafe.Add(a, uint32(pw)+72))
	if kn == 0 {
		goto eD
	}
	px = m.T0[kn].(func(*base.Module, int32, int32) int32)(m, U, km)
	a = m.M
	J = px
eE:
	if J != 0 {
		goto eF
	}
	e4 = 0
	am = b
	an = U
	ao = e4
	ap = c
	aq = i
	ar = B
	as = e
	at = g
	au = f
	av = d
	aw = 738
	ax = e4
	ay = e4
	goto i
eD:
	py = m.Env.PyObject_GetAttr(m, U, km)
	a = m.M
	J = py
	goto eE
eF:
	ko = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ko {
		goto bv
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kp
	if kp != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bv:
	pz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pA = m.G21
	if pz == pA {
		goto eG
	}
	ku = -2147483648
	kv = cI
	c0 = 0
	aS = J
eH:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = c0
	pB = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[35])))
	if ak == 0 {
		kC = c0
		kD = aS
		goto eI
	}
	kw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kw {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = kw + 1
eJ:
	b8 = m.Env.PyObject_Vectorcall(m, aS, kv, ku, ak)
	a = m.M
	Fn1174(m, c0)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kx {
		goto bw
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ky
	if ky != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bw:
	kz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kz {
		goto bx
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kA
	if kA != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bx:
	if b8 != 0 {
		goto eK
	}
	kB = 0
	kC = kB
	kD = kB
eI:
	e7 = 0
	c7 = b
	c8 = e7
	c9 = e7
	da = i
	db = B
	dc = e
	dd = g
	de = f
	df = kC
	dg = d
	dh = 738
	di = e7
	dj = kD
	goto W
eG:
	e5 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	kq = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < kq {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = kq + 1
eL:
	kr = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < kr {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = kr + 1
eM:
	ks = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ks {
		goto by
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kt
	if kt != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
by:
	ku = 1
	kv = c + 136
	c0 = e6
	aS = e5
	goto eH
eK:
	kE = 0
	Fn1263(m, b8, kE, kE)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if !(kF <= 1073741823) {
		k = b
		l = 738
		n = B
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = kG
	kH = 738
	if kG != 0 {
		k = b
		l = kH
		n = B
		o = e
		p = g
		q = f
		r = d
		goto a
	}
	c1 = kH
	c2 = b8
	c3 = B
	c4 = e
	c5 = g
	c6 = f
	goto v
bY:
	k3 = 104833
	goto bZ
}
func Fn4512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i2, b, dg, i3, bn, dh, ce, di, cf, dj, i4, dk, i5, cg, dl, ch int32
	var dm, bo, i6, i7, i8, i9, dn, ja, do, ci, cj, dp, jb, dq, dr, ck int32
	var aq, ar, jc, jd, je, jf, ds, q, r, s, bp, dt, bq, jg, cl, W int32
	var jh, du, cm, dv, cn, dw, ji, as, x, y, dx, dy, jj, jk, X, dz int32
	var dA, dB, dC, jl, jm, z, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var dN, jn, co, jo, aN, dO, dP, jp, jq, jr, dQ, cp, I, js, jt, at int32
	var au, dR, dS, cq, cr, dT, dU, J, br, Y, bs, dV, K, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, ju, cs, d5, jv, jw, d6, d, k, aO, jx int32
	var ct, Z, jy, d7, cu, d8, cv, d9, jz, aa, l, n, ea, eb, jA, cw int32
	var jB, aP, ec, ed, jC, jD, jE, cx, ab, jF, ee, jG, ef, jH, jI, t int32
	var eg, eh, ei, jJ, jK, av, aw, ej, ek, cy, cz, el, em, bt, L, bu int32
	var ac, en, g, eo, ep, eq, er, es, et, eu, jL, ev, ew, jM, jN, jO int32
	var jP, ex, bv, ey, ez, eA, bw, eB, eC, eD, bx, eE, eF, eG, by, eH int32
	var eI, eJ, eK, jQ, bz, ad, N, jR, eL, jS, jT, jU, jV, jW, cA, eM int32
	var eN, cB, jX, eO, cC, eP, jY, jZ, cD, eQ, c, eR, j0, eS, j1, eT int32
	var j2, j3, O, eU, j4, eV, j5, eW, j6, j7, eX, cE, eY, eZ, j8, e0 int32
	var j9, e1, ka, kb, P, e2, kc, e3, kd, e4, ke, kf, e5, ax, e6, e7 int32
	var kg, e8, kh, e9, ki, kj, ae, aQ, fa, kk, cF, kl, aR, fb, fc, km int32
	var kn, ko, fd, A, kp, fe, kq, ff, kr, ks, af, fg, fh, fi, fj, fk int32
	var fl, fm, fn, fo, fp, kt, ku, kv, kw, cG, aS, kx, ky, Q, kz, kA int32
	var aT, aU, fq, fr, cH, cI, fs, ft, ag, aV, bA, bB, fu, aW, fv, fw int32
	var ay, fx, fy, kB, fz, kC, fA, kD, kE, u, aX, aY, fB, kF, cJ, kG int32
	var aZ, fC, fD, kH, kI, kJ, fE, B, kK, fF, kL, fG, kM, kN, ah, fH int32
	var fI, fJ, fK, fL, fM, fN, fO, ai, fP, kO, kP, fQ, fR, kQ, kR, kS int32
	var fS, kT, fT, cK, fU, kU, cL, kV, a0, fV, fW, kW, kX, kY, fX, C int32
	var kZ, fY, k0, fZ, k1, k2, o, az, f0, f1, f2, k3, cM, k4, a1, f3 int32
	var f4, k5, k6, k7, f5, D, k8, f6, k9, f7, la, lb, aA, f8, f9, lc int32
	var ld, a2, a3, ga, gb, cN, cO, gc, gd, R, aj, bC, bD, le, lf, ge int32
	var lg, gf, gg, gh, gi, gj, gk, E, lh, gl, gm, li, lj, lk, bE, ll int32
	var gn, bF, gp, gq, cP, cQ, lm, ln, S, lo, lp, a4, a5, gr, gs, cR int32
	var cS, gt, gu, ak, a6, bG, bH, aB, gv, gw, bI, gx, gy, gz, gA, bJ int32
	var bK, e, f, gB, gC, gD, h, i, j, p, a7, al, gE, gF, gG, gH int32
	var gI, gJ, bL, gK, gL, gM, F, lq, cT, lr, gN, gO, cU, gP, a8, gQ int32
	var cV, gR, aC, cW, aD, gS, gT, gU, bM, gV, gW, gX, gY, gZ, g0, aE int32
	var bN, bO, ls, lt, bP, g1, g2, g3, g4, g5, g6, aF, cX, aG, g7, g8 int32
	var g9, ha, hb, hc, hd, he, hf, v, w, hg, bQ, hh, hi, hj, hk, hl int32
	var hm, hn, bR, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, aH, cY, hy int32
	var lu, am, T, lv, hz, lw, lx, ly, lz, lA, cZ, hA, c0, hB, lB, hC int32
	var c1, hD, lC, lD, c2, hE, aI, hF, hG, lE, c3, lF, a9, hH, hI, lG int32
	var lH, lI, hJ, G, lJ, lK, ba, bb, hK, hL, c4, c5, hM, hN, an, U int32
	var bS, bT, hO, lL, hP, hQ, hR, hS, bc, c6, hT, hU, bd, hV, H, bU int32
	var lM, hW, hX, c7, hY, be, hZ, c8, h0, aJ, aK, c9, h1, h2, h3, bV int32
	var h4, h5, h6, h7, h8, h9, aL, bW, bX, lN, lO, bY, ia, ib, ic, id int32
	var ie, ig, aM, ao, ih, bZ, ii, ij, ik, il, im, in, io, V, ip, iq int32
	var ir, is, it, iu, da, db, dc, dd, de, df, b0, b1, b2, b3, b4, b5 int32
	var iv, iw, ix, iy, iz, iA, iB, b6, iC, iD, b7, iE, iF, b8, iG, iH int32
	var iI, bf, bg, bh, ap, bi, bj, iJ, iK, iL, iM, iN, iO, iP, iQ, iR int32
	var iS, b9, iT, iU, ca, iV, iW, bk, cb, lP, lQ, lR, cc, iX, iY, cd int32
	var iZ, i0, i1, bl, bm int32
	var lS int64
	var lT, lU, lV float64
	_, _, _, _ = i8, lt, lO, lR
	i2 = m.G0
	b = i2 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dg = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i3
	lS = *(*int64)(unsafe.Add(a, uint32(dg)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = lS
	if l3 == 0 {
		goto aw
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bn < 0 {
		goto h
	}
	if bn == 0 {
		goto aw
	}
	dh = l1 + l2<<2
	switch l2 {
	case 0:
		goto bl
	case 1:
		goto ax
	case 2:
		goto bm
	default:
	}
bn:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bo = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bo + 59926
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bo + 21920
	i6 = m.G12
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	i8 = m.Env.PyErr_Format(m, i7, bo+104287, b)
	a = m.M
i:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cd == 0 {
		goto q
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iZ {
		goto q
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i0
	if i0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
q:
	i1 = m.G1
	Fn4346(m, i1+59919, 178, i1+2225)
	a = m.M
	bl = 0
	bm = b
j:
	m.G0 = bm + 128
	return bl
h:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cc == 0 {
		goto i
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iX {
		goto i
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iY
	if iY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cb + 59926
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cb + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cb + 21920
	lP = m.G12
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_Format(m, lQ, cb+104287, b+32)
	a = m.M
	goto h
bo:
	bk = aq + 2
	goto d
bp:
	bk = aq + 3
	goto d
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	bp = b + 68
	dt = b + 64 | 4
	bq = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bq)+92))
	cl = jg
bq:
	W = *(*int32)(unsafe.Add(a, uint32(cl)))
	if W == 0 {
		goto br
	}
	jh = m.G5
	if W != jh {
		goto bs
	}
br:
	du = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if du != 0 {
		cl = du
		goto bq
	}
	cm = 0
	as = cm
	x = cm
	y = cm
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = r
	dx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dx {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = dx + 1
bu:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	X = m.Env.PyObject_VectorcallMethod(m, jk, b+64, int32(-2147483647), dy)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dz {
		goto ay
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dA
	if dA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ay:
	if X != 0 {
		goto bv
	}
	aH = 194
bw:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cY
	hy = *(*int32)(unsafe.Add(a, uint32(bq)+88))
	lu = m.G16
	if hy == cY {
		ao = aH
		goto l
	}
	am = *(*int32)(unsafe.Add(a, uint32(hy)+4))
	T = *(*int32)(unsafe.Add(a, uint32(lu)))
	if am == T {
		goto r
	}
	lv = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(lv)+84))
	if hz&67108864 == 0 {
		goto bx
	}
	lw = Fn4368(m, am, T)
	a = m.M
	c2 = lw
az:
	if c2 == 0 {
		ao = aH
		goto l
	}
r:
	hE = m.G1
	Fn4346(m, hE+59919, aH, hE+2225)
	a = m.M
	Fn4347(m, bq, b+124, b+120, b+116)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hF = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hF {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hF + 1
by:
	hG = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[39])))
	c3 = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[40])))
	lF = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, lE, c3, lF)
	a = m.M
	if a9 == 0 {
		goto bz
	}
	hH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hH {
		G = a9
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = hH + 1
	G = a9
aA:
	lJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	lK = m.G21
	if lJ == lK {
		goto bA
	}
	an = G
	U = 0
	bS = bp
	bT = -2147483647
s:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	hO = 0
	lL = Fn4371(m, an, bS, bT, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lL
	if U == hO {
		goto t
	}
	hP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hP {
		goto t
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hQ
	if hQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	hR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hR {
		goto aB
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hS
	if hS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aB:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bc == 0 {
		goto e
	}
	c6 = 0
	Fn4400(m, bc, c6, c6, c6)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hT {
		goto e
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hU
	if hU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
e:
	bd = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hV = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	H = *(*int32)(unsafe.Add(a, uint32(hV)))
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(hV))) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
	if H == bU {
		goto bB
	}
	lM = m.G5
	if H != lM {
		goto bC
	}
bB:
	if H == 0 {
		goto u
	}
	hW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hW {
		goto u
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hX
	if hX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
u:
	h0 = 0
	aJ = h0
	aK = h0
	c9 = bU
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	Fn4347(m, bd, b+108, b+104, b+100)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h1 {
		goto aC
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h2
	if h2 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aC:
	h3 = *(*int32)(unsafe.Add(a, uint32(bd)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = c9
	if bV == 0 {
		goto v
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h4 {
		goto v
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h5
	if h5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
v:
	if aK == 0 {
		goto w
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h6 {
		goto w
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = h7
	if h7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
w:
	if aJ == 0 {
		goto x
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h8 {
		goto x
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h9
	if h9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bX == 0 {
		goto aD
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if lN == aL {
		goto aD
	}
	lO = m.Env.PyException_SetTraceback(m, bX, aL)
	a = m.M
aD:
	bY = *(*int32)(unsafe.Add(a, uint32(bd)+88))
	*(*int32)(unsafe.Add(a, uint32(bd)+88)) = bX
	if bY == 0 {
		goto y
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ia {
		goto y
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ib
	if ib != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
y:
	if bW == 0 {
		goto z
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ic {
		goto z
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = id
	if id != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
z:
	if aL == 0 {
		goto A
	}
	ie = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ie {
		goto A
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ig
	if ig != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	ao = 197
l:
	ih = *(*int32)(unsafe.Add(a, uint32(bq)+92))
	bZ = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = as
	if bZ == 0 {
		goto B
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ii {
		goto B
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ij
	if ij != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
B:
	if y == 0 {
		goto C
	}
	ik = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ik {
		goto C
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = il
	if il != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	im = 0
	if x == im {
		goto aE
	}
	in = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < in {
		goto aE
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = io
	V = 0
	if io != 0 {
		b0 = V
		b1 = V
		b2 = V
		b3 = ao
		b4 = V
		goto D
	}
	ip = V
	iq = x
	ir = V
	is = ao
	it = V
	iu = V
bE:
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
	da = ip
	db = ir
	dc = is
	dd = it
	de = iu
aF:
	b0 = de
	b1 = da
	b2 = db
	b3 = dc
	b4 = dd
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if b5 == 0 {
		goto E
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iv {
		goto E
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iw
	if iw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
E:
	ix = b0
	iy = b2
	iz = b1
	iA = b3
	iB = b4
bF:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if b6 == 0 {
		goto F
	}
	iC = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < iC {
		goto F
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = iD
	if iD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
F:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if b7 == 0 {
		goto G
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iE {
		goto G
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iF
	if iF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
G:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if b8 == 0 {
		goto H
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iG {
		goto H
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = iH
	if iH != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
H:
	iI = m.G1
	Fn4346(m, iI+59919, iA, iI+2225)
	a = m.M
	bf = ix
	bg = 0
	bh = iy
	ap = b
	bi = iz
	bj = iB
bG:
	if X == 0 {
		goto I
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iJ {
		goto I
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iK
	if iK != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
I:
	if bj == 0 {
		goto J
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iL {
		goto J
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = iM
	if iM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
J:
	if bf == 0 {
		goto K
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < iN {
		goto K
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = iO
	if iO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
K:
	if bi == 0 {
		goto L
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iP {
		goto L
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iQ
	if iQ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
L:
	if bh == 0 {
		goto M
	}
	iR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iR {
		goto M
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iS
	if iS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
M:
	b9 = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	if b9 == 0 {
		goto N
	}
	iT = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iT {
		goto N
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = iU
	if iU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
N:
	ca = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	if ca == 0 {
		bl = bg
		bm = ap
		goto j
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iV {
		bl = bg
		bm = ap
		goto j
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iW
	if iW != 0 {
		bl = bg
		bm = ap
		goto j
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	bl = bg
	bm = ap
	goto j
aG:
	do = (2 - l2) & 3
	if do == 0 {
		ck = l2
		goto bH
	}
	ci = l2
	cj = b + 56 + l2<<2
	dp = do
bI:
	jb = *(*int32)(unsafe.Add(a, uint32(cj)))
	if jb == 0 {
		bk = ci
		goto d
	}
	dq = ci + 1
	dr = dp + -1
	if dr != 0 {
		ci = dq
		cj = cj + 4
		dp = dr
		goto bI
	}
	ck = dq
bH:
	if uint32(l2+1) < 3 {
		goto k
	}
	aq = ck
	ar = b + 56 + ck<<2
bJ:
	jc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if jc == 0 {
		bk = aq
		goto d
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if jd != 0 {
		goto bK
	}
	bk = aq + 1
	goto d
bl:
	i9 = m.G1
	dn = 0
	ja = Fn4490(m, l3, dh, b+64, b+56, l2, bn, i9+59926, dn)
	a = m.M
	if ja < dn {
		goto h
	}
	goto aG
aw:
	if l2 != 2 {
		goto bn
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dl {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dl + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dm {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dm + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	goto k
ax:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)))
	dj = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < dj {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = dj + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cf
	i4 = m.G1
	dk = 0
	i5 = Fn4490(m, l3, dh, b+64, b+56, l2, bn, i4+59926, dk)
	a = m.M
	if i5 < dk {
		goto h
	}
	if 1 < uint32(l2) {
		goto k
	}
	goto aG
bm:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	di = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < di {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = di + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce
	goto ax
bK:
	je = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	if je == 0 {
		goto bo
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	if jf == 0 {
		goto bp
	}
	ds = aq + 4
	if ds != 2 {
		aq = ds
		ar = ar + 16
		goto bJ
	}
	goto k
bs:
	dv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dv {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = dv + 1
bP:
	cn = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dw {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dw + 1
bQ:
	ji = m.Env.PyException_GetTraceback(m, W)
	a = m.M
	as = W
	x = ji
	y = cn
	goto bt
aE:
	df = 0
	b0 = df
	b1 = df
	b2 = df
	b3 = ao
	b4 = im
	goto D
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	dB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dB {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = dB + 1
bR:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dC
	jl = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	z = m.Env.PyObject_VectorcallMethod(m, jm, b+64, int32(-2147483647), dC)
	a = m.M
	dD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dD {
		goto aH
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dE
	if dE != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aH:
	if z == 0 {
		aH = 195
		goto bw
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dF
	if y == dF {
		goto O
	}
	dG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dG {
		goto O
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dH
	if dH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if as == 0 {
		goto P
	}
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		goto P
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dJ
	if dJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
P:
	if x == 0 {
		goto Q
	}
	dK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dK {
		goto Q
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dL
	if dL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Q:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dM
	dN = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[39])))
	co = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[41])))
	jo = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, jn, co, jo)
	a = m.M
	if aN == dM {
		goto bS
	}
	dO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dO {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = dO + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aN
	I = aN
bU:
	js = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jt = m.G21
	if js == jt {
		goto bV
	}
	J = 0
	br = bp
	Y = I
	bs = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	dV = 0
	K = Fn4371(m, Y, br, bs, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	if J == dV {
		goto S
	}
	dW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dW {
		goto S
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dX
	if dX != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
S:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dZ {
		goto aI
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = d0
	if d0 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if K != 0 {
		goto bW
	}
	d1 = dY
bX:
	d2 = d1
	d3 = 199
bY:
	d4 = 0
	ix = d2
	iy = d4
	iz = d4
	iA = d3
	iB = z
	goto bF
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	ju = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[42])))
	d5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < d5 {
		d6 = cs
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = d5 + 1
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[42])))
	d6 = jw
bZ:
	d = d6
	k = 0
m:
	aO = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jx = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	ct = jx
b0:
	Z = *(*int32)(unsafe.Add(a, uint32(ct)))
	if Z == 0 {
		goto b1
	}
	jy = m.G5
	if Z != jy {
		goto b2
	}
b1:
	d7 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if d7 != 0 {
		ct = d7
		goto b0
	}
	cu = 0
	aa = cu
	l = cu
	n = cu
b3:
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ea
	eb = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[39])))
	cw = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[43])))
	jB = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, jA, cw, jB)
	a = m.M
	if aP == ea {
		goto b4
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ec + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	ab = aP
b6:
	jF = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[44])))
	jG = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(jG)+72))
	if ef == 0 {
		goto b7
	}
	jH = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, ab, ee)
	a = m.M
	t = jH
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	if t == 0 {
		goto f
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eg {
		goto aJ
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eh
	if eh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aJ:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ei
	jJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	jK = m.G21
	if jJ == jK {
		goto b9
	}
	bt = -2147483644
	L = ei
	bu = dt
	ac = t
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	en = 0
	g = Fn4371(m, ac, bu, bt, en)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	if L == en {
		goto U
	}
	eo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < eo {
		goto U
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ep
	if ep != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eq {
		goto aK
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = er
	if er != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aK:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = es
	if g == es {
		goto ca
	}
	if k == 0 {
		goto V
	}
	et = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < et {
		goto V
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eu
	if eu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	jL = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[42])))
	if g == ev {
		goto aL
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g)+4))
	jM = m.G28
	if ew != jM {
		goto cb
	}
	jN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cX = jN & 1
aM:
	if cX != 0 {
		goto aL
	}
	aG = Fn4510(m, d, g, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aG
	if aG != 0 {
		goto cc
	}
	v = g
	w = 227
c:
	hg = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = aa
	if bQ == 0 {
		goto W
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hh {
		goto W
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hi
	if hi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
W:
	if n == 0 {
		goto X
	}
	hj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hj {
		goto X
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hk
	if hk != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
X:
	if l == 0 {
		da = d
		db = v
		dc = w
		dd = z
		de = K
		goto aF
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hl {
		da = d
		db = v
		dc = w
		dd = z
		de = K
		goto aF
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hm
	if hm != 0 {
		b0 = K
		b1 = d
		b2 = v
		b3 = w
		b4 = z
		goto D
	}
	ip = d
	iq = l
	ir = v
	is = w
	it = z
	iu = K
	goto bE
bS:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto aN
	}
	jp = m.G16
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = m.Env.PyErr_GivenExceptionMatches(m, dP, jq)
	a = m.M
	if jr != 0 {
		goto cd
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dQ
	d1 = dQ
	goto bX
aN:
	cp = Fn4370(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	if cp != 0 {
		I = cp
		goto bU
	}
	d2 = 0
	d3 = 199
	goto bY
cd:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
bV:
	at = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	au = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = dR + 1
ce:
	dS = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dS {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dS + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = au
	cq = 2
	cr = b + 64
	dT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dT {
		J = at
		br = cr
		Y = au
		bs = cq
		goto R
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dU
	if dU != 0 {
		J = at
		br = cr
		Y = au
		bs = cq
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	J = at
	br = cr
	Y = au
	bs = cq
	goto R
aL:
	hn = *(*int32)(unsafe.Add(a, uint32(aO)+92))
	bR = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = aa
	if bR == 0 {
		goto Y
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ho {
		goto Y
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hp
	if hp != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Y:
	if n == 0 {
		goto Z
	}
	hq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hq {
		goto Z
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hr
	if hr != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	if l == 0 {
		goto aa
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hs {
		goto aa
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ht
	if ht != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	hu = m.G5
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < hv {
		hx = hu
		goto cg
	}
	hw = m.G5
	*(*int32)(unsafe.Add(a, uint32(hw))) = hv + 1
	hx = hw
cg:
	bf = K
	bg = hx
	bh = g
	ap = b
	bi = d
	bj = z
	goto bG
b2:
	d8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d8 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = d8 + 1
ch:
	cv = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d9 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d9 + 1
ci:
	jz = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aa = Z
	l = jz
	n = cv
	goto b3
g:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eD
	bx = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bx == eD {
		goto ab
	}
	eE = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eE {
		goto ab
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eF
	if eF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
ab:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eG
	by = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if by == eG {
		goto ac
	}
	eH = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eH {
		goto ac
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eI
	if eI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ac:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(aO)+88))
	jQ = m.G55
	bz = 203
	if eK == eJ {
		v = k
		w = bz
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	N = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if ad == N {
		goto ad
	}
	jR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(jR)+84))
	if eL&67108864 == 0 {
		goto cj
	}
	jS = Fn4368(m, ad, N)
	a = m.M
	cD = jS
aO:
	if cD == 0 {
		v = k
		w = bz
		goto c
	}
ad:
	eQ = m.G1
	Fn4346(m, eQ+59919, 203, eQ+2225)
	a = m.M
	Fn4347(m, aO, b+116, b+112, b+124)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eR {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eR + 1
ck:
	j0 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[45])))
	j1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(j1)+72))
	if eT == 0 {
		goto cl
	}
	j2 = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, r, eS)
	a = m.M
	O = j2
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = O
	eU = 206
	if O == 0 {
		bK = eU
		goto n
	}
	j4 = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[46])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(j5)+76))
	if eW == 0 {
		goto cn
	}
	j6 = m.T0[eW].(func(*base.Module, int32, int32, int32) int32)(m, c, eV, O)
	a = m.M
	eX = j6
co:
	cE = 0
	if eX < cE {
		e = cE
		f = eU
		goto a
	}
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eY {
		goto aP
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	if eZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aP:
	j8 = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[45])))
	j9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if e1 == 0 {
		goto cp
	}
	ka = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, q, e0)
	a = m.M
	P = ka
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	e2 = 207
	if P == 0 {
		e = cE
		f = e2
		goto a
	}
	kc = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[47])))
	kd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(kd)+76))
	if e4 == 0 {
		goto cr
	}
	ke = m.T0[e4].(func(*base.Module, int32, int32, int32) int32)(m, c, e3, P)
	a = m.M
	e5 = ke
cs:
	ax = 0
	if e5 < ax {
		e = ax
		f = e2
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < e6 {
		goto aQ
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = e7
	if e7 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aQ:
	kg = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[48])))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(kh)+72))
	if e9 == 0 {
		goto ct
	}
	ki = m.T0[e9].(func(*base.Module, int32, int32) int32)(m, c, e8)
	a = m.M
	ae = ki
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	aQ = 209
	if ae == 0 {
		e = ax
		f = aQ
		goto a
	}
	fa = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[39])))
	cF = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[48])))
	kl = *(*int32)(unsafe.Add(a, uint32(cF)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, kk, cF, kl)
	a = m.M
	if aR == 0 {
		goto cv
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fb {
		A = aR
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fb + 1
	A = aR
aR:
	kp = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[49])))
	kq = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if ff == 0 {
		goto cw
	}
	kr = m.T0[ff].(func(*base.Module, int32, int32) int32)(m, A, fe)
	a = m.M
	af = kr
cx:
	if af == 0 {
		gB = A
		gC = ax
		gD = aQ
		goto aS
	}
	fg = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fg {
		goto aT
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fh
	if fh != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aT:
	fi = 0
	fj = Fn4491(m, ae, af)
	a = m.M
	if fi <= fj {
		goto cy
	}
	h = 0
	i = af
	j = fi
	p = aQ
b:
	a7 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if i == al {
		goto ae
	}
	gE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gE {
		goto ae
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gF
	if gF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ae:
	if h == 0 {
		goto af
	}
	gG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < gG {
		goto af
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = gH
	if gH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
af:
	if j == 0 {
		goto ag
	}
	gI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gI {
		goto ag
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gJ
	if gJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ag:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bL == 0 {
		goto ah
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gK {
		goto ah
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gL
	if gL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ah:
	gM = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	F = *(*int32)(unsafe.Add(a, uint32(gM)))
	lq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(gM))) = lq
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cT
	if F == cT {
		goto cz
	}
	lr = m.G5
	if F != lr {
		goto cA
	}
cz:
	if F == 0 {
		goto ai
	}
	gN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gN {
		goto ai
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gO
	if gO != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ai:
	gR = 0
	aC = gR
	cW = cT
	aD = gR
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	Fn4347(m, a7, b+88, b+92, b+96)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto aU
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	if gT != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aU:
	gU = *(*int32)(unsafe.Add(a, uint32(a7)+92))
	bM = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = cW
	if bM == 0 {
		goto aj
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gV {
		goto aj
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = gW
	if gW != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aj:
	if aD == 0 {
		goto ak
	}
	gX = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gX {
		goto ak
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gY
	if gY != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ak:
	if aC == 0 {
		goto al
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gZ {
		goto al
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g0
	if g0 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
al:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bO == 0 {
		goto aV
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bO)+20))
	if ls == aE {
		goto aV
	}
	lt = m.Env.PyException_SetTraceback(m, bO, aE)
	a = m.M
aV:
	bP = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	*(*int32)(unsafe.Add(a, uint32(a7)+88)) = bO
	if bP == 0 {
		goto am
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < g1 {
		goto am
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = g2
	if g2 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
am:
	if bN == 0 {
		goto an
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < g3 {
		goto an
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = g4
	if g4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
an:
	if aE == 0 {
		goto ao
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < g5 {
		goto ao
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = g6
	if g6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ao:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	v = k
	w = p
	goto c
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto g
b4:
	ed = m.Env.PyErr_Occurred(m)
	a = m.M
	if ed == 0 {
		goto cC
	}
	jC = m.G16
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = m.Env.PyErr_GivenExceptionMatches(m, ed, jD)
	a = m.M
	if jE == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	cx = Fn4370(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cx
	if cx == 0 {
		goto aW
	}
	ab = cx
	goto b6
b7:
	jI = m.Env.PyObject_GetAttr(m, ab, ee)
	a = m.M
	t = jI
	goto b8
f:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eA
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bw == eA {
		goto g
	}
	eB = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < eB {
		goto g
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = eC
	if eC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto g
b9:
	av = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ej {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = ej + 1
cD:
	ek = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ek {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ek + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	cy = 5
	cz = b + 64
	el = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < el {
		bt = cy
		L = av
		bu = cz
		ac = aw
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = em
	if em != 0 {
		bt = cy
		L = av
		bu = cz
		ac = aw
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bt = cy
	L = av
	bu = cz
	ac = aw
	goto T
ca:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bv == 0 {
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ey {
		goto f
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ez
	if ez != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	goto f
cb:
	jO = m.G29
	if ew == jO {
		lT = *(*float64)(unsafe.Add(a, uint32(g)+8))
		cX = base.F64_eq(lT, float64(0))
		goto aM
	}
	jP = m.Env.PyObject_RichCompare(m, g, ev, int32(2))
	a = m.M
	ex = Fn4488(m, jP)
	a = m.M
	if 0 <= ex {
		cX = ex
		goto aM
	}
	v = g
	w = 225
	goto c
cj:
	jT = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+84))
	if -1 < jU {
		goto o
	}
	if -1 < eL {
		goto o
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if jV&1073741824 == 0 {
		goto o
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if jW&64 == 0 {
		goto o
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if cA == 0 {
		goto cF
	}
	eM = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	if eM < 1 {
		v = k
		w = bz
		goto c
	}
	eN = eM
	cB = cA + 16
cG:
	jX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if jX == N {
		goto ad
	}
	eO = eN + -1
	if eO == 0 {
		v = k
		w = bz
		goto c
	}
	eN = eO
	cB = cB + 4
	goto cG
o:
	jZ = m.Env.PyErr_GivenExceptionMatches(m, ad, N)
	a = m.M
	cD = jZ
	goto aO
cF:
	cC = ad
cH:
	if cC == 0 {
		goto cI
	}
	eP = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if eP != N {
		cC = eP
		goto cH
	}
	goto ad
cI:
	jY = m.G18
	cD = base.B2i32(N == jY)
	goto aO
cl:
	j3 = m.Env.PyObject_GetAttr(m, r, eS)
	a = m.M
	O = j3
	goto cm
aS:
	h = gB
	i = 0
	j = gC
	p = gD
	goto b
a:
	gB = 0
	gC = e
	gD = f
	goto aS
n:
	e = 0
	f = bK
	goto a
cn:
	j7 = m.Env.PyObject_SetAttr(m, c, eV, O)
	a = m.M
	eX = j7
	goto co
cp:
	kb = m.Env.PyObject_GetAttr(m, q, e0)
	a = m.M
	P = kb
	goto cq
cr:
	kf = m.Env.PyObject_SetAttr(m, c, e3, P)
	a = m.M
	e5 = kf
	goto cs
ct:
	kj = m.Env.PyObject_GetAttr(m, c, e8)
	a = m.M
	ae = kj
	goto cu
cv:
	fc = m.Env.PyErr_Occurred(m)
	a = m.M
	if fc == 0 {
		goto cJ
	}
	km = m.G16
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_GivenExceptionMatches(m, fc, kn)
	a = m.M
	if ko == 0 {
		e = ax
		f = aQ
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	fd = Fn4370(m, cF)
	a = m.M
	if fd == 0 {
		e = ax
		f = aQ
		goto a
	}
	A = fd
	goto aR
cw:
	ks = m.Env.PyObject_GetAttr(m, A, fe)
	a = m.M
	af = ks
	goto cx
cy:
	fk = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fk {
		goto aX
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fl
	if fl != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fm {
		goto aY
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fn
	if fn != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aY:
	if fj == 0 {
		goto cK
	}
	fo = 0
	fp = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[39])))
	ku = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[50])))
	kv = m.G10
	kw = m.Env.PyDict_SetItem(m, kt, ku, kv)
	a = m.M
	if fo <= kw {
		goto cL
	}
	e = fo
	f = 213
	goto a
cK:
	kB = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[48])))
	kC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fA = *(*int32)(unsafe.Add(a, uint32(kC)+72))
	if fA == 0 {
		goto cM
	}
	kD = m.T0[fA].(func(*base.Module, int32, int32) int32)(m, c, fz)
	a = m.M
	u = kD
cN:
	aX = 0
	aY = 216
	if u == aX {
		e = aX
		f = aY
		goto a
	}
	fB = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[39])))
	cJ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[48])))
	kG = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, kF, cJ, kG)
	a = m.M
	if aZ == 0 {
		goto cO
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fC {
		B = aZ
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fC + 1
	B = aZ
aZ:
	kK = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[51])))
	kL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(kL)+72))
	if fG == 0 {
		goto cP
	}
	kM = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, B, fF)
	a = m.M
	ah = kM
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	if ah == 0 {
		h = B
		i = u
		j = aX
		p = aY
		goto b
	}
	fH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fH {
		goto a0
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fI
	if fI != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a0:
	fJ = 0
	fK = Fn4491(m, u, ah)
	a = m.M
	if fJ <= fK {
		goto cR
	}
	h = 0
	i = u
	j = fJ
	p = aY
	goto b
cL:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
	aS = 214
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[40])))
	Q = Fn4350(m, ky)
	a = m.M
	if Q == cG {
		e = cG
		f = aS
		goto a
	}
	kz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kA = m.G21
	if kz == kA {
		goto cS
	}
	ag = Q
	aV = 0
	bA = -2147483647
	bB = bp
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	fu = 0
	aW = Fn4371(m, ag, bB, bA, fu)
	a = m.M
	Fn4328(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fv {
		goto a1
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fw
	if fw != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a1:
	if aW == 0 {
		bK = aS
		goto n
	}
	ay = 0
	Fn4400(m, aW, ay, ay, ay)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fx {
		e = ay
		f = aS
		goto a
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fy
	if fy != 0 {
		e = ay
		f = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = ay
	f = aS
	goto a
cS:
	aT = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fq {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fq + 1
cT:
	fr = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fr {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fr + 1
cU:
	cH = 2
	cI = b + 64
	fs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fs {
		ag = aT
		aV = aU
		bA = cH
		bB = cI
		goto ap
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ft
	if ft != 0 {
		ag = aT
		aV = aU
		bA = cH
		bB = cI
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	ag = aT
	aV = aU
	bA = cH
	bB = cI
	goto ap
cM:
	kE = m.Env.PyObject_GetAttr(m, c, fz)
	a = m.M
	u = kE
	goto cN
cO:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto a2
	}
	kH = m.G16
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fD, kI)
	a = m.M
	if kJ != 0 {
		goto cV
	}
	h = 0
	i = u
	j = aX
	p = aY
	goto b
a2:
	fE = Fn4370(m, cJ)
	a = m.M
	if fE != 0 {
		B = fE
		goto aZ
	}
	h = 0
	i = u
	j = aX
	p = aY
	goto b
cV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cP:
	kN = m.Env.PyObject_GetAttr(m, B, fF)
	a = m.M
	ah = kN
	goto cQ
cR:
	fL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fL {
		goto a3
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = fM
	if fM != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a3:
	fN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fN {
		goto a4
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fO
	if fO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a4:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ai
	if fK == ai {
		goto cW
	}
	fP = 0
	kO = m.G5
	Fn4400(m, c, fP, fP, kO)
	a = m.M
	gz = 217
cX:
	gA = 0
	h = gA
	i = ai
	j = gA
	p = gz
	goto b
a5:
	bJ = 0
	Fn4400(m, c, bJ, bJ, bJ)
	a = m.M
	e = bJ
	f = 223
	goto a
cW:
	kP = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[42])))
	if d == fQ {
		goto cY
	}
	fR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kQ = m.G28
	if fR != kQ {
		goto cZ
	}
	kR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cK = kR & 1
a6:
	if cK == 0 {
		goto a5
	}
cY:
	fU = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[39])))
	cL = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[43])))
	kV = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	a0 = m.Env.X_PyDict_GetItem_KnownHash(m, kU, cL, kV)
	a = m.M
	if a0 == 0 {
		goto c0
	}
	fV = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fV {
		C = a0
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fV + 1
	C = a0
a7:
	kZ = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[52])))
	k0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if fZ == 0 {
		goto c1
	}
	k1 = m.T0[fZ].(func(*base.Module, int32, int32) int32)(m, C, fY)
	a = m.M
	o = k1
c2:
	az = 220
	if o != 0 {
		goto c3
	}
	h = C
	i = ai
	j = 0
	p = az
	goto b
cZ:
	kS = m.G29
	if fR == kS {
		lU = *(*float64)(unsafe.Add(a, uint32(d)+8))
		cK = base.F64_eq(lU, float64(0))
		goto a6
	}
	fS = 0
	kT = m.Env.PyObject_RichCompare(m, d, fQ, int32(2))
	a = m.M
	fT = Fn4488(m, kT)
	a = m.M
	if fS <= fT {
		cK = fT
		goto a6
	}
	e = fS
	f = 220
	goto a
a8:
	gz = 220
	goto cX
c0:
	fW = m.Env.PyErr_Occurred(m)
	a = m.M
	if fW == 0 {
		goto c4
	}
	kW = m.G16
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_GivenExceptionMatches(m, fW, kX)
	a = m.M
	if kY == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	fX = Fn4370(m, cL)
	a = m.M
	if fX == 0 {
		goto a8
	}
	C = fX
	goto a7
c1:
	k2 = m.Env.PyObject_GetAttr(m, C, fY)
	a = m.M
	o = k2
	goto c2
c3:
	f0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f0 {
		goto a9
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f1
	if f1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a9:
	f2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[39])))
	cM = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[43])))
	k4 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, k3, cM, k4)
	a = m.M
	if a1 == 0 {
		goto c5
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f3 {
		D = a1
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f3 + 1
	D = a1
ba:
	k8 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[53])))
	k9 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if f7 == 0 {
		goto c6
	}
	la = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, D, f6)
	a = m.M
	aA = la
c7:
	if aA == 0 {
		h = D
		i = ai
		j = o
		p = az
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < f8 {
		goto bb
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = f9
	if f9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bb:
	lc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ld = m.G21
	if lc == ld {
		goto c8
	}
	R = 0
	aj = o
	bC = -2147483645
	bD = dt
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lf
	ge = 0
	lg = Fn4371(m, aj, bD, bC, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lg
	if R == ge {
		goto ar
	}
	gf = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gf {
		goto ar
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gg
	if gg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ar:
	gh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gh {
		goto bc
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gi
	if gi != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bc:
	gj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gj {
		goto bd
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gk
	if gk != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bd:
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E == 0 {
		bK = az
		goto n
	}
	lh = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[42])))
	if E != gl {
		goto c9
	}
	bF = 1
as:
	gp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gp {
		goto be
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gq
	if gq != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cP
	if bF == cP {
		goto a5
	}
	cQ = 221
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[40])))
	S = Fn4350(m, ln)
	a = m.M
	if S == 0 {
		e = cP
		f = cQ
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(S)+4))
	lp = m.G21
	if lo == lp {
		goto da
	}
	ak = S
	a6 = 0
	bG = -2147483647
	bH = bp
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a6
	aB = Fn4371(m, ak, bH, bG, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	Fn4328(m, a6)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gv {
		goto bf
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gw
	if gw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bf:
	if aB == 0 {
		bK = cQ
		goto n
	}
	bI = 0
	Fn4400(m, aB, bI, bI, bI)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gx {
		goto bg
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gy
	if gy != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e = bI
	f = cQ
	goto a
c5:
	f4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f4 == 0 {
		goto bh
	}
	k5 = m.G16
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	k7 = m.Env.PyErr_GivenExceptionMatches(m, f4, k6)
	a = m.M
	if k7 != 0 {
		goto db
	}
	h = 0
	i = ai
	j = o
	p = az
	goto b
bh:
	f5 = Fn4370(m, cM)
	a = m.M
	if f5 != 0 {
		D = f5
		goto ba
	}
	h = 0
	i = ai
	j = o
	p = az
	goto b
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bh
c6:
	lb = m.Env.PyObject_GetAttr(m, D, f6)
	a = m.M
	aA = lb
	goto c7
c8:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ga {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ga + 1
dc:
	gb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gb {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gb + 1
dd:
	cN = 4
	cO = b + 64
	gc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gc {
		R = a3
		aj = a2
		bC = cN
		bD = cO
		goto aq
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gd
	if gd != 0 {
		R = a3
		aj = a2
		bC = cN
		bD = cO
		goto aq
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	R = a3
	aj = a2
	bC = cN
	bD = cO
	goto aq
c9:
	gm = *(*int32)(unsafe.Add(a, uint32(E)+4))
	li = m.G28
	if gm == li {
		lj = *(*int32)(unsafe.Add(a, uint32(E)+8))
		bF = lj & 1
		goto as
	}
	lk = m.G29
	if gm == lk {
		lV = *(*float64)(unsafe.Add(a, uint32(E)+8))
		bF = base.F64_eq(lV, float64(0))
		goto as
	}
	bE = 0
	ll = m.Env.PyObject_RichCompare(m, E, gl, int32(2))
	a = m.M
	gn = Fn4488(m, ll)
	a = m.M
	if gn < bE {
		h = bE
		i = bE
		j = bE
		p = az
		goto b
	}
	bF = gn
	goto as
da:
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	gr = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gr {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gr + 1
de:
	gs = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gs {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = gs + 1
df:
	cR = 2
	cS = b + 64
	gt = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gt {
		ak = a4
		a6 = a5
		bG = cR
		bH = cS
		goto at
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gu
	if gu != 0 {
		ak = a4
		a6 = a5
		bG = cR
		bH = cS
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	ak = a4
	a6 = a5
	bG = cR
	bH = cS
	goto at
cA:
	cU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < gP {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = gP + 1
dg:
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	if a8 != 0 {
		goto dh
	}
	cV = 0
bi:
	aC = cV
	cW = F
	aD = cU
	goto cB
dh:
	gQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gQ {
		cV = a8
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gQ + 1
	cV = a8
	goto bi
cc:
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g7 {
		goto bj
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g8
	if g8 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bj:
	g9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g9
	if n == g9 {
		goto au
	}
	ha = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ha {
		goto au
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hb
	if hb != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
au:
	if aa == 0 {
		goto av
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hc {
		goto av
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hd
	if hd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	if l == 0 {
		d = aG
		k = g
		goto m
	}
	he = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < he {
		d = aG
		k = g
		goto m
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hf
	if hf != 0 {
		d = aG
		k = g
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = aG
	k = g
	goto m
bx:
	lx = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+84))
	if -1 < ly {
		goto p
	}
	if -1 < hz {
		goto p
	}
	lz = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if lz&1073741824 == 0 {
		goto p
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if lA&64 == 0 {
		goto p
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(am)+172))
	if cZ == 0 {
		goto di
	}
	hA = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if hA < 1 {
		ao = aH
		goto l
	}
	c0 = cZ + 16
	hB = hA
dj:
	lB = *(*int32)(unsafe.Add(a, uint32(c0)))
	if lB == T {
		goto r
	}
	hC = hB + -1
	if hC == 0 {
		ao = aH
		goto l
	}
	c0 = c0 + 4
	hB = hC
	goto dj
p:
	lD = m.Env.PyErr_GivenExceptionMatches(m, am, T)
	a = m.M
	c2 = lD
	goto az
di:
	c1 = am
dk:
	if c1 == 0 {
		goto dl
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c1)+128))
	if hD != T {
		c1 = hD
		goto dk
	}
	goto r
dl:
	lC = m.G18
	c2 = base.B2i32(T == lC)
	goto az
bz:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto dm
	}
	lG = m.G16
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, hI, lH)
	a = m.M
	if lI == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	hJ = Fn4370(m, c3)
	a = m.M
	if hJ == 0 {
		goto e
	}
	G = hJ
	goto aA
bA:
	ba = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(G)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hK {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hK + 1
dn:
	hL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hL {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hL + 1
do:
	c4 = 2
	c5 = b + 64
	hM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hM {
		an = ba
		U = bb
		bS = c5
		bT = c4
		goto s
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hN
	if hN != 0 {
		an = ba
		U = bb
		bS = c5
		bT = c4
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	an = ba
	U = bb
	bS = c5
	bT = c4
	goto s
bC:
	c7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < hY {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = hY + 1
dp:
	be = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if be != 0 {
		goto dq
	}
	c8 = 0
bk:
	aJ = c8
	aK = c7
	c9 = H
	goto bD
dq:
	hZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hZ {
		c8 = be
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = hZ + 1
	c8 = be
	goto bk
}
func Fn4619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, gE, b, gF, bs, bt, cv, gG, cw, gH, aw, gI, bu, cx, gJ, bv int32
	var cy, ax, gK, cz, cA, gL, gM, gN, cB, cC, bw, cD, bx, aW, aF, aX int32
	var by, bz, ay, gO, bA, Q, gP, cE, bB, cF, bC, cG, gQ, R, S, T int32
	var cH, gR, bD, gS, aG, cI, cJ, gT, gU, gV, cK, A, gW, cL, gX, cM int32
	var gY, gZ, B, cN, cO, cP, g0, g1, cQ, g2, g3, g4, r, cR, cS, g5 int32
	var g6, cT, cU, cV, g7, bE, aY, cW, U, cX, cY, cZ, c0, c1, c2, c3 int32
	var bF, c4, c5, bG, c6, g8, c7, g9, ha, hb, hc, hd, aZ, c8, c9, da int32
	var he, bH, db, hf, hg, dc, e, az, hh, bI, V, hi, dd, bJ, de, bK int32
	var df, hj, W, X, Y, dg, hk, bL, hl, aH, dh, di, hm, hn, ho, dj int32
	var C, hp, dk, hq, dl, hr, hs, D, dm, dn, do, ht, hu, dp, hv, hw int32
	var hx, s, dq, dr, hy, hz, ds, dt, du, hA, bM, a0, dv, Z, dw, dx int32
	var dy, dz, dA, dB, dC, a1, dD, bN, bO, bP, dE, hB, dF, hC, hD, hE int32
	var hF, hG, a2, dG, dH, dI, hH, bQ, dJ, hI, hJ, dK, d, dL, dM, hK int32
	var hL, dN, dO, hM, hN, dP, aa, hO, bR, ab, hP, dQ, bS, dR, bT, dS int32
	var hQ, ac, p, t, dT, hR, bU, hS, aI, dU, dV, hT, hU, hV, bV, ad int32
	var hW, dW, hX, dX, hY, hZ, q, dY, dZ, d0, d1, h0, bW, h1, aJ, d2 int32
	var d3, h2, h3, h4, d4, E, h5, d5, h6, d6, h7, h8, x, d7, d8, d9 int32
	var bX, h9, ia, aA, ea, bY, eb, ec, ed, ib, ic, aB, aK, ee, ef, bZ int32
	var b0, eg, eh, ae, K, a3, a4, ei, aC, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, b1, aD, ex, ey, ez, eA, eB, a5, eC int32
	var eD, eE, a6, eF, eG, eH, a7, id, af, L, ie, eI, ig, ih, ii, ij int32
	var ik, b2, eJ, eK, b3, il, eL, b4, eM, im, in, b5, io, b6, eN, ip int32
	var ag, N, iq, eO, ir, is, it, iu, iv, b7, eP, eQ, b8, iw, eR, b9 int32
	var eS, ix, iy, ca, iz, iA, iB, a8, iC, cb, iD, aL, eT, eU, iE, iF int32
	var iG, eV, F, iH, eW, iI, eX, iJ, iK, G, eY, eZ, e0, iL, iM, aM int32
	var aN, e1, e2, cc, cd, e3, e4, ah, O, a9, ba, e5, aO, e6, e7, e8 int32
	var e9, bb, fa, fb, fc, bc, fd, fe, ff, bd, fg, fh, fi, be, fj, fk int32
	var fl, fm, fn, fo, fp, fq, f, ce, iN, iO, fr, iP, fs, iQ, ft, iR int32
	var iS, g, cf, iT, iU, iV, iW, fu, fv, fw, ai, fx, bf, y, aP, cg int32
	var aj, fy, fz, ak, ch, iX, iY, fA, iZ, fB, i0, fC, i1, i2, h, ci int32
	var i3, i4, i5, i6, fD, fE, fF, al, fG, fH, z, aQ, cj, am, fI, fJ int32
	var u, v, c, H, fK, fL, i7, ck, i8, aR, fM, fN, i9, ja, jb, fO int32
	var cl, an, jc, fP, jd, fQ, je, jf, w, fR, fS, cm, fT, jg, cn, fU int32
	var jh, co, ji, jj, jk, bg, cp, fV, fW, fX, fY, aS, fZ, f0, f1, f2 int32
	var jl, bh, f3, f4, cq, f5, f6, f7, f8, f9, ga, gb, cr, cs, gc, gd int32
	var ao, ap, ge, bi, gf, gg, gh, gi, aT, gj, gk, j, i, k, l, n int32
	var o, bj, gl, gm, I, aq, ar, J, as, aE, bk, gn, gp, bl, gq, gr int32
	var gs, gt, gu, ct, bm, bn, bo, bp, bq, gv, gw, at, P, au, av, gx int32
	var gy, gz, gA, br, gB, gC, gD, aU, aV int32
	var jm int64
	_ = gN
	cu = 0
	gE = m.G0
	b = gE - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cu
	gF = m.G1
	jm = *(*int64)(unsafe.Add(a, uint32(gF)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = jm
	if l3 == cu {
		goto aa
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bs <= -1 {
		goto g
	}
	if bs == 0 {
		goto aa
	}
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto aU
	default:
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax + 48221
	gK = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gK
	if -1 < l2 {
		goto aW
	}
	cz = ax + 5883
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cz
	if -1 < l2 {
		goto aY
	}
	cA = ax + 21920
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cA
	gL = m.G12
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = m.Env.PyErr_Format(m, gM, ax+104287, b)
	a = m.M
g:
	gD = m.G1
	Fn4346(m, gD+48214, 1507, gD+2225)
	a = m.M
	aU = b
	aV = 0
i:
	m.G0 = aU + 48
	return aV
ac:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = by
	bz = b + 28
	ay = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(ay)+92))
	bA = gO
a0:
	Q = *(*int32)(unsafe.Add(a, uint32(bA)))
	if Q == 0 {
		goto a1
	}
	gP = m.G5
	if Q != gP {
		goto a2
	}
a1:
	cE = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if cE != 0 {
		bA = cE
		goto a0
	}
	bB = 0
	R = bB
	S = bB
	T = bB
a3:
	cH = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[39])))
	bD = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[43])))
	gS = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	aG = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bD, gS)
	a = m.M
	if aG == 0 {
		goto a4
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cI {
		A = aG
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = cI + 1
	A = aG
ad:
	gW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[55])))
	gX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if cM == 0 {
		goto a5
	}
	gY = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, A, cL)
	a = m.M
	B = gY
a6:
	if B == 0 {
		bF = A
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cN {
		goto ae
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cO
	if cO != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	cP = *(*int32)(unsafe.Add(a, uint32(B)+4))
	g0 = m.G11
	g1 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[56])))
	if cP == g0 {
		goto a7
	}
	g2 = m.G33
	if cP != g2 {
		goto a8
	}
a7:
	g3 = Fn4604(m, B, cQ)
	a = m.M
	r = g3
a9:
	if r != 0 {
		goto ba
	}
	c4 = B
	c5 = 0
bb:
	Fn4328(m, c5)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	Fn4328(m, c4)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	if c6 == bG {
		c7 = bG
		goto bc
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	c7 = g8
bc:
	g9 = m.G22
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = m.G34
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = Fn4401(m, c7, hc, ha)
	a = m.M
	if hd == 0 {
		goto bd
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ay)+88))
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(ay)+88)) = c8
	if aZ == c8 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
r:
	he = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[42])))
	db = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < db {
		dc = bH
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = db + 1
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[42])))
	dc = hg
be:
	Fn4348(m, ay, S, R, T)
	a = m.M
	e = dc
j:
	az = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hh = *(*int32)(unsafe.Add(a, uint32(az)+92))
	bI = hh
bf:
	V = *(*int32)(unsafe.Add(a, uint32(bI)))
	if V == 0 {
		goto bg
	}
	hi = m.G5
	if V != hi {
		goto bh
	}
bg:
	dd = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if dd != 0 {
		bI = dd
		goto bf
	}
	bJ = 0
	W = bJ
	X = bJ
	Y = bJ
bi:
	dg = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[39])))
	bL = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[43])))
	hl = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, hk, bL, hl)
	a = m.M
	if aH == 0 {
		goto bj
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dh {
		C = aH
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = dh + 1
	C = aH
af:
	hp = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[55])))
	hq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(hq)+72))
	if dl == 0 {
		goto bk
	}
	hr = m.T0[dl].(func(*base.Module, int32, int32) int32)(m, C, dk)
	a = m.M
	D = hr
bl:
	if D != 0 {
		goto bm
	}
	bN = 0
	bO = C
ag:
	Fn4328(m, bN)
	a = m.M
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bP
	Fn4328(m, bO)
	a = m.M
	dE = *(*int32)(unsafe.Add(a, uint32(az)+88))
	if dE == bP {
		dF = bP
		goto bn
	}
	hB = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	dF = hB
bn:
	hC = m.G22
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = m.G34
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	hG = Fn4401(m, dF, hF, hD)
	a = m.M
	if hG == 0 {
		goto bo
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(az)+88))
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(az)+88)) = dG
	if a2 == dG {
		goto s
	}
	dH = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < dH {
		goto s
	}
	dI = dH + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = dI
	if dI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
s:
	hH = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[42])))
	dJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < dJ {
		dK = bQ
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = dJ + 1
	hI = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[42])))
	dK = hJ
bp:
	Fn4348(m, az, X, W, Y)
	a = m.M
	d = dK
k:
	dL = 0
	dM = 1538
	hK = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+uint32(_consts[42])))
	dN = Fn4620(m, e, hL)
	a = m.M
	if dL <= dN {
		goto bq
	}
	j = dL
	i = b
	k = 0
	l = e
	n = d
	o = dM
a:
	bj = *(*int32)(unsafe.Add(a, uint32(i)+44))
	if bj == 0 {
		goto t
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gl {
		goto t
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gm
	if gm != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
t:
	I = j
	aq = n
	ar = l
	J = i
	as = k
	aE = o
h:
	bk = *(*int32)(unsafe.Add(a, uint32(J)+40))
	if bk == 0 {
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < gn {
		goto u
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = gp
	if gp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
u:
	bl = *(*int32)(unsafe.Add(a, uint32(J)+36))
	if bl == 0 {
		goto v
	}
	gq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < gq {
		goto v
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = gr
	if gr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
v:
	if I == 0 {
		goto w
	}
	gs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gs {
		goto w
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gt
	if gt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	gu = m.G1
	Fn4346(m, gu+48214, aE, gu+2225)
	a = m.M
	ct = 0
	if ar == ct {
		at = aq
		P = J
		au = as
		av = ct
		goto x
	}
	bm = aq
	bn = ar
	bo = J
	bp = as
	bq = ct
br:
	gv = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < gv {
		at = bm
		P = bo
		au = bp
		av = bq
		goto x
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = gw
	if gw != 0 {
		at = bm
		P = bo
		au = bp
		av = bq
		goto x
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	at = bm
	P = bo
	au = bp
	av = bq
x:
	if at == 0 {
		goto y
	}
	gx = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gx {
		goto y
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gy
	if gy != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
y:
	if au == 0 {
		goto z
	}
	gz = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gz {
		goto z
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gA
	if gA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
z:
	br = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if br == 0 {
		aU = P
		aV = av
		goto i
	}
	gB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gB {
		aU = P
		aV = av
		goto i
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = gC
	if gC != 0 {
		aU = P
		aV = av
		goto i
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aU = P
	aV = av
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	aX = aF
	goto ac
A:
	*(*int32)(unsafe.Add(a, uint32(aW))) = bx + 1
	aF = aW
	goto l
bs:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	cD = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741824 <= cD {
		aF = bw
		goto l
	}
	bx = cD
	aW = bw
	goto A
bt:
	if aw == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cB {
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cC
	if cC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto g
aa:
	switch l2 {
	case 0:
		goto bu
	case 1:
		goto bs
	default:
		goto aV
	}
ab:
	gG = m.G1
	cw = 0
	gH = Fn4490(m, l3, l1+l2<<2, b+24, b+20, l2, bs, gG+48221, cw)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if gH < cw {
		goto bt
	}
	if aw != 0 {
		aX = aw
		goto ac
	}
	gI = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[57])))
	cx = *(*int32)(unsafe.Add(a, uint32(bu)))
	if cx < 1073741824 {
		bx = cx
		aW = bu
		goto A
	}
	aF = bu
	goto l
aU:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cv = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < cv {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = cv + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bt
	goto ab
bu:
	gJ = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[57])))
	cy = *(*int32)(unsafe.Add(a, uint32(bv)))
	if cy < 1073741824 {
		bx = cy
		aW = bv
		goto A
	}
	aF = bv
	goto l
aW:
	cz = ax + 5130
	goto aX
aY:
	cA = ax + 104833
	goto aZ
a2:
	cF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cF {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = cF + 1
bw:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < cG {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = cG + 1
bx:
	gQ = m.Env.PyException_GetTraceback(m, Q)
	a = m.M
	R = Q
	S = bC
	T = gQ
	goto a3
m:
	ge = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bi = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = ac
	if bi == 0 {
		goto B
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gf {
		goto B
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gg
	if gg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
B:
	if p == 0 {
		goto C
	}
	gh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gh {
		goto C
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gi
	if gi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	aT = 0
	if t == aT {
		j = ao
		i = b
		k = aT
		l = e
		n = d
		o = ap
		goto a
	}
	gj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gj {
		j = ao
		i = b
		k = aT
		l = e
		n = d
		o = ap
		goto a
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gk
	if gk != 0 {
		j = ao
		i = b
		k = aT
		l = e
		n = d
		o = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = ao
	i = b
	k = aT
	l = e
	n = d
	o = ap
	goto a
ah:
	ao = 0
	ap = 1544
	goto m
D:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fK
	fL = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[39])))
	ck = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[43])))
	i8 = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, i7, ck, i8)
	a = m.M
	if aR == fK {
		goto by
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < fM {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = fM + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aR
	an = aR
bA:
	jc = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[58])))
	jd = *(*int32)(unsafe.Add(a, uint32(an)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if fQ == 0 {
		goto bB
	}
	je = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, an, fP)
	a = m.M
	w = je
bC:
	if w != 0 {
		goto bD
	}
	gb = 0
bE:
	j = gb
	i = c
	k = H
	l = v
	n = u
	o = 1550
	goto a
c:
	ce = 0
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[42])))
	fr = Fn4620(m, e, iO)
	a = m.M
	if ce <= fr {
		goto bF
	}
	j = ce
	i = b
	k = f
	l = e
	n = d
	o = 1545
	goto a
ai:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	f = fq
	goto c
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if a5 == 0 {
		goto E
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eC {
		goto E
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eD
	if eD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
E:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eE
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a6 == eE {
		goto F
	}
	eF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eF {
		goto F
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eG
	if eG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
F:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eH
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	id = m.G4
	if a7 == eH {
		goto n
	}
	af = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	L = *(*int32)(unsafe.Add(a, uint32(id)))
	if af == L {
		goto b
	}
	ie = *(*int32)(unsafe.Add(a, uint32(L)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(ie)+84))
	if eI&67108864 == 0 {
		goto bG
	}
	ig = Fn4368(m, af, L)
	a = m.M
	b5 = ig
aj:
	if b5 != 0 {
		goto b
	}
	io = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	b6 = io
bH:
	if b6 == 0 {
		goto n
	}
	eN = b6
bI:
	ip = m.G22
	ag = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	N = *(*int32)(unsafe.Add(a, uint32(ip)))
	if ag == N {
		goto b
	}
	iq = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(iq)+84))
	if eO&67108864 == 0 {
		goto bJ
	}
	ir = Fn4368(m, ag, N)
	a = m.M
	ca = ir
ak:
	if ca != 0 {
		goto b
	}
n:
	iz = m.G55
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = Fn4345(m, aa, iA)
	a = m.M
	if iB != 0 {
		goto b
	}
	ao = 0
	ap = 1540
	goto m
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto e
G:
	ex = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ex {
		goto am
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ey
	if ey != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
am:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ez
	if aD == ez {
		goto e
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eA {
		goto e
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eB
	if eB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	goto e
an:
	aD = 0
	goto G
bo:
	Fn4348(m, az, X, W, Y)
	a = m.M
	b1 = 0
	j = b1
	i = b
	k = b1
	l = e
	n = b1
	o = 1533
	goto a
ao:
	bN = dD
	bO = 0
	goto ag
ap:
	dD = 0
	goto ao
bd:
	Fn4348(m, ay, S, R, T)
	a = m.M
	a1 = 0
	j = a1
	i = b
	k = a1
	l = a1
	n = a1
	o = 1528
	goto a
q:
	c4 = 0
	c5 = bF
	goto bb
aq:
	bF = 0
	goto q
a4:
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ == 0 {
		goto bK
	}
	gT = m.G16
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, cJ, gU)
	a = m.M
	if gV == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bK:
	cK = Fn4370(m, bD)
	a = m.M
	if cK == 0 {
		goto aq
	}
	A = cK
	goto ad
a5:
	gZ = m.Env.PyObject_GetAttr(m, A, cL)
	a = m.M
	B = gZ
	goto a6
a8:
	g4 = m.Env.PyObject_GetItem(m, B, cQ)
	a = m.M
	r = g4
	goto a9
ba:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto ar
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	g5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g6 = m.G28
	if g5 != g6 {
		goto bL
	}
	cT = *(*int32)(unsafe.Add(a, uint32(r)))
	if cT <= 1073741823 {
		goto bM
	}
	U = r
H:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cX
	if S == cX {
		goto I
	}
	cY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cY {
		goto I
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cZ
	if cZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
I:
	if R == 0 {
		goto J
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c0 {
		goto J
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c1
	if c1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
J:
	if T == 0 {
		e = U
		goto j
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < c2 {
		e = U
		goto j
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = c3
	if c3 != 0 {
		e = U
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	e = U
	goto j
as:
	if 1073741823 < bE {
		U = aY
		goto H
	}
	cW = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cW
	if cW != 0 {
		U = aY
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	U = aY
	goto H
bL:
	cV = m.Env.PyNumber_Long(m, r)
	a = m.M
	if cV == 0 {
		bF = r
		goto q
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = g7
	aY = cV
	goto as
bM:
	cU = cT + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = cU
	bE = cU
	aY = r
	goto as
bh:
	de = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < de {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = de + 1
bN:
	bK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	df = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < df {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = df + 1
bO:
	hj = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	W = V
	X = bK
	Y = hj
	goto bi
bj:
	di = m.Env.PyErr_Occurred(m)
	a = m.M
	if di == 0 {
		goto bP
	}
	hm = m.G16
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = m.Env.PyErr_GivenExceptionMatches(m, di, hn)
	a = m.M
	if ho == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bP:
	dj = Fn4370(m, bL)
	a = m.M
	if dj == 0 {
		goto ap
	}
	C = dj
	goto af
bk:
	hs = m.Env.PyObject_GetAttr(m, C, dk)
	a = m.M
	D = hs
	goto bl
bm:
	dm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dm {
		goto at
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dn
	if dn != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
at:
	do = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ht = m.G11
	hu = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[59])))
	if do == ht {
		goto bQ
	}
	hv = m.G33
	if do != hv {
		goto bR
	}
bQ:
	hw = Fn4604(m, D, dp)
	a = m.M
	s = hw
bS:
	if s == 0 {
		dD = D
		goto ao
	}
	dq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dq {
		goto au
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dr
	if dr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
au:
	hy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	hz = m.G28
	if hy != hz {
		goto bT
	}
	ds = *(*int32)(unsafe.Add(a, uint32(s)))
	if ds <= 1073741823 {
		goto bU
	}
	Z = s
K:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dw
	if X == dw {
		goto L
	}
	dx = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < dx {
		goto L
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = dy
	if dy != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
L:
	if W == 0 {
		goto M
	}
	dz = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dz {
		goto M
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dA
	if dA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	if Y == 0 {
		d = Z
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dB {
		d = Z
		goto k
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dC
	if dC != 0 {
		d = Z
		goto k
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	d = Z
	goto k
bR:
	hx = m.Env.PyObject_GetItem(m, D, dp)
	a = m.M
	s = hx
	goto bS
av:
	if 1073741823 < bM {
		Z = a0
		goto K
	}
	dv = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dv
	if dv != 0 {
		Z = a0
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	Z = a0
	goto K
bT:
	du = m.Env.PyNumber_Long(m, s)
	a = m.M
	if du != 0 {
		goto bV
	}
	bN = 0
	bO = s
	goto ag
bU:
	dt = ds + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = dt
	bM = dt
	a0 = s
	goto av
bV:
	hA = *(*int32)(unsafe.Add(a, uint32(s)))
	bM = hA
	a0 = du
	goto av
bq:
	if dN != 0 {
		goto aw
	}
	dO = 0
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[42])))
	dP = Fn4620(m, d, hN)
	a = m.M
	if dO <= dP {
		goto bW
	}
	j = dO
	i = b
	k = 0
	l = e
	n = d
	o = dM
	goto a
aw:
	aa = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	bR = hO
bX:
	ab = *(*int32)(unsafe.Add(a, uint32(bR)))
	if ab == 0 {
		goto bY
	}
	hP = m.G5
	if ab != hP {
		goto bZ
	}
bY:
	dQ = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if dQ != 0 {
		bR = dQ
		goto bX
	}
	bS = 0
	ac = bS
	p = bS
	t = bS
b0:
	dT = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[39])))
	bU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[43])))
	hS = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, hR, bU, hS)
	a = m.M
	if aI == 0 {
		goto b1
	}
	dU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dU {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = dU + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	ad = aI
b3:
	hW = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[60])))
	hX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(hX)+72))
	if dX == 0 {
		goto b4
	}
	hY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, ad, dW)
	a = m.M
	q = hY
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q
	if q == 0 {
		goto ax
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dY {
		goto ay
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dZ
	if dZ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d0
	d1 = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[39])))
	bW = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[61])))
	h1 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, h0, bW, h1)
	a = m.M
	if aJ == d0 {
		goto b6
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < d2 {
		E = aJ
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d2 + 1
	E = aJ
az:
	h5 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[62])))
	h6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(h6)+72))
	if d6 == 0 {
		goto b7
	}
	h7 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, E, d5)
	a = m.M
	x = h7
b8:
	if x == 0 {
		aD = E
		goto G
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d7 {
		goto aA
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d8
	if d8 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aA:
	d9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < d9 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = d9 + 1
b9:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bX
	h9 = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	aA = m.Env.PyObject_VectorcallMethod(m, ia, b+24, int32(-2147483647), bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aA
	ea = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ea {
		goto N
	}
	bY = ea + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bY
	if bY != 0 {
		ec = bY
		goto ca
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eb {
		goto N
	}
	ec = eb
ca:
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ed
	if ed != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	if aA == 0 {
		aD = bX
		goto G
	}
	ib = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ic = m.G21
	if ib == ic {
		goto cb
	}
	ae = q
	K = 0
	a3 = bz
	a4 = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	ei = 0
	aC = Fn4371(m, ae, a3, a4, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aC
	if K == ei {
		goto P
	}
	ej = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ej {
		goto P
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ek
	if ek != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
P:
	el = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < el {
		goto aB
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = em
	if em != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	en = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < en {
		goto aC
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = eo
	if eo != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aC:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ep
	if aC == ep {
		goto ax
	}
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eq
	if p == eq {
		goto Q
	}
	er = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < er {
		goto Q
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = es
	if es != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	if ac == 0 {
		goto R
	}
	et = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < et {
		goto R
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eu
	if eu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
R:
	if t == 0 {
		f = aC
		goto c
	}
	ev = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ev {
		f = aC
		goto c
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ew
	if ew == 0 {
		fq = aC
		goto ai
	}
	f = aC
	goto c
bW:
	if dP != 0 {
		goto aw
	}
	u = d
	v = e
	c = b
	H = 0
	goto D
bZ:
	dR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dR {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dR + 1
cc:
	bT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < dS {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = dS + 1
cd:
	hQ = m.Env.PyException_GetTraceback(m, ab)
	a = m.M
	ac = ab
	p = bT
	t = hQ
	goto b0
b1:
	dV = m.Env.PyErr_Occurred(m)
	a = m.M
	if dV == 0 {
		goto aD
	}
	hT = m.G16
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = m.Env.PyErr_GivenExceptionMatches(m, dV, hU)
	a = m.M
	if hV != 0 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto al
aD:
	bV = Fn4370(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bV
	if bV == 0 {
		goto al
	}
	ad = bV
	goto b3
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
b4:
	hZ = m.Env.PyObject_GetAttr(m, ad, dW)
	a = m.M
	q = hZ
	goto b5
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	goto e
b6:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto cf
	}
	h2 = m.G16
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	h4 = m.Env.PyErr_GivenExceptionMatches(m, d3, h3)
	a = m.M
	if h4 == 0 {
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	d4 = Fn4370(m, bW)
	a = m.M
	if d4 == 0 {
		goto an
	}
	E = d4
	goto az
b7:
	h8 = m.Env.PyObject_GetAttr(m, E, d5)
	a = m.M
	x = h8
	goto b8
cb:
	aB = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ee {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ee + 1
cg:
	ef = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ef {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = ef + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB
	bZ = 2
	b0 = b + 24
	eg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eg {
		ae = aB
		K = aK
		a3 = b0
		a4 = bZ
		goto O
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eh
	if eh != 0 {
		ae = aB
		K = aK
		a3 = b0
		a4 = bZ
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	ae = aB
	K = aK
	a3 = b0
	a4 = bZ
	goto O
b:
	a8 = m.G1
	Fn4346(m, a8+48214, 1540, a8+2225)
	a = m.M
	Fn4347(m, aa, b+44, b+36, b+40)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[39])))
	cb = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[43])))
	iD = *(*int32)(unsafe.Add(a, uint32(cb)+12))
	aL = m.Env.X_PyDict_GetItem_KnownHash(m, iC, cb, iD)
	a = m.M
	if aL == 0 {
		goto ci
	}
	eT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eT {
		F = aL
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eT + 1
	F = aL
aE:
	iH = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[58])))
	iI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(iI)+72))
	if eX == 0 {
		goto cj
	}
	iJ = m.T0[eX].(func(*base.Module, int32, int32) int32)(m, F, eW)
	a = m.M
	G = iJ
ck:
	eY = 1544
	if G == 0 {
		ao = F
		ap = eY
		goto m
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eZ {
		goto aF
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = e0
	if e0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aF:
	iL = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iM = m.G21
	if iL == iM {
		goto cl
	}
	ah = G
	O = 0
	a9 = -2147483647
	ba = bz
S:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	e5 = 0
	aO = Fn4371(m, ah, ba, a9, e5)
	a = m.M
	if O == e5 {
		goto T
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < e6 {
		goto T
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e7
	if e7 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	e8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < e8 {
		goto aG
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = e9
	if e9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aG:
	if aO != 0 {
		goto cm
	}
	ao = 0
	ap = eY
	goto m
bG:
	ih = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+84))
	if -1 < ii {
		goto o
	}
	if -1 < eI {
		goto o
	}
	ij = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if ij&1073741824 == 0 {
		goto o
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if ik&64 == 0 {
		goto o
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if b2 == 0 {
		goto cn
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if eJ < 1 {
		eN = a7
		goto bI
	}
	eK = eJ
	b3 = b2 + 16
co:
	il = *(*int32)(unsafe.Add(a, uint32(b3)))
	if il == L {
		goto b
	}
	eL = eK + -1
	if eL == 0 {
		b6 = a7
		goto bH
	}
	eK = eL
	b3 = b3 + 4
	goto co
o:
	in = m.Env.PyErr_GivenExceptionMatches(m, af, L)
	a = m.M
	b5 = in
	goto aj
cn:
	b4 = af
cp:
	if b4 == 0 {
		goto cq
	}
	eM = *(*int32)(unsafe.Add(a, uint32(b4)+128))
	if eM == L {
		goto b
	}
	b4 = eM
	goto cp
cq:
	im = m.G18
	b5 = base.B2i32(L == im)
	goto aj
bJ:
	is = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	it = *(*int32)(unsafe.Add(a, uint32(is)+84))
	if -1 < it {
		goto p
	}
	if -1 < eO {
		goto p
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ag)+84))
	if iu&1073741824 == 0 {
		goto p
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if iv&64 == 0 {
		goto p
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if b7 == 0 {
		goto cr
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if eP < 1 {
		goto n
	}
	eQ = eP
	b8 = b7 + 16
cs:
	iw = *(*int32)(unsafe.Add(a, uint32(b8)))
	if iw == N {
		goto b
	}
	eR = eQ + -1
	if eR == 0 {
		goto n
	}
	eQ = eR
	b8 = b8 + 4
	goto cs
p:
	iy = m.Env.PyErr_GivenExceptionMatches(m, ag, N)
	a = m.M
	ca = iy
	goto ak
cr:
	b9 = ag
ct:
	if b9 == 0 {
		goto cu
	}
	eS = *(*int32)(unsafe.Add(a, uint32(b9)+128))
	if eS == N {
		goto b
	}
	b9 = eS
	goto ct
cu:
	ix = m.G18
	ca = base.B2i32(N == ix)
	goto ak
ci:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto cv
	}
	iE = m.G16
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, eU, iF)
	a = m.M
	if iG == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	eV = Fn4370(m, cb)
	a = m.M
	if eV == 0 {
		goto ah
	}
	F = eV
	goto aE
cj:
	iK = m.Env.PyObject_GetAttr(m, F, eW)
	a = m.M
	G = iK
	goto ck
cl:
	aM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < e1 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = e1 + 1
cw:
	e2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < e2 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = e2 + 1
cx:
	cc = 2
	cd = b + 24
	e3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < e3 {
		ah = aM
		O = aN
		a9 = cc
		ba = cd
		goto S
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = e4
	if e4 != 0 {
		ah = aM
		O = aN
		a9 = cc
		ba = cd
		goto S
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	ah = aM
	O = aN
	a9 = cc
	ba = cd
	goto S
cm:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bb == 0 {
		goto U
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fa {
		goto U
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fb
	if fb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
U:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fc
	bc = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bc == fc {
		goto V
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fd {
		goto V
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fe
	if fe != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
V:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ff
	bd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bd == ff {
		goto W
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fg {
		goto W
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fh
	if fh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
W:
	fi = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	be = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = ac
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fj
	if be == fj {
		goto X
	}
	fk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fk {
		goto X
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fl
	if fl != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
X:
	if p == 0 {
		goto Y
	}
	fm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fm {
		goto Y
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fn
	if fn != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	if t == 0 {
		f = aO
		goto c
	}
	fo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fo {
		f = aO
		goto c
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fp
	if fp != 0 {
		f = aO
		goto c
	}
	fq = aO
	goto ai
bF:
	if fr != 0 {
		goto cy
	}
	ak = e
cz:
	ch = 0
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[42])))
	fA = Fn4620(m, d, iY)
	a = m.M
	if ch <= fA {
		goto cA
	}
	j = ch
	i = b
	k = f
	l = ak
	n = d
	o = 1547
	goto a
cy:
	iP = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[63])))
	iQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if ft == 0 {
		goto cB
	}
	iR = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, f, fs)
	a = m.M
	g = iR
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	cf = 1546
	if g == 0 {
		j = ce
		i = b
		k = f
		l = e
		n = d
		o = cf
		goto a
	}
	iT = m.G9
	if g == iT {
		goto aH
	}
	iU = m.G10
	if g == iU {
		goto aH
	}
	iV = m.G5
	if g != iV {
		goto cD
	}
aH:
	iW = m.G9
	fw = base.B2i32(g == iW)
cE:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if fw != 0 {
		goto cF
	}
	if 1073741823 < ai {
		goto aI
	}
	fx = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fx
	if fx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aI:
	bf = 0
	y = Fn4550(m, aX, bf, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	if y == bf {
		j = bf
		i = b
		k = f
		l = e
		n = d
		o = cf
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if aP < 1073741824 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	aj = y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fy = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fy {
		goto aJ
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fz
	if fz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ak = aj
	goto cz
cB:
	iS = m.Env.PyObject_GetAttr(m, f, fs)
	a = m.M
	g = iS
	goto cC
cD:
	fu = 0
	fv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if fv < fu {
		j = fu
		i = b
		k = f
		l = e
		n = d
		o = cf
		goto a
	}
	fw = fv
	goto cE
aK:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	aj = cg
	goto f
cG:
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	if aP == 1073741823 {
		aj = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		aj = y
		goto f
	}
	cg = y
	goto aK
cF:
	if !(ai < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
		aj = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	if ai == 1073741823 {
		aj = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai == 0 {
		cg = g
		goto aK
	}
	aj = g
	goto f
cA:
	if fA == 0 {
		u = d
		v = ak
		c = b
		H = f
		goto D
	}
	iZ = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[64])))
	i0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fC = *(*int32)(unsafe.Add(a, uint32(i0)+72))
	if fC == 0 {
		goto cH
	}
	i1 = m.T0[fC].(func(*base.Module, int32, int32) int32)(m, f, fB)
	a = m.M
	h = i1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	ci = 1548
	if h != 0 {
		goto cJ
	}
	j = ch
	i = b
	k = f
	l = ak
	n = d
	o = ci
	goto a
cH:
	i2 = m.Env.PyObject_GetAttr(m, f, fB)
	a = m.M
	h = i2
	goto cI
cJ:
	i3 = m.G9
	if h == i3 {
		goto aL
	}
	i4 = m.G10
	if h == i4 {
		goto aL
	}
	i5 = m.G5
	if h != i5 {
		goto cK
	}
aL:
	i6 = m.G9
	fF = base.B2i32(h == i6)
cL:
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if fF != 0 {
		goto cM
	}
	if 1073741823 < al {
		goto aM
	}
	fG = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fG
	if fG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aM:
	fH = 0
	z = Fn4550(m, aX, 1, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z
	if z != 0 {
		goto cN
	}
	j = fH
	i = b
	k = f
	l = ak
	n = d
	o = ci
	goto a
cK:
	fD = 0
	fE = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if fD <= fE {
		fF = fE
		goto cL
	}
	j = fD
	i = b
	k = f
	l = ak
	n = d
	o = ci
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fI {
		goto aN
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fJ
	if fJ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	u = am
	v = ak
	c = b
	H = f
	goto D
aO:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	am = cj
	goto d
cN:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aQ < 1073741824 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	am = z
	goto d
cM:
	if !(al < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
		am = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	if al == 1073741823 {
		am = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al == 0 {
		cj = h
		goto aO
	}
	am = h
	goto d
cO:
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	if aQ == 1073741823 {
		am = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ
	if aQ != 0 {
		am = z
		goto d
	}
	cj = z
	goto aO
by:
	fN = m.Env.PyErr_Occurred(m)
	a = m.M
	if fN == 0 {
		goto aP
	}
	i9 = m.G16
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = m.Env.PyErr_GivenExceptionMatches(m, fN, ja)
	a = m.M
	if jb != 0 {
		goto cP
	}
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fO
	I = fO
	aq = u
	ar = v
	J = c
	as = H
	aE = 1550
	goto h
aP:
	cl = Fn4370(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cl
	if cl != 0 {
		an = cl
		goto bA
	}
	I = 0
	aq = u
	ar = v
	J = c
	as = H
	aE = 1550
	goto h
cP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aP
bB:
	jf = m.Env.PyObject_GetAttr(m, an, fP)
	a = m.M
	w = jf
	goto bC
cQ:
	cr = 0
	cs = 1550
	gc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gc {
		I = cr
		aq = u
		ar = v
		J = c
		as = H
		aE = cs
		goto h
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gd
	if gd != 0 {
		I = cr
		aq = u
		ar = v
		J = c
		as = H
		aE = cs
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	I = cr
	aq = u
	ar = v
	J = c
	as = H
	aE = cs
	goto h
cR:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	bm = u
	bn = v
	bo = c
	bp = H
	bq = ga
	goto br
bD:
	fR = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fR {
		goto aQ
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fS
	if fS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aQ:
	cm = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cm
	if cm == 0 {
		goto cQ
	}
	fT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fT {
		cn = cm
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = fT + 1
	jg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cn = jg
cS:
	*(*int32)(unsafe.Add(a, uint32(cn)+16)) = v
	fU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < fU {
		co = cn
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = fU + 1
	jh = *(*int32)(unsafe.Add(a, uint32(c)+44))
	co = jh
cT:
	*(*int32)(unsafe.Add(a, uint32(co)+20)) = u
	ji = *(*int32)(unsafe.Add(a, uint32(w)+4))
	jj = m.G21
	if ji == jj {
		goto cU
	}
	jk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = w
	fZ = jk
	f0 = bz
	f1 = -2147483647
cV:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = co
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fZ
	f2 = 0
	jl = Fn4371(m, aS, f0, f1, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = jl
	bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bh == f2 {
		goto Z
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < f3 {
		goto Z
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = f4
	if f4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f5 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < f5 {
		goto aR
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = f6
	if f6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aR:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f8 {
		goto aS
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = f9
	if f9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aS:
	ga = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ga != 0 {
		goto cR
	}
	gb = f7
	goto bE
cU:
	bg = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bg
	cp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fV {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fV + 1
cW:
	fW = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fW {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fW + 1
cX:
	fX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fX {
		goto aT
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fY
	if fY != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aT:
	aS = cp
	fZ = bg
	f0 = c + 24
	f1 = 2
	goto cV
}
func Fn8794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a7, kj, b, c, kk, kl, cT, ea, km, kn, ko, aP, eb, ec, kp, kq int32
	var cU, ed, ee, ef, cV, cW, eg, kr, X, ks, kt, b6, b7, eh, ei, ej int32
	var ek, el, bu, em, a8, cX, a9, en, eo, ep, eq, er, es, et, eu, ev int32
	var ew, b8, ex, ey, cY, ez, eA, ku, cZ, aQ, kv, eB, c0, eC, c1, eD int32
	var kw, P, Q, R, aR, eE, kx, ky, kz, aS, eF, eG, eH, kA, eI, eJ int32
	var aT, kB, eK, eL, eM, av, eN, kC, eO, eP, aU, eQ, eR, eS, b9, kD int32
	var eT, aV, kE, ca, cb, eU, eV, eW, eX, ba, bv, eY, eZ, c2, bb, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, kF, kG, cc, e8, e9, c3, fa, c4, c5 int32
	var c6, c7, fb, cd, bw, x, y, z, A, fc, fd, kH, c8, aW, kI, fe int32
	var c9, ff, da, fg, kJ, E, F, G, kK, kL, kM, kN, fh, bx, kO, kP int32
	var kQ, kR, bc, fi, fj, fk, fl, db, fm, kS, kT, fn, kU, kV, kW, H int32
	var fo, fp, kX, kY, kZ, by, fq, dc, fr, fs, ft, fu, fv, fw, dd, fx int32
	var k0, Y, aX, ce, fy, fz, k1, k2, k3, k4, k5, bd, be, fA, fB, de int32
	var fC, fD, aw, cf, aY, cg, fE, bf, fF, fG, fH, fI, fJ, fK, fL, fM int32
	var fN, fO, df, fP, fQ, ch, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0 int32
	var f1, f2, f3, f4, f5, f6, k6, k7, dg, dh, f7, di, dj, k8, dk, f8 int32
	var dl, f9, dm, dn, do, ga, gb, gc, k9, la, aZ, a0, a1, a2, gd, ge int32
	var gf, gg, gh, gi, lb, lc, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt int32
	var gu, gv, bz, bA, bB, bC, bD, bE, bF, gw, dp, gx, ld, Z, le, lf int32
	var ci, cj, gy, gz, gA, gB, bG, bg, gC, gD, dq, bh, gE, gF, gG, gH int32
	var gI, gJ, gK, gL, gM, dr, gN, gO, bH, bI, bJ, bK, bL, bM, bN, gP int32
	var gQ, gR, gS, gT, gU, ck, gV, gW, i, j, k, l, n, o, B, h int32
	var cl, gX, gY, cm, gZ, g0, cn, g1, g2, co, g3, g4, g5, lg, lh, li int32
	var cp, lj, g6, lk, ll, lm, g7, ln, lo, lp, lq, a3, g8, g9, ds, ha int32
	var hb, hc, hd, he, hf, lr, hg, ls, hh, lt, lu, S, ax, bO, ay, az int32
	var aA, aB, bi, lv, lw, lx, ly, lz, dt, hi, hj, lA, lB, lC, lD, du int32
	var aa, bj, ab, ac, ad, ae, hk, cq, hl, hm, hn, ho, hp, hq, cr, hr int32
	var hs, ht, cs, hu, hv, hw, ct, hx, hy, hz, cu, hA, hB, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, I, J, K, C, lE, hM, lF, hN, lG int32
	var lH, lI, hO, lJ, lK, lL, lM, a4, hP, hQ, hR, hS, hT, hU, lN, cv int32
	var hV, hW, dv, dw, cw, cx, cy, hX, d, e, f, cz, hY, hZ, h0, cA int32
	var h1, h2, h3, cB, h4, h5, aC, cC, h6, h7, h8, h9, lO, cD, a5, aD int32
	var lP, ia, lQ, lR, lS, lT, lU, dx, ib, ic, dy, lV, id, dz, ie, lW int32
	var lX, dA, cE, lY, dB, lZ, bP, ig, ih, l3, l4, l5, ii, af, l6, ij int32
	var l7, ik, l8, l9, ag, il, im, in, ma, mb, dC, dD, io, ip, iq, ir int32
	var bQ, bk, is, it, dE, mc, iu, iv, iw, ix, iy, iz, bR, cF, md, me int32
	var L, bS, ah, iA, iB, iC, mf, mg, mh, iD, mi, mj, mk, ml, mm, mn int32
	var dF, dG, iE, iF, iG, iH, bT, iI, iJ, dH, bl, iK, iL, iM, iN, iO int32
	var iP, iQ, iR, dI, iS, iT, mo, mp, mq, mr, N, bU, ai, iU, iV, ms int32
	var mt, mu, iW, mv, mw, mx, my, mz, mA, dJ, dK, iX, iY, iZ, i0, i1 int32
	var bV, i2, dL, bm, i3, i4, i5, i6, i7, i8, i9, ja, dM, jb, jc, mB int32
	var mC, mD, jd, mE, mF, mG, dN, dO, bn, aE, bo, dP, dQ, dR, bp, je int32
	var mH, mI, cG, jf, jg, jh, ji, jj, jk, cH, dS, D, aF, g, aj, T int32
	var U, V, jl, dT, jm, mJ, ak, a6, cI, jn, jo, mK, mL, mM, mN, mO int32
	var cJ, cK, jp, jq, jr, js, bW, bq, jt, ju, jv, br, jw, jx, jy, jz int32
	var jA, jB, dU, jC, jD, jE, jF, dV, jG, jH, dW, cL, bX, bY, bZ, jI int32
	var jJ, jK, jL, jM, jN, jO, jP, mP, cM, jQ, jR, p, q, r, s, t int32
	var u, v, w, dX, dY, dZ, d0, d1, d2, d3, d4, d5, al, W, am, an int32
	var ao, ap, aq, bs, ar, as, jS, cN, jT, jU, jV, jW, jX, jY, b0, b1 int32
	var jZ, aG, aH, aI, at, aJ, aK, aL, cO, j0, j1, bt, b2, aM, au, aN int32
	var aO, b3, cP, j2, j3, cQ, j4, j5, cR, j6, j7, j8, j9, ka, kb, kc int32
	var kd, mQ, ke, b4, cS, O, mR, kf, kg int32
	var kh, d6, d7, b5, ki, d8, d9 int64
	_ = mI
	a7 = 0
	kj = m.G0
	b = kj - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a7
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch kk {
	case 0:
		goto bm
	case 1:
		goto bn
	case 2:
		goto bo
	case 3:
		goto bp
	case 4:
		goto bq
	case 5:
		goto br
	case 6:
		goto bs
	case 7:
		goto bt
	case 8:
		goto bu
	case 9:
		goto bv
	default:
		kf = b
		kg = a7
	}
bw:
	m.G0 = kf + 32
	return kg
d:
	mR = *(*int32)(unsafe.Add(a, uint32(O)+28))
	kf = O
	kg = mR
	goto bw
n:
	*(*int32)(unsafe.Add(a, uint32(b4)+56)) = -1
	Fn8491(m, b4)
	a = m.M
	O = cS
	goto d
h:
	cP = *(*int32)(unsafe.Add(a, uint32(au)+20))
	if cP == 0 {
		goto p
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < j2 {
		goto p
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = j3
	if j3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
p:
	cQ = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if cQ == 0 {
		goto q
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < j4 {
		goto q
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = j5
	if j5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
q:
	cR = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if cR == 0 {
		goto r
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < j6 {
		goto r
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = j7
	if j7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
r:
	if aM == 0 {
		goto s
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < j8 {
		goto s
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = j9
	if j9 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
s:
	if aN == 0 {
		goto t
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ka {
		goto t
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kb
	if kb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
t:
	if aO == 0 {
		goto u
	}
	kc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < kc {
		goto u
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = kd
	if kd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
u:
	mQ = *(*int32)(unsafe.Add(a, uint32(b2)+88))
	if mQ == 0 {
		b4 = bt
		cS = au
		goto n
	}
	ke = m.G1
	Fn8688(m)
	a = m.M
	Fn8478(m, ke+41568, b3, ke+2303)
	a = m.M
	b4 = bt
	cS = au
	goto n
i:
	cO = *(*int32)(unsafe.Add(a, uint32(at)+24))
	if cO == 0 {
		bt = aG
		b2 = aH
		aM = aI
		au = at
		aN = aJ
		aO = aK
		b3 = aL
		goto h
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < j0 {
		bt = aG
		b2 = aH
		aM = aI
		au = at
		aN = aJ
		aO = aK
		b3 = aL
		goto h
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = j1
	if j1 != 0 {
		bt = aG
		b2 = aH
		aM = aI
		au = at
		aN = aJ
		aO = aK
		b3 = aL
		goto h
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
	bt = aG
	b2 = aH
	aM = aI
	au = at
	aN = aJ
	aO = aK
	b3 = aL
	goto h
j:
	jZ = 0
	aG = l0
	aH = l1
	aI = jZ
	at = b
	aJ = jZ
	aK = b0
	aL = b1
	goto i
f:
	jS = *(*int32)(unsafe.Add(a, uint32(W)+92))
	cN = *(*int32)(unsafe.Add(a, uint32(jS)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = bs
	if cN == 0 {
		goto v
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jT {
		goto v
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jU
	if jU != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
v:
	if ar == 0 {
		goto w
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jV {
		goto w
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jW
	if jW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
w:
	if as == 0 {
		aG = al
		aH = W
		aI = am
		at = an
		aJ = ao
		aK = ap
		aL = aq
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jX {
		aG = al
		aH = W
		aI = am
		at = an
		aJ = ao
		aK = ap
		aL = aq
		goto i
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jY
	if jY != 0 {
		aG = al
		aH = W
		aI = am
		at = an
		aJ = ao
		aK = ap
		aL = aq
		goto i
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aG = al
	aH = W
	aI = am
	at = an
	aJ = ao
	aK = ap
	aL = aq
	goto i
x:
	al = dX
	W = dY
	am = 0
	an = dZ
	ao = d0
	ap = d1
	aq = d2
	bs = d3
	ar = d4
	as = d5
	goto f
a:
	dX = p
	dY = q
	dZ = r
	d0 = 0
	d1 = s
	d2 = t
	d3 = u
	d4 = v
	d5 = w
	goto x
bx:
	*(*int32)(unsafe.Add(a, uint32(aj)+48)) = V
	*(*int32)(unsafe.Add(a, uint32(aj)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(aj)+40)) = U
	cM = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if cM == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = 0
	jQ = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jQ {
		goto y
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jR
	if jR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = 7
	O = g
	goto d
ao:
	if bY == 0 {
		goto z
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jI {
		goto z
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jJ
	if jJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
z:
	if bX == 0 {
		goto A
	}
	jK = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jK {
		goto A
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jL
	if jL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
A:
	if bZ == 0 {
		goto B
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jM {
		goto B
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jN
	if jN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
B:
	jO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cL)+28)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < jP {
		b4 = dW
		cS = cL
		goto n
	}
	mP = m.G5
	*(*int32)(unsafe.Add(a, uint32(mP))) = jP + 1
	b4 = dW
	cS = cL
	goto n
k:
	jl = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = jl
	dT = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	jm = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jm {
		ak = dT
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = jm + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	ak = mJ
by:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	a6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = a6
	cI = 691
	if a6 == 0 {
		p = D
		q = aF
		r = g
		s = jl
		t = cI
		u = T
		v = U
		w = V
		goto a
	}
	jn = 0
	jo = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[65])))
	mL = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[66])))
	mM = m.Env.PyDict_SetItem(m, a6, mK, mL)
	a = m.M
	if mM < jn {
		p = D
		q = aF
		r = g
		s = jn
		t = cI
		u = T
		v = U
		w = V
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	mO = m.G21
	if mN == mO {
		goto bz
	}
	bW = ak
	bq = 0
	jt = -2147483647
	ju = g + 4
bA:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	jv = 0
	br = Fn8476(m, bW, ju, jt, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = br
	if bq == jv {
		goto C
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jw {
		goto C
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jx
	if jx != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	jy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jy {
		goto ap
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jz
	if jz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	jA = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < jA {
		goto aq
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = jB
	if jB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
aq:
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = dU
	if br == dU {
		p = D
		q = aF
		r = g
		s = dU
		t = cI
		u = T
		v = U
		w = V
		goto a
	}
	jC = Fn8687(m, D, br, g+28)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jD {
		goto ar
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jE
	if jE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ar:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = jF
	if jC == 1 {
		goto bx
	}
	if jC != 0 {
		p = D
		q = aF
		r = g
		s = jF
		t = cI
		u = T
		v = U
		w = V
		goto a
	}
	dV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	jG = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jG {
		goto as
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = jH
	if jH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = 0
	dW = D
	cL = g
	bX = T
	bY = U
	bZ = V
	goto ao
at:
	p = l0
	q = l1
	r = b
	s = aC
	t = 684
	u = d
	v = e
	w = f
	goto a
D:
	p = l0
	q = l1
	r = b
	s = 0
	t = dS
	u = d
	v = e
	w = f
	goto a
E:
	je = m.Env.PyThreadState_Get(m)
	a = m.M
	if bo == 0 {
		goto au
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bo)+20))
	if mH == aE {
		goto au
	}
	mI = m.Env.PyException_SetTraceback(m, bo, aE)
	a = m.M
au:
	cG = *(*int32)(unsafe.Add(a, uint32(je)+88))
	*(*int32)(unsafe.Add(a, uint32(je)+88)) = bo
	if cG == 0 {
		goto F
	}
	jf = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jf {
		goto F
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = jg
	if jg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
F:
	if bp == 0 {
		goto G
	}
	jh = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jh {
		goto G
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ji
	if ji != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
G:
	if aE == 0 {
		goto H
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jj {
		goto H
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jk
	if jk != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = cH
	*(*int32)(unsafe.Add(a, uint32(bn)+24)) = cH
	*(*int32)(unsafe.Add(a, uint32(bn)+16)) = cH
	p = dN
	q = dO
	r = bn
	s = cH
	t = 689
	u = dP
	v = dQ
	w = dR
	goto a
b:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cz == 0 {
		goto I
	}
	hY = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < hY {
		goto I
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = hZ
	if hZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
I:
	h0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cA == h0 {
		goto J
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < h1 {
		goto J
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = h2
	if h2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
J:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h3
	cB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cB == h3 {
		goto K
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < h4 {
		goto K
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = h5
	if h5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
K:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	cC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if cC == aC {
		goto L
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < h6 {
		goto L
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = h7
	if h7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
L:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	lO = m.G66
	cD = 675
	if h9 == h8 {
		p = l0
		q = l1
		r = b
		s = aC
		t = cD
		u = d
		v = e
		w = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(lO)))
	if a5 == aD {
		goto M
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(lP)+84))
	if ia&67108864 == 0 {
		goto bB
	}
	lQ = Fn8795(m, a5, aD)
	a = m.M
	dA = lQ
av:
	if dA == 0 {
		p = l0
		q = l1
		r = b
		s = aC
		t = cD
		u = d
		v = e
		w = f
		goto a
	}
M:
	cE = m.G1
	Fn8478(m, cE+41543, 675, cE+2303)
	a = m.M
	Fn8690(m, l1, b+24, b+12, b+16)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[67])))
	dB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[68])))
	lZ = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, lY, dB, lZ)
	a = m.M
	if bP == 0 {
		goto bC
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ig {
		af = bP
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = ig + 1
	af = bP
aw:
	l6 = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[69])))
	l7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if ik == 0 {
		goto bD
	}
	l8 = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, af, ij)
	a = m.M
	ag = l8
bE:
	il = 684
	if ag == 0 {
		dX = l0
		dY = l1
		dZ = b
		d0 = af
		d1 = aC
		d2 = il
		d3 = d
		d4 = e
		d5 = f
		goto x
	}
	im = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < im {
		goto ax
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = in
	if in != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ax:
	ma = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mb = m.G21
	if ma == mb {
		goto bF
	}
	bQ = ag
	bk = 0
	is = b + 4
	it = -2147483648
bG:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dE
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	mc = Fn8476(m, bQ, is, it, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mc
	if bk == dE {
		goto N
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iu {
		goto N
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iv
	if iv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
N:
	iw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iw {
		goto ay
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ix
	if ix != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ay:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if iy == 0 {
		dS = il
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = iy
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iz
	bR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(bR)))
	md = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if md == iz {
		goto bH
	}
	if 1073741823 < cF {
		L = bR
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = cF + 1
	me = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = me
bI:
	bS = 686
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah != 0 {
		goto bJ
	}
	iA = 0
	al = l0
	W = l1
	am = L
	an = b
	ao = iA
	ap = iA
	aq = bS
	bs = d
	ar = e
	as = f
	goto f
az:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	if 1073741823 < dw {
		D = l0
		aF = l1
		g = b
		aj = c
		T = cw
		U = cx
		V = cy
		goto k
	}
	hX = dw + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = hX
	if hX != 0 {
		D = l0
		aF = l1
		g = b
		aj = c
		T = cw
		U = cx
		V = cy
		goto k
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
	D = l0
	aF = l1
	g = b
	aj = c
	T = cw
	U = cx
	V = cy
	goto k
e:
	if C == 0 {
		D = l0
		aF = l1
		g = b
		aj = c
		T = I
		U = J
		V = K
		goto k
	}
	lE = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[70])))
	lF = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(lF)+64))
	if hN != 0 {
		goto bK
	}
	lG = m.Env.PyObject_Call(m, C, hM, int32(0))
	a = m.M
	a4 = lG
aA:
	hP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hP {
		goto aB
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hQ
	if hQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	if a4 == 0 {
		d = I
		e = J
		f = K
		goto b
	}
	hR = Fn8687(m, l0, a4, b+28)
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < hS {
		goto aC
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hT
	if hT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aC:
	if hR == 1 {
		goto bL
	}
	if hR != 0 {
		d = I
		e = J
		f = K
		goto b
	}
	hU = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	lN = *(*int32)(unsafe.Add(a, uint32(hU)))
	dv = hU
	dw = lN
	cw = I
	cx = J
	cy = K
	goto az
aD:
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
	I = hI
	J = hJ
	K = hK
	C = hL
	goto e
bM:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cr == 0 {
		goto O
	}
	hr = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hr {
		goto O
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = hs
	if hs != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
O:
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ht
	cs = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cs == ht {
		goto P
	}
	hu = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hu {
		goto P
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = hv
	if hv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
P:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hw
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ct == hw {
		goto Q
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < hx {
		goto Q
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = hy
	if hy != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
Q:
	hz = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cu = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = bO
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hA
	if cu == hA {
		goto R
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < hB {
		goto R
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = hC
	if hC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
R:
	if ax == 0 {
		goto S
	}
	hD = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hD {
		goto S
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hE
	if hE != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	if ay == 0 {
		I = az
		J = aA
		K = aB
		C = bi
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < hF {
		I = az
		J = aA
		K = aB
		C = bi
		goto e
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = hG
	if hG != 0 {
		I = az
		J = aA
		K = aB
		C = bi
		goto e
	}
	hH = ay
	hI = az
	hJ = aA
	hK = aB
	hL = bi
	goto aD
g:
	hk = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cq = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = bj
	if cq == 0 {
		goto T
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hl {
		goto T
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hm
	if hm != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
T:
	if aa == 0 {
		goto U
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hn {
		goto U
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ho
	if ho != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	if ab == 0 {
		d = ac
		e = ad
		f = ae
		goto b
	}
	hp = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hp {
		d = ac
		e = ad
		f = ae
		goto b
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hq
	if hq != 0 {
		d = ac
		e = ad
		f = ae
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	d = ac
	e = ad
	f = ae
	goto b
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	lv = m.G9
	if S == lv {
		goto aE
	}
	lw = m.G10
	if S == lw {
		goto aE
	}
	lx = m.G5
	if S != lx {
		goto bN
	}
aE:
	ly = m.G9
	dt = base.B2i32(S == ly)
bO:
	hi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hi {
		goto aF
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hj
	if hj != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aF:
	if dt < 0 {
		aa = ax
		bj = bO
		ab = ay
		ac = az
		ad = aA
		ae = aB
		goto g
	}
	if dt != 0 {
		goto bM
	}
	lA = m.Env.PyThreadState_Get(m)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	lC = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn8508(m, lA, lB, lC, lD)
	a = m.M
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = du
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = du
	aa = ax
	bj = bO
	ab = ay
	ac = az
	ad = aA
	ae = aB
	goto g
c:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cl == 0 {
		goto W
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < gX {
		goto W
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = gY
	if gY != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
W:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if cm == 0 {
		goto X
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < gZ {
		goto X
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = g0
	if g0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
X:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if cn == 0 {
		goto Y
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < g1 {
		goto Y
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = g2
	if g2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
Y:
	co = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if co == 0 {
		goto Z
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < g3 {
		goto Z
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = g4
	if g4 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
Z:
	g5 = m.G1
	Fn8478(m, g5+41543, B, g5+2303)
	a = m.M
	Fn8690(m, l1, b+12, b+20, b+24)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lh
	li = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = li
	cp = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cp
	if cp == 0 {
		aa = i
		bj = j
		ab = k
		ac = l
		ad = n
		ae = o
		goto g
	}
	lj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lj)+64))
	if g6 != 0 {
		goto bP
	}
	lk = m.Env.PyObject_Call(m, h, cp, int32(0))
	a = m.M
	a3 = lk
aG:
	g8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g8 {
		goto aH
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g9
	if g9 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aH:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ha {
		goto aI
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = hb
	if hb != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
aI:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hc
	if a3 == hc {
		aa = i
		bj = j
		ab = k
		ac = l
		ad = n
		ae = o
		goto g
	}
	hd = Fn8687(m, l0, a3, b+28)
	a = m.M
	he = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < he {
		goto aJ
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = hf
	if hf != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aJ:
	if hd == 1 {
		goto bQ
	}
	if hd != 0 {
		aa = i
		bj = j
		ab = k
		ac = l
		ad = n
		ae = o
		goto g
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hg
	S = lr
	ax = i
	bO = j
	ay = k
	az = l
	aA = n
	aB = o
	bi = hg
	goto V
bR:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bA
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bD
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ck == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < gV {
		goto aa
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = gW
	if gW != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	O = b
	goto d
aK:
	if bH == 0 {
		goto ab
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gP {
		goto ab
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gQ
	if gQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ab:
	if bI == 0 {
		goto ac
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gR {
		goto ac
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = gS
	if gS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ac:
	if bJ == 0 {
		I = bK
		J = bL
		K = bM
		C = bN
		goto e
	}
	gT = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gT {
		I = bK
		J = bL
		K = bM
		C = bN
		goto e
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gU
	if gU == 0 {
		hH = bJ
		hI = bK
		hJ = bL
		hK = bM
		hL = bN
		goto aD
	}
	I = bK
	J = bL
	K = bM
	C = bN
	goto e
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gw
	dp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < gx {
		Z = dp
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = gx + 1
	ld = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Z = ld
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Z
	le = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	lf = m.G21
	if le == lf {
		goto bT
	}
	bG = Z
	bg = gw
	gC = b + 4
	gD = -2147483648
bU:
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = Fn8476(m, bG, gC, gD, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bh
	if bg == dq {
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gE {
		goto ad
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = gF
	if gF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < gG {
		goto aM
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = gH
	if gH != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
aM:
	gI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gI
	gJ = 682
	if bh == gI {
		i = bz
		j = bA
		k = bB
		l = bC
		n = bD
		o = bE
		B = gJ
		h = bF
		goto c
	}
	gK = Fn8687(m, l0, bh, b+28)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < gL {
		goto aN
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gM
	if gM != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if gK == 1 {
		goto bR
	}
	if gK != 0 {
		i = bz
		j = bA
		k = bB
		l = bC
		n = bD
		o = bE
		B = gJ
		h = bF
		goto c
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	gN = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < gN {
		goto aO
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = gO
	if gO != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bH = bz
	bI = bA
	bJ = bB
	bK = bC
	bL = bD
	bM = bE
	bN = bF
	goto aK
bv:
	gq = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gr = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d9
	gs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d9
	gu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gv = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gr
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gv
	if l2 != 0 {
		dN = l0
		dO = l1
		bn = b
		aE = gq
		bo = gv
		dP = gs
		dQ = gt
		dR = gu
		bp = gr
		goto E
	}
	p = l0
	q = l1
	r = b
	s = 0
	t = 688
	u = gs
	v = gt
	w = gu
	goto a
bu:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d8 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d8
	gl = *(*int32)(unsafe.Add(a, uint32(c)+52))
	gm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d8
	gn = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gj
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gp
	if l2 != 0 {
		dN = l0
		dO = l1
		bn = b
		aE = gj
		bo = gp
		dP = gl
		dQ = gm
		dR = gn
		bp = gk
		goto E
	}
	p = l0
	q = l1
	r = b
	s = 0
	t = 686
	u = gl
	v = gm
	w = gn
	goto a
bV:
	lb = m.G4
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	m.Env.PyErr_SetObject(m, lc, eJ)
	a = m.M
	d = P
	e = Q
	f = R
	goto b
bt:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	gh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gi
	if l2 != 0 {
		dW = l0
		cL = b
		bX = gf
		bY = gg
		bZ = gh
		goto ao
	}
	p = l0
	q = l1
	r = b
	s = gi
	t = 691
	u = gf
	v = gg
	w = gh
	goto a
l:
	gd = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gd {
		d = aZ
		e = a0
		f = a1
		goto b
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ge
	if ge != 0 {
		d = aZ
		e = a0
		f = a1
		goto b
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	d = aZ
	e = a0
	f = a1
	goto b
bW:
	k9 = m.G4
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	m.Env.PyErr_SetObject(m, la, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	aZ = P
	a0 = Q
	a1 = R
	a2 = av
	goto l
bs:
	ki = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = ki
	dm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ki
	do = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ga
	if l2 == ga {
		d = dm
		e = dn
		f = do
		goto b
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gb < 1073741824 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	D = l0
	aF = l1
	g = b
	aj = c
	T = dm
	U = dn
	V = do
	goto k
br:
	k6 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b5
	dg = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b5
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	di = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b5
	dj = *(*int32)(unsafe.Add(a, uint32(c)+68))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k8
	dk = *(*int32)(unsafe.Add(a, uint32(c)+72))
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f8
	dl = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = b5
	if l2 == f8 {
		aa = dj
		bj = dk
		ab = dl
		ac = dg
		ad = dh
		ae = di
		goto g
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f9 {
		S = l2
		ax = dj
		bO = dk
		ay = dl
		az = dg
		aA = dh
		aB = di
		bi = f7
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f9 + 1
	S = l2
	ax = dj
	bO = dk
	ay = dl
	az = dg
	aA = dh
	aB = di
	bi = f7
	goto V
bq:
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d7 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d7
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = d7
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = d7
	if l2 != 0 {
		bH = f3
		bI = f6
		bJ = f5
		bK = f0
		bL = f1
		bM = f2
		bN = f4
		goto aK
	}
	i = f3
	j = f6
	k = f5
	l = f0
	n = f1
	o = f2
	B = 682
	h = f4
	goto c
bp:
	fT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	fU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d6
	fV = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fX = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = d6
	fY = *(*int32)(unsafe.Add(a, uint32(c)+64))
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = d6
	if l2 != 0 {
		bz = fW
		bA = fZ
		bB = fY
		bC = fT
		bD = fU
		bE = fV
		bF = fX
		goto aL
	}
	i = fW
	j = fZ
	k = fY
	l = fT
	n = fU
	o = fV
	B = 680
	h = fX
	goto c
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fc {
		goto aP
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = fd
	if fd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c8 = kH
bY:
	aW = *(*int32)(unsafe.Add(a, uint32(c8)))
	if aW == 0 {
		goto bZ
	}
	kI = m.G5
	if aW != kI {
		goto b0
	}
bZ:
	fe = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if fe != 0 {
		c8 = fe
		goto bY
	}
	c9 = 0
	E = c9
	F = c9
	G = c9
b1:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cd
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	kK = m.G5
	if cd == kK {
		goto aQ
	}
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kN = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[71])))
	fh = m.Env.PySequence_Contains(m, kM, kN)
	a = m.M
	if 0 <= fh {
		goto b2
	}
	i = E
	j = F
	k = G
	l = x
	n = y
	o = z
	B = 677
	h = A
	goto c
bo:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fa
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kh = 0
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = kh
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = kh
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c3
	if l2 == fa {
		aZ = c4
		a0 = c5
		a1 = c7
		a2 = c6
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < fb {
		cd = l2
		bw = c3
		x = c4
		y = c5
		z = c7
		A = c6
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = fb + 1
	cd = l2
	bw = c3
	x = c4
	y = c5
	z = c7
	A = c6
	goto ae
aR:
	ku = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cZ = ku
b3:
	aQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if aQ == 0 {
		goto b4
	}
	kv = m.G5
	if aQ != kv {
		goto b5
	}
b4:
	eB = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if eB != 0 {
		cZ = eB
		goto b3
	}
	c0 = 0
	P = c0
	Q = c0
	R = c0
b6:
	aR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aR
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE + 1
b7:
	kx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kx
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = m.Env.PyObject_VectorcallMethod(m, kz, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aS
	eF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eF {
		goto aS
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eG
	if eG != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aS:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eH
	if aS == eH {
		d = P
		e = Q
		f = R
		goto b
	}
	kA = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[73])))
	aT = m.Env.X_PyType_Lookup(m, eI, eJ)
	a = m.M
	if aT == 0 {
		goto bV
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(kB)+136))
	if eK != 0 {
		goto b8
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eL {
		av = aT
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eL + 1
	av = aT
aT:
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eN
	kC = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[74])))
	aU = m.Env.X_PyType_Lookup(m, eO, eP)
	a = m.M
	if aU == eN {
		goto bW
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+136))
	if eR != 0 {
		goto b9
	}
	eS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eS {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eS + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	eT = eQ
	aV = aU
cb:
	kE = m.G21
	if eT == kE {
		goto cc
	}
	ba = 0
	bv = aV
	eY = b + 4
	eZ = -2147483648
cd:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c2
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = Fn8476(m, bv, eY, eZ, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bb
	if ba == c2 {
		goto af
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < e0 {
		goto af
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e1
	if e1 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	e2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < e2 {
		goto aU
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = e3
	if e3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aU:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e4
	if bb == e4 {
		aZ = P
		a0 = Q
		a1 = R
		a2 = av
		goto l
	}
	e5 = Fn8687(m, l0, bb, b+28)
	a = m.M
	e6 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e6 {
		goto aV
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e7
	if e7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	if e5 == 1 {
		goto ce
	}
	if e5 != 0 {
		aZ = P
		a0 = Q
		a1 = R
		a2 = av
		goto l
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	kG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cd = kF
	bw = kG
	x = P
	y = Q
	z = R
	A = av
	goto ae
cf:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ez = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ez {
		goto aW
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = eA
	if eA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	goto aR
bn:
	if l2 != 0 {
		goto aR
	}
	b0 = 0
	b1 = 673
	goto j
bm:
	kl = m.G5
	if l2 == kl {
		goto cg
	}
	cT = 0
	ea = 666
	if l2 == cT {
		b0 = cT
		b1 = ea
		goto j
	}
	km = m.G1
	kn = m.G12
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	m.Env.PyErr_SetString(m, ko, km+57674)
	a = m.M
	b0 = cT
	b1 = ea
	goto j
cg:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aP
	eb = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eb {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eb + 1
ch:
	ec = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	cU = m.Env.PyObject_VectorcallMethod(m, kq, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cU
	ed = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ed {
		goto aX
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = ee
	if ee != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aX:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ef
	if cU == 0 {
		b0 = ef
		b1 = 672
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cU
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eg = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < eg {
		X = cW
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = eg + 1
	kr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = kr
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	ks = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kt = m.G21
	if ks == kt {
		goto cj
	}
	el = -2147483648
	bu = X
	em = b + 4
	a8 = cV
ck:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cX
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = Fn8476(m, bu, em, el, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	if a8 == cX {
		goto ag
	}
	en = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < en {
		goto ag
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eo
	if eo != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ep {
		goto aY
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eq
	if eq != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aY:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = er
	if a9 != 0 {
		goto cl
	}
	b0 = er
	b1 = 673
	goto j
cj:
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eh {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eh + 1
cm:
	ei = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ei {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ei + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	ej = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ej {
		goto aZ
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ek
	if ek != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aZ:
	el = 1
	bu = b7
	em = b
	a8 = b6
	goto ck
cl:
	es = Fn8687(m, l0, a9, b+28)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < et {
		goto a0
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eu
	if eu != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a0:
	ev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ev
	if es == 1 {
		goto co
	}
	if es == 0 {
		goto cf
	}
	ew = 0
	bt = l0
	b2 = l1
	aM = ev
	au = b
	aN = ew
	aO = ew
	b3 = 673
	goto h
co:
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b8 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ex {
		goto ah
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ey
	if ey != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	O = b
	goto d
b5:
	eC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eC {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eC + 1
cp:
	c1 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eD {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eD + 1
cq:
	kw = m.Env.PyException_GetTraceback(m, aQ)
	a = m.M
	P = aQ
	Q = c1
	R = kw
	goto b6
b8:
	eM = m.T0[eK].(func(*base.Module, int32, int32, int32) int32)(m, aT, aS, eI)
	a = m.M
	if eM == 0 {
		d = P
		e = Q
		f = R
		goto b
	}
	av = eM
	goto aT
b9:
	b9 = m.T0[eR].(func(*base.Module, int32, int32, int32) int32)(m, aU, aS, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	if b9 == 0 {
		aZ = P
		a0 = Q
		a1 = R
		a2 = av
		goto l
	}
	kD = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	eT = kD
	aV = b9
	goto cb
cc:
	ca = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < eU {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = eU + 1
cr:
	eV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < eV {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = eV + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	eW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eW {
		goto a1
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eX
	if eX != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a1:
	ba = ca
	bv = cb
	eY = b
	eZ = 1
	goto cd
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aS
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cc == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	e8 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < e8 {
		goto ai
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = e9
	if e9 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	O = b
	goto d
b0:
	ff = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ff {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ff + 1
ct:
	da = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fg {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fg + 1
cu:
	kJ = m.Env.PyException_GetTraceback(m, aW)
	a = m.M
	E = da
	F = aW
	G = kJ
	goto b1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fx = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fx {
		Y = dd
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fx + 1
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = k0
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	aX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aX
	ce = 680
	if aX == 0 {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = ce
		h = A
		goto c
	}
	fy = 0
	fz = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[65])))
	k2 = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[77])))
	k3 = m.Env.PyDict_SetItem(m, aX, k1, k2)
	a = m.M
	if k3 < fy {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = ce
		h = A
		goto c
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	k5 = m.G21
	if k4 == k5 {
		goto cw
	}
	aw = fy
	cf = b + 4
	aY = Y
	cg = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	fE = 0
	bf = Fn8476(m, aY, cf, cg, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bf
	if aw == fE {
		goto ak
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fF {
		goto ak
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fG
	if fG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fH {
		goto a2
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fI
	if fI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fJ {
		goto a3
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fK
	if fK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a3:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fL
	if bf == fL {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = ce
		h = A
		goto c
	}
	fM = Fn8687(m, l0, bf, b+28)
	a = m.M
	fN = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fN {
		goto a4
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fO
	if fO != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if fM == 1 {
		goto cx
	}
	if fM != 0 {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = ce
		h = A
		goto c
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fP = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < fP {
		goto a5
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = fQ
	if fQ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	bz = E
	bA = F
	bB = G
	bC = x
	bD = y
	bE = z
	bF = A
	goto aL
b2:
	if fh != 0 {
		goto cy
	}
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = bx
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kP
	kQ = m.G6
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	bc = Fn8476(m, kR, b+4, -2147483647, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bc
	Fn8439(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bx
	fi = 678
	if bc == bx {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = fi
		h = A
		goto c
	}
	fj = 0
	Fn8513(m, bc, fj, fj)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fk {
		goto a6
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fl
	if fl != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = E
	j = F
	k = G
	l = x
	n = y
	o = z
	B = fi
	h = A
	goto c
cy:
	db = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(db)+4))
	kS = m.G11
	kT = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[71])))
	if fm == kS {
		goto cz
	}
	kU = m.G33
	if fm != kU {
		goto cA
	}
cz:
	kV = Fn8720(m, db, fn)
	a = m.M
	H = kV
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	fo = 679
	if H == 0 {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = fo
		h = A
		goto c
	}
	fp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fp {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = fp + 1
cC:
	kX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = kX
	kY = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	by = m.Env.PyObject_VectorcallMethod(m, kZ, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = by
	fq = *(*int32)(unsafe.Add(a, uint32(H)))
	if fq < 1073741824 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
al:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fu
	if by == fu {
		i = E
		j = F
		k = G
		l = x
		n = y
		o = z
		B = fo
		h = A
		goto c
	}
	fv = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fv {
		goto a7
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fw
	if fw != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	goto aQ
cA:
	kW = m.Env.PyObject_GetItem(m, db, fn)
	a = m.M
	H = kW
	goto cB
cD:
	dc = fq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dc
	if dc == 0 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fs = dc
cF:
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ft
	if ft != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto al
cE:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fr {
		goto al
	}
	fs = fr
	goto cF
cw:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fA {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = fA + 1
cG:
	fB = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fB {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = fB + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = be
	de = 2
	fC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fC {
		aw = bd
		cf = b
		aY = be
		cg = de
		goto aj
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fD
	if fD != 0 {
		aw = bd
		cf = b
		aY = be
		cg = de
		goto aj
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	aw = bd
	cf = b
	aY = be
	cg = de
	goto aj
cx:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ch == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fR = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fR {
		goto am
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fS
	if fS != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	O = b
	goto d
bX:
	gc = gb + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gc
	dv = l2
	dw = gc
	cw = dm
	cx = dn
	cy = do
	goto az
bT:
	ci = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gy {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gy + 1
cI:
	gz = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < gz {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = gz + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cj
	gA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gA {
		goto a8
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gB
	if gB != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a8:
	bG = cj
	bg = ci
	gC = b
	gD = 1
	goto bU
bP:
	ll = m.G1
	lm = m.Env.Py_EnterRecursiveCall(m, ll+11065)
	a = m.M
	if lm != 0 {
		goto a9
	}
	g7 = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, h, cp, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g7 != 0 {
		a3 = g7
		goto aG
	}
	ln = m.Env.PyErr_Occurred(m)
	a = m.M
	if ln != 0 {
		goto a9
	}
	lo = m.G1
	lp = m.G19
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	m.Env.PyErr_SetString(m, lq, lo+43629)
	a = m.M
a9:
	a3 = 0
	goto aG
bQ:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ls
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = hh
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = n
	lt = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = lt
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hh
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = i
	lu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = lu
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	O = b
	goto d
bN:
	lz = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	dt = lz
	goto bO
bK:
	lH = m.G1
	lI = m.Env.Py_EnterRecursiveCall(m, lH+11065)
	a = m.M
	if lI != 0 {
		goto ba
	}
	hO = m.T0[hN].(func(*base.Module, int32, int32, int32) int32)(m, C, hM, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hO != 0 {
		a4 = hO
		goto aA
	}
	lJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lJ != 0 {
		goto ba
	}
	lK = m.G1
	lL = m.G19
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	m.Env.PyErr_SetString(m, lM, lK+43629)
	a = m.M
ba:
	a4 = 0
	goto aA
bL:
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = J
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cv == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hV = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < hV {
		goto an
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = hW
	if hW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	O = b
	goto d
bB:
	lR = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+84))
	if -1 < lS {
		goto o
	}
	if -1 < ia {
		goto o
	}
	lT = *(*int32)(unsafe.Add(a, uint32(a5)+84))
	if lT&1073741824 == 0 {
		goto o
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+87)))
	if lU&64 == 0 {
		goto o
	}
	dx = *(*int32)(unsafe.Add(a, uint32(a5)+172))
	if dx == 0 {
		goto cK
	}
	ib = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	if ib < 1 {
		p = l0
		q = l1
		r = b
		s = aC
		t = cD
		u = d
		v = e
		w = f
		goto a
	}
	ic = ib
	dy = dx + 16
cL:
	lV = *(*int32)(unsafe.Add(a, uint32(dy)))
	if lV == aD {
		goto M
	}
	id = ic + -1
	if id == 0 {
		p = l0
		q = l1
		r = b
		s = aC
		t = cD
		u = d
		v = e
		w = f
		goto a
	}
	ic = id
	dy = dy + 4
	goto cL
o:
	lX = m.Env.PyErr_GivenExceptionMatches(m, a5, aD)
	a = m.M
	dA = lX
	goto av
cK:
	dz = a5
cM:
	if dz == 0 {
		goto cN
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dz)+128))
	if ie != aD {
		dz = ie
		goto cM
	}
	goto M
cN:
	lW = m.G18
	dA = base.B2i32(aD == lW)
	goto av
bC:
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto cO
	}
	l3 = m.G16
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, ih, l4)
	a = m.M
	if l5 == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	ii = Fn8485(m, dB)
	a = m.M
	if ii == 0 {
		goto at
	}
	af = ii
	goto aw
bD:
	l9 = m.Env.PyObject_GetAttr(m, af, ij)
	a = m.M
	ag = l9
	goto bE
bF:
	dC = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	io = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < io {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = io + 1
cP:
	ip = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < ip {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = ip + 1
cQ:
	iq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iq {
		goto bb
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ir
	if ir != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bb:
	bQ = dC
	bk = dD
	is = b
	it = 1
	goto bG
m:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	mE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dN = l0
	dO = l1
	bn = b
	aE = mE
	bo = mG
	dP = d
	dQ = e
	dR = f
	bp = mF
	goto E
bc:
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
	goto m
bH:
	if cF <= 1073741823 {
		goto cR
	}
	N = bR
cS:
	bU = 688
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai != 0 {
		goto cT
	}
	dX = l0
	dY = l1
	dZ = b
	d0 = N
	d1 = 0
	d2 = bU
	d3 = d
	d4 = e
	d5 = f
	goto x
bJ:
	iB = 0
	iC = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[65])))
	mg = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[80])))
	mh = m.Env.PyDict_SetItem(m, ah, mf, mg)
	a = m.M
	if mh < iB {
		al = l0
		W = l1
		am = L
		an = b
		ao = ah
		ap = iB
		aq = bS
		bs = d
		ar = e
		as = f
		goto f
	}
	iD = 0
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[81])))
	mk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ml = m.Env.PyDict_SetItem(m, ah, mj, mk)
	a = m.M
	if ml < iD {
		al = l0
		W = l1
		am = L
		an = b
		ao = ah
		ap = iD
		aq = bS
		bs = d
		ar = e
		as = f
		goto f
	}
	mm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mn = m.G21
	if mm == mn {
		goto cU
	}
	bT = L
	iI = b + 4
	iJ = -2147483647
	dH = 0
cV:
	*(*int32)(unsafe.Add(a, uint32(b))) = dH
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	bl = Fn8476(m, bT, iI, iJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bl
	Fn8439(m, dH)
	a = m.M
	iK = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iK {
		goto bd
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iL
	if iL != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bd:
	iM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iM {
		goto be
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iN
	if iN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
be:
	if bl == 0 {
		dS = bS
		goto D
	}
	iO = Fn8687(m, l0, bl, b+28)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iP {
		goto bf
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iQ
	if iQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bf:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iR
	if iO == 1 {
		goto cW
	}
	if iO != 0 {
		p = l0
		q = l1
		r = b
		s = iR
		t = bS
		u = d
		v = e
		w = f
		goto a
	}
	dI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	iS = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < iS {
		goto m
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = iT
	if iT != 0 {
		goto m
	}
	jd = dI
	goto bc
cU:
	dF = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(L)+12))
	iE = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < iE {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = iE + 1
cX:
	iF = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < iF {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = iF + 1
cY:
	iG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iG {
		goto bg
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iH
	if iH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bg:
	bT = dF
	iI = b
	iJ = 2
	dH = dG
	goto cV
cW:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mo
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	mp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mq
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	O = b
	goto d
cR:
	*(*int32)(unsafe.Add(a, uint32(bR))) = cF + 1
	mr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	N = mr
	goto cS
cT:
	iU = 0
	iV = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[65])))
	mt = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[82])))
	mu = m.Env.PyDict_SetItem(m, ai, ms, mt)
	a = m.M
	if mu < iU {
		al = l0
		W = l1
		am = iU
		an = b
		ao = N
		ap = ai
		aq = bU
		bs = d
		ar = e
		as = f
		goto f
	}
	iW = 0
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[81])))
	mx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	my = m.Env.PyDict_SetItem(m, ai, mw, mx)
	a = m.M
	if my < iW {
		al = l0
		W = l1
		am = iW
		an = b
		ao = N
		ap = ai
		aq = bU
		bs = d
		ar = e
		as = f
		goto f
	}
	mz = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mA = m.G21
	if mz == mA {
		goto cZ
	}
	i1 = b + 4
	bV = N
	i2 = -2147483647
	dL = 0
c0:
	*(*int32)(unsafe.Add(a, uint32(b))) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	bm = Fn8476(m, bV, i1, i2, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
	Fn8439(m, dL)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i3 {
		goto bh
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = i4
	if i4 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bh:
	i5 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < i5 {
		goto bi
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = i6
	if i6 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bi:
	if bm == 0 {
		dS = bU
		goto D
	}
	i7 = Fn8687(m, l0, bm, b+28)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < i8 {
		goto bj
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = i9
	if i9 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bj:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ja
	if i7 == 1 {
		goto c1
	}
	if i7 != 0 {
		p = l0
		q = l1
		r = b
		s = ja
		t = bU
		u = d
		v = e
		w = f
		goto a
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+28))
	jb = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jb {
		goto m
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jc
	if jc == 0 {
		jd = dM
		goto bc
	}
	goto m
cZ:
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(N)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < iX {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = iX + 1
c2:
	iY = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < iY {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = iY + 1
c3:
	iZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iZ {
		goto bk
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i0
	if i0 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bk:
	i1 = b
	bV = dJ
	i2 = 2
	dL = dK
	goto c0
c1:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mB
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e
	mC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = mC
	mD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = mD
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 9
	O = b
	goto d
bz:
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jp {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jp + 1
c4:
	jq = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jq {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = jq + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cK
	jr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < jr {
		goto bl
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = js
	if js != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bl:
	bW = cK
	bq = cJ
	jt = 2
	ju = g
	goto bA
}
func Fn9801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, jI, b, cg, bp, dJ, ch, dK, ci, dL, cj, dM, ck, dN, cl, dO int32
	var jJ, jK, cm, dP, cn, dQ, co, dR, cp, dS, cq, dT, bq, jL, jM, jN int32
	var jO, jP, dU, cr, dV, cs, jQ, dW, dX, ct, ag, ah, jR, jS, jT, jU int32
	var dY, jV, jW, jX, jY, R, dZ, d0, d1, jZ, cu, j0, aR, d2, d3, j1 int32
	var j2, j3, d4, cv, S, j4, d5, j5, d6, j6, j7, o, d7, d8, d9, ea int32
	var j8, j9, d, eb, cw, ec, ed, ee, ef, eg, eh, ei, ka, cx, kb, aS int32
	var ej, ek, kc, kd, ke, el, x, kf, kg, cy, cz, em, en, eo, ep, aT int32
	var eq, ai, er, es, kh, et, eu, ev, ew, T, ki, ex, kj, cA, kk, aU int32
	var ey, ez, kl, km, kn, eA, y, ko, eB, kp, eC, kq, kr, U, eD, cB int32
	var eE, eF, eG, eH, br, cC, ks, kt, ku, eI, eJ, kv, kw, bs, eK, eL int32
	var cD, eM, eN, e, eO, eP, kx, cE, ky, aV, eQ, eR, kz, kA, kB, eS int32
	var aj, aW, kC, ak, eT, eU, bt, c, kD, cF, cG, eV, eW, cH, cI, cJ int32
	var g, cK, z, cL, aX, cM, al, cN, eX, eY, eZ, e0, e1, h, e2, e3 int32
	var e4, e5, kE, cO, kF, aY, e6, e7, kG, kH, kI, e8, A, kJ, e9, kK int32
	var fa, kL, kM, i, bu, fb, fc, fd, fe, am, an, ff, fg, fh, kN, kO int32
	var f, fi, fj, fk, fl, fm, fn, cP, fo, fp, fq, fr, kP, cQ, kQ, aZ int32
	var fs, ft, kR, kS, kT, fu, cR, kU, kV, kW, kX, kY, V, kZ, fv, k0 int32
	var fw, k1, k2, r, fx, fy, fz, k3, k4, ao, a0, fA, fB, cS, cT, fC int32
	var fD, N, bv, W, bw, k5, k6, a1, fE, fF, fG, fH, cU, fI, fJ, X int32
	var k7, cV, Y, k8, fK, cW, fL, cX, fM, k9, Z, k, l, fN, fO, la int32
	var cY, lb, a2, fP, fQ, lc, ld, le, fR, B, lf, fS, lg, fT, lh, li int32
	var s, fU, fV, lj, lk, bx, by, fW, fX, fY, fZ, ap, f0, a3, f1, ll int32
	var lm, aa, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, a4, bz, a5 int32
	var bA, gd, ge, t, gf, bB, gg, gh, gi, gj, gk, bC, gl, gm, ab, bD int32
	var ln, ac, O, lo, gn, lp, lq, lr, ls, lt, cZ, gp, c0, gq, lu, gr int32
	var c1, gs, lv, lw, c2, lx, c3, gt, ly, ad, P, lz, gu, lA, lB, lC int32
	var lD, lE, c4, gv, c5, gw, lF, gx, c6, gy, lG, lH, c7, bE, lI, c8 int32
	var lJ, a6, gz, gA, lK, lL, lM, gB, C, lN, gC, lO, gD, lP, lQ, n int32
	var gE, gF, lR, a7, lS, lT, c9, lU, lV, lW, D, lX, lY, lZ, l4, l5 int32
	var da, gG, gH, gI, l6, a8, gJ, gK, gL, l7, db, l8, a9, gM, gN, l9 int32
	var ma, mb, gO, E, mc, gP, md, gQ, me, mf, p, gR, gS, gT, mg, mh int32
	var u, gU, dc, gV, gW, gX, mi, mj, mk, ml, gY, gZ, g0, g1, g2, g3 int32
	var mm, dd, mn, ba, g4, g5, mo, mp, mq, g6, j, g7, mr, ms, g8, de int32
	var mt, g9, ha, mu, mv, mw, mx, my, mz, mA, mB, hb, hc, hd, he, hf int32
	var hg, mC, q, hh, hi, hj, hk, hl, hm, mD, mE, mF, mG, bF, df, hn int32
	var ho, dg, hp, hq, hr, hs, bG, ht, hu, hv, hw, hx, hy, hz, hA, hB int32
	var hC, hD, dh, hE, hF, di, hG, hH, hI, hJ, bH, hK, hL, hM, hN, hO int32
	var ae, hP, hQ, bI, hR, hS, hT, hU, hV, hW, dj, dk, dl, hX, dm, dn int32
	var do, dp, aq, ar, as, at, au, hY, bJ, hZ, h0, h1, h2, bb, h3, h4 int32
	var dq, h5, h6, h7, h8, h9, ia, ib, ic, av, dr, ds, dt, id, mH, mI int32
	var mJ, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, ie, ig, bK, mK, mL int32
	var Q, mM, ih, mN, ii, mO, mP, af, ij, ik, bL, mQ, mR, mS, mT, bc int32
	var il, im, in, bd, io, ip, aw, bM, iq, ir, is, it, iu, iv, iw, ix int32
	var iy, iz, iA, iB, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, dE, dF int32
	var b0, iC, iD, iE, iF, iG, iH, b1, iI, iJ, dG, iK, iL, iM, iN, iO int32
	var be, v, dH, iP, iQ, F, G, aK, H, I, aL, J, aM, aN, aO, aP int32
	var K, L, aQ, b2, iR, iS, iT, iU, b3, iV, iW, iX, iY, iZ, i0, b4 int32
	var i1, i2, i3, i4, i5, i6, i7, bf, bg, w, bh, bi, bj, bk, bl, i8 int32
	var i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, b5, jk, jl, b6, jm int32
	var jn, b7, jo, jp, b8, jq, jr, b9, js, jt, bm, ca, mU, mV, mW, cb int32
	var ju, jv, cc, jw, jx, cd, jy, jz, ce, jA, jB, cf, jC, jD, jE, bn int32
	var bo int32
	var jF, mX, mY, mZ, m0, m1, jG, jH int64
	var m2 float64
	_, _, _ = jN, kY, mW
	dI = 0
	jF = 0
	jI = m.G0
	b = jI - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dI
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jF
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jF
	cg = m.G1
	mX = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mX
	mY = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = mY
	mZ = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = mZ
	if l3 == dI {
		goto at
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto j
	}
	if bp == 0 {
		goto at
	}
	dJ = l1 + l2<<2
	switch l2 {
	case 0:
		goto bC
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto bD
	default:
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	bq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq + 32539
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bq + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bq + 21920
	jL = m.G12
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_Format(m, jM, bq+104287, b+16)
	a = m.M
k:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cc == 0 {
		goto s
	}
	jw = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jw {
		goto s
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jx
	if jx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
s:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cd == 0 {
		goto t
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jy {
		goto t
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jz
	if jz != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
t:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ce == 0 {
		goto u
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jA {
		goto u
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jB
	if jB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cf == 0 {
		goto v
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jC {
		goto v
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jD
	if jD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
v:
	jE = m.G1
	Fn9652(m, jE+32530, 243, jE+2501)
	a = m.M
	bn = 0
	bo = b
l:
	m.G0 = bo + 144
	return bn
j:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cb == 0 {
		goto k
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ju {
		goto k
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jv
	if jv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca + 32539
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca + 21920
	mU = m.G12
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	mW = m.Env.PyErr_Format(m, mV, ca+104287, b+48)
	a = m.M
	goto j
bF:
	bm = ah + 2
	goto e
bG:
	bm = ah + 3
	goto e
m:
	jV = *(*int32)(unsafe.Add(a, uint32(b)+128))
	jW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jX = *(*int32)(unsafe.Add(a, uint32(b)+120))
	jY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < d0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d0 + 1
bH:
	d1 = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[86])))
	cu = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[87])))
	j0 = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, jZ, cu, j0)
	a = m.M
	if aR == 0 {
		goto bI
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < d2 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = d2 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aR
	S = aR
bK:
	j4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[88])))
	j5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if d6 == 0 {
		goto bL
	}
	j6 = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, S, d5)
	a = m.M
	o = j6
bM:
	d7 = 246
	if o == 0 {
		dH = d7
		goto w
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < d8 {
		goto ay
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = d9
	if d9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ea {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ea + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	d = m.Env.PyObject_VectorcallMethod(m, j9, b+80, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	eb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eb {
		goto x
	}
	cw = eb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cw
	if cw != 0 {
		ed = cw
		goto bO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ec {
		goto x
	}
	ed = ec
bO:
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ee
	if ee != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if d == 0 {
		dH = d7
		goto w
	}
	ef = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ef {
		goto az
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eg
	if eg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
az:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eh
	ei = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[86])))
	cx = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[90])))
	kb = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, ka, cx, kb)
	a = m.M
	if aS == eh {
		goto bP
	}
	ej = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ej {
		x = aS
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = ej + 1
	x = aS
aA:
	kf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kg = m.G21
	if kf == kg {
		goto bQ
	}
	aT = x
	eq = b + 84
	ai = 0
	er = -2147483648
bR:
	es = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	kh = Fn9646(m, aT, eq, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kh
	if ai == es {
		goto y
	}
	et = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < et {
		goto y
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eu
	if eu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
y:
	ev = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < ev {
		goto aB
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ew
	if ew != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aB:
	T = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if T == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ki = m.G35
	if jV == ki {
		goto bS
	}
	e = T
bT:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eO
	eP = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[86])))
	cE = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[91])))
	ky = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, kx, cE, ky)
	a = m.M
	if aV == eO {
		goto bU
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eQ {
		aj = aV
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eQ + 1
	aj = aV
aC:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	kC = m.G50
	ak = Fn9646(m, kC, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	eT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eT {
		goto aD
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eU
	if eU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aD:
	bt = 251
	if ak == 0 {
		dE = aW
		dF = bt
		goto A
	}
	c = m.Env.PyObject_GetIter(m, ak)
	a = m.M
	if c == 0 {
		dE = aW
		dF = bt
		goto A
	}
	kD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(kD)+112))
	if cF != 0 {
		goto bV
	}
	cG = 0
	iC = cG
	iD = cG
	iE = aW
	iF = bt
	iG = cG
	iH = c
bW:
	b1 = 0
	G = iC
	aK = b1
	H = iD
	I = b
	aL = b1
	J = iE
	aM = d
	aN = e
	aO = iF
	aP = b1
	K = iG
	L = iH
	aQ = b1
f:
	b2 = *(*int32)(unsafe.Add(a, uint32(I)+140))
	if b2 == 0 {
		goto B
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iR {
		goto B
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iS
	if iS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
B:
	if L == 0 {
		goto C
	}
	iT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iT {
		goto C
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iU
	if iU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
C:
	b3 = *(*int32)(unsafe.Add(a, uint32(I)+136))
	if b3 == 0 {
		goto D
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iV {
		goto D
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iW
	if iW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
D:
	if G == 0 {
		goto E
	}
	iX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iX {
		goto E
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iY
	if iY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
E:
	if H == 0 {
		goto F
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < iZ {
		goto F
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = i0
	if i0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+132))
	if b4 == 0 {
		goto G
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < i1 {
		goto G
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = i2
	if i2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
G:
	if K == 0 {
		goto H
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < i3 {
		goto H
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = i4
	if i4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
H:
	if J == 0 {
		goto I
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < i5 {
		goto I
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = i6
	if i6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	i7 = m.G1
	Fn9652(m, i7+32530, aO, i7+2501)
	a = m.M
	bf = 0
	bg = aK
	w = I
	bh = aL
	bi = aM
	bj = aN
	bk = aP
	bl = aQ
bX:
	if bj == 0 {
		goto J
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < i8 {
		goto J
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = i9
	if i9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
J:
	if bk == 0 {
		goto K
	}
	ja = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ja {
		goto K
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jb
	if jb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
K:
	if bh == 0 {
		goto L
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jc {
		goto L
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jd
	if jd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
L:
	if bg == 0 {
		goto M
	}
	je = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < je {
		goto M
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jf
	if jf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
M:
	if bl == 0 {
		goto N
	}
	jg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jg {
		goto N
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jh
	if jh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
N:
	if bi == 0 {
		goto O
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ji {
		goto O
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jj
	if jj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
O:
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+112))
	if b5 == 0 {
		goto P
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jk {
		goto P
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jl
	if jl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
P:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+116))
	if b6 == 0 {
		goto Q
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jm {
		goto Q
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jn
	if jn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
Q:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+120))
	if b7 == 0 {
		goto R
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jo {
		goto R
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jp
	if jp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
R:
	b8 = *(*int32)(unsafe.Add(a, uint32(w)+124))
	if b8 == 0 {
		goto S
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jq {
		goto S
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jr
	if jr != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(w)+128))
	if b9 == 0 {
		bn = bf
		bo = w
		goto l
	}
	js = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < js {
		bn = bf
		bo = w
		goto l
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jt
	if jt != 0 {
		bn = bf
		bo = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	bn = bf
	bo = w
	goto l
aE:
	dU = (1 - l2) & 3
	if dU == 0 {
		ct = l2
		goto bY
	}
	cr = b + 112 + l2<<2
	dV = dU
	cs = l2
bZ:
	jQ = *(*int32)(unsafe.Add(a, uint32(cr)))
	if jQ == 0 {
		bm = cs
		goto e
	}
	dW = cs + 1
	dX = dV + -1
	if dX != 0 {
		cr = cr + 4
		dV = dX
		cs = dW
		goto bZ
	}
	ct = dW
bY:
	if uint32(l2+-2) < 3 {
		goto m
	}
	ag = b + 112 + ct<<2
	ah = ct
b0:
	jR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if jR == 0 {
		bm = ah
		goto e
	}
	jS = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if jS != 0 {
		goto b1
	}
	bm = ah + 1
	goto e
bC:
	jO = m.G1
	jP = Fn9778(m, l3, dJ, b+80, b+112, l2, bp, jO+32539)
	a = m.M
	if jP < 0 {
		goto j
	}
	goto aE
at:
	if l2 != 5 {
		goto bE
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l1)))
	dP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < dP {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = dP + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < dQ {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = dQ + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < dR {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = dR + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dS {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dS + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dT {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dT + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	goto m
au:
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	dO = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < dO {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = dO + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	jJ = m.G1
	jK = Fn9778(m, l3, dJ, b+80, b+112, l2, bp, jJ+32539)
	a = m.M
	if jK < 0 {
		goto j
	}
	if 4 < uint32(l2) {
		goto m
	}
	goto aE
av:
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dN {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dN + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	goto au
aw:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < dM {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = dM + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cj
	goto av
ax:
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < dL {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = dL + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ci
	goto aw
bD:
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dK {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dK + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ch
	goto ax
b1:
	jT = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	if jT == 0 {
		goto bF
	}
	jU = *(*int32)(unsafe.Add(a, uint32(ag+12)))
	if jU == 0 {
		goto bG
	}
	dY = ah + 4
	if dY != 5 {
		ag = ag + 16
		ah = dY
		goto b0
	}
	goto m
aF:
	F = 0
	G = F
	aK = F
	H = F
	I = b
	aL = F
	J = iP
	aM = R
	aN = F
	aO = iQ
	aP = F
	K = F
	L = F
	aQ = F
	goto f
w:
	iP = 0
	iQ = dH
	goto aF
bI:
	d3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d3 == 0 {
		goto aG
	}
	j1 = m.G16
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	j3 = m.Env.PyErr_GivenExceptionMatches(m, d3, j2)
	a = m.M
	if j3 != 0 {
		goto cc
	}
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d4
	iP = d4
	iQ = 246
	goto aF
aG:
	cv = Fn9665(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cv
	if cv != 0 {
		S = cv
		goto bK
	}
	dH = 246
	goto w
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aG
bL:
	j7 = m.Env.PyObject_GetAttr(m, S, d5)
	a = m.M
	o = j7
	goto bM
z:
	v = 0
	G = v
	aK = v
	H = v
	I = b
	aL = v
	J = v
	aM = d
	aN = v
	aO = 247
	aP = v
	K = v
	L = v
	aQ = v
	goto f
bP:
	ek = m.Env.PyErr_Occurred(m)
	a = m.M
	if ek == 0 {
		goto cd
	}
	kc = m.G16
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_GivenExceptionMatches(m, ek, kd)
	a = m.M
	if ke == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	el = Fn9665(m, cx)
	a = m.M
	if el == 0 {
		goto z
	}
	x = el
	goto aA
bQ:
	cy = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(x)+12))
	em = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < em {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = em + 1
ce:
	en = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < en {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = en + 1
cf:
	eo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < eo {
		goto aH
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ep
	if ep != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aH:
	aT = cy
	eq = b + 80
	ai = cz
	er = 1
	goto bR
aI:
	be = 0
	G = iK
	aK = be
	H = iL
	I = b
	aL = be
	J = iM
	aM = d
	aN = T
	aO = iN
	aP = be
	K = iO
	L = be
	aQ = be
	goto f
aJ:
	dG = 0
	iK = dG
	iL = dG
	iM = iI
	iN = iJ
	iO = dG
	goto aI
aK:
	iI = 0
	iJ = 249
	goto aJ
bS:
	ex = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[86])))
	cA = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[87])))
	kk = *(*int32)(unsafe.Add(a, uint32(cA)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, kj, cA, kk)
	a = m.M
	if aU == 0 {
		goto cg
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ey {
		y = aU
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ey + 1
	y = aU
aL:
	ko = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[92])))
	kp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if eC == 0 {
		goto ch
	}
	kq = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, y, eB)
	a = m.M
	U = kq
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	eD = 249
	if U != 0 {
		goto cj
	}
	cB = 0
	iK = y
	iL = cB
	iM = cB
	iN = eD
	iO = cB
	goto aI
cg:
	ez = m.Env.PyErr_Occurred(m)
	a = m.M
	if ez == 0 {
		goto ck
	}
	kl = m.G16
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	kn = m.Env.PyErr_GivenExceptionMatches(m, ez, km)
	a = m.M
	if kn == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	eA = Fn9665(m, cA)
	a = m.M
	if eA == 0 {
		goto aK
	}
	y = eA
	goto aL
ch:
	kr = m.Env.PyObject_GetAttr(m, y, eB)
	a = m.M
	U = kr
	goto ci
cj:
	eE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < eE {
		goto aM
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = eF
	if eF != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	eG = b + 84
	eH = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[93])))
	cC = *(*int32)(unsafe.Add(a, uint32(br)+4))
	ks = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[94])))
	if cC != ks {
		goto cl
	}
	eI = 24
cm:
	eJ = *(*int32)(unsafe.Add(a, uint32(br+eI)))
	if eJ == 0 {
		goto aN
	}
	kv = m.T0[eJ].(func(*base.Module, int32, int32, int32, int32) int32)(m, br, eG, -2147483646, 0)
	a = m.M
	bs = kv
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bs
	eK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eK {
		goto aO
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eL
	if eL != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cD
	if bs == cD {
		iI = cD
		iJ = eD
		goto aJ
	}
	eM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eM {
		goto aP
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eN
	if eN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	e = bs
	goto bT
aN:
	kw = m.Env.PyObject_VectorcallDict(m, br, eG, int32(-2147483646), int32(0))
	a = m.M
	bs = kw
	goto cn
cl:
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+85)))
	if kt&8 == 0 {
		goto aN
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cC)+28))
	eI = ku
	goto cm
A:
	b0 = 0
	iC = b0
	iD = b0
	iE = dE
	iF = dF
	iG = b0
	iH = b0
	goto bW
aQ:
	dE = 0
	dF = 251
	goto A
bU:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto co
	}
	kz = m.G16
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_GivenExceptionMatches(m, eR, kA)
	a = m.M
	if kB == 0 {
		goto aQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
co:
	eS = Fn9665(m, cE)
	a = m.M
	if eS == 0 {
		goto aQ
	}
	aj = eS
	goto aC
bV:
	eV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eV {
		goto aR
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eW
	if eW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	cH = m.T0[cF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cH
	if cH != 0 {
		goto cp
	}
	cI = 0
	dr = cI
	ds = cI
	dt = cI
cq:
	id = m.Env.PyErr_Occurred(m)
	a = m.M
	if id == 0 {
		goto aS
	}
	mH = m.G23
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	mJ = Fn9686(m, id, mI)
	a = m.M
	if mJ != 0 {
		goto cr
	}
	du = b
	dv = 0
	dw = d
	dx = e
	dy = dr
	dz = bt
	dA = ds
	dB = c
	dC = dt
aT:
	dD = 0
	iq = dD
	ir = dD
	is = du
	it = dv
	iu = dw
	iv = dx
	iw = dy
	ix = dz
	iy = dA
	iz = dD
	iA = dB
	iB = dC
cs:
	ax = iq
	ay = ir
	az = is
	aA = it
	aB = iu
	aC = iv
	aD = iw
	aE = ix
	aF = iy
	aG = iz
	aH = iA
	aI = iB
	aJ = 0
g:
	bN = ax
	bO = aD
	bP = ay
	bQ = az
	bR = aA
	bS = aB
	bT = aC
	bU = aE
	bV = aF
	bW = aG
	bX = aH
	bY = aI
	bZ = aJ
T:
	G = bN
	aK = bO
	H = bP
	I = bQ
	aL = bY
	J = bR
	aM = bS
	aN = bT
	aO = bU
	aP = bV
	K = bW
	L = bX
	aQ = bZ
	goto f
aS:
	ie = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ie {
		goto aU
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ig
	if ig != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aU:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bK
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[95])))
	Q = Fn9644(m, mL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Q
	if Q == bK {
		aw = bK
		goto h
	}
	mM = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[96])))
	mN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(mN)+72))
	if ii == 0 {
		goto ct
	}
	mO = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, Q, ih)
	a = m.M
	af = mO
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = af
	if af == 0 {
		aw = bK
		goto h
	}
	ij = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ij {
		goto aV
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ik
	if ik != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aV:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bL
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	mS = m.G78
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	bc = Fn9646(m, mT, b+84, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	il = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < il {
		goto aW
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = im
	if im != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aW:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = in
	if bc == in {
		aw = bL
		goto h
	}
	bd = 0
	Fn9696(m, bc, bd, bd)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < io {
		aw = bd
		goto h
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ip
	if ip != 0 {
		aw = bd
		goto h
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	aw = bd
h:
	bM = 0
	iq = bM
	ir = bM
	is = b
	it = aw
	iu = d
	iv = e
	iw = dr
	ix = 267
	iy = ds
	iz = bM
	iA = bM
	iB = dt
	goto cs
cr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aS
cp:
	cJ = 0
	cK = cH
	cL = cJ
	cM = cJ
	cN = cJ
	g = cK
	z = cL
	aX = cM
	al = cN
cv:
	if aX == 0 {
		goto U
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eX {
		goto U
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eY
	if eY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
U:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+112))
	if e1 == eZ {
		goto cw
	}
	h = m.T0[e1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if h != 0 {
		goto cx
	}
	Fn9798(m)
	a = m.M
cy:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = av
	G = av
	aK = z
	H = av
	I = b
	aL = al
	J = av
	aM = d
	aN = e
	aO = 252
	aP = g
	K = av
	L = c
	aQ = av
	goto f
aX:
	ic = 0
	bN = ic
	bO = z
	bP = h8
	bQ = b
	bR = h9
	bS = d
	bT = e
	bU = ia
	bV = g
	bW = ib
	bX = c
	bY = h
	bZ = ic
	goto T
aY:
	h7 = 0
	h8 = h7
	h9 = h5
	ia = h6
	ib = h7
	goto aX
aZ:
	h5 = 0
	h6 = 253
	goto aY
V:
	du = b
	dv = dq
	dw = d
	dx = e
	dy = f
	dz = 254
	dA = g
	dB = c
	dC = h
	goto aT
W:
	hY = *(*int32)(unsafe.Add(a, uint32(X)+92))
	bJ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = Z
	if bJ == 0 {
		goto X
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hZ {
		goto X
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = h0
	if h0 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
X:
	if k == 0 {
		goto Y
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h1 {
		goto Y
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = h2
	if h2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	bb = 0
	if l == bb {
		ax = aq
		ay = ar
		az = b
		aA = as
		aB = d
		aC = e
		aD = f
		aE = at
		aF = g
		aG = au
		aH = c
		aI = h
		aJ = bb
		goto g
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h3 {
		ax = aq
		ay = ar
		az = b
		aA = as
		aB = d
		aC = e
		aD = f
		aE = at
		aF = g
		aG = au
		aH = c
		aI = h
		aJ = bb
		goto g
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h4
	if h4 != 0 {
		ax = aq
		ay = ar
		az = b
		aA = as
		aB = d
		aC = e
		aD = f
		aE = at
		aF = g
		aG = au
		aH = c
		aI = h
		aJ = bb
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ax = aq
	ay = ar
	az = b
	aA = as
	aB = d
	aC = e
	aD = f
	aE = at
	aF = g
	aG = au
	aH = c
	aI = h
	aJ = bb
	goto g
Z:
	aq = 0
	ar = dm
	as = dn
	at = do
	au = dp
	goto W
aa:
	hX = 0
	dm = hX
	dn = dk
	do = dl
	dp = hX
	goto Z
cz:
	dk = ab
	dl = 256
	goto aa
a0:
	kZ = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[98])))
	k0 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if fw == 0 {
		goto cA
	}
	k1 = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, V, fv)
	a = m.M
	r = k1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = r
	if r == 0 {
		dq = cP
		goto V
	}
	fx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fx {
		goto a1
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fy
	if fy != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a1:
	fz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fz
	k3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	k4 = m.G21
	if k3 == k4 {
		goto cC
	}
	N = fz
	bv = -2147483646
	W = r
	bw = b + 84
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k6
	a1 = Fn9646(m, W, bw, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	if N == 0 {
		goto ac
	}
	fE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fE {
		goto ac
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fF
	if fF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	fG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fG {
		goto a2
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fH
	if fH != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a2:
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cU
	if a1 == cU {
		dq = cU
		goto V
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fI {
		goto a3
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ
	if fJ != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	X = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(X)+92))
	cV = k7
cD:
	Y = *(*int32)(unsafe.Add(a, uint32(cV)))
	if Y == 0 {
		goto cE
	}
	k8 = m.G5
	if Y != k8 {
		goto cF
	}
cE:
	fK = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if fK != 0 {
		cV = fK
		goto cD
	}
	cW = 0
	Z = cW
	k = cW
	l = cW
cG:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fN
	fO = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[86])))
	cY = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[87])))
	lb = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, la, cY, lb)
	a = m.M
	if a2 == fN {
		goto cH
	}
	fP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fP {
		B = a2
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fP + 1
	B = a2
a4:
	lf = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[100])))
	lg = *(*int32)(unsafe.Add(a, uint32(B)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if fT == 0 {
		goto cI
	}
	lh = m.T0[fT].(func(*base.Module, int32, int32) int32)(m, B, fS)
	a = m.M
	s = lh
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	if s == 0 {
		t = B
		goto a
	}
	fU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fU {
		goto a5
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fV
	if fV != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a5:
	lj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lk = m.G21
	if lj == lk {
		goto cK
	}
	ap = 0
	f0 = -2147483645
	a3 = s
	f1 = b + 80 | 4
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = jW
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lm
	aa = Fn9646(m, a3, f1, f0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	if ap == 0 {
		goto ad
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < f2 {
		goto ad
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = f3
	if f3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	f4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f4 {
		goto a6
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = f5
	if f5 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a6:
	f6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f6
	if aa == f6 {
		goto cM
	}
	if k == 0 {
		goto ae
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f7 {
		goto ae
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = f8
	if f8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ae:
	if Z == 0 {
		goto af
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < f9 {
		goto af
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ga
	if ga != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
af:
	if l == 0 {
		goto ag
	}
	gb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gb {
		goto ag
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gc
	if gc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	a4 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a4
	if a4 != 0 {
		goto cN
	}
	bz = 0
	ax = bz
	ay = bz
	az = b
	aA = bz
	aB = d
	aC = e
	aD = f
	aE = 265
	aF = g
	aG = bz
	aH = c
	aI = h
	aJ = aa
	goto g
cw:
	kU = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = kU
	kV = m.G1
	kW = m.G12
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_Format(m, kX, kV+26848, b)
	a = m.M
	goto cy
cx:
	if al == 0 {
		goto ah
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e2 {
		goto ah
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = e3
	if e3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ah:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e4
	e5 = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[86])))
	cO = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[87])))
	kF = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kE, cO, kF)
	a = m.M
	if aY == e4 {
		goto cO
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e6 {
		A = aY
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = e6 + 1
	A = aY
a7:
	kJ = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[88])))
	kK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(kK)+72))
	if fa == 0 {
		goto cP
	}
	kL = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, A, e9)
	a = m.M
	i = kL
cQ:
	if i != 0 {
		goto cR
	}
	bu = 0
	bN = A
	bO = z
	bP = bu
	bQ = b
	bR = bu
	bS = d
	bT = e
	bU = 253
	bV = g
	bW = bu
	bX = c
	bY = h
	bZ = bu
	goto T
cO:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto cS
	}
	kG = m.G16
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = m.Env.PyErr_GivenExceptionMatches(m, e7, kH)
	a = m.M
	if kI == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	e8 = Fn9665(m, cO)
	a = m.M
	if e8 == 0 {
		goto aZ
	}
	A = e8
	goto a7
cP:
	kM = m.Env.PyObject_GetAttr(m, A, e9)
	a = m.M
	i = kM
	goto cQ
cR:
	fb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fb {
		goto a8
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fc
	if fc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	fd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fd {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fd + 1
cT:
	fe = 0
	am = Fn9802(m, jY, h)
	a = m.M
	if am == 0 {
		h8 = i
		h9 = fe
		ia = 253
		ib = 0
		goto aX
	}
	an = Fn9802(m, am, jX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = an
	if an == 0 {
		ff = 0
		bN = am
		bO = z
		bP = i
		bQ = b
		bR = fe
		bS = d
		bT = e
		bU = 253
		bV = g
		bW = ff
		bX = c
		bY = h
		bZ = ff
		goto T
	}
	fg = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fg {
		goto a9
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fh
	if fh != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	f = m.Env.PyObject_VectorcallMethod(m, kO, b+80, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f
	fi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fi {
		goto ba
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fj
	if fj != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	fk = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fk {
		goto bb
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fl
	if fl != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fm {
		goto bc
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fn
	if fn != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bc:
	cP = 0
	if f == 0 {
		h5 = cP
		h6 = 253
		goto aY
	}
	if z == 0 {
		goto ai
	}
	fo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fo {
		goto ai
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fp
	if fp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ai:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fq
	fr = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[86])))
	cQ = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[103])))
	kQ = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, kP, cQ, kQ)
	a = m.M
	if aZ == fq {
		goto cU
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fs {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fs + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	V = aZ
	goto a0
cU:
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto bd
	}
	kR = m.G16
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	kT = m.Env.PyErr_GivenExceptionMatches(m, ft, kS)
	a = m.M
	if kT != 0 {
		goto cW
	}
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fu
	du = b
	dv = fu
	dw = d
	dx = e
	dy = f
	dz = 254
	dA = g
	dB = c
	dC = h
	goto aT
bd:
	cR = Fn9665(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cR
	if cR != 0 {
		V = cR
		goto a0
	}
	dq = cP
	goto V
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bd
cA:
	k2 = m.Env.PyObject_GetAttr(m, V, fv)
	a = m.M
	r = k2
	goto cB
cC:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fA {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fA + 1
cX:
	fB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fB {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = fB + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ao
	cS = 3
	cT = b + 80
	fC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fC {
		N = a0
		bv = cS
		W = ao
		bw = cT
		goto ab
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fD
	if fD != 0 {
		N = a0
		bv = cS
		W = ao
		bw = cT
		goto ab
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	N = a0
	bv = cS
	W = ao
	bw = cT
	goto ab
cF:
	fL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fL {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = fL + 1
cZ:
	cX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fM {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fM + 1
c0:
	k9 = m.Env.PyException_GetTraceback(m, Y)
	a = m.M
	Z = Y
	k = cX
	l = k9
	goto cG
i:
	goto cz
b:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(X)+92))
	bI = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = Z
	if bI == hP {
		goto aj
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hR {
		goto aj
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hS
	if hS != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aj:
	if k == 0 {
		goto ak
	}
	hT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hT {
		goto ak
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hU
	if hU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ak:
	if l == 0 {
		goto al
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hV {
		goto al
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hW
	if hW != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
al:
	dj = m.T0[cF].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dj
	if dj == 0 {
		dr = f
		ds = g
		dt = h
		goto cq
	}
	cK = dj
	cL = f
	cM = g
	cN = h
	g = cK
	z = cL
	aX = cM
	al = cN
	goto cv
be:
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
	ae = hN
	goto b
n:
	hD = m.G1
	Fn9652(m, hD+32530, 256, hD+2501)
	a = m.M
	Fn9653(m, X, b+140, b+132, b+136)
	a = m.M
	dh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	hE = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hE {
		goto bf
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = hF
	if hF != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	di = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hG = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hG {
		goto bg
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = hH
	if hH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bg:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hI
	hJ = b + 136
	bH = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bH == hI {
		ae = hJ
		goto b
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hK {
		ae = hJ
		goto b
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hL
	hM = b + 136
	if hL != 0 {
		ae = hM
		goto b
	}
	hN = hM
	hO = bH
	goto be
c:
	dk = ab
	dl = 261
	goto aa
bh:
	hC = 0
	aq = hB
	ar = hC
	as = ab
	at = 261
	au = hC
	goto W
bi:
	hA = 0
	aq = hy
	ar = hA
	as = hA
	at = 261
	au = hz
	goto W
bj:
	dm = 0
	dn = hw
	do = 261
	dp = hx
	goto Z
c1:
	df = *(*int32)(unsafe.Add(a, uint32(b)+136))
	hn = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < hn {
		goto bk
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ho
	if ho != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hp = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < hp {
		goto bl
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = hq
	if hq != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bl:
	hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hr
	hs = b + 140
	bG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bG == hr {
		ae = hs
		goto b
	}
	ht = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ht {
		ae = hs
		goto b
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hu
	hv = b + 140
	if hu != 0 {
		ae = hv
		goto b
	}
	hN = hv
	hO = bG
	goto be
am:
	mD = m.Env.PyThreadState_Get(m)
	a = m.M
	mE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	mG = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn9687(m, mD, mE, mF, mG)
	a = m.M
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bF
	dk = bF
	dl = 264
	goto aa
d:
	if q == 0 {
		hB = j
		goto bh
	}
	hh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hh {
		goto bm
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hi
	if hi != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bm:
	hj = 0
	hk = Fn9803(m, g, q)
	a = m.M
	if hj <= hk {
		goto c2
	}
	hw = q
	hx = hj
	goto bj
an:
	bf = a4
	bg = f
	w = b
	bh = h
	bi = d
	bj = e
	bk = g
	bl = aa
	goto bX
c3:
	hf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if g9 != 0 {
		goto c4
	}
	hg = hf
c5:
	mC = m.Env.PyLong_FromLong(m, hg+-1)
	a = m.M
	q = mC
	goto d
cN:
	hb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hb {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = hb + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(a4)+16)) = aa
	hc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hc {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hc + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(a4)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hd {
		goto an
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = he
	if he != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto an
a:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gf
	bB = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bB == gf {
		goto ao
	}
	gg = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gg {
		goto ao
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gh
	if gh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
ao:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gi
	if t == gi {
		goto ap
	}
	gj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gj {
		goto ap
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gk
	if gk != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bC == 0 {
		goto aq
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gl {
		goto aq
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gm
	if gm != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aq:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ab
	bD = *(*int32)(unsafe.Add(a, uint32(X)+88))
	ln = m.G78
	if bD == ab {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	O = *(*int32)(unsafe.Add(a, uint32(ln)))
	if ac == O {
		goto n
	}
	lo = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(lo)+84))
	if gn&67108864 == 0 {
		goto c8
	}
	lp = Fn9670(m, ac, O)
	a = m.M
	c2 = lp
bn:
	if c2 != 0 {
		goto n
	}
	lx = *(*int32)(unsafe.Add(a, uint32(X)+88))
	c3 = lx
c9:
	if c3 == 0 {
		goto i
	}
	gt = c3
da:
	ly = m.G67
	ad = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	P = *(*int32)(unsafe.Add(a, uint32(ly)))
	if ad == P {
		goto ar
	}
	lz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(lz)+84))
	if gu&67108864 == 0 {
		goto db
	}
	lA = Fn9670(m, ad, P)
	a = m.M
	c7 = lA
bo:
	if c7 == 0 {
		goto i
	}
ar:
	bE = m.G1
	Fn9652(m, bE+32530, 256, bE+2501)
	a = m.M
	Fn9653(m, X, b+136, b+132, b+140)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[86])))
	c8 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[87])))
	lJ = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, lI, c8, lJ)
	a = m.M
	if a6 == 0 {
		goto dc
	}
	gz = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gz {
		C = a6
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gz + 1
	C = a6
bp:
	lN = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[104])))
	lO = *(*int32)(unsafe.Add(a, uint32(C)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(lO)+72))
	if gD == 0 {
		goto dd
	}
	lP = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, C, gC)
	a = m.M
	n = lP
de:
	if n != 0 {
		goto df
	}
	dm = C
	dn = ab
	do = 261
	dp = 0
	goto Z
cH:
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto bq
	}
	lc = m.G16
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, fQ, ld)
	a = m.M
	if le != 0 {
		goto dg
	}
	t = 0
	goto a
bq:
	fR = Fn9665(m, cY)
	a = m.M
	if fR != 0 {
		B = fR
		goto a4
	}
	t = 0
	goto a
dg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bq
cI:
	li = m.Env.PyObject_GetAttr(m, B, fS)
	a = m.M
	s = li
	goto cJ
cK:
	bx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fW {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fW + 1
dh:
	fX = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fX {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = fX + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = by
	fY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fY {
		goto br
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fZ
	if fZ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
br:
	ap = bx
	f0 = 4
	a3 = by
	f1 = b + 80
	goto cL
cM:
	a5 = 0
	bA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bA == a5 {
		t = a5
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gd {
		t = a5
		goto a
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ge
	if ge != 0 {
		t = a5
		goto a
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	t = a5
	goto a
c8:
	lq = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+84))
	if -1 < lr {
		goto o
	}
	if -1 < gn {
		goto o
	}
	ls = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	if ls&1073741824 == 0 {
		goto o
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if lt&64 == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+172))
	if cZ == 0 {
		goto dj
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cZ)+8))
	if gp < 1 {
		gt = bD
		goto da
	}
	c0 = cZ + 16
	gq = gp
dk:
	lu = *(*int32)(unsafe.Add(a, uint32(c0)))
	if lu == O {
		goto n
	}
	gr = gq + -1
	if gr == 0 {
		c3 = bD
		goto c9
	}
	c0 = c0 + 4
	gq = gr
	goto dk
o:
	lw = m.Env.PyErr_GivenExceptionMatches(m, ac, O)
	a = m.M
	c2 = lw
	goto bn
dj:
	c1 = ac
dl:
	if c1 == 0 {
		goto dm
	}
	gs = *(*int32)(unsafe.Add(a, uint32(c1)+128))
	if gs == O {
		goto n
	}
	c1 = gs
	goto dl
dm:
	lv = m.G18
	c2 = base.B2i32(O == lv)
	goto bn
db:
	lB = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+84))
	if -1 < lC {
		goto p
	}
	if -1 < gu {
		goto p
	}
	lD = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if lD&1073741824 == 0 {
		goto p
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+87)))
	if lE&64 == 0 {
		goto p
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if c4 == 0 {
		goto dn
	}
	gv = *(*int32)(unsafe.Add(a, uint32(c4)+8))
	if gv < 1 {
		goto i
	}
	c5 = c4 + 16
	gw = gv
do:
	lF = *(*int32)(unsafe.Add(a, uint32(c5)))
	if lF == P {
		goto ar
	}
	gx = gw + -1
	if gx == 0 {
		goto i
	}
	c5 = c5 + 4
	gw = gx
	goto do
p:
	lH = m.Env.PyErr_GivenExceptionMatches(m, ad, P)
	a = m.M
	c7 = lH
	goto bo
dn:
	c6 = ad
dp:
	if c6 == 0 {
		goto dq
	}
	gy = *(*int32)(unsafe.Add(a, uint32(c6)+128))
	if gy != P {
		c6 = gy
		goto dp
	}
	goto ar
dq:
	lG = m.G18
	c7 = base.B2i32(P == lG)
	goto bo
dc:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto dr
	}
	lK = m.G16
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	lM = m.Env.PyErr_GivenExceptionMatches(m, gA, lL)
	a = m.M
	if lM == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dr:
	gB = Fn9665(m, c8)
	a = m.M
	if gB == 0 {
		goto c
	}
	C = gB
	goto bp
dd:
	lQ = m.Env.PyObject_GetAttr(m, C, gC)
	a = m.M
	n = lQ
	goto de
df:
	gE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gE {
		goto bs
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gF
	if gF != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bs:
	lR = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[105])))
	lS = m.G5
	if a7 != lS {
		goto ds
	}
	lT = m.G5
	if n != lT {
		goto q
	}
	a8 = 1
r:
	gJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gJ {
		goto bt
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gK
	if gK != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bt:
	if a8 == 0 {
		goto am
	}
	gL = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[86])))
	db = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[87])))
	l8 = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a9 = m.Env.X_PyDict_GetItem_KnownHash(m, l7, db, l8)
	a = m.M
	if a9 == 0 {
		goto dt
	}
	gM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gM {
		E = a9
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gM + 1
	E = a9
bu:
	mc = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[88])))
	md = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if gQ == 0 {
		goto du
	}
	me = m.T0[gQ].(func(*base.Module, int32, int32) int32)(m, E, gP)
	a = m.M
	p = me
dv:
	if p == 0 {
		hw = ab
		hx = E
		goto bj
	}
	gR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gR {
		goto bv
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gS
	if gS != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bv:
	gT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gT {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gT + 1
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	u = m.Env.PyObject_VectorcallMethod(m, mh, b+80, int32(-2147483646), int32(0))
	a = m.M
	gU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gU {
		goto as
	}
	dc = gU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dc
	if dc != 0 {
		gW = dc
		goto dx
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gV {
		goto as
	}
	gW = gV
dx:
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gX
	if gX != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
as:
	if u == 0 {
		goto c
	}
	mi = m.G9
	if u == mi {
		goto bw
	}
	mj = m.G10
	if u == mj {
		goto bw
	}
	mk = m.G5
	if u != mk {
		goto dy
	}
bw:
	ml = m.G9
	g0 = base.B2i32(u == ml)
dz:
	g1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < g1 {
		goto bx
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = g2
	if g2 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bx:
	if g0 == 0 {
		goto am
	}
	g3 = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[86])))
	dd = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[91])))
	mn = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, mm, dd, mn)
	a = m.M
	if ba == 0 {
		goto dA
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < g4 {
		j = ba
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = g4 + 1
	j = ba
by:
	g7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mr = m.G28
	ms = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[107])))
	if g7 != mr {
		goto dB
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if de&1 == 0 {
		goto dC
	}
	mt = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	q = mt
	goto d
dD:
	l6 = m.Env.PyUnicode_Equal(m, n, a7)
	a = m.M
	a8 = base.B2i32(l6 != 0)
	goto r
q:
	D = m.Env.PyObject_RichCompare(m, n, a7, int32(2))
	a = m.M
	if D == 0 {
		hB = n
		goto bh
	}
	lX = m.G9
	if D == lX {
		goto bz
	}
	lY = m.G10
	if D == lY {
		goto bz
	}
	lZ = m.G5
	if D != lZ {
		goto dE
	}
bz:
	l4 = m.G9
	da = base.B2i32(D == l4)
dF:
	gG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gG {
		goto bA
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gH
	if gH != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bA:
	gI = 0
	if gI <= da {
		a8 = da
		goto r
	}
	hy = n
	hz = gI
	goto bi
ds:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lU = m.G29
	if c9 == lU {
		goto q
	}
	lV = m.G28
	if c9 != lV {
		goto dG
	}
	if n != a7 {
		goto q
	}
	a8 = 1
	goto r
dG:
	lW = m.G27
	if c9 != lW {
		goto q
	}
	if n != a7 {
		goto dD
	}
	a8 = 1
	goto r
dE:
	l5 = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	da = l5
	goto dF
dt:
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN == 0 {
		goto dH
	}
	l9 = m.G16
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	mb = m.Env.PyErr_GivenExceptionMatches(m, gN, ma)
	a = m.M
	if mb == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dH:
	gO = Fn9665(m, db)
	a = m.M
	if gO == 0 {
		goto c
	}
	E = gO
	goto bu
du:
	mf = m.Env.PyObject_GetAttr(m, E, gP)
	a = m.M
	p = mf
	goto dv
dy:
	gY = 0
	gZ = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if gZ < gY {
		hy = u
		hz = gY
		goto bi
	}
	g0 = gZ
	goto dz
dA:
	g5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g5 == 0 {
		goto dI
	}
	mo = m.G16
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, g5, mp)
	a = m.M
	if mq == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dI:
	g6 = Fn9665(m, dd)
	a = m.M
	if g6 == 0 {
		goto c
	}
	j = g6
	goto by
dB:
	mz = m.G29
	if g7 != mz {
		goto dJ
	}
	m2 = *(*float64)(unsafe.Add(a, uint32(j)+8))
	mA = m.Env.PyFloat_FromDouble(m, base.F64_add(m2, float64(-1)))
	a = m.M
	q = mA
	goto d
dC:
	g9 = de & 2
	ha = int32(uint32(de) >> 3)
	if ha == 1 {
		goto c3
	}
	if ha != 2 {
		goto dK
	}
	m0 = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	m1 = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	jG = m0<<30 | m1
	if g9 != 0 {
		goto dL
	}
	jH = jG
dM:
	mu = m.Env.PyLong_FromLongLong(m, jH+-1)
	a = m.M
	q = mu
	goto d
dK:
	mv = m.G28
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+48))
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+4))
	my = m.T0[mx].(func(*base.Module, int32, int32) int32)(m, j, g8)
	a = m.M
	q = my
	goto d
dL:
	jH = 0 - jG
	goto dM
dJ:
	mB = m.Env.PyNumber_Subtract(m, j, g8)
	a = m.M
	q = mB
	goto d
c4:
	hg = 0 - hf
	goto c5
c2:
	hl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hl {
		goto bB
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hm
	if hm != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bB:
	if hk != 0 {
		goto c1
	}
	goto am
ct:
	mP = m.Env.PyObject_GetAttr(m, Q, ih)
	a = m.M
	af = mP
	goto cu
}
