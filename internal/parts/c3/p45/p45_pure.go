//go:build !arm64 && !amd64

package p45

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p44"
	"unsafe"
)

func Fn812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dh + 41915
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dh + 21592
	pP = m.G15
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.Env.PyErr_Format(m, pQ, dh+102398, b+48)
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
	Fn632(m, pJ+41842, 438, pJ+1605)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gg + 41915
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gg + 21592
	sZ = m.G15
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_Format(m, s0, gg+102398, b+80)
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
	Fn632(m, iJ+41842, 440, iJ+1605)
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
	pT = Fn760(m, l3, is, b+128, gw, b+112, l2, dg, pS+41915, gw)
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
	pO = Fn760(m, l3, is, b+128, gr, b+112, l2, dg, pN+41915, gr)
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
	p5 = m.G28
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
	n = Fn628(m, cA, iS, iT, gD)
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
	p8 = m.G9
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
	qb = Fn798(m, af, i2)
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
	Fn632(m, oY+41842, fZ, oY+1605)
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
	Fn632(m, o0+41842, f4, o0+1605)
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
	p1 = m.G17
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = m.Env.PyErr_GivenExceptionMatches(m, iM, p2)
	a = m.M
	if p3 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	iN = Fn635(m, gA)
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
	sU = Fn778(m)
	a = m.M
	if sU != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dC
	sV = m.G1
	sW = m.G35
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_Format(m, sX, sV+44210, b+32)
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
	qf = m.G12
	if jc == qf {
		goto b7
	}
	qg = m.G29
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
	qk = m.G12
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
	qm = m.G30
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = Fn656(m, jq, qn)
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
	qr = m.G9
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
	qu = Fn798(m, aL, jC)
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
	Fn602(m, me)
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
	rC = m.G9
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
	rF = Fn798(m, d, lk)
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
	qF = m.G9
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
	qI = Fn798(m, j, jP)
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
	Fn602(m, a4)
	a = m.M
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gP
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	I = Fn628(m, qz, b+132, -2147483647, gP)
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
	qA = m.G23
	if I == qA {
		goto aN
	}
	qB = m.G24
	if I == qB {
		goto aN
	}
	qC = m.G5
	if I != qC {
		goto cL
	}
aN:
	qD = m.G23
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
	jM = Fn752(m, f, 0)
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
	qK = m.G23
	if G == qK {
		goto aO
	}
	qL = m.G24
	if G == qL {
		goto aO
	}
	qM = m.G5
	if G != qM {
		goto cM
	}
aO:
	qN = m.G23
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
	qO = m.G9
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
	qR = Fn798(m, d, jZ)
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
	qT = m.G9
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
	qW = Fn798(m, d, j1)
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
	qY = m.G9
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
	q1 = Fn798(m, d, j3)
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
	q3 = m.G9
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
	q6 = Fn798(m, j, j5)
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
	rd = m.G9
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
	rg = Fn798(m, j, kf)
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
	q8 = m.G9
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
	rb = Fn798(m, j, j8)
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
	rk = m.G9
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
	rn = Fn798(m, d, km)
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
	rp = m.G9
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
	rs = Fn798(m, d, ko)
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
	ru = m.G9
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
	rx = Fn798(m, d, kq)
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
	rA = m.G28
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
	Fn602(m, dq)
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
	rH = m.G9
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
	rK = Fn798(m, d, lm)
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
	rR = m.G9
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
	rU = Fn798(m, d, lu)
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
	rM = m.G9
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
	rP = Fn798(m, d, lp)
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
	r7 = m.G28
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
	rW = m.G9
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
	rZ = Fn798(m, d, lw)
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
	r1 = m.G9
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
	r4 = Fn798(m, d, ly)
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
	Fn602(m, ds)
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
	sg = m.G29
	if mC == sg {
		goto d1
	}
	sh = m.G12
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
	dC = ss + 21592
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
	sm = m.G35
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, sl+102482, b)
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
	mN = 21592
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mM + mN
	sp = m.G35
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, mM+44210, b+16)
	a = m.M
	hG = hz
	hH = mL
	goto S
ef:
	mN = 102944
	goto eg
d9:
	su = m.G1
	m0 = 0
	aR = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aR == 0 {
		dC = su + 102944
		dD = 1
		dE = m0
		dF = 0
		goto p
	}
	sv = m.G1
	a9 = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if a9 == 0 {
		dC = sv + 21592
		dD = 2
		dE = m0
		dF = aR
		goto p
	}
	sw = m.G1
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cM == 0 {
		dC = sw + 21592
		dD = 3
		dE = a9
		dF = aR
		goto p
	}
	m1 = 0
	sx = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	sy = Fn781(m, sx, 4)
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
func Fn4990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	iZ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[27])))
	b0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[28])))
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
	dg = Fn4983(m, l0, ar)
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
	dk = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[27])))
	if dg == dj {
		goto bg
	}
	i5 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[29])))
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
	jp = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[27])))
	cd = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[30])))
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
	dS = Fn4991(m, l1, av)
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
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jv
	jw = m.G35
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = Fn4847(m, jx, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jy
	Fn4827(m, a7)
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
	Fn4940(m, dV, a9)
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
	Fn4841(m, iI+30552, y, iI+890)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[32])))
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
	ds = Fn4983(m, l0, at)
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
	jf = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[27])))
	b8 = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[33])))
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
	i7 = m.G17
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
	i1 = m.G17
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
	b1 = Fn4865(m, b0)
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
	b4 = Fn4865(m, b2)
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
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jl
	jm = m.G35
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = Fn4847(m, jn, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jo
	Fn4827(m, ca)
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
	jh = m.G17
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
	jc = m.G17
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
	b6 = Fn4865(m, b5)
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
	b9 = Fn4865(m, b8)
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
	Fn4940(m, dB, dD)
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
	dY = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[35])))
	if l2 == dY {
		goto aq
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	jA = m.G25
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
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jF
	jG = m.G35
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = Fn4847(m, jH, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jI
	Fn4827(m, aw)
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
	Fn4940(m, d2, bb)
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
	jr = m.G17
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
	ce = Fn4865(m, cd)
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
	jJ = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[27])))
	ck = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[37])))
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
	jP = m.G28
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
	jQ = Fn4847(m, ay, ee, ef)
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
	jC = m.G22
	if dZ == jC {
		mq = *(*float64)(unsafe.Add(a, uint32(l2)+8))
		ci = base.F64_ne(mq, float64(0))
		goto ar
	}
	d0 = 0
	jD = m.Env.PyObject_RichCompare(m, l2, dY, int32(3))
	a = m.M
	d1 = Fn4930(m, jD)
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
	jL = m.G17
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
	cl = Fn4865(m, ck)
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
	cm = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[35])))
	ep = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ep {
		eq = cm
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = ep + 1
	jS = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[35])))
	eq = jT
bL:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[38])))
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
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[39])))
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
	Fn4842(m, am, b+152, b+156, b+160)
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
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[40])))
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
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[41])))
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
	j5 = m.G15
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, j4+60018, b)
	a = m.M
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cn
	Y = C
	Z = cn
	aa = cn
	goto f
bZ:
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[42])))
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
	ka = m.G29
	if eP == ka {
		goto b0
	}
	kb = m.G12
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
	kr = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[27])))
	cx = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[37])))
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
	kx = m.G28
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
	c = Fn4847(m, ky, bj, bk)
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
	kl = Fn4944(m)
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
	fa = 21592
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e9 + fa
	km = m.G35
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, e9+44210, b+96)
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
	ke = m.G35
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, kd+102482, b+64)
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
	eX = 21592
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW + eX
	kh = m.G35
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, eW+44210, b+80)
	a = m.M
	Y = C
	Z = 0
	aa = cq
	goto f
ch:
	eX = 102944
	goto ci
cb:
	fb = 0
	kp = m.T0[cu].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	kq = Fn4943(m, kp, 2)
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
	fa = 102944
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
	kD = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kD
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = fw
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[43])))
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
	Fn4841(m, ho+30552, aO, ho+890)
	a = m.M
	Fn4842(m, cF, b+168, b+172, b+164)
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
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[40])))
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
	kt = m.G17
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
	cy = Fn4865(m, cx)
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
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[44])))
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
	Fn4827(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	kN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4827(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	Fn4827(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bo
cE:
	fV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fV {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fV + 1
cF:
	kY = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = kY
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cN = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[43])))
	bq = m.Env.PyObject_VectorcallMethod(m, k0, b+112, int32(-2147483646), cN)
	a = m.M
	Fn4827(m, c)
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
	Fn4843(m, ag, mc, md, me)
	a = m.M
	hc = 0
	n = hc
	o = hc
	p = 638
	goto d
aO:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn4827(m, kO)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	Fn4827(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	Fn4827(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	Fn4827(m, N)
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
	kU = Fn4936(m, fR, kT, kR)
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
	Fn4843(m, ag, kV, kW, kX)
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
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[45])))
	f = m.Env.PyObject_VectorcallMethod(m, k2, b+112, int32(-2147483647), cO)
	a = m.M
	Fn4827(m, d)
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
	k3 = m.G29
	if fZ == k3 {
		goto cM
	}
	k4 = m.G12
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
	Fn4827(m, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bt
	ll = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4827(m, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bt
	lm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4827(m, lm)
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
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[40])))
	aH = m.Env.PyObject_VectorcallMethod(m, lp, b+112, int32(-2147483647), cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aH
	lq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn4827(m, lq)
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
	le = Fn4944(m)
	a = m.M
	if le != 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	gi = m.G1
	if ah != 0 {
		goto cV
	}
	gj = 21592
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gi + gj
	lf = m.G35
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, gi+44210, b+48)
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
	k7 = m.G35
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, k6+102482, b+16)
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
	f7 = 21592
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f6 + f7
	la = m.G35
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, f6+44210, b+32)
	a = m.M
	n = cQ
	o = f
	p = W
	goto d
c0:
	f7 = 102944
	goto c1
cT:
	gk = 0
	li = m.T0[cU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	lj = Fn4943(m, li, 2)
	a = m.M
	if gk <= lj {
		goto c2
	}
	n = l
	o = gk
	p = W
	goto d
cV:
	gj = 102944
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
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[46])))
	O = Fn4844(m, ls)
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
	gs = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[47])))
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
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[48])))
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gw
	lz = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gx = Fn4992(m, lz, ly)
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
	Fn4839(m, cZ, b+148, b+144, b+140)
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
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[41])))
	lC = m.Env.PyObject_VectorcallMethod(m, lB, b+112, int32(-2147483647), bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lC
	Fn4827(m, e)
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
	Fn4827(m, aK)
	a = m.M
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g0
	Fn4827(m, aL)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn4827(m, lU)
	a = m.M
	Fn4827(m, g0)
	a = m.M
	g1 = m.G1
	Fn4841(m, g1+30552, aM, g1+890)
	a = m.M
	Fn4842(m, cZ, b+172, b+164, b+168)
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
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[40])))
	bz = m.Env.PyObject_VectorcallMethod(m, lW, b+112, int32(-2147483647), g3)
	a = m.M
	Fn4827(m, e)
	a = m.M
	if bz != 0 {
		goto c8
	}
	c4 = 665
a1:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4843(m, cZ, l6, l7, l8)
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
	Fn4827(m, l9)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c5
	ma = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4827(m, ma)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c5
	mb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4827(m, mb)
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
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[49])))
	ai = m.Env.PyObject_VectorcallMethod(m, lG, b+112, int32(-2147483647), bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ai
	Fn4827(m, c)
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
	gG = Fn4991(m, gE, ai)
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
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[41])))
	aj = m.Env.PyObject_VectorcallMethod(m, lJ, b+112, int32(-2147483647), aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aj
	lK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn4827(m, lK)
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
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[49])))
	lN = m.Env.PyObject_VectorcallMethod(m, lM, b+112, int32(-2147483647), ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lN
	Fn4827(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	gO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gO == ak {
		bx = ak
		by = c0
		goto l
	}
	gP = Fn4991(m, aj, gO)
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
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = lQ
	lR = m.G72
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = Fn4847(m, lS, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lT
	Fn4827(m, aJ)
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
	Fn4940(m, gW, gX)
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
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[40])))
	bA = m.Env.PyObject_VectorcallMethod(m, lY, b+112, int32(-2147483647), g7)
	a = m.M
	Fn4827(m, c)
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
	Fn4918(m, lZ, l3, l4, l5)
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
func Fn5425(m *base.Module, l0 int32) int32 {
	a := m.M
	var iC, c, iD, cz, iE, iF, iG, cA, cB, bx, bN, cC, cD, cE, cF, cG int32
	var cH, bO, iH, iI, iJ, iK, bP, cI, bQ, cJ, iL, cK, bR, iM, cL, iN int32
	var cM, cN, cO, cP, cQ, cR, cS, bS, D, a7, cT, cU, bT, iO, iP, aB int32
	var by, an, iQ, iR, cV, cW, iS, cX, cY, bU, a8, iT, iU, bV, bz, bW int32
	var bX, bA, bB, bY, bC, bZ, b0, iV, iW, cZ, c0, bD, iX, bE, c1, c2 int32
	var iY, c3, c4, iZ, S, c5, i0, c6, i1, c7, i2, c8, i3, c9, i4, da int32
	var i5, db, i6, dc, i7, dd, i8, de, df, dg, b1, b2, i9, ja, jb, dh int32
	var bF, jc, di, jd, dj, je, jf, dk, a9, dl, dm, dn, do, jg, jh, b3 int32
	var ji, jj, jk, dp, dq, dr, ds, dt, du, dv, jl, jm, jn, jo, jp, b4 int32
	var jq, jr, js, jt, b5, ju, jv, dw, jw, jx, jy, jz, jA, jB, jC, ba int32
	var jD, jE, jF, jG, ah, jH, s, bG, dx, dy, dz, ai, dA, aC, dB, jI int32
	var jJ, jK, dC, dD, aD, dE, jL, jM, jN, dF, dG, aE, dH, jO, jP, jQ int32
	var dI, dJ, aF, dK, jR, jS, jT, dL, dM, dN, dO, bH, jU, jV, jW, jX int32
	var E, b6, dP, dQ, aG, dR, aH, dS, jY, jZ, j0, dT, dU, aI, dV, j1 int32
	var j2, j3, dW, dX, aJ, dY, j4, j5, j6, dZ, d0, d1, d2, b7, j7, j8 int32
	var j9, T, d3, d4, bI, d5, aK, d6, ka, kb, kc, d7, d8, aL, d9, kd int32
	var ke, kf, ea, eb, ec, ed, b8, kg, kh, ki, U, ee, ef, bJ, eg, aM int32
	var eh, kj, kk, kl, ei, ej, aN, ek, km, kn, ko, el, em, en, eo, ep int32
	var kp, kq, ao, eq, kr, er, aO, es, ks, kt, ku, et, eu, ev, ew, ex int32
	var kv, kw, ap, ey, kx, ez, aP, eA, ky, kz, kA, eB, eC, eD, eE, eF int32
	var kB, kC, aq, eG, kD, eH, aQ, eI, kE, kF, kG, eJ, eK, eL, eM, eN int32
	var kH, kI, ar, eO, kJ, eP, aR, eQ, kK, kL, kM, eR, eS, eT, eU, eV int32
	var kN, kO, as, eW, kP, eX, aS, eY, kQ, kR, kS, eZ, e0, e1, e2, b9 int32
	var kT, kU, kV, V, e3, e4, bK, e5, aT, e6, kW, kX, kY, e7, e8, aU int32
	var e9, kZ, k0, k1, fa, fb, fc, fd, aV, k2, k3, k4, k5, k6, aW, bb int32
	var k7, k8, k9, la, ca, fe, aX, lb, lc, ld, ff, fg, fh, fi, fj, le int32
	var lf, aY, cb, cc, lg, lh, at, fk, aZ, fl, fm, fn, fo, fp, fq, fr int32
	var li, lj, lk, fs, ft, fu, ll, lm, bc, fv, ln, lo, a0, fw, fx, cd int32
	var fy, lp, lq, lr, fz, fA, ce, ls, lt, lu, b, F, q, cf, lv, lw int32
	var lx, ly, l, fB, fC, lz, lA, lB, fD, fE, lC, lD, lE, fF, fG, lF int32
	var lG, lH, fH, fI, lI, lJ, lK, fJ, fK, lL, lM, lN, fL, fM, lO, lP int32
	var lQ, fN, fO, lR, lS, lT, fP, fQ, lU, lV, lW, fR, bd, lX, lY, lZ int32
	var l1, I, l2, l3, cg, fS, fT, fU, fV, fW, fX, fY, l4, l5, l6, fZ int32
	var l7, l8, f0, f1, f2, f3, bL, Z, f4, f5, l9, ma, mb, ch, be, mc int32
	var md, me, mf, aa, mg, bf, mh, mi, mj, f6, mk, ml, f7, f8, f9, ga int32
	var bg, ab, gb, gc, mm, mn, mo, ci, bh, mp, mq, mr, ms, au, mt, bi int32
	var cj, mu, mv, av, gd, ge, mw, mx, my, gf, mz, mA, gg, gh, gi, gj int32
	var a1, G, gk, gl, mB, mC, mD, gm, gn, mE, mF, mG, gp, gq, mH, mI int32
	var mJ, ck, bj, mK, mL, mM, mN, ac, mO, bk, mP, mQ, mR, gr, mS, mT int32
	var gs, gt, gu, gv, aw, y, gw, gx, mU, mV, mW, gy, gz, mX, mY, mZ int32
	var gA, gB, m0, m1, m2, cl, gC, m3, m4, m5, bl, m6, m7, m8, m9, ad int32
	var na, bm, nb, nc, nd, gD, ne, nf, gE, gF, gG, gH, ax, z, gI, gJ int32
	var ng, nh, ni, gK, gL, nj, nk, nl, gM, gN, nm, nn, no, gO, gP, np int32
	var nq, nr, cm, bn, ns, nt, nu, nv, W, nw, nx, cn, gQ, bo, ny, nz int32
	var nA, gR, nB, nC, gS, gT, gU, gV, ay, A, gW, gX, nD, nE, nF, gY int32
	var gZ, nG, nH, nI, g0, g1, nJ, nK, nL, g2, g3, nM, nN, nO, co, bp int32
	var nP, nQ, nR, nS, X, nT, nU, cp, g4, bq, nV, nW, nX, g5, nY, nZ int32
	var g6, g7, g8, g9, az, B, ha, hb, n0, n1, n2, hc, hd, n3, n4, n5 int32
	var he, hf, n6, n7, n8, hg, hh, n9, oa, ob, cq, br, oc, od, oe, of int32
	var ae, og, bs, oh, oi, oj, hi, ok, ol, hj, hk, hl, hm, a2, H, hn int32
	var ho, om, on, oo, hp, hq, op, oq, or, hr, hs, os, ot, ou, cr, bt int32
	var ov, ow, ox, oy, af, oz, bu, oA, oB, oC, ht, oD, oE, hu, hv, hw int32
	var hx, ag, r, hy, hz, oF, oG, oH, hA, hB, oI, oJ, oK, hC, hD, oL int32
	var oM, oN, hE, hF, oO, oP, oQ, hG, hH, oR, oS, oT, hI, hJ, oU, oV int32
	var oW, hK, bv, oX, oY, oZ, o0, Y, a3, a4, a5, hL, o1, o2, cs, hM int32
	var bw, o3, o4, o5, hN, o6, o7, hO, hP, hQ, hR, hS, hT, o8, o9, aA int32
	var pa, hU, hV, pb, pc, pd, hW, hX, hY, hZ, a6, h0, h1, pe, pf, pg int32
	var h2, h3, n, o, p, h4, h5, h6, J, K, L, N, O, P, Q, R int32
	var h7, h8, h9, ia, ib, f, g, ic, h, i, j, k, id, t, u, v int32
	var C, w, x, ie, ig, ih, ii, aj, ak, al, am, ij, ik, il, im, in int32
	var io, ip, ct, cu, iq, ir, ph, pi, pj, cv, cw, is, it, iu, iv, iw int32
	var d, e, pk, ix, pl, pm, cx, iy, bM, pn, iz, iA, po, pp, pq, pr int32
	var ps, pt, iB, cy int32
	var pu, pv int64
	_, _, _, _, _, _, _, _, _, _, _, _ = iL, l2, mg, mt, mO, na, nw, nT, og, oz, o1, pa
	iC = m.G0
	c = iC - 256
	m.G0 = c
	iD = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[51])))
	if cz == 0 {
		goto aG
	}
	if cz != l0 {
		goto aH
	}
	cy = 0
