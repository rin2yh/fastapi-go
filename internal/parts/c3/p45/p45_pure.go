//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p44"
	"unsafe"
)

func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var pL, b, gl, pM, dg, is, gm, it, gn, iu, gp, iv, gq, iw, gr, pN int32
	var pO, gs, ix, gt, iy, gu, iz, gv, iA, dh, pP, pQ, pR, gw, pS, pT int32
	var iB, iC, gx, iD, gy, pU, iE, iF, gz, aX, aY, pV, pW, pX, pY, iG int32
	var iH, d, aZ, a0, c, iI, f, iJ, iK, pZ, gA, p0, cz, iL, iM, p1 int32
	var p2, p3, iN, S, p4, p5, gB, gC, iO, iP, iQ, iR, cA, a1, iS, iT int32
	var gD, n, iU, iV, iW, iX, iY, gE, p6, p7, af, iZ, i0, i1, p8, p9 int32
	var i2, qa, qb, qc, D, r, i3, i4, i5, i6, qd, qe, i7, A, i8, gF int32
	var i9, ja, jb, jc, qf, qg, jd, je, jf, jg, jh, di, E, qh, ji, T int32
	var qi, gG, dj, dk, dl, jj, cB, p, dm, jk, a2, l, e, k, U, g int32
	var h, i, qj, qk, jl, ql, gH, jm, gI, jn, jo, gJ, gK, jp, jq, qm int32
	var qn, qo, V, jr, js, gL, jt, a3, F, ju, jv, a4, gM, jw, jx, qp int32
	var qq, aL, jy, jz, jA, jB, qr, qs, jC, qt, qu, qv, ag, qw, gN, qx int32
	var gO, jD, jE, dn, jF, jG, gP, qy, qz, I, jH, jI, gQ, qA, qB, qC int32
	var qD, jJ, jK, J, qE, do, jL, jM, j, jN, jO, qF, qG, jP, qH, qI int32
	var qJ, G, gR, qK, qL, qM, qN, jQ, jR, gS, jS, jT, jU, gT, jV, jW int32
	var jX, gU, s, jY, qO, qP, jZ, qQ, qR, qS, t, gV, j0, qT, qU, j1 int32
	var qV, qW, qX, u, gW, j2, qY, qZ, j3, q0, q1, q2, x, gX, j4, q3 int32
	var q4, j5, q5, q6, q7, y, j6, gY, j7, q8, q9, j8, ra, rb, rc, B int32
	var j9, ka, kb, kc, kd, ke, rd, re, kf, rf, rg, rh, H, cC, kg, kh int32
	var ri, rj, ki, W, kj, kk, dp, kl, rk, rl, km, rm, rn, ro, X, gZ int32
	var kn, rp, rq, ko, rr, rs, rt, ah, g0, kp, ru, rv, kq, rw, rx, ry int32
	var aM, kr, rz, rA, g1, g2, ks, kt, ku, kv, a5, kw, kx, dq, rB, aN int32
	var ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, z, k0, k1, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, g3, lg, lh int32
	var li, g4, K, lj, rC, rD, lk, rE, rF, rG, Y, Z, ll, rH, rI, lm int32
	var rJ, rK, rL, aa, ln, lo, rM, rN, lp, rO, rP, rQ, ai, lq, lr, ls int32
	var aO, lt, rR, rS, lu, rT, rU, rV, ab, a6, lv, rW, rX, lw, rY, rZ int32
	var r0, aj, cD, lx, r1, r2, ly, r3, r4, r5, aP, dr, g5, g6, g7, g8 int32
	var g9, ha, hb, lz, r6, r7, hc, hd, lA, lB, lC, lD, ds, a7, lE, lF int32
	var r8, r9, aQ, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS int32
	var lT, lU, lV, lW, lX, lY, lZ, ac, l4, l5, l6, l7, l8, l9, ma, mb int32
	var mc, cE, he, hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr int32
	var hs, ht, md, me, mf, mg, mh, mi, mj, mk, ml, cF, dt, L, mm, mn int32
	var mo, sa, sb, N, mp, mq, hu, mr, ms, sc, sd, q, mt, hv, mu, mv int32
	var mw, mx, my, mz, se, sf, o, mA, mB, ak, mC, sg, sh, mD, mE, du int32
	var mF, si, hw, dv, mG, sj, hx, dw, mH, sk, mI, hy, mJ, mK, cG, sl int32
	var sm, sn, so, hz, mL, mM, mN, sp, sq, sr, dx, mO, dy, mP, dz, mQ int32
	var hA, mR, mS, mT, mU, mV, hB, cH, cI, cJ, cK, mW, mX, v, mY, mZ int32
	var ss, st, cL, a8, hC, su, m0, aR, sv, a9, sw, cM, m1, sx, sy, aS int32
	var m2, m3, m4, m5, m6, m7, m8, O, P, Q, R, m9, na, nb, nc, nd int32
	var ne, nf, ng, nh, ni, sz, sA, al, nj, nk, nl, nm, nn, sB, sC, dA int32
	var no, np, nq, nr, w, ns, cN, sD, sE, sF, nt, sG, sH, sI, nu, sJ int32
	var sK, sL, nv, sM, sN, sO, hD, sP, sQ, sR, nw, dB, nx, sS, sT, ny int32
	var nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO int32
	var nP, nQ, nR, hE, ba, bb, hF, nS, nT, nU, nV, ad, dC, dD, dE, dF int32
	var nW, nX, sU, sV, sW, sX, sY, ae, hG, hH, hI, hJ, hK, hL, hM, hN int32
	var hO, hP, hQ, hR, hS, hT, hU, hV, nY, nZ, n0, n1, n2, n3, n4, n5 int32
	var n6, n7, n8, n9, oa, ob, cO, oc, od, oe, of, og, oh, oi, oj, ok int32
	var ol, om, on, oo, op, oq, or, os, ot, ou, hW, bc, dG, dH, dI, dJ int32
	var dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ int32
	var d0, ov, ow, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, am, an, ao, ap, aq, ar, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, ox, oy, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex, ey int32
	var ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, oz, oA, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, bS, aH, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, oB int32
	var eJ, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, oC, oD, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, aI, c8, oE, oF, h9 int32
	var ia, ib, c9, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, da, io int32
	var ip, iq, ir, oG, oH, oI, oJ, e5, e6, e7, e8, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, oK, oL, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, oM, oN, ca int32
	var cb, cc, cd, ce, aJ, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, oO int32
	var oP, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS int32
	var oQ, oR, fT, fU, fV, fW, aT, fX, fY, fZ, aU, aV, f0, f1, f2, f3 int32
	var oS, oT, oU, oV, oW, oX, oY, oZ, db, aW, f4, f5, f6, f7, f8, f9 int32
	var ga, gb, o0, o1, o2, o3, o4, o5, o6, o7, o8, o9, pa, cp, cq, cr int32
	var cs, ct, dc, cu, cv, cw, cx, cy, pb, pc, pd, pe, pf, pg, ph, pi int32
	var pj, pk, pl, pm, pn, po, pp, pq, pr, ps, C, aK, gc, pt, pu, gd int32
	var pv, pw, ge, px, py, gf, pz, pA, dd, gg, sZ, s0, s1, gh, pB, pC int32
	var gi, pD, pE, gj, pF, pG, gk, pH, pI, pJ, de, df int32
	var pK, s2, s3 int64
	_, _, _, _, _ = pR, so, sr, sY, s1
	pL = m.G0
	b = pL - 176
	m.G0 = b
	pK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = pK
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = pK
	gl = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = pM
	s2 = *(*int64)(unsafe.Add(a, uint32(gl)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(gl)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s3
	if l3 == 0 {
		goto af
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dg < 0 {
		goto d
	}
	if dg == 0 {
		goto af
	}
	is = l1 + l2<<2
	switch l2 {
	case 0:
		goto bt
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto ai
	case 4:
		goto bu
	default:
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	dh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dh + 42773
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dh + 21920
	pP = m.G12
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.Env.PyErr_Format(m, pQ, dh+104287, b+48)
	a = m.M
e:
	gi = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if gi == 0 {
		goto s
	}
	pD = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < pD {
		goto s
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = pE
	if pE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
s:
	gj = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if gj == 0 {
		goto t
	}
	pF = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < pF {
		goto t
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = pG
	if pG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
t:
	gk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if gk == 0 {
		goto u
	}
	pH = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < pH {
		goto u
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = pI
	if pI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
u:
	pJ = m.G1
	Fn543(m, pJ+42700, 438, pJ+1637)
	a = m.M
	de = b
	df = 0
f:
	m.G0 = de + 176
	return df
d:
	gh = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if gh == 0 {
		goto e
	}
	pB = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < pB {
		goto e
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = pC
	if pC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 4
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gg + 42773
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gg + 21920
	sZ = m.G12
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_Format(m, s0, gg+104287, b+80)
	a = m.M
	goto d
bw:
	dd = aY + 2
	goto b
bx:
	dd = aY + 3
	goto b
g:
	d = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+112))
	iI = 0
	f = m.Env.PyList_New(m, iI)
	a = m.M
	if f != 0 {
		goto by
	}
	iJ = m.G1
	Fn543(m, iJ+42700, 440, iJ+1637)
	a = m.M
	C = b
	aK = iI
h:
	gc = *(*int32)(unsafe.Add(a, uint32(C)+112))
	if gc == 0 {
		goto v
	}
	pt = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < pt {
		goto v
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = pu
	if pu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
v:
	gd = *(*int32)(unsafe.Add(a, uint32(C)+116))
	if gd == 0 {
		goto w
	}
	pv = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < pv {
		goto w
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = pw
	if pw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
w:
	ge = *(*int32)(unsafe.Add(a, uint32(C)+120))
	if ge == 0 {
		goto x
	}
	px = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < px {
		goto x
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = py
	if py != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
x:
	gf = *(*int32)(unsafe.Add(a, uint32(C)+124))
	if gf == 0 {
		de = C
		df = aK
		goto f
	}
	pz = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < pz {
		de = C
		df = aK
		goto f
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = pA
	if pA != 0 {
		de = C
		df = aK
		goto f
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
	de = C
	df = aK
	goto f
aj:
	iB = 0
	iC = (iB - l2) & 3
	if iC == iB {
		gz = l2
		goto bz
	}
	gx = b + 112 + l2<<2
	iD = iC
	gy = l2
bA:
	pU = *(*int32)(unsafe.Add(a, uint32(gx)))
	if pU == 0 {
		dd = gy
		goto b
	}
	iE = gy + 1
	iF = iD + -1
	if iF != 0 {
		gx = gx + 4
		iD = iF
		gy = iE
		goto bA
	}
	gz = iE
bz:
	if uint32(l2+-1) < 3 {
		goto g
	}
	aX = b + 112 + gz<<2
	aY = gz
bB:
	pV = *(*int32)(unsafe.Add(a, uint32(aX)))
	if pV == 0 {
		dd = aY
		goto b
	}
	pW = *(*int32)(unsafe.Add(a, uint32(aX+4)))
	if pW != 0 {
		goto bC
	}
	dd = aY + 1
	goto b
bt:
	gw = 0
	pS = m.G1
	pT = Fn672(m, l3, is, b+128, gw, b+112, l2, dg, pS+42773, gw)
	a = m.M
	if pT < gw {
		goto d
	}
	goto aj
af:
	if l2 != 4 {
		goto bv
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l1)))
	ix = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < ix {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = ix + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < iy {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = iy + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < iz {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = iz + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < iA {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(gv))) = iA + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gv
	goto g
ag:
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	iw = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < iw {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = iw + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gq
	gr = 0
	pN = m.G1
	pO = Fn672(m, l3, is, b+128, gr, b+112, l2, dg, pN+42773, gr)
	a = m.M
	if pO < gr {
		goto d
	}
	if 3 < uint32(l2) {
		goto g
	}
	goto aj
ah:
	gp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < iv {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = iv + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gp
	goto ag
ai:
	gn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < iu {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = iu + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gn
	goto ah
bu:
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	it = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < it {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = it + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gm
	goto ai
bC:
	pX = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	if pX == 0 {
		goto bw
	}
	pY = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	if pY == 0 {
		goto bx
	}
	iG = 4
	iH = aY + iG
	if iH != iG {
		aX = aX + 16
		aY = iH
		goto bB
	}
	goto g
by:
	iK = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[3])))
	gA = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[4])))
	p0 = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, pZ, gA, p0)
	a = m.M
	if cz == 0 {
		goto bL
	}
	iL = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < iL {
		S = cz
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = iL + 1
	S = cz
ak:
	p4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	p5 = m.G21
	if p4 == p5 {
		goto bM
	}
	cA = S
	a1 = 0
	iS = b + 132
	iT = -2147483648
bN:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gD
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a1
	n = Fn539(m, cA, iS, iT, gD)
	a = m.M
	if a1 == gD {
		goto y
	}
	iU = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iU {
		goto y
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iV
	if iV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
y:
	iW = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iW {
		goto al
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = iX
	if iX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
al:
	if n == 0 {
		goto z
	}
	iY = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iY {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = iY + 1
bO:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gE
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a0
	af = m.Env.PyObject_VectorcallMethod(m, p7, b+128, int32(-2147483647), gE)
	a = m.M
	iZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iZ {
		goto am
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i0
	if i0 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
am:
	if af == 0 {
		oZ = gE
		goto an
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	p8 = m.G11
	p9 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[6])))
	if i1 == p8 {
		goto bP
	}
	qa = m.G33
	if i1 != qa {
		goto bQ
	}
bP:
	qb = Fn710(m, af, i2)
	a = m.M
	D = qb
bR:
	if D != 0 {
		goto bS
	}
	r = 0
	nA = r
	nB = af
	nC = r
	nD = r
	nE = r
	nF = 442
	nG = r
	nH = r
	nI = r
	nJ = r
	nK = r
	nL = r
	nM = r
	nN = r
	nO = r
	nP = r
	nQ = r
	nR = r
bT:
	hE = 0
	am = nA
	an = nB
	ao = nC
	ap = nD
	aq = nE
	ar = nF
	as = nG
	at = nH
	au = nI
	av = nJ
	aw = nK
	ax = nL
	ay = nM
	az = nN
	aA = nO
	aB = nP
	aC = nQ
	aD = nR
	aE = hE
	aF = hE
	aG = hE
c:
	ox = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ox {
		bd = am
		be = ao
		bf = ap
		bg = aq
		bh = ar
		bi = as
		bj = at
		bk = au
		bl = av
		bm = aw
		bn = ax
		bo = ay
		bp = az
		bq = aA
		br = aB
		bs = aC
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		goto i
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = oy
	if oy != 0 {
		bd = am
		be = ao
		bf = ap
		bg = aq
		bh = ar
		bi = as
		bj = at
		bk = au
		bl = av
		bm = aw
		bn = ax
		bo = ay
		bp = az
		bq = aA
		br = aB
		bs = aC
		bt = aD
		bu = aE
		bv = aF
		bw = aG
		goto i
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	bd = am
	be = ao
	bf = ap
	bg = aq
	bh = ar
	bi = as
	bj = at
	bk = au
	bl = av
	bm = aw
	bn = ax
	bo = ay
	bp = az
	bq = aA
	br = aB
	bs = aC
	bt = aD
	bu = aE
	bv = aF
	bw = aG
i:
	if bu == 0 {
		bx = n
		by = b
		bz = bd
		bA = be
		bB = bf
		bC = f
		bD = bg
		bE = bh
		bF = bi
		bG = bj
		bH = bk
		bI = bl
		bJ = bm
		bK = bn
		bL = bo
		bM = bp
		bN = bq
		bO = br
		bP = bs
		bQ = bt
		bR = bv
		bS = bw
		goto j
	}
	em = n
	en = b
	eo = bd
	ep = be
	eq = bf
	er = f
	es = bg
	et = bh
	eu = bi
	ev = bj
	ew = bk
	ex = bl
	ey = bm
	ez = bn
	eA = bo
	eB = bp
	eC = bq
	eD = br
	eE = bs
	eF = bt
	eG = bu
	eH = bv
	eI = bw
bU:
	oz = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < oz {
		bx = em
		by = en
		bz = eo
		bA = ep
		bB = eq
		bC = er
		bD = es
		bE = et
		bF = eu
		bG = ev
		bH = ew
		bI = ex
		bJ = ey
		bK = ez
		bL = eA
		bM = eB
		bN = eC
		bO = eD
		bP = eE
		bQ = eF
		bR = eH
		bS = eI
		goto j
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = oA
	if oA != 0 {
		bx = em
		by = en
		bz = eo
		bA = ep
		bB = eq
		bC = er
		bD = es
		bE = et
		bF = eu
		bG = ev
		bH = ew
		bI = ex
		bJ = ey
		bK = ez
		bL = eA
		bM = eB
		bN = eC
		bO = eD
		bP = eE
		bQ = eF
		bR = eH
		bS = eI
		goto j
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
	bx = em
	by = en
	bz = eo
	bA = ep
	bB = eq
	bC = er
	bD = es
	bE = et
	bF = eu
	bG = ev
	bH = ew
	bI = ex
	bJ = ey
	bK = ez
	bL = eA
	bM = eB
	bN = eC
	bO = eD
	bP = eE
	bQ = eF
	bR = eH
	bS = eI
j:
	if bL == 0 {
		cP = bx
		cQ = by
		cR = bz
		cS = bA
		cT = bB
		cU = bC
		cV = bD
		cW = bE
		cX = bF
		cY = bG
		cZ = bH
		c0 = bI
		c1 = bJ
		c2 = bK
		c3 = bM
		c4 = bN
		c5 = bO
		c6 = bP
		c7 = bQ
		aI = bR
		c8 = bS
		goto k
	}
	eJ = bx
	eK = by
	eL = bz
	eM = bA
	eN = bB
	eO = bC
	eP = bD
	eQ = bE
	eR = bF
	eS = bG
	eT = bH
	eU = bI
	eV = bJ
	eW = bK
	eX = bL
	eY = bM
	eZ = bN
	e0 = bO
	e1 = bP
	e2 = bQ
	e3 = bR
	e4 = bS
bV:
	oC = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < oC {
		cP = eJ
		cQ = eK
		cR = eL
		cS = eM
		cT = eN
		cU = eO
		cV = eP
		cW = eQ
		cX = eR
		cY = eS
		cZ = eT
		c0 = eU
		c1 = eV
		c2 = eW
		c3 = eY
		c4 = eZ
		c5 = e0
		c6 = e1
		c7 = e2
		aI = e3
		c8 = e4
		goto k
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = oD
	if oD != 0 {
		cP = eJ
		cQ = eK
		cR = eL
		cS = eM
		cT = eN
		cU = eO
		cV = eP
		cW = eQ
		cX = eR
		cY = eS
		cZ = eT
		c0 = eU
		c1 = eV
		c2 = eW
		c3 = eY
		c4 = eZ
		c5 = e0
		c6 = e1
		c7 = e2
		aI = e3
		c8 = e4
		goto k
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	cP = eJ
	cQ = eK
	cR = eL
	cS = eM
	cT = eN
	cU = eO
	cV = eP
	cW = eQ
	cX = eR
	cY = eS
	cZ = eT
	c0 = eU
	c1 = eV
	c2 = eW
	c3 = eY
	c4 = eZ
	c5 = e0
	c6 = e1
	c7 = e2
	aI = e3
	c8 = e4
k:
	if aI == 0 {
		goto A
	}
	oE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < oE {
		goto A
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = oF
	if oF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
A:
	h9 = c7
	ia = cP
	ib = cQ
	c9 = c8
	ic = cR
	id = cS
	ie = cZ
	ig = cT
	ih = cU
	ii = cV
	ij = cW
	ik = cX
	il = cY
	im = c0
	in = c1
	da = c2
	io = c3
	ip = c4
	iq = c5
	ir = c6
bW:
	if c9 == 0 {
		goto B
	}
	oG = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < oG {
		goto B
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = oH
	if oH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
B:
	if da == 0 {
		goto C
	}
	oI = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < oI {
		goto C
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = oJ
	if oJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
C:
	if in == 0 {
		bT = h9
		bU = ia
		bV = ib
		bW = ic
		bX = id
		bY = ie
		bZ = ig
		b0 = ih
		b1 = ii
		b2 = ij
		b3 = ik
		b4 = il
		b5 = im
		b6 = io
		b7 = ip
		b8 = iq
		b9 = ir
		goto l
	}
	e5 = h9
	e6 = ia
	e7 = ib
	e8 = ic
	e9 = id
	fa = ie
	fb = ig
	fc = ih
	fd = ii
	fe = ij
	ff = ik
	fg = il
	fh = im
	fi = in
	fj = io
	fk = ip
	fl = iq
	fm = ir
bX:
	oK = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < oK {
		bT = e5
		bU = e6
		bV = e7
		bW = e8
		bX = e9
		bY = fa
		bZ = fb
		b0 = fc
		b1 = fd
		b2 = fe
		b3 = ff
		b4 = fg
		b5 = fh
		b6 = fj
		b7 = fk
		b8 = fl
		b9 = fm
		goto l
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = oL
	if oL != 0 {
		bT = e5
		bU = e6
		bV = e7
		bW = e8
		bX = e9
		bY = fa
		bZ = fb
		b0 = fc
		b1 = fd
		b2 = fe
		b3 = ff
		b4 = fg
		b5 = fh
		b6 = fj
		b7 = fk
		b8 = fl
		b9 = fm
		goto l
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
	bT = e5
	bU = e6
	bV = e7
	bW = e8
	bX = e9
	bY = fa
	bZ = fb
	b0 = fc
	b1 = fd
	b2 = fe
	b3 = ff
	b4 = fg
	b5 = fh
	b6 = fj
	b7 = fk
	b8 = fl
	b9 = fm
l:
	if b5 == 0 {
		ca = bT
		cb = bU
		cc = bV
		cd = bW
		ce = bX
		aJ = bY
		cf = bZ
		cg = b0
		ch = b1
		ci = b2
		cj = b3
		ck = b4
		cl = b6
		cm = b7
		cn = b8
		co = b9
		goto m
	}
	fn = bT
	fo = bU
	fp = bV
	fq = bW
	fr = bX
	fs = bY
	ft = bZ
	fu = b0
	fv = b1
	fw = b2
	fx = b3
	fy = b4
	fz = b5
	fA = b6
	fB = b7
	fC = b8
	fD = b9
bY:
	oM = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < oM {
		ca = fn
		cb = fo
		cc = fp
		cd = fq
		ce = fr
		aJ = fs
		cf = ft
		cg = fu
		ch = fv
		ci = fw
		cj = fx
		ck = fy
		cl = fA
		cm = fB
		cn = fC
		co = fD
		goto m
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = oN
	if oN != 0 {
		ca = fn
		cb = fo
		cc = fp
		cd = fq
		ce = fr
		aJ = fs
		cf = ft
		cg = fu
		ch = fv
		ci = fw
		cj = fx
		ck = fy
		cl = fA
		cm = fB
		cn = fC
		co = fD
		goto m
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
	ca = fn
	cb = fo
	cc = fp
	cd = fq
	ce = fr
	aJ = fs
	cf = ft
	cg = fu
	ch = fv
	ci = fw
	cj = fx
	ck = fy
	cl = fA
	cm = fB
	cn = fC
	co = fD
m:
	if aJ == 0 {
		goto D
	}
	oO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < oO {
		goto D
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = oP
	if oP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
D:
	if cf == 0 {
		fT = ca
		fU = cb
		fV = cc
		fW = cd
		aT = ce
		fX = cg
		fY = ch
		fZ = ci
		aU = cj
		aV = ck
		f0 = cl
		f1 = cm
		f2 = cn
		f3 = co
		goto E
	}
	fE = ca
	fF = cb
	fG = cc
	fH = cd
	fI = ce
	fJ = cf
	fK = cg
	fL = ch
	fM = ci
	fN = cj
	fO = ck
	fP = cl
	fQ = cm
	fR = cn
	fS = co
bZ:
	oQ = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < oQ {
		fT = fE
		fU = fF
		fV = fG
		fW = fH
		aT = fI
		fX = fK
		fY = fL
		fZ = fM
		aU = fN
		aV = fO
		f0 = fP
		f1 = fQ
		f2 = fR
		f3 = fS
		goto E
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = oR
	if oR != 0 {
		fT = fE
		fU = fF
		fV = fG
		fW = fH
		aT = fI
		fX = fK
		fY = fL
		fZ = fM
		aU = fN
		aV = fO
		f0 = fP
		f1 = fQ
		f2 = fR
		f3 = fS
		goto E
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
	fT = fE
	fU = fF
	fV = fG
	fW = fH
	aT = fI
	fX = fK
	fY = fL
	fZ = fM
	aU = fN
	aV = fO
	f0 = fP
	f1 = fQ
	f2 = fR
	f3 = fS
E:
	if aU == 0 {
		goto F
	}
	oS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < oS {
		goto F
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = oT
	if oT != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
F:
	if aV == 0 {
		goto G
	}
	oU = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < oU {
		goto G
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = oV
	if oV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
G:
	if aT == 0 {
		goto H
	}
	oW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < oW {
		goto H
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oX
	if oX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
H:
	oY = m.G1
	Fn543(m, oY+42700, fZ, oY+1637)
	a = m.M
	o1 = fT
	o2 = fU
	o3 = fV
	o4 = fW
	o5 = fX
	o6 = fY
	o7 = f0
	o8 = f1
	o9 = f2
	pa = f3
b0:
	cp = o1
	cq = o2
	cr = o3
	cs = o4
	ct = 0
	dc = o5
	cu = o6
	cv = o7
	cw = o8
	cx = o9
	cy = pa
ao:
	pb = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < pb {
		goto ap
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = pc
	if pc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
ap:
	if cq == 0 {
		goto I
	}
	pd = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < pd {
		goto I
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = pe
	if pe != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
I:
	if cp == 0 {
		goto J
	}
	pf = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pf {
		goto J
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pg
	if pg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
J:
	if cu == 0 {
		goto K
	}
	ph = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ph {
		goto K
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = pi
	if pi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
K:
	if cy == 0 {
		goto L
	}
	pj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < pj {
		goto L
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = pk
	if pk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
L:
	if cx == 0 {
		goto M
	}
	pl = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < pl {
		goto M
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pm
	if pm != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
M:
	if cw == 0 {
		goto N
	}
	pn = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < pn {
		goto N
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = po
	if po != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
N:
	if cs == 0 {
		goto O
	}
	pp = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < pp {
		goto O
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = pq
	if pq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
O:
	if cv == 0 {
		C = cr
		aK = ct
		goto h
	}
	pr = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < pr {
		C = cr
		aK = ct
		goto h
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = ps
	if ps != 0 {
		C = cr
		aK = ct
		goto h
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	C = cr
	aK = ct
	goto h
n:
	o0 = m.G1
	Fn543(m, o0+42700, f4, o0+1637)
	a = m.M
	o1 = f5
	o2 = f6
	o3 = b
	o4 = f7
	o5 = f
	o6 = f8
	o7 = 0
	o8 = f9
	o9 = ga
	pa = gb
	goto b0
z:
	aW = 0
	f4 = 441
	f5 = aW
	f6 = aW
	f7 = aW
	f8 = aW
	f9 = aW
	ga = aW
	gb = aW
	goto n
bL:
	iM = m.Env.PyErr_Occurred(m)
	a = m.M
	if iM == 0 {
		goto b1
	}
	p1 = m.G16
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = m.Env.PyErr_GivenExceptionMatches(m, iM, p2)
	a = m.M
	if p3 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	iN = Fn546(m, gA)
	a = m.M
	if iN == 0 {
		goto z
	}
	S = iN
	goto ak
bM:
	gB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	iO = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < iO {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(gC))) = iO + 1
b2:
	iP = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < iP {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = iP + 1
b3:
	iQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < iQ {
		goto aq
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = iR
	if iR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aq:
	cA = gB
	a1 = gC
	iS = b + 128
	iT = 1
	goto bN
an:
	db = 0
	f4 = 442
	f5 = db
	f6 = n
	f7 = oZ
	f8 = db
	f9 = db
	ga = db
	gb = db
	goto n
bQ:
	qc = m.Env.PyObject_GetItem(m, af, i2)
	a = m.M
	D = qc
	goto bR
P:
	oB = 0
	eJ = n
	eK = b
	eL = e
	eM = hX
	eN = hY
	eO = f
	eP = hZ
	eQ = h0
	eR = h1
	eS = h2
	eT = h3
	eU = h4
	eV = h5
	eW = h6
	eX = p
	eY = h7
	eZ = g
	e0 = h
	e1 = i
	e2 = h8
	e3 = oB
	e4 = oB
	goto bV
ar:
	aH = 0
	hX = aH
	hY = aH
	hZ = k
	h0 = 443
	h1 = hu
	h2 = aH
	h3 = aH
	h4 = aH
	h5 = aH
	h6 = aH
	h7 = aH
	h8 = L
	goto P
Q:
	if d2 == 0 {
		bd = d1
		be = d3
		bf = d4
		bg = d5
		bh = d6
		bi = d7
		bj = d8
		bk = d9
		bl = ea
		bm = eb
		bn = ec
		bo = ed
		bp = ee
		bq = ef
		br = eg
		bs = eh
		bt = ei
		bu = ej
		bv = ek
		bw = el
		goto i
	}
	am = d1
	an = d2
	ao = d3
	ap = d4
	aq = d5
	ar = d6
	as = d7
	at = d8
	au = d9
	av = ea
	aw = eb
	ax = ec
	ay = ed
	az = ee
	aA = ef
	aB = eg
	aC = eh
	aD = ei
	aE = ej
	aF = ek
	aG = el
	goto c
o:
	ov = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ov {
		goto as
	}
	ow = ov + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ow
	if ow != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
as:
	d1 = dH
	d2 = dI
	d3 = dJ
	d4 = dK
	d5 = dL
	d6 = dM
	d7 = dN
	d8 = dO
	d9 = dP
	ea = dQ
	eb = dR
	ec = dS
	ed = dT
	ee = dU
	ef = dV
	eg = dW
	eh = dX
	ei = dG
	ej = dY
	ek = dZ
	el = d0
	goto Q
at:
	hW = 0
	bc = oc
	dG = od
	dH = oe
	dI = of
	dJ = hW
	dK = og
	dL = oh
	dM = oi
	dN = hW
	dO = hW
	dP = oj
	dQ = ok
	dR = ol
	dS = om
	dT = on
	dU = oo
	dV = op
	dW = oq
	dX = or
	dY = os
	dZ = ot
	d0 = ou
	goto o
au:
	cO = 0
	oc = nY
	od = nZ
	oe = n0
	of = n1
	og = cO
	oh = n2
	oi = n3
	oj = cO
	ok = cO
	ol = cO
	om = cO
	on = n4
	oo = n5
	op = n6
	oq = n7
	or = n8
	os = n9
	ot = oa
	ou = ob
	goto at
R:
	nY = hJ
	nZ = hK
	n0 = hL
	n1 = hM
	n2 = hN
	n3 = hO
	n4 = hP
	n5 = 0
	n6 = hQ
	n7 = hR
	n8 = hS
	n9 = hT
	oa = hU
	ob = hV
	goto au
S:
	hI = 0
	hJ = o
	hK = L
	hL = e
	hM = hG
	hN = q
	hO = hH
	hP = p
	hQ = g
	hR = h
	hS = i
	hT = hI
	hU = hI
	hV = hI
	goto R
p:
	nW = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nW {
		goto av
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nX
	if nX != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
av:
	sU = Fn690(m)
	a = m.M
	if sU != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dC
	sV = m.G1
	sW = m.G22
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_Format(m, sX, sV+45284, b+32)
	a = m.M
b4:
	ae = 0
	d1 = e
	d2 = a8
	d3 = ae
	d4 = ae
	d5 = q
	d6 = 444
	d7 = ae
	d8 = ae
	d9 = ae
	ea = ae
	eb = ae
	ec = ae
	ed = p
	ee = ae
	ef = g
	eg = h
	eh = i
	ei = L
	ej = dF
	ek = dE
	el = 0
	goto Q
aw:
	ad = 0
	bx = n
	by = b
	bz = nT
	bA = ad
	bB = ad
	bC = f
	bD = q
	bE = nU
	bF = ad
	bG = ad
	bH = ad
	bI = ad
	bJ = ad
	bK = ad
	bL = p
	bM = ad
	bN = R
	bO = Q
	bP = P
	bQ = O
	bR = 0
	bS = nV
	goto j
ax:
	nT = al
	nU = nS
	nV = 0
	goto aw
a:
	hF = 0
	hJ = w
	hK = O
	hL = al
	hM = ba
	hN = q
	hO = bb
	hP = p
	hQ = R
	hR = Q
	hS = P
	hT = hF
	hU = hF
	hV = hF
	goto R
bS:
	i3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i3 {
		goto ay
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i4
	if i4 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ay:
	i5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < i5 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = i5 + 1
b5:
	i6 = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	i7 = 0
	A = m.Env.PyObject_VectorcallMethod(m, qe, b+128, int32(-2147483646), i7)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < i8 {
		goto T
	}
	gF = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gF
	if gF != 0 {
		ja = gF
		goto b6
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < i9 {
		goto T
	}
	ja = i9
b6:
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jb
	if jb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	if A == 0 {
		oZ = i7
		goto an
	}
	jc = *(*int32)(unsafe.Add(a, uint32(A)+4))
	qf = m.G32
	if jc == qf {
		goto b7
	}
	qg = m.G31
	if jc != qg {
		goto b8
	}
b7:
	jd = *(*int32)(unsafe.Add(a, uint32(A)))
	if jd <= 1073741823 {
		goto b9
	}
	cB = 0
	p = A
	dm = 0
U:
	jk = b + 128 | 4
	a2 = 0
	l = a2
	e = a2
	k = a2
	U = dm
	g = a2
	h = a2
	i = a2
V:
	if cB != 0 {
		goto ca
	}
	qj = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qk = m.G32
	jl = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if qj != qk {
		goto cb
	}
	if jl <= U {
		goto q
	}
	ql = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gH = *(*int32)(unsafe.Add(a, uint32(ql+U<<2)))
	jm = *(*int32)(unsafe.Add(a, uint32(gH)))
	if jm < 1073741824 {
		jo = jm
		gJ = gH
		goto az
	}
	gK = gH
aA:
	dt = U + 1
	L = gK
cc:
	if l == 0 {
		goto W
	}
	mm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mm {
		goto W
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = mn
	if mn != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
W:
	mo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mo {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = mo + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = n
	N = m.Env.PyObject_VectorcallMethod(m, sb, b+128, int32(-2147483646), int32(0))
	a = m.M
	mp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mp {
		goto aB
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mq
	if mq != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aB:
	hu = 0
	if N == hu {
		goto ar
	}
	mr = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < mr {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = mr + 1
ce:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ms
	sc = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	q = m.Env.PyObject_VectorcallMethod(m, sd, b+128, int32(-2147483647), ms)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < mt {
		goto X
	}
	hv = mt + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hv
	if hv != 0 {
		mv = hv
		goto cf
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < mu {
		goto X
	}
	mv = mu
cf:
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = mw
	if mw != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
X:
	if q == 0 {
		goto ar
	}
	if k == 0 {
		goto Y
	}
	mx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mx {
		goto Y
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = my
	if my != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Y:
	mz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mz {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mz + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = q
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	o = m.Env.PyObject_VectorcallMethod(m, sf, b+128, int32(-2147483646), int32(0))
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mA {
		goto aC
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mB
	if mB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aC:
	if o != 0 {
		goto ch
	}
	ak = 0
	hX = ak
	hY = ak
	hZ = q
	h0 = 444
	h1 = hu
	h2 = ak
	h3 = ak
	h4 = ak
	h5 = ak
	h6 = ak
	h7 = ak
	h8 = L
	goto P
aD:
	if 1073741823 < gG {
		cB = dj
		p = dk
		dm = dl
		goto U
	}
	jj = gG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jj
	if jj != 0 {
		cB = dj
		p = dk
		dm = dl
		goto U
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	cB = dj
	p = dk
	dm = dl
	goto U
b8:
	jg = 442
	jh = 0
	di = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if di != 0 {
		goto ci
	}
	E = 0
	nY = A
	nZ = E
	n0 = E
	n1 = jh
	n2 = E
	n3 = jg
	n4 = E
	n5 = E
	n6 = E
	n7 = E
	n8 = E
	n9 = E
	oa = E
	ob = E
	goto au
b9:
	je = jd + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = je
	jf = 0
	gG = je
	dj = jf
	dk = A
	dl = jf
	goto aD
ci:
	qh = *(*int32)(unsafe.Add(a, uint32(di)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(qh)+112))
	if ji == 0 {
		T = 0
		hJ = A
		hK = T
		hL = T
		hM = jh
		hN = T
		hO = jg
		hP = di
		hQ = T
		hR = T
		hS = T
		hT = T
		hU = T
		hV = T
		goto R
	}
	qi = *(*int32)(unsafe.Add(a, uint32(A)))
	gG = qi
	dj = ji
	dk = di
	dl = -1
	goto aD
q:
	jr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jr {
		goto aE
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = js
	if js != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aE:
	gL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if gL != -1 {
		goto cj
	}
	f4 = 457
	f5 = l
	f6 = n
	f7 = e
	f8 = k
	f9 = g
	ga = h
	gb = i
	goto n
ca:
	jp = m.T0[cB].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	if jp != 0 {
		dt = U
		L = jp
		goto cc
	}
	jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if jq == 0 {
		goto q
	}
	qm = m.G23
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = Fn567(m, jq, qn)
	a = m.M
	if qo != 0 {
		goto ck
	}
	V = 0
	hX = V
	hY = V
	hZ = k
	h0 = 442
	h1 = V
	h2 = V
	h3 = V
	h4 = V
	h5 = V
	h6 = V
	h7 = V
	h8 = l
	goto P
az:
	*(*int32)(unsafe.Add(a, uint32(gJ))) = jo + 1
	gK = gJ
	goto aA
cb:
	if jl <= U {
		goto q
	}
	gI = *(*int32)(unsafe.Add(a, uint32(p+16+U<<2)))
	jn = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < jn {
		gK = gI
		goto aA
	}
	jo = jn
	gJ = gI
	goto az
ck:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
cj:
	if gL < 2 {
		goto cl
	}
	jt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jt {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jt + 1
cm:
	a3 = 0
	F = m.Env.PyList_New(m, a3)
	a = m.M
	if F == a3 {
		me = a3
		mf = a3
		mg = a3
		goto cn
	}
	ju = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ju {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ju + 1
co:
	jv = 0
	a4 = jv
	gM = jv
	jw = -1
cp:
	jx = jw + 1
	qp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if qp <= jx {
		goto cq
	}
	qq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(qq+gM)))
	jy = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jy {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = jy + 1
cr:
	if a4 == 0 {
		goto Z
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jz {
		goto Z
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jA
	if jA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
Z:
	jB = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	qr = m.G11
	qs = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[11])))
	if jB == qr {
		goto cs
	}
	qt = m.G33
	if jB != qt {
		goto ct
	}
cs:
	qu = Fn710(m, aL, jC)
	a = m.M
	ag = qu
cu:
	if ag != 0 {
		goto cv
	}
	md = 0
cw:
	me = aL
	mf = md
	mg = f
cn:
	Fn513(m, me)
	a = m.M
	mh = 459
	mi = mf
	mj = mg
	mk = F
	ml = a3
cx:
	cF = 0
	h9 = l
	ia = n
	ib = b
	c9 = c
	ic = e
	id = cF
	ie = cF
	ig = cF
	ih = f
	ii = k
	ij = mh
	ik = cF
	il = cF
	im = mi
	in = mj
	da = mk
	io = ml
	ip = g
	iq = h
	ir = i
	goto bW
aF:
	ht = 0
	if he == ht {
		d1 = e
		d2 = hf
		d3 = hg
		d4 = hh
		d5 = k
		d6 = hi
		d7 = hj
		d8 = hk
		d9 = hl
		ea = hm
		eb = hn
		ec = ho
		ed = ht
		ee = hp
		ef = g
		eg = h
		eh = i
		ei = l
		ej = hq
		ek = hr
		el = hs
		goto Q
	}
	bc = he
	dG = l
	dH = e
	dI = hf
	dJ = hg
	dK = hh
	dL = k
	dM = hi
	dN = hj
	dO = hk
	dP = hl
	dQ = hm
	dR = hn
	dS = ho
	dT = ht
	dU = hp
	dV = g
	dW = h
	dX = i
	dY = hq
	dZ = hr
	d0 = hs
	goto o
aG:
	le = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < le {
		goto aH
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = lf
	if lf != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aH:
	if ld == 0 {
		goto cy
	}
	g3 = m.G5
	lg = *(*int32)(unsafe.Add(a, uint32(g3)))
	if lg < 1073741824 {
		li = lg
		g4 = g3
		goto aI
	}
	K = g3
aJ:
	lj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rC = m.G11
	rD = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[12])))
	if lj == rC {
		goto cz
	}
	rE = m.G33
	if lj != rE {
		goto cA
	}
cz:
	rF = Fn710(m, d, lk)
	a = m.M
	Y = rF
cB:
	if Y != 0 {
		goto cC
	}
	Z = 0
	cP = n
	cQ = b
	cR = e
	cS = Z
	cT = Z
	cU = f
	cV = k
	cW = 460
	cX = Z
	cY = Z
	cZ = Z
	c0 = Z
	c1 = Z
	c2 = Z
	c3 = Z
	c4 = g
	c5 = h
	c6 = i
	c7 = l
	aI = K
	c8 = c
	goto k
cl:
	if gL == 0 {
		goto cD
	}
	qE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	do = *(*int32)(unsafe.Add(a, uint32(qE)))
	jL = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < jL {
		j = do
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = jL + 1
	j = do
aK:
	jN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jN {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jN + 1
cE:
	jO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	qF = m.G11
	qG = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[11])))
	if jO == qF {
		goto cF
	}
	qH = m.G33
	if jO != qH {
		goto cG
	}
cF:
	qI = Fn710(m, j, jP)
	a = m.M
	G = qI
cH:
	if G != 0 {
		goto cI
	}
	gR = 0
	fE = l
	fF = n
	fG = b
	fH = e
	fI = gR
	fJ = c
	fK = f
	fL = k
	fM = 473
	fN = gR
	fO = gR
	fP = j
	fQ = g
	fR = h
	fS = i
	goto bZ
cq:
	jF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jF {
		goto aL
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jG
	if jG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aL:
	Fn513(m, a4)
	a = m.M
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gP
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	I = Fn539(m, qz, b+132, -2147483647, gP)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jH {
		goto aM
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jI
	if jI != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aM:
	if I != 0 {
		goto cJ
	}
	gQ = 0
	mh = 459
	mi = gQ
	mj = gQ
	mk = gQ
	ml = gP
	goto cx
ct:
	qv = m.Env.PyObject_GetItem(m, aL, jC)
	a = m.M
	ag = qv
	goto cu
cv:
	qw = *(*int32)(unsafe.Add(a, uint32(F)+16))
	gN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if qw <= gN {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = gN + 1
	qx = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(qx+gN<<2))) = ag
	dn = 0
aa:
	if dn == 0 {
		a4 = aL
		gM = gM + 4
		jw = jx
		goto cp
	}
	md = ag
	goto cw
cK:
	gO = m.Env.PyList_Append(m, F, ag)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jD {
		dn = gO
		goto aa
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = jE
	if jE != 0 {
		dn = gO
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	dn = gO
	goto aa
cJ:
	qA = m.G9
	if I == qA {
		goto aN
	}
	qB = m.G10
	if I == qB {
		goto aN
	}
	qC = m.G5
	if I != qC {
		goto cL
	}
aN:
	qD = m.G9
	ld = base.B2i32(I == qD)
	goto aG
cL:
	jJ = 0
	jK = m.Env.PyObject_IsTrue(m, I)
	a = m.M
	if jJ <= jK {
		ld = jK
		goto aG
	}
	J = 0
	bd = e
	be = J
	bf = J
	bg = k
	bh = 459
	bi = jJ
	bj = J
	bk = J
	bl = J
	bm = J
	bn = J
	bo = J
	bp = J
	bq = g
	br = h
	bs = i
	bt = l
	bu = I
	bv = J
	bw = c
	goto i
cD:
	jM = Fn664(m, f, 0)
	a = m.M
	if jM != 0 {
		j = jM
		goto aK
	}
	f4 = 471
	f5 = l
	f6 = n
	f7 = e
	f8 = k
	f9 = g
	ga = h
	gb = i
	goto n
cG:
	qJ = m.Env.PyObject_GetItem(m, j, jP)
	a = m.M
	G = qJ
	goto cH
cI:
	qK = m.G9
	if G == qK {
		goto aO
	}
	qL = m.G10
	if G == qL {
		goto aO
	}
	qM = m.G5
	if G != qM {
		goto cM
	}
aO:
	qN = m.G9
	jS = base.B2i32(G == qN)
cN:
	jT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jT {
		goto aP
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jU
	if jU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aP:
	if jS == 0 {
		goto cO
	}
	gT = m.G5
	jV = *(*int32)(unsafe.Add(a, uint32(gT)))
	if jV < 1073741824 {
		jX = jV
		gU = gT
		goto aQ
	}
	s = gT
aR:
	jY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qO = m.G11
	qP = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[12])))
	if jY == qO {
		goto cP
	}
	qQ = m.G33
	if jY != qQ {
		goto cQ
	}
cP:
	qR = Fn710(m, d, jZ)
	a = m.M
	t = qR
cR:
	if t != 0 {
		goto cS
	}
	gV = 0
	ca = l
	cb = n
	cc = b
	cd = e
	ce = gV
	aJ = s
	cf = c
	cg = f
	ch = k
	ci = 474
	cj = gV
	ck = gV
	cl = j
	cm = g
	cn = h
	co = i
	goto m
cM:
	jQ = 0
	jR = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if jQ <= jR {
		jS = jR
		goto cN
	}
	gS = 0
	bT = l
	bU = n
	bV = b
	bW = e
	bX = gS
	bY = gS
	bZ = c
	b0 = f
	b1 = k
	b2 = 473
	b3 = jQ
	b4 = gS
	b5 = G
	b6 = j
	b7 = g
	b8 = h
	b9 = i
	goto l
aQ:
	*(*int32)(unsafe.Add(a, uint32(gU))) = jX + 1
	s = gU
	goto aR
cO:
	jW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jW {
		s = aZ
		goto aR
	}
	jX = jW
	gU = aZ
	goto aQ
cQ:
	qS = m.Env.PyObject_GetItem(m, d, jZ)
	a = m.M
	t = qS
	goto cR
cS:
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qT = m.G11
	qU = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[14])))
	if j0 == qT {
		goto cT
	}
	qV = m.G33
	if j0 != qV {
		goto cU
	}
cT:
	qW = Fn710(m, d, j1)
	a = m.M
	u = qW
cV:
	if u != 0 {
		goto cW
	}
	gW = 0
	fn = l
	fo = n
	fp = b
	fq = e
	fr = gW
	fs = s
	ft = c
	fu = f
	fv = k
	fw = 475
	fx = gW
	fy = gW
	fz = t
	fA = j
	fB = g
	fC = h
	fD = i
	goto bY
cU:
	qX = m.Env.PyObject_GetItem(m, d, j1)
	a = m.M
	u = qX
	goto cV
cW:
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qY = m.G11
	qZ = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[15])))
	if j2 == qY {
		goto cX
	}
	q0 = m.G33
	if j2 != q0 {
		goto cY
	}
cX:
	q1 = Fn710(m, d, j3)
	a = m.M
	x = q1
cZ:
	if x != 0 {
		goto c0
	}
	gX = 0
	e5 = l
	e6 = n
	e7 = b
	e8 = e
	e9 = gX
	fa = s
	fb = c
	fc = f
	fd = k
	fe = 476
	ff = gX
	fg = gX
	fh = t
	fi = u
	fj = j
	fk = g
	fl = h
	fm = i
	goto bX
cY:
	q2 = m.Env.PyObject_GetItem(m, d, j3)
	a = m.M
	x = q2
	goto cZ
c0:
	j4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	q3 = m.G11
	q4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[16])))
	if j4 == q3 {
		goto c1
	}
	q5 = m.G33
	if j4 != q5 {
		goto c2
	}
c1:
	q6 = Fn710(m, j, j5)
	a = m.M
	y = q6
c3:
	j6 = 0
	if y != 0 {
		goto c4
	}
	gY = 0
	ka = gY
	kb = 477
	kc = gY
	kd = gY
c5:
	nA = e
	nB = x
	nC = ka
	nD = c
	nE = k
	nF = kb
	nG = j6
	nH = kc
	nI = s
	nJ = t
	nK = u
	nL = kd
	nM = 0
	nN = j
	nO = g
	nP = h
	nQ = i
	nR = l
	goto bT
c2:
	q7 = m.Env.PyObject_GetItem(m, j, j5)
	a = m.M
	y = q7
	goto c3
c6:
	ke = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rd = m.G11
	re = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[17])))
	if ke == rd {
		goto c7
	}
	rf = m.G33
	if ke != rf {
		goto c8
	}
c7:
	rg = Fn710(m, j, kf)
	a = m.M
	H = rg
c9:
	if H != 0 {
		goto da
	}
	cC = 0
	am = e
	an = x
	ao = cC
	ap = c
	aq = k
	ar = 479
	as = j6
	at = cC
	au = s
	av = t
	aw = u
	ax = y
	ay = cC
	az = j
	aA = g
	aB = h
	aC = i
	aD = l
	aE = B
	aF = cC
	aG = cC
	goto c
c4:
	j7 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	q8 = m.G11
	q9 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[18])))
	if j7 == q8 {
		goto db
	}
	ra = m.G33
	if j7 != ra {
		goto dc
	}
db:
	rb = Fn710(m, j, j8)
	a = m.M
	B = rb
dd:
	if B != 0 {
		goto c6
	}
	j9 = 0
	ka = j9
	kb = 478
	kc = j9
	kd = y
	goto c5
dc:
	rc = m.Env.PyObject_GetItem(m, j, j8)
	a = m.M
	B = rc
	goto dd
c8:
	rh = m.Env.PyObject_GetItem(m, j, kf)
	a = m.M
	H = rh
	goto c9
da:
	kg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kg {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = kg + 1
de:
	kh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	ki = 0
	W = m.Env.PyObject_VectorcallMethod(m, rj, b+128, int32(-2147483646), ki)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kj {
		goto aS
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kk
	if kk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aS:
	if W == 0 {
		dp = 0
		am = e
		an = x
		ao = dp
		ap = c
		aq = k
		ar = 480
		as = ki
		at = dp
		au = s
		av = t
		aw = u
		ax = y
		ay = dp
		az = j
		aA = g
		aB = h
		aC = i
		aD = l
		aE = B
		aF = H
		aG = dp
		goto c
	}
	kl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rk = m.G11
	rl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[21])))
	if kl == rk {
		goto df
	}
	rm = m.G33
	if kl != rm {
		goto dg
	}
df:
	rn = Fn710(m, d, km)
	a = m.M
	X = rn
dh:
	gZ = 0
	if X != 0 {
		goto di
	}
	oc = W
	od = l
	oe = e
	of = x
	og = c
	oh = k
	oi = 481
	oj = s
	ok = t
	ol = u
	om = y
	on = 0
	oo = j
	op = g
	oq = h
	or = i
	os = B
	ot = H
	ou = gZ
	goto at
dg:
	ro = m.Env.PyObject_GetItem(m, d, km)
	a = m.M
	X = ro
	goto dh
di:
	kn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rp = m.G11
	rq = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[22])))
	if kn == rp {
		goto dj
	}
	rr = m.G33
	if kn != rr {
		goto dk
	}
dj:
	rs = Fn710(m, d, ko)
	a = m.M
	ah = rs
dl:
	if ah != 0 {
		goto dm
	}
	g0 = 0
	bc = W
	dG = l
	dH = e
	dI = x
	dJ = g0
	dK = c
	dL = k
	dM = 482
	dN = X
	dO = g0
	dP = s
	dQ = t
	dR = u
	dS = y
	dT = g0
	dU = j
	dV = g
	dW = h
	dX = i
	dY = B
	dZ = H
	d0 = gZ
	goto o
dk:
	rt = m.Env.PyObject_GetItem(m, d, ko)
	a = m.M
	ah = rt
	goto dl
dm:
	kp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ru = m.G11
	rv = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[23])))
	if kp == ru {
		goto dn
	}
	rw = m.G33
	if kp != rw {
		goto do
	}
dn:
	rx = Fn710(m, d, kq)
	a = m.M
	aM = rx
dp:
	if aM != 0 {
		goto dq
	}
	kr = 0
	bc = W
	dG = l
	dH = e
	dI = x
	dJ = kr
	dK = c
	dL = k
	dM = 483
	dN = X
	dO = ah
	dP = s
	dQ = t
	dR = u
	dS = y
	dT = kr
	dU = j
	dV = g
	dW = h
	dX = i
	dY = B
	dZ = H
	d0 = gZ
	goto o
do:
	ry = m.Env.PyObject_GetItem(m, d, kq)
	a = m.M
	aM = ry
	goto dp
dq:
	rz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rA = m.G21
	if rz == rA {
		goto dr
	}
	a5 = c
	kw = -2147483647
	kx = jk
	dq = 0
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dq
	rB = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[24])))
	if aN != 0 {
		goto dt
	}
	k0 = W
	k1 = x
	k2 = aM
	k3 = a5
	k4 = X
	k5 = ah
	k6 = s
	k7 = t
	k8 = u
	k9 = y
	la = B
	lb = H
	lc = dq
du:
	he = k0
	hf = k1
	hg = k2
	hh = k3
	hi = 472
	hj = k4
	hk = k5
	hl = k6
	hm = k7
	hn = k8
	ho = k9
	hp = j
	hq = la
	hr = lb
	hs = lc
	goto aF
dr:
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ks = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < ks {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = ks + 1
dv:
	kt = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < kt {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = kt + 1
dw:
	ku = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ku {
		goto aT
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = kv
	if kv != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aT:
	a5 = g1
	kw = 2
	kx = b + 128
	dq = g2
	goto ds
dt:
	ky = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ky {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ky + 1
dx:
	kz = m.Env.PyObject_Vectorcall(m, a5, kx, kw, aN)
	a = m.M
	Fn513(m, dq)
	a = m.M
	kA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kA {
		goto aU
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = kB
	if kB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aU:
	kC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kC {
		goto aV
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kD
	if kD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aV:
	kE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kE {
		goto aW
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kF
	if kF != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aW:
	kG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kG {
		goto aX
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = kH
	if kH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aX:
	kI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kI {
		goto aY
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kJ
	if kJ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aY:
	kK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kK {
		goto aZ
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kL
	if kL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aZ:
	kM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kM {
		goto a0
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kN
	if kN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a0:
	kO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < kO {
		goto a1
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = kP
	if kP != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a1:
	kQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kQ {
		goto a2
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kR
	if kR != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a2:
	kS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kS {
		goto a3
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kT
	if kT != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
a3:
	kU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < kU {
		goto a4
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kV
	if kV != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
a4:
	kW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kW {
		goto a5
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kX
	if kX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
a5:
	kY = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kY {
		goto a6
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kZ
	if kZ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a6:
	if kz != 0 {
		cp = l
		cq = n
		cr = b
		cs = e
		ct = kz
		dc = f
		cu = k
		cv = j
		cw = g
		cx = h
		cy = i
		goto ao
	}
	z = 0
	k0 = z
	k1 = z
	k2 = z
	k3 = z
	k4 = z
	k5 = z
	k6 = z
	k7 = z
	k8 = z
	k9 = z
	la = z
	lb = z
	lc = z
	goto du
aI:
	*(*int32)(unsafe.Add(a, uint32(g4))) = li + 1
	K = g4
	goto aJ
cy:
	lh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < lh {
		K = aZ
		goto aJ
	}
	li = lh
	g4 = aZ
	goto aI
cA:
	rG = m.Env.PyObject_GetItem(m, d, lk)
	a = m.M
	Y = rG
	goto cB
cC:
	ll = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rH = m.G11
	rI = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[14])))
	if ll == rH {
		goto dy
	}
	rJ = m.G33
	if ll != rJ {
		goto dz
	}
dy:
	rK = Fn710(m, d, lm)
	a = m.M
	aa = rK
dA:
	if aa != 0 {
		goto dB
	}
	ln = 0
	lq = 461
	lr = ln
	ls = ln
dC:
	aO = 0
	em = n
	en = b
	eo = e
	ep = aO
	eq = aO
	er = f
	es = k
	et = lq
	eu = aO
	ev = aO
	ew = aO
	ex = aO
	ey = aO
	ez = lr
	eA = ls
	eB = 0
	eC = g
	eD = h
	eE = i
	eF = l
	eG = Y
	eH = K
	eI = c
	goto bU
dz:
	rL = m.Env.PyObject_GetItem(m, d, lm)
	a = m.M
	aa = rL
	goto dA
dD:
	lt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rR = m.G11
	rS = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[21])))
	if lt == rR {
		goto dE
	}
	rT = m.G33
	if lt != rT {
		goto dF
	}
dE:
	rU = Fn710(m, d, lu)
	a = m.M
	ab = rU
dG:
	if ab != 0 {
		goto dH
	}
	a6 = 0
	g5 = a6
	g6 = a6
	g7 = 463
	g8 = a6
	g9 = a6
	ha = a6
	hb = a6
a7:
	lz = 0
	am = e
	an = ai
	ao = g5
	ap = g6
	aq = k
	ar = g7
	as = 0
	at = g8
	au = g9
	av = ha
	aw = hb
	ax = aa
	ay = lz
	az = lz
	aA = g
	aB = h
	aC = i
	aD = l
	aE = Y
	aF = K
	aG = c
	goto c
dB:
	lo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rM = m.G11
	rN = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[15])))
	if lo == rM {
		goto dI
	}
	rO = m.G33
	if lo != rO {
		goto dJ
	}
dI:
	rP = Fn710(m, d, lp)
	a = m.M
	ai = rP
dK:
	if ai != 0 {
		goto dD
	}
	lq = 462
	lr = aa
	ls = 0
	goto dC
dJ:
	rQ = m.Env.PyObject_GetItem(m, d, lp)
	a = m.M
	ai = rQ
	goto dK
dF:
	rV = m.Env.PyObject_GetItem(m, d, lu)
	a = m.M
	ab = rV
	goto dG
dL:
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r7 = m.G21
	if r6 == r7 {
		goto dM
	}
	ds = 0
	a7 = c
	lE = -2147483647
	lF = jk
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	r8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r8
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ds
	r9 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[25])))
	if aQ != 0 {
		goto dO
	}
	l4 = ds
	l5 = ai
	l6 = aP
	l7 = aj
	l8 = ab
	l9 = aa
	ma = Y
	mb = K
	mc = a7
dP:
	cE = 0
	he = l4
	hf = l5
	hg = cE
	hh = cE
	hi = 458
	hj = cE
	hk = cE
	hl = l6
	hm = l7
	hn = l8
	ho = l9
	hp = cE
	hq = ma
	hr = mb
	hs = mc
	goto aF
dH:
	lv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rW = m.G11
	rX = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[22])))
	if lv == rW {
		goto dQ
	}
	rY = m.G33
	if lv != rY {
		goto dR
	}
dQ:
	rZ = Fn710(m, d, lw)
	a = m.M
	aj = rZ
dS:
	if aj != 0 {
		goto dT
	}
	cD = 0
	g5 = cD
	g6 = cD
	g7 = 464
	g8 = cD
	g9 = cD
	ha = cD
	hb = ab
	goto a7
dR:
	r0 = m.Env.PyObject_GetItem(m, d, lw)
	a = m.M
	aj = r0
	goto dS
dT:
	lx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r1 = m.G11
	r2 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[23])))
	if lx == r1 {
		goto dU
	}
	r3 = m.G33
	if lx != r3 {
		goto dV
	}
dU:
	r4 = Fn710(m, d, ly)
	a = m.M
	aP = r4
dW:
	if aP != 0 {
		goto dL
	}
	dr = 0
	g5 = dr
	g6 = dr
	g7 = 465
	g8 = dr
	g9 = dr
	ha = aj
	hb = ab
	goto a7
dV:
	r5 = m.Env.PyObject_GetItem(m, d, ly)
	a = m.M
	aP = r5
	goto dW
dM:
	hc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < lA {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = lA + 1
dX:
	lB = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < lB {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = lB + 1
dY:
	lC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lC {
		goto a8
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = lD
	if lD != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a8:
	ds = hd
	a7 = hc
	lE = 2
	lF = b + 128
	goto dN
dZ:
	cp = l
	cq = n
	cr = b
	cs = e
	ct = lH
	dc = f
	cu = k
	cv = 0
	cw = g
	cx = h
	cy = i
	goto ao
dO:
	lG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lG {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lG + 1
d0:
	lH = m.Env.PyObject_Vectorcall(m, a7, lF, lE, aQ)
	a = m.M
	Fn513(m, ds)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lI {
		goto a9
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lJ
	if lJ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
a9:
	lK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < lK {
		goto ba
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = lL
	if lL != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ba:
	lM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < lM {
		goto bb
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = lN
	if lN != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bb:
	lO = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lO {
		goto bc
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lP
	if lP != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bc:
	lQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < lQ {
		goto bd
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = lR
	if lR != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bd:
	lS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lS {
		goto be
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lT
	if lT != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
be:
	lU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lU {
		goto bf
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lV
	if lV != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bf:
	lW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lW {
		goto bg
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lX
	if lX != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bg:
	lY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lY {
		goto bh
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lZ
	if lZ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bh:
	if lH != 0 {
		goto dZ
	}
	ac = 0
	l4 = ac
	l5 = ac
	l6 = ac
	l7 = ac
	l8 = ac
	l9 = ac
	ma = ac
	mb = ac
	mc = ac
	goto dP
ch:
	mC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	sg = m.G31
	if mC == sg {
		goto d1
	}
	sh = m.G32
	if mC != sh {
		goto d2
	}
	mD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if mD != 4 {
		cG = mD
		goto bi
	}
	mE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	du = *(*int32)(unsafe.Add(a, uint32(mE)))
	mF = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < mF {
		hw = mE
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = mF + 1
	si = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hw = si
d3:
	dv = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	mG = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < mG {
		hx = hw
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = mG + 1
	sj = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hx = sj
d4:
	dw = *(*int32)(unsafe.Add(a, uint32(hx)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mH {
		mI = hx
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = mH + 1
	sk = *(*int32)(unsafe.Add(a, uint32(o)+12))
	mI = sk
d5:
	hy = *(*int32)(unsafe.Add(a, uint32(mI)+12))
	mJ = *(*int32)(unsafe.Add(a, uint32(hy)))
	if mJ <= 1073741823 {
		mS = du
		mT = mJ
		mU = dv
		mV = dw
		hB = hy
		goto bj
	}
	cH = du
	cI = dv
	cJ = dw
	cK = hy
bk:
	mW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mW {
		O = cH
		P = cI
		Q = cJ
		R = cK
		goto r
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mX
	if mX == 0 {
		m4 = o
		m5 = cH
		m6 = cI
		m7 = cJ
		m8 = cK
		goto bl
	}
	O = cH
	P = cI
	Q = cJ
	R = cK
r:
	m9 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < m9 {
		goto bm
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = na
	if na != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bm:
	if i == 0 {
		goto ab
	}
	nb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < nb {
		goto ab
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = nc
	if nc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ab:
	if h == 0 {
		goto ac
	}
	nd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nd {
		goto ac
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ne
	if ne != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ac:
	if g == 0 {
		goto ad
	}
	nf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nf {
		goto ad
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ng
	if ng != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ad:
	nh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nh {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = nh + 1
d6:
	ni = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sz
	sA = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	al = m.Env.PyObject_VectorcallMethod(m, sA, b+128, int32(-2147483646), int32(0))
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nj {
		goto bn
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nk
	if nk != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bn:
	if al != 0 {
		goto d7
	}
	nT = e
	nU = 445
	nV = 0
	goto aw
bl:
	m.Env.X_Py_Dealloc(m, m4)
	a = m.M
	O = m5
	P = m6
	Q = m7
	R = m8
	goto r
d8:
	mY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < mY {
		goto bo
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = mZ
	if mZ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bo:
	ss = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(st)+112))
	a8 = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if a8 != 0 {
		goto d9
	}
	hC = 0
	dC = ss + 21920
	dD = hC
	dE = hC
	dF = hC
	goto p
bp:
	hG = 0
	hH = 444
	goto S
d2:
	v = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if v != 0 {
		goto d8
	}
	goto bp
bj:
	*(*int32)(unsafe.Add(a, uint32(hB))) = mT + 1
	cH = mS
	cI = mU
	cJ = mV
	cK = hB
	goto bk
ea:
	dx = *(*int32)(unsafe.Add(a, uint32(o)+16))
	mO = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mO {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = mO + 1
eb:
	dy = *(*int32)(unsafe.Add(a, uint32(o)+20))
	mP = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mP {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = mP + 1
ec:
	dz = *(*int32)(unsafe.Add(a, uint32(o)+24))
	mQ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < mQ {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = mQ + 1
ed:
	hA = *(*int32)(unsafe.Add(a, uint32(o)+28))
	mR = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741824 <= mR {
		cH = dx
		cI = dy
		cJ = dz
		cK = hA
		goto bk
	}
	mS = dx
	mT = mR
	mU = dy
	mV = dz
	hB = hA
	goto bj
bi:
	if cG < 5 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	sl = m.G1
	sm = m.G22
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, sl+104371, b)
	a = m.M
	goto bp
d1:
	mK = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if mK == 4 {
		goto ea
	}
	cG = mK
	goto bi
ee:
	hz = 0
	mL = 444
	if cG < hz {
		hG = hz
		hH = mL
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cG
	mM = m.G1
	if cG == 1 {
		goto ef
	}
	mN = 21920
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mM + mN
	sp = m.G22
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, mM+45284, b+16)
	a = m.M
	hG = hz
	hH = mL
	goto S
ef:
	mN = 104833
	goto eg
d9:
	su = m.G1
	m0 = 0
	aR = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aR == 0 {
		dC = su + 104833
		dD = 1
		dE = m0
		dF = 0
		goto p
	}
	sv = m.G1
	a9 = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if a9 == 0 {
		dC = sv + 21920
		dD = 2
		dE = m0
		dF = aR
		goto p
	}
	sw = m.G1
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cM == 0 {
		dC = sw + 21920
		dD = 3
		dE = a9
		dF = aR
		goto p
	}
	m1 = 0
	sx = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	sy = Fn693(m, sx, 4)
	a = m.M
	if !(m1 <= sy) {
		aS = 0
		am = e
		an = a8
		ao = aS
		ap = aS
		aq = q
		ar = 444
		as = m1
		at = aS
		au = aS
		av = aS
		aw = aS
		ax = v
		ay = p
		az = aS
		aA = g
		aB = h
		aC = i
		aD = L
		aE = aR
		aF = a9
		aG = cM
		goto c
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < m2 {
		O = a8
		P = aR
		Q = a9
		R = cM
		goto r
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = m3
	if m3 != 0 {
		O = a8
		P = aR
		Q = a9
		R = cM
		goto r
	}
	m4 = v
	m5 = a8
	m6 = aR
	m7 = a9
	m8 = cM
	goto bl
d7:
	if e == 0 {
		goto ae
	}
	nl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < nl {
		goto ae
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = nm
	if nm != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ae:
	nn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nn {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nn + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	dA = m.Env.PyObject_VectorcallMethod(m, sC, b+128, int32(-2147483646), int32(0))
	a = m.M
	no = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < no {
		goto bq
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = np
	if np != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bq:
	if dA == 0 {
		nS = 446
		goto ax
	}
	nq = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nq {
		goto br
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nr
	if nr != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
br:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		nS = 449
		goto ax
	}
	ns = 0
	cN = 449
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[16])))
	sF = m.Env.PyDict_SetItem(m, w, sE, O)
	a = m.M
	if sF < ns {
		ba = ns
		bb = cN
		goto a
	}
	nt = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[17])))
	sI = m.Env.PyDict_SetItem(m, w, sH, Q)
	a = m.M
	if sI < nt {
		ba = nt
		bb = cN
		goto a
	}
	nu = 0
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[18])))
	sL = m.Env.PyDict_SetItem(m, w, sK, P)
	a = m.M
	if sL < nu {
		ba = nu
		bb = cN
		goto a
	}
	nv = 0
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[11])))
	sO = m.Env.PyDict_SetItem(m, w, sN, R)
	a = m.M
	if sO < nv {
		ba = nv
		bb = cN
		goto a
	}
	hD = 0
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[19])))
	sR = m.Env.PyDict_SetItem(m, w, sQ, al)
	a = m.M
	if sR < hD {
		ba = hD
		bb = cN
		goto a
	}
	nw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if nw <= dB {
		goto bs
	}
	if dB <= nw>>1 {
		goto bs
	}
	nx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < nx {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = nx + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = dB + 1
	sS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(sS+dB<<2))) = w
ej:
	ny = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ny {
		l = O
		e = al
		k = q
		U = dt
		g = R
		h = Q
		i = P
		goto V
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = nz
	if nz != 0 {
		l = O
		e = al
		k = q
		U = dt
		g = R
		h = Q
		i = P
		goto V
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = O
	e = al
	k = q
	U = dt
	g = R
	h = Q
	i = P
	goto V
bs:
	sT = m.Env.PyList_Append(m, f, w)
	a = m.M
	if sT != -1 {
		goto ej
	}
	ba = hD
	bb = 447
	goto a
}
func Fn728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, j, a9, E, k, ba, bb, e, bc, W, bd, X, F, Y, be int32
	var l, Z, G, aa, bf, n, ab, H, ac, bg, ad, bh, ae, I, af, bi int32
	var ag, bj, ah, J, ai, bk, aj, bl, ak, bm, al, bn, bo, bp, o, am int32
	var bq, p, an, br, q, bs, ao, bt, bu, bv, ap, bw, aq, K, r, bx int32
	var by, bz, ar, as, s, at, au, t, av, aw, u, ax, ay, v, az, aA int32
	var w, aB, aC, aD, L, N, O, P, Q, R, c, bA, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, aE, aF, aG int32
	var aH, bS, S, bT, h, aI, aJ, bU, bV, bW, aK, f, g, aL, bX, aM int32
	var bY, bZ, T, b0, b1, aN, b2, aO, b3, b4, b5, b6, U, aP, aQ, aR int32
	var aS, aT, x, aU, aV, d, y, aW, aX, z, aY, aZ, A, a0, a1, B int32
	var a2, a3, C, a4, a5, D, a6, a7, i int32
	var V, b7, b8, b9 int64
	_ = bz
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	V = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	j = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	b7 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = b9
	if l3 == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E <= -1 {
		goto a
	}
	if E == 0 {
		goto q
	}
	if l2 != 0 {
		goto r
	}
	k = 0
	ba = m.G1
	bb = Fn672(m, l3, l1+l2<<2, b+32, k, b+64, k, E, ba+42512, k)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bb < k {
		goto x
	}
	if e != 0 {
		F = e
		goto y
	}
	bc = m.G9
	W = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < W {
		goto z
	}
	bd = m.G9
	*(*int32)(unsafe.Add(a, uint32(bd))) = W + 1
z:
	X = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	F = X
y:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y != 0 {
		G = Y
		goto A
	}
	be = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[31])))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Z {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = Z + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	G = l
A:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa != 0 {
		H = aa
		goto C
	}
	bf = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[32])))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	H = n
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac != 0 {
		I = ac
		goto E
	}
	bg = m.G9
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto F
	}
	bh = m.G9
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
F:
	ae = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae
	I = ae
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af != 0 {
		J = af
		goto G
	}
	bi = m.G9
	ag = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ag {
		goto H
	}
	bj = m.G9
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag + 1
H:
	ah = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	J = ah
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ai != 0 {
		L = F
		N = H
		O = G
		P = I
		Q = J
		R = ai
		goto s
	}
	bk = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < aj {
		goto I
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = aj + 1
I:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	L = F
	N = H
	O = G
	P = I
	Q = J
	R = ak
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto e
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[33])))
	bC = m.Env.PyDict_SetItem(m, c, bB, L)
	a = m.M
	if bC < 0 {
		goto c
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[34])))
	bF = m.Env.PyDict_SetItem(m, c, bE, O)
	a = m.M
	if bF < 0 {
		goto c
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[35])))
	bI = m.Env.PyDict_SetItem(m, c, bH, N)
	a = m.M
	if bI < 0 {
		goto c
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[36])))
	bL = m.Env.PyDict_SetItem(m, c, bK, P)
	a = m.M
	if bL < 0 {
		goto c
	}
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	bO = m.Env.PyDict_SetItem(m, c, bN, Q)
	a = m.M
	if bO < 0 {
		goto c
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[38])))
	bR = m.Env.PyDict_SetItem(m, c, bQ, R)
	a = m.M
	if 0 <= bR {
		goto J
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	aG = m.G1
	Fn543(m, aG+42491, 565, aG+1637)
	a = m.M
	d = 0
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto g
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		i = d
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		i = d
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = d
d:
	m.G0 = b + 96
	return i
a:
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto m
	}
	av = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < av {
		goto m
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aw
	if aw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	aD = m.G1
	Fn543(m, aD+42491, 554, aD+1637)
	a = m.M
	i = 0
	goto d
x:
	if e == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 42512
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21920
	bx = m.G12
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, r+104287, b)
	a = m.M
	goto a
q:
	if l2 != 0 {
		goto r
	}
	bm = m.G9
	al = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < al {
		goto K
	}
	bn = m.G9
	*(*int32)(unsafe.Add(a, uint32(bn))) = al + 1
K:
	bo = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	bp = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[31])))
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bq = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[32])))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = an + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	br = m.G9
	q = *(*int32)(unsafe.Add(a, uint32(br)))
	if q < 1073741824 {
		goto N
	}
	bs = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bs
t:
	bu = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bu
	bv = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ap {
		goto O
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ap + 1
O:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	K = m.G9
	L = K
	N = p
	O = o
	P = K
	Q = K
	R = aq
	goto s
N:
	ao = m.G9
	*(*int32)(unsafe.Add(a, uint32(ao))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ao
	if q == 1073741823 {
		goto t
	}
	bt = m.G9
	*(*int32)(unsafe.Add(a, uint32(bt))) = q + 2
	goto t
J:
	aH = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[3])))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[39])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if h == 0 {
		goto P
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		f = h
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + 1
	f = h
u:
	g = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if g == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g
	aL = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bX
	aM = b + 32 | 4
	bY = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[41])))
	bZ = m.G8
	T = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if bY != T {
		goto R
	}
	aN = 24
S:
	b2 = m.G8
	aO = *(*int32)(unsafe.Add(a, uint32(b2+aN)))
	if aO == 0 {
		goto v
	}
	b3 = m.G8
	b4 = m.T0[aO].(func(*base.Module, int32, int32, int32, int32) int32)(m, b3, aM, -2147483645, 0)
	a = m.M
	U = b4
T:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if U == 0 {
		goto b
	}
	x = U
U:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		d = x
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		d = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = x
	goto f
b:
	aT = m.G1
	Fn543(m, aT+42491, 572, aT+1637)
	a = m.M
	x = 0
	goto U
P:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto V
	}
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aJ, bV)
	a = m.M
	if bW == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	aK = Fn546(m, S)
	a = m.M
	if aK == 0 {
		goto b
	}
	f = aK
	goto u
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto b
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
v:
	b5 = m.G8
	b6 = m.Env.PyObject_VectorcallDict(m, b5, aM, int32(-2147483645), int32(0))
	a = m.M
	U = b6
	goto T
R:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+85)))
	if b0&8 == 0 {
		goto v
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(T)+28))
	aN = b1
	goto S
}
func Fn4598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var R, j4, b, ef, eg, eh, ei, ej, j5, c0, j6, bt, ek, el, j7, j8 int32
	var j9, em, S, ka, en, kb, eo, kc, kd, F, ep, eq, ke, kf, b8, b9 int32
	var er, es, et, eu, ev, bu, ew, ex, kg, kh, ey, bv, ca, ez, eA, eB int32
	var eC, eD, eE, eF, eG, G, cb, ki, c1, ad, kj, eH, bw, eI, cc, eJ int32
	var kk, bx, az, by, eK, kl, c2, km, bz, eL, eM, kn, ko, kp, eN, c3 int32
	var eO, T, eP, eQ, eR, eS, kq, kr, ks, kt, e, eT, eU, c4, eV, eW int32
	var eX, eY, eZ, c5, e0, e1, e2, d, e3, ku, kv, kw, e4, kx, ky, kz int32
	var e5, kA, kB, kC, e6, kD, kE, kF, c6, c, ae, c7, H, af, e7, kG int32
	var kH, e8, e9, fa, fb, c8, kI, fc, kJ, cd, c9, ce, fd, bA, cf, fe int32
	var h, aA, i, ag, kK, kL, ff, kM, da, fg, db, fh, dc, fi, cg, dd int32
	var fj, kN, kO, kP, fk, fl, bB, de, kQ, kR, ah, kS, fm, kT, fn, kU int32
	var kV, I, fo, fp, kW, kX, aT, aU, fq, fr, df, dg, fs, ft, aB, bC int32
	var ch, ci, fu, A, fv, fw, aV, fx, fy, kY, kZ, k0, ai, k1, fz, k2 int32
	var fA, k3, fB, k4, k5, aW, k6, bD, fC, fD, k7, fE, fF, fG, dh, k8 int32
	var k9, aj, fH, la, fI, lb, fJ, lc, ld, U, fK, fL, le, lf, aX, bE int32
	var fM, fN, di, dj, fO, fP, cj, aC, ck, cl, fQ, lg, lh, fR, fS, cm int32
	var fT, fU, fV, fW, fX, k, li, lj, lk, j, fY, ll, fZ, lm, dk, ln int32
	var lo, ak, lp, dl, lq, f0, lr, f1, ls, lt, J, lu, f2, f3, lv, lw int32
	var aY, bF, f4, f5, dm, dn, f6, f7, aD, bG, cn, co, D, f8, f9, do int32
	var lx, ga, gb, bH, ly, lz, lA, al, lB, gc, lC, gd, lD, lE, K, lF int32
	var ge, gf, lG, lH, aZ, a0, gg, gh, dp, dq, gi, gj, cp, aE, cq, bI int32
	var gk, am, gl, gm, cr, lI, lJ, gn, lK, gp, lL, lM, V, lN, gq, gr int32
	var bJ, lO, lP, an, lQ, cs, lR, gs, lS, gt, lT, lU, W, lV, gu, gv int32
	var lW, lX, a1, bK, gw, gx, dr, ds, gy, gz, aF, ct, cu, cv, gA, lY int32
	var lZ, gB, gC, X, l8, l9, ma, mb, mc, gD, gE, md, gF, gG, gH, dt int32
	var me, mf, ao, mg, cw, mh, gI, mi, gJ, mj, mk, aG, ml, gK, gL, cx int32
	var mm, mn, mo, mp, a2, gM, gN, gO, mq, cy, gP, gQ, gR, mr, ms, mt int32
	var mu, mv, gS, gT, mw, gU, gV, mx, my, mz, gW, cz, mA, mB, mC, du int32
	var ap, mD, gX, mE, gY, mF, mG, L, mH, gZ, g0, mI, mJ, a3, a4, g1 int32
	var g2, dv, dw, g3, g4, aH, cA, cB, bL, dx, aI, g5, g6, g7, mK, g8 int32
	var mL, g9, mM, ha, mN, hb, mO, hc, hd, mP, dy, mQ, bM, he, hf, mR int32
	var mS, aq, hg, mT, hh, mU, hi, mV, mW, Y, hj, hk, hl, mX, mY, hm int32
	var cC, hn, ho, hp, hq, mZ, m0, m1, m2, hr, hs, ht, m3, m4, ar, dz int32
	var dA, m5, hu, m6, hv, m7, m8, N, hw, hx, m9, na, a5, bN, hy, hz int32
	var dB, dC, hA, hB, cD, aJ, cE, bO, bP, hC, hD, dD, hE, hF, O, Z int32
	var z, aa, hG, bQ, nb, nc, nd, a6, bR, hH, hI, dE, dF, hJ, hK, aK int32
	var bS, cF, cG, E, hL, hM, hN, hO, hP, hQ, ne, nf, hR, hS, ng, hT int32
	var nh, bT, hU, hV, ni, nj, as, hW, dG, nk, hX, nl, hY, nm, nn, P int32
	var hZ, h0, no, np, a7, bU, h1, h2, dH, dI, h3, h4, aL, bV, cH, cI int32
	var bW, h5, h6, h7, h8, h9, ia, ib, ic, at, bX, nq, nr, id, ie, ns int32
	var dJ, nt, bY, ig, ih, dK, dL, nu, nv, au, nw, ii, nx, ij, ny, nz int32
	var Q, ik, il, nA, nB, a8, a9, im, in, dM, dN, io, ip, bZ, aM, cJ int32
	var cK, iq, b0, ir, is, dO, it, iu, nC, nD, nE, nF, nG, nH, aN, cL int32
	var cM, nI, nJ, nK, nL, aO, nM, nN, iv, iw, ix, cN, cO, iy, iz, iA int32
	var iB, aP, aQ, aR, av, aw, ax, ay, dP, dQ, iC, iD, iE, iF, dR, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, cP, cQ, cR, cS, cT, B, iG, iH, nO int32
	var nP, iI, iJ, d0, iK, nQ, iL, d1, iM, iN, b1, nR, nS, nT, nU, iO int32
	var d2, iP, iQ, nV, nW, nX, d3, iR, d4, iS, d5, iT, d6, iU, iV, nY int32
	var C, d7, iW, iX, d8, nZ, d9, ba, b2, iY, iZ, i0, i1, n0, i2, i3 int32
	var n1, n2, n3, i4, n4, n5, i5, i6, bb, bc, i7, i8, i9, ja, jb, jc int32
	var n6, b3, cU, cV, jd, bd, be, bf, je, jf, jg, jh, ea, aS, b4, ab int32
	var eb, cW, n7, n8, n9, oa, ob, ec, ed, oc, ji, od, oe, of, og, bg int32
	var b5, jj, oh, oi, b6, jk, jl, jm, oj, jn, jo, bh, ok, ol, jp, jq int32
	var jr, js, jt, ju, ac, l, n, o, p, q, r, f, s, t, u, v int32
	var w, g, x, y, cX, jv, jw, cY, jx, jy, jz, jA, cZ, jB, jC, jD int32
	var jE, jF, bi, bj, bk, b7, bl, bm, ee, bn, bo, bp, bq, br, bs, jG int32
	var jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW int32
	var jX, jY, jZ, j0, j1, j2, j3 int32
	_, _, _ = nU, nX, n3
	R = 0
	j4 = m.G0
	b = j4 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	ef = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ef {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ef + 1
bp:
	eg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eg {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eg + 1
bq:
	eh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < eh {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = eh + 1
br:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ei
	ej = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[42])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[43])))
	j6 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, j5, c0, j6)
	a = m.M
	if bt == ei {
		goto bs
	}
	ek = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ek {
		S = bt
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = ek + 1
	S = bt
Y:
	ka = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[44])))
	kb = *(*int32)(unsafe.Add(a, uint32(S)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(kb)+72))
	if eo == 0 {
		goto bt
	}
	kc = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, S, en)
	a = m.M
	F = kc
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	if F == 0 {
		jp = S
		goto Z
	}
	ep = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ep {
		goto aa
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eq
	if eq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	ke = *(*int32)(unsafe.Add(a, uint32(F)+4))
	kf = m.G21
	if ke == kf {
		goto bv
	}
	ev = 0
	bu = F
	ew = b + 48 | 4
	ex = -2147483643
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh
	ey = 0
	bv = Fn4371(m, bu, ew, ex, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ca == ey {
		goto k
	}
	ez = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ez {
		goto k
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = eA
	if eA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
k:
	eB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < eC {
		goto ab
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = eD
	if eD != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ab:
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eE
	if bv == eE {
		jp = eB
		goto Z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < eF {
		goto ac
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = eG
	if eG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ac:
	G = b + 52
	cb = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ki = *(*int32)(unsafe.Add(a, uint32(cb)+92))
	c1 = ki
bx:
	ad = *(*int32)(unsafe.Add(a, uint32(c1)))
	if ad == 0 {
		goto by
	}
	kj = m.G5
	if ad != kj {
		goto bz
	}
by:
	eH = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if eH != 0 {
		c1 = eH
		goto bx
	}
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw
	bx = bw
	az = bw
	by = bw
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	eK = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[42])))
	c2 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[46])))
	km = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, kl, c2, km)
	a = m.M
	if bz == 0 {
		goto bB
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eL {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eL + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	T = bz
bD:
	eP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+52))
	eR = *(*int32)(unsafe.Add(a, uint32(eP)+56))
	if eR == 0 {
		goto ad
	}
	eS = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	if eS == 0 {
		goto ad
	}
	kq = m.T0[eS].(func(*base.Module, int32, int32) int32)(m, T, l1)
	a = m.M
	e = kq
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	if e != 0 {
		goto bE
	}
	eb = T
af:
	Fn4328(m, eb)
	a = m.M
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4328(m, n7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4328(m, n8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	n9 = m.G34
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = Fn4345(m, cb, oa)
	a = m.M
	if ob != 0 {
		goto bF
	}
	bh = 1215
e:
	ok = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4348(m, cb, ok, ol, az)
	a = m.M
	jq = bh
	jr = cW
bG:
	js = 0
	jt = jq
	ju = jr
bH:
	ac = 0
	l = l0
	n = ac
	o = l2
	p = l3
	q = ac
	r = ac
	f = js
	s = ac
	t = jt
	u = ac
	v = ac
	w = ac
	g = ju
	x = ac
	y = ac
a:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cX == 0 {
		goto l
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < jv {
		goto l
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = jw
	if jw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
l:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cY == 0 {
		goto m
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < jx {
		goto m
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = jy
	if jy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	jz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < jz {
		goto n
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = jA
	if jA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cZ == 0 {
		goto o
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < jB {
		goto o
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = jC
	if jC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
o:
	if g == 0 {
		goto p
	}
	jD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jD {
		goto p
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jE
	if jE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	jF = m.G1
	Fn4346(m, jF+48975, t, jF+2225)
	a = m.M
	bi = l
	bj = n
	bk = o
	b7 = p
	bl = q
	bm = r
	ee = 0
	bn = s
	bo = u
	bp = v
	bq = w
	br = x
	bs = y
ag:
	if br == 0 {
		goto q
	}
	jG = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jG {
		goto q
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jH
	if jH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
q:
	if bp == 0 {
		goto r
	}
	jI = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jI {
		goto r
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jJ
	if jJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
r:
	if bl == 0 {
		goto s
	}
	jK = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < jK {
		goto s
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jL
	if jL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
s:
	if bj == 0 {
		goto t
	}
	jM = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jM {
		goto t
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jN
	if jN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
t:
	if bn == 0 {
		goto u
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jO {
		goto u
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jP
	if jP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
u:
	if bm == 0 {
		goto v
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jQ {
		goto v
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jR
	if jR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
v:
	if bo == 0 {
		goto w
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jS {
		goto w
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jT
	if jT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
w:
	if bq == 0 {
		goto x
	}
	jU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jU {
		goto x
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jV
	if jV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
x:
	if bs == 0 {
		goto y
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jW {
		goto y
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jX
	if jX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
y:
	if bi == 0 {
		goto z
	}
	jY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < jY {
		goto z
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = jZ
	if jZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
z:
	if bk == 0 {
		goto A
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < j0 {
		goto A
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = j1
	if j1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
A:
	j2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < j2 {
		goto ah
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = j3
	if j3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ah:
	m.G0 = b + 112
	return ee
ai:
	jq = 1213
	jr = 0
	goto bG
bs:
	el = m.Env.PyErr_Occurred(m)
	a = m.M
	if el == 0 {
		goto bI
	}
	j7 = m.G16
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, el, j8)
	a = m.M
	if j9 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	em = Fn4370(m, c0)
	a = m.M
	if em == 0 {
		goto ai
	}
	S = em
	goto Y
bt:
	kd = m.Env.PyObject_GetAttr(m, S, en)
	a = m.M
	F = kd
	goto bu
Z:
	js = jp
	jt = 1213
	ju = 0
	goto bH
bv:
	b8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	er = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < er {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = er + 1
bJ:
	es = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < es {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = es + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	et = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < et {
		goto aj
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eu
	if eu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	ev = b8
	bu = b9
	ew = b + 48
	ex = 6
	goto bw
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ad
	eI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eI {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eI + 1
bL:
	cc = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cc
	eJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eJ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = eJ + 1
bM:
	kk = m.Env.PyException_GetTraceback(m, ad)
	a = m.M
	bx = ad
	az = kk
	by = cc
	goto bA
bB:
	eM = m.Env.PyErr_Occurred(m)
	a = m.M
	if eM == 0 {
		goto ak
	}
	kn = m.G16
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, eM, ko)
	a = m.M
	if kp != 0 {
		goto bN
	}
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eN
	eb = eN
	goto af
ak:
	c3 = Fn4370(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c3
	eO = 0
	if c3 == eO {
		eb = eO
		goto af
	}
	T = c3
	goto bD
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
ad:
	if eQ == 0 {
		goto bO
	}
	kr = *(*int32)(unsafe.Add(a, uint32(eQ)+12))
	if kr != 0 {
		ks = Fn4599(m, T, l1)
		a = m.M
		e = ks
		goto ae
	}
bO:
	kt = Fn4600(m, T, l1)
	a = m.M
	e = kt
	goto ae
bE:
	eT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eT {
		goto al
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eU
	if eU != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
al:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c4
	if by == c4 {
		goto B
	}
	eV = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eV {
		goto B
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = eW
	if eW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
B:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = eX
	if bx == eX {
		goto C
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < eY {
		goto C
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = eZ
	if eZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
C:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c5
	if az == c5 {
		goto D
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e0 {
		goto D
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = e1
	if e1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
D:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e2
	d = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	if d == e2 {
		b4 = c5
		goto f
	}
	e3 = 0
	ku = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[47])))
	kw = m.Env.PyDict_SetItem(m, d, kv, l4)
	a = m.M
	if kw < e3 {
		b4 = e3
		goto f
	}
	e4 = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[48])))
	kz = m.Env.PyDict_SetItem(m, d, ky, l7)
	a = m.M
	if kz < e4 {
		b4 = e4
		goto f
	}
	e5 = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[49])))
	kC = m.Env.PyDict_SetItem(m, d, kB, l5)
	a = m.M
	if kC < e5 {
		b4 = e5
		goto f
	}
	e6 = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[50])))
	kF = m.Env.PyDict_SetItem(m, d, kE, l6)
	a = m.M
	if kF < e6 {
		b4 = e6
		goto f
	}
	c6 = 0
	c = Fn4550(m, e, c6, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if c != 0 {
		goto bP
	}
	ae = 0
	l = l0
	n = ae
	o = l2
	p = l3
	q = ae
	r = ae
	f = ae
	s = ae
	t = 1222
	u = ae
	v = d
	w = ae
	g = c6
	x = e
	y = ae
	goto a
f:
	ab = 0
	l = l0
	n = ab
	o = l2
	p = l3
	q = ab
	r = ab
	f = ab
	s = ab
	t = 1219
	u = ab
	v = ab
	w = ab
	g = b4
	x = e
	y = ab
	goto a
bP:
	c7 = 0
	H = Fn4550(m, e, 1, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	af = 1223
	if H == c7 {
		goto E
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kG = m.G32
	if e7 == kG {
		goto bQ
	}
	kH = m.G31
	if e7 != kH {
		goto bR
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	e8 = 0
	e9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e9 {
		bA = e8
		cf = e8
		goto F
	}
	fa = e9 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = fa
	fb = 0
	cd = fb
	c9 = fa
	ce = fb
bS:
	if 1073741823 < c9 {
		bA = cd
		cf = ce
		goto F
	}
	fd = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fd
	if fd != 0 {
		bA = cd
		cf = ce
		goto F
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	bA = cd
	cf = ce
F:
	fe = 0
	h = fe
	aA = cf
	i = fe
bT:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bA != 0 {
		goto bU
	}
	kK = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	kL = m.G32
	ff = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if kK != kL {
		goto bV
	}
	if ff <= aA {
		goto h
	}
	kM = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	da = *(*int32)(unsafe.Add(a, uint32(kM+aA<<2)))
	fg = *(*int32)(unsafe.Add(a, uint32(da)))
	if fg < 1073741824 {
		dc = da
		fi = fg
		goto am
	}
	cg = da
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cg
	B = cg
	iG = aA + 1
bW:
	iH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nO = m.G31
	if iH == nO {
		goto bX
	}
	nP = m.G32
	if iH != nP {
		goto bY
	}
	iI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if iI != 2 {
		b1 = iI
		goto ao
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(iJ)))
	iK = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < iK {
		iL = iJ
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = iK + 1
	nQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	iL = nQ
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(iL)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(d1)))
	if iM <= 1073741823 {
		d5 = d1
		iT = iM
		goto ap
	}
	d6 = d1
aq:
	iU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iU {
		goto ar
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iV
	if iV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	nY = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = d6
	bc = nY
G:
	if i == 0 {
		goto H
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < i7 {
		goto H
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = i8
	if i8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	i9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i9
	if h == i9 {
		goto I
	}
	ja = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ja {
		goto I
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jb
	if jb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	jc = 0
	n6 = m.Env.PyDict_SetItem(m, d, bc, bb)
	a = m.M
	if jc <= n6 {
		h = bb
		aA = iG
		i = bc
		goto bT
	}
	b3 = 0
	l = l0
	n = bc
	o = l2
	p = l3
	q = c
	r = b3
	f = b3
	s = bb
	t = 1224
	u = b3
	v = d
	w = b3
	g = jc
	x = e
	y = b3
	goto a
E:
	aS = 0
	l = l0
	n = aS
	o = l2
	p = l3
	q = c
	r = aS
	f = aS
	s = aS
	t = af
	u = aS
	v = d
	w = aS
	g = c7
	x = e
	y = aS
	goto a
bR:
	c8 = m.Env.PyObject_GetIter(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c8
	if c8 == 0 {
		goto E
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(kI)+112))
	if fc == 0 {
		goto E
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(H)))
	cd = fc
	c9 = kJ
	ce = -1
	goto bS
as:
	ea = 0
	l = l0
	n = i
	o = l2
	p = l3
	q = c
	r = ea
	f = je
	s = h
	t = jf
	u = ea
	v = d
	w = ea
	g = jg
	x = e
	y = jh
	goto a
d:
	je = bd
	jf = be
	jg = bf
	jh = 0
	goto as
at:
	jd = 0
	bd = jd
	be = af
	bf = jd
	goto d
i:
	bd = 0
	be = cU
	bf = cV
	goto d
h:
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fk {
		goto au
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fl
	if fl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
au:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	de = 1226
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[51])))
	ah = Fn4350(m, kR)
	a = m.M
	if ah == bB {
		cU = de
		cV = bB
		goto i
	}
	kS = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[52])))
	kT = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if fn == 0 {
		goto b0
	}
	kU = m.T0[fn].(func(*base.Module, int32, int32) int32)(m, ah, fm)
	a = m.M
	I = kU
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	if I == 0 {
		bd = ah
		be = de
		bf = bB
		goto d
	}
	fo = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fo {
		goto av
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fp
	if fp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
av:
	kW = *(*int32)(unsafe.Add(a, uint32(I)+4))
	kX = m.G21
	if kW == kX {
		goto b2
	}
	aB = I
	bC = 0
	ch = -2147483647
	ci = G
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bC
	fu = 0
	A = Fn4371(m, aB, ci, ch, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	Fn4328(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fv {
		goto aw
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fw
	if fw != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aw:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aV
	if A == aV {
		cU = de
		cV = aV
		goto i
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fx {
		goto ax
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fy
	if fy != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ax:
	kY = m.G5
	if l3 != kY {
		goto b3
	}
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[51])))
	ai = Fn4350(m, k0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	k1 = m.G5
	fz = 1229
	if ai != 0 {
		goto b4
	}
	cP = k1
	cQ = 0
	cR = fz
	cS = aV
K:
	cT = 0
	l = A
	n = i
	o = l2
	p = cP
	q = c
	r = cT
	f = cQ
	s = h
	t = cR
	u = cT
	v = d
	w = cT
	g = cS
	x = e
	y = cT
	goto a
bU:
	dd = m.T0[bA].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dd
	if dd != 0 {
		B = dd
		iG = aA
		goto bW
	}
	fj = m.Env.PyErr_Occurred(m)
	a = m.M
	if fj == 0 {
		goto h
	}
	kN = m.G23
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = Fn4390(m, fj, kO)
	a = m.M
	if kP == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(dc))) = fi + 1
	cg = dc
	goto an
bV:
	if ff <= aA {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(ag+aA<<2+16)))
	fh = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < fh {
		cg = db
		goto an
	}
	dc = db
	fi = fh
	goto am
b0:
	kV = m.Env.PyObject_GetAttr(m, ah, fm)
	a = m.M
	I = kV
	goto b1
b2:
	aT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fq {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fq + 1
b5:
	fr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fr {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = fr + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aU
	df = 2
	dg = b + 48
	fs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fs {
		aB = aU
		bC = aT
		ch = df
		ci = dg
		goto J
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ft
	if ft != 0 {
		aB = aU
		bC = aT
		ch = df
		ci = dg
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aB = aU
	bC = aT
	ch = df
	ci = dg
	goto J
ay:
	cP = l3
	cQ = dh
	cR = fH
	cS = 0
	goto K
g:
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[53])))
	lk = m.G10
	j = Fn4541(m, c, lj, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	if j != 0 {
		goto b7
	}
	cP = k
	cQ = 0
	cR = 1233
	cS = aV
	goto K
az:
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
	k = fW
	goto g
b3:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dh
	k8 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[51])))
	aj = Fn4350(m, k9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	fH = 1231
	if aj == dh {
		goto ay
	}
	la = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[52])))
	lb = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if fJ == 0 {
		goto b8
	}
	lc = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, aj, fI)
	a = m.M
	U = lc
b9:
	if U == 0 {
		goto ay
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fK {
		goto aA
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fL
	if fL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	le = *(*int32)(unsafe.Add(a, uint32(U)+4))
	lf = m.G21
	if le == lf {
		goto ca
	}
	cj = -2147483647
	aC = U
	ck = 0
	cl = G
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ck
	fQ = 0
	lg = Fn4371(m, aC, cl, cj, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4328(m, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fR {
		goto aB
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fS
	if fS != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aB:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cm != 0 {
		goto cb
	}
	fT = 0
	cP = l3
	cQ = fT
	cR = fH
	cS = fT
	goto K
b4:
	k2 = m.G1
	fA = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[54])))
	k3 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fB == 0 {
		goto cc
	}
	k4 = m.T0[fB].(func(*base.Module, int32, int32) int32)(m, ai, fA)
	a = m.M
	aW = k4
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	k6 = m.G5
	if aW != 0 {
		goto ce
	}
	bD = 0
	l = A
	n = i
	o = l2
	p = k6
	q = c
	r = bD
	f = bD
	s = h
	t = fz
	u = bD
	v = d
	w = bD
	g = aV
	x = e
	y = bD
	goto a
cc:
	k5 = m.Env.PyObject_GetAttr(m, ai, fA)
	a = m.M
	aW = k5
	goto cd
ce:
	fC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fC {
		goto aC
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fD
	if fD != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	k7 = m.G5
	fE = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < fE {
		k = aW
		goto g
	}
	fF = m.G5
	fG = fE + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	if fG == 0 {
		fW = aW
		fX = fF
		goto az
	}
	k = aW
	goto g
b8:
	ld = m.Env.PyObject_GetAttr(m, aj, fI)
	a = m.M
	U = ld
	goto b9
ca:
	aX = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aX
	bE = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fM {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fM + 1
cf:
	fN = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < fN {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = fN + 1
cg:
	di = 2
	dj = b + 48
	fO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fO {
		cj = di
		aC = bE
		ck = aX
		cl = dj
		goto L
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fP
	if fP != 0 {
		cj = di
		aC = bE
		ck = aX
		cl = dj
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	cj = di
	aC = bE
	ck = aX
	cl = dj
	goto L
cb:
	fU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if !(fU <= 1073741823) {
		k = cm
		goto g
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = fV
	if fV != 0 {
		k = cm
		goto g
	}
	fW = cm
	fX = l3
	goto az
b7:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fY
	ll = m.G5
	fZ = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < fZ {
		goto ch
	}
	lm = m.G5
	*(*int32)(unsafe.Add(a, uint32(lm))) = fZ + 1
ch:
	dk = m.G5
	if l2 != dk {
		goto ci
	}
	O = A
	Z = dk
	z = dk
	aa = fY
aD:
	hG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hG {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hG + 1
cj:
	bQ = m.Env.PyDict_Copy(m, d)
	a = m.M
	if bQ != 0 {
		goto ck
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ib = c
	ic = nb
cl:
	at = 0
	bX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = at
	Fn4328(m, ic)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	Fn4328(m, at)
	a = m.M
	Fn4328(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	Fn4328(m, ib)
	a = m.M
	Fn4328(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	Fn4496(m, bX, b+84, b+80, b+76)
	a = m.M
	Fn4347(m, bX, b+88, b+92, b+96)
	a = m.M
	nq = m.G5
	if z == nq {
		goto aE
	}
	nr = m.G5
	if l7 == nr {
		goto aF
	}
	id = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < id {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = id + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	ie = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ns
	dJ = 0
	nt = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[56])))
	bY = m.Env.PyObject_VectorcallMethod(m, nt, b+48, int32(-2147483645), dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	Fn4328(m, l7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dJ
	if bY != 0 {
		goto cn
	}
	cL = dJ
	cM = 1256
M:
	nI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4348(m, bX, nI, nJ, nK)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4328(m, nL)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	nM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4328(m, nM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	nN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn4328(m, nN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aO
	iv = cL
	iw = cM
	ix = aO
co:
	l = O
	n = i
	o = Z
	p = k
	q = c
	r = j
	f = iv
	s = h
	t = iw
	u = z
	v = d
	w = aa
	g = ix
	x = e
	y = 0
	goto a
N:
	dZ = 0
	l = A
	n = i
	o = l2
	p = k
	q = c
	r = j
	f = dZ
	s = h
	t = 1236
	u = dX
	v = d
	w = dZ
	g = dY
	x = e
	y = dZ
	goto a
O:
	l = A
	n = i
	o = D
	p = k
	q = c
	r = j
	f = dR
	s = h
	t = dS
	u = dT
	v = d
	w = dU
	g = dV
	x = e
	y = dW
	goto a
aG:
	iF = 0
	dR = iC
	dS = 1237
	dT = iD
	dU = iF
	dV = iE
	dW = iF
	goto O
P:
	iC = 0
	iD = dP
	iE = dQ
	goto aG
b:
	dR = av
	dS = aw
	dT = ax
	dU = V
	dV = ay
	dW = 0
	goto O
c:
	av = 0
	aw = aP
	ax = aQ
	ay = aR
	goto b
aH:
	iB = 0
	av = iB
	aw = iz
	ax = iA
	ay = iB
	goto b
aI:
	av = hb
	aw = hg
	ax = aI
	ay = 0
	goto b
j:
	iy = 0
	l = cC
	n = i
	o = D
	p = k
	q = c
	r = j
	f = iy
	s = h
	t = cN
	u = aI
	v = d
	w = V
	g = cO
	x = e
	y = iy
	goto a
ci:
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[51])))
	ak = Fn4350(m, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	lp = m.G5
	dl = 0
	if ak == dl {
		dX = lp
		dY = dl
		goto N
	}
	lq = m.G1
	f0 = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[52])))
	lr = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	f1 = *(*int32)(unsafe.Add(a, uint32(lr)+72))
	if f1 == 0 {
		goto cp
	}
	ls = m.T0[f1].(func(*base.Module, int32, int32) int32)(m, ak, f0)
	a = m.M
	J = ls
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	lu = m.G5
	if J == 0 {
		dX = lu
		dY = dl
		goto N
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f2 {
		goto aJ
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f3
	if f3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	lv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lw = m.G21
	if lv == lw {
		goto cr
	}
	aD = J
	bG = 0
	cn = G
	co = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
	D = Fn4371(m, aD, cn, co, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	Fn4328(m, bG)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < f8 {
		goto aK
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = f9
	if f9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aK:
	do = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = do
	lx = m.G5
	if D == do {
		dX = lx
		dY = do
		goto N
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ga {
		goto aL
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = gb
	if gb != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aL:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bH
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[51])))
	lA = m.G5
	al = Fn4350(m, lz)
	a = m.M
	if al == bH {
		dP = lA
		dQ = bH
		goto P
	}
	lB = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[57])))
	lC = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(lC)+72))
	if gd == 0 {
		goto cs
	}
	lD = m.T0[gd].(func(*base.Module, int32, int32) int32)(m, al, gc)
	a = m.M
	K = lD
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	lF = m.G5
	if K == 0 {
		iC = al
		iD = lF
		iE = bH
		goto aG
	}
	ge = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ge {
		goto aM
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gf
	if gf != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aM:
	lG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lH = m.G21
	if lG == lH {
		goto cu
	}
	cp = -2147483647
	aE = K
	cq = G
	bI = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	gk = 0
	am = Fn4371(m, aE, cq, cp, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	Fn4328(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gl {
		goto aN
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gm
	if gm != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cr
	lI = m.G5
	if am == cr {
		dP = lI
		dQ = cr
		goto P
	}
	lJ = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[58])))
	lK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if gp == 0 {
		goto cv
	}
	lL = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, am, gn)
	a = m.M
	V = lL
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	lN = m.G5
	if V == 0 {
		dP = lN
		dQ = cr
		goto P
	}
	gq = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gq {
		goto aO
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gr
	if gr != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aO:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[57])))
	an = Fn4350(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	lQ = m.G5
	cs = 1238
	if an == bJ {
		aP = cs
		aQ = lQ
		aR = bJ
		goto c
	}
	lR = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[59])))
	lS = *(*int32)(unsafe.Add(a, uint32(an)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(lS)+72))
	if gt == 0 {
		goto cx
	}
	lT = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, an, gs)
	a = m.M
	W = lT
cy:
	lV = m.G5
	if W == 0 {
		aP = cs
		aQ = lV
		aR = bJ
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gu {
		goto aP
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gv
	if gv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	lW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	lX = m.G21
	if lW == lX {
		goto cz
	}
	aF = W
	ct = 0
	cu = G
	cv = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ct
	gA = 0
	lY = Fn4371(m, aF, cu, cv, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4328(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gB {
		goto aQ
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gC
	if gC != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aQ:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	l8 = m.G5
	if X == 0 {
		iz = cs
		iA = l8
		goto aH
	}
	l9 = m.G9
	if X == l9 {
		goto aR
	}
	ma = m.G10
	if X == ma {
		goto aR
	}
	mb = m.G5
	if X != mb {
		goto cA
	}
aR:
	mc = m.G9
	gF = base.B2i32(X == mc)
cB:
	gG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gG {
		goto aS
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gH
	if gH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aS:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dt
	if gF != 0 {
		goto cC
	}
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[60])))
	ao = Fn4350(m, mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	mg = m.G5
	cw = 1239
	if ao == 0 {
		aP = cw
		aQ = mg
		aR = dt
		goto c
	}
	mh = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[61])))
	mi = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if gJ == 0 {
		goto cD
	}
	mj = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, ao, gI)
	a = m.M
	aG = mj
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	ml = m.G5
	if aG == 0 {
		aP = cw
		aQ = ml
		aR = dt
		goto c
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gK {
		goto aT
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gL
	if gL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aT:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	mo = m.G68
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	a2 = Fn4371(m, mp, b+48|4, -2147483645, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	gM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gM {
		goto aU
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gN
	if gN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aU:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gO
	mq = m.G5
	if a2 == gO {
		aP = cw
		aQ = mq
		aR = cx
		goto c
	}
	cy = 0
	Fn4400(m, a2, cy, cy, cy)
	a = m.M
	gP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gP {
		goto aV
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gQ
	if gQ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aV:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gR
	mr = m.G5
	av = gR
	aw = cw
	ax = mr
	ay = cy
	goto b
cp:
	lt = m.Env.PyObject_GetAttr(m, ak, f0)
	a = m.M
	J = lt
	goto cq
cr:
	aY = *(*int32)(unsafe.Add(a, uint32(J)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(J)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < f4 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = f4 + 1
cF:
	f5 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < f5 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = f5 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	dm = 2
	dn = b + 48
	f6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < f6 {
		aD = aY
		bG = bF
		cn = dn
		co = dm
		goto Q
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = f7
	if f7 != 0 {
		aD = aY
		bG = bF
		cn = dn
		co = dm
		goto Q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	aD = aY
	bG = bF
	cn = dn
	co = dm
	goto Q
cs:
	lE = m.Env.PyObject_GetAttr(m, al, gc)
	a = m.M
	K = lE
	goto ct
cu:
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < gg {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = gg + 1
cH:
	gh = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < gh {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = gh + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	dp = 2
	dq = b + 48
	gi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gi {
		cp = dp
		aE = a0
		cq = dq
		bI = aZ
		goto R
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gj
	if gj != 0 {
		cp = dp
		aE = a0
		cq = dq
		bI = aZ
		goto R
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	cp = dp
	aE = a0
	cq = dq
	bI = aZ
	goto R
cv:
	lM = m.Env.PyObject_GetAttr(m, am, gn)
	a = m.M
	V = lM
	goto cw
cx:
	lU = m.Env.PyObject_GetAttr(m, an, gs)
	a = m.M
	W = lU
	goto cy
cz:
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a1
	bK = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gw {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gw + 1
cJ:
	gx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gx {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = gx + 1
cK:
	dr = 2
	ds = b + 48
	gy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gy {
		aF = bK
		ct = a1
		cu = ds
		cv = dr
		goto S
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gz
	if gz != 0 {
		aF = bK
		ct = a1
		cu = ds
		cv = dr
		goto S
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	aF = bK
	ct = a1
	cu = ds
	cv = dr
	goto S
cA:
	gD = 0
	gE = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	md = m.G5
	if gE < gD {
		aP = cs
		aQ = md
		aR = gD
		goto c
	}
	gF = gE
	goto cB
cC:
	ms = m.G9
	if j == ms {
		goto aW
	}
	mt = m.G10
	if j == mt {
		goto aW
	}
	mu = m.G5
	if j != mu {
		goto cL
	}
aW:
	mv = m.G9
	gU = base.B2i32(j == mv)
cM:
	if gU == 0 {
		goto cN
	}
	gV = 0
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[63])))
	mz = m.Env.PyDict_SetItem(m, d, my, D)
	a = m.M
	gW = m.G5
	if mz < gV {
		goto cO
	}
	O = A
	Z = D
	z = gW
	aa = V
	goto aD
cD:
	mk = m.Env.PyObject_GetAttr(m, ao, gI)
	a = m.M
	aG = mk
	goto cE
cL:
	gS = 0
	gT = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	mw = m.G5
	if gS <= gT {
		gU = gT
		goto cM
	}
	av = 0
	aw = 1241
	ax = mw
	ay = gS
	goto b
cN:
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cz
	mA = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[51])))
	mC = m.G5
	du = 1244
	ap = Fn4350(m, mB)
	a = m.M
	if ap == cz {
		aP = du
		aQ = mC
		aR = cz
		goto c
	}
	mD = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[64])))
	mE = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mE)+72))
	if gY == 0 {
		goto cP
	}
	mF = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, ap, gX)
	a = m.M
	L = mF
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	mH = m.G5
	if L == 0 {
		av = ap
		aw = du
		ax = mH
		ay = cz
		goto b
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gZ {
		goto aX
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g0
	if g0 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aX:
	mI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mJ = m.G21
	if mI == mJ {
		goto cR
	}
	aH = L
	cA = -2147483648
	cB = G
	bL = 0
T:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bL
	aI = Fn4371(m, aH, cB, cA, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	Fn4328(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dx
	g5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < g5 {
		goto aY
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = g6
	if g6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aY:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g7
	mK = m.G5
	if aI != 0 {
		goto cS
	}
	g8 = 0
	dR = g8
	dS = du
	dT = mK
	dU = V
	dV = g7
	dW = g8
	goto O
cO:
	av = 0
	aw = 1242
	ax = gW
	ay = gV
	goto b
cP:
	mG = m.Env.PyObject_GetAttr(m, ap, gX)
	a = m.M
	L = mG
	goto cQ
cR:
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < g1 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = g1 + 1
cT:
	g2 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < g2 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = g2 + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a4
	dv = 1
	dw = b + 48
	g3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < g3 {
		aH = a4
		cA = dv
		cB = dw
		bL = a3
		goto T
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = g4
	if g4 != 0 {
		aH = a4
		cA = dv
		cB = dw
		bL = a3
		goto T
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aH = a4
	cA = dv
	cB = dw
	bL = a3
	goto T
cS:
	mL = m.G5
	g9 = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < g9 {
		goto aZ
	}
	mM = m.G5
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = ha
	if ha != 0 {
		goto aZ
	}
	mN = m.G5
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
aZ:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hb
	mO = m.G5
	if l7 == mO {
		goto a0
	}
	hc = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < hc {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = hc + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	hd = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mP
	dy = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[56])))
	bM = m.Env.PyObject_VectorcallMethod(m, mQ, b+48, int32(-2147483645), dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	Fn4328(m, l7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy
	if bM != 0 {
		goto cW
	}
	av = 0
	aw = 1246
	ax = aI
	ay = dy
	goto b
a0:
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[51])))
	aq = Fn4350(m, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	hg = 1247
	if aq == 0 {
		goto aI
	}
	mT = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[66])))
	mU = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if hi == 0 {
		goto cX
	}
	mV = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, aq, hh)
	a = m.M
	Y = mV
cY:
	if Y == 0 {
		goto aI
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hj {
		goto a1
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hk
	if hk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hl {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = hl + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[67])))
	hm = 0
	cC = m.Env.PyObject_VectorcallMethod(m, mY, b+48, int32(-2147483646), hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cC
	Fn4328(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hm
	hn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hn {
		goto a2
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ho
	if ho != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
a2:
	if cC == 0 {
		iz = hg
		iA = aI
		goto aH
	}
	hp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hp {
		goto a3
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hq
	if hq != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	mZ = m.G9
	if l4 == mZ {
		goto a4
	}
	m0 = m.G10
	if l4 == m0 {
		goto a4
	}
	m1 = m.G5
	if l4 != m1 {
		goto c0
	}
a4:
	m2 = m.G9
	ht = base.B2i32(l4 == m2)
c1:
	if ht != 0 {
		goto c2
	}
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[51])))
	ar = Fn4350(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	dz = 0
	dA = 1249
	if ar == dz {
		cN = dA
		cO = dz
		goto j
	}
	m5 = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[68])))
	m6 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(m6)+72))
	if hv == 0 {
		goto c3
	}
	m7 = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, ar, hu)
	a = m.M
	N = m7
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	if N == 0 {
		cN = dA
		cO = dz
		goto j
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hw {
		goto a5
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hx
	if hx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	na = m.G21
	if m9 == na {
		goto c5
	}
	cD = -2147483647
	aJ = N
	cE = G
	bO = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	bP = Fn4371(m, aJ, cE, cD, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	Fn4328(m, bO)
	a = m.M
	hC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < hC {
		goto a6
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hD
	if hD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a6:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dD
	if bP == dD {
		cN = dA
		cO = dD
		goto j
	}
	hE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hE {
		goto a7
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hF
	if hF != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
c2:
	O = cC
	Z = D
	z = aI
	aa = V
	goto aD
cW:
	he = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < he {
		goto a8
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hf
	if hf != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto a0
cX:
	mW = m.Env.PyObject_GetAttr(m, aq, hh)
	a = m.M
	Y = mW
	goto cY
c0:
	hr = 0
	hs = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if hr <= hs {
		ht = hs
		goto c1
	}
	cN = 1248
	cO = hr
	goto j
c3:
	m8 = m.Env.PyObject_GetAttr(m, ar, hu)
	a = m.M
	N = m8
	goto c4
c5:
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hy {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hy + 1
c6:
	hz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < hz {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = hz + 1
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a5
	dB = 2
	dC = b + 48
	hA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hA {
		cD = dB
		aJ = a5
		cE = dC
		bO = bN
		goto U
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hB
	if hB != 0 {
		cD = dB
		aJ = a5
		cE = dC
		bO = bN
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	cD = dB
	aJ = a5
	cE = dC
	bO = bN
	goto U
ck:
	nc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nd = m.G21
	if nc != nd {
		aK = c
		bS = 0
		cF = G
		cG = -2147483646
		goto V
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < hH {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = hH + 1
c8:
	hI = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hI {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = hI + 1
c9:
	dE = 3
	dF = b + 48
	hJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hJ {
		aK = bR
		bS = a6
		cF = dF
		cG = dE
		goto V
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hK
	if hK != 0 {
		aK = bR
		bS = a6
		cF = dF
		cG = dE
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aK = bR
	bS = a6
	cF = dF
	cG = dE
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bS
	E = Fn4371(m, aK, cF, cG, bQ)
	a = m.M
	Fn4328(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	hL = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hL {
		goto a9
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hM
	if hM != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
a9:
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hO {
		goto ba
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hP
	if hP != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ba:
	hQ = 0
	if E == hQ {
		ib = hQ
		ic = hN
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ne = m.G5
	if z == ne {
		goto bb
	}
	nf = m.G5
	if l7 == nf {
		goto bc
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < hR {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = hR + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	hS = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ng
	hT = 0
	nh = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[56])))
	bT = m.Env.PyObject_VectorcallMethod(m, nh, b+48, int32(-2147483645), hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	Fn4328(m, l7)
	a = m.M
	if bT != 0 {
		goto db
	}
	l = O
	n = i
	o = Z
	p = k
	q = c
	r = j
	f = 0
	s = h
	t = 1256
	u = z
	v = d
	w = aa
	g = hT
	x = e
	y = E
	goto a
bb:
	ia = *(*int32)(unsafe.Add(a, uint32(E)))
	if ia <= 1073741823 {
		goto dc
	}
	bi = O
	bj = i
	bk = Z
	b7 = k
	bl = c
	bm = j
	ee = E
	bn = h
	bo = z
	bp = d
	bq = aa
	br = e
	bs = E
	goto ag
bc:
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[51])))
	as = Fn4350(m, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	hW = 0
	dG = 1257
	if as != 0 {
		goto dd
	}
	l = O
	n = i
	o = Z
	p = k
	q = c
	r = j
	f = 0
	s = h
	t = dG
	u = z
	v = d
	w = aa
	g = hW
	x = e
	y = E
	goto a
db:
	hU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hU {
		goto bd
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hV
	if hV != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto bc
dd:
	nk = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[68])))
	nl = *(*int32)(unsafe.Add(a, uint32(as)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(nl)+72))
	if hY == 0 {
		goto de
	}
	nm = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, as, hX)
	a = m.M
	P = nm
df:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	if P != 0 {
		goto dg
	}
	l = O
	n = i
	o = Z
	p = k
	q = c
	r = j
	f = 0
	s = h
	t = dG
	u = z
	v = d
	w = aa
	g = hW
	x = e
	y = E
	goto a
de:
	nn = m.Env.PyObject_GetAttr(m, as, hX)
	a = m.M
	P = nn
	goto df
dg:
	hZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hZ {
		goto be
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = h0
	if h0 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	no = *(*int32)(unsafe.Add(a, uint32(P)+4))
	np = m.G21
	if no == np {
		goto dh
	}
	aL = P
	bV = 0
	cH = G
	cI = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bV
	bW = Fn4371(m, aL, cH, cI, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	Fn4328(m, bV)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h5 {
		goto bf
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h6
	if h6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bf:
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h7
	if bW != 0 {
		goto di
	}
	l = O
	n = i
	o = Z
	p = k
	q = c
	r = j
	f = 0
	s = h
	t = dG
	u = z
	v = d
	w = aa
	g = h7
	x = e
	y = E
	goto a
dh:
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(P)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < h1 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = h1 + 1
dj:
	h2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < h2 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = h2 + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a7
	dH = 2
	dI = b + 48
	h3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h3 {
		aL = a7
		bV = bU
		cH = dI
		cI = dH
		goto W
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h4
	if h4 != 0 {
		aL = a7
		bV = bU
		cH = dI
		cI = dH
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aL = a7
	bV = bU
	cH = dI
	cI = dH
	goto W
di:
	h8 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < h8 {
		goto bg
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = h9
	if h9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto bb
dc:
	*(*int32)(unsafe.Add(a, uint32(E))) = ia + 1
	bi = O
	bj = i
	bk = Z
	b7 = k
	bl = c
	bm = j
	ee = E
	bn = h
	bo = z
	bp = d
	bq = aa
	br = e
	bs = E
	goto ag
aE:
	nC = *(*int32)(unsafe.Add(a, uint32(b)+84))
	nD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4348(m, bX, nC, nD, nE)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn4391(m, bX, nF, nG, nH)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aN
	iv = aN
	iw = 1252
	ix = at
	goto co
aF:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dK
	dL = 1257
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[51])))
	au = Fn4350(m, nv)
	a = m.M
	if au == dK {
		cL = dK
		cM = dL
		goto M
	}
	nw = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[68])))
	nx = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if ij == 0 {
		goto dl
	}
	ny = m.T0[ij].(func(*base.Module, int32, int32) int32)(m, au, ii)
	a = m.M
	Q = ny
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	if Q != 0 {
		goto dn
	}
	cL = au
	cM = dL
	goto M
cn:
	ig = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ig {
		goto bh
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ih
	if ih != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto aF
dl:
	nz = m.Env.PyObject_GetAttr(m, au, ii)
	a = m.M
	Q = nz
	goto dm
dn:
	ik = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ik {
		goto bi
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = il
	if il != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bi:
	nA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nB = m.G21
	if nA == nB {
		goto do
	}
	bZ = 0
	aM = Q
	cJ = G
	cK = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ
	iq = 0
	b0 = Fn4371(m, aM, cJ, cK, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	Fn4328(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ir {
		goto bj
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = is
	if is != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bj:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dO
	if b0 == dO {
		cL = dO
		cM = dL
		goto M
	}
	it = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < it {
		goto bk
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iu
	if iu != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto aE
do:
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	im = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < im {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = im + 1
dp:
	in = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < in {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = in + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	dM = 2
	dN = b + 48
	io = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < io {
		bZ = a8
		aM = a9
		cJ = dN
		cK = dM
		goto X
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ip
	if ip != 0 {
		bZ = a8
		aM = a9
		cJ = dN
		cK = dM
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	bZ = a8
	aM = a9
	cJ = dN
	cK = dM
	goto X
bY:
	C = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if C == 0 {
		goto at
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	iW = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < iW {
		goto bl
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = iX
	if iX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bl:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d8
	nZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	d9 = *(*int32)(unsafe.Add(a, uint32(nZ)+112))
	ba = m.T0[d9].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	if ba == d8 {
		iY = d8
		goto dr
	}
	b2 = m.T0[d9].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if b2 != 0 {
		goto ds
	}
	iY = 1
dr:
	iZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iZ {
		goto bm
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i0
	if i0 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bm:
	i1 = 0
	n0 = Fn4561(m)
	a = m.M
	if n0 != 0 {
		cU = af
		cV = i1
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iY
	i2 = m.G1
	if ba != 0 {
		goto dt
	}
	i3 = 21920
du:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i2 + i3
	n1 = m.G22
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, i2+45284, b+32)
	a = m.M
	bd = 0
	be = af
	bf = i1
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(d5))) = iT + 1
	d6 = d5
	goto aq
dv:
	d3 = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d3
	iR = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iR {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = iR + 1
dw:
	d4 = *(*int32)(unsafe.Add(a, uint32(B)+20))
	iS = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741824 <= iS {
		d6 = d4
		goto aq
	}
	d5 = d4
	iT = iS
	goto ap
ao:
	if b1 < 3 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	nR = m.G1
	nS = m.G22
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_Format(m, nT, nR+104371, b)
	a = m.M
	iO = 0
	bd = iO
	be = af
	bf = iO
	goto d
bX:
	iN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if iN == 2 {
		goto dv
	}
	b1 = iN
	goto ao
dx:
	d2 = 0
	if b1 < d2 {
		cU = af
		cV = d2
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b1
	iP = m.G1
	if b1 == 1 {
		goto dy
	}
	iQ = 21920
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iP + iQ
	nV = m.G22
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_Format(m, nW, iP+45284, b+16)
	a = m.M
	bd = 0
	be = af
	bf = d2
	goto d
dy:
	iQ = 104833
	goto dz
ds:
	i4 = 0
	n4 = m.T0[d9].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	n5 = Fn4560(m, n4, 2)
	a = m.M
	if i4 <= n5 {
		goto dA
	}
	je = b2
	jf = af
	jg = C
	jh = i4
	goto as
dt:
	i3 = 104833
	goto du
dA:
	i5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < i5 {
		bb = b2
		bc = ba
		goto G
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = i6
	if i6 != 0 {
		bb = b2
		bc = ba
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	bb = b2
	bc = ba
	goto G
bF:
	ec = m.G1
	Fn4346(m, ec+48975, 1215, ec+2225)
	a = m.M
	Fn4347(m, cb, b+100, b+108, b+104)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[69])))
	oc = m.G5
	if ed == oc {
		goto dB
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	od = *(*int32)(unsafe.Add(a, uint32(ji)+84))
	oe = m.G27
	if ji == oe {
		goto bn
	}
	if od&268435456 == 0 {
		goto bn
	}
dB:
	of = m.Env.PyNumber_Remainder(m, ed, l1)
	a = m.M
	bg = of
dC:
	b5 = 1217
	if bg == 0 {
		bh = b5
		goto e
	}
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jj
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
	oh = m.G22
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	b6 = Fn4371(m, oi, b+52, -2147483647, jj)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jk {
		goto bo
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jl
	if jl != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bo:
	if b6 == 0 {
		bh = b5
		goto e
	}
	jm = 0
	oj = m.G5
	Fn4400(m, b6, jm, jm, oj)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jn {
		bh = b5
		goto e
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jo
	if jo != 0 {
		bh = b5
		goto e
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	bh = b5
	goto e
bn:
	og = m.Env.PyUnicode_Format(m, ed, l1)
	a = m.M
	bg = og
	goto dC
}
func Fn4915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, iY, b, db, iZ, b0, i0, aq, dc, dd, i1, i2, i3, de, b1, ar int32
	var df, dg, dh, di, dj, i4, dk, i5, b2, i6, a4, dl, b3, dm, i7, i8 int32
	var i9, dn, b4, ja, b5, jb, as, do, dp, jc, jd, je, dq, b6, at, dr int32
	var ds, dt, du, b7, dv, jf, b8, jg, a5, dw, dx, dy, jh, ji, jj, dz int32
	var b9, ca, jk, jl, jm, jn, jo, dA, dB, dC, dD, cb, dE, dF, G, H int32
	var dG, dH, dI, dJ, dK, a6, dL, cc, h, dM, dN, jp, cd, jq, au, dO int32
	var dP, jr, js, jt, dQ, ce, av, dR, dS, dT, dU, cf, a7, ju, jv, jw int32
	var jx, jy, a8, dV, a9, cg, dW, dX, ch, jz, dY, dZ, jA, jB, jC, d0 int32
	var jD, d1, ci, aw, jE, jF, jG, jH, jI, ba, d2, bb, cj, d3, d4, d5 int32
	var d6, jJ, ck, jK, ax, d7, d8, jL, jM, jN, d9, cl, I, jO, jP, bc int32
	var bd, ea, eb, ec, ed, ay, ad, ee, ef, jQ, eg, eh, ei, ej, ek, d int32
	var el, em, J, en, eo, jR, cm, ep, jS, jT, eq, jU, jV, jW, er, es int32
	var et, eu, ae, be, ev, ew, ex, ey, jX, jY, ez, eA, eB, jZ, az, eC int32
	var eD, eE, eF, eG, j0, j1, eH, eI, eJ, j2, bf, bg, C, eK, eL, eM int32
	var j3, j4, j5, j6, j7, cn, j8, j9, i, co, eN, eO, eP, ka, kb, eQ int32
	var eR, cp, eS, kc, eT, bh, eU, eV, aA, kd, ke, kf, kg, cq, eW, eX int32
	var kh, ki, kj, cr, eY, aB, eZ, cs, e0, e1, k, e2, e3, e4, ct, kk int32
	var cu, cv, aC, e5, e6, e7, e8, kl, e9, fa, km, kn, ko, fb, kp, kq int32
	var fc, fd, g, cw, j, fe, kr, cx, ks, aD, ff, fg, kt, ku, kv, fh int32
	var cy, bi, kw, kx, af, cz, fi, fj, cA, cB, cC, fk, fl, bj, bk, K int32
	var ky, c, fm, fn, fo, cD, fp, fq, cE, cF, kz, cG, U, kA, fr, cH int32
	var fs, cI, ft, kB, fu, fv, kC, fw, kD, kE, kF, fx, bl, bm, fy, fz int32
	var fA, fB, fC, ag, kG, cJ, V, kH, fD, cK, fE, cL, fF, kI, cM, fG int32
	var L, fH, fI, kJ, kK, kL, fJ, aE, bn, fK, fL, fM, fN, fO, fP, bo int32
	var kM, kN, kO, N, fQ, kP, fR, kQ, kR, kS, kT, kU, bp, fS, fT, fU int32
	var kV, kW, kX, fV, kY, cN, kZ, k0, bq, fW, fX, br, fY, cO, k1, k2 int32
	var f, W, fZ, k3, k4, f0, f1, bs, f2, k5, f3, cP, f4, f5, aF, k6 int32
	var k7, k8, k9, cQ, f6, f7, la, lb, lc, aG, f8, cR, f9, cS, ga, gb int32
	var l, gc, gd, cT, ld, cU, ah, ge, gf, gg, gh, le, gi, gj, lf, lg int32
	var lh, gk, li, lj, gl, gm, e, X, bt, lk, ll, lm, gn, ln, gp, cV int32
	var lo, lp, aH, lq, gq, gr, lr, ls, O, cW, lt, gs, lu, gt, lv, lw int32
	var cX, gu, gv, lx, ly, gw, lz, gx, cY, gy, gz, gA, cZ, gB, bu, lA int32
	var lB, lC, lD, lE, gC, bv, lF, lG, ai, gD, gE, gF, gG, bw, gH, gI int32
	var gJ, gK, gL, lH, gM, aI, lI, lJ, aj, lK, c0, gN, ak, lL, lM, lN int32
	var gO, gP, lO, gQ, gR, c1, gS, gT, gU, aJ, lP, lQ, lR, lS, lT, gV int32
	var gW, gX, c2, gY, gZ, bx, by, aK, aL, aM, g0, lU, g1, g2, g3, lV int32
	var lW, bz, g4, g5, g6, g7, lX, lY, bA, g8, g9, lZ, l3, l4, l5, c3 int32
	var c4, l6, l7, l8, l9, c5, ma, mb, aN, ha, hb, mc, md, me, hc, n int32
	var o, p, bB, hd, he, hf, hg, hh, P, aO, hi, bC, hj, hk, hl, hm int32
	var hn, ho, hp, hq, mf, mg, bD, hr, hs, ht, hu, hv, al, bE, bF, mh int32
	var mi, bG, hw, hx, hy, hz, hA, hB, c6, aP, hC, bH, mj, bI, bJ, hD int32
	var hE, hF, hG, aQ, hH, hI, aR, aS, Y, Z, aa, hJ, ab, Q, R, S int32
	var r, am, ac, bK, hK, hL, hM, bL, hN, hO, hP, bM, hQ, hR, hS, hT int32
	var hU, hV, D, c7, mk, hW, hX, c8, hY, aT, hZ, c9, h0, s, bN, t int32
	var h1, ml, h2, da, mm, mn, aU, bO, h3, h4, h5, h6, h7, h8, bP, h9 int32
	var ia, ib, ic, id, ie, ig, an, bQ, bR, mo, mp, bS, ih, ii, ij, ik int32
	var il, im, T, in, bT, io, ip, iq, ir, is, it, bU, iu, iv, iw, bV int32
	var ix, iy, iz, bW, iA, iB, ao, ap, aV, E, F, aW, u, v, w, x int32
	var y, z, A, B, bX, iC, iD, bY, iE, iF, bZ, iG, iH, iI, iJ, aX int32
	var aY, aZ, a0, a1, a2, a3, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT int32
	var iU, iV, iW, iX int32
	var mq float64
	_, _, _, _, _, _, _, _, _ = j7, kg, kj, ko, k9, lc, lh, mi, mp
	q = 0
	iY = m.G0
	b = iY - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = q
	db = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[70])))
	b0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[71])))
	i0 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	aq = m.Env.X_PyDict_GetItem_KnownHash(m, iZ, b0, i0)
	a = m.M
	if aq == q {
		goto bd
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dc {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dc + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aq
	ar = aq
bf:
	df = 0
	dg = Fn4908(m, l0, ar)
	a = m.M
	if dg < df {
		b3 = df
		goto m
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dh {
		goto ag
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = di
	if di != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ag:
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dj
	i4 = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[70])))
	if dg == dj {
		goto bg
	}
	i5 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[72])))
	i6 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, dk, b2, i6)
	a = m.M
	if a4 == 0 {
		goto bh
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741824 <= dl {
		h = a4
		goto h
	}
	dL = dl
	cc = a4
bi:
	*(*int32)(unsafe.Add(a, uint32(cc))) = dL + 1
	h = cc
h:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dM
	dN = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[70])))
	cd = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[73])))
	jq = *(*int32)(unsafe.Add(a, uint32(cd)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, jp, cd, jq)
	a = m.M
	if au == dM {
		goto bj
	}
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dO {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dO + 1
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = au
	av = au
bl:
	dR = 0
	dS = Fn4916(m, l1, av)
	a = m.M
	if dS < dR {
		ch = dR
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dT {
		goto ah
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dU
	if dU != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ah:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cf
	if dS == cf {
		goto bm
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a7
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jv
	jw = m.G22
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = Fn4772(m, jx, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jy
	Fn4752(m, a7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a7
	a8 = 622
	dV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dV == a7 {
		E = cf
		F = a8
		goto b
	}
	a9 = 0
	Fn4865(m, dV, a9)
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dW {
		ap = a9
		aV = a8
		goto i
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = dX
	if dX != 0 {
		ap = a9
		aV = a8
		goto i
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	ap = a9
	aV = a8
i:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ap
	E = ap
	F = aV
b:
	aW = 0
	u = aW
	v = aW
	w = E
	x = h
	y = F
	z = aW
	A = aW
	B = aW
a:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bX == 0 {
		goto o
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iC {
		goto o
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iD
	if iD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
o:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bY == 0 {
		goto p
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iE {
		goto p
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iF
	if iF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
p:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bZ == 0 {
		goto q
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iG {
		goto q
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iH
	if iH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
q:
	iI = m.G1
	Fn4766(m, iI+31019, y, iI+922)
	a = m.M
	iJ = 0
	aX = u
	aY = v
	aZ = w
	a0 = x
	a1 = z
	a2 = A
	a3 = B
bn:
	if a0 == 0 {
		goto r
	}
	iK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < iK {
		goto r
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iL
	if iL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
r:
	if aY == 0 {
		goto s
	}
	iM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iM {
		goto s
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iN
	if iN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
s:
	if a3 == 0 {
		goto t
	}
	iO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iO {
		goto t
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iP
	if iP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
t:
	if a2 == 0 {
		goto u
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iQ {
		goto u
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iR
	if iR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
u:
	if a1 == 0 {
		goto v
	}
	iS = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < iS {
		goto v
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = iT
	if iT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
v:
	if aX == 0 {
		goto w
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iU {
		goto w
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = iV
	if iV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
w:
	if aZ == 0 {
		goto x
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < iW {
		goto x
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = iX
	if iX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
x:
	m.G0 = b + 176
	return iJ
ai:
	a6 = 0
	u = dH
	v = a6
	w = dI
	x = a6
	y = dJ
	z = dK
	A = a6
	B = a6
	goto a
c:
	dG = 0
	dH = dG
	dI = G
	dJ = H
	dK = dG
	goto ai
bg:
	ja = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[75])))
	jb = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	as = m.Env.X_PyDict_GetItem_KnownHash(m, dk, b5, jb)
	a = m.M
	if as == 0 {
		goto bo
	}
	do = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < do {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = do + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	at = as
bq:
	dr = 0
	ds = Fn4908(m, l0, at)
	a = m.M
	if ds < dr {
		dx = dr
		goto aj
	}
	dt = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dt {
		goto ak
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = du
	if du != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ak:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b7
	if ds == b7 {
		goto br
	}
	dv = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[70])))
	b8 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[76])))
	jg = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, jf, b8, jg)
	a = m.M
	if a5 == 0 {
		goto bs
	}
	dw = *(*int32)(unsafe.Add(a, uint32(a5)))
	if dw < 1073741824 {
		dL = dw
		cc = a5
		goto bi
	}
	h = a5
	goto h
bh:
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm == 0 {
		goto al
	}
	i7 = m.G16
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	i9 = m.Env.PyErr_GivenExceptionMatches(m, dm, i8)
	a = m.M
	if i9 != 0 {
		goto bt
	}
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	G = dn
	H = 615
	goto c
m:
	G = b3
	H = 614
	goto c
bd:
	dd = m.Env.PyErr_Occurred(m)
	a = m.M
	if dd == 0 {
		goto am
	}
	i1 = m.G16
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = m.Env.PyErr_GivenExceptionMatches(m, dd, i2)
	a = m.M
	if i3 != 0 {
		goto bu
	}
	de = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = de
	b3 = de
	goto m
am:
	b1 = Fn4790(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	if b1 != 0 {
		ar = b1
		goto bf
	}
	b3 = 0
	goto m
bu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
al:
	b4 = Fn4790(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	if b4 != 0 {
		h = b4
		goto h
	}
	G = 0
	H = 615
	goto c
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto al
br:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ca
	jk = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jl
	jm = m.G22
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = Fn4772(m, jn, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jo
	Fn4752(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ca
	dA = 619
	dB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if dB != 0 {
		goto bv
	}
	dC = 0
	dH = dC
	dI = dC
	dJ = dA
	dK = b7
	goto ai
bs:
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		goto an
	}
	jh = m.G16
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_GivenExceptionMatches(m, dy, ji)
	a = m.M
	if jj != 0 {
		goto bw
	}
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	G = dz
	H = 617
	goto c
aj:
	G = dx
	H = 616
	goto c
bo:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto ao
	}
	jc = m.G16
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, dp, jd)
	a = m.M
	if je != 0 {
		goto bx
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dq
	G = dq
	H = 616
	goto c
ao:
	b6 = Fn4790(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b6
	if b6 != 0 {
		at = b6
		goto bq
	}
	dx = 0
	goto aj
bx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
an:
	b9 = Fn4790(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b9
	if b9 != 0 {
		h = b9
		goto h
	}
	G = 0
	H = 617
	goto c
bw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto an
bv:
	dD = 0
	Fn4865(m, dB, dD)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(b)+172))
	dE = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < dE {
		goto ap
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = dF
	if dF != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	G = dD
	H = dA
	goto c
bm:
	jz = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[78])))
	if l2 == dY {
		goto aq
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jA = m.G28
	if dZ != jA {
		goto by
	}
	jB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ci = (jB ^ -1) & 1
ar:
	if ci == 0 {
		goto aq
	}
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jF
	jG = m.G22
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = Fn4772(m, jH, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jI
	Fn4752(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aw
	ba = 624
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d2 == aw {
		E = aw
		F = ba
		goto b
	}
	bb = 0
	Fn4865(m, d2, bb)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(b)+172))
	d3 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < d3 {
		ap = bb
		aV = ba
		goto i
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = d4
	if d4 != 0 {
		ap = bb
		aV = ba
		goto i
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	E = bb
	F = ba
	goto b
n:
	E = ch
	F = 621
	goto b
bj:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto as
	}
	jr = m.G16
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	jt = m.Env.PyErr_GivenExceptionMatches(m, dP, js)
	a = m.M
	if jt != 0 {
		goto bz
	}
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dQ
	ch = dQ
	goto n
as:
	ce = Fn4790(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ce
	if ce != 0 {
		av = ce
		goto bl
	}
	ch = 0
	goto n
bz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto as
aq:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d5
	d6 = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[70])))
	ck = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[80])))
	jK = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	ax = m.Env.X_PyDict_GetItem_KnownHash(m, jJ, ck, jK)
	a = m.M
	if ax == d5 {
		goto bA
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d7 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = d7 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ax
	I = ax
bC:
	jO = *(*int32)(unsafe.Add(a, uint32(I)+4))
	jP = m.G21
	if jO == jP {
		goto bD
	}
	ay = I
	ad = 0
	ee = b + 112 | 4
	ef = -2147483645
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad
	jQ = Fn4772(m, ay, ee, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jQ
	if ad == 0 {
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eg {
		goto y
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eh
	if eh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ej {
		goto at
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ek
	if ek != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d != 0 {
		goto bF
	}
	E = ei
	F = 628
	goto b
by:
	jC = m.G29
	if dZ == jC {
		mq = *(*float64)(unsafe.Add(a, uint32(l2)+8))
		ci = base.F64_ne(mq, float64(0))
		goto ar
	}
	d0 = 0
	jD = m.Env.PyObject_RichCompare(m, l2, dY, int32(3))
	a = m.M
	d1 = Fn4855(m, jD)
	a = m.M
	if d0 <= d1 {
		ci = d1
		goto ar
	}
	E = d0
	F = 623
	goto b
bA:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 == 0 {
		goto au
	}
	jL = m.G16
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	jN = m.Env.PyErr_GivenExceptionMatches(m, d8, jM)
	a = m.M
	if jN != 0 {
		goto bG
	}
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d9
	E = d9
	F = 628
	goto b
au:
	cl = Fn4790(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cl
	if cl != 0 {
		I = cl
		goto bC
	}
	E = 0
	F = 628
	goto b
bG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bD:
	bc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ea {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ea + 1
bH:
	eb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eb {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eb + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bd
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ec {
		goto av
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ed
	if ed != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
av:
	ay = bd
	ad = bc
	ee = b + 112
	ef = 4
	goto bE
bF:
	el = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = el
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < em {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = em + 1
bJ:
	J = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = J
	en = 630
	if J == 0 {
		aR = en
		aS = el
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eo {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eo + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = h
	jR = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[78])))
	ep = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ep {
		eq = cm
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ep + 1
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[78])))
	eq = jT
bL:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	jW = m.Env.PyObject_VectorcallMethod(m, jV, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jW
	er = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < er {
		goto aw
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = es
	if es != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	et = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < et {
		goto ax
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eu
	if eu != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ax:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ae
	be = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if be == ae {
		ab = en
		Q = ae
		R = ae
		S = ae
		r = ae
		goto e
	}
	ev = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ev {
		goto ay
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ew
	if ew != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ex {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ex + 1
bM:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ey
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	ez = m.Env.PyObject_VectorcallMethod(m, jY, b+112, int32(-2147483647), ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eA {
		az = ez
		goto bN
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eB
	if eB != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bO:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	az = jZ
bN:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eC
	if az != 0 {
		goto bP
	}
	Y = 631
	Z = 0
	aa = eC
f:
	hJ = 0
	ab = Y
	Q = Z
	R = hJ
	S = hJ
	r = aa
e:
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	bK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bK == ac {
		goto z
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hK {
		goto z
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hL
	if hL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
z:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hM
	bL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bL == hM {
		goto A
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hN {
		goto A
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hO
	if hO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
A:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hP
	bM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bM == hP {
		goto B
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hQ {
		goto B
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hR
	if hR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
B:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hS
	if r == hS {
		goto C
	}
	hT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hT {
		goto C
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hU
	if hU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	hV = *(*int32)(unsafe.Add(a, uint32(am)+92))
	D = *(*int32)(unsafe.Add(a, uint32(hV)))
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(hV))) = c7
	if D == c7 {
		goto bQ
	}
	mk = m.G5
	if D != mk {
		goto bR
	}
bQ:
	if D == 0 {
		goto D
	}
	hW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hW {
		goto D
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hX
	if hX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	h0 = 0
	s = h0
	bN = c7
	t = h0
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = s
	Fn4767(m, am, b+152, b+156, b+160)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	h1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h1 {
		h2 = d
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h1 + 1
	ml = *(*int32)(unsafe.Add(a, uint32(b)+172))
	h2 = ml
bT:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h2
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[83])))
	aU = m.Env.PyObject_VectorcallMethod(m, mn, b+112, int32(-2147483647), da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aU
	bO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bO == da {
		goto E
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < h3 {
		goto E
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = h4
	if h4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
E:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = h5
	if aU == h5 {
		goto bU
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < h6 {
		goto az
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = h7
	if h7 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
az:
	h8 = *(*int32)(unsafe.Add(a, uint32(am)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = bN
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h9
	if bP == h9 {
		goto F
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ia {
		goto F
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ib
	if ib != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
F:
	if t == 0 {
		goto G
	}
	ic = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ic {
		goto G
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = id
	if id != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	if s == 0 {
		goto H
	}
	ie = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ie {
		goto H
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ig
	if ig != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
H:
	an = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bR == 0 {
		goto aA
	}
	mo = *(*int32)(unsafe.Add(a, uint32(bR)+20))
	if mo == an {
		goto aA
	}
	mp = m.Env.PyException_SetTraceback(m, bR, an)
	a = m.M
aA:
	bS = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = bR
	if bS == 0 {
		goto I
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ih {
		goto I
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = ii
	if ii != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
I:
	if bQ == 0 {
		goto J
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ij {
		goto J
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ik
	if ik != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
J:
	if an == 0 {
		goto K
	}
	il = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < il {
		goto K
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = im
	if im != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
K:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	u = T
	v = d
	w = T
	x = h
	y = ab
	z = Q
	A = R
	B = S
	goto a
g:
	Y = aR
	Z = 0
	aa = aS
	goto f
bP:
	eD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eD {
		goto aB
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eE
	if eE != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
bV:
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eG
	j0 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	eH = m.Env.PyObject_VectorcallMethod(m, j1, b+112, int32(-2147483647), eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eI {
		bf = eH
		goto bW
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eJ
	if eJ != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bX:
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bf = j2
bW:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bg
	C = 633
	if bf == bg {
		aR = C
		aS = bg
		goto g
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+56))
	if eL == 0 {
		goto bY
	}
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+4))
	if eM != 0 {
		goto bZ
	}
bY:
	j3 = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = j3
	j4 = m.G1
	j5 = m.G12
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, j4+61493, b)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cn
	Y = C
	Z = cn
	aa = cn
	goto f
bZ:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[85])))
	i = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, bf, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	if i == 0 {
		aR = C
		aS = bg
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+172))
	eN = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eN {
		goto aC
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = eO
	if eO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	eP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ka = m.G31
	if eP == ka {
		goto b0
	}
	kb = m.G32
	if eP != kb {
		goto b1
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eQ != 2 {
		aA = eQ
		goto aD
	}
	eR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < eS {
		eT = eR
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = eS + 1
	kc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eT = kc
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cp
	bh = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < eU {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = eU + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bh
	cs = bh
aE:
	e0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e0 {
		goto aF
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e1
	if e1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	g = cs
L:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cw
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cw
	fe = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[70])))
	cx = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[80])))
	ks = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, kr, cx, ks)
	a = m.M
	if aD == cw {
		goto b4
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ff {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = ff + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aD
	bi = aD
b6:
	kw = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	kx = m.G21
	if kw == kx {
		goto b7
	}
	bj = b + 112 | 4
	bk = -2147483645
	K = 0
M:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	ky = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c = Fn4772(m, ky, bj, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	if K == 0 {
		goto N
	}
	fm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fm {
		goto N
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fn
	if fn != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fo
	cD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fp = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < fp {
		goto aG
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = fq
	if fq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if c != 0 {
		goto b8
	}
	cE = fo
aH:
	ab = 634
	Q = 0
	R = g
	S = j
	r = cE
	goto e
b9:
	e3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e3 {
		goto aI
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e4
	if e4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aI:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ct
	kk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(kk)+112))
	cv = m.T0[cu].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	if cv == ct {
		e5 = ct
		goto ca
	}
	aC = m.T0[cu].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aC
	if aC != 0 {
		goto cb
	}
	e5 = 1
ca:
	e6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e6 {
		goto aJ
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e7
	if e7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aJ:
	e8 = 0
	kl = Fn4869(m)
	a = m.M
	if kl != 0 {
		aR = C
		aS = e8
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e5
	e9 = m.G1
	if cv != 0 {
		goto cc
	}
	fa = 21920
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e9 + fa
	km = m.G22
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, e9+45284, b+96)
	a = m.M
	Y = C
	Z = 0
	aa = e8
	goto f
aK:
	e2 = 0
	Y = C
	Z = e2
	aa = e2
	goto f
b1:
	k = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if k != 0 {
		goto b9
	}
	goto aK
ce:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cr
	eY = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < eY {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = eY + 1
cf:
	aB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aB
	eZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eZ {
		cs = aB
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eZ + 1
	cs = aB
	goto aE
aD:
	if aA < 3 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	kd = m.G1
	ke = m.G22
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, kd+104371, b+64)
	a = m.M
	goto aK
b0:
	eV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if eV == 2 {
		goto ce
	}
	aA = eV
	goto aD
cg:
	cq = 0
	if aA < cq {
		aR = C
		aS = cq
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aA
	eW = m.G1
	if aA == 1 {
		goto ch
	}
	eX = 21920
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW + eX
	kh = m.G22
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, eW+45284, b+80)
	a = m.M
	Y = C
	Z = 0
	aa = cq
	goto f
ch:
	eX = 104833
	goto ci
cb:
	fb = 0
	kp = m.T0[cu].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	kq = Fn4868(m, kp, 2)
	a = m.M
	if kq < fb {
		Y = C
		Z = fb
		aa = k
		goto f
	}
	fc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fc {
		g = aC
		goto L
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fd
	if fd != 0 {
		g = aC
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = aC
	goto L
cc:
	fa = 104833
	goto cd
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cF = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kz = *(*int32)(unsafe.Add(a, uint32(cF)+92))
	cG = kz
cj:
	U = *(*int32)(unsafe.Add(a, uint32(cG)))
	if U == 0 {
		goto ck
	}
	kA = m.G5
	if U != kA {
		goto cl
	}
ck:
	fr = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if fr != 0 {
		cG = fr
		goto cj
	}
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cH
	fu = cH
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fv {
		fw = c
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fv + 1
	kC = *(*int32)(unsafe.Add(a, uint32(b)+172))
	fw = kC
cn:
	kD = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kD
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fw
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[86])))
	fx = 0
	bl = m.Env.PyObject_VectorcallMethod(m, kF, b+112, int32(-2147483646), fx)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bm == fx {
		goto O
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fy {
		goto O
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fz
	if fz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	if bl != 0 {
		goto co
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fA
	P = fA
	aO = 636
j:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hi
	bC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bC == hi {
		goto P
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hj {
		goto P
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hk
	if hk != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
P:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hl
	if P == hl {
		goto Q
	}
	hm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hm {
		goto Q
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hn
	if hn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	ho = m.G1
	Fn4766(m, ho+31019, aO, ho+922)
	a = m.M
	Fn4767(m, cF, b+168, b+172, b+164)
	a = m.M
	hp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hp {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hp + 1
cp:
	hq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hq
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bD = m.Env.PyObject_VectorcallMethod(m, mg, b+112, int32(-2147483647), hq)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hr {
		goto aL
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hs
	if hs != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	if bD != 0 {
		goto cq
	}
	aP = 644
cr:
	hC = *(*int32)(unsafe.Add(a, uint32(cF)+92))
	bH = *(*int32)(unsafe.Add(a, uint32(hC)))
	mj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(hC))) = mj
	bI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bH == 0 {
		goto R
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hD {
		goto R
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hE
	if hE != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
R:
	if bJ == 0 {
		goto S
	}
	hF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hF {
		goto S
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hG
	if hG != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
S:
	aQ = 0
	if bI == aQ {
		ab = aP
		Q = c
		R = g
		S = j
		r = aQ
		goto e
	}
	hH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hH {
		ab = aP
		Q = c
		R = g
		S = j
		r = aQ
		goto e
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = hI
	if hI != 0 {
		ab = aP
		Q = c
		R = g
		S = j
		r = aQ
		goto e
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	ab = aP
	Q = c
	R = g
	S = j
	r = aQ
	goto e
b4:
	fg = m.Env.PyErr_Occurred(m)
	a = m.M
	if fg == 0 {
		goto aM
	}
	kt = m.G16
	ku = *(*int32)(unsafe.Add(a, uint32(kt)))
	kv = m.Env.PyErr_GivenExceptionMatches(m, fg, ku)
	a = m.M
	if kv != 0 {
		goto cs
	}
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fh
	cE = fh
	goto aH
aM:
	cy = Fn4790(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cy
	if cy != 0 {
		bi = cy
		goto b6
	}
	cE = 0
	goto aH
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aM
b7:
	af = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = af
	cz = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fi {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = fi + 1
ct:
	fj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fj {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fj + 1
cu:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cz
	cB = 4
	cC = b + 112
	fk = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < fk {
		bj = cC
		bk = cB
		K = af
		goto M
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = fl
	if fl != 0 {
		bj = cC
		bk = cB
		K = af
		goto M
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	bj = cC
	bk = cB
	K = af
	goto M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	fs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fs {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = fs + 1
cv:
	cI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cI
	ft = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ft {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = ft + 1
cw:
	kB = m.Env.PyException_GetTraceback(m, U)
	a = m.M
	fu = kB
	goto cm
co:
	fB = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fB {
		goto aN
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fC
	if fC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	ag = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kG = *(*int32)(unsafe.Add(a, uint32(ag)+92))
	cJ = kG
cx:
	V = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if V == 0 {
		goto cy
	}
	kH = m.G5
	if V != kH {
		goto cz
	}
cy:
	fD = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if fD != 0 {
		cJ = fD
		goto cx
	}
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	cM = cK
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fG + 1
cB:
	L = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = L
	if L == 0 {
		goto aO
	}
	fH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fH {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fH + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = j
	fI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fI {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fI + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kJ
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[87])))
	fJ = 0
	aE = m.Env.PyObject_VectorcallMethod(m, kL, b+112, int32(-2147483646), fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aE
	bn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bn == fJ {
		goto T
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fK {
		goto T
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fL
	if fL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fM {
		goto aP
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fN
	if fN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	if aE == 0 {
		goto aO
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fO {
		goto aQ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fP
	if fP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aQ:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bo
	kM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4752(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	kN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4752(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	Fn4752(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bo
cE:
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fV + 1
cF:
	kY = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cN = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[86])))
	bq = m.Env.PyObject_VectorcallMethod(m, k0, b+112, int32(-2147483646), cN)
	a = m.M
	Fn4752(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	if bq != 0 {
		goto cG
	}
	n = 0
	o = cN
	p = 641
d:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bB == 0 {
		goto U
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hd {
		goto U
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = he
	if he != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
U:
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = hf
	if o == hf {
		P = n
		aO = p
		goto j
	}
	hg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hg {
		P = n
		aO = p
		goto j
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hh
	if hh != 0 {
		P = n
		aO = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	P = n
	aO = p
	goto j
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = V
	fE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fE {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fE + 1
cH:
	cL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cL
	fF = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < fF {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = fF + 1
cI:
	kI = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	cM = kI
	goto cA
cJ:
	mc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	md = *(*int32)(unsafe.Add(a, uint32(b)+144))
	me = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4768(m, ag, mc, md, me)
	a = m.M
	hc = 0
	n = hc
	o = hc
	p = 638
	goto d
aO:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn4752(m, kO)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	Fn4752(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	Fn4752(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	Fn4752(m, N)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if fQ == N {
		fR = N
		goto cK
	}
	kP = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fR = kP
cK:
	kQ = m.G61
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.G71
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = Fn4861(m, fR, kT, kR)
	a = m.M
	if kU == 0 {
		goto cJ
	}
	bp = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+88)) = fS
	if bp == fS {
		goto V
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fT {
		goto V
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fU
	if fU != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
V:
	kV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+144))
	kX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4768(m, ag, kV, kW, kX)
	a = m.M
	goto cE
cG:
	fW = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fW {
		goto aR
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = fX
	if fX != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aR:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = br
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fY + 1
cL:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	k1 = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[88])))
	f = m.Env.PyObject_VectorcallMethod(m, k2, b+112, int32(-2147483647), cO)
	a = m.M
	Fn4752(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cO
	W = 642
	if f == 0 {
		n = br
		o = 0
		p = W
		goto d
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k3 = m.G31
	if fZ == k3 {
		goto cM
	}
	k4 = m.G32
	if fZ != k4 {
		goto cN
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f0 != 2 {
		aF = f0
		goto aS
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < f2 {
		f3 = f1
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = f2 + 1
	k5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	f3 = k5
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bs
	cP = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < f4 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = f4 + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cP
	cS = bs
aT:
	ga = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ga {
		goto aU
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gb
	if gb != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	e = cS
W:
	X = *(*int32)(unsafe.Add(a, uint32(b)+172))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bt
	lk = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn4752(m, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bt
	ll = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4752(m, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bt
	lm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4752(m, lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	gn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gn {
		gp = d
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gn + 1
	ln = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gp = ln
cQ:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gp
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[83])))
	aH = m.Env.PyObject_VectorcallMethod(m, lp, b+112, int32(-2147483647), cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	lq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn4752(m, lq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	if aH != 0 {
		goto cR
	}
	u = e
	v = d
	w = X
	x = h
	y = 647
	z = c
	A = g
	B = j
	goto a
cN:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if l == 0 {
		n = br
		o = f
		p = W
		goto d
	}
	gc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gc {
		goto aV
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gd
	if gd != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aV:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cT
	ld = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(ld)+112))
	ah = m.T0[cU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	if ah == cT {
		gf = cT
		goto cS
	}
	ge = m.T0[cU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ge
	if ge != 0 {
		goto cT
	}
	gf = 1
cS:
	gg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gg {
		goto aW
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gh
	if gh != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aW:
	le = Fn4869(m)
	a = m.M
	if le != 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	gi = m.G1
	if ah != 0 {
		goto cV
	}
	gj = 21920
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gi + gj
	lf = m.G22
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, gi+45284, b+48)
	a = m.M
cU:
	n = 0
	o = 0
	p = W
	goto d
cX:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	f8 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f8 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = f8 + 1
cY:
	cR = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cR
	f9 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < f9 {
		cS = aG
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = f9 + 1
	cS = aG
	goto aT
aS:
	if aF < 3 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	k6 = m.G1
	k7 = m.G22
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, k6+104371, b+16)
	a = m.M
	n = br
	o = f
	p = W
	goto d
cM:
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if f5 == 2 {
		goto cX
	}
	aF = f5
	goto aS
cZ:
	cQ = 0
	if aF < cQ {
		n = cQ
		o = f
		p = W
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aF
	f6 = m.G1
	if aF == 1 {
		goto c0
	}
	f7 = 21920
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f6 + f7
	la = m.G22
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, f6+45284, b+32)
	a = m.M
	n = cQ
	o = f
	p = W
	goto d
c0:
	f7 = 104833
	goto c1
cT:
	gk = 0
	li = m.T0[cU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	lj = Fn4868(m, li, 2)
	a = m.M
	if gk <= lj {
		goto c2
	}
	n = l
	o = gk
	p = W
	goto d
cV:
	gj = 104833
	goto cW
c2:
	gl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gl {
		e = ah
		goto W
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gm
	if gm != 0 {
		e = ah
		goto W
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = ah
	goto W
cR:
	gq = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gq {
		goto aX
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gr
	if gr != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aX:
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[89])))
	O = Fn4769(m, ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	cW = 655
	if O == 0 {
		u = e
		v = d
		w = X
		x = h
		y = cW
		z = c
		A = g
		B = j
		goto a
	}
	lt = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[90])))
	lu = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gt == 0 {
		goto c3
	}
	lv = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, O, gs)
	a = m.M
	cX = lv
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cX
	if cX == 0 {
		u = e
		v = d
		w = X
		x = h
		y = cW
		z = c
		A = g
		B = j
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gu {
		goto aY
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gv
	if gv != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aY:
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[91])))
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gw
	lz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gx = Fn4917(m, lz, ly)
	a = m.M
	if gx < gw {
		u = e
		v = d
		w = X
		x = h
		y = cW
		z = c
		A = g
		B = j
		goto a
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gy = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < gy {
		goto aZ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = gz
	if gz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aZ:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gA
	if gx == gA {
		goto a0
	}
	cZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4764(m, cZ, b+148, b+144, b+140)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e
	gB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gB {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gB + 1
c5:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[84])))
	lC = m.Env.PyObject_VectorcallMethod(m, lB, b+112, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lC
	Fn4752(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
	lD = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if lD != 0 {
		goto c6
	}
	lE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aK = bu
	aL = lE
	aM = 658
k:
	Fn4752(m, aK)
	a = m.M
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g0
	Fn4752(m, aL)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn4752(m, lU)
	a = m.M
	Fn4752(m, g0)
	a = m.M
	g1 = m.G1
	Fn4766(m, g1+31019, aM, g1+922)
	a = m.M
	Fn4767(m, cZ, b+172, b+164, b+168)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g2 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g2 + 1
c7:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g3
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[83])))
	bz = m.Env.PyObject_VectorcallMethod(m, lW, b+112, int32(-2147483647), g3)
	a = m.M
	Fn4752(m, e)
	a = m.M
	if bz != 0 {
		goto c8
	}
	c4 = 665
a1:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4768(m, cZ, l6, l7, l8)
	a = m.M
	u = e
	v = d
	w = X
	x = h
	y = c4
	z = c
	A = g
	B = j
	goto a
c3:
	lw = m.Env.PyObject_GetAttr(m, O, gs)
	a = m.M
	cX = lw
	goto c4
a0:
	aN = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aN
	if aN != 0 {
		goto c9
	}
	u = e
	v = d
	w = X
	x = h
	y = 669
	z = c
	A = g
	B = j
	goto a
da:
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4752(m, l9)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c5
	ma = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4752(m, ma)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c5
	mb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4752(m, mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c5
	goto a0
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	gC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gC {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gC + 1
db:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[92])))
	ai = m.Env.PyObject_VectorcallMethod(m, lG, b+112, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ai
	Fn4752(m, c)
	a = m.M
	gD = 658
	gE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ai == bv {
		aK = gE
		aL = bv
		aM = gD
		goto k
	}
	gF = 0
	gG = Fn4916(m, gE, ai)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gG < gF {
		aK = bw
		aL = gF
		aM = gD
		goto k
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gH {
		goto a2
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gI
	if gI != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	gJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gJ {
		goto a3
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gK
	if gK != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a3:
	if gG != 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	gL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gL {
		gM = c
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gL + 1
	lH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gM = lH
dc:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gM
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[84])))
	aj = m.Env.PyObject_VectorcallMethod(m, lJ, b+112, int32(-2147483647), aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aj
	lK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn4752(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aI
	c0 = 659
	if aj == aI {
		bx = aI
		by = c0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	gN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gN {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = gN + 1
dd:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[92])))
	lN = m.Env.PyObject_VectorcallMethod(m, lM, b+112, int32(-2147483647), ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lN
	Fn4752(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	gO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gO == ak {
		bx = ak
		by = c0
		goto l
	}
	gP = Fn4916(m, aj, gO)
	a = m.M
	if -1 < gP {
		goto de
	}
	lO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aK = lO
	aL = ak
	aM = c0
	goto k
l:
	aK = 0
	aL = bx
	aM = by
	goto k
a4:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lQ
	lR = m.G72
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = Fn4772(m, lS, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lT
	Fn4752(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	gV = 661
	gW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gW == aJ {
		bx = aJ
		by = gV
		goto l
	}
	gX = 0
	Fn4865(m, gW, gX)
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < gY {
		goto a5
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = gZ
	if gZ != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bx = gX
	by = gV
	goto l
de:
	gQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gQ {
		goto a6
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gR
	if gR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gS = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gS {
		goto a7
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = gT
	if gT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
a7:
	gU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gU
	if gP == gU {
		goto da
	}
	goto a4
c8:
	g4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < g4 {
		goto a8
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = g5
	if g5 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a8:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g6 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g6 + 1
df:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g7
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[83])))
	bA = m.Env.PyObject_VectorcallMethod(m, lY, b+112, int32(-2147483647), g7)
	a = m.M
	Fn4752(m, c)
	a = m.M
	if bA == 0 {
		c4 = 666
		goto a1
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < g8 {
		goto a9
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = g9
	if g9 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a9:
	lZ = m.Env.PyThreadState_Get(m)
	a = m.M
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn4843(m, lZ, l3, l4, l5)
	a = m.M
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c3
	c4 = 667
	goto a1
c9:
	ha = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ha {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ha + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = e
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hb {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hb + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(aN)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	iJ = aN
	aX = e
	aY = d
	aZ = X
	a0 = h
	a1 = c
	a2 = g
	a3 = j
	goto bn
cq:
	ht = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ht {
		goto ba
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hu
	if hu != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ba:
	hv = m.Env.PyThreadState_Get(m)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bF == 0 {
		goto bb
	}
	mh = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if mh == al {
		goto bb
	}
	mi = m.Env.PyException_SetTraceback(m, bF, al)
	a = m.M
bb:
	bG = *(*int32)(unsafe.Add(a, uint32(hv)+88))
	*(*int32)(unsafe.Add(a, uint32(hv)+88)) = bF
	if bG == 0 {
		goto X
	}
	hw = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < hw {
		goto X
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = hx
	if hx != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
X:
	if bE == 0 {
		goto Y
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hy {
		goto Y
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hz
	if hz != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
Y:
	if al == 0 {
		goto Z
	}
	hA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hA {
		goto Z
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hB
	if hB != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
Z:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c6
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c6
	aP = 645
	goto cr
bR:
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < hY {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = hY + 1
di:
	aT = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if aT != 0 {
		goto dj
	}
	c9 = 0
bc:
	s = c9
	bN = D
	t = c8
	goto bS
dj:
	hZ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hZ {
		c9 = aT
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = hZ + 1
	c9 = aT
	goto bc
bU:
	in = *(*int32)(unsafe.Add(a, uint32(am)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(in))) = bN
	if bT == 0 {
		goto aa
	}
	io = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < io {
		goto aa
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = ip
	if ip != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aa:
	if t == 0 {
		goto ab
	}
	iq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < iq {
		goto ab
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ir
	if ir != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ab:
	if s == 0 {
		goto ac
	}
	is = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < is {
		goto ac
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = it
	if it != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ac:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bU == 0 {
		goto ad
	}
	iu = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iu {
		goto ad
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iv
	if iv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ad:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iw
	bV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bV == iw {
		goto ae
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ix {
		goto ae
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iy
	if iy != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ae:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iz
	bW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bW == iz {
		goto af
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iA {
		goto af
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iB
	if iB != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
af:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ao
	u = ao
	v = d
	w = ao
	x = h
	y = 647
	z = Q
	A = R
	B = S
	goto a
}
func Fn8408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d0, kt, b, c, bQ, ku, kv, d1, kw, kx, ky, d2, kz, cx, kA, a3 int32
	var d3, d4, kB, kC, kD, d5, d6, cy, kE, kF, d7, d8, d9, ea, kG, kH int32
	var eb, ec, ed, ee, cz, kI, kJ, ef, kK, kL, Q, kM, kN, cA, cB, eg int32
	var eh, ei, ej, a4, aS, ek, el, kO, kP, em, en, eo, ep, eq, R, er int32
	var kQ, bR, kR, es, kS, et, kT, kU, S, eu, kV, kW, ev, kX, kY, kZ int32
	var aT, cC, ew, ex, k0, k1, k2, k3, k4, n, ey, ez, eA, eB, eC, k5 int32
	var k6, eD, eE, bS, eF, k7, eG, cD, eH, eI, a5, k8, k9, la, lb, cE int32
	var eJ, eK, eL, lc, ld, le, bT, eM, cF, eN, eO, cG, eP, a6, a7, eQ int32
	var eR, z, eS, eT, lf, cH, W, a8, eU, lg, lh, eV, eW, eX, eY, eZ int32
	var a9, ba, li, lj, I, lk, e0, cI, ll, e1, lm, ln, x, e2, lo, lp int32
	var lq, e3, e4, e5, cJ, lr, bU, cK, e6, X, ls, lt, cL, cM, e7, e8 int32
	var e9, fa, bV, aU, fb, fc, lu, ak, fd, fe, ff, fg, fh, fi, fj, fk int32
	var cN, fl, fm, fn, al, cO, lv, fo, lw, lx, ly, lz, lA, lB, lC, lD int32
	var lE, lF, lG, lH, bb, aV, lI, lJ, aW, fp, fq, lK, fr, lL, lM, lN int32
	var fs, ft, aX, lO, lP, fu, fv, am, lQ, fw, lR, lS, lT, fx, fy, cP int32
	var fz, lU, T, J, cQ, fA, fB, lV, lW, lX, cR, fC, lY, lZ, l3, l4 int32
	var fD, cS, l5, fE, l6, l7, an, fF, l8, l9, ma, fG, fH, mb, mc, cT int32
	var cU, fI, fJ, fK, fL, fM, cV, bc, fN, bd, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, cW, fW, fX, md, me, cX, fY, mf, K, U, fZ, f0, mg, mh int32
	var mi, f1, f2, mj, mk, ml, f3, mm, mn, mo, mp, mq, mr, cY, cZ, f4 int32
	var f5, f6, f7, f8, c0, f9, be, bf, ga, gb, gc, gd, ge, gf, gg, gh int32
	var c1, gi, gj, bg, gk, ms, mt, gl, gm, bW, mu, gn, gp, c2, c3, c4 int32
	var bX, d, L, bY, gq, bh, E, mv, mw, gr, mx, c5, gs, c6, gt, c7 int32
	var gu, c8, gv, o, c9, gw, my, mz, gx, gy, bZ, gz, mA, gA, da, gB int32
	var gC, mB, mC, mD, gD, bi, mE, mF, mG, mH, db, gE, gF, gG, mI, mJ int32
	var mK, b0, gH, dc, gI, gJ, dd, gK, bj, bk, gL, gM, A, gN, gO, mL int32
	var de, ao, bl, gP, mM, mN, gQ, gR, gS, gT, gU, bm, bn, b1, gV, gW int32
	var b2, gX, gY, df, gZ, mO, y, bo, B, g0, g1, g2, mP, mQ, mR, dg int32
	var g3, mS, Y, mT, mU, bp, bq, g4, g5, dh, di, g6, g7, Z, ap, b3 int32
	var b4, mV, mW, aY, g8, g9, ha, hb, mX, mY, mZ, hc, hd, he, m0, m1 int32
	var m2, m3, m4, m5, br, bs, hf, hg, dj, dk, hh, hi, aa, aq, b5, b6 int32
	var bt, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, b7, hu, hv, dl int32
	var hw, hx, aZ, hy, m6, m7, m8, dm, bu, hz, hA, hB, hC, hD, hE, b8 int32
	var hF, hG, dn, hH, hI, hJ, m9, na, hK, V, hL, do, hM, nb, nc, N int32
	var nd, hN, dp, ne, hO, nf, ng, F, hP, hQ, hR, nh, hS, hT, b9, dq int32
	var hU, ar, hV, hW, ni, nj, bv, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var ca, h6, h7, nk, nl, bw, nm, nn, no, np, h8, h9, ia, nq, ib, dr int32
	var nr, ic, ns, nt, v, ds, nu, id, ie, nv, nw, nx, ny, nz, nA, nB int32
	var nC, nD, nE, nF, cb, ig, nG, dt, cc, ih, O, ii, nH, nI, nJ, ij int32
	var bx, ik, il, im, nK, nL, by, in, io, cd, bz, ip, iq, du, dv, nM int32
	var ir, a0, nN, is, it, iu, dw, iv, iw, dx, ix, nO, C, G, iy, dy int32
	var iz, nP, nQ, nR, iA, nS, nT, nU, nV, iB, nW, nX, nY, nZ, n0, n1 int32
	var bA, bB, iC, iD, dz, dA, iE, iF, ab, ce, as, cf, bC, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, cg, iR, iS, dB, iT, iU, iV, dC int32
	var iW, n2, D, ch, H, iX, iY, iZ, n3, n4, n5, i0, i1, n6, n7, n8 int32
	var i2, n9, oa, ob, oc, od, oe, bD, bE, i3, i4, dD, dE, i5, i6, ci int32
	var ac, at, cj, bF, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ck int32
	var ji, jj, dF, jk, jl, jm, jn, dG, jo, of, u, cl, w, dH, cm, jp int32
	var og, oh, oi, au, dI, oj, jq, ok, ol, om, on, oo, op, oq, or, os int32
	var ot, ou, ov, bG, ad, ow, jr, ox, js, a1, jt, ju, a2, jv, jw, jx int32
	var jy, oy, oz, oA, jz, jA, jB, oB, oC, oD, oE, oF, oG, dJ, dK, jC int32
	var jD, jE, jF, jG, jH, bH, dL, bI, jI, jJ, jK, jL, jM, jN, jO, jP int32
	var dM, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, oH, j0, j1, oI, oJ int32
	var oK, av, aw, ax, ay, cn, j2, j3, j4, j5, oL, dN, dO, dP, dQ, dR int32
	var dS, j6, j7, j8, j9, dT, oM, ka, kb, oN, oO, oP, co, cp, cq, kc int32
	var cr, cs, ct, cu, cv, kd, bJ, bK, bL, bM, bN, az, bO, ke, kf, dU int32
	var dV, dW, dX, dY, dZ, aA, aB, aC, aD, aE, aF, kg, kh, p, q, r int32
	var s, t, aG, aH, aI, aJ, aK, ki, kj, e, f, g, h, aL, aM, aN int32
	var aO, aP, aQ, aR, kk, kl, ae, af, ag, ah, ai, aj, km, kn, ko, kp int32
	var i, k, j, l, oQ, kq, bP, cw, P, oR, kr, ks int32
	_, _, _, _, _, _ = lb, le, mH, mK, oK, oP
	d0 = 0
	kt = m.G0
	b = kt - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d0
	bQ = b + 100
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ku {
	case 0:
		goto bw
	case 1:
		goto bx
	case 2:
		goto by
	case 3:
		goto bz
	case 4:
		goto bA
	case 5:
		goto bB
	case 6:
		goto bC
	case 7:
		goto bD
	case 8:
		goto bE
	default:
		kr = b
		ks = d0
	}
bF:
	m.G0 = kr + 128
	return ks
d:
	oR = *(*int32)(unsafe.Add(a, uint32(P)+124))
	kr = P
	ks = oR
	goto bF
m:
	*(*int32)(unsafe.Add(a, uint32(bP)+56)) = -1
	Fn8118(m, bP)
	a = m.M
	P = cw
	goto d
b:
	oQ = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if oQ == 0 {
		bP = i
		cw = j
		goto m
	}
	Fn8346(m, 0)
	a = m.M
	kq = m.G1
	Fn8105(m, kq+20756, l, kq+1715)
	a = m.M
	bP = i
	cw = j
	goto m
g:
	if ah == 0 {
		goto u
	}
	km = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < km {
		goto u
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kn
	if kn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	if aj == 0 {
		i = ae
		k = af
		j = ag
		l = ai
		goto b
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ko {
		i = ae
		k = af
		j = ag
		l = ai
		goto b
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kp
	if kp != 0 {
		i = ae
		k = af
		j = ag
		l = ai
		goto b
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	i = ae
	k = af
	j = ag
	l = ai
	goto b
h:
	kk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kk {
		ae = aL
		af = aM
		ag = aN
		ah = aO
		ai = aP
		aj = aR
		goto g
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kl
	if kl != 0 {
		ae = aL
		af = aM
		ag = aN
		ah = aO
		ai = aP
		aj = aR
		goto g
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ae = aL
	af = aM
	ag = aN
	ah = aO
	ai = aP
	aj = aR
	goto g
a:
	if g == 0 {
		ae = l0
		af = l1
		ag = b
		ah = e
		ai = f
		aj = h
		goto g
	}
	aL = l0
	aM = l1
	aN = b
	aO = e
	aP = f
	aQ = g
	aR = h
	goto h
i:
	ki = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ki {
		e = aG
		f = aH
		g = aJ
		h = aK
		goto a
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kj
	if kj != 0 {
		e = aG
		f = aH
		g = aJ
		h = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	e = aG
	f = aH
	g = aJ
	h = aK
	goto a
c:
	if r == 0 {
		e = p
		f = q
		g = s
		h = t
		goto a
	}
	aG = p
	aH = q
	aI = r
	aJ = s
	aK = t
	goto i
j:
	kg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kg {
		p = aA
		q = aB
		r = aC
		s = aD
		t = aF
		goto c
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kh
	if kh != 0 {
		p = aA
		q = aB
		r = aC
		s = aD
		t = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	p = aA
	q = aB
	r = aC
	s = aD
	t = aF
	goto c
V:
	if dY == 0 {
		p = dU
		q = dV
		r = dW
		s = dX
		t = dZ
		goto c
	}
	aA = dU
	aB = dV
	aC = dW
	aD = dX
	aE = dY
	aF = dZ
	goto j
k:
	ke = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ke {
		goto W
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kf
	if kf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
W:
	dU = bO
	dV = bK
	dW = bL
	dX = bM
	dY = bJ
	dZ = bN
	goto V
n:
	kd = 0
	bJ = cr
	bK = cs
	bL = ct
	bM = cu
	bN = kd
	az = cv
	bO = kd
	goto k
o:
	kc = 0
	cr = co
	cs = cp
	ct = kc
	cu = kc
	cv = cq
	goto n
X:
	j7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < j7 {
		goto Y
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j8
	if j8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	j9 = 508
	dT = 0
	oM = Fn8323(m)
	a = m.M
	if oM == dT {
		goto bG
	}
	e = dT
	f = j9
	g = W
	h = 0
	goto a
v:
	dU = dQ
	dV = 514
	dW = dR
	dX = dS
	dY = T
	dZ = 0
	goto V
w:
	dQ = J
	dR = dP
	dS = 0
	goto v
x:
	dO = 0
	bJ = dN
	bK = 516
	bL = dO
	bM = dO
	bN = dO
	az = U
	bO = K
	goto k
e:
	j4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < j5 {
		bP = l0
		cw = b
		goto m
	}
	oL = m.G5
	*(*int32)(unsafe.Add(a, uint32(oL))) = j5 + 1
	bP = l0
	cw = b
	goto m
Z:
	j3 = 0
	e = j3
	f = j2
	g = d
	h = j3
	goto a
f:
	cn = 0
	if ay == cn {
		p = cn
		q = av
		r = aw
		s = d
		t = ax
		goto c
	}
	bJ = cn
	bK = av
	bL = aw
	bM = d
	bN = ax
	az = ay
	bO = cn
	goto k
aa:
	jY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jY {
		goto ab
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jZ
	if jZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	oH = Fn8323(m)
	a = m.M
	if oH != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jX
	j0 = m.G1
	if ao != 0 {
		goto bI
	}
	j1 = 21920
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j0 + j1
	oI = m.G22
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_Format(m, oJ, j0+45284, b+32)
	a = m.M
bH:
	av = 518
	aw = 0
	ax = 0
	ay = ao
	goto f
ac:
	jW = 0
	aG = jW
	aH = jT
	aI = jU
	aJ = jV
	aK = jW
	goto i
ad:
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
	goto e
p:
	gq = l2
	bh = bX
	E = bY
q:
	switch bh {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2:
		goto bM
	default:
	}
	nl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gq
	Fn8067(m, nl)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nm = m.G9
	if bw == nm {
		goto ae
	}
	nn = m.G10
	if bw == nn {
		goto ae
	}
	no = m.G5
	if bw != no {
		goto bN
	}
ae:
	np = m.G9
	ia = base.B2i32(bw == np)
bO:
	if ia != 0 {
		goto bP
	}
	nq = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[94])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nr = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if ic == 0 {
		goto bQ
	}
	ns = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, dr, ib)
	a = m.M
	v = ns
bR:
	if v != 0 {
		goto bS
	}
	j2 = 524
	goto Z
y:
	bX = 0
	d = c2
	L = c3
	bY = c4
	goto p
bT:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gk = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ms = m.G32
	if gk == ms {
		goto bU
	}
	mt = m.G31
	if gk != mt {
		goto bV
	}
bU:
	gl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gl {
		gm = 0
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gl + 1
	gm = 0
bW:
	c2 = bg
	c3 = gm
	c4 = 0
	goto y
bX:
	fZ = 0
	f0 = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[95])))
	mh = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[96])))
	mi = m.Env.PyDict_SetItem(m, U, mg, mh)
	a = m.M
	if mi < fZ {
		dN = fZ
		goto x
	}
	f1 = 0
	f2 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[97])))
	mk = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[98])))
	ml = m.Env.PyDict_SetItem(m, U, mj, mk)
	a = m.M
	if ml < f1 {
		dN = f1
		goto x
	}
	f3 = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[99])))
	mo = m.G10
	mp = m.Env.PyDict_SetItem(m, U, mn, mo)
	a = m.M
	if mp < f3 {
		dN = f3
		goto x
	}
	mq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mr = m.G21
	if mq == mr {
		goto bY
	}
	f8 = b + 100
	c0 = 0
	f9 = -2147483647
	be = K
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bf = Fn8096(m, be, f8, f9)
	a = m.M
	Fn8067(m, c0)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ga {
		goto af
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gb
	if gb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	gc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gc {
		goto ag
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gd
	if gd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ag:
	ge = 516
	if bf == 0 {
		i = l0
		k = l1
		j = b
		l = ge
		goto b
	}
	gf = Fn8345(m, l0, bf, b+124)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gg {
		goto ah
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gh
	if gh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ah:
	if gf == 1 {
		goto b0
	}
	if gf != 0 {
		i = l0
		k = l1
		j = b
		l = ge
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gi = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gi {
		goto e
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = gj
	if gj == 0 {
		jS = c1
		goto ad
	}
	goto e
b1:
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = b
	goto d
ai:
	md = *(*int32)(unsafe.Add(a, uint32(c)+24))
	me = m.G5
	if md != me {
		goto bT
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fY {
		K = cX
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fY + 1
	mf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	K = mf
b2:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U != 0 {
		goto bX
	}
	ae = l0
	af = l1
	ag = b
	ah = K
	ai = 516
	aj = 0
	goto g
z:
	kM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kN = m.G21
	if kM == kN {
		goto b3
	}
	a4 = Q
	aS = 0
	ek = b + 100
	el = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kP
	em = Fn8096(m, a4, ek, el)
	a = m.M
	if aS == 0 {
		goto A
	}
	en = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < en {
		goto A
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eo
	if eo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
A:
	ep = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ep {
		goto aj
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eq
	if eq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aj:
	if em != 0 {
		goto b5
	}
	i = l0
	k = l1
	j = b
	l = 507
	goto b
ak:
	kK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bX = 2
	d = ef
	L = kK
	bY = kL
	goto p
al:
	bX = 3
	d = d9
	L = kH
	bY = kG
	goto p
b6:
	bX = 1
	d = d6
	L = kE
	bY = kF
	goto p
bE:
	if l2 != 0 {
		goto e
	}
	i = l0
	k = l1
	j = b
	l = 528
	goto b
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cz
	if l2 == cz {
		goto b7
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	c2 = ee
	c3 = kI
	c4 = kJ
	goto y
bC:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ed
	if l2 != 0 {
		ef = ec
		goto ak
	}
	e = ed
	f = 526
	g = ec
	h = 0
	goto a
bB:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ea
	if l2 != 0 {
		goto b8
	}
	e = ea
	f = 522
	g = d9
	h = 0
	goto a
bA:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d8
	if l2 != 0 {
		ef = d7
		goto ak
	}
	e = d8
	f = 520
	g = d7
	h = 0
	goto a
bz:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cy
	if l2 == cy {
		goto b9
	}
	kE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	goto b6
by:
	if l2 != 0 {
		goto e
	}
	i = l0
	k = l1
	j = b
	l = 516
	goto b
bx:
	if l2 != 0 {
		goto ai
	}
	i = l0
	k = l1
	j = b
	l = 514
	goto b
bw:
	kv = m.G5
	if l2 == kv {
		goto ca
	}
	d1 = 499
	if l2 == 0 {
		i = l0
		k = l1
		j = b
		l = d1
		goto b
	}
	kw = m.G1
	kx = m.G12
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	m.Env.PyErr_SetString(m, ky, kw+57674)
	a = m.M
	i = l0
	k = l1
	j = b
	l = d1
	goto b
ca:
	d2 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[101])))
	cx = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[102])))
	kA = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, kz, cx, kA)
	a = m.M
	if a3 == 0 {
		goto cb
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d3 {
		Q = a3
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = d3 + 1
	Q = a3
	goto z
cb:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto am
	}
	kB = m.G16
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_GivenExceptionMatches(m, d4, kC)
	a = m.M
	if kD != 0 {
		goto cc
	}
	i = l0
	k = l1
	j = b
	l = 507
	goto b
am:
	d5 = Fn8112(m, cx)
	a = m.M
	if d5 != 0 {
		Q = d5
		goto z
	}
	i = l0
	k = l1
	j = b
	l = 507
	goto b
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
b9:
	e = cy
	f = 519
	g = d6
	h = 0
	goto a
b8:
	kG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eb + 1
	goto al
b7:
	e = cz
	f = 527
	g = ee
	h = 0
	goto a
b3:
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eg {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eg + 1
cd:
	eh = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eh {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eh + 1
ce:
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto an
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	a4 = cA
	aS = cB
	ek = b + 96
	el = 2
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = em
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	er = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < er {
		bR = R
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = er + 1
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bR = kQ
cf:
	kR = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[103])))
	kS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	et = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if et == 0 {
		goto cg
	}
	kT = m.T0[et].(func(*base.Module, int32, int32) int32)(m, bR, es)
	a = m.M
	S = kT
ch:
	if S != 0 {
		goto ci
	}
	jT = 509
	jU = R
	jV = 0
	goto ac
cg:
	kU = m.Env.PyObject_GetAttr(m, bR, es)
	a = m.M
	S = kU
	goto ch
ci:
	eu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kV = m.G11
	kW = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[104])))
	if eu == kV {
		goto cj
	}
	kX = m.G33
	if eu != kX {
		goto ck
	}
cj:
	kY = Fn8344(m, S, ev)
	a = m.M
	aT = kY
cl:
	if aT != 0 {
		goto cm
	}
	cC = 0
	aA = cC
	aB = 509
	aC = R
	aD = cC
	aE = S
	aF = cC
	goto j
ck:
	kZ = m.Env.PyObject_GetItem(m, S, ev)
	a = m.M
	aT = kZ
	goto cl
cm:
	ew = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ew {
		goto ao
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ex
	if ex != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	n = m.Env.PyObject_VectorcallMethod(m, k4, b+96, int32(-2147483643), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ey {
		goto ap
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ez
	if ez != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	eA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eA {
		goto aq
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eB
	if eB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aq:
	if n == 0 {
		i = l0
		k = l1
		j = b
		l = 508
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k5 = m.G31
	if eC == k5 {
		goto cn
	}
	k6 = m.G32
	if eC != k6 {
		goto co
	}
	eD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eD != 2 {
		a5 = eD
		goto ar
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eF {
		eG = eE
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eF + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eG = k7
cp:
	cD = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(cD)))
	if eH <= 1073741823 {
		eO = eH
		cG = cD
		eP = bS
		goto as
	}
	a6 = cD
	a7 = bS
at:
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		a9 = a6
		ba = a7
		goto r
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eR
	if eR == 0 {
		eX = a6
		eY = a7
		eZ = n
		goto au
	}
	a9 = a6
	ba = a7
r:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[106])))
	I = Fn8098(m, lj)
	a = m.M
	if I != 0 {
		goto cq
	}
	i = l0
	k = l1
	j = b
	l = 511
	goto b
au:
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	a9 = eX
	ba = eY
	goto r
cr:
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eS {
		goto av
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eT
	if eT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	lf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(lf)+112))
	W = m.T0[cH].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if W != 0 {
		goto cs
	}
	j6 = 0
	goto X
aw:
	co = 0
	cp = 508
	cq = n
	goto o
co:
	z = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if z != 0 {
		goto cr
	}
	goto aw
as:
	*(*int32)(unsafe.Add(a, uint32(cG))) = eO + 1
	a6 = cG
	a7 = eP
	goto at
ct:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eM {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eM + 1
cu:
	cF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741824 <= eN {
		a6 = cF
		a7 = bT
		goto at
	}
	eO = eN
	cG = cF
	eP = bT
	goto as
ar:
	if a5 < 3 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	k8 = m.G1
	k9 = m.G22
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, k8+104371, b+48)
	a = m.M
	goto aw
cn:
	eI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eI == 2 {
		goto ct
	}
	a5 = eI
	goto ar
cv:
	cE = 0
	eJ = 508
	if a5 < cE {
		co = cE
		cp = eJ
		cq = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	eK = m.G1
	if a5 == 1 {
		goto cw
	}
	eL = 21920
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eK + eL
	lc = m.G22
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, eK+45284, b+64)
	a = m.M
	co = cE
	cp = eJ
	cq = n
	goto o
cw:
	eL = 104833
	goto cx
cs:
	a8 = m.T0[cH].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if a8 == 0 {
		j6 = 1
		goto X
	}
	eU = 0
	lg = m.T0[cH].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	lh = Fn8334(m, lg)
	a = m.M
	if !(eU <= lh) {
		aA = 0
		aB = 508
		aC = a8
		aD = W
		aE = z
		aF = eU
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eV {
		a9 = a8
		ba = W
		goto r
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eW
	if eW != 0 {
		a9 = a8
		ba = W
		goto r
	}
	eX = a8
	eY = W
	eZ = z
	goto au
cq:
	lk = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[107])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ll = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if e1 == 0 {
		goto cy
	}
	lm = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, cI, e0)
	a = m.M
	x = lm
cz:
	if x != 0 {
		goto cA
	}
	e2 = 0
	aL = l0
	aM = l1
	aN = b
	aO = e2
	aP = 511
	aQ = I
	aR = e2
	goto h
cy:
	ln = m.Env.PyObject_GetAttr(m, cI, e0)
	a = m.M
	x = ln
	goto cz
cA:
	lo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lp = m.G32
	if lo != lp {
		goto ax
	}
	lq = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if lq == 0 {
		goto ax
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if e3 <= 1073741823 {
		goto cB
	}
	X = x
B:
	ls = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lt = m.G21
	if ls == lt {
		goto cC
	}
	bV = 0
	aU = I
	fb = -2147483648
	fc = b + 100
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	lu = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[108])))
	if ak == 0 {
		fl = X
		fm = bV
		fn = aU
		goto cE
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fd {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fd + 1
cF:
	fe = m.Env.PyObject_Vectorcall(m, aU, fc, fb, ak)
	a = m.M
	Fn8067(m, bV)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ff {
		goto ay
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fg
	if fg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	fh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fh {
		goto az
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fi
	if fi != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	fj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fj {
		goto aA
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fk
	if fk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aA:
	if fe != 0 {
		goto cG
	}
	cN = 0
	fl = cN
	fm = cN
	fn = cN
cE:
	p = fl
	q = 511
	r = fm
	s = fn
	t = 0
	goto c
aB:
	if 1073741823 < cK {
		X = bU
		goto B
	}
	e6 = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		X = bU
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	X = bU
	goto B
ax:
	e5 = m.Env.PySequence_List(m, x)
	a = m.M
	if e5 != 0 {
		goto cH
	}
	cJ = 0
	aA = cJ
	aB = 511
	aC = cJ
	aD = I
	aE = x
	aF = cJ
	goto j
cB:
	e4 = e3 + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = e4
	bU = x
	cK = e4
	goto aB
cH:
	lr = *(*int32)(unsafe.Add(a, uint32(x)))
	bU = e5
	cK = lr
	goto aB
cC:
	cL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < e7 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = e7 + 1
cI:
	e8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < e8 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = e8 + 1
cJ:
	e9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e9 {
		goto aC
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fa
	if fa != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	bV = cM
	aU = cL
	fb = 1
	fc = b + 96
	goto cD
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fe
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(al)+4))
	lv = m.G27
	if cO != lv {
		goto cK
	}
	fo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fo {
		aV = al
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fo + 1
	lw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = lw
C:
	if bb != 0 {
		aV = bb
		goto aD
	}
	i = l0
	k = l1
	j = b
	l = 512
	goto b
aD:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[109])))
	aW = m.Env.PyUnicode_Concat(m, lJ, aV)
	a = m.M
	if aW != 0 {
		goto cL
	}
	co = 0
	cp = 512
	cq = aV
	goto o
cK:
	lx = m.G28
	if cO == lx {
		ly = m.G28
		lz = *(*int32)(unsafe.Add(a, uint32(ly)+44))
		lA = m.T0[lz].(func(*base.Module, int32) int32)(m, al)
		a = m.M
		bb = lA
		goto C
	}
	lB = m.G29
	if cO == lB {
		lC = m.G29
		lD = *(*int32)(unsafe.Add(a, uint32(lC)+44))
		lE = m.T0[lD].(func(*base.Module, int32) int32)(m, al)
		a = m.M
		bb = lE
		goto C
	}
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[110])))
	lH = m.Env.PyObject_Format(m, al, lG)
	a = m.M
	bb = lH
	goto C
cL:
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fp {
		goto aE
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fq
	if fq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aE:
	lK = m.G1
	fr = 0
	lL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lM = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[104])))
	lN = m.Env.PyObject_SetItem(m, lL, lM, aW)
	a = m.M
	if !(fr <= lN) {
		aL = l0
		aM = l1
		aN = b
		aO = 0
		aP = 512
		aQ = aW
		aR = fr
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fs {
		goto aF
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ft
	if ft != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aF:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lO = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	lP = m.G27
	if lO != lP {
		goto cM
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fu {
		am = aX
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fu + 1
	am = aX
aG:
	lQ = m.G1
	fw = 0
	lR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lS = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[111])))
	lT = m.Env.PyObject_SetItem(m, lR, lS, am)
	a = m.M
	if fw <= lT {
		goto cN
	}
	aL = l0
	aM = l1
	aN = b
	aO = 0
	aP = 513
	aQ = am
	aR = fw
	goto h
cM:
	fv = m.Env.PyObject_Str(m, aX)
	a = m.M
	if fv != 0 {
		am = fv
		goto aG
	}
	i = l0
	k = l1
	j = b
	l = 513
	goto b
cN:
	fx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fx {
		goto aH
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fy
	if fy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fz = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fz {
		T = cP
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fz + 1
	lU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	T = lU
cO:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		cQ = 0
		dQ = cQ
		dR = cQ
		dS = cQ
		goto v
	}
	fA = 0
	fB = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[95])))
	lW = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[112])))
	lX = m.Env.PyDict_SetItem(m, J, lV, lW)
	a = m.M
	if lX < fA {
		dP = fA
		goto w
	}
	cR = 0
	fC = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[113])))
	lZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[114])))
	l3 = m.Env.PyDict_SetItem(m, J, lY, lZ)
	a = m.M
	if l3 < cR {
		dP = cR
		goto w
	}
	l4 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[115])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	l5 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fE == 0 {
		goto cP
	}
	l6 = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, cS, fD)
	a = m.M
	an = l6
cQ:
	if an == 0 {
		dP = cR
		goto w
	}
	fF = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[103])))
	ma = m.Env.PyDict_SetItem(m, J, l9, an)
	a = m.M
	if fF <= ma {
		goto cR
	}
	dQ = J
	dR = an
	dS = fF
	goto v
cP:
	l7 = m.Env.PyObject_GetAttr(m, cS, fD)
	a = m.M
	an = l7
	goto cQ
cR:
	fG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fG {
		goto aI
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fH
	if fH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	mb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mc = m.G21
	if mb == mc {
		goto cS
	}
	fM = b + 100
	cV = 0
	bc = T
	fN = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	bd = Fn8096(m, bc, fM, fN)
	a = m.M
	Fn8067(m, cV)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto aJ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	fQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fQ {
		goto aK
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fR
	if fR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	fS = 514
	if bd == 0 {
		i = l0
		k = l1
		j = b
		l = fS
		goto b
	}
	fT = Fn8345(m, l0, bd, b+124)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fU {
		goto aL
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fV
	if fV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aL:
	if fT == 1 {
		goto b1
	}
	if fT != 0 {
		i = l0
		k = l1
		j = b
		l = fS
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fW = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fW {
		goto aM
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = fX
	if fX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto ai
cS:
	cT = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fI {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fI + 1
cU:
	fJ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fJ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fJ + 1
cV:
	fK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aN:
	fM = b + 96
	cV = cU
	bc = cT
	fN = 2
	goto cT
bY:
	cY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < f4 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = f4 + 1
cW:
	f5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < f5 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = f5 + 1
cX:
	f6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f6 {
		goto aO
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f7
	if f7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aO:
	f8 = b + 96
	c0 = cZ
	f9 = 2
	be = cY
	goto bZ
b0:
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = b
	goto d
bV:
	bW = m.Env.PyObject_GetIter(m, bg)
	a = m.M
	if bW == 0 {
		i = l0
		k = l1
		j = b
		l = 518
		goto b
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(mu)+112))
	if gn != 0 {
		c2 = bW
		c3 = gn
		c4 = -1
		goto y
	}
	gp = 0
	aL = l0
	aM = l1
	aN = b
	aO = gp
	aP = 518
	aQ = bW
	aR = gp
	goto h
cY:
	bh = 0
	goto q
s:
	jm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jm {
		goto aP
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jn
	if jn != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jo = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < jo {
		u = dG
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = jo + 1
	of = *(*int32)(unsafe.Add(a, uint32(c)+48))
	u = of
cZ:
	cl = 530
	w = m.Env.PyDict_New(m)
	a = m.M
	if w != 0 {
		goto c0
	}
	dH = 0
	p = dH
	q = cl
	r = u
	s = dH
	t = dH
	goto c
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c2:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iW = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iW {
		D = dC
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = iW + 1
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	D = n2
c3:
	ch = 527
	H = m.Env.PyDict_New(m)
	a = m.M
	if H != 0 {
		goto c4
	}
	iX = 0
	p = iX
	q = ch
	r = D
	s = d
	t = iX
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bh = 2
	goto q
aQ:
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
	goto l
bM:
	hJ = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	na = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hK = Fn8396(m, m9, na)
	a = m.M
	if hJ <= hK {
		goto c5
	}
	e = hJ
	f = 521
	g = d
	h = 0
	goto a
bL:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hy {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hy + 1
c6:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m6
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	dm = 0
	bu = m.Env.PyObject_VectorcallMethod(m, m8, b+96, int32(-2147483646), dm)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hz {
		goto aR
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hA
	if hA != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aR:
	hB = 520
	if bu != 0 {
		goto c7
	}
	e = dm
	f = hB
	g = d
	h = 0
	goto a
bK:
	if L != 0 {
		goto c8
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = m.G32
	gr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mv != mw {
		goto c9
	}
	if gr <= E {
		goto s
	}
	mx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(mx+E<<2)))
	gs = *(*int32)(unsafe.Add(a, uint32(c5)))
	if gs < 1073741824 {
		c7 = c5
		gu = gs
		goto aS
	}
	c8 = c5
aT:
	o = c8
	c9 = E + 1
da:
	gw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	my = m.G31
	if gw == my {
		goto db
	}
	mz = m.G32
	if gw != mz {
		goto dc
	}
	gx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gx != 2 {
		bi = gx
		goto aU
	}
	gy = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gz {
		gA = gy
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gz + 1
	mA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gA = mA
dd:
	da = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(da)))
	if gB <= 1073741823 {
		gJ = gB
		dd = da
		gK = bZ
		goto aV
	}
	bj = da
	bk = bZ
aW:
	gL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gL {
		bm = bj
		bn = bk
		goto t
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gM
	if gM == 0 {
		gS = o
		gT = bj
		gU = bk
		goto aX
	}
	bm = bj
	bn = bk
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bn
	if b1 == 0 {
		goto D
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gV {
		goto D
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gW
	if gW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bm
	if b2 == 0 {
		goto E
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gX {
		goto E
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gY
	if gY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
E:
	df = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gZ {
		y = df
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gZ + 1
	mO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	y = mO
de:
	bo = 519
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		goto df
	}
	g0 = 0
	av = bo
	aw = g0
	ax = g0
	ay = y
	goto f
aX:
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	bm = gT
	bn = gU
	goto t
dg:
	gN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gN {
		goto aY
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gO
	if gO != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aY:
	mL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	de = *(*int32)(unsafe.Add(a, uint32(mL)+112))
	ao = m.T0[de].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ao != 0 {
		goto dh
	}
	jX = 0
	goto aa
aZ:
	e = o
	f = 518
	g = d
	h = 0
	goto a
dc:
	A = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if A != 0 {
		goto dg
	}
	goto aZ
aV:
	*(*int32)(unsafe.Add(a, uint32(dd))) = gJ + 1
	bj = dd
	bk = gK
	goto aW
di:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gH {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gH + 1
dj:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741824 <= gI {
		bj = dc
		bk = b0
		goto aW
	}
	gJ = gI
	dd = dc
	gK = b0
	goto aV
aU:
	if bi < 3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mE = m.G1
	mF = m.G22
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, mE+104371, b)
	a = m.M
	goto aZ
db:
	gD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gD == 2 {
		goto di
	}
	bi = gD
	goto aU
dl:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto s
	}
	mB = m.G23
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = Fn8142(m, gC, mC)
	a = m.M
	if mD != 0 {
		goto c1
	}
	j2 = 518
	goto Z
c8:
	gv = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if gv == 0 {
		goto dl
	}
	o = gv
	c9 = E
	goto da
aS:
	*(*int32)(unsafe.Add(a, uint32(c7))) = gu + 1
	c8 = c7
	goto aT
c9:
	if gr <= E {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d+E<<2+16)))
	gt = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gt {
		c8 = c6
		goto aT
	}
	c7 = c6
	gu = gt
	goto aS
dk:
	db = 0
	gE = 518
	if bi < db {
		e = o
		f = gE
		g = d
		h = db
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	gF = m.G1
	if bi == 1 {
		goto dm
	}
	gG = 21920
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gF + gG
	mI = m.G22
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_Format(m, mJ, gF+45284, b+16)
	a = m.M
	e = o
	f = gE
	g = d
	h = db
	goto a
dm:
	gG = 104833
	goto dn
dh:
	bl = m.T0[de].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bl == 0 {
		jX = 1
		goto aa
	}
	gP = 0
	mM = m.T0[de].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	mN = Fn8334(m, mM)
	a = m.M
	if !(gP <= mN) {
		bJ = bl
		bK = 518
		bL = A
		bM = d
		bN = 0
		az = ao
		bO = gP
		goto k
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gQ {
		bm = bl
		bn = ao
		goto t
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gR
	if gR != 0 {
		bm = bl
		bn = ao
		goto t
	}
	gS = A
	gT = bl
	gU = ao
	goto aX
df:
	g1 = 0
	g2 = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[95])))
	mQ = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[96])))
	mR = m.Env.PyDict_SetItem(m, B, mP, mQ)
	a = m.M
	if mR < g1 {
		av = bo
		aw = B
		ax = g1
		ay = y
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < g3 {
		Y = dg
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = g3 + 1
	mS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = mS
do:
	mT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mU = m.G21
	if mT == mU {
		goto dp
	}
	Z = 0
	ap = Y
	b3 = -2147483646
	b4 = bQ
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	mV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mW
	aY = Fn8096(m, ap, b4, b3)
	a = m.M
	if Z == 0 {
		goto G
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g8 {
		goto G
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g9
	if g9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	ha = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ha {
		goto a0
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hb
	if hb != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a0:
	if aY != 0 {
		goto dq
	}
	av = bo
	aw = B
	ax = 0
	ay = y
	goto f
dp:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g4 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = g4 + 1
dr:
	g5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g5 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = g5 + 1
ds:
	dh = 3
	di = b + 96
	g6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g6 {
		Z = bq
		ap = bp
		b3 = dh
		b4 = di
		goto F
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g7
	if g7 != 0 {
		Z = bq
		ap = bp
		b3 = dh
		b4 = di
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Z = bq
	ap = bp
	b3 = dh
	b4 = di
	goto F
dq:
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[97])))
	mZ = m.Env.PyDict_SetItem(m, B, mY, aY)
	a = m.M
	if mZ < 0 {
		av = bo
		aw = B
		ax = aY
		ay = y
		goto f
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hc {
		goto a1
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hd
	if hd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a1:
	he = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[99])))
	m2 = m.G9
	m3 = m.Env.PyDict_SetItem(m, B, m1, m2)
	a = m.M
	if m3 < he {
		av = bo
		aw = B
		ax = he
		ay = y
		goto f
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m5 = m.G21
	if m4 == m5 {
		goto dt
	}
	aa = 0
	aq = y
	b5 = -2147483647
	b6 = bQ
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	bt = Fn8096(m, aq, b6, b5)
	a = m.M
	if aa == 0 {
		goto I
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hj {
		goto I
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hk
	if hk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	hl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hl {
		goto a2
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hm
	if hm != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a2:
	hn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hn {
		goto a3
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ho
	if ho != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a3:
	hp = 519
	hq = 0
	if bt != 0 {
		goto du
	}
	e = hq
	f = hp
	g = d
	h = 0
	goto a
dt:
	br = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hf {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hf + 1
dv:
	hg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hg {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hg + 1
dw:
	dj = 2
	dk = b + 96
	hh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hh {
		aa = bs
		aq = br
		b5 = dj
		b6 = dk
		goto H
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hi
	if hi != 0 {
		aa = bs
		aq = br
		b5 = dj
		b6 = dk
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aa = bs
	aq = br
	b5 = dj
	b6 = dk
	goto H
du:
	hr = Fn8345(m, l0, bt, b+124)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hs {
		goto a4
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ht
	if ht != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a4:
	if hr == 1 {
		goto dx
	}
	if hr != 0 {
		e = hq
		f = hp
		g = d
		h = 0
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hw = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hw {
		goto a5
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = hx
	if hx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bh = 1
	E = c9
	goto q
dx:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c9
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b7 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hu {
		goto J
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hv
	if hv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	P = b
	goto d
c7:
	hC = Fn8345(m, l0, bu, b+124)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hD {
		goto a6
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hE
	if hE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a6:
	if hC == 1 {
		goto dy
	}
	if hC != 0 {
		e = dm
		f = hB
		g = d
		h = 0
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hH = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hH {
		goto l
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = hI
	if hI != 0 {
		goto l
	}
	iV = dn
	goto aQ
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b8 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hF {
		goto K
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hG
	if hG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	P = b
	goto d
c5:
	if hK == 0 {
		goto c2
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hL {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hL + 1
dz:
	do = 522
	hM = 0
	nb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	N = Fn8395(m, nb, nc)
	a = m.M
	if N == 0 {
		cr = hM
		cs = do
		ct = 0
		cu = d
		cv = V
		goto n
	}
	nd = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[117])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ne = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if hO == 0 {
		goto dA
	}
	nf = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, dp, hN)
	a = m.M
	F = nf
dB:
	if F == 0 {
		cr = hM
		cs = do
		ct = N
		cu = d
		cv = V
		goto n
	}
	hP = 0
	hQ = Fn8396(m, N, F)
	a = m.M
	if hP <= hQ {
		goto dC
	}
	bJ = F
	bK = do
	bL = N
	bM = d
	bN = 0
	az = V
	bO = hP
	goto k
dA:
	ng = m.Env.PyObject_GetAttr(m, dp, hN)
	a = m.M
	F = ng
	goto dB
dC:
	if hQ == 0 {
		goto dD
	}
	hR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hR {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hR + 1
dE:
	nh = *(*int32)(unsafe.Add(a, uint32(F)))
	b9 = N
	dq = nh
dF:
	if 1073741823 < dq {
		ar = b9
		goto L
	}
	hU = dq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hU
	if hU != 0 {
		ar = b9
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ar = b9
L:
	hV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hV {
		goto a7
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hW
	if hW != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	bv = m.Env.PyObject_VectorcallMethod(m, nj, b+96, int32(-2147483646), int32(0))
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hX {
		goto a8
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hY
	if hY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a8:
	hZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hZ {
		goto a9
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h0
	if h0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a9:
	h1 = 522
	h2 = 0
	if bv != 0 {
		goto dG
	}
	e = h2
	f = h1
	g = d
	h = 0
	goto a
dD:
	hS = *(*int32)(unsafe.Add(a, uint32(F)))
	if !(hS <= 1073741823) {
		ar = F
		goto L
	}
	hT = hS + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hT
	b9 = F
	dq = hT
	goto dF
dG:
	h3 = Fn8345(m, l0, bv, b+124)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h4 {
		goto ba
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h5
	if h5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ba:
	if h3 == 1 {
		goto dH
	}
	if h3 != 0 {
		e = h2
		f = h1
		g = d
		h = 0
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gq = nk
	bh = 3
	goto q
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ca == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h6 {
		goto M
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h7
	if h7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	P = b
	goto d
bP:
	du = 525
	dv = 0
	nM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ir = m.Env.PyObject_Size(m, nM)
	a = m.M
	if ir != -1 {
		goto dI
	}
	e = 0
	f = du
	g = d
	h = dv
	goto a
bQ:
	nt = m.Env.PyObject_GetAttr(m, dr, ib)
	a = m.M
	v = nt
	goto bR
dJ:
	e = h8
	f = 523
	g = d
	h = 0
	goto a
bN:
	h8 = 0
	h9 = m.Env.PyObject_IsTrue(m, bw)
	a = m.M
	if h9 < h8 {
		goto dJ
	}
	ia = h9
	goto bO
bS:
	ds = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nu = m.G27
	if ds != nu {
		goto dK
	}
	id = *(*int32)(unsafe.Add(a, uint32(v)))
	if id <= 1073741823 {
		goto dL
	}
	O = v
N:
	ii = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	nJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(O)+16))
	bx = Fn8373(m, b+96, 3, nJ+39, ij<<25>>31+int32(uint32(ij)>>2)&7)
	a = m.M
	if bx != 0 {
		goto dM
	}
	jT = 524
	jU = O
	jV = d
	goto ac
bb:
	if 1073741823 < dt {
		O = cc
		goto N
	}
	ih = dt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ih
	if ih != 0 {
		O = cc
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	O = cc
	goto N
dK:
	nv = m.G28
	if ds != nv {
		goto dN
	}
	nw = m.G28
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+44))
	ny = m.T0[nx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	cb = ny
bc:
	if cb != 0 {
		goto dO
	}
	ig = 0
	cr = ig
	cs = 524
	ct = ig
	cu = d
	cv = v
	goto n
dL:
	ie = id + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ie
	dt = ie
	cc = v
	goto bb
dN:
	nz = m.G29
	if ds == nz {
		nA = m.G29
		nB = *(*int32)(unsafe.Add(a, uint32(nA)+44))
		nC = m.T0[nB].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		cb = nC
		goto bc
	}
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[110])))
	nF = m.Env.PyObject_Format(m, v, nE)
	a = m.M
	cb = nF
	goto bc
dO:
	nG = *(*int32)(unsafe.Add(a, uint32(v)))
	dt = nG
	cc = cb
	goto bb
dM:
	ik = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ik {
		goto bd
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = il
	if il != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bd:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	nK = m.G6
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	by = Fn8096(m, nL, b+92, -2147483647)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < in {
		goto be
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = io
	if io != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
be:
	cd = 524
	if by == 0 {
		e = im
		f = cd
		g = d
		h = 0
		goto a
	}
	bz = 0
	Fn8141(m, by, bz, bz)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(by)))
	if !(ip <= 1073741823) {
		e = bz
		f = cd
		g = d
		h = 0
		goto a
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iq
	if iq != 0 {
		e = bz
		f = cd
		g = d
		h = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	e = bz
	f = cd
	g = d
	h = 0
	goto a
dI:
	a0 = m.Env.PyLong_FromSsize_t(m, ir)
	a = m.M
	if a0 == 0 {
		e = 0
		f = du
		g = d
		h = dv
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	is = Fn8397(m, nN, a0, 1)
	a = m.M
	if is == 0 {
		e = a0
		f = du
		g = d
		h = dv
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < it {
		goto bf
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iu
	if iu != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bf:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = is
	iv = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iv {
		goto bg
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = iw
	if iw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bg:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ix = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ix {
		C = dx
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = ix + 1
	nO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	C = nO
dP:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		e = 0
		f = 526
		g = d
		h = C
		goto a
	}
	iy = 0
	dy = 526
	iz = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[95])))
	nQ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[96])))
	nR = m.Env.PyDict_SetItem(m, G, nP, nQ)
	a = m.M
	if nR < iy {
		aG = iy
		aH = dy
		aI = G
		aJ = d
		aK = C
		goto i
	}
	iA = 0
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[97])))
	nU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nV = m.Env.PyDict_SetItem(m, G, nT, nU)
	a = m.M
	if nV < iA {
		aG = iA
		aH = dy
		aI = G
		aJ = d
		aK = C
		goto i
	}
	iB = 0
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[99])))
	nY = m.G9
	nZ = m.Env.PyDict_SetItem(m, G, nX, nY)
	a = m.M
	if nZ < iB {
		aG = iB
		aH = dy
		aI = G
		aJ = d
		aK = C
		goto i
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n1 = m.G21
	if n0 == n1 {
		goto dQ
	}
	ab = 0
	ce = -2147483647
	as = C
	cf = bQ
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	bC = Fn8096(m, as, cf, ce)
	a = m.M
	if ab == 0 {
		goto P
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iG {
		goto P
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iH
	if iH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	iI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iI {
		goto bh
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iJ
	if iJ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bh:
	iK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iK {
		goto bi
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iL
	if iL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bi:
	iM = 526
	iN = 0
	if bC != 0 {
		goto dR
	}
	e = iN
	f = iM
	g = d
	h = 0
	goto a
dQ:
	bA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iC {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iC + 1
dS:
	iD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iD {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iD + 1
dT:
	dz = 2
	dA = b + 96
	iE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iE {
		ab = bB
		ce = dz
		as = bA
		cf = dA
		goto O
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iF
	if iF != 0 {
		ab = bB
		ce = dz
		as = bA
		cf = dA
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ab = bB
	ce = dz
	as = bA
	cf = dA
	goto O
dR:
	iO = Fn8345(m, l0, bC, b+124)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iP {
		goto bj
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iQ
	if iQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bj:
	if iO == 1 {
		goto dU
	}
	if iO != 0 {
		e = iN
		f = iM
		g = d
		h = 0
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iT = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < iT {
		goto l
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = iU
	if iU != 0 {
		goto l
	}
	iV = dB
	goto aQ
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cg == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iR {
		goto Q
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iS
	if iS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	P = b
	goto d
c4:
	iY = 0
	iZ = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[95])))
	n4 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[96])))
	n5 = m.Env.PyDict_SetItem(m, H, n3, n4)
	a = m.M
	if n5 < iY {
		p = H
		q = ch
		r = D
		s = d
		t = iY
		goto c
	}
	i0 = 0
	i1 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[97])))
	n7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[121])))
	n8 = m.Env.PyDict_SetItem(m, H, n6, n7)
	a = m.M
	if n8 < i0 {
		p = H
		q = ch
		r = D
		s = d
		t = i0
		goto c
	}
	i2 = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[99])))
	ob = m.G9
	oc = m.Env.PyDict_SetItem(m, H, oa, ob)
	a = m.M
	if oc < i2 {
		p = H
		q = ch
		r = D
		s = d
		t = i2
		goto c
	}
	od = *(*int32)(unsafe.Add(a, uint32(D)+4))
	oe = m.G21
	if od == oe {
		goto dV
	}
	ci = -2147483647
	ac = 0
	at = D
	cj = bQ
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	bF = Fn8096(m, at, cj, ci)
	a = m.M
	if ac == 0 {
		goto S
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i7 {
		goto S
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = i8
	if i8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	i9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i9 {
		goto bk
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ja
	if ja != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bk:
	jb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jb {
		goto bl
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jc
	if jc != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bl:
	jd = 527
	je = 0
	if bF != 0 {
		goto dW
	}
	e = je
	f = jd
	g = d
	h = 0
	goto a
dV:
	bD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < i3 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = i3 + 1
dX:
	i4 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i4 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = i4 + 1
dY:
	dD = 2
	dE = b + 96
	i5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < i5 {
		ci = dD
		ac = bE
		at = bD
		cj = dE
		goto R
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = i6
	if i6 != 0 {
		ci = dD
		ac = bE
		at = bD
		cj = dE
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ci = dD
	ac = bE
	at = bD
	cj = dE
	goto R
dW:
	jf = Fn8345(m, l0, bF, b+124)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jg {
		goto bm
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jh
	if jh != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bm:
	if jf == 1 {
		goto dZ
	}
	if jf != 0 {
		e = je
		f = jd
		g = d
		h = 0
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jk = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < jk {
		goto bn
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = jl
	if jl != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto cY
dZ:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ck == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ji {
		goto T
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jj
	if jj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	P = b
	goto d
c0:
	cm = 0
	jp = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[95])))
	oh = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[96])))
	oi = m.Env.PyDict_SetItem(m, w, og, oh)
	a = m.M
	if !(cm <= oi) {
		p = w
		q = cl
		r = u
		s = cm
		t = 0
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(au)+4))
	oj = m.G27
	if dI != oj {
		goto d0
	}
	jq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jq {
		ad = au
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = jq + 1
	ok = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = ok
U:
	if bG != 0 {
		ad = bG
		goto bo
	}
	p = w
	q = 531
	r = u
	s = cm
	t = 0
	goto c
bo:
	ow = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ox = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	js = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	a1 = Fn8373(m, b+96, 3, ox+4, js<<25>>31+int32(uint32(js)>>2)&7)
	a = m.M
	if a1 != 0 {
		goto d1
	}
	p = w
	q = 531
	r = u
	s = cm
	t = ad
	goto c
d0:
	ol = m.G28
	if dI == ol {
		om = m.G28
		on = *(*int32)(unsafe.Add(a, uint32(om)+44))
		oo = m.T0[on].(func(*base.Module, int32) int32)(m, au)
		a = m.M
		bG = oo
		goto U
	}
	op = m.G29
	if dI == op {
		oq = m.G29
		or = *(*int32)(unsafe.Add(a, uint32(oq)+44))
		os = m.T0[or].(func(*base.Module, int32) int32)(m, au)
		a = m.M
		bG = os
		goto U
	}
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[110])))
	ov = m.Env.PyObject_Format(m, au, ou)
	a = m.M
	bG = ov
	goto U
d1:
	jt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jt {
		goto bp
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ju
	if ju != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bp:
	a2 = m.Env.PyUnicode_AsLatin1String(m, a1)
	a = m.M
	if a2 == 0 {
		jv = 0
		aA = w
		aB = 531
		aC = u
		aD = jv
		aE = a1
		aF = jv
		goto j
	}
	jw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jw {
		goto bq
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jx
	if jx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bq:
	jy = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[97])))
	oA = m.Env.PyDict_SetItem(m, w, oz, a2)
	a = m.M
	if oA < jy {
		p = w
		q = cl
		r = u
		s = jy
		t = a2
		goto c
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jz {
		goto br
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jA
	if jA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
br:
	jB = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[99])))
	oD = m.G10
	oE = m.Env.PyDict_SetItem(m, w, oC, oD)
	a = m.M
	if !(jB <= oE) {
		p = w
		q = cl
		r = u
		s = 0
		t = jB
		goto c
	}
	oF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oG = m.G21
	if oF == oG {
		goto d2
	}
	jG = -2147483647
	jH = b + 92
	bH = u
	dL = 0
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	bI = Fn8096(m, bH, jH, jG)
	a = m.M
	Fn8067(m, dL)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jI {
		goto bs
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jJ
	if jJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bs:
	jK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jK {
		goto bt
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jL
	if jL != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bt:
	jM = 528
	if bI == 0 {
		i = l0
		k = l1
		j = b
		l = jM
		goto b
	}
	jN = Fn8345(m, l0, bI, b+124)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jO {
		goto bu
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jP
	if jP != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bu:
	if jN == 1 {
		goto d4
	}
	if jN != 0 {
		i = l0
		k = l1
		j = b
		l = jM
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jQ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jQ {
		goto e
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jR
	if jR != 0 {
		goto e
	}
	jS = dM
	goto ad
d2:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jC {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jC + 1
d5:
	jD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jD {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jD + 1
d6:
	jE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jE {
		goto bv
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jF
	if jF != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bv:
	jG = 2
	jH = b + 88
	bH = dJ
	dL = dK
	goto d3
d4:
	Fn8129(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	P = b
	goto d
bI:
	j1 = 104833
	goto bJ
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j6
	ka = m.G1
	if W != 0 {
		goto d7
	}
	kb = 21920
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ka + kb
	oN = m.G22
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_Format(m, oO, ka+45284, b+80)
	a = m.M
	e = dT
	f = j9
	g = W
	h = 0
	goto a
d7:
	kb = 104833
	goto d8
}
func Fn10030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var au, jT, b, g, jU, dD, jV, dE, jW, jX, I, jY, aR, jZ, dF, dG int32
	var j0, j1, j2, bu, cx, dH, cy, dI, dJ, dK, dL, bv, dM, cz, cA, cB int32
	var j3, j4, cC, dN, j5, j6, cD, dO, j7, j8, bw, dP, b0, bx, dQ, dR int32
	var j9, b1, ka, dS, kb, kc, ak, aF, kd, cE, ke, dT, kf, kg, kh, ki int32
	var aS, b2, dU, dV, kj, kk, by, dW, dX, dY, a6, dZ, d0, kl, d1, km int32
	var kn, a7, d2, d3, ko, kp, d4, kq, d5, kr, ks, aT, d6, kt, ku, d7 int32
	var d8, d9, kv, b3, kw, ea, kx, ky, cF, kz, eb, kA, kB, cG, J, cH int32
	var ec, ed, kC, ee, kD, ef, kE, kF, aa, eg, eh, kG, kH, a8, ei, cI int32
	var ej, ek, el, em, en, eo, aU, kI, ep, kJ, eq, kK, kL, aV, er, es int32
	var et, eu, ev, b4, ew, ex, ey, ez, cJ, kM, kN, b5, kO, kP, bz, a9 int32
	var eA, eB, eC, D, E, cK, eD, cL, kQ, kR, b6, eE, eF, eG, eH, kS int32
	var kT, kU, bA, b7, cM, b8, ab, G, B, H, ac, eI, eJ, eK, cN, c int32
	var eL, eM, kV, cO, eN, kW, kX, X, eO, eP, kY, b9, kZ, k0, eQ, k1 int32
	var k2, ba, eR, eS, k3, eT, k4, k5, bb, eU, eV, eW, d, k6, eX, k7 int32
	var eY, k8, k9, aG, eZ, bc, e0, e, e1, e2, e3, e4, e5, e6, la, e7 int32
	var lb, e8, lc, ld, ad, bd, le, lf, lg, lh, e9, fa, fb, fc, fd, fe int32
	var al, ff, fg, li, lj, ae, fh, cP, fi, fj, fk, lk, bB, ll, lm, cQ int32
	var ln, lo, lp, av, lq, lr, ls, lt, lu, cR, fl, fm, fn, lv, bC, fo int32
	var fp, fq, lw, fr, lx, r, af, fs, ft, fu, be, ca, fv, fw, fx, cb int32
	var ly, lz, fy, lA, lB, C, fz, fA, cS, bf, fB, bD, fC, fD, fE, f int32
	var fF, fG, lC, lD, fH, lE, fI, lF, lG, lH, lI, ag, fJ, fK, cc, fL int32
	var lJ, lK, fM, fN, lL, lM, fO, lN, fP, fQ, fR, lO, fS, fT, lP, lQ int32
	var fU, lR, fV, fW, lS, lT, fX, fY, lU, fZ, lV, f0, lW, f1, lX, lY int32
	var lZ, l2, l3, l4, l5, l6, l7, f2, l8, l9, Y, f3, f4, f5, bg, cd int32
	var f6, f7, f8, bh, aW, f9, ga, gb, gc, ma, mb, bE, gd, ge, gf, gg int32
	var gh, mc, gi, md, bF, gj, me, mf, mg, mh, mi, gk, ce, cT, mj, mk int32
	var ml, gl, gm, mm, mn, bi, gn, gp, gq, mo, mp, bG, gr, gs, gt, gu int32
	var A, mq, gv, mr, gw, ms, mt, ah, bH, mu, mv, mw, mx, gx, gy, gz int32
	var gA, gB, gC, cU, my, am, cf, gD, mz, mA, ai, gE, cV, gF, gG, gH int32
	var mB, bI, mC, mD, cW, mE, mF, mG, aw, mH, mI, mJ, mK, mL, cX, gI int32
	var gJ, gK, mM, bJ, gL, gM, gN, cY, mN, cg, gO, cZ, bK, c0, gP, gQ int32
	var gR, c1, c2, c3, gS, gT, gU, gV, gW, mO, mP, c4, t, mQ, gX, mR int32
	var gY, mS, mT, bj, gZ, g0, mU, g1, g2, K, mV, g3, mW, g4, mX, mY int32
	var L, mZ, c5, g5, m0, bL, c6, g6, c7, g7, g8, g9, ha, bM, hb, hc int32
	var c8, c9, da, m1, m2, db, hd, m3, m4, m5, m6, dc, he, m7, m8, bN int32
	var hf, hg, aX, hh, hi, hj, hk, hl, hm, hn, m9, ho, na, hp, nb, nc int32
	var aj, hq, dd, nd, ne, nf, ng, hr, hs, ht, hu, hv, nh, de, bO, an int32
	var hw, hx, ni, nj, ao, hy, df, hz, hA, hB, nk, nl, nm, nn, hC, hD int32
	var hE, hF, hG, hH, hI, no, np, dg, hJ, ax, dh, hK, hL, hM, ch, hN int32
	var nq, nr, j, hO, ns, ap, ci, hP, nt, nu, aq, hQ, di, hR, hS, hT int32
	var dj, nv, nw, nx, ny, hU, hV, nz, hW, hX, hY, nA, cj, hZ, nB, h0 int32
	var Z, h1, h2, h3, nC, nD, F, h4, dk, h5, h6, h7, h8, h9, ia, nE int32
	var ib, nF, ic, nG, nH, aY, id, ie, ig, aZ, nI, ih, nJ, ii, nK, nL int32
	var a0, ij, ik, il, im, in, io, nM, ip, nN, iq, nO, nP, a1, ir, bk int32
	var is, it, iu, nQ, iv, iw, aH, nR, ix, nS, iy, nT, nU, ay, iz, iA int32
	var dl, nV, nW, bl, iB, iC, bm, iD, iE, nX, iF, iG, iH, iI, iJ, nY int32
	var iK, nZ, iL, n0, n1, a2, iM, iN, iO, bn, bo, iP, iQ, iR, iS, iT int32
	var n2, iU, n3, iV, n4, n5, a3, n6, iW, iX, n7, n8, bp, bq, iY, iZ int32
	var n9, i0, i1, dm, i2, oa, ck, i3, i4, dn, do, a4, i5, i6, i7, br int32
	var dp, i8, i9, ja, jb, jc, ob, az, aA, aB, aC, aD, aE, jd, je, jf int32
	var jg, cl, cm, cn, jh, ji, jj, jk, jl, jm, aI, aJ, aK, dq, bs, bt int32
	var ar, as, at, u, v, w, x, y, z, jn, jo, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, bP, bQ, a5, bR, bS, bT, bU, bV, bW, bX, jz int32
	var jA, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, N, O, P, Q, R int32
	var S, T, U, V, W, jB, jC, h, k, i, s, l, n, o, p, q int32
	var co, jD, jE, jF, oc, cp, cq, dB, cr, dC, cs, ct, cu, cv, cw, jG int32
	var bY, aL, bZ, aM, aN, aO, aP, aQ, jH, jI, jJ, jK, jL, jM, jN, jO int32
	var jP, jQ, jR, jS int32
	_, _, _ = l7, md, mi
	au = 0
	jT = m.G0
	b = jT - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = au
	g = m.Env.PyList_New(m, au)
	a = m.M
	if g != 0 {
		goto bF
	}
	D = au
	E = 251
c:
	aI = D
	aJ = E
	aK = 0
g:
	dq = 0
	u = aI
	v = aJ
	w = aK
	x = dq
	y = dq
	z = dq
b:
	h = b
	k = u
	i = g
	s = v
	l = w
	n = x
	o = 0
	p = y
	q = z
a:
	co = *(*int32)(unsafe.Add(a, uint32(h)+60))
	if co == 0 {
		goto z
	}
	jD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jD {
		goto z
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = jE
	if jE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
z:
	jF = m.G1
	Fn9920(m, jF+17302, s, jF+1941)
	a = m.M
	if i != 0 {
		goto bG
	}
	bY = h
	aL = k
	bZ = 0
	aM = l
	aN = n
	aO = o
	aP = p
	aQ = q
o:
	if aL == 0 {
		goto A
	}
	jH = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jH {
		goto A
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jI
	if jI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
A:
	if aM == 0 {
		goto B
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jJ {
		goto B
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jK
	if jK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
B:
	if aP == 0 {
		goto C
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jL {
		goto C
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jM
	if jM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
C:
	if aQ == 0 {
		goto D
	}
	jN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jN {
		goto D
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jO
	if jO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
D:
	if aN == 0 {
		goto E
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jP {
		goto E
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jQ
	if jQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
E:
	if aO == 0 {
		goto F
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jR {
		goto F
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jS
	if jS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
F:
	m.G0 = bY + 64
	return bZ
W:
	if 1073741823 < dC {
		bY = cp
		aL = cq
		bZ = cr
		aM = cs
		aN = ct
		aO = cu
		aP = cv
		aQ = cw
		goto o
	}
	jG = dC + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = jG
	if jG != 0 {
		bY = cp
		aL = cq
		bZ = cr
		aM = cs
		aN = ct
		aO = cu
		aP = cv
		aQ = cw
		goto o
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	bY = cp
	aL = cq
	bZ = cr
	aM = cs
	aN = ct
	aO = cu
	aP = cv
	aQ = cw
	goto o
d:
	jB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jB {
		h = N
		k = O
		i = P
		s = Q
		l = R
		n = T
		o = U
		p = V
		q = W
		goto a
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jC
	if jC != 0 {
		h = N
		k = O
		i = P
		s = Q
		l = R
		n = T
		o = U
		p = V
		q = W
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	h = N
	k = O
	i = P
	s = Q
	l = R
	n = T
	o = U
	p = V
	q = W
	goto a
X:
	if dw == 0 {
		h = dr
		k = ds
		i = dt
		s = du
		l = dv
		n = dx
		o = dy
		p = dz
		q = dA
		goto a
	}
	N = dr
	O = ds
	P = dt
	Q = du
	R = dv
	S = dw
	T = dx
	U = dy
	V = dz
	W = dA
	goto d
l:
	jz = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jz {
		goto Y
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jA
	if jA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
Y:
	dr = b
	ds = bV
	dt = g
	du = bQ
	dv = bS
	dw = bT
	dx = bU
	dy = bX
	dz = bR
	dA = bW
	goto X
Z:
	bP = 0
	bQ = jv
	a5 = jw
	bR = bP
	bS = jx
	bT = bP
	bU = bP
	bV = jy
	bW = bP
	bX = bP
	goto l
aa:
	jv = js
	jw = jt
	jx = 0
	jy = ju
	goto Z
ab:
	h = b
	k = G
	i = g
	s = jq
	l = ab
	n = B
	o = jr
	p = ac
	q = H
	goto a
ac:
	h = b
	k = jo
	i = g
	s = jp
	l = c
	n = B
	o = cN
	p = X
	q = H
	goto a
ad:
	jo = G
	jp = jn
	goto ac
ae:
	N = b
	O = d
	P = g
	Q = 280
	R = c
	S = aG
	T = B
	U = 0
	V = X
	W = H
	goto d
e:
	u = d
	v = ar
	w = c
	x = at
	y = as
	z = e
	goto b
j:
	h = b
	k = d
	i = g
	s = bs
	l = c
	n = C
	o = bt
	p = r
	q = e
	goto a
af:
	eD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < eD {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = eD + 1
bH:
	cL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cL
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	b6 = m.Env.PyObject_VectorcallMethod(m, kR, b+32, int32(-2147483647), cL)
	a = m.M
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < eE {
		goto ag
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = eF
	if eF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
ag:
	if b6 != 0 {
		goto bI
	}
	aI = cK
	aJ = 264
	aK = cL
	goto g
bF:
	jU = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[124])))
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(jV)+72))
	if dE == 0 {
		goto bJ
	}
	jW = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, l0, dD)
	a = m.M
	I = jW
bK:
	if I != 0 {
		goto bL
	}
	D = au
	E = 252
	goto c
bJ:
	jX = m.Env.PyObject_GetAttr(m, l0, dD)
	a = m.M
	I = jX
	goto bK
bL:
	jY = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[125])))
	jZ = m.G5
	if aR == jZ {
		goto ah
	}
	dF = 1
	if I == aR {
		bx = dF
		goto m
	}
	dG = *(*int32)(unsafe.Add(a, uint32(I)+4))
	j0 = m.G29
	if dG != j0 {
		goto bM
	}
	j1 = Fn10031(m, I, aR)
	a = m.M
	cD = j1
bN:
	dO = 0
	if dO <= cD {
		bx = cD
		goto m
	}
	js = 252
	jt = I
	ju = dO
	goto aa
m:
	dQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dQ {
		goto ai
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dR
	if dR != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ai:
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if bx == 0 {
		goto bO
	}
	ka = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[124])))
	if b1 == 0 {
		goto bP
	}
	kb = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, l0, dS)
	a = m.M
	ak = kb
bQ:
	aF = 253
	if ak == 0 {
		D = au
		E = aF
		goto c
	}
	kd = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[126])))
	ke = m.G5
	if cE == ke {
		goto bR
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(dT)+84))
	kg = m.G27
	if dT == kg {
		goto aj
	}
	if kf&268435456 == 0 {
		goto aj
	}
bR:
	kh = m.Env.PyNumber_Remainder(m, cE, ak)
	a = m.M
	aS = kh
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	b2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aS == 0 {
		goto bT
	}
	if 1073741823 < b2 {
		goto ak
	}
	dU = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = dU
	if dU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ak:
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS
	kj = m.G22
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	by = Fn9916(m, kk, b+36, -2147483647)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dW {
		goto al
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dX
	if dX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
al:
	dY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dY
	if by == dY {
		D = dV
		E = aF
		goto c
	}
	a6 = 0
	Fn9951(m, by, a6, a6, a6)
	a = m.M
	dZ = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dZ {
		D = a6
		E = aF
		goto c
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = d0
	if d0 != 0 {
		D = a6
		E = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	D = a6
	E = aF
	goto c
p:
	bx = base.B2i32(b0 < 1)
	goto m
G:
	if bw != 0 {
		goto bU
	}
	bx = 1
	goto m
bV:
	j7 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	bw = j7 - j8
	goto G
ah:
	j5 = m.Env.PyObject_RichCompare(m, I, aR, int32(1))
	a = m.M
	j6 = Fn10004(m, j5)
	a = m.M
	cD = j6
	goto bN
bM:
	j2 = m.G28
	if dG != j2 {
		goto ah
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if bu != cx {
		goto bW
	}
	bv = int32(uint32(bu) >> 3)
bX:
	if bv == 0 {
		bx = dF
		goto m
	}
	if bv == 1 {
		goto bV
	}
	dM = bv<<2 + 8
	cz = bv
	cA = aR + dM
	cB = I + dM
bY:
	j3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	j4 = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = j3 - j4
	if uint32(cz) < 2 {
		bw = cC
		goto G
	}
	dN = -4
	if cC == 0 {
		cz = cz + -1
		cA = cA + dN
		cB = cB + dN
		goto bY
	}
	bw = cC
	goto G
bW:
	dH = 3
	cy = bu & dH
	dI = cx & dH
	if !(uint32(cy) <= uint32(dI)) {
		b0 = -1
		goto p
	}
	if !(uint32(dI) <= uint32(cy)) {
		b0 = 1
		goto p
	}
	dJ = 3
	dK = int32(uint32(bu) >> (uint(dJ) % 32))
	dL = (dK - int32(uint32(cx)>>(uint(dJ)%32))) * (1 - cy)
	if dL != 0 {
		b0 = dL
		goto p
	}
	bv = dK
	goto bX
bU:
	if bu&2 != 0 {
		goto bZ
	}
	dP = bw
b0:
	b0 = dP
	goto p
bZ:
	dP = 0 - bw
	goto b0
bT:
	if 1073741823 < b2 {
		D = au
		E = aF
		goto c
	}
	eC = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eC
	if eC != 0 {
		D = au
		E = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	D = au
	E = aF
	goto c
bO:
	kl = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[127])))
	if b1 == 0 {
		goto b1
	}
	km = m.T0[b1].(func(*base.Module, int32, int32) int32)(m, l0, d1)
	a = m.M
	a7 = km
b2:
	if a7 != 0 {
		goto b3
	}
	D = au
	E = 254
	goto c
bP:
	kc = m.Env.PyObject_GetAttr(m, l0, dS)
	a = m.M
	ak = kc
	goto bQ
aj:
	ki = m.Env.PyUnicode_Format(m, cE, ak)
	a = m.M
	aS = ki
	goto bS
b1:
	kn = m.Env.PyObject_GetAttr(m, l0, d1)
	a = m.M
	a7 = kn
	goto b2
b3:
	d2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < d2 {
		goto am
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = d3
	if d3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
am:
	ko = m.G5
	if a7 == ko {
		cK = 0
		goto af
	}
	kp = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[127])))
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if d5 == 0 {
		goto b4
	}
	kr = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, l0, d4)
	a = m.M
	aT = kr
b5:
	if aT != 0 {
		goto b6
	}
	D = 0
	E = 255
	goto c
b4:
	ks = m.Env.PyObject_GetAttr(m, l0, d4)
	a = m.M
	aT = ks
	goto b5
b6:
	d6 = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[128])))
	d7 = Fn10014(m, aT, ku)
	a = m.M
	if !(d6 <= d7) {
		js = 255
		jt = aT
		ju = d6
		goto aa
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d8 {
		goto an
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d9
	if d9 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
an:
	kv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if d7 == 0 {
		goto b7
	}
	kw = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[129])))
	if b3 == 0 {
		goto b8
	}
	kx = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, l0, ea)
	a = m.M
	cF = kx
b9:
	if cF != 0 {
		J = cF
		goto ao
	}
	D = 0
	E = 256
	goto c
ao:
	cH = 259
	ec = 0
	ed = m.Env.PyObject_Size(m, J)
	a = m.M
	if ed == -1 {
		aI = J
		aJ = cH
		aK = ec
		goto g
	}
	kC = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[130])))
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if ef == 0 {
		goto ca
	}
	kE = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, l0, ee)
	a = m.M
	aa = kE
cb:
	if aa == 0 {
		aI = J
		aJ = cH
		aK = ec
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eg {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eg + 1
cc:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eh
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa
	a8 = m.Env.PyObject_VectorcallMethod(m, kH, b+32, int32(-2147483647), eh)
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(aa)))
	if ei < 1073741824 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
H:
	if a8 == 0 {
		D = J
		E = cH
		goto c
	}
	em = m.Env.PyObject_Size(m, a8)
	a = m.M
	if em != -1 {
		goto ce
	}
	es = 259
	et = a8
cf:
	jv = es
	jw = et
	jx = 0
	jy = J
	goto Z
b7:
	kz = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[132])))
	if b3 == 0 {
		goto cg
	}
	kA = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, l0, eb)
	a = m.M
	cG = kA
ch:
	if cG != 0 {
		J = cG
		goto ao
	}
	D = 0
	E = 258
	goto c
b8:
	ky = m.Env.PyObject_GetAttr(m, l0, ea)
	a = m.M
	cF = ky
	goto b9
cg:
	kB = m.Env.PyObject_GetAttr(m, l0, eb)
	a = m.M
	cG = kB
	goto ch
ca:
	kF = m.Env.PyObject_GetAttr(m, l0, ee)
	a = m.M
	aa = kF
	goto cb
cd:
	cI = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cI
	if cI == 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ek = cI
cj:
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = el
	if el != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto H
ci:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	ej = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ej {
		goto H
	}
	ek = ej
	goto cj
ck:
	eu = 0
	ev = Fn10017(m, aU, aV)
	a = m.M
	if eu <= ev {
		goto cl
	}
	b4 = 0
	bQ = er
	a5 = aU
	bR = b4
	bS = eu
	bT = aV
	bU = b4
	bV = J
	bW = b4
	bX = b4
	goto l
ce:
	en = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < en {
		goto ap
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eo
	if eo != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ap:
	aU = m.Env.PyLong_FromSsize_t(m, em+ed)
	a = m.M
	if aU == 0 {
		D = J
		E = 259
		goto c
	}
	kI = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[124])))
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eq == 0 {
		goto cm
	}
	kK = m.T0[eq].(func(*base.Module, int32, int32) int32)(m, l0, ep)
	a = m.M
	aV = kK
cn:
	er = 259
	if aV != 0 {
		goto ck
	}
	es = er
	et = aU
	goto cf
cm:
	kL = m.Env.PyObject_GetAttr(m, l0, ep)
	a = m.M
	aV = kL
	goto cn
cl:
	ew = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ew {
		goto aq
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ex
	if ex != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aq:
	ey = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ey {
		goto ar
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ez
	if ez != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ar:
	if ev == 0 {
		cK = J
		goto af
	}
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cJ
	kM = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kN
	b5 = 260
	kO = m.G22
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	bz = Fn9916(m, kP, b+36, -2147483647)
	a = m.M
	if bz == cJ {
		aI = J
		aJ = b5
		aK = cJ
		goto g
	}
	a9 = 0
	Fn9951(m, bz, a9, a9, a9)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eA {
		aI = J
		aJ = b5
		aK = a9
		goto g
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eB
	if eB != 0 {
		aI = J
		aJ = b5
		aK = a9
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	aI = J
	aJ = b5
	aK = a9
	goto g
bI:
	eG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eG {
		goto as
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = eH
	if eH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
as:
	kS = m.G5
	kT = m.G10
	kU = m.G9
	bA = base.B2i32(l1 == kU)
	b7 = bA | (base.B2i32(l1 == kT) | base.B2i32(l1 == kS))
	cM = b + 36
	b8 = 0
	ab = b8
	G = cK
	B = b8
	H = b8
	ac = b8
n:
	if b7 != 0 {
		eK = bA
		goto at
	}
	eI = 0
	eJ = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if eI <= eJ {
		eK = eJ
		goto at
	}
	jq = 266
	jr = eI
	goto ab
at:
	cN = 0
	if eK != 0 {
		goto co
	}
	az = G
	aA = ab
	aB = B
	aC = cN
	aD = ac
	aE = H
h:
	jd = *(*int32)(unsafe.Add(a, uint32(g)))
	if jd <= 1073741823 {
		goto cp
	}
	bY = b
	aL = az
	bZ = g
	aM = aA
	aN = aB
	aO = aC
	aP = aD
	aQ = aE
	goto o
au:
	jl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < jl {
		ab = c
		G = d
		B = f
		H = e
		ac = t
		goto n
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = jm
	if jm != 0 {
		ab = c
		G = d
		B = f
		H = e
		ac = t
		goto n
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	ab = c
	G = d
	B = f
	H = e
	ac = t
	goto n
av:
	bQ = jh
	a5 = ji
	bR = jk
	bS = c
	bT = 0
	bU = f
	bV = d
	bW = e
	bX = jj
	goto l
q:
	jh = cl
	ji = cm
	jj = 0
	jk = cn
	goto av
aw:
	cl = 323
	cm = jg
	cn = j
	goto q
ax:
	cl = 327
	cm = jf
	cn = j
	goto q
co:
	c = m.Env.PyList_New(m, int32(0))
	a = m.M
	if c == 0 {
		jq = 270
		jr = cN
		goto ab
	}
	if ab == 0 {
		goto I
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eL {
		goto I
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eM
	if eM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
I:
	kV = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[125])))
	eN = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eN {
		X = cO
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = eN + 1
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[125])))
	X = kX
cq:
	if ac == 0 {
		goto J
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eO {
		goto J
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = eP
	if eP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
J:
	kY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	kZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kZ == 0 {
		goto cr
	}
	k0 = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[129])))
	if b9 == 0 {
		goto cs
	}
	k1 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, l0, eQ)
	a = m.M
	ba = k1
ct:
	if ba != 0 {
		goto cu
	}
	jn = 275
	goto ad
i:
	k6 = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[124])))
	k7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if eY == 0 {
		goto cv
	}
	k8 = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, l0, eX)
	a = m.M
	aG = k8
cw:
	if aG != 0 {
		goto cx
	}
	jo = d
	jp = 280
	goto ac
ay:
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	d = eW
	goto i
cr:
	k3 = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[132])))
	if b9 == 0 {
		goto cy
	}
	k4 = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, l0, eT)
	a = m.M
	bb = k4
cz:
	if bb != 0 {
		goto cA
	}
	jn = 277
	goto ad
cs:
	k2 = m.Env.PyObject_GetAttr(m, l0, eQ)
	a = m.M
	ba = k2
	goto ct
cu:
	if G == 0 {
		d = ba
		goto i
	}
	eR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eR {
		d = ba
		goto i
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eS
	if eS == 0 {
		eW = ba
		goto ay
	}
	d = ba
	goto i
cy:
	k5 = m.Env.PyObject_GetAttr(m, l0, eT)
	a = m.M
	bb = k5
	goto cz
cA:
	if G == 0 {
		d = bb
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eU {
		d = bb
		goto i
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eV
	if eV != 0 {
		d = bb
		goto i
	}
	eW = bb
	goto ay
cv:
	k9 = m.Env.PyObject_GetAttr(m, l0, eX)
	a = m.M
	aG = k9
	goto cw
cx:
	eZ = m.Env.PyObject_Size(m, d)
	a = m.M
	if eZ == -1 {
		goto ae
	}
	bc = m.Env.PyLong_FromSsize_t(m, eZ)
	a = m.M
	if bc == 0 {
		goto ae
	}
	e0 = 0
	e = Fn10032(m, aG, bc, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if e == 0 {
		bQ = 280
		a5 = bc
		bR = X
		bS = c
		bT = aG
		bU = B
		bV = d
		bW = H
		bX = e0
		goto l
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < e1 {
		goto az
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = e2
	if e2 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
az:
	e3 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e3 {
		goto aA
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e4
	if e4 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aA:
	if H == 0 {
		goto K
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e5 {
		goto K
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e6
	if e6 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
K:
	la = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[134])))
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if e8 == 0 {
		goto cB
	}
	lc = m.T0[e8].(func(*base.Module, int32, int32) int32)(m, l0, e7)
	a = m.M
	ad = lc
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bd = 284
	if ad == 0 {
		ar = bd
		as = X
		at = B
		goto e
	}
	le = m.G9
	if ad == le {
		goto aB
	}
	lf = m.G10
	if ad == lf {
		goto aB
	}
	lg = m.G5
	if ad != lg {
		goto cD
	}
aB:
	lh = m.G9
	fb = base.B2i32(ad == lh)
cE:
	fc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fc {
		goto aC
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fd
	if fd != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fe
	if fb == fe {
		goto r
	}
	al = Fn10008(m, l1, -1, 1)
	a = m.M
	if al == 0 {
		ar = bd
		as = X
		at = B
		goto e
	}
	ff = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ff {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ff + 1
cF:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fg
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	ae = m.Env.PyObject_VectorcallMethod(m, lj, b+32, int32(-2147483647), fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	fh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fh {
		goto L
	}
	cP = fh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cP
	if cP != 0 {
		fj = cP
		goto cG
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	fi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fi {
		goto L
	}
	fj = fi
cG:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fk
	if fk != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
L:
	if ae == 0 {
		ar = bd
		as = X
		at = B
		goto e
	}
	lk = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[136])))
	ll = m.G5
	if bB != ll {
		goto cH
	}
	lm = m.G5
	if ae != lm {
		goto s
	}
	bC = 1
t:
	fo = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fo {
		goto aD
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fp
	if fp != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aD:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fq
	if bC == fq {
		goto r
	}
	lw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if lw == 0 {
		goto r
	}
	fr = 0
	lx = Fn10033(m, l1)
	a = m.M
	if fr <= lx {
		goto r
	}
	h = b
	k = d
	i = g
	s = 285
	l = c
	n = B
	o = fr
	p = X
	q = e
	goto a
cB:
	ld = m.Env.PyObject_GetAttr(m, l0, e7)
	a = m.M
	ad = ld
	goto cC
cD:
	e9 = 0
	fa = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if e9 <= fa {
		fb = fa
		goto cE
	}
	h = b
	k = d
	i = g
	s = bd
	l = c
	n = B
	o = e9
	p = X
	q = e
	goto a
r:
	r = X
	af = B
cI:
	if b7 != 0 {
		fu = bA
		goto aE
	}
	fs = 0
	ft = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if fs <= ft {
		fu = ft
		goto aE
	}
	h = b
	k = d
	i = g
	s = 287
	l = c
	n = af
	o = fs
	p = r
	q = e
	goto a
cJ:
	lv = m.Env.PyUnicode_Equal(m, ae, bB)
	a = m.M
	bC = base.B2i32(lv != 0)
	goto t
s:
	av = m.Env.PyObject_RichCompare(m, ae, bB, int32(2))
	a = m.M
	if av == 0 {
		ar = bd
		as = X
		at = B
		goto e
	}
	lq = m.G9
	if av == lq {
		goto aF
	}
	lr = m.G10
	if av == lr {
		goto aF
	}
	ls = m.G5
	if av != ls {
		goto cK
	}
aF:
	lt = m.G9
	cR = base.B2i32(av == lt)
cL:
	fl = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fl {
		goto aG
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fm
	if fm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aG:
	fn = 0
	if fn <= cR {
		bC = cR
		goto t
	}
	h = b
	k = d
	i = g
	s = bd
	l = c
	n = B
	o = fn
	p = X
	q = e
	goto a
cH:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	ln = m.G29
	if cQ == ln {
		goto s
	}
	lo = m.G28
	if cQ != lo {
		goto cM
	}
	if ae != bB {
		goto s
	}
	bC = 1
	goto t
cM:
	lp = m.G27
	if cQ != lp {
		goto s
	}
	if ae != bB {
		goto cJ
	}
	bC = 1
	goto t
cK:
	lu = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	cR = lu
	goto cL
cN:
	if f5 != 0 {
		goto cO
	}
	A = r
u:
	mq = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[134])))
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(mr)+72))
	if gw == 0 {
		goto cP
	}
	ms = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, l0, gv)
	a = m.M
	ah = ms
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bH = 306
	if ah == 0 {
		u = d
		v = bH
		w = c
		x = f
		y = A
		z = e
		goto b
	}
	mu = m.G9
	if ah == mu {
		goto aH
	}
	mv = m.G10
	if ah == mv {
		goto aH
	}
	mw = m.G5
	if ah != mw {
		goto cR
	}
aH:
	mx = m.G9
	gz = base.B2i32(ah == mx)
cS:
	gA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gA {
		goto aI
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gB
	if gB != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aI:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gC
	cU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gz == gC {
		c4 = cU
		t = A
		goto M
	}
	if cU == 0 {
		ab = c
		G = d
		B = f
		H = e
		ac = A
		goto n
	}
	my = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(my+cU<<2+-4)))
	cf = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cf {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cf + 1
	if cf == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cf + 2
aJ:
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gD
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am
	ai = m.Env.PyObject_VectorcallMethod(m, mA, b+32, int32(-2147483647), gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	gE = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gE {
		goto N
	}
	cV = gE + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cV
	if cV != 0 {
		gG = cV
		goto cT
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gF {
		goto N
	}
	gG = gF
cT:
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gH
	if gH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
N:
	if ai == 0 {
		u = d
		v = bH
		w = c
		x = f
		y = A
		z = e
		goto b
	}
	mB = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[136])))
	mC = m.G5
	if bI != mC {
		goto cU
	}
	mD = m.G5
	if ai != mD {
		goto v
	}
	bJ = 1
w:
	gL = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gL {
		goto aK
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gM
	if gM != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aK:
	gN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gN
	cY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bJ == gN {
		c4 = cY
		t = A
		goto M
	}
	if cY == 0 {
		goto cV
	}
	mN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(mN+cY<<2+-4)))
	gO = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gO {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gO + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cg
	bK = cg
cX:
	c0 = 307
	gP = m.Env.PyObject_Size(m, bK)
	a = m.M
	if gP == -1 {
		u = d
		v = c0
		w = c
		x = f
		y = A
		z = e
		goto b
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < gQ {
		goto aL
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = gR
	if gR != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aL:
	c1 = m.Env.PyLong_FromSsize_t(m, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c1
	if c1 == 0 {
		u = d
		v = c0
		w = c
		x = f
		y = A
		z = e
		goto b
	}
	c2 = Fn10032(m, A, c1, 1)
	a = m.M
	if c2 == 0 {
		u = d
		v = c0
		w = c
		x = f
		y = A
		z = e
		goto b
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	gS = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < gS {
		goto aM
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = gT
	if gT != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gU {
		goto aN
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gV
	if gV != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aN:
	gW = 0
	mO = Fn10033(m, c)
	a = m.M
	if gW <= mO {
		goto cY
	}
	h = b
	k = d
	i = g
	s = 308
	l = c
	n = f
	o = gW
	p = c2
	q = e
	goto a
aE:
	if fu == 0 {
		f = af
		goto aO
	}
	be = Fn10008(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = be
	ca = 288
	if be == 0 {
		ar = ca
		as = r
		at = af
		goto e
	}
	fv = m.Env.PyObject_Size(m, be)
	a = m.M
	if fv == -1 {
		ar = ca
		as = r
		at = af
		goto e
	}
	fw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fw {
		goto aP
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fx
	if fx != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aP:
	cb = m.Env.PyLong_FromSsize_t(m, fv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cb
	if cb == 0 {
		ar = ca
		as = r
		at = af
		goto e
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	lz = m.G28
	if ly == lz {
		C = cb
		goto aQ
	}
	fy = 0
	lA = Fn10034(m, b+60)
	a = m.M
	if fy <= lA {
		goto cZ
	}
	h = b
	k = d
	i = g
	s = ca
	l = c
	n = af
	o = fy
	p = r
	q = e
	goto a
aR:
	goto cN
c0:
	lC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lD = m.G32
	if lC != lD {
		goto c1
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	lE = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if fH <= lE>>1 {
		goto c2
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fI
	lF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	lG = *(*int32)(unsafe.Add(a, uint32(lF+fI<<2)))
	ag = lG
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	fJ = 292
	if ag == 0 {
		bs = fJ
		bt = bD
		goto j
	}
	fK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fK <= cc {
		goto aT
	}
	if cc <= fK>>1 {
		goto aT
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fL {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fL + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cc + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lJ+cc<<2))) = ag
c4:
	fM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fM {
		goto aU
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fN
	if fN != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	lL = m.G5
	if r == lL {
		goto c5
	}
	lM = m.G5
	if C == lM {
		goto O
	}
	fO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 15 < uint32(fO) {
		goto c6
	}
	lN = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fP = lN * (1 - fO&3)
	if fP != 0 {
		goto c7
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fQ {
		Y = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = fQ + 1
	Y = C
f:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	if Y != 0 {
		goto c8
	}
	bs = 293
	bt = bD
	goto j
aO:
	if b7 != 0 {
		f5 = bA
		goto aR
	}
	fF = 0
	fG = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if fF <= fG {
		f5 = fG
		goto aR
	}
	h = b
	k = d
	i = g
	s = 301
	l = c
	n = f
	o = fF
	p = r
	q = e
	goto a
aQ:
	if af == 0 {
		goto P
	}
	fz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fz {
		goto P
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fA
	if fA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
P:
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cS
	bf = Fn10035(m, r, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	fB = 291
	if bf == cS {
		bs = fB
		bt = cS
		goto j
	}
	bD = 0
	fC = Fn10036(m, bf, e)
	a = m.M
	if fC < bD {
		bs = fB
		bt = bD
		goto j
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fD {
		goto aV
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fE
	if fE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if fC != 0 {
		goto c0
	}
	f = C
	goto aO
cZ:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = lB
	goto aQ
c1:
	lI = Fn10016(m, l1)
	a = m.M
	ag = lI
	goto aS
c2:
	lH = Fn10015(m, l1)
	a = m.M
	ag = lH
	goto aS
aT:
	lK = m.Env.PyList_Append(m, c, ag)
	a = m.M
	if lK == -1 {
		bs = fJ
		bt = bD
		goto j
	}
	goto c4
c5:
	l8 = m.G5
	l9 = m.Env.PyNumber_InPlaceAdd(m, l8, C)
	a = m.M
	Y = l9
	goto f
O:
	lT = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(lT)+48))
	if fX == 0 {
		goto x
	}
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	if fY == 0 {
		goto x
	}
	lU = m.G37
	fZ = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, r, C)
	a = m.M
	if lU != fZ {
		Y = fZ
		goto f
	}
	lV = m.G37
	f0 = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < f0 {
		goto x
	}
	lW = m.G37
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = f1
	if f1 != 0 {
		goto x
	}
	lX = m.G37
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 15659
	lY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+12))
	l2 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lZ
	l4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 32
	l5 = m.G12
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_Format(m, l6, l4+104678, b+16)
	a = m.M
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f2
	bs = 293
	bt = f2
	goto j
aW:
	lR = m.G28
	fV = *(*int32)(unsafe.Add(a, uint32(lR)+48))
	if fV == 0 {
		goto O
	}
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	if fW == 0 {
		goto O
	}
	lS = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, r, C)
	a = m.M
	Y = lS
	goto f
c6:
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if lQ&1 == 0 {
		goto aW
	}
	fU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fU {
		Y = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fU + 1
	Y = r
	goto f
c7:
	fR = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 15 < uint32(fR) {
		goto aW
	}
	lO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fS = lO * (1 - fR&3)
	if fS != 0 {
		goto c9
	}
	fT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fT {
		Y = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fT + 1
	Y = r
	goto f
c9:
	lP = m.Env.PyLong_FromSsize_t(m, fS+fP)
	a = m.M
	Y = lP
	goto f
c8:
	f3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f3 {
		goto aX
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f4
	if f4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	r = Y
	af = C
	goto cI
cO:
	bg = Fn10008(m, l1, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg
	cd = 301
	if bg == 0 {
		ar = cd
		as = r
		at = f
		goto e
	}
	f6 = m.Env.PyObject_Size(m, bg)
	a = m.M
	if f6 == -1 {
		ar = cd
		as = r
		at = f
		goto e
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < f7 {
		goto aY
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = f8
	if f8 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aY:
	bh = m.Env.PyLong_FromSsize_t(m, f6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bh
	if bh == 0 {
		ar = cd
		as = r
		at = f
		goto e
	}
	aW = 0
	f9 = Fn10017(m, bh, e)
	a = m.M
	if !(aW <= f9) {
		h = b
		k = d
		i = g
		s = cd
		l = c
		n = f
		o = aW
		p = r
		q = e
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ga {
		goto aZ
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = gb
	if gb != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aZ:
	if f9 == 0 {
		A = r
		goto u
	}
	gc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gc {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gc + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	bE = m.Env.PyObject_VectorcallMethod(m, mb, b+32, int32(-2147483643), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	gd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gd {
		goto a0
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ge
	if ge != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a0:
	if bE == 0 {
		h = b
		k = d
		i = g
		s = 302
		l = c
		n = f
		o = aW
		p = r
		q = e
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gf {
		goto a1
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = gg
	if gg != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	gh = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[138])))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[139])))
	md = m.Env.PyObject_GetOptionalAttr(m, mc, gi, b+32)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if bF != 0 {
		goto db
	}
	gj = 303
	me = m.Env.PyErr_Occurred(m)
	a = m.M
	if me == 0 {
		goto dc
	}
	h = b
	k = d
	i = g
	s = gj
	l = c
	n = f
	o = aW
	p = r
	q = e
	goto a
db:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	gk = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[140])))
	cT = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[141])))
	if cT != mj {
		goto dd
	}
	gl = 24
de:
	gm = *(*int32)(unsafe.Add(a, uint32(ce+gl)))
	if gm == 0 {
		goto a2
	}
	mm = m.T0[gm].(func(*base.Module, int32, int32, int32, int32) int32)(m, ce, cM, -2147483646, 0)
	a = m.M
	bi = mm
df:
	gn = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gn {
		goto a3
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gp
	if gp != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
a3:
	gq = 303
	if bi != 0 {
		goto dg
	}
	h = b
	k = d
	i = g
	s = gq
	l = c
	n = f
	o = aW
	p = r
	q = e
	goto a
dc:
	*(*int32)(unsafe.Add(a, uint32(b))) = gi
	mf = m.G1
	mg = m.G13
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, mf+67487, b)
	a = m.M
	h = b
	k = d
	i = g
	s = gj
	l = c
	n = f
	o = aW
	p = r
	q = e
	goto a
a2:
	mn = m.Env.PyObject_VectorcallDict(m, ce, cM, int32(-2147483646), int32(0))
	a = m.M
	bi = mn
	goto df
dd:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+85)))
	if mk&8 == 0 {
		goto a2
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cT)+28))
	gl = ml
	goto de
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	mo = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	bG = Fn9916(m, mp, cM, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	gr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gr {
		goto a4
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gs
	if gs != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a4:
	if bG == 0 {
		h = b
		k = d
		i = g
		s = gq
		l = c
		n = f
		o = aW
		p = r
		q = e
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gt {
		A = bG
		goto u
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gu
	if gu != 0 {
		A = bG
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	A = bG
	goto u
cP:
	mt = m.Env.PyObject_GetAttr(m, l0, gv)
	a = m.M
	ah = mt
	goto cQ
cR:
	gx = 0
	gy = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	if gy < gx {
		h = b
		k = d
		i = g
		s = bH
		l = c
		n = f
		o = gx
		p = A
		q = e
		goto a
	}
	gz = gy
	goto cS
M:
	if c4 == 0 {
		ab = c
		G = d
		B = f
		H = e
		ac = t
		goto n
	}
	mQ = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[127])))
	mR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(mR)+72))
	if gY == 0 {
		goto dh
	}
	mS = m.T0[gY].(func(*base.Module, int32, int32) int32)(m, l0, gX)
	a = m.M
	bj = mS
di:
	if bj != 0 {
		goto dj
	}
	u = d
	v = 311
	w = c
	x = f
	y = t
	z = e
	goto b
dk:
	mM = m.Env.PyUnicode_Equal(m, ai, bI)
	a = m.M
	bJ = base.B2i32(mM != 0)
	goto w
v:
	aw = m.Env.PyObject_RichCompare(m, ai, bI, int32(2))
	a = m.M
	if aw == 0 {
		u = d
		v = bH
		w = c
		x = f
		y = A
		z = e
		goto b
	}
	mH = m.G9
	if aw == mH {
		goto a5
	}
	mI = m.G10
	if aw == mI {
		goto a5
	}
	mJ = m.G5
	if aw != mJ {
		goto dl
	}
a5:
	mK = m.G9
	cX = base.B2i32(aw == mK)
dm:
	gI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gI {
		goto a6
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gJ
	if gJ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a6:
	gK = 0
	if gK <= cX {
		bJ = cX
		goto w
	}
	h = b
	k = d
	i = g
	s = bH
	l = c
	n = f
	o = gK
	p = A
	q = e
	goto a
cU:
	cW = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	mE = m.G29
	if cW == mE {
		goto v
	}
	mF = m.G28
	if cW != mF {
		goto dn
	}
	if ai != bI {
		goto v
	}
	bJ = 1
	goto w
dn:
	mG = m.G27
	if cW != mG {
		goto v
	}
	if ai != bI {
		goto dk
	}
	bJ = 1
	goto w
dl:
	mL = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	cX = mL
	goto dm
cV:
	cZ = Fn10011(m, c, -1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cZ
	if cZ != 0 {
		bK = cZ
		goto cX
	}
	u = d
	v = 307
	w = c
	x = f
	y = A
	z = e
	goto b
cY:
	mP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = mP
	t = c2
	goto M
dh:
	mT = m.Env.PyObject_GetAttr(m, l0, gX)
	a = m.M
	bj = mT
	goto di
dj:
	gZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gZ {
		goto a7
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g0
	if g0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a7:
	mU = m.G5
	if bj == mU {
		goto Q
	}
	g1 = 312
	g2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if g2 == -1 {
		u = d
		v = g1
		w = c
		x = f
		y = t
		z = e
		goto b
	}
	K = m.Env.PyLong_FromSsize_t(m, g2+1)
	a = m.M
	if K == 0 {
		u = d
		v = g1
		w = c
		x = f
		y = t
		z = e
		goto b
	}
	mV = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[127])))
	mW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if g4 == 0 {
		goto do
	}
	mX = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, l0, g3)
	a = m.M
	L = mX
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	if L != 0 {
		goto dq
	}
	N = b
	O = d
	P = g
	Q = 312
	R = c
	S = K
	T = f
	U = 0
	V = t
	W = e
	goto d
y:
	j = t
dr:
	hO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if hO == 0 {
		goto ds
	}
	ns = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(ns+hO<<2+-4)))
	ci = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ci {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ci + 1
	if ci == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = ci + 2
a8:
	hP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hP
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = m.Env.PyObject_VectorcallMethod(m, nu, b+32, int32(-2147483647), hP)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if hQ < 1073741824 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
R:
	dj = 0
	if aq != 0 {
		goto du
	}
	h = b
	k = d
	i = g
	s = 322
	l = c
	n = f
	o = dj
	p = j
	q = e
	goto a
Q:
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[136])))
	dg = m.Env.PyUnicode_Join(m, np, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dg
	hJ = 319
	if dg == 0 {
		u = d
		v = hJ
		w = c
		x = f
		y = t
		z = e
		goto b
	}
	ax = m.Env.PyNumber_Add(m, d, dg)
	a = m.M
	if ax == 0 {
		u = d
		v = hJ
		w = c
		x = f
		y = t
		z = e
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	hK = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < hK {
		goto a9
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = hL
	if hL != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hM <= ch {
		goto ba
	}
	if ch <= hM>>1 {
		goto ba
	}
	hN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hN {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = hN + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ch + 1
	nq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(nq+ch<<2))) = ax
	goto au
do:
	mY = m.Env.PyObject_GetAttr(m, l0, g3)
	a = m.M
	L = mY
	goto dp
dq:
	mZ = m.G5
	if K == mZ {
		goto bb
	}
	c5 = 0
	if K == L {
		aX = c5
		goto k
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m0 = m.G28
	if g5 != m0 {
		goto dw
	}
	bL = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if bL != c6 {
		goto dx
	}
	bM = int32(uint32(bL) >> 3)
dy:
	if bM == 0 {
		aX = c5
		goto k
	}
	if bM == 1 {
		goto dz
	}
	hb = bM << 2
	hc = 8
	c8 = L + hb + hc
	c9 = bM
	da = K + hb + hc
dA:
	m1 = *(*int32)(unsafe.Add(a, uint32(da)))
	m2 = *(*int32)(unsafe.Add(a, uint32(c8)))
	db = m1 - m2
	if uint32(c9) < 2 {
		bN = db
		goto bc
	}
	hd = -4
	if db == 0 {
		c8 = c8 + hd
		c9 = c9 + -1
		da = da + hd
		goto dA
	}
	bN = db
bc:
	if bN == 0 {
		aX = c5
		goto k
	}
	if bL&2 != 0 {
		goto dB
	}
	hf = bN
dC:
	hg = hf
dD:
	aX = int32(uint32(hg) >> 31)
k:
	hh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hh {
		goto bd
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hi
	if hi != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bd:
	hj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hj {
		goto be
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hk
	if hk != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if aX != 0 {
		goto Q
	}
	if b7 != 0 {
		hn = bA
		goto bf
	}
	hl = 0
	hm = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if hl <= hm {
		hn = hm
		goto bf
	}
	h = b
	k = d
	i = g
	s = 313
	l = c
	n = f
	o = hl
	p = t
	q = e
	goto a
dz:
	m7 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	bN = m7 - m8
	goto bc
bg:
	he = 0
	if dc < he {
		dr = b
		ds = d
		dt = g
		du = 312
		dv = c
		dw = K
		dx = f
		dy = he
		dz = t
		dA = e
		goto X
	}
	aX = dc
	goto k
bb:
	m5 = m.Env.PyObject_RichCompare(m, K, L, int32(0))
	a = m.M
	m6 = Fn10004(m, m5)
	a = m.M
	dc = m6
	goto bg
dw:
	m3 = m.G29
	if g5 != m3 {
		goto bb
	}
	m4 = Fn10037(m, K, L)
	a = m.M
	dc = m4
	goto bg
dx:
	g6 = 3
	c7 = bL & g6
	g7 = c6 & g6
	if !(uint32(c7) <= uint32(g7)) {
		aX = 1
		goto k
	}
	if !(uint32(g7) <= uint32(c7)) {
		aX = 0
		goto k
	}
	g8 = 3
	g9 = int32(uint32(bL) >> (uint(g8) % 32))
	ha = (g9 - int32(uint32(c6)>>(uint(g8)%32))) * (1 - c7)
	if ha != 0 {
		hg = ha
		goto dD
	}
	bM = g9
	goto dy
dB:
	hf = 0 - bN
	goto dC
bf:
	if hn == 0 {
		goto bh
	}
	m9 = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[134])))
	na = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(na)+72))
	if hp == 0 {
		goto dE
	}
	nb = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, l0, ho)
	a = m.M
	aj = nb
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	hq = 314
	dd = 0
	if aj == dd {
		h = b
		k = d
		i = g
		s = hq
		l = c
		n = f
		o = dd
		p = t
		q = e
		goto a
	}
	nd = m.G9
	if aj == nd {
		goto bi
	}
	ne = m.G10
	if aj == ne {
		goto bi
	}
	nf = m.G5
	if aj != nf {
		goto dG
	}
bi:
	ng = m.G9
	hs = base.B2i32(aj == ng)
dH:
	ht = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ht {
		goto bj
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hu
	if hu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bj:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hv
	if hs == hv {
		goto y
	}
	nh = m.Env.PyObject_Size(m, l1)
	a = m.M
	switch nh + 1 {
	case 0:
		h = b
		k = d
		i = g
		s = 315
		l = c
		n = f
		o = dd
		p = t
		q = e
		goto a
	default:
		goto y
	case 2:
		goto dI
	}
bh:
	hH = 0
	hI = Fn10036(m, t, e)
	a = m.M
	if hH <= hI {
		goto dJ
	}
	h = b
	k = d
	i = g
	s = 316
	l = c
	n = f
	o = hH
	p = t
	q = e
	goto a
dE:
	nc = m.Env.PyObject_GetAttr(m, l0, ho)
	a = m.M
	aj = nc
	goto dF
dG:
	hr = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if hr < 0 {
		u = d
		v = hq
		w = c
		x = f
		y = t
		z = e
		goto b
	}
	hs = hr
	goto dH
dI:
	de = 316
	bO = 0
	an = Fn10008(m, l1, bO, bO)
	a = m.M
	if an == bO {
		h = b
		k = d
		i = g
		s = de
		l = c
		n = f
		o = bO
		p = t
		q = e
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hw {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = hw + 1
dK:
	hx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hx
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = m.Env.PyObject_VectorcallMethod(m, nj, b+32, int32(-2147483647), hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	hy = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hy {
		goto S
	}
	df = hy + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = df
	if df != 0 {
		hA = df
		goto dL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hz {
		goto S
	}
	hA = hz
dL:
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hB
	if hB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
S:
	if ao == 0 {
		h = b
		k = d
		i = g
		s = de
		l = c
		n = f
		o = bO
		p = t
		q = e
		goto a
	}
	nk = m.G9
	if ao == nk {
		goto bk
	}
	nl = m.G10
	if ao == nl {
		goto bk
	}
	nm = m.G5
	if ao != nm {
		goto dM
	}
bk:
	nn = m.G9
	hE = base.B2i32(ao == nn)
dN:
	hF = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hF {
		goto bl
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hG
	if hG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	if hE != 0 {
		goto y
	}
	goto bh
dM:
	hC = 0
	hD = m.Env.PyObject_IsTrue(m, ao)
	a = m.M
	if hD < hC {
		h = b
		k = d
		i = g
		s = de
		l = c
		n = f
		o = hC
		p = t
		q = e
		goto a
	}
	hE = hD
	goto dN
dJ:
	if hI == 0 {
		goto y
	}
	goto Q
ba:
	nr = m.Env.PyList_Append(m, g, ax)
	a = m.M
	if nr != -1 {
		goto au
	}
	cl = 319
	cm = ax
	cn = t
	goto q
dO:
	h = b
	k = d
	i = g
	s = 328
	l = c
	n = f
	o = jc
	p = dp
	q = e
	goto a
T:
	i5 = m.Env.PyObject_Size(m, a4)
	a = m.M
	if i5 == -1 {
		jf = a4
		goto ax
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < i6 {
		goto bm
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = i7
	if i7 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bm:
	br = m.Env.PyLong_FromSsize_t(m, i5)
	a = m.M
	if br != 0 {
		goto dP
	}
	u = d
	v = 327
	w = c
	x = f
	y = j
	z = e
	goto b
U:
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	az = d
	aA = c
	aB = f
	aC = do
	aD = j
	aE = e
	goto h
bn:
	iI = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iI {
		goto bo
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iJ
	if iJ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bo:
	if iH == 0 {
		goto bp
	}
	nY = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[130])))
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(nZ)+72))
	if iL == 0 {
		goto dQ
	}
	n0 = m.T0[iL].(func(*base.Module, int32, int32) int32)(m, l0, iK)
	a = m.M
	a2 = n0
dR:
	if a2 != 0 {
		goto dS
	}
	h = b
	k = d
	i = g
	s = 323
	l = c
	n = f
	o = dj
	p = j
	q = e
	goto a
ds:
	nz = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if nz != 0 {
		goto dT
	}
	aH = 0
dU:
	nR = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[130])))
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iy = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if iy == 0 {
		goto dV
	}
	nT = m.T0[iy].(func(*base.Module, int32, int32) int32)(m, l0, ix)
	a = m.M
	ay = nT
dW:
	iz = 336
	if ay == 0 {
		h = b
		k = d
		i = g
		s = iz
		l = c
		n = f
		o = aH
		p = j
		q = e
		goto a
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iA {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = iA + 1
dX:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dl
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ay
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[131])))
	bl = m.Env.PyObject_VectorcallMethod(m, nW, b+32, int32(-2147483647), dl)
	a = m.M
	Fn9903(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dl
	iB = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iB {
		goto bq
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = iC
	if iC != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bq:
	if bl == 0 {
		h = b
		k = d
		i = g
		s = iz
		l = c
		n = f
		o = aH
		p = j
		q = e
		goto a
	}
	bm = Fn10039(m, d, bl)
	a = m.M
	if bm != 0 {
		goto dY
	}
	N = b
	O = d
	P = g
	Q = 336
	R = c
	S = bl
	T = f
	U = aH
	V = j
	W = e
	goto d
dt:
	di = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = di
	if di == 0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hS = di
d0:
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hT
	if hT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto R
dZ:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	hR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hR {
		goto R
	}
	hS = hR
	goto d0
du:
	nv = m.G9
	if aq == nv {
		goto br
	}
	nw = m.G10
	if aq == nw {
		goto br
	}
	nx = m.G5
	if aq != nx {
		goto d1
	}
br:
	ny = m.G9
	iH = base.B2i32(aq == ny)
	goto bn
d1:
	hU = 0
	hV = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	if hU <= hV {
		iH = hV
		goto bn
	}
	jh = 322
	ji = aq
	jj = hU
	jk = j
	goto av
dT:
	hW = -1
	hX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hY = hX + hW
	if uint32(hX) <= uint32(hY) {
		goto d2
	}
	nA = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(nA+hY<<2)))
	hZ = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hZ {
		h0 = cj
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hZ + 1
	Z = cj
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	h1 = 331
	if Z == 0 {
		u = d
		v = h1
		w = c
		x = f
		y = j
		z = e
		goto b
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h2 {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = h2 + 1
d4:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h3
	nC = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	F = m.Env.PyObject_VectorcallMethod(m, nD, b+32, int32(-2147483647), h3)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h4 {
		goto V
	}
	dk = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dk
	if dk != 0 {
		h6 = dk
		goto d5
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < h5 {
		goto V
	}
	h6 = h5
d5:
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = h7
	if h7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
V:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h8
	if F == h8 {
		u = d
		v = h1
		w = c
		x = f
		y = j
		z = e
		goto b
	}
	h9 = 332
	ia = m.Env.PyObject_Size(m, F)
	a = m.M
	if ia == -1 {
		h = b
		k = d
		i = g
		s = h9
		l = c
		n = f
		o = F
		p = j
		q = e
		goto a
	}
	nE = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[130])))
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if ic == 0 {
		goto d6
	}
	nG = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, l0, ib)
	a = m.M
	aY = nG
d7:
	if aY == 0 {
		h = b
		k = d
		i = g
		s = h9
		l = c
		n = f
		o = F
		p = j
		q = e
		goto a
	}
	id = m.Env.PyObject_Size(m, aY)
	a = m.M
	if id != -1 {
		goto d8
	}
	N = b
	O = d
	P = g
	Q = 332
	R = c
	S = aY
	T = f
	U = F
	V = j
	W = e
	goto d
bs:
	Z = h0
	goto d3
d2:
	nB = Fn10011(m, g, hW)
	a = m.M
	h0 = nB
	goto bs
d6:
	nH = m.Env.PyObject_GetAttr(m, l0, ib)
	a = m.M
	aY = nH
	goto d7
d8:
	ie = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ie {
		goto bt
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ig
	if ig != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bt:
	aZ = m.Env.PyLong_FromSsize_t(m, id+ia)
	a = m.M
	if aZ == 0 {
		h = b
		k = d
		i = g
		s = 332
		l = c
		n = f
		o = F
		p = j
		q = e
		goto a
	}
	nI = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[124])))
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(nJ)+72))
	if ii == 0 {
		goto d9
	}
	nK = m.T0[ii].(func(*base.Module, int32, int32) int32)(m, l0, ih)
	a = m.M
	a0 = nK
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	if a0 != 0 {
		goto eb
	}
	N = b
	O = d
	P = g
	Q = 333
	R = c
	S = aZ
	T = f
	U = F
	V = j
	W = e
	goto d
d9:
	nL = m.Env.PyObject_GetAttr(m, l0, ih)
	a = m.M
	a0 = nL
	goto ea
eb:
	ij = Fn10038(m, aZ, a0)
	a = m.M
	if !(0 <= ij) {
		N = b
		O = d
		P = g
		Q = 332
		R = c
		S = aZ
		T = f
		U = F
		V = j
		W = e
		goto d
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ik {
		goto bu
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = il
	if il != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bu:
	im = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < im {
		goto bv
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = in
	if in != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bv:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = io
	if ij == io {
		aH = F
		goto dU
	}
	nM = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[130])))
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if iq == 0 {
		goto ec
	}
	nO = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, l0, ip)
	a = m.M
	a1 = nO
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	ir = 334
	if a1 == 0 {
		h = b
		k = d
		i = g
		s = ir
		l = c
		n = f
		o = F
		p = j
		q = e
		goto a
	}
	bk = Fn10039(m, F, a1)
	a = m.M
	if bk == 0 {
		h = b
		k = d
		i = g
		s = ir
		l = c
		n = f
		o = F
		p = j
		q = e
		goto a
	}
	is = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < is {
		goto bw
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = it
	if it != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bw:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iu
	nQ = Fn10019(m, g, bk)
	a = m.M
	if iu <= nQ {
		goto ee
	}
	N = b
	O = d
	P = g
	Q = 334
	R = c
	S = bk
	T = f
	U = F
	V = j
	W = e
	goto d
ec:
	nP = m.Env.PyObject_GetAttr(m, l0, ip)
	a = m.M
	a1 = nP
	goto ed
ee:
	iv = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < iv {
		az = d
		aA = c
		aB = f
		aC = F
		aD = j
		aE = e
		goto h
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = iw
	if iw == 0 {
		dn = bk
		do = F
		goto U
	}
	az = d
	aA = c
	aB = f
	aC = F
	aD = j
	aE = e
	goto h
dV:
	nU = m.Env.PyObject_GetAttr(m, l0, ix)
	a = m.M
	ay = nU
	goto dW
dY:
	iD = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iD {
		goto bx
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = iE
	if iE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bx:
	nX = Fn10025(m, g, bm)
	a = m.M
	if nX == -1 {
		bQ = 336
		a5 = bm
		bR = j
		bS = c
		bT = 0
		bU = f
		bV = d
		bW = e
		bX = aH
		goto l
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iF {
		az = d
		aA = c
		aB = f
		aC = aH
		aD = j
		aE = e
		goto h
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iG
	if iG != 0 {
		az = d
		aA = c
		aB = f
		aC = aH
		aD = j
		aE = e
		goto h
	}
	dn = bm
	do = aH
	goto U
bp:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i2 == 0 {
		goto ef
	}
	oa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(oa+i2<<2+-4)))
	i3 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < i3 {
		a4 = ck
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = i3 + 1
	a4 = ck
	goto T
dQ:
	n1 = m.Env.PyObject_GetAttr(m, l0, iK)
	a = m.M
	a2 = n1
	goto dR
dS:
	iM = m.Env.PyObject_Size(m, a2)
	a = m.M
	if iM == -1 {
		jg = a2
		goto aw
	}
	iN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iN {
		goto by
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = iO
	if iO != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
by:
	bn = m.Env.PyLong_FromSsize_t(m, iM)
	a = m.M
	if bn == 0 {
		u = d
		v = 323
		w = c
		x = f
		y = j
		z = e
		goto b
	}
	bo = Fn10035(m, j, bn)
	a = m.M
	if bo == 0 {
		jg = bn
		goto aw
	}
	iP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iP {
		goto bz
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iQ
	if iQ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bz:
	iR = Fn10036(m, bo, e)
	a = m.M
	if !(0 <= iR) {
		N = b
		O = d
		P = g
		Q = 323
		R = c
		S = bo
		T = f
		U = 0
		V = j
		W = e
		goto d
	}
	iS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iS {
		goto bA
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = iT
	if iT != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bA:
	if iR == 0 {
		goto bp
	}
	n2 = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[130])))
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if iV == 0 {
		goto eg
	}
	n4 = m.T0[iV].(func(*base.Module, int32, int32) int32)(m, l0, iU)
	a = m.M
	a3 = n4
eh:
	if a3 != 0 {
		goto ei
	}
	u = d
	v = 324
	w = c
	x = f
	y = j
	z = e
	goto b
eg:
	n5 = m.Env.PyObject_GetAttr(m, l0, iU)
	a = m.M
	a3 = n5
	goto eh
ei:
	n6 = Fn10025(m, c, a3)
	a = m.M
	if n6 == -1 {
		N = b
		O = d
		P = g
		Q = 324
		R = c
		S = a3
		T = f
		U = 0
		V = j
		W = e
		goto d
	}
	iW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iW {
		goto bB
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iX
	if iX != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bB:
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[136])))
	bp = m.Env.PyUnicode_Join(m, n8, c)
	a = m.M
	if bp == 0 {
		u = d
		v = 325
		w = c
		x = f
		y = j
		z = e
		goto b
	}
	bq = m.Env.PyNumber_Add(m, d, bp)
	a = m.M
	if bq == 0 {
		N = b
		O = d
		P = g
		Q = 325
		R = c
		S = bp
		T = f
		U = 0
		V = j
		W = e
		goto d
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iY {
		goto bC
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = iZ
	if iZ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bC:
	n9 = Fn10025(m, g, bq)
	a = m.M
	if n9 == -1 {
		cl = 325
		cm = bq
		cn = j
		goto q
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if !(i0 <= 1073741823) {
		az = d
		aA = c
		aB = f
		aC = 0
		aD = j
		aE = e
		goto h
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = i1
	dm = 0
	if i1 == dm {
		dn = bq
		do = dm
		goto U
	}
	az = d
	aA = c
	aB = f
	aC = dm
	aD = j
	aE = e
	goto h
ef:
	i4 = Fn10011(m, c, -1)
	a = m.M
	if i4 != 0 {
		a4 = i4
		goto T
	}
	h = b
	k = d
	i = g
	s = 327
	l = c
	n = f
	o = dj
	p = j
	q = e
	goto a
dP:
	dp = Fn10032(m, j, br, 1)
	a = m.M
	if dp == 0 {
		jf = br
		goto ax
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < i8 {
		goto bD
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = i9
	if i9 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bD:
	ja = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ja {
		goto bE
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jb
	if jb != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bE:
	jc = 0
	ob = Fn10033(m, c)
	a = m.M
	if jc <= ob {
		j = dp
		goto dr
	}
	goto dO
cp:
	je = jd + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = je
	cp = b
	cq = az
	dB = g
	cr = g
	dC = je
	cs = aA
	ct = aB
	cu = aC
	cv = aD
	cw = aE
	goto W
bG:
	oc = *(*int32)(unsafe.Add(a, uint32(i)))
	cp = h
	cq = k
	dB = i
	cr = 0
	dC = oc
	cs = l
	ct = n
	cu = o
	cv = p
	cw = q
	goto W
}