x:
	m.G0 = c + 256
	return cy
aG:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cA {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cA + 1
aI:
	cB = m.G1
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[51]))) = l0
	bx = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[52]))) = bx
	bN = 0
	if bx != 0 {
		goto aJ
	}
	d = bN
	e = 1
a:
	pk = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[51])))
	if ix == 0 {
		goto aK
	}
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[52])))
	if d^1|base.B2i32(pm == 0) != 0 {
		bM = ix
		goto aL
	}
	cx = m.G1
	Fn5439(m, cx+15628, e, cx+1454)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[51])))
	if iy == 0 {
		goto j
	}
	bM = iy
aL:
	pn = m.G1
	*(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[51]))) = 0
	iz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < iz {
		goto j
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = iA
	if iA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
j:
	ps = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[51])))
	if pt != 0 {
		goto aM
	}
	iB = -1
aN:
	cy = iB
	goto x
aH:
	iE = m.G1
	iF = m.G6
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	m.Env.PyErr_SetString(m, iG, iE+98445)
	a = m.M
	cy = -1
	goto x
aJ:
	cC = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < cC {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = cC + 1
aO:
	cD = m.G1
	cE = m.Env.PyImport_AddModuleRef(m, cD+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[53]))) = cE
	if cE == 0 {
		d = bN
		e = 1
		goto a
	}
	cF = m.G1
	cG = m.Env.PyImport_AddModuleRef(m, cF+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[54]))) = cG
	if cG == 0 {
		d = bN
		e = 1
		goto a
	}
	cH = 0
	bO = m.G1
	iH = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[51])))
	iI = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[53])))
	iJ = m.Env.PyObject_SetAttrString(m, iH, bO+82552, iI)
	a = m.M
	if !(cH <= iJ) {
		d = cH
		e = 1
		goto a
	}
	iK = m.G7
	bP = *(*int32)(unsafe.Add(a, uint32(iK)))
	if bP&-65536 == 51314688 {
		goto aP
	}
	cI = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(bP) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(bP)>>(uint(cI)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bQ + 15633
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bQ + 45249
	cJ = c + 48
	iL = m.Env.PyOS_snprintf(m, cJ, int32(200), bQ+66868, c+cI)
	a = m.M
	cK = 1
	bR = 0
	iM = m.Env.PyErr_WarnEx(m, bR, cJ, cK)
	a = m.M
	if iM < bR {
		d = bR
		e = cK
		goto a
	}
aP:
	cL = 0
	iN = m.G1
	cM = m.Env.PyTuple_New(m, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[55]))) = cM
	if cM == 0 {
		d = cL
		e = 1
		goto a
	}
	cN = 0
	cO = m.G1
	cP = m.Env.PyBytes_FromStringAndSize(m, cO+102944, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[56]))) = cP
	if cP == 0 {
		d = cN
		e = 1
		goto a
	}
	cQ = 0
	cR = m.G1
	cS = m.Env.PyUnicode_FromStringAndSize(m, cR+102944, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[57]))) = cS
	if cS == 0 {
		d = cQ
		e = 1
		goto a
	}
	bS = 0
	D = m.Env.PyBytes_FromStringAndSize(m, bS, int32(2311))
	a = m.M
	if D == bS {
		d = bS
		e = 1
		goto a
	}
	a7 = D + 16
	cT = 0
	cU = cT
	bT = cT
aQ:
	iO = m.G1
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(iO+421760+bT))))
	aB = cU
	by = iP | 65280
	an = bT + 1
aR:
	if by&1 == 0 {
		goto aS
	}
	iQ = m.G1
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(iQ+421760+an))))
	*(*uint8)(unsafe.Add(a, uint32(a7+aB))) = uint8(iR)
	cV = 1
	bA = aB + cV
	bB = an + cV
aT:
	if 2311 <= uint32(bA) {
		goto aU
	}
	if by&512 == 0 {
		cU = bA
		bT = bB
		goto aQ
	}
	aB = bA
	by = int32(uint32(by) >> 1)
	an = bB
	goto aR
aU:
	if bB != 1594 {
		goto aV
	}
	bY = 0
	bC = bY
	bZ = bY
	b0 = bY
aW:
	iV = m.G1
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(iV+421184+bC))))
	cZ = iW & 63
	c0 = 0
	bD = m.Env.PyUnicode_DecodeUTF8(m, a7+bZ, cZ, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bD
	if bD == c0 {
		bE = bD
		goto y
	}
	if uint32(b0) < 22 {
		bE = bD
		goto y
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bE = iX
y:
	if bE != 0 {
		goto aX
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < c1 {
		goto z
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = c2
	if c2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	iw = 1
aY:
	d = 0
	e = iw
	goto a
aS:
	cW = an + 2
	iS = m.G1
	cX = iS + 421760 + an
	cY = int32(*(*int8)(unsafe.Add(a, uint32(cX))))
	bU = cY & 255
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(cX+1))))
	if cY <= -1 {
		goto aZ
	}
	bV = cW
	bz = a8
	bW = bU
A:
	bX = bz + 3
	if bX == 0 {
		goto a0
	}
	base.MemoryCopy(m, a7+aB, a7+(aB-(bW+bz))+-3, bX)
a0:
	bA = bX + aB
	bB = bV
	goto aT
aZ:
	if !(base.I32_extend8_s(a8) < 0) {
		bV = cW
		bz = a8 & 31
		bW = a8<<2&384 + bU
		goto A
	}
	iT = m.G1
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT+421760+an+2))))
	bV = an + 3
	bz = iU
	bW = a8<<7&16256 + bU
	goto A
B:
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = iu
	e = iv
	goto a
aV:
	ph = m.G1
	pi = m.G6
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	m.Env.PyErr_SetString(m, pj, ph+66037)
	a = m.M
	cv = 1
	cw = 0
	is = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < is {
		d = cw
		e = cv
		goto a
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = it
	if it != 0 {
		d = cw
		e = cv
		goto a
	}
	iu = cw
	iv = cv
	goto B
a1:
	iZ = m.G1
	S = a7 + c3
	c5 = m.Env.PyBytes_FromStringAndSize(m, S, int32(128))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[58]))) = c5
	if c5 == 0 {
		goto i
	}
	i0 = m.G1
	c6 = m.Env.PyBytes_FromStringAndSize(m, S+128, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[59]))) = c6
	if c6 == 0 {
		goto i
	}
	i1 = m.G1
	c7 = m.Env.PyBytes_FromStringAndSize(m, S+142, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[60]))) = c7
	if c7 == 0 {
		goto i
	}
	i2 = m.G1
	c8 = m.Env.PyBytes_FromStringAndSize(m, S+195, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[61]))) = c8
	if c8 == 0 {
		goto i
	}
	i3 = m.G1
	c9 = m.Env.PyBytes_FromStringAndSize(m, S+219, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[62]))) = c9
	if c9 == 0 {
		goto i
	}
	i4 = m.G1
	da = m.Env.PyBytes_FromStringAndSize(m, S+252, int32(33))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[63]))) = da
	if da == 0 {
		goto i
	}
	i5 = m.G1
	db = m.Env.PyBytes_FromStringAndSize(m, S+285, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[64]))) = db
	if db == 0 {
		goto i
	}
	i6 = m.G1
	dc = m.Env.PyBytes_FromStringAndSize(m, S+308, int32(189))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[65]))) = dc
	if dc == 0 {
		goto i
	}
	i7 = m.G1
	dd = m.Env.PyBytes_FromStringAndSize(m, S+497, int32(53))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[66]))) = dd
	if dd == 0 {
		goto i
	}
	i8 = m.G1
	de = m.Env.PyBytes_FromStringAndSize(m, S+550, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[67]))) = de
	if de == 0 {
		goto i
	}
	df = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < df {
		goto C
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dg
	if dg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	b1 = 172
a2:
	b2 = 1
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9+911060+b1)))
	jb = m.Env.PyObject_Hash(m, ja)
	a = m.M
	if jb == -1 {
		iw = b2
		goto aY
	}
	dh = b1 + 4
	if dh != 780 {
		b1 = dh
		goto a2
	}
	bF = 0
	jc = m.G1
	di = m.Env.PyLong_FromLong(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[68]))) = di
	if di == bF {
		d = bF
		e = b2
		goto a
	}
	jd = m.G1
	dj = m.Env.PyLong_FromLong(m, int32(500))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[69]))) = dj
	if dj == 0 {
		d = bF
		e = b2
		goto a
	}
	je = m.Env.PyErr_Occurred(m)
	a = m.M
	if je != 0 {
		goto e
	}
	jf = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = jf
	dk = 1
	a9 = m.Env.PyTuple_Pack(m, dk, c)
	a = m.M
	if a9 == 0 {
		goto a3
	}
	dl = m.G1
	dm = Fn5426(m, 0, dl+751424, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[70]))) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < dn {
		b3 = dm
		goto a4
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = do
	if do != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a5:
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[70])))
	b3 = jh
a4:
	if b3 != 0 {
		dp = b3
		goto D
	}
a3:
	ji = m.Env.PyErr_Occurred(m)
	a = m.M
	if ji == 0 {
		goto a6
	}
	d = dk
	e = 1
	goto a
aX:
	iY = m.G1
	*(*int32)(unsafe.Add(a, uint32(iY+911060+bC+172))) = bE
	c3 = bZ + cZ
	c4 = b0 + 1
	if c4 != 142 {
		bC = bC + 4
		bZ = c3
		b0 = c4
		goto aW
	}
	goto a1
i:
	ct = 1
	cu = 0
	iq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iq {
		d = cu
		e = ct
		goto a
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ir
	if ir == 0 {
		iu = cu
		iv = ct
		goto B
	}
	d = cu
	e = ct
	goto a
e:
	ip = 1
	d = ip
	e = ip
	goto a
D:
	dq = m.G1
	dr = 0
	ds = Fn5426(m, dp, dq+751512, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[71]))) = ds
	if ds == dr {
		goto a7
	}
	dt = m.G1
	du = 0
	dv = Fn5426(m, du, dt+751532, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[72]))) = dv
	if dv != 0 {
		goto a8
	}
a7:
	jl = m.Env.PyErr_Occurred(m)
	a = m.M
	if jl != 0 {
		goto e
	}
a8:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm != 0 {
		goto e
	}
	jn = m.Env.PyErr_Occurred(m)
	a = m.M
	if jn != 0 {
		goto e
	}
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[73])))
	if jp == 0 {
		goto a9
	}
	b4 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[51])))
	jr = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[74])))
	js = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[75])))
	jt = m.Env.PyObject_SetAttr(m, jq, jr, js)
	a = m.M
	if jt < 0 {
		goto e
	}
a9:
	b5 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if b5 == 0 {
		goto e
	}
	ju = m.G1
	jv = m.Env.PyDict_GetItemString(m, b5, ju+15633)
	a = m.M
	if jv != 0 {
		goto ba
	}
	dw = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[51])))
	jx = m.Env.PyDict_SetItemString(m, b5, dw+15633, jw)
	a = m.M
	if jx < 0 {
		goto e
	}
ba:
	jy = Fn5427(m)
	a = m.M
	if jy < 0 {
		goto e
	}
	jz = Fn5428(m)
	a = m.M
	if jz < 0 {
		goto e
	}
	jA = Fn5429(m)
	a = m.M
	if jA < 0 {
		goto e
	}
	jB = Fn5430(m)
	a = m.M
	if jB < 0 {
		goto e
	}
	jC = Fn5431(m)
	a = m.M
	if jC < 0 {
		goto e
	}
	ba = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = jG
	ah = 1
	jH = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[80])))
	s = Fn5432(m, jH, c+48, 4)
	a = m.M
	if s != 0 {
		goto bb
	}
	d = ah
	e = 3
	goto a
a6:
	jj = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[70])))
	dp = jk
	goto D
bb:
	bG = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[79])))
	dy = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[78])))
	dz = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[77])))
	ai = 3
	dA = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[76])))
	aC = Fn5433(m, s, dA)
	a = m.M
	if aC == 0 {
		f = ai
		g = s
		goto b
	}
	dB = 0
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[52])))
	jK = m.Env.PyDict_SetItem(m, jJ, dA, aC)
	a = m.M
	if jK < dB {
		O = ai
		P = aC
		Q = dB
		R = s
		goto g
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto E
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
E:
	aD = Fn5433(m, s, dz)
	a = m.M
	if aD == 0 {
		f = ai
		g = s
		goto b
	}
	dE = 0
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[52])))
	jN = m.Env.PyDict_SetItem(m, jM, dz, aD)
	a = m.M
	if jN < dE {
		O = ai
		P = aD
		Q = dE
		R = s
		goto g
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dF {
		goto F
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dG
	if dG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	aE = Fn5433(m, s, dy)
	a = m.M
	if aE == 0 {
		f = ai
		g = s
		goto b
	}
	dH = 0
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[52])))
	jQ = m.Env.PyDict_SetItem(m, jP, dy, aE)
	a = m.M
	if jQ < dH {
		O = ai
		P = aE
		Q = dH
		R = s
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dI {
		goto G
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dJ
	if dJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	aF = Fn5433(m, s, dx)
	a = m.M
	if aF == 0 {
		f = ai
		g = s
		goto b
	}
	dK = 0
	jR = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[52])))
	jT = m.Env.PyDict_SetItem(m, jS, dx, aF)
	a = m.M
	if jT < dK {
		J = ai
		K = aF
		L = s
		N = dK
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < dL {
		goto H
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = dM
	if dM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
H:
	dN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dN {
		goto I
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dO
	if dO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bH = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[84])))
	E = Fn5432(m, jX, c+48, 3)
	a = m.M
	if E != 0 {
		goto bc
	}
	d = ah
	e = 4
	goto a
l:
	if am == 0 {
		goto m
	}
	ij = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ij {
		goto m
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ik
	if ik != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	if al == 0 {
		goto n
	}
	il = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < il {
		goto n
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = im
	if im != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	if ak == 0 {
		d = ah
		e = aj
		goto a
	}
	in = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < in {
		d = ah
		e = aj
		goto a
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = io
	if io != 0 {
		d = ah
		e = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	d = ah
	e = aj
	goto a
f:
	ie = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ie {
		goto J
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ig
	if ig != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	if u == 0 {
		aj = t
		ak = v
		al = w
		am = x
		goto l
	}
	ih = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ih {
		aj = t
		ak = v
		al = w
		am = x
		goto l
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ii
	if ii != 0 {
		aj = t
		ak = v
		al = w
		am = x
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	aj = t
	ak = v
	al = w
	am = x
	goto l
c:
	id = 0
	t = h
	u = id
	v = i
	C = j
	w = k
	x = id
	goto f
b:
	ic = 0
	h = f
	i = ic
	j = g
	k = ic
	goto c
K:
	t = h7
	u = h8
	v = h9
	C = ia
	w = ib
	x = 0
	goto f
g:
	h7 = O
	h8 = P
	h9 = Q
	ia = R
	ib = 0
	goto K
h:
	h7 = J
	h8 = K
	h9 = 0
	ia = L
	ib = N
	goto K
bc:
	b6 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[83])))
	dQ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[82])))
	aG = 4
	dR = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[81])))
	aH = Fn5433(m, E, dR)
	a = m.M
	if aH == 0 {
		f = aG
		g = E
		goto b
	}
	dS = 0
	jY = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[52])))
	j0 = m.Env.PyDict_SetItem(m, jZ, dR, aH)
	a = m.M
	if j0 < dS {
		O = aG
		P = aH
		Q = dS
		R = E
		goto g
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < dT {
		goto L
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = dU
	if dU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
L:
	aI = Fn5433(m, E, dQ)
	a = m.M
	if aI == 0 {
		f = aG
		g = E
		goto b
	}
	dV = 0
	j1 = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[52])))
	j3 = m.Env.PyDict_SetItem(m, j2, dQ, aI)
	a = m.M
	if j3 < dV {
		O = aG
		P = aI
		Q = dV
		R = E
		goto g
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < dW {
		goto M
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dX
	if dX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
M:
	aJ = Fn5433(m, E, dP)
	a = m.M
	if aJ == 0 {
		f = aG
		g = E
		goto b
	}
	dY = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[52])))
	j6 = m.Env.PyDict_SetItem(m, j5, dP, aJ)
	a = m.M
	if j6 < dY {
		J = aG
		K = aJ
		L = E
		N = dY
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dZ {
		goto N
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = d0
	if d0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < d1 {
		goto O
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = d2
	if d2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
O:
	b7 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[87])))
	T = Fn5432(m, j9, c+48, 2)
	a = m.M
	if T == 0 {
		d = ah
		e = 6
		goto a
	}
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[86])))
	bI = 6
	d5 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[85])))
	aK = Fn5433(m, T, d5)
	a = m.M
	if aK == 0 {
		f = bI
		g = T
		goto b
	}
	d6 = 0
	ka = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[52])))
	kc = m.Env.PyDict_SetItem(m, kb, d5, aK)
	a = m.M
	if kc < d6 {
		O = bI
		P = aK
		Q = d6
		R = T
		goto g
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < d7 {
		goto P
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = d8
	if d8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
P:
	aL = Fn5433(m, T, d4)
	a = m.M
	if aL == 0 {
		f = bI
		g = T
		goto b
	}
	d9 = 0
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[52])))
	kf = m.Env.PyDict_SetItem(m, ke, d4, aL)
	a = m.M
	if kf < d9 {
		J = bI
		K = aL
		L = T
		N = d9
		goto h
	}
	ea = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ea {
		goto Q
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eb
	if eb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	ec = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ec {
		goto R
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ed
	if ed != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	b8 = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kh
	ki = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[90])))
	U = Fn5432(m, ki, c+48, 2)
	a = m.M
	if U == 0 {
		d = ah
		e = 7
		goto a
	}
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[89])))
	bJ = 7
	eg = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[88])))
	aM = Fn5433(m, U, eg)
	a = m.M
	if aM == 0 {
		f = bJ
		g = U
		goto b
	}
	eh = 0
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[52])))
	kl = m.Env.PyDict_SetItem(m, kk, eg, aM)
	a = m.M
	if kl < eh {
		O = bJ
		P = aM
		Q = eh
		R = U
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ei {
		goto S
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ej
	if ej != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
S:
	aN = Fn5433(m, U, ef)
	a = m.M
	if aN == 0 {
		f = bJ
		g = U
		goto b
	}
	ek = 0
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[52])))
	ko = m.Env.PyDict_SetItem(m, kn, ef, aN)
	a = m.M
	if ko < ek {
		J = bJ
		K = aN
		L = U
		N = ek
		goto h
	}
	el = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < el {
		goto T
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = em
	if em != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
T:
	en = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < en {
		goto U
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eo
	if eo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	ep = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[92])))
	ao = Fn5432(m, kq, c+48, 1)
	a = m.M
	if ao == 0 {
		d = 1
		e = 8
		goto a
	}
	eq = 8
	kr = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[91])))
	aO = Fn5433(m, ao, er)
	a = m.M
	if aO == 0 {
		f = eq
		g = ao
		goto b
	}
	es = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[52])))
	ku = m.Env.PyDict_SetItem(m, kt, er, aO)
	a = m.M
	if ku < es {
		J = eq
		K = aO
		L = ao
		N = es
		goto h
	}
	et = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < et {
		goto V
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eu
	if eu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
V:
	ev = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ev {
		goto W
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ew
	if ew != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
W:
	ex = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kv
	kw = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[94])))
	ap = Fn5432(m, kw, c+48, 1)
	a = m.M
	if ap == 0 {
		d = 1
		e = 9
		goto a
	}
	ey = 9
	kx = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[93])))
	aP = Fn5433(m, ap, ez)
	a = m.M
	if aP == 0 {
		f = ey
		g = ap
		goto b
	}
	eA = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[52])))
	kA = m.Env.PyDict_SetItem(m, kz, ez, aP)
	a = m.M
	if kA < eA {
		J = ey
		K = aP
		L = ap
		N = eA
		goto h
	}
	eB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eB {
		goto X
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eC
	if eC != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
X:
	eD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eD {
		goto Y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = eE
	if eE != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
Y:
	eF = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[96])))
	aq = Fn5432(m, kC, c+48, 1)
	a = m.M
	if aq == 0 {
		d = 1
		e = 10
		goto a
	}
	eG = 10
	kD = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[95])))
	aQ = Fn5433(m, aq, eH)
	a = m.M
	if aQ == 0 {
		f = eG
		g = aq
		goto b
	}
	eI = 0
	kE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[52])))
	kG = m.Env.PyDict_SetItem(m, kF, eH, aQ)
	a = m.M
	if kG < eI {
		J = eG
		K = aQ
		L = aq
		N = eI
		goto h
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eJ {
		goto Z
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eK
	if eK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
Z:
	eL = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eL {
		goto aa
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eM
	if eM != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aa:
	eN = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[98])))
	ar = Fn5432(m, kI, c+48, 1)
	a = m.M
	if ar == 0 {
		d = 1
		e = 11
		goto a
	}
	eO = 11
	kJ = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[97])))
	aR = Fn5433(m, ar, eP)
	a = m.M
	if aR == 0 {
		f = eO
		g = ar
		goto b
	}
	eQ = 0
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[52])))
	kM = m.Env.PyDict_SetItem(m, kL, eP, aR)
	a = m.M
	if kM < eQ {
		J = eO
		K = aR
		L = ar
		N = eQ
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eR {
		goto ab
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = eS
	if eS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ab:
	eT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eT {
		goto ac
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eU
	if eU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ac:
	eV = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[100])))
	as = Fn5432(m, kO, c+48, 1)
	a = m.M
	if as == 0 {
		d = 1
		e = 12
		goto a
	}
	eW = 12
	kP = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[99])))
	aS = Fn5433(m, as, eX)
	a = m.M
	if aS == 0 {
		f = eW
		g = as
		goto b
	}
	eY = 0
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[52])))
	kS = m.Env.PyDict_SetItem(m, kR, eX, aS)
	a = m.M
	if kS < eY {
		J = eW
		K = aS
		L = as
		N = eY
		goto h
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eZ {
		goto ad
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e0
	if e0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ad:
	e1 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e1 {
		goto ae
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e2
	if e2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ae:
	b9 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[103])))
	V = Fn5432(m, kV, c+48, 2)
	a = m.M
	if V == 0 {
		d = 1
		e = 13
		goto a
	}
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[102])))
	bK = 13
	e5 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[101])))
	aT = Fn5433(m, V, e5)
	a = m.M
	if aT == 0 {
		f = bK
		g = V
		goto b
	}
	e6 = 0
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[52])))
	kY = m.Env.PyDict_SetItem(m, kX, e5, aT)
	a = m.M
	if kY < e6 {
		O = bK
		P = aT
		Q = e6
		R = V
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e7 {
		goto af
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
af:
	aU = Fn5433(m, V, e4)
	a = m.M
	if aU == 0 {
		f = bK
		g = V
		goto b
	}
	e9 = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[52])))
	k1 = m.Env.PyDict_SetItem(m, k0, e4, aU)
	a = m.M
	if k1 < e9 {
		J = bK
		K = aU
		L = V
		N = e9
		goto h
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fa {
		goto ag
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fb
	if fb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
ag:
	fc = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fc {
		goto ah
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = fd
	if fd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	aV = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k5
	pu = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = pu
	k6 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[109])))
	aW = Fn5432(m, k6, c+48, 6)
	a = m.M
	if aW == 0 {
		d = 1
		e = 14
		goto a
	}
	bb = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = la
	pv = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = pv
	ca = 0
bd:
	fe = *(*int32)(unsafe.Add(a, uint32(c+48+ca)))
	aX = Fn5433(m, aW, fe)
	a = m.M
	if aX == 0 {
		goto ai
	}
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[52])))
	ld = m.Env.PyDict_SetItem(m, lc, fe, aX)
	a = m.M
	if ld < 0 {
		goto ai
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ff {
		goto aj
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fg
	if fg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aj:
	fh = ca + 4
	if fh != 24 {
		ca = fh
		goto bd
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fi {
		goto ak
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fj
	if fj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ak:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[83])))
	aY = Fn5434(m, lf)
	a = m.M
	if aY != 0 {
		goto be
	}
	d = 1
	e = 16
	goto a
al:
	h = h5
	i = h6
	j = b
	k = 0
	goto c
d:
	h4 = 0
	t = n
	u = h4
	v = o
	C = b
	w = h4
	x = p
	goto f
ai:
	O = 14
	P = aX
	Q = 0
	R = aW
	goto g
be:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cb
	cc = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = lh
	at = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[112])))
	if at == cb {
		fp = aY
		goto bf
	}
	fk = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fk {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fk + 1
bg:
	aZ = m.Env.PyObject_Vectorcall(m, aY, c+52, int32(-2147483647), at)
	a = m.M
	fl = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fl {
		goto am
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fm
	if fm != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	fn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fn {
		goto an
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fo
	if fo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
an:
	if aZ != 0 {
		goto bh
	}
	fp = 0
bf:
	aj = 16
	ak = 0
	al = cb
	am = fp
	goto l
bh:
	fq = 0
	fr = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[52])))
	lj = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[110])))
	lk = m.Env.PyDict_SetItem(m, li, lj, aZ)
	a = m.M
	if !(fq <= lk) {
		h = 16
		i = fq
		j = aZ
		k = 0
		goto c
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fs {
		goto ao
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ft
	if ft != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
ao:
	fu = 17
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[82])))
	bc = Fn5434(m, lm)
	a = m.M
	if bc == 0 {
		d = 1
		e = fu
		goto a
	}
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = fv
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = lo
	a0 = Fn5435(m, bc, c+52, -2147483647, fv)
	a = m.M
	fw = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fw {
		goto ap
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fx
	if fx != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ap:
	if a0 == 0 {
		d = 1
		e = fu
		goto a
	}
	cd = 0
	fy = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[52])))
	lq = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[113])))
	lr = m.Env.PyDict_SetItem(m, lp, lq, a0)
	a = m.M
	if !(cd <= lr) {
		h = 17
		i = cd
		j = a0
		k = 0
		goto c
	}
	fz = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fz {
		goto aq
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fA
	if fA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aq:
	ce = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[111])))
	lt = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[114])))
	lu = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[115])))
	b = Fn5436(m, ls, lt, lu)
	a = m.M
	if b == 0 {
		d = 1
		e = 20
		goto a
	}
	F = 23
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		h5 = F
		h6 = cd
		goto al
	}
	cf = 0
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[116])))
	lx = m.G5
	ly = m.Env.PyDict_SetItem(m, q, lw, lx)
	a = m.M
	if ly < cf {
		h = F
		i = cf
		j = b
		k = q
		goto c
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		h = F
		i = cf
		j = b
		k = q
		goto c
	}
	fB = 0
	fC = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[117])))
	lA = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[110])))
	lB = m.Env.PyDict_SetItem(m, l, lz, lA)
	a = m.M
	if !(fB <= lB) {
		t = F
		u = 0
		v = fB
		C = b
		w = q
		x = l
		goto f
	}
	fD = 0
	fE = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[118])))
	lD = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[119])))
	lE = m.Env.PyDict_SetItem(m, l, lC, lD)
	a = m.M
	if !(fD <= lE) {
		t = F
		u = 0
		v = fD
		C = b
		w = q
		x = l
		goto f
	}
	fF = 0
	fG = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[120])))
	lG = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[121])))
	lH = m.Env.PyDict_SetItem(m, l, lF, lG)
	a = m.M
	if !(fF <= lH) {
		t = F
		u = 0
		v = fF
		C = b
		w = q
		x = l
		goto f
	}
	fH = 0
	fI = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[122])))
	lJ = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[123])))
	lK = m.Env.PyDict_SetItem(m, l, lI, lJ)
	a = m.M
	if !(fH <= lK) {
		t = F
		u = 0
		v = fH
		C = b
		w = q
		x = l
		goto f
	}
	fJ = 0
	fK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[124])))
	lM = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[125])))
	lN = m.Env.PyDict_SetItem(m, l, lL, lM)
	a = m.M
	if !(fJ <= lN) {
		t = F
		u = 0
		v = fJ
		C = b
		w = q
		x = l
		goto f
	}
	fL = 0
	fM = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[126])))
	lP = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[127])))
	lQ = m.Env.PyDict_SetItem(m, l, lO, lP)
	a = m.M
	if !(fL <= lQ) {
		t = F
		u = 0
		v = fL
		C = b
		w = q
		x = l
		goto f
	}
	fN = 0
	fO = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[116])))
	lS = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[128])))
	lT = m.Env.PyDict_SetItem(m, l, lR, lS)
	a = m.M
	if !(fN <= lT) {
		t = F
		u = 0
		v = fN
		C = b
		w = q
		x = l
		goto f
	}
	fP = 0
	fQ = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[129])))
	lV = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[130])))
	lW = m.Env.PyDict_SetItem(m, l, lU, lV)
	a = m.M
	if !(fP <= lW) {
		t = F
		u = 0
		v = fP
		C = b
		w = q
		x = l
		goto f
	}
	fR = 0
	bd = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[131])))
	lY = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[114])))
	lZ = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[52])))
	l1 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[132])))
	I = Fn5437(m, bd+751264, fR, lX, lY, lZ, l1)
	a = m.M
	if I == 0 {
		t = F
		u = 0
		v = fR
		C = b
		w = q
		x = l
		goto f
	}
	l2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	l3 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(I)+64)) = cg
	fS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fS {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = fS + 1
bi:
	*(*int32)(unsafe.Add(a, uint32(I)+68)) = q
	fT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fT {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = fT + 1
bj:
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = l
	fU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fU {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = fU + 1
bk:
	fV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fV {
		goto ar
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fW
	if fW != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ar:
	fX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fX {
		goto as
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fY
	if fY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
as:
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l5 = m.G9
	l6 = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[134])))
	if l4 != l5 {
		goto bl
	}
	l7 = m.Env.PyDict_SetItem(m, b, fZ, I)
	a = m.M
	f0 = l7
bm:
	f1 = 0
	if f0 < f1 {
		J = F
		K = I
		L = b
		N = f1
		goto h
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f2 {
		goto at
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f3
	if f3 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
at:
	bL = 63
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		f = bL
		g = b
		goto b
	}
	f4 = 0
	f5 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[129])))
	ma = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[104])))
	mb = m.Env.PyDict_SetItem(m, Z, l9, ma)
	a = m.M
	if mb < f4 {
		O = bL
		P = Z
		Q = f4
		R = b
		goto g
	}
	ch = 0
	be = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[135])))
	md = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[114])))
	me = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[52])))
	mf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[136])))
	aa = Fn5437(m, be+751280, ch, mc, md, me, mf)
	a = m.M
	if aa == ch {
		O = bL
		P = Z
		Q = ch
		R = b
		goto g
	}
	mg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = Z
	bf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bf {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf + 1
	if bf == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	mh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mi = m.G9
	mj = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[137])))
	if mh != mi {
		goto bn
	}
	mk = m.Env.PyDict_SetItem(m, b, f6, aa)
	a = m.M
	f7 = mk
bo:
	f8 = 0
	if f7 < f8 {
		a3 = bL
		a4 = f8
		a5 = aa
		goto k
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f9 {
		goto au
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ga
	if ga != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
au:
	bg = 85
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		f = bg
		g = b
		goto b
	}
	gb = 0
	gc = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[129])))
	mn = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[138])))
	mo = m.Env.PyDict_SetItem(m, ab, mm, mn)
	a = m.M
	if mo < gb {
		h = bg
		i = gb
		j = b
		k = ab
		goto c
	}
	ci = 0
	bh = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[139])))
	mq = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[114])))
	mr = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[52])))
	ms = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[140])))
	au = Fn5437(m, bh+751296, ci, mp, mq, mr, ms)
	a = m.M
	if au == ci {
		h = bg
		i = ci
		j = b
		k = ab
		goto c
	}
	mt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = ab
	bi = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bi {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi + 1
	if bi == 1073741823 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cj
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	av = Fn5435(m, mv, c+52, -2147483647, cj)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gd {
		goto av
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ge
	if ge != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
av:
	if av == 0 {
		h5 = bg
		h6 = cj
		goto al
	}
	mw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mx = m.G9
	my = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[120])))
	if mw != mx {
		goto bp
	}
	mz = m.Env.PyDict_SetItem(m, b, gf, av)
	a = m.M
	gg = mz
bq:
	gh = 0
	if gg < gh {
		a3 = bg
		a4 = gh
		a5 = av
		goto k
	}
	gi = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gi {
		goto aw
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gj
	if gj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aw:
	a1 = 89
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		f = a1
		g = b
		goto b
	}
	gk = 0
	gl = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[142])))
	mC = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[143])))
	mD = m.Env.PyDict_SetItem(m, G, mB, mC)
	a = m.M
	if mD < gk {
		n = a1
		o = gk
		p = G
		goto d
	}
	gm = 0
	gn = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[144])))
	mF = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[81])))
	mG = m.Env.PyDict_SetItem(m, G, mE, mF)
	a = m.M
	if mG < gm {
		n = a1
		o = gm
		p = G
		goto d
	}
	gp = 0
	gq = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[129])))
	mI = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[86])))
	mJ = m.Env.PyDict_SetItem(m, G, mH, mI)
	a = m.M
	if mJ < gp {
		n = a1
		o = gp
		p = G
		goto d
	}
	ck = 0
	bj = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[145])))
	mL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[114])))
	mM = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[52])))
	mN = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[146])))
	ac = Fn5437(m, bj+751312, ck, mK, mL, mM, mN)
	a = m.M
	if ac == ck {
		n = a1
		o = ck
		p = G
		goto d
	}
	mO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = G
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk + 1
	if bk == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mQ = m.G9
	mR = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[147])))
	if mP != mQ {
		goto br
	}
	mS = m.Env.PyDict_SetItem(m, b, gr, ac)
	a = m.M
	gs = mS
bs:
	gt = 0
	if gt <= gs {
		goto bt
	}
	h = a1
	i = ac
	j = b
	k = gt
	goto c
bl:
	l8 = m.Env.PyObject_SetItem(m, b, fZ, I)
	a = m.M
	f0 = l8
	goto bm
bn:
	ml = m.Env.PyObject_SetItem(m, b, f6, aa)
	a = m.M
	f7 = ml
	goto bo
bu:
	o1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	o2 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = cs
	hM = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hM {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hM + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = r
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bw + 1
	if bw == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o4 = m.G9
	o5 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[149])))
	if o3 != o4 {
		goto bw
	}
	o6 = m.Env.PyDict_SetItem(m, b, hN, Y)
	a = m.M
	hO = o6
bx:
	hP = 0
	if hP <= hO {
		goto by
	}
	h = ag
	i = Y
	j = b
	k = hP
	goto c
k:
	hL = 0
	t = a3
	u = hL
	v = hL
	C = b
	w = a4
	x = a5
	goto f
bp:
	mA = m.Env.PyObject_SetItem(m, b, gf, av)
	a = m.M
	gg = mA
	goto bq
br:
	mT = m.Env.PyObject_SetItem(m, b, gr, ac)
	a = m.M
	gs = mT
	goto bs
bt:
	gu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gu {
		goto ax
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gv
	if gv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ax:
	aw = 92
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		f = aw
		g = b
		goto b
	}
	gw = 0
	gx = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[150])))
	mV = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[108])))
	mW = m.Env.PyDict_SetItem(m, y, mU, mV)
	a = m.M
	if mW < gw {
		h = aw
		i = y
		j = b
		k = gw
		goto c
	}
	gy = 0
	gz = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[151])))
	mY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[107])))
	mZ = m.Env.PyDict_SetItem(m, y, mX, mY)
	a = m.M
	if mZ < gy {
		h = aw
		i = y
		j = b
		k = gy
		goto c
	}
	gA = 0
	gB = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[152])))
	m1 = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[153])))
	m2 = m.Env.PyDict_SetItem(m, y, m0, m1)
	a = m.M
	if m2 < gA {
		h = aw
		i = y
		j = b
		k = gA
		goto c
	}
	cl = 0
	gC = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[129])))
	m4 = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[130])))
	m5 = m.Env.PyDict_SetItem(m, y, m3, m4)
	a = m.M
	if m5 < cl {
		h = aw
		i = y
		j = b
		k = cl
		goto c
	}
	bl = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[154])))
	m7 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[114])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[52])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[155])))
	ad = Fn5437(m, bl+751328, 8, m6, m7, m8, m9)
	a = m.M
	if ad == 0 {
		h = aw
		i = y
		j = b
		k = cl
		goto c
	}
	na = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = y
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bm {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bm + 1
	if bm == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	nb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nc = m.G9
	nd = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[156])))
	if nb != nc {
		goto bz
	}
	ne = m.Env.PyDict_SetItem(m, b, gD, ad)
	a = m.M
	gE = ne
bA:
	gF = 0
	if gE < gF {
		a3 = aw
		a4 = gF
		a5 = ad
		goto k
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gG {
		goto ay
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gH
	if gH != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ay:
	ax = 98
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		f = ax
		g = b
		goto b
	}
	gI = 0
	gJ = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[157])))
	nh = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[143])))
	ni = m.Env.PyDict_SetItem(m, z, ng, nh)
	a = m.M
	if ni < gI {
		n = ax
		o = gI
		p = z
		goto d
	}
	gK = 0
	gL = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[158])))
	nk = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[104])))
	nl = m.Env.PyDict_SetItem(m, z, nj, nk)
	a = m.M
	if nl < gK {
		n = ax
		o = gK
		p = z
		goto d
	}
	gM = 0
	gN = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[142])))
	nn = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[159])))
	no = m.Env.PyDict_SetItem(m, z, nm, nn)
	a = m.M
	if no < gM {
		n = ax
		o = gM
		p = z
		goto d
	}
	gO = 0
	gP = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[129])))
	nq = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[130])))
	nr = m.Env.PyDict_SetItem(m, z, np, nq)
	a = m.M
	if nr < gO {
		n = ax
		o = gO
		p = z
		goto d
	}
	cm = 0
	bn = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[160])))
	nt = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[114])))
	nu = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[52])))
	nv = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[161])))
	W = Fn5437(m, bn+751344, cm, ns, nt, nu, nv)
	a = m.M
	if W == cm {
		n = ax
		o = cm
		p = z
		goto d
	}
	nw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	nx = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(W)+64)) = cn
	gQ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < gQ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = gQ + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(W)+76)) = z
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bo + 1
	if bo == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nz = m.G9
	nA = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[163])))
	if ny != nz {
		goto bC
	}
	nB = m.Env.PyDict_SetItem(m, b, gR, W)
	a = m.M
	gS = nB
bD:
	gT = 0
	if gT <= gS {
		goto bE
	}
	h = ax
	i = W
	j = b
	k = gT
	goto c
bz:
	nf = m.Env.PyObject_SetItem(m, b, gD, ad)
	a = m.M
	gE = nf
	goto bA
bC:
	nC = m.Env.PyObject_SetItem(m, b, gR, W)
	a = m.M
	gS = nC
	goto bD
bE:
	gU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gU {
		goto az
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gV
	if gV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
az:
	ay = 101
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		f = ay
		g = b
		goto b
	}
	gW = 0
	gX = m.G1
	nD = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[164])))
	nE = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[143])))
	nF = m.Env.PyDict_SetItem(m, A, nD, nE)
	a = m.M
	if nF < gW {
		h = ay
		i = A
		j = b
		k = gW
		goto c
	}
	gY = 0
	gZ = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[158])))
	nH = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[104])))
	nI = m.Env.PyDict_SetItem(m, A, nG, nH)
	a = m.M
	if nI < gY {
		h = ay
		i = A
		j = b
		k = gY
		goto c
	}
	g0 = 0
	g1 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[142])))
	nK = *(*int32)(unsafe.Add(a, uint32(g1)+uint32(_consts[159])))
	nL = m.Env.PyDict_SetItem(m, A, nJ, nK)
	a = m.M
	if nL < g0 {
		h = ay
		i = A
		j = b
		k = g0
		goto c
	}
	g2 = 0
	g3 = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[129])))
	nN = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[130])))
	nO = m.Env.PyDict_SetItem(m, A, nM, nN)
	a = m.M
	if nO < g2 {
		h = ay
		i = A
		j = b
		k = g2
		goto c
	}
	co = 0
	bp = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[165])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[114])))
	nR = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[52])))
	nS = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[166])))
	X = Fn5437(m, bp+751360, co, nP, nQ, nR, nS)
	a = m.M
	if X == co {
		h = ay
		i = A
		j = b
		k = co
		goto c
	}
	nT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nU = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = cp
	g4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < g4 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = g4 + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = A
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bq + 1
	if bq == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nW = m.G9
	nX = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[164])))
	if nV != nW {
		goto bG
	}
	nY = m.Env.PyDict_SetItem(m, b, g5, X)
	a = m.M
	g6 = nY
bH:
	g7 = 0
	if g6 < g7 {
		a3 = ay
		a4 = g7
		a5 = X
		goto k
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < g8 {
		goto aA
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g9
	if g9 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aA:
	az = 104
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		f = az
		g = b
		goto b
	}
	ha = 0
	hb = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[167])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[168])))
	n2 = m.Env.PyDict_SetItem(m, B, n0, n1)
	a = m.M
	if n2 < ha {
		n = az
		o = ha
		p = B
		goto d
	}
	hc = 0
	hd = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[169])))
	n4 = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[170])))
	n5 = m.Env.PyDict_SetItem(m, B, n3, n4)
	a = m.M
	if n5 < hc {
		n = az
		o = hc
		p = B
		goto d
	}
	he = 0
	hf = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[171])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[172])))
	n8 = m.Env.PyDict_SetItem(m, B, n6, n7)
	a = m.M
	if n8 < he {
		n = az
		o = he
		p = B
		goto d
	}
	hg = 0
	hh = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[129])))
	oa = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[130])))
	ob = m.Env.PyDict_SetItem(m, B, n9, oa)
	a = m.M
	if ob < hg {
		n = az
		o = hg
		p = B
		goto d
	}
	cq = 0
	br = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[173])))
	od = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[114])))
	oe = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[52])))
	of = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[174])))
	ae = Fn5437(m, br+751376, cq, oc, od, oe, of)
	a = m.M
	if ae == cq {
		n = az
		o = cq
		p = B
		goto d
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = B
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs + 1
	if bs == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	oh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oi = m.G9
	oj = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[175])))
	if oh != oi {
		goto bI
	}
	ok = m.Env.PyDict_SetItem(m, b, hi, ae)
	a = m.M
	hj = ok
bJ:
	hk = 0
	if hk <= hj {
		goto bK
	}
	h = az
	i = ae
	j = b
	k = hk
	goto c
bG:
	nZ = m.Env.PyObject_SetItem(m, b, g5, X)
	a = m.M
	g6 = nZ
	goto bH
bI:
	ol = m.Env.PyObject_SetItem(m, b, hi, ae)
	a = m.M
	hj = ol
	goto bJ
bK:
	hl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hl {
		goto aB
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hm
	if hm != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aB:
	a2 = 109
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		f = a2
		g = b
		goto b
	}
	hn = 0
	ho = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[176])))
	on = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[177])))
	oo = m.Env.PyDict_SetItem(m, H, om, on)
	a = m.M
	if oo < hn {
		h = a2
		i = H
		j = b
		k = hn
		goto c
	}
	hp = 0
	hq = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[178])))
	oq = *(*int32)(unsafe.Add(a, uint32(hq)+uint32(_consts[105])))
	or = m.Env.PyDict_SetItem(m, H, op, oq)
	a = m.M
	if or < hp {
		h = a2
		i = H
		j = b
		k = hp
		goto c
	}
	hr = 0
	hs = m.G1
	os = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[129])))
	ot = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[130])))
	ou = m.Env.PyDict_SetItem(m, H, os, ot)
	a = m.M
	if ou < hr {
		h = a2
		i = H
		j = b
		k = hr
		goto c
	}
	cr = 0
	bt = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[179])))
	ow = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[114])))
	ox = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[52])))
	oy = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[180])))
	af = Fn5437(m, bt+751392, cr, ov, ow, ox, oy)
	a = m.M
	if af == cr {
		h = a2
		i = H
		j = b
		k = cr
		goto c
	}
	oz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+76)) = H
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bu + 1
	if bu == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
w:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oB = m.G9
	oC = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[181])))
	if oA != oB {
		goto bL
	}
	oD = m.Env.PyDict_SetItem(m, b, ht, af)
	a = m.M
	hu = oD
bM:
	hv = 0
	if hu < hv {
		a3 = a2
		a4 = hv
		a5 = af
		goto k
	}
	hw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hw {
		goto aC
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hx
	if hx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aC:
	ag = 116
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		f = ag
		g = b
		goto b
	}
	hy = 0
	hz = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[157])))
	oG = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[143])))
	oH = m.Env.PyDict_SetItem(m, r, oF, oG)
	a = m.M
	if oH < hy {
		n = ag
		o = hy
		p = r
		goto d
	}
	hA = 0
	hB = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[182])))
	oJ = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[183])))
	oK = m.Env.PyDict_SetItem(m, r, oI, oJ)
	a = m.M
	if oK < hA {
		n = ag
		o = hA
		p = r
		goto d
	}
	hC = 0
	hD = m.G1
	oL = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[184])))
	oM = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[185])))
	oN = m.Env.PyDict_SetItem(m, r, oL, oM)
	a = m.M
	if oN < hC {
		n = ag
		o = hC
		p = r
		goto d
	}
	hE = 0
	hF = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[142])))
	oP = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[159])))
	oQ = m.Env.PyDict_SetItem(m, r, oO, oP)
	a = m.M
	if oQ < hE {
		n = ag
		o = hE
		p = r
		goto d
	}
	hG = 0
	hH = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[186])))
	oS = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[119])))
	oT = m.Env.PyDict_SetItem(m, r, oR, oS)
	a = m.M
	if oT < hG {
		n = ag
		o = hG
		p = r
		goto d
	}
	hI = 0
	hJ = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[129])))
	oV = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[130])))
	oW = m.Env.PyDict_SetItem(m, r, oU, oV)
	a = m.M
	if oW < hI {
		n = ag
		o = hI
		p = r
		goto d
	}
	hK = 0
	bv = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[187])))
	oY = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[114])))
	oZ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[52])))
	o0 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[188])))
	Y = Fn5437(m, bv+751408, hK, oX, oY, oZ, o0)
	a = m.M
	if Y != 0 {
		goto bu
	}
	a3 = ag
	a4 = hK
	a5 = r
	goto k
bL:
	oE = m.Env.PyObject_SetItem(m, b, ht, af)
	a = m.M
	hu = oE
	goto bM
bw:
	o7 = m.Env.PyObject_SetItem(m, b, hN, Y)
	a = m.M
	hO = o7
	goto bx
by:
	hQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hQ {
		goto aD
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hR
	if hR != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aD:
	hS = 20
	hT = m.G1
	o8 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[111])))
	o9 = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[55])))
	aA = Fn5438(m, o8, o9, b)
	a = m.M
	if aA == 0 {
		f = hS
		g = b
		goto b
	}
	pa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	hU = 0
	hV = m.G1
	pb = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[52])))
	pc = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[111])))
	pd = m.Env.PyDict_SetItem(m, pb, pc, aA)
	a = m.M
	if !(hU <= pd) {
		h = hS
		i = aA
		j = b
		k = hU
		goto c
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hW {
		goto aE
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hX
	if hX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aE:
	hY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < hY {
		goto aF
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = hZ
	if hZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aF:
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		goto e
	}
	h0 = 0
	h1 = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[52])))
	pf = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[189])))
	pg = m.Env.PyDict_SetItem(m, pe, pf, a6)
	a = m.M
	if !(h0 <= pg) {
		h = 1
		i = h0
		j = a6
		k = 0
		goto c
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < h2 {
		goto j
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = h3
	if h3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto j
aK:
	po = m.Env.PyErr_Occurred(m)
	a = m.M
	if po != 0 {
		goto j
	}
	pp = m.G1
	pq = m.G3
	pr = *(*int32)(unsafe.Add(a, uint32(pq)))
	m.Env.PyErr_SetString(m, pr, pp+15628)
	a = m.M
	goto j
aM:
	iB = 0
	goto aN
}
func Fn5538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, bH, b, q, bI, bJ, ag, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var ah, K, bT, ai, bU, bV, s, aj, ak, bW, t, al, am, bX, bY, r int32
	var an, ao, C, bZ, ap, L, b0, aq, b1, b2, ar, D, as, u, at, b3 int32
	var b4, b5, c, au, av, aw, b6, N, b7, b8, b9, ca, cb, cc, ax, ay int32
	var cd, az, aA, aB, aC, ce, cf, cg, ch, aD, ci, cj, E, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, cu, cv, cw, aE, f, cx, O, cy, cz int32
	var cA, cB, cC, P, aF, aG, cD, cE, cF, cG, cH, cI, Q, aH, aI, d int32
	var cJ, aJ, cK, cL, cM, cN, cO, cP, aK, aL, cQ, aM, aN, x, aO, aP int32
	var cR, aQ, cS, aR, aS, cT, cU, F, aT, aU, G, H, e, aV, aW, R int32
	var aX, aY, aZ, a0, cV, I, a1, a2, k, cW, y, S, cX, g, cY, h int32
	var cZ, c0, c1, c2, a3, c3, a4, T, a5, U, V, a6, a7, W, a8, c4 int32
	var z, a9, X, Y, ba, c5, bb, Z, v, c6, c7, c8, J, aa, bc, ab int32
	var bd, c9, be, ac, bf, da, bg, A, ad, db, ae, dc, i, bh, bi, dd int32
	var bj, j, bk, l, bl, bm, bn, bo, B, bp, bq, br, bs, n, o, p int32
	var bt, bu, bv, bw, bx, by, bz, de, df, w, bA, bB, dg, dh, bC, bD int32
	var bE, bF, di, bG int32
	var dj int64
	_, _ = cw, cC
	af = 0
	bH = m.G0
	b = bH - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bI {
	case 0:
		goto J
	case 1:
		goto K
	default:
		bG = af
	}
L:
	m.G0 = b + 80
	return bG
s:
	di = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bG = di
	goto L
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5449(m, l0)
	a = m.M
	goto s
b:
	cW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cW == 0 {
		goto h
	}
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(y)+88))
	if S != 0 {
		goto M
	}
	g = 0
N:
	cY = m.G30
	h = *(*int32)(unsafe.Add(a, uint32(cY)))
	if g == h {
		i = S
		goto O
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+84))
	if -1 < c0 {
		goto l
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if c1&64 == 0 {
		goto l
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(c2)+84))
	if -1 < a3 {
		goto t
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if c3&64 == 0 {
		goto t
	}
	a4 = 1
	if g == h {
		z = a4
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if T == 0 {
		goto P
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 1 <= a5 {
		goto Q
	}
	a9 = 0
R:
	ae = a9
u:
	if ae == 0 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(y)+88))
	i = dc
O:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(y)+88)) = bh
	if i != 0 {
		goto S
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)+92))
	dd = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = bj
	n = dd
	o = bj
	p = bh
e:
	if n == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto o
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bz + 38916
	de = m.G6
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	w = m.Env.PyObject_CallFunction(m, df, bz+21592, b)
	a = m.M
	if w != 0 {
		goto T
	}
	if i == 0 {
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB == 0 {
		bE = i
		goto v
	}
c:
	bF = m.G1
	Fn5439(m, bF+92072, k, bF+1454)
	a = m.M
	goto h
U:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if I == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto s
i:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		goto h
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = a0 + 1
	goto h
a:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if e == 1 {
		goto U
	}
	if e != 0 {
		k = aw
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto i
j:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	e = G
	goto a
q:
	cJ = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[71])))
	if aJ != cK {
		goto V
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cL == 0 {
		goto W
	}
	cM = m.G1
	cN = m.G6
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+3345)
	a = m.M
	x = -1
x:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		e = x
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		G = x
		H = d
		goto j
	}
	e = x
	goto a
k:
	if f != 0 {
		goto X
	}
	Fn5539(m, c)
	a = m.M
	e = -1
	goto a
Y:
	if 1073741823 < D {
		k = C
		goto b
	}
	aE = D + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		k = C
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = C
	goto b
K:
	if l2 != 0 {
		goto i
	}
	k = 96
	goto b
J:
	bJ = m.G5
	if l2 == bJ {
		goto Z
	}
	ag = 92
	if l2 == 0 {
		k = ag
		goto b
	}
	bK = m.G1
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.Env.PyErr_SetString(m, bM, bK+56199)
	a = m.M
	k = ag
	goto b
Z:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[158])))
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bR = m.Env.PyObject_SetItem(m, bO, bP, bQ)
	a = m.M
	if !(0 <= bR) {
		k = 93
		goto b
	}
	bS = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[190])))
	K = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if ai == 0 {
		goto aa
	}
	bU = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, K, ah)
	a = m.M
	s = bU
ab:
	if s != 0 {
		goto ac
	}
	k = 94
	goto b
aa:
	bV = m.Env.PyObject_GetAttr(m, K, ah)
	a = m.M
	s = bV
	goto ab
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto y
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bW = m.G5
	if s != bW {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(q)+16))
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = al + 1
ad:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	r = m.Env.PyObject_VectorcallMethod(m, bY, b+48, int32(-2147483647), am)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	C = 95
	if r == 0 {
		k = C
		goto b
	}
	bZ = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[190])))
	L = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b0)+76))
	if aq == 0 {
		goto ae
	}
	b1 = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, L, ap, r)
	a = m.M
	ar = b1
af:
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	if ar < 0 {
		goto Y
	}
	if 1073741823 < D {
		goto r
	}
	as = D + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	u = *(*int32)(unsafe.Add(a, uint32(q)+16))
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
ag:
	dj = *(*int64)(unsafe.Add(a, uint32(q)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = base.I64_rotl(dj, int64(32))
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	c = m.Env.PyObject_VectorcallMethod(m, b5, b+48, int32(-2147483644), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	aw = 96
	if c == 0 {
		k = aw
		goto b
	}
	b6 = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[71])))
	if N != b7 {
		goto ah
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b8 == 0 {
		goto ai
	}
	b9 = m.G1
	ca = m.G6
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+3345)
	a = m.M
	e = -1
	goto a
ae:
	b2 = m.Env.PyObject_SetAttr(m, L, ap, r)
	a = m.M
	ar = b2
	goto af
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(N)+40))
	if aB == 0 {
		goto B
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if aC == 0 {
		goto B
	}
	ce = m.T0[aC].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	f = ce
	goto k
ai:
	cc = m.G5
	ax = Fn5454(m, c, cc, b+76)
	a = m.M
	if ax != 1 {
		e = ax
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
aj:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(cd)+40))
	if az == 0 {
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if aA == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aA
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 1
	goto a
B:
	cf = m.G73
	if N != cf {
		goto D
	}
	cg = m.Env.PyGen_GetCode(m, c)
	a = m.M
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+25)))
	if ch&1 == 0 {
		goto D
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aD {
		d = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
	d = c
	goto q
D:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[191])))
	E = m.Env.PyObject_VectorcallMethod(m, cj, b+48, int32(-2147483647), int32(0))
	a = m.M
	if E != 0 {
		f = E
		goto k
	}
	ck = m.G4
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_ExceptionMatches(m, cl)
	a = m.M
	if cm == 0 {
		f = E
		goto k
	}
	cn = m.G1
	co = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[191])))
	cq = m.Env.PyObject_HasAttr(m, c, cp)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, co)
	a = m.M
	if cq != 0 {
		f = E
		goto k
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cs
	ct = m.G1
	cu = m.G15
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ct+39124, b+32)
	a = m.M
	e = -1
	goto a
X:
	cx = m.Env.PyIter_Check(m, f)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cx != 0 {
		goto ak
	}
	cy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cy
	cz = m.G1
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, cz+102738, b+16)
	a = m.M
	P = -1
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		e = P
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG == 0 {
		G = P
		H = f
		goto j
	}
	e = P
	goto a
ak:
	cD = m.G74
	cE = m.G1
	if O == cD {
		goto al
	}
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[71])))
	if O != cF {
		d = f
		goto q
	}
al:
	cG = m.G1
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	m.Env.PyErr_SetString(m, cI, cG+56326)
	a = m.M
	Q = -1
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		e = Q
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI == 0 {
		G = Q
		H = f
		goto j
	}
	e = Q
	goto a
V:
	cR = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	aQ = m.T0[cR].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aQ
	if aQ == 0 {
		goto am
	}
	cS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cS)+40))
	if aR == 0 {
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if aS == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aS
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = 1
	goto a
W:
	cP = m.G5
	aK = Fn5454(m, d, cP, b+76)
	a = m.M
	if aK != 1 {
		x = aK
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aL + 1
an:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+40))
	if aM == 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if aN == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	x = 1
	goto x
am:
	cT = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cU = Fn5469(m, cT, b+76)
	a = m.M
	if cU != 0 {
		goto ao
	}
	F = 0
ap:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = F
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		e = F
		goto a
	}
	G = F
	H = d
	goto j
ao:
	F = -1
	goto ap
M:
	cX = *(*int32)(unsafe.Add(a, uint32(S)+4))
	g = cX
	goto N
l:
	db = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	ae = db
	goto u
t:
	if a3&67108864 == 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= X {
		goto aq
	}
	ad = 0
G:
	ae = ad
	goto u
d:
	a9 = z
	goto R
P:
	W = g
ar:
	if W == 0 {
		goto as
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if a8 != h {
		W = a8
		goto ar
	}
	z = a4
	goto d
Q:
	U = T + 16
	V = a5 + -1
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(U)))
	a7 = base.B2i32(a6 == h)
	if a6 == h {
		z = a7
		goto d
	}
	if V != 0 {
		U = U + 4
		V = V + -1
		goto at
	}
	z = a7
	goto d
as:
	c4 = m.G20
	z = base.B2i32(h == c4)
	goto d
aq:
	Y = h + 16
	ba = X
au:
	c5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if g == c5 {
		goto av
	}
	bb = ba + -1
	if bb != 0 {
		Y = Y + 4
		ba = bb
		goto au
	}
	Z = 0
aw:
	v = *(*int32)(unsafe.Add(a, uint32(h+16+Z<<2)))
	c6 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	if -1 < c7 {
		goto f
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if c8&64 == 0 {
		goto f
	}
	J = 1
	if g == v {
		A = J
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if aa == 0 {
		goto ax
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if bc < 1 {
		goto f
	}
	ab = aa + 16
	bd = bc
ay:
	c9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if c9 == v {
		A = J
		goto g
	}
	be = bd + -1
	if be == 0 {
		goto f
	}
	ab = ab + 4
	bd = be
	goto ay
av:
	ad = 1
	goto G
g:
	ad = A
	goto G
az:
	A = 0
	goto g
f:
	bg = Z + 1
	if bg != X {
		Z = bg
		goto aw
	}
	goto az
ax:
	ac = g
aA:
	if ac == 0 {
		goto aB
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+128))
	if bf != v {
		ac = bf
		goto aA
	}
	A = J
	goto g
aB:
	da = m.G20
	if v == da {
		A = J
		goto g
	}
	goto f
S:
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bk + 1
aC:
	l = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	if l == 0 {
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bl + 1
H:
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bm + 1
aD:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bn + 1
aE:
	bo = *(*int32)(unsafe.Add(a, uint32(y)+92))
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = i
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	if l == 0 {
		n = B
		o = 0
		p = j
		goto e
	}
aF:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < br {
		n = B
		o = l
		p = j
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bs
	if bs != 0 {
		n = B
		o = l
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = B
	o = l
	p = j
	goto e
I:
	if l != 0 {
		goto aF
	}
	n = B
	o = 0
	p = j
	goto e
v:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	goto c
T:
	m.Env.PyException_SetCause(m, w, i)
	a = m.M
	dg = m.G6
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	m.Env.PyErr_SetObject(m, dh, w)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		goto c
	}
	bE = w
	goto v
}
func Fn6291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c7, j2, b, j3, b1, b2, c8, j4, j5, Y, br, j6, j7, j8, bs, c9 int32
	var c, b3, da, j9, b4, ka, aV, db, bt, kb, kc, kd, dc, dd, de, ke int32
	var kf, kg, df, b5, dg, P, kh, dh, ki, di, kj, kk, E, b6, x, kl int32
	var dj, km, dk, kn, ko, at, b7, dl, dm, kp, kq, bu, bv, dn, do, dp int32
	var dq, aW, dr, au, ds, g, dt, du, dv, dw, dx, dy, aX, dz, kr, ks int32
	var dA, dB, aY, dC, kt, dD, b8, dE, dF, aZ, ku, kv, kw, kx, b9, dG int32
	var dH, ky, kz, kA, a0, dI, ca, dJ, dK, cb, dL, a1, a2, dM, o, dN int32
	var dO, cc, kB, cd, av, a3, dP, dQ, dR, ce, kC, dS, dT, kD, kE, kF int32
	var dU, kG, kH, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, a4, f, l int32
	var a5, d5, bw, kI, cf, Z, kJ, d6, cg, d7, ch, d8, kK, aw, F, G int32
	var d9, kL, ci, kM, bx, ea, eb, kN, kO, kP, ec, kQ, cj, ed, ee, ef int32
	var eg, kR, kS, kT, kU, Q, aa, kV, kW, by, ck, eh, ei, ej, ek, ax int32
	var el, a6, em, H, en, eo, ep, eq, er, es, et, kX, eu, kY, ev, kZ int32
	var k0, I, k1, ew, k2, ex, k3, k4, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, ay, k5, k6, eK, eL, a7, eM, eN, eO, bz, eP, eQ int32
	var eR, bA, eS, eT, eU, eV, k7, bB, ab, R, k8, eW, k9, la, lb, lc int32
	var ld, cl, eX, eY, cm, le, eZ, cn, e0, lf, lg, co, bC, lh, cp, li int32
	var a8, e1, e2, lj, lk, ll, e3, lm, bD, ln, e4, lo, lp, h, cq, e5 int32
	var lq, lr, az, cr, e6, e7, e8, ls, lt, lu, lv, lw, lx, ly, lz, e9 int32
	var fa, lA, ac, aA, fb, fc, fd, lB, fe, lC, ff, lD, lE, fg, bE, fh int32
	var fi, lF, fj, lG, fk, lH, lI, ad, cs, lJ, fl, lK, fm, lL, lM, ae int32
	var fn, fo, fp, fq, fr, fs, ft, aB, lN, lO, fu, aC, lP, fv, lQ, fw int32
	var lR, lS, i, ct, lT, fx, fy, lU, lV, lW, lX, lY, lZ, l4, l5, l6 int32
	var l7, l8, bF, l9, bG, cu, fz, y, fA, ma, mb, mc, fB, a9, fC, fD int32
	var af, md, me, mf, bH, bI, fE, fF, fG, fH, fI, ba, cv, fJ, aD, fK int32
	var fL, fM, fN, cw, bJ, fO, fP, fQ, fR, mg, cx, mh, bb, fS, fT, mi int32
	var mj, mk, fU, z, ml, cy, fV, fW, fX, fY, mm, mn, mo, mp, bc, fZ int32
	var mq, mr, ms, bK, cz, f0, f1, f2, f3, f4, f5, bd, f6, mt, bL, f7 int32
	var f8, cA, f9, ga, gb, gc, p, gd, ge, mu, cB, mv, be, gf, gg, mw int32
	var mx, my, gh, cC, gi, mz, gj, mA, mB, j, cD, gk, mC, mD, aE, cE int32
	var gl, gm, gn, mE, mF, mG, mH, mI, mJ, mK, mL, gp, gq, mM, ag, aF int32
	var gr, gs, mN, gt, mO, gu, mP, mQ, gv, bM, gw, gx, mR, gy, mS, gz int32
	var mT, mU, ah, cF, mV, gA, mW, gB, mX, mY, ai, gC, gD, gE, gF, gG int32
	var gH, bN, aG, mZ, m0, J, m1, gI, m2, gJ, m3, m4, k, cG, m5, cH int32
	var gK, gL, m6, m7, m8, m9, na, nb, nc, nd, ne, nf, ng, bf, nh, aj int32
	var cI, gM, gN, ni, nj, nk, gO, aH, gP, gQ, nl, nm, nn, bO, cJ, gR int32
	var gS, gT, gU, gV, bg, cK, gW, bh, gX, gY, gZ, g0, aI, g1, g2, no int32
	var g3, np, g4, nq, nr, K, g5, ns, g6, nt, g7, nu, nv, nw, nx, g8 int32
	var g9, ha, hb, hc, bP, cL, bi, bj, bk, S, ny, hd, nz, he, nA, nB int32
	var ak, hf, nC, nD, bQ, cM, hg, hh, hi, hj, bl, al, hk, hl, nE, am int32
	var hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, cN, nF, hy, A int32
	var nG, hz, nH, nI, an, cO, hA, nJ, hB, hC, aJ, nK, nL, q, bR, cP int32
	var nM, nN, B, cQ, nO, hD, nP, hE, nQ, nR, L, nS, hF, nT, hG, nU int32
	var nV, ao, hH, hI, nW, nX, cR, cS, hJ, hK, hL, hM, aK, bS, hN, hO int32
	var nY, ap, hP, aL, hQ, hR, hS, hT, hU, hV, cT, cU, cV, cW, nZ, n0 int32
	var bT, cX, hW, hX, hY, hZ, aM, cY, h0, h1, h2, n1, aq, h3, ar, h4 int32
	var h5, h6, h7, h8, h9, ia, n2, ib, n3, ic, n4, n5, N, n6, id, n7 int32
	var ie, n8, n9, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, aN, aO int32
	var ir, is, it, cZ, c0, iu, iv, iw, ix, iy, iz, iA, iB, c1, iC, iD int32
	var iE, iF, iG, iH, c2, iI, iJ, iK, iL, O, oa, ob, c3, c4, iM, iN int32
	var iO, iP, aP, bm, iQ, iR, oc, od, bn, iS, iT, iU, iV, bU, c5, iW int32
	var iX, n, iY, bV, iZ, i0, i1, i2, bo, i3, i4, d, e, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, C, D int32
	var c6, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, bW, r, s, t int32
	var u, T, U, V, v, w, W, X, bX, jx, jy, bY, jz, jA, bZ, jB int32
	var jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, aQ, as, aR, aS int32
	var aT, aU, jO, jP, jQ, jR, jS, jT, jU, jV, b0, jW, jX, bp, bq int32
	var oe, of, og, jY, jZ, oh, oi, j0, j1 int64
	var oj, ok float64
	_, _, _, _, _ = j8, kd, kx, kA, kF
	c7 = 0
	j2 = m.G0
	b = j2 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c7
	j3 = m.G1
	oe = *(*int64)(unsafe.Add(a, uint32(j3)+uint32(_consts[192])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oe
	if l3 == c7 {
		goto U
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b1 < 0 {
		goto e
	}
	if b1 == 0 {
		goto U
	}
	switch l2 {
	case 0:
		goto V
	case 1:
		goto bl
	default:
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	bt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt + 66297
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bt + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt + 102944
	kb = m.G15
	kc = *(*int32)(unsafe.Add(a, uint32(kb)))
	kd = m.Env.PyErr_Format(m, kc, bt+102398, b+48)
	a = m.M
e:
	dg = m.G1
	Fn6151(m, dg+66192, 205, dg+1275)
	a = m.M
	bp = 0
	bq = b
k:
	m.G0 = bq + 160
	return bp
o:
	if aS == 0 {
		goto p
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jO {
		goto p
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jP
	if jP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
p:
	if aR == 0 {
		goto q
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jQ {
		goto q
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jR
	if jR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
q:
	if aU == 0 {
		goto r
	}
	jS = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jS {
		goto r
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jT
	if jT != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
r:
	if aT == 0 {
		goto s
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jU {
		goto s
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jV
	if jV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
s:
	b0 = *(*int32)(unsafe.Add(a, uint32(as)+108))
	if b0 == 0 {
		bp = aQ
		bq = as
		goto k
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jW {
		bp = aQ
		bq = as
		goto k
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jX
	if jX != 0 {
		bp = aQ
		bq = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	bp = aQ
	bq = as
	goto k
d:
	bX = *(*int32)(unsafe.Add(a, uint32(t)+156))
	if bX == 0 {
		goto t
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jx {
		goto t
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jy
	if jy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
t:
	bY = *(*int32)(unsafe.Add(a, uint32(t)+152))
	if bY == 0 {
		goto u
	}
	jz = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jz {
		goto u
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = jA
	if jA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+148))
	if bZ == 0 {
		goto v
	}
	jB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jB {
		goto v
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jC
	if jC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
v:
	if s == 0 {
		goto w
	}
	jD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jD {
		goto w
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jE
	if jE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if w == 0 {
		goto x
	}
	jF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jF {
		goto x
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jG
	if jG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	jH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < jH {
		goto y
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = jI
	if jI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if v == 0 {
		goto z
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jJ {
		goto z
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jK
	if jK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if u == 0 {
		goto A
	}
	jL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jL {
		goto A
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jM
	if jM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	jN = m.G1
	Fn6151(m, jN+66192, V, jN+1275)
	a = m.M
	aQ = 0
	as = t
	aR = T
	aS = U
	aT = W
	aU = X
	goto o
W:
	bW = 0
	r = jr
	s = js
	t = b
	u = jt
	T = bW
	U = bW
	V = ju
	v = jv
	w = jw
	W = bW
	X = bW
	goto d
X:
	jr = jm
	js = 0
	jt = jn
	ju = jo
	jv = jp
	jw = jq
	goto W
b:
	c6 = 0
	jm = c6
	jn = C
	jo = D
	jp = c6
	jq = c6
	goto X
Y:
	kh = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[193])))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+4))
	di = *(*int32)(unsafe.Add(a, uint32(ki)+72))
	if di == 0 {
		goto bn
	}
	kj = m.T0[di].(func(*base.Module, int32, int32) int32)(m, c, dh)
	a = m.M
	E = kj
bo:
	b6 = 0
	x = 206
	if E == b6 {
		C = b6
		D = x
		goto b
	}
	kl = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[194])))
	km = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(km)+72))
	if dk == 0 {
		goto bp
	}
	kn = m.T0[dk].(func(*base.Module, int32, int32) int32)(m, E, dj)
	a = m.M
	at = kn
bq:
	if at != 0 {
		goto br
	}
	b7 = 0
	jr = b7
	js = E
	jt = b6
	ju = x
	jv = b7
	jw = b7
	goto W
bs:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto Z
	}
	ke = m.G17
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_GivenExceptionMatches(m, de, kf)
	a = m.M
	if kg != 0 {
		goto bt
	}
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = df
	C = df
	D = 206
	goto b
bu:
	if Y == 0 {
		goto e
	}
	dc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dc {
		goto e
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dd
	if dd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
B:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b3
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b3
	da = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[195])))
	b4 = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[196])))
	ka = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, j9, b4, ka)
	a = m.M
	if aV == b3 {
		goto bs
	}
	db = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < db {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = db + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aV
	P = aV
	goto Y
U:
	if l2 != 1 {
		goto bm
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < c9 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = c9 + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	c = bs
	goto B
V:
	j4 = m.G1
	j5 = Fn6255(m, l3, l1+l2<<2, b+112, b+108, l2, b1, j4+66297)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if j5 < 0 {
		goto bu
	}
	if l2 != 0 {
		c = Y
		goto B
	}
	if Y != 0 {
		c = Y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	br = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br + 66297
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = br + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br + 102944
	j6 = m.G15
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = m.Env.PyErr_Format(m, j7, br+102398, b+80)
	a = m.M
	goto e
bl:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < c8 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = c8 + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b2
	goto V
Z:
	b5 = Fn6162(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b5
	if b5 != 0 {
		P = b5
		goto Y
	}
	C = 0
	D = 206
	goto b
bt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Z
bn:
	kk = m.Env.PyObject_GetAttr(m, c, dh)
	a = m.M
	E = kk
	goto bo
bp:
	ko = m.Env.PyObject_GetAttr(m, E, dj)
	a = m.M
	at = ko
	goto bq
br:
	dl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dl {
		goto aa
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dm
	if dm != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aa:
	kp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	kq = m.G28
	if kp == kq {
		goto by
	}
	aW = P
	dr = b + 116
	au = 0
	ds = -2147483647
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	g = Fn6158(m, aW, dr, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	if au == 0 {
		goto C
	}
	dt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dt {
		goto C
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = du
	if du != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dv = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dv {
		goto ab
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dw
	if dw != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	dx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dx {
		goto ac
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dy
	if dy != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ac:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	if g == aX {
		C = aX
		D = x
		goto b
	}
	dz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kr = m.G29
	if dz == kr {
		goto bA
	}
	ks = m.G12
	if dz != ks {
		goto bB
	}
	dA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dA != 2 {
		aZ = dA
		goto ad
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dC {
		dD = dB
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = dC + 1
	kt = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dD = kt
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	b8 = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(b8)))
	if dE <= 1073741823 {
		dK = dE
		cb = b8
		dL = aY
		goto ae
	}
	a1 = b8
	a2 = aY
af:
	dM = *(*int32)(unsafe.Add(a, uint32(g)))
	if dM <= 1073741823 {
		goto bD
	}
	a4 = b + 156
	f = a1
	l = a2
l:
	a5 = b + 116
	d5 = b + 144
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	bw = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(bw)+92))
	cf = kI
bE:
	Z = *(*int32)(unsafe.Add(a, uint32(cf)))
	if Z == 0 {
		goto bF
	}
	kJ = m.G5
	if Z != kJ {
		goto bG
	}
bF:
	d6 = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if d6 != 0 {
		cf = d6
		goto bE
	}
	cg = 0
	aw = cg
	F = cg
	G = cg
bH:
	d9 = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[195])))
	ci = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[197])))
	kM = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, kL, ci, kM)
	a = m.M
	if bx == 0 {
		goto bI
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ea {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = ea + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bx
bK:
	kQ = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[198])))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+52))
	ef = *(*int32)(unsafe.Add(a, uint32(ed)+56))
	if ef == 0 {
		goto ag
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	if eg == 0 {
		goto ag
	}
	kR = m.T0[eg].(func(*base.Module, int32, int32) int32)(m, f, cj)
	a = m.M
	Q = kR
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Q
	if Q == 0 {
		goto bL
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+148))
	kV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kW = m.G28
	if kV == kW {
		goto bM
	}
	ax = 0
	el = a5
	a6 = aa
	em = -2147483647
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	H = Fn6158(m, a6, el, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	if ax == 0 {
		goto D
	}
	en = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < en {
		goto D
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eo
	if eo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	ep = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ep {
		goto ai
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eq
	if eq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < er {
		goto aj
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = es
	if es != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aj:
	et = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = et
	if H == et {
		goto f
	}
	kX = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[193])))
	kY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(kY)+72))
	if ev == 0 {
		goto bO
	}
	kZ = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, c, eu)
	a = m.M
	I = kZ
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	if I == 0 {
		a7 = H
		goto E
	}
	k1 = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[199])))
	k2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(k2)+76))
	if ex == 0 {
		goto bQ
	}
	k3 = m.T0[ex].(func(*base.Module, int32, int32, int32) int32)(m, I, ew, H)
	a = m.M
	ey = k3
bR:
	if ey < 0 {
		a7 = H
		goto E
	}
	ez = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ez {
		goto ak
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eA
	if eA != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eB {
		goto al
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eC
	if eC != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
al:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eD
	if F == eD {
		goto F
	}
	eE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eE {
		goto F
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eF
	if eF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	if aw == 0 {
		goto G
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eG {
		goto G
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eH
	if eH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
G:
	if G == 0 {
		goto H
	}
	eI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eI {
		goto H
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eJ
	if eJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
H:
	ay = 0
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[200])))
	eK = m.Env.PySequence_Contains(m, f, k6)
	a = m.M
	if ay <= eK {
		goto bS
	}
	d = ay
	e = 211
a:
	i5 = 0
	i6 = i5
	i7 = d
	i8 = e
	i9 = i5
bT:
	ja = i6
	jb = i7
	jc = i8
	jd = i9
	je = 0
bU:
	jf = ja
	jg = 0
	jh = jb
	ji = jc
	jj = jd
	jk = je
bV:
	jl = 0
	r = jf
	s = jg
	t = b
	u = jh
	T = f
	U = l
	V = ji
	v = jj
	w = jk
	W = jl
	X = jl
	goto d
by:
	bu = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dn {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dn + 1
bW:
	do = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < do {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = do + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bv
	dp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dp {
		goto am
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dq
	if dq != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
am:
	aW = bv
	dr = b + 112
	au = bu
	ds = 2
	goto bz
an:
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
	a4 = d1
	f = d3
	l = d4
	goto l
bD:
	dZ = dM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dZ
	d0 = b + 156
	if dZ != 0 {
		a4 = d0
		f = a1
		l = a2
		goto l
	}
	d1 = d0
	d2 = g
	d3 = a1
	d4 = a2
	goto an
bB:
	o = m.Env.PyObject_GetIter(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = o
	if o == 0 {
		C = aX
		D = x
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dN {
		goto ao
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dO
	if dO != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ao:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cc
	kB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(kB)+112))
	av = m.T0[cd].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = av
	if av == cc {
		dP = cc
		goto bY
	}
	a3 = m.T0[cd].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if a3 != 0 {
		goto bZ
	}
	dP = 1
bY:
	dQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dQ {
		goto ap
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dR
	if dR != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ap:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	kC = Fn6292(m)
	a = m.M
	if kC != 0 {
		C = ce
		D = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dP
	dS = m.G1
	if av != 0 {
		goto b0
	}
	dT = 21592
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dS + dT
	kD = m.G35
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = m.Env.PyErr_Format(m, kE, dS+44210, b+32)
	a = m.M
	C = ce
	D = x
	goto b
ae:
	*(*int32)(unsafe.Add(a, uint32(cb))) = dK + 1
	a1 = cb
	a2 = dL
	goto af
b2:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a0
	dI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < dI {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = dI + 1
b3:
	ca = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741824 <= dJ {
		a1 = ca
		a2 = a0
		goto af
	}
	dK = dJ
	cb = ca
	dL = a0
	goto ae
ad:
	if aZ < 3 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	ku = m.G1
	kv = m.G35
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	kx = m.Env.PyErr_Format(m, kw, ku+102482, b)
	a = m.M
	C = aX
	D = x
	goto b
bA:
	dF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dF == 2 {
		goto b2
	}
	aZ = dF
	goto ad
b4:
	b9 = 0
	if aZ < b9 {
		C = b9
		D = x
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aZ
	dG = m.G1
	if aZ != 0 {
		goto b5
	}
	dH = 21592
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dG + dH
	ky = m.G35
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	kA = m.Env.PyErr_Format(m, kz, dG+44210, b+16)
	a = m.M
	C = b9
	D = x
	goto b
b5:
	dH = 102944
	goto b6
bZ:
	dU = 0
	kG = m.T0[cd].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	kH = Fn6293(m, kG)
	a = m.M
	if dU <= kH {
		goto b7
	}
	dV = 0
	jm = dV
	jn = dU
	jo = x
	jp = dV
	jq = a3
	goto X
b0:
	dT = 102944
	goto b1
b7:
	dW = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(dW <= 1073741823) {
		a4 = b + 152
		f = a3
		l = av
		goto l
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dX
	dY = b + 152
	if dX == 0 {
		d1 = dY
		d2 = o
		d3 = a3
		d4 = av
		goto an
	}
	a4 = dY
	f = a3
	l = av
	goto l
bG:
	d7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < d7 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = d7 + 1
b8:
	ch = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < d8 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = d8 + 1
b9:
	kK = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aw = Z
	F = ch
	G = kK
	goto bH
c:
	iY = *(*int32)(unsafe.Add(a, uint32(bw)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = aw
	if bV == 0 {
		goto I
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iZ {
		goto I
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = i0
	if i0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
I:
	if F == 0 {
		goto J
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i1 {
		goto J
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i2
	if i2 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
J:
	bo = 0
	if G == bo {
		d = bo
		e = n
		goto a
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i3 {
		d = bo
		e = n
		goto a
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = i4
	if i4 != 0 {
		d = bo
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	d = bo
	e = n
	goto a
K:
	oa = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ob = m.G28
	if oa == ob {
		goto ca
	}
	aP = 0
	bm = O
	iQ = -2147483647
	iR = a5
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = od
	bn = Fn6158(m, bm, iR, iQ)
	a = m.M
	if aP == 0 {
		goto L
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iS {
		goto L
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iT
	if iT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
L:
	iU = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iU {
		goto aq
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = iV
	if iV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aq:
	bU = 210
	if bn == 0 {
		n = bU
		goto c
	}
	c5 = 0
	Fn6192(m, bn, c5, c5, c5)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < iW {
		n = bU
		goto c
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = iX
	if iX != 0 {
		n = bU
		goto c
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	n = bU
	goto c
bS:
	lm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if eK != 1 {
		goto cc
	}
	ln = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[202])))
	if bD == 0 {
		goto cd
	}
	lo = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, e4)
	a = m.M
	h = lo
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = h
	cq = 212
	if h == 0 {
		d = ay
		e = cq
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lq = m.G25
	lr = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[203])))
	if e5 != lq {
		goto cf
	}
	cr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cr&1 == 0 {
		goto cg
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < e6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = e6 + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = az
	aA = az
ci:
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		goto ar
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ar:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fd
	lB = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[202])))
	lC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(lC)+76))
	if ff == fd {
		goto cj
	}
	lD = m.T0[ff].(func(*base.Module, int32, int32, int32) int32)(m, c, fe, aA)
	a = m.M
	fg = lD
ck:
	bE = 0
	if fg < bE {
		d = bE
		e = cq
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fh {
		goto as
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fi
	if fi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
as:
	lF = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[202])))
	lG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fk == 0 {
		goto cl
	}
	lH = m.T0[fk].(func(*base.Module, int32, int32) int32)(m, c, fj)
	a = m.M
	ad = lH
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ad
	cs = 213
	if ad == 0 {
		d = bE
		e = cs
		goto a
	}
	lJ = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[204])))
	lK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if fm == 0 {
		goto cn
	}
	lL = m.T0[fm].(func(*base.Module, int32, int32) int32)(m, c, fl)
	a = m.M
	ae = lL
co:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ae
	if ae == 0 {
		d = bE
		e = cs
		goto a
	}
	fn = 0
	fo = Fn6266(m, ad, ae)
	a = m.M
	if fn <= fo {
		goto cp
	}
	bi = fn
	bj = 0
	bk = cs
m:
	i6 = bi
	i7 = bj
	i8 = bk
	i9 = 0
	goto bT
g:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eR
	bA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bA == eR {
		goto M
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eS {
		goto M
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eT
	if eT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
M:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(bw)+88))
	k7 = m.G31
	bB = 208
	if eV == eU {
		n = bB
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	R = *(*int32)(unsafe.Add(a, uint32(k7)))
	if ab == R {
		goto N
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(k8)+84))
	if eW&67108864 == 0 {
		goto cq
	}
	k9 = Fn6163(m, ab, R)
	a = m.M
	co = k9
at:
	if co == 0 {
		n = bB
		goto c
	}
N:
	bC = m.G1
	Fn6151(m, bC+66192, 208, bC+1275)
	a = m.M
	Fn6152(m, bw, b+148, b+156, b+152)
	a = m.M
	lh = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[195])))
	cp = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[205])))
	li = *(*int32)(unsafe.Add(a, uint32(cp)+12))
	a8 = m.Env.X_PyDict_GetItem_KnownHash(m, lh, cp, li)
	a = m.M
	if a8 == 0 {
		goto cr
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < e1 {
		O = a8
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = e1 + 1
	O = a8
	goto K
f:
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eO
	bz = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bz == eO {
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eP {
		goto g
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eQ
	if eQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	goto g
bI:
	eb = m.Env.PyErr_Occurred(m)
	a = m.M
	if eb == 0 {
		goto au
	}
	kN = m.G17
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = m.Env.PyErr_GivenExceptionMatches(m, eb, kO)
	a = m.M
	if kP != 0 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto f
au:
	ec = Fn6162(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ec
	if ec == 0 {
		goto f
	}
	goto bK
cs:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
ag:
	if ee == 0 {
		goto ct
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	if kS != 0 {
		kT = Fn6294(m, f, cj)
		a = m.M
		Q = kT
		goto ah
	}
ct:
	kU = Fn6295(m, f, cj)
	a = m.M
	Q = kU
	goto ah
E:
	eM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eM {
		goto f
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eN
	if eN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto f
bL:
	eL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if eL == 0 {
		goto g
	}
	a7 = eL
	goto E
bM:
	by = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < eh {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = eh + 1
cu:
	ei = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ei {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ei + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	ej = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ej {
		goto av
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ek
	if ek != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
av:
	ax = ck
	el = b + 112
	a6 = by
	em = 2
	goto bN
bO:
	k0 = m.Env.PyObject_GetAttr(m, c, eu)
	a = m.M
	I = k0
	goto bP
bQ:
	k4 = m.Env.PyObject_SetAttr(m, I, ew, H)
	a = m.M
	ey = k4
	goto bR
cq:
	la = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(la)+84))
	if -1 < lb {
		goto n
	}
	if -1 < eW {
		goto n
	}
	lc = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if lc&1073741824 == 0 {
		goto n
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(R)+87)))
	if ld&64 == 0 {
		goto n
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if cl == 0 {
		goto cw
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	if eX < 1 {
		n = bB
		goto c
	}
	eY = eX
	cm = cl + 16
cx:
	le = *(*int32)(unsafe.Add(a, uint32(cm)))
	if le == R {
		goto N
	}
	eZ = eY + -1
	if eZ == 0 {
		n = bB
		goto c
	}
	eY = eZ
	cm = cm + 4
	goto cx
n:
	lg = m.Env.PyErr_GivenExceptionMatches(m, ab, R)
	a = m.M
	co = lg
	goto at
cw:
	cn = ab
cy:
	if cn == 0 {
		goto cz
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(cn)+128))
	if e0 != R {
		cn = e0
		goto cy
	}
	goto N
cz:
	lf = m.G20
	co = base.B2i32(R == lf)
	goto at
cr:
	e2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e2 == 0 {
		goto aw
	}
	lj = m.G17
	lk = *(*int32)(unsafe.Add(a, uint32(lj)))
	ll = m.Env.PyErr_GivenExceptionMatches(m, e2, lk)
	a = m.M
	if ll != 0 {
		goto cA
	}
	n = 210
	goto c
aw:
	e3 = Fn6162(m, cp)
	a = m.M
	if e3 != 0 {
		O = e3
		goto K
	}
	n = 210
	goto c
cA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aw
ax:
	iL = 0
	ja = iL
	jb = iI
	jc = iJ
	jd = iL
	je = iK
	goto bU
ay:
	d = 0
	e = 215
	goto a
O:
	d = 0
	e = c2
	goto a
az:
	iH = 0
	r = iC
	s = iH
	t = b
	u = iD
	T = f
	U = l
	V = iE
	v = iF
	w = iG
	W = iH
	X = p
	goto d
aA:
	c1 = 0
	iC = c1
	iD = iA
	iE = iB
	iF = c1
	iG = c1
	goto az
aB:
	iz = 0
	r = iv
	s = iz
	t = b
	u = iw
	T = f
	U = l
	V = ix
	v = iy
	w = iz
	W = A
	X = p
	goto d
P:
	iu = 0
	iv = iu
	iw = cZ
	ix = c0
	iy = iu
	goto aB
h:
	ir = m.G5
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < is {
		aQ = ir
		as = b
		aR = f
		aS = l
		aT = aN
		aU = aO
		goto o
	}
	it = m.G5
	*(*int32)(unsafe.Add(a, uint32(it))) = is + 1
	aQ = it
	as = b
	aR = f
	aS = l
	aT = aN
	aU = aO
	goto o
aC:
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
	aN = ip
	aO = iq
	goto h
aD:
	ny = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[206])))
	nz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	he = *(*int32)(unsafe.Add(a, uint32(nz)+72))
	if he == 0 {
		goto cB
	}
	nA = m.T0[he].(func(*base.Module, int32, int32) int32)(m, c, hd)
	a = m.M
	ak = nA
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ak
	hf = 216
	if ak != 0 {
		goto cD
	}
	iA = 0
	iB = hf
	goto aA
cc:
	mz = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[207])))
	if bD == 0 {
		goto cE
	}
	mA = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, gj)
	a = m.M
	j = mA
cF:
	cD = 225
	if j == 0 {
		d = ay
		e = cD
		goto a
	}
	gk = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mC = m.G25
	mD = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[203])))
	if gk != mC {
		goto cG
	}
	cE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cE&1 == 0 {
		goto cH
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gl {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = gl + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	aF = aE
cJ:
	gr = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gr {
		goto aE
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gs
	if gs != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	mN = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[207])))
	mO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(mO)+76))
	if gu == 0 {
		goto cK
	}
	mP = m.T0[gu].(func(*base.Module, int32, int32, int32) int32)(m, c, gt, aF)
	a = m.M
	gv = mP
cL:
	bM = 0
	if gv < bM {
		d = bM
		e = cD
		goto a
	}
	gw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < gw {
		goto aF
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = gx
	if gx != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aF:
	mR = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[207])))
	mS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if gz == 0 {
		goto cM
	}
	mT = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, c, gy)
	a = m.M
	ah = mT
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ah
	cF = 226
	if ah == 0 {
		d = bM
		e = cF
		goto a
	}
	mV = m.G1
	gA = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[208])))
	mW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(mW)+72))
	if gB == 0 {
		goto cO
	}
	mX = m.T0[gB].(func(*base.Module, int32, int32) int32)(m, c, gA)
	a = m.M
	ai = mX
cP:
	if ai == 0 {
		d = bM
		e = cF
		goto a
	}
	gC = 0
	gD = Fn6266(m, ah, ai)
	a = m.M
	if gD < gC {
		bi = ai
		bj = gC
		bk = cF
		goto m
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gE {
		goto aG
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gF
	if gF != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gG {
		goto aH
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gH
	if gH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aH:
	if gD == 0 {
		goto cQ
	}
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bN
	aG = 227
	mZ = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[205])))
	J = Fn6147(m, m0)
	a = m.M
	if J == bN {
		d = bN
		e = aG
		goto a
	}
	m1 = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[208])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if gJ == 0 {
		goto cR
	}
	m3 = m.T0[gJ].(func(*base.Module, int32, int32) int32)(m, c, gI)
	a = m.M
	k = m3
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k
	if k == 0 {
		goto Q
	}
	cG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m5 = m.G11
	if cG != m5 {
		goto cT
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		gL = cH
		goto cU
	}
	gK = cH + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = gK
	gL = gK
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	aj = k
	cI = gL
cV:
	if 1073741823 < cI {
		goto aI
	}
	gM = cI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gM
	if gM != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	gN = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = nj
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aj
	nk = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	aH = Fn6268(m, b+112, nk+46, gO<<25>>31+int32(uint32(gO)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aH
	if aH == 0 {
		goto Q
	}
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto aJ
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	nl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	nm = m.G28
	if nl == nm {
		goto cW
	}
	nn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gV = -2147483647
	bg = J
	cK = nn
	gW = d5
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aH
	bh = Fn6158(m, bg, gW, gV)
	a = m.M
	Fn6137(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gX {
		goto aK
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gY
	if gY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gZ {
		goto aL
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = g0
	if g0 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
aL:
	if bh == 0 {
		c2 = aG
		goto O
	}
	aI = 0
	Fn6192(m, bh, aI, aI, aI)
	a = m.M
	g1 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < g1 {
		d = aI
		e = aG
		goto a
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = g2
	if g2 != 0 {
		d = aI
		e = aG
		goto a
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	d = aI
	e = aG
	goto a
cd:
	lp = m.Env.PyObject_GetAttr(m, c, e4)
	a = m.M
	h = lp
	goto ce
i:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	if ac == 0 {
		d = ay
		e = cq
		goto a
	}
	aA = ac
	goto ci
cY:
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if e7 != 0 {
		goto cZ
	}
	fa = e9
c0:
	lA = m.Env.PyLong_FromLong(m, fa+1)
	a = m.M
	ac = lA
	goto i
cf:
	lx = m.G22
	if e5 != lx {
		goto c1
	}
	oj = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ly = m.Env.PyFloat_FromDouble(m, base.F64_add(oj, float64(1)))
	a = m.M
	ac = ly
	goto i
cg:
	e7 = cr & 2
	e8 = int32(uint32(cr) >> 3)
	if e8 == 1 {
		goto cY
	}
	if e8 != 2 {
		goto c2
	}
	of = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	og = int64(*(*uint32)(unsafe.Add(a, uint32(h)+12)))
	jY = of<<30 | og
	if e7 != 0 {
		goto c3
	}
	jZ = jY
c4:
	ls = m.Env.PyLong_FromLongLong(m, jZ+1)
	a = m.M
	ac = ls
	goto i
c2:
	lt = m.G25
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+48))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	lw = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, h, az)
	a = m.M
	ac = lw
	goto i
c3:
	jZ = 0 - jY
	goto c4
c1:
	lz = m.Env.PyNumber_InPlaceAdd(m, h, az)
	a = m.M
	ac = lz
	goto i
cZ:
	fa = 0 - e9
	goto c0
cj:
	lE = m.Env.PyObject_SetAttr(m, c, fe, aA)
	a = m.M
	fg = lE
	goto ck
cl:
	lI = m.Env.PyObject_GetAttr(m, c, fj)
	a = m.M
	ad = lI
	goto cm
cn:
	lM = m.Env.PyObject_GetAttr(m, c, fl)
	a = m.M
	ae = lM
	goto co
cp:
	fp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fp {
		goto aM
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fq
	if fq != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fr = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fr {
		goto aN
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fs
	if fs != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aN:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ft
	if fo == ft {
		goto c5
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[205])))
	fu = Fn6147(m, lO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fu
	aC = 214
	if fu == aB {
		d = aB
		e = aC
		goto a
	}
	lP = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[204])))
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if fw == 0 {
		goto c6
	}
	lR = m.T0[fw].(func(*base.Module, int32, int32) int32)(m, c, fv)
	a = m.M
	i = lR
c7:
	if i == 0 {
		d = aB
		e = aC
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lT = m.G11
	if ct != lT {
		goto c8
	}
	fx = *(*int32)(unsafe.Add(a, uint32(i)))
	if fx <= 1073741823 {
		goto c9
	}
	y = i
R:
	fA = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = mb
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	mc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(y)+16))
	a9 = Fn6268(m, b+112, mc+44, fB<<25>>31+int32(uint32(fB)>>2)&7)
	a = m.M
	if a9 == 0 {
		bi = y
		bj = aB
		bk = aC
		goto m
	}
	fC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fC {
		goto aO
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fD
	if fD != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aO:
	af = *(*int32)(unsafe.Add(a, uint32(b)+148))
	md = *(*int32)(unsafe.Add(a, uint32(af)+4))
	me = m.G28
	if md == me {
		goto da
	}
	mf = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fI = -2147483647
	ba = af
	cv = mf
	fJ = d5
db:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a9
	aD = Fn6158(m, ba, fJ, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aD
	Fn6137(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fK {
		goto aP
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = fL
	if fL != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aP:
	fM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fM {
		goto aQ
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = fN
	if fN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aQ:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	if aD == cw {
		d = cw
		e = aC
		goto a
	}
	bJ = 0
	Fn6192(m, aD, bJ, bJ, bJ)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fO {
		goto aR
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fP
	if fP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	d = bJ
	e = aC
	goto a
c5:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fQ
	fR = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[195])))
	cx = *(*int32)(unsafe.Add(a, uint32(fR)+uint32(_consts[197])))
	mh = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, mg, cx, mh)
	a = m.M
	if bb == fQ {
		goto dc
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fS {
		z = bb
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = fS + 1
	z = bb
aS:
	ml = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[200])))
	fV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+52))
	fX = *(*int32)(unsafe.Add(a, uint32(fV)+56))
	if fX == 0 {
		goto aT
	}
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	if fY == 0 {
		goto aT
	}
	mm = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, f, cy)
	a = m.M
	bc = mm
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bc
	fZ = 215
	if bc != 0 {
		goto dd
	}
	iI = 0
	iJ = fZ
	iK = z
	goto ax
c6:
	lS = m.Env.PyObject_GetAttr(m, c, fv)
	a = m.M
	i = lS
	goto c7
aV:
	if 1073741823 < cu {
		y = bG
		goto R
	}
	fz = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fz
	if fz != 0 {
		y = bG
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	y = bG
	goto R
c8:
	lU = m.G25
	if ct != lU {
		goto de
	}
	lV = m.G25
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+44))
	lX = m.T0[lW].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	bF = lX
aW:
	if bF == 0 {
		iI = aB
		iJ = aC
		iK = i
		goto ax
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(i)))
	bG = bF
	cu = l9
	goto aV
c9:
	fy = fx + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = fy
	bG = i
	cu = fy
	goto aV
de:
	lY = m.G22
	if ct == lY {
		lZ = m.G22
		l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+44))
		l5 = m.T0[l4].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		bF = l5
		goto aW
	}
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[212])))
	l8 = m.Env.PyObject_Format(m, i, l7)
	a = m.M
	bF = l8
	goto aW
da:
	bH = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fE {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = fE + 1
df:
	fF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fF {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = fF + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bI
	fG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < fG {
		goto aX
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = fH
	if fH != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aX:
	fI = 2
	ba = bI
	cv = bH
	fJ = b + 140
	goto db
dc:
	fT = m.Env.PyErr_Occurred(m)
	a = m.M
	if fT == 0 {
		goto dh
	}
	mi = m.G17
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	mk = m.Env.PyErr_GivenExceptionMatches(m, fT, mj)
	a = m.M
	if mk == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	fU = Fn6162(m, cx)
	a = m.M
	if fU == 0 {
		goto ay
	}
	z = fU
	goto aS
aT:
	if fW == 0 {
		goto di
	}
	mn = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	if mn != 0 {
		mo = Fn6294(m, f, cy)
		a = m.M
		bc = mo
		goto aU
	}
di:
	mp = Fn6295(m, f, cy)
	a = m.M
	bc = mp
	goto aU
dd:
	mq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	mr = m.G28
	if mq == mr {
		goto dj
	}
	ms = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f4 = ms
	f5 = -2147483647
	bd = z
	f6 = a5
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f4
	mt = Fn6158(m, bd, f6, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mt
	bL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bL == 0 {
		goto S
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < f7 {
		goto S
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = f8
	if f8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	f9 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < f9 {
		goto aY
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ga
	if ga != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gb {
		goto aZ
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gc
	if gc != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aZ:
	p = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if p == 0 {
		c2 = fZ
		goto O
	}
	gd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gd
	ge = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[195])))
	cB = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[213])))
	mv = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	be = m.Env.X_PyDict_GetItem_KnownHash(m, mu, cB, mv)
	a = m.M
	if be == gd {
		goto dl
	}
	gf = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gf {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = gf + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = be
	S = be
	goto aD
dj:
	bK = *(*int32)(unsafe.Add(a, uint32(z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	cz = *(*int32)(unsafe.Add(a, uint32(z)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f0 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = f0 + 1
dn:
	f1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < f1 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = f1 + 1
do:
	f2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < f2 {
		goto a0
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = f3
	if f3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a0:
	f4 = bK
	f5 = 2
	bd = cz
	f6 = b + 112
	goto dk
dl:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto a1
	}
	mw = m.G17
	mx = *(*int32)(unsafe.Add(a, uint32(mw)))
	my = m.Env.PyErr_GivenExceptionMatches(m, gg, mx)
	a = m.M
	if my != 0 {
		goto dp
	}
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gh
	gi = gh
dq:
	iA = gi
	iB = 216
	goto aA
a1:
	cC = Fn6162(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cC
	if cC != 0 {
		S = cC
		goto aD
	}
	gi = 0
	goto dq
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cE:
	mB = m.Env.PyObject_GetAttr(m, c, gj)
	a = m.M
	j = mB
	goto cF
j:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ag
	if ag == 0 {
		bi = j
		bj = ay
		bk = cD
		goto m
	}
	aF = ag
	goto cJ
dr:
	gp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if gm != 0 {
		goto ds
	}
	gq = gp
dt:
	mM = m.Env.PyLong_FromLong(m, gq+1)
	a = m.M
	ag = mM
	goto j
cG:
	mJ = m.G22
	if gk != mJ {
		goto du
	}
	ok = *(*float64)(unsafe.Add(a, uint32(j)+8))
	mK = m.Env.PyFloat_FromDouble(m, base.F64_add(ok, float64(1)))
	a = m.M
	ag = mK
	goto j
cH:
	gm = cE & 2
	gn = int32(uint32(cE) >> 3)
	if gn == 1 {
		goto dr
	}
	if gn != 2 {
		goto dv
	}
	oh = int64(*(*uint32)(unsafe.Add(a, uint32(j)+16)))
	oi = int64(*(*uint32)(unsafe.Add(a, uint32(j)+12)))
	j0 = oh<<30 | oi
	if gm != 0 {
		goto dw
	}
	j1 = j0
dx:
	mE = m.Env.PyLong_FromLongLong(m, j1+1)
	a = m.M
	ag = mE
	goto j
dv:
	mF = m.G25
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+48))
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.T0[mH].(func(*base.Module, int32, int32) int32)(m, j, aE)
	a = m.M
	ag = mI
	goto j
dw:
	j1 = 0 - j0
	goto dx
du:
	mL = m.Env.PyNumber_InPlaceAdd(m, j, aE)
	a = m.M
	ag = mL
	goto j
ds:
	gq = 0 - gp
	goto dt
cK:
	mQ = m.Env.PyObject_SetAttr(m, c, gt, aF)
	a = m.M
	gv = mQ
	goto cL
cM:
	mU = m.Env.PyObject_GetAttr(m, c, gy)
	a = m.M
	ah = mU
	goto cN
cO:
	mY = m.Env.PyObject_GetAttr(m, c, gA)
	a = m.M
	ai = mY
	goto cP
Q:
	cL = 0
	jf = cL
	jg = J
	jh = bN
	ji = aG
	jj = cL
	jk = cL
	goto bV
cQ:
	no = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[193])))
	np = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(np)+72))
	if g4 == 0 {
		goto dy
	}
	nq = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, c, g3)
	a = m.M
	K = nq
dz:
	g5 = 228
	if K == 0 {
		c2 = g5
		goto O
	}
	ns = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[214])))
	nt = *(*int32)(unsafe.Add(a, uint32(K)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(nt)+76))
	if g7 == 0 {
		goto dA
	}
	nu = m.G5
	nv = m.T0[g7].(func(*base.Module, int32, int32, int32) int32)(m, K, g6, nu)
	a = m.M
	g8 = nv
dB:
	g9 = 0
	if g8 < g9 {
		bi = K
		bj = g9
		bk = g5
		goto m
	}
	ha = 0
	hb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hb {
		aN = ha
		aO = ha
		goto h
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hc
	bP = 0
	if hc != 0 {
		aN = bP
		aO = bP
		goto h
	}
	io = K
	ip = bP
	iq = bP
	goto aC
cR:
	m4 = m.Env.PyObject_GetAttr(m, c, gI)
	a = m.M
	k = m4
	goto cS
cT:
	m6 = m.G25
	if cG != m6 {
		goto dC
	}
	m7 = m.G25
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+44))
	m9 = m.T0[m8].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bf = m9
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bf
	if bf == 0 {
		goto Q
	}
	nh = *(*int32)(unsafe.Add(a, uint32(k)))
	aj = bf
	cI = nh
	goto cV
dC:
	na = m.G22
	if cG == na {
		nb = m.G22
		nc = *(*int32)(unsafe.Add(a, uint32(nb)+44))
		nd = m.T0[nc].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bf = nd
		goto a2
	}
	ne = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[212])))
	ng = m.Env.PyObject_Format(m, k, nf)
	a = m.M
	bf = ng
	goto a2
cW:
	bO = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bO
	cJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gR {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gR + 1
dD:
	gS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < gS {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gS + 1
dE:
	gT = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gT {
		goto a3
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gU
	if gU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a3:
	gV = 2
	bg = cJ
	cK = bO
	gW = b + 140
	goto cX
dy:
	nr = m.Env.PyObject_GetAttr(m, c, g3)
	a = m.M
	K = nr
	goto dz
dA:
	nw = m.G5
	nx = m.Env.PyObject_SetAttr(m, K, g6, nw)
	a = m.M
	g8 = nx
	goto dB
cB:
	nB = m.Env.PyObject_GetAttr(m, c, hd)
	a = m.M
	ak = nB
	goto cC
cD:
	nC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	nD = m.G28
	if nC == nD {
		goto dF
	}
	bl = S
	al = 0
	hk = -2147483648
	hl = a5
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	nE = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[215])))
	if am == 0 {
		hx = al
		goto dH
	}
	hm = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hm {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = hm + 1
dI:
	hn = m.Env.PyObject_Vectorcall(m, bl, hl, hk, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hn
	if al == 0 {
		goto T
	}
	ho = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ho {
		goto T
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hp
	if hp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
T:
	hq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hq {
		goto a4
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hr
	if hr != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < hs {
		goto a5
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = ht
	if ht != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a5:
	hu = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hu {
		goto a6
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hv
	if hv != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a6:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hw
	if hn != 0 {
		goto dJ
	}
	hx = hw
dH:
	cN = 0
	iC = cN
	iD = cN
	iE = hf
	iF = cN
	iG = hx
	goto az
dF:
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hg {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = hg + 1
dK:
	hh = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hh {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hh + 1
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bQ
	hi = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hi {
		goto a7
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hj
	if hj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a7:
	bl = bQ
	al = cM
	hk = 1
	hl = b + 112
	goto dG
dJ:
	nF = m.G1
	hy = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[216])))
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	nG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if hz == 0 {
		goto dM
	}
	nH = m.T0[hz].(func(*base.Module, int32, int32) int32)(m, c, hy)
	a = m.M
	an = nH
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = an
	cO = 0
	hA = 217
	if an == cO {
		cZ = cO
		c0 = hA
		goto P
	}
	nJ = Fn6276(m, an, A)
	a = m.M
	if nJ == -1 {
		cZ = cO
		c0 = hA
		goto P
	}
	hB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hB {
		goto a8
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hC
	if hC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
a8:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aJ
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[217])))
	q = Fn6147(m, nL)
	a = m.M
	if q != 0 {
		goto dO
	}
	bR = 0
	r = bR
	s = bR
	t = b
	u = bR
	T = f
	U = l
	V = 218
	v = bR
	w = aJ
	W = A
	X = p
	goto d
dM:
	nI = m.Env.PyObject_GetAttr(m, c, hy)
	a = m.M
	an = nI
	goto dN
dO:
	cP = 222
	nM = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[218])))
	B = Fn6147(m, nN)
	a = m.M
	if B == 0 {
		cQ = 0
		r = q
		s = cQ
		t = b
		u = cQ
		T = f
		U = l
		V = cP
		v = cQ
		w = aJ
		W = A
		X = p
		goto d
	}
	nO = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[193])))
	nP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(nP)+72))
	if hE == 0 {
		goto dP
	}
	nQ = m.T0[hE].(func(*base.Module, int32, int32) int32)(m, c, hD)
	a = m.M
	L = nQ
dQ:
	if L != 0 {
		goto dR
	}
	cU = B
	cV = 0
	cW = aJ
a9:
	r = q
	s = cU
	t = b
	u = cV
	T = f
	U = l
	V = cP
	v = 0
	w = cW
	W = A
	X = p
	goto d
dP:
	nR = m.Env.PyObject_GetAttr(m, c, hD)
	a = m.M
	L = nR
	goto dQ
dS:
	nZ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	n0 = m.G28
	if nZ == n0 {
		goto dT
	}
	aM = q
	cY = 0
	h0 = -2147483648
	h1 = b + 112 | 4
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p
	h2 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n1
	aq = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[220])))
	if aq == 0 {
		ia = aM
		goto dV
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < h3 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = h3 + 1
dW:
	ar = m.Env.PyObject_Vectorcall(m, aM, h1, h0, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ar
	Fn6137(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < h4 {
		goto ba
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = h5
	if h5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < h6 {
		goto bb
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = h7
	if h7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bb:
	h8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < h8 {
		goto bc
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = h9
	if h9 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bc:
	if ar != 0 {
		goto dX
	}
	ia = 0
dV:
	ii = ia
	ij = 0
dY:
	iv = ii
	iw = ij
	ix = 218
	iy = 0
	goto aB
dR:
	nS = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[221])))
	nT = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if hG == 0 {
		goto dZ
	}
	nU = m.T0[hG].(func(*base.Module, int32, int32) int32)(m, L, hF)
	a = m.M
	ao = nU
d0:
	if ao != 0 {
		goto d1
	}
	r = q
	s = B
	t = b
	u = 0
	T = f
	U = l
	V = cP
	v = L
	w = aJ
	W = A
	X = p
	goto d
dZ:
	nV = m.Env.PyObject_GetAttr(m, L, hF)
	a = m.M
	ao = nV
	goto d0
d1:
	hH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hH {
		goto bd
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hI
	if hI != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bd:
	nW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	nX = m.G28
	if nW == nX {
		goto d2
	}
	aK = B
	bS = 0
	hN = a5
	hO = -2147483648
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	nY = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[222])))
	if ap == 0 {
		cU = aK
		cV = ao
		cW = bS
		goto a9
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hP {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = hP + 1
d4:
	aL = m.Env.PyObject_Vectorcall(m, aK, hN, hO, ap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	Fn6137(m, bS)
	a = m.M
	hQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hQ {
		goto be
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hR
	if hR != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
be:
	hS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hS {
		goto bf
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hT
	if hT != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bf:
	hU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hU {
		goto bg
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hV
	if hV != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bg:
	if aL != 0 {
		goto dS
	}
	cT = 0
	cU = cT
	cV = cT
	cW = cT
	goto a9
d2:
	cR = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hJ {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hJ + 1
d5:
	hK = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hK {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hK + 1
d6:
	hL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hL {
		goto bh
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hM
	if hM != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bh:
	aK = cR
	bS = cS
	hN = b + 112
	hO = 1
	goto d3
dT:
	bT = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bT
	cX = *(*int32)(unsafe.Add(a, uint32(q)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hW {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = hW + 1
d7:
	hX = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < hX {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = hX + 1
d8:
	hY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hY {
		goto bi
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hZ
	if hZ != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bi:
	aM = cX
	cY = bT
	h0 = 1
	h1 = b + 112
	goto dU
d9:
	ik = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ik {
		goto bj
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = il
	if il != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	im = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < im {
		aN = A
		aO = p
		goto h
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = in
	if in != 0 {
		aN = A
		aO = p
		goto h
	}
	io = N
	ip = A
	iq = p
	goto aC
dX:
	n2 = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[193])))
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(n3)+72))
	if ic == 0 {
		goto ea
	}
	n4 = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, c, ib)
	a = m.M
	N = n4
eb:
	if N != 0 {
		goto ec
	}
	cZ = 0
	c0 = 218
	goto P
ea:
	n5 = m.Env.PyObject_GetAttr(m, c, ib)
	a = m.M
	N = n5
	goto eb
ec:
	n6 = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[214])))
	n7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(n7)+76))
	if ie == 0 {
		goto ed
	}
	n8 = m.T0[ie].(func(*base.Module, int32, int32, int32) int32)(m, N, id, ar)
	a = m.M
	ig = n8
ee:
	ih = 0
	if ih <= ig {
		goto d9
	}
	ii = N
	ij = ih
	goto dY
ed:
	n9 = m.Env.PyObject_SetAttr(m, N, id, ar)
	a = m.M
	ig = n9
	goto ee
ca:
	c3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < iM {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = iM + 1
ef:
	iN = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < iN {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = iN + 1
eg:
	iO = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < iO {
		goto bk
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = iP
	if iP != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bk:
	aP = c4
	bm = c3
	iQ = 2
	iR = b + 112
	goto cb
}
func Fn9660(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9551(m, jF+16980, s, jF+1909)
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
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[223])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[224])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[225])))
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
	j0 = m.G22
	if dG != j0 {
		goto bM
	}
	j1 = Fn9661(m, I, aR)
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
	dS = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[224])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[226])))
	ke = m.G5
	if cE == ke {
		goto bR
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(dT)+84))
	kg = m.G11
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
	kj = m.G35
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	by = Fn9547(m, kk, b+36, -2147483647)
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
	Fn9582(m, by, a6, a6, a6)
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
	j6 = Fn9634(m, j5)
	a = m.M
	cD = j6
	goto bN
bM:
	j2 = m.G25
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
	d1 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[227])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[227])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[228])))
	d7 = Fn9644(m, aT, ku)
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
	ea = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[229])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[230])))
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
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[231])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[232])))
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
	ev = Fn9647(m, aU, aV)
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
	ep = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[224])))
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
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kN
	b5 = 260
	kO = m.G35
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	bz = Fn9547(m, kP, b+36, -2147483647)
	a = m.M
	if bz == cJ {
		aI = J
		aJ = b5
		aK = cJ
		goto g
	}
	a9 = 0
	Fn9582(m, bz, a9, a9, a9)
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
	kT = m.G24
	kU = m.G23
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
	cO = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[225])))
	eN = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eN {
		X = cO
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = eN + 1
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[225])))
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
	eQ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[229])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[224])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[232])))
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
	e = Fn9662(m, aG, bc, e0)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[234])))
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
	le = m.G23
	if ad == le {
		goto aB
	}
	lf = m.G24
	if ad == lf {
		goto aB
	}
	lg = m.G5
	if ad != lg {
		goto cD
	}
aB:
	lh = m.G23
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
	al = Fn9638(m, l1, -1, 1)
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
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[235])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[236])))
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
	lx = Fn9663(m, l1)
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
	lq = m.G23
	if av == lq {
		goto aF
	}
	lr = m.G24
	if av == lr {
		goto aF
	}
	ls = m.G5
	if av != ls {
		goto cK
	}
aF:
	lt = m.G23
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
	ln = m.G22
	if cQ == ln {
		goto s
	}
	lo = m.G25
	if cQ != lo {
		goto cM
	}
	if ae != bB {
		goto s
	}
	bC = 1
	goto t
cM:
	lp = m.G11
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
	gv = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[234])))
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
	mu = m.G23
	if ah == mu {
		goto aH
	}
	mv = m.G24
	if ah == mv {
		goto aH
	}
	mw = m.G5
	if ah != mw {
		goto cR
	}
aH:
	mx = m.G23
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
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[235])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[236])))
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
	c2 = Fn9662(m, A, c1, 1)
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
	mO = Fn9663(m, c)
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
	be = Fn9638(m, l1, -1, 1)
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
	lz = m.G25
	if ly == lz {
		C = cb
		goto aQ
	}
	fy = 0
	lA = Fn9664(m, b+60)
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
	lD = m.G12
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
	bf = Fn9665(m, r, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	fB = 291
	if bf == cS {
		bs = fB
		bt = cS
		goto j
	}
	bD = 0
	fC = Fn9666(m, bf, e)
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
	lI = Fn9646(m, l1)
	a = m.M
	ag = lI
	goto aS
c2:
	lH = Fn9645(m, l1)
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
	lU = m.G42
	fZ = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, r, C)
	a = m.M
	if lU != fZ {
		Y = fZ
		goto f
	}
	lV = m.G42
	f0 = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < f0 {
		goto x
	}
	lW = m.G42
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = f1
	if f1 != 0 {
		goto x
	}
	lX = m.G42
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
	l5 = m.G15
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_Format(m, l6, l4+102789, b+16)
	a = m.M
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f2
	bs = 293
	bt = f2
	goto j
aW:
	lR = m.G25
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
	bg = Fn9638(m, l1, -1, 1)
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
	f9 = Fn9647(m, bh, e)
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
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[237])))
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
	mc = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[238])))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[239])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[240])))
	cT = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[241])))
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
	mg = m.G18
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, mf+66012, b)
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
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	bG = Fn9547(m, mp, cM, -2147483647)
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
	gX = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[227])))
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
	mH = m.G23
	if aw == mH {
		goto a5
	}
	mI = m.G24
	if aw == mI {
		goto a5
	}
	mJ = m.G5
	if aw != mJ {
		goto dl
	}
a5:
	mK = m.G23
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
	mE = m.G22
	if cW == mE {
		goto v
	}
	mF = m.G25
	if cW != mF {
		goto dn
	}
	if ai != bI {
		goto v
	}
	bJ = 1
	goto w
dn:
	mG = m.G11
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
	cZ = Fn9641(m, c, -1)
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
	g3 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[227])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[235])))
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
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[236])))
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
	m0 = m.G25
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
	m6 = Fn9634(m, m5)
	a = m.M
	dc = m6
	goto bg
dw:
	m3 = m.G22
	if g5 != m3 {
		goto bb
	}
	m4 = Fn9667(m, K, L)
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
	ho = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[234])))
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
	nd = m.G23
	if aj == nd {
		goto bi
	}
	ne = m.G24
	if aj == ne {
		goto bi
	}
	nf = m.G5
	if aj != nf {
		goto dG
	}
bi:
	ng = m.G23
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
	hI = Fn9666(m, t, e)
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
	an = Fn9638(m, l1, bO, bO)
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
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[235])))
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
	nk = m.G23
	if ao == nk {
		goto bk
	}
	nl = m.G24
	if ao == nl {
		goto bk
	}
	nm = m.G5
	if ao != nm {
		goto dM
	}
bk:
	nn = m.G23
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
	iK = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[230])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[230])))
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
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[231])))
	bl = m.Env.PyObject_VectorcallMethod(m, nW, b+32, int32(-2147483647), dl)
	a = m.M
	Fn9534(m, ay)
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
	bm = Fn9669(m, d, bl)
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
	nv = m.G23
	if aq == nv {
		goto br
	}
	nw = m.G24
	if aq == nw {
		goto br
	}
	nx = m.G5
	if aq != nx {
		goto d1
	}
br:
	ny = m.G23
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
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[243])))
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
	ib = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[230])))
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
	nB = Fn9641(m, g, hW)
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
	ih = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[224])))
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
	ij = Fn9668(m, aZ, a0)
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
	ip = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[230])))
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
	bk = Fn9669(m, F, a1)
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
	nQ = Fn9649(m, g, bk)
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
	nX = Fn9655(m, g, bm)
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
	bo = Fn9665(m, j, bn)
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
	iR = Fn9666(m, bo, e)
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
	iU = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[230])))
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
	n6 = Fn9655(m, c, a3)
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
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[236])))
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
	n9 = Fn9655(m, g, bq)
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
	i4 = Fn9641(m, c, -1)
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
	dp = Fn9662(m, j, br, 1)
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
	ob = Fn9663(m, c)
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
