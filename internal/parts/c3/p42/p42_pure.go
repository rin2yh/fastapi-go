//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p41"
	"unsafe"
)

func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dh + 40610
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dh + 20997
	pP = m.G15
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.Env.PyErr_Format(m, pQ, dh+99579, b+48)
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
	Fn265(m, pJ+40537, 438, pJ+1573)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gg + 40610
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gg + 20997
	sZ = m.G15
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_Format(m, s0, gg+99579, b+80)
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
	Fn265(m, iJ+40537, 440, iJ+1573)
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
	pT = Fn393(m, l3, is, b+128, gw, b+112, l2, dg, pS+40610, gw)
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
	pO = Fn393(m, l3, is, b+128, gr, b+112, l2, dg, pN+40610, gr)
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
	p5 = m.G23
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
	n = Fn261(m, cA, iS, iT, gD)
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
	qb = Fn431(m, af, i2)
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
	Fn265(m, oY+40537, fZ, oY+1573)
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
	Fn265(m, o0+40537, f4, o0+1573)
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
	p1 = m.G18
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	p3 = m.Env.PyErr_GivenExceptionMatches(m, iM, p2)
	a = m.M
	if p3 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b1:
	iN = Fn268(m, gA)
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
	sU = Fn411(m)
	a = m.M
	if sU != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dC
	sV = m.G1
	sW = m.G26
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_Format(m, sX, sV+42843, b+32)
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
	qf = m.G31
	if jc == qf {
		goto b7
	}
	qg = m.G32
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
	qk = m.G31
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
	qm = m.G27
	qn = *(*int32)(unsafe.Add(a, uint32(qm)))
	qo = Fn289(m, jq, qn)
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
	qu = Fn431(m, aL, jC)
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
	Fn235(m, me)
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
	rF = Fn431(m, d, lk)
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
	qI = Fn431(m, j, jP)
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
	Fn235(m, a4)
	a = m.M
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gP
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	I = Fn261(m, qz, b+132, -2147483647, gP)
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
	jM = Fn385(m, f, 0)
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
	qR = Fn431(m, d, jZ)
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
	qW = Fn431(m, d, j1)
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
	q1 = Fn431(m, d, j3)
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
	q6 = Fn431(m, j, j5)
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
	rg = Fn431(m, j, kf)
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
	rb = Fn431(m, j, j8)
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
	rn = Fn431(m, d, km)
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
	rs = Fn431(m, d, ko)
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
	rx = Fn431(m, d, kq)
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
	rA = m.G23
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
	Fn235(m, dq)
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
	rK = Fn431(m, d, lm)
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
	rU = Fn431(m, d, lu)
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
	rP = Fn431(m, d, lp)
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
	r7 = m.G23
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
	rZ = Fn431(m, d, lw)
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
	r4 = Fn431(m, d, ly)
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
	Fn235(m, ds)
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
	sg = m.G32
	if mC == sg {
		goto d1
	}
	sh = m.G31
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
	dC = ss + 20997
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
	sm = m.G26
	sn = *(*int32)(unsafe.Add(a, uint32(sm)))
	so = m.Env.PyErr_Format(m, sn, sl+99663, b)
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
	mN = 20997
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mM + mN
	sp = m.G26
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, mM+42843, b+16)
	a = m.M
	hG = hz
	hH = mL
	goto S
ef:
	mN = 100125
	goto eg
d9:
	su = m.G1
	m0 = 0
	aR = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aR == 0 {
		dC = su + 100125
		dD = 1
		dE = m0
		dF = 0
		goto p
	}
	sv = m.G1
	a9 = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if a9 == 0 {
		dC = sv + 20997
		dD = 2
		dE = m0
		dF = aR
		goto p
	}
	sw = m.G1
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cM == 0 {
		dC = sw + 20997
		dD = 3
		dE = a9
		dF = aR
		goto p
	}
	m1 = 0
	sx = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	sy = Fn414(m, sx, 4)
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
func Fn1239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bi, b, l, C, W, bj, bk, g, bl, X, bm, Y, D, Z, bn int32
	var aa, bo, ab, E, ac, bp, ad, bq, ae, F, af, br, ag, bs, ah, G int32
	var ai, bt, aj, bu, ak, H, al, bv, am, bw, an, I, ao, bx, ap, by int32
	var aq, bz, d, bA, ar, bB, as, bC, at, bD, au, bE, av, bF, aw, bG int32
	var e, n, bH, bI, bJ, ax, ay, o, az, aA, p, aB, aC, q, aD, aE int32
	var r, aF, aG, s, aH, aI, t, aJ, aK, aL, J, K, L, N, O, P int32
	var Q, c, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, aM, aN, aO, aP, b5, R, b6, j, aQ int32
	var aR, b7, b8, b9, aS, h, i, aT, ca, aU, cb, cc, S, cd, ce, aV int32
	var cf, aW, cg, ch, ci, cj, T, aX, aY, aZ, a0, a1, u, a2, a3, f int32
	var v, a4, a5, w, a6, a7, x, a8, a9, y, ba, bb, z, bc, bd, A int32
	var be, bf, B, bg, bh, k int32
	var U, ck, cl, cm, cn int64
	_ = bJ
	V = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	l = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cn
	if l3 == V {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C <= -1 {
		goto a
	}
	if C == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	W = 0
	bj = m.G1
	bk = Fn1153(m, l3, l1+l2<<2, b+32, b+64, W, C, bj+41709)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk < W {
		goto z
	}
	if g != 0 {
		D = g
		goto A
	}
	bl = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < X {
		goto B
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = X + 1
B:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	D = Y
A:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z != 0 {
		E = Z
		goto C
	}
	bn = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < aa {
		goto D
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = aa + 1
D:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	E = ab
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		F = ac
		goto E
	}
	bp = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ad {
		goto F
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad + 1
F:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	F = ae
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af != 0 {
		G = af
		goto G
	}
	br = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ag {
		goto H
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ag + 1
H:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	G = ah
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai != 0 {
		H = ai
		goto I
	}
	bt = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto J
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
J:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	H = ak
I:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al != 0 {
		I = al
		goto K
	}
	bv = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < am {
		goto L
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = am + 1
L:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	I = an
K:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao != 0 {
		J = E
		K = D
		L = ao
		N = F
		O = G
		P = H
		Q = I
		goto u
	}
	bx = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ap {
		goto M
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ap + 1
M:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	J = E
	K = D
	L = aq
	N = F
	O = G
	P = H
	Q = I
u:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto e
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[31])))
	bM = m.Env.PyDict_SetItem(m, c, bL, K)
	a = m.M
	if bM < 0 {
		goto b
	}
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[32])))
	bP = m.Env.PyDict_SetItem(m, c, bO, J)
	a = m.M
	if bP < 0 {
		goto b
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[33])))
	bS = m.Env.PyDict_SetItem(m, c, bR, N)
	a = m.M
	if bS < 0 {
		goto b
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[34])))
	bV = m.Env.PyDict_SetItem(m, c, bU, O)
	a = m.M
	if bV < 0 {
		goto b
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[35])))
	bY = m.Env.PyDict_SetItem(m, c, bX, P)
	a = m.M
	if bY < 0 {
		goto b
	}
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[36])))
	b1 = m.Env.PyDict_SetItem(m, c, b0, Q)
	a = m.M
	if b1 < 0 {
		goto b
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[37])))
	b4 = m.Env.PyDict_SetItem(m, c, b3, L)
	a = m.M
	if 0 <= b4 {
		goto N
	}
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	aO = m.G1
	Fn942(m, aO+41691, 755, aO+1742)
	a = m.M
	f = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		k = f
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		k = f
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = f
d:
	m.G0 = b + 96
	return k
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	aL = m.G1
	Fn942(m, aL+41691, 743, aL+1742)
	a = m.M
	k = 0
	goto d
z:
	if g == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 41709
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 20997
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, n+99579, b)
	a = m.M
	goto a
s:
	if l2 != 0 {
		goto t
	}
	bz = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(bz)))
	if d < 1073741824 {
		goto O
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
P:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
Q:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
R:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
S:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
T:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
v:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	J = e
	K = e
	L = e
	N = e
	O = e
	P = e
	Q = e
	goto u
U:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = d + 6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	if 1073741817 < d {
		goto v
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = d + 7
	goto v
V:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = d + 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	if d != 1073741819 {
		goto U
	}
	goto T
W:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = d + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	if d < 1073741820 {
		goto V
	}
	goto S
X:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = d + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	if d != 1073741821 {
		goto W
	}
	goto R
Y:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	if d < 1073741822 {
		goto X
	}
	goto Q
O:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	if d != 1073741823 {
		goto Y
	}
	goto P
N:
	aP = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[38])))
	R = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[39])))
	b6 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b5, R, b6)
	a = m.M
	if j == 0 {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		h = j
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
	h = j
w:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	aT = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	aU = b + 32 | 4
	cb = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[41])))
	cc = m.G8
	S = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if cb != S {
		goto ab
	}
	aV = 24
ac:
	cf = m.G8
	aW = *(*int32)(unsafe.Add(a, uint32(cf+aV)))
	if aW == 0 {
		goto x
	}
	cg = m.G8
	ch = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, cg, aU, -2147483645, 0)
	a = m.M
	T = ch
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if T == 0 {
		goto c
	}
	u = T
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		f = u
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		f = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = u
	goto f
c:
	a1 = m.G1
	Fn942(m, a1+41691, 757, a1+1742)
	a = m.M
	u = 0
	goto ae
Z:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto af
	}
	b7 = m.G18
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aR, b8)
	a = m.M
	if b9 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aS = Fn945(m, R)
	a = m.M
	if aS == 0 {
		goto c
	}
	h = aS
	goto w
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
x:
	ci = m.G8
	cj = m.Env.PyObject_VectorcallDict(m, ci, aU, int32(-2147483645), int32(0))
	a = m.M
	T = cj
	goto ad
ab:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if cd&8 == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)+28))
	aV = ce
	goto ac
}
func Fn4307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	kf = m.G23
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
	bv = Fn4081(m, bu, ew, ex, ey)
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
	Fn4038(m, eb)
	a = m.M
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4038(m, n7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4038(m, n8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	n9 = m.G38
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = Fn4055(m, cb, oa)
	a = m.M
	if ob != 0 {
		goto bF
	}
	bh = 1215
e:
	ok = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4058(m, cb, ok, ol, az)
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
	Fn4056(m, jF+46362, t, jF+2134)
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
	j7 = m.G18
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, el, j8)
	a = m.M
	if j9 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	em = Fn4080(m, c0)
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
	kn = m.G18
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
	c3 = Fn4080(m, c2)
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
		ks = Fn4308(m, T, l1)
		a = m.M
		e = ks
		goto ae
	}
bO:
	kt = Fn4309(m, T, l1)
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
	c = Fn4259(m, e, c6, c6)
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
	H = Fn4259(m, e, 1, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	af = 1223
	if H == c7 {
		goto E
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kG = m.G31
	if e7 == kG {
		goto bQ
	}
	kH = m.G32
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
	kL = m.G31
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
	nO = m.G32
	if iH == nO {
		goto bX
	}
	nP = m.G31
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
	ah = Fn4060(m, kR)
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
	kX = m.G23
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
	A = Fn4081(m, aB, ci, ch, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	Fn4038(m, bC)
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
	ai = Fn4060(m, k0)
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
	kN = m.G27
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = Fn4100(m, fj, kO)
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
	j = Fn4250(m, c, lj, lk)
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
	aj = Fn4060(m, k9)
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
	lf = m.G23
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
	lg = Fn4081(m, aC, cl, cj, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4038(m, lh)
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
	Fn4038(m, ic)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	Fn4038(m, at)
	a = m.M
	Fn4038(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	Fn4038(m, ib)
	a = m.M
	Fn4038(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	Fn4205(m, bX, b+84, b+80, b+76)
	a = m.M
	Fn4057(m, bX, b+88, b+92, b+96)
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
	Fn4038(m, l7)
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
	Fn4058(m, bX, nI, nJ, nK)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4038(m, nL)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	nM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4038(m, nM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	nN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn4038(m, nN)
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
	ak = Fn4060(m, lo)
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
	lw = m.G23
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
	D = Fn4081(m, aD, cn, co, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	Fn4038(m, bG)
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
	al = Fn4060(m, lz)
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
	lH = m.G23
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
	am = Fn4081(m, aE, cq, cp, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	Fn4038(m, bI)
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
	an = Fn4060(m, lP)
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
	lX = m.G23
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
	lY = Fn4081(m, aF, cu, cv, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4038(m, lZ)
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
	ao = Fn4060(m, mf)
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
	mo = m.G67
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	a2 = Fn4081(m, mp, b+48|4, -2147483645, cx)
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
	Fn4110(m, a2, cy, cy, cy)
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
	ap = Fn4060(m, mB)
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
	mJ = m.G23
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
	aI = Fn4081(m, aH, cB, cA, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	Fn4038(m, bL)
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
	Fn4038(m, l7)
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
	aq = Fn4060(m, mS)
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
	Fn4038(m, Y)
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
	ar = Fn4060(m, m4)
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
	na = m.G23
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
	bP = Fn4081(m, aJ, cE, cD, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	Fn4038(m, bO)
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
	nd = m.G23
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
	E = Fn4081(m, aK, cF, cG, bQ)
	a = m.M
	Fn4038(m, bS)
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
	Fn4038(m, l7)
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
	as = Fn4060(m, nj)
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
	np = m.G23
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
	bW = Fn4081(m, aL, cH, cI, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	Fn4038(m, bV)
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
	Fn4058(m, bX, nC, nD, nE)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn4101(m, bX, nF, nG, nH)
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
	au = Fn4060(m, nv)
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
	nB = m.G23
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
	b0 = Fn4081(m, aM, cJ, cK, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	Fn4038(m, bZ)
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
	n0 = Fn4270(m)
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
	i3 = 20997
du:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i2 + i3
	n1 = m.G26
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, i2+42843, b+32)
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
	nS = m.G26
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_Format(m, nT, nR+99663, b)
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
	iQ = 20997
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iP + iQ
	nV = m.G26
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_Format(m, nW, iP+42843, b+16)
	a = m.M
	bd = 0
	be = af
	bf = d2
	goto d
dy:
	iQ = 100125
	goto dz
ds:
	i4 = 0
	n4 = m.T0[d9].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	n5 = Fn4269(m, n4, 2)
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
	i3 = 100125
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
	Fn4056(m, ec+46362, 1215, ec+2134)
	a = m.M
	Fn4057(m, cb, b+100, b+108, b+104)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[69])))
	oc = m.G5
	if ed == oc {
		goto dB
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	od = *(*int32)(unsafe.Add(a, uint32(ji)+84))
	oe = m.G14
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
	oh = m.G26
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	b6 = Fn4081(m, oi, b+52, -2147483647, jj)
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
	Fn4110(m, b6, jm, jm, oj)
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
func Fn4623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	dg = Fn4616(m, l0, ar)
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
	dS = Fn4624(m, l1, av)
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
	jw = m.G26
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	jy = Fn4480(m, jx, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jy
	Fn4460(m, a7)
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
	Fn4573(m, dV, a9)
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
	Fn4474(m, iI+29677, y, iI+858)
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
	ds = Fn4616(m, l0, at)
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
	i7 = m.G18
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
	i1 = m.G18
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
	b1 = Fn4498(m, b0)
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
	b4 = Fn4498(m, b2)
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
	jm = m.G26
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = Fn4480(m, jn, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jo
	Fn4460(m, ca)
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
	jh = m.G18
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
	jc = m.G18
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
	b6 = Fn4498(m, b5)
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
	b9 = Fn4498(m, b8)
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
	Fn4573(m, dB, dD)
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
	jA = m.G12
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
	jG = m.G26
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	jI = Fn4480(m, jH, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jI
	Fn4460(m, aw)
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
	Fn4573(m, d2, bb)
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
	jr = m.G18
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
	ce = Fn4498(m, cd)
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
	jP = m.G23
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
	jQ = Fn4480(m, ay, ee, ef)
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
	jC = m.G34
	if dZ == jC {
		mq = *(*float64)(unsafe.Add(a, uint32(l2)+8))
		ci = base.F64_ne(mq, float64(0))
		goto ar
	}
	d0 = 0
	jD = m.Env.PyObject_RichCompare(m, l2, dY, int32(3))
	a = m.M
	d1 = Fn4563(m, jD)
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
	jL = m.G18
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
	cl = Fn4498(m, ck)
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
	Fn4475(m, am, b+152, b+156, b+160)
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
	j5 = m.G15
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, j4+58385, b)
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
	ka = m.G32
	if eP == ka {
		goto b0
	}
	kb = m.G31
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
	kx = m.G23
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
	c = Fn4480(m, ky, bj, bk)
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
	kl = Fn4577(m)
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
	fa = 20997
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e9 + fa
	km = m.G26
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = m.Env.PyErr_Format(m, kn, e9+42843, b+96)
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
	ke = m.G26
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	kg = m.Env.PyErr_Format(m, kf, kd+99663, b+64)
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
	eX = 20997
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW + eX
	kh = m.G26
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = m.Env.PyErr_Format(m, ki, eW+42843, b+80)
	a = m.M
	Y = C
	Z = 0
	aa = cq
	goto f
ch:
	eX = 100125
	goto ci
cb:
	fb = 0
	kp = m.T0[cu].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	kq = Fn4576(m, kp, 2)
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
	fa = 100125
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
	Fn4474(m, ho+29677, aO, ho+858)
	a = m.M
	Fn4475(m, cF, b+168, b+172, b+164)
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
	kt = m.G18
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
	cy = Fn4498(m, cx)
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
	Fn4460(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	kN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4460(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
	Fn4460(m, cM)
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
	Fn4460(m, c)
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
	Fn4476(m, ag, mc, md, me)
	a = m.M
	hc = 0
	n = hc
	o = hc
	p = 638
	goto d
aO:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn4460(m, kO)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	Fn4460(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	Fn4460(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = N
	Fn4460(m, N)
	a = m.M
	fQ = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if fQ == N {
		fR = N
		goto cK
	}
	kP = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	fR = kP
cK:
	kQ = m.G60
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.G70
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	kU = Fn4569(m, fR, kT, kR)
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
	Fn4476(m, ag, kV, kW, kX)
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
	Fn4460(m, d)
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
	k3 = m.G32
	if fZ == k3 {
		goto cM
	}
	k4 = m.G31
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
	Fn4460(m, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bt
	ll = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn4460(m, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bt
	lm = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4460(m, lm)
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
	Fn4460(m, lq)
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
	le = Fn4577(m)
	a = m.M
	if le != 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gf
	gi = m.G1
	if ah != 0 {
		goto cV
	}
	gj = 20997
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gi + gj
	lf = m.G26
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = m.Env.PyErr_Format(m, lg, gi+42843, b+48)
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
	k7 = m.G26
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	k9 = m.Env.PyErr_Format(m, k8, k6+99663, b+16)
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
	f7 = 20997
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f6 + f7
	la = m.G26
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, f6+42843, b+32)
	a = m.M
	n = cQ
	o = f
	p = W
	goto d
c0:
	f7 = 100125
	goto c1
cT:
	gk = 0
	li = m.T0[cU].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	lj = Fn4576(m, li, 2)
	a = m.M
	if gk <= lj {
		goto c2
	}
	n = l
	o = gk
	p = W
	goto d
cV:
	gj = 100125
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
	O = Fn4477(m, ls)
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
	gx = Fn4625(m, lz, ly)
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
	Fn4472(m, cZ, b+148, b+144, b+140)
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
	Fn4460(m, e)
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
	Fn4460(m, aK)
	a = m.M
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g0
	Fn4460(m, aL)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn4460(m, lU)
	a = m.M
	Fn4460(m, g0)
	a = m.M
	g1 = m.G1
	Fn4474(m, g1+29677, aM, g1+858)
	a = m.M
	Fn4475(m, cZ, b+172, b+164, b+168)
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
	Fn4460(m, e)
	a = m.M
	if bz != 0 {
		goto c8
	}
	c4 = 665
a1:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4476(m, cZ, l6, l7, l8)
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
	Fn4460(m, l9)
	a = m.M
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c5
	ma = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4460(m, ma)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c5
	mb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4460(m, mb)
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
	Fn4460(m, c)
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
	gG = Fn4624(m, gE, ai)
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
	Fn4460(m, lK)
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
	Fn4460(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ak
	gO = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gO == ak {
		bx = ak
		by = c0
		goto l
	}
	gP = Fn4624(m, aj, gO)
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
	lR = m.G71
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = Fn4480(m, lS, b+116, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = lT
	Fn4460(m, aJ)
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
	Fn4573(m, gW, gX)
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
	Fn4460(m, c)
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
	Fn4551(m, lZ, l3, l4, l5)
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
func Fn9293(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9184(m, jF+16548, s, jF+1877)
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
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[94])))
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
	dD = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[95])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[96])))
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
	j0 = m.G34
	if dG != j0 {
		goto bM
	}
	j1 = Fn9294(m, I, aR)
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
	dS = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[95])))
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
	cE = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[97])))
	ke = m.G5
	if cE == ke {
		goto bR
	}
	dT = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(dT)+84))
	kg = m.G14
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
	kj = m.G26
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	by = Fn9180(m, kk, b+36, -2147483647)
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
	Fn9215(m, by, a6, a6, a6)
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
	j6 = Fn9267(m, j5)
	a = m.M
	cD = j6
	goto bN
bM:
	j2 = m.G12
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
	d1 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[98])))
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
	d4 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[98])))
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
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[99])))
	d7 = Fn9277(m, aT, ku)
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
	ea = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[100])))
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
	ee = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[101])))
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
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[102])))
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
	eb = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[103])))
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
	ev = Fn9280(m, aU, aV)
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
	ep = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[95])))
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
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kN
	b5 = 260
	kO = m.G26
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	bz = Fn9180(m, kP, b+36, -2147483647)
	a = m.M
	if bz == cJ {
		aI = J
		aJ = b5
		aK = cJ
		goto g
	}
	a9 = 0
	Fn9215(m, bz, a9, a9, a9)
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
	cO = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[96])))
	eN = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < eN {
		X = cO
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = eN + 1
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[96])))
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
	eQ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[100])))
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
	eX = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[95])))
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
	eT = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[103])))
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
	e = Fn9295(m, aG, bc, e0)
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
	e7 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[105])))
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
	al = Fn9271(m, l1, -1, 1)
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
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[106])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[107])))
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
	lx = Fn9296(m, l1)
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
	ln = m.G34
	if cQ == ln {
		goto s
	}
	lo = m.G12
	if cQ != lo {
		goto cM
	}
	if ae != bB {
		goto s
	}
	bC = 1
	goto t
cM:
	lp = m.G14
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
	gv = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[105])))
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
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[106])))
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
	bI = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[107])))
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
	c2 = Fn9295(m, A, c1, 1)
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
	mO = Fn9296(m, c)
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
	be = Fn9271(m, l1, -1, 1)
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
	lz = m.G12
	if ly == lz {
		C = cb
		goto aQ
	}
	fy = 0
	lA = Fn9297(m, b+60)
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
	lD = m.G31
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
	bf = Fn9298(m, r, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bf
	fB = 291
	if bf == cS {
		bs = fB
		bt = cS
		goto j
	}
	bD = 0
	fC = Fn9299(m, bf, e)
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
	lI = Fn9279(m, l1)
	a = m.M
	ag = lI
	goto aS
c2:
	lH = Fn9278(m, l1)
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
	lU = m.G35
	fZ = m.T0[fY].(func(*base.Module, int32, int32) int32)(m, r, C)
	a = m.M
	if lU != fZ {
		Y = fZ
		goto f
	}
	lV = m.G35
	f0 = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < f0 {
		goto x
	}
	lW = m.G35
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = f1
	if f1 != 0 {
		goto x
	}
	lX = m.G35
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
	l7 = m.Env.PyErr_Format(m, l6, l4+99970, b+16)
	a = m.M
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f2
	bs = 293
	bt = f2
	goto j
aW:
	lR = m.G12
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
	bg = Fn9271(m, l1, -1, 1)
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
	f9 = Fn9280(m, bh, e)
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
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[108])))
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
	mc = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[109])))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[110])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[111])))
	cT = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	mj = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[112])))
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
	mg = m.G16
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	mi = m.Env.PyErr_Format(m, mh, mf+64351, b)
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
	mp = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	bG = Fn9180(m, mp, cM, -2147483647)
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
	gX = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[98])))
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
	mE = m.G34
	if cW == mE {
		goto v
	}
	mF = m.G12
	if cW != mF {
		goto dn
	}
	if ai != bI {
		goto v
	}
	bJ = 1
	goto w
dn:
	mG = m.G14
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
	cZ = Fn9274(m, c, -1)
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
	g3 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[98])))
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
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[106])))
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
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[107])))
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
	m0 = m.G12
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
	m6 = Fn9267(m, m5)
	a = m.M
	dc = m6
	goto bg
dw:
	m3 = m.G34
	if g5 != m3 {
		goto bb
	}
	m4 = Fn9300(m, K, L)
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
	ho = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[105])))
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
	hI = Fn9299(m, t, e)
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
	an = Fn9271(m, l1, bO, bO)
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
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[106])))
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
	iK = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[101])))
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
	ix = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[101])))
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
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[102])))
	bl = m.Env.PyObject_VectorcallMethod(m, nW, b+32, int32(-2147483647), dl)
	a = m.M
	Fn9167(m, ay)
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
	bm = Fn9302(m, d, bl)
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
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[114])))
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
	ib = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[101])))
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
	nB = Fn9274(m, g, hW)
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
	ih = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[95])))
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
	ij = Fn9301(m, aZ, a0)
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
	ip = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[101])))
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
	bk = Fn9302(m, F, a1)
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
	nQ = Fn9282(m, g, bk)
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
	nX = Fn9288(m, g, bm)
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
	bo = Fn9298(m, j, bn)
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
	iR = Fn9299(m, bo, e)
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
	iU = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[101])))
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
	n6 = Fn9288(m, c, a3)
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
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[107])))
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
	n9 = Fn9288(m, g, bq)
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
	i4 = Fn9274(m, c, -1)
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
	dp = Fn9295(m, j, br, 1)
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
	ob = Fn9296(m, c)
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
func Fn11246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, ir, b, ca, bp, bq, cb, br, cc, bs, cd, is, it, ce, iu, aO int32
	var cf, aP, iv, bt, iw, aQ, cg, bu, bv, ch, bw, ci, ix, aR, cj, aA int32
	var iy, ck, cl, iz, iA, iB, y, h, d, bx, cm, iC, by, iD, aB, cn int32
	var co, iE, iF, iG, bz, bA, cp, aC, cq, cr, cs, ct, aS, bB, iH, iI int32
	var D, cu, cv, cw, cx, iJ, iK, iL, iM, cy, cz, cA, cB, cC, cD, bC int32
	var iN, iO, iP, iQ, ah, aT, cE, cF, iR, iS, aU, cG, iT, iU, E, cH int32
	var cI, cJ, iV, iW, iX, iY, cK, cL, cM, cN, bD, iZ, i0, bE, cO, cP int32
	var q, cQ, cR, i1, bF, i2, aD, cS, cT, i3, i4, i5, cU, bG, bH, i6 int32
	var i7, i8, i9, ai, aV, cV, cW, cX, J, ja, jb, aW, aX, cY, cZ, c0 int32
	var c1, c2, aj, aE, c3, i, c4, c5, c6, c7, c8, c9, da, db, dc, jc int32
	var dd, jd, je, de, df, dg, dh, jf, di, jg, jh, dj, ji, jj, jk, ak int32
	var bI, dk, dl, dm, jl, jm, jn, jo, jp, jq, dn, do, jr, al, u, js int32
	var jt, dp, dq, dr, ds, ju, jv, jw, jx, aY, dt, du, dv, jy, jz, T int32
	var bJ, dw, dx, dy, jA, dz, jB, dA, jC, jD, dB, dC, dD, dE, dF, dG int32
	var dH, jE, dI, jF, jG, dJ, jH, dK, jI, dL, jJ, jK, s, jL, jM, jN int32
	var am, bK, dM, dN, dO, jO, jP, jQ, jR, jS, jT, dP, dQ, jU, an, ao int32
	var dR, dS, dT, jV, dU, jW, dV, jX, jY, dW, dX, dY, c, j, jZ, dZ int32
	var j0, d0, j1, j2, z, d1, j3, j4, j5, j6, d2, d3, d4, d5, d6, j7 int32
	var j8, j9, ka, ap, bL, d7, d8, kb, d9, kc, ea, kd, ke, A, eb, kf int32
	var kg, kh, ki, ec, ed, ee, ef, eg, kj, kk, kl, km, aq, bM, eh, ei int32
	var kn, ej, ko, ek, kp, kq, U, B, kr, el, em, V, ks, en, eo, ep int32
	var o, eq, kt, er, es, W, bN, et, eu, bO, ku, K, bP, kv, aZ, bQ int32
	var ev, ew, ex, ey, aF, ez, eA, eB, eC, kw, a0, eD, eE, eF, eG, a1 int32
	var eH, eI, bR, eJ, eK, a2, kx, bS, X, ky, eL, bT, eM, bU, eN, kz int32
	var a3, F, G, kA, eO, kB, eP, kC, kD, v, eQ, kE, kF, kG, kH, eR int32
	var eS, eT, eU, eV, eW, kI, eX, kJ, eY, kK, kL, p, bV, eZ, e0, kM int32
	var e1, kN, e2, kO, kP, Y, kQ, kR, aG, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, fb, fc, kS, fd, kT, fe, kU, kV, w, ff, aH, fg, fh, bW, kW int32
	var kX, L, fi, bX, fj, fk, fl, fm, kY, fn, kZ, fo, k0, k1, fp, fq int32
	var fr, fs, k2, ft, k3, fu, k4, k5, H, fv, fw, k6, bY, k7, aI, fx int32
	var fy, k8, k9, la, bZ, fz, b0, fA, lb, lc, fB, fC, ld, le, fD, fE int32
	var aJ, fF, fG, fH, fI, fJ, fK, fL, lf, fM, lg, fN, lh, li, Z, fO int32
	var fP, lj, b1, lk, aK, fQ, fR, ll, lm, ln, b2, b3, ar, fS, aa, fT int32
	var fU, fV, fW, fX, lo, fY, lp, fZ, lq, lr, f0, f1, f2, f3, f4, ls int32
	var lt, f5, a4, f6, f7, f8, f9, lu, ga, lv, gb, lw, lx, ly, lz, gc int32
	var aL, lA, gd, lB, ge, lC, lD, r, b4, lE, lF, gf, a5, gg, lG, lH int32
	var lI, lJ, a6, gh, gi, gj, gk, lK, gl, lL, gm, lM, lN, N, b5, lO int32
	var gn, lP, gp, lQ, lR, O, lS, gq, gr, gs, gt, gu, lT, gv, lU, gw int32
	var lV, lW, t, gx, gy, gz, lX, lY, lZ, gA, as, gB, gC, l4, l5, aM int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, l6, gN, l7, gO, l8, l9 int32
	var x, b6, gP, gQ, ma, mb, P, gR, b7, gS, gT, gU, gV, mc, gW, md int32
	var gX, me, mf, gY, gZ, g0, g1, g2, mg, g3, mh, g4, mi, mj, mk, g5 int32
	var ml, mm, mn, mo, ab, g6, g7, g8, g9, a7, ha, k, l, n, hb, a8 int32
	var hc, hd, ac, I, ad, he, hf, hg, hh, a9, ba, hi, hj, bb, hk, at int32
	var au, av, aw, mp, hl, mq, mr, ms, hm, mt, mu, mv, mw, C, hn, ho int32
	var hp, hq, mx, my, mz, mA, mB, b8, hr, hs, mC, b9, ht, bc, hu, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, bd, hJ, hK int32
	var hL, hM, hN, hO, hP, hQ, hR, hS, hT, e, f, g, be, hU, hV, ae int32
	var af, ag, Q, R, S, bf, hW, hX, hY, hZ, h0, bg, h1, h2, h3, ax int32
	var ay, az, h4, h5, h6, h7, bh, h8, h9, bi, ia, ib, bj, ic, id, ie int32
	var bk, mD, mE, mF, bl, ig, ih, bm, ii, ij, bn, ik, il, im, aN int32
	var mG, mH, mI, mJ, in, io, mK, mL, ip, iq int64
	_, _, _ = iy, iB, mF
	bo = 0
	ir = m.G0
	b = ir - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ca = m.G1
	mG = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = mG
	mH = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = mH
	if l3 == bo {
		goto O
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bp < 0 {
		goto o
	}
	if bp == 0 {
		goto O
	}
	switch l2 {
	case 0:
		goto P
	case 1:
		goto Q
	case 2:
		goto R
	case 3:
		goto bi
	default:
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aA + 29583
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA + 20997
	iy = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto bk
	}
	ck = aA + 4790
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ck
	if l2 < 2 {
		goto bm
	}
	cl = 3
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cl
	iz = m.G15
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = m.Env.PyErr_Format(m, iA, aA+99579, b)
	a = m.M
h:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bm == 0 {
		goto p
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ii {
		goto p
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = ij
	if ij != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bn == 0 {
		goto q
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ik {
		goto q
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = il
	if il != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
q:
	im = m.G1
	Fn10885(m, im+29567, 2066, im+2805)
	a = m.M
	aN = 0
i:
	m.G0 = b + 112
	return aN
o:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bl == 0 {
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ig {
		goto h
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ih
	if ih != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ie
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bk = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk + 29583
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bk + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bk + 20997
	mD = m.G15
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_Format(m, mE, bk+99579, b+32)
	a = m.M
	goto o
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bx
	cm = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[117])))
	by = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[118])))
	iD = *(*int32)(unsafe.Add(a, uint32(by)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, iC, by, iD)
	a = m.M
	if aB == bx {
		goto bo
	}
	cn = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cn {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cn + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	aC = aB
bq:
	cq = m.Env.PyObject_IsInstance(m, h, aC)
	a = m.M
	if cq != -1 {
		goto br
	}
	cr = 0
	e = cr
	f = cr
	g = 2068
a:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be == 0 {
		ae = e
		af = f
		ag = g
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hU {
		ae = e
		af = f
		ag = g
		goto d
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hV
	if hV != 0 {
		ae = e
		af = f
		ag = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	ae = e
	af = f
	ag = g
d:
	Q = ae
	R = af
	S = ag
c:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bf == 0 {
		goto r
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hW {
		goto r
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hX
	if hX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
r:
	hY = Q
	hZ = R
	h0 = S
bs:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bg == 0 {
		goto s
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < h1 {
		goto s
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = h2
	if h2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
s:
	h3 = m.G1
	Fn10885(m, h3+29567, h0, h3+2805)
	a = m.M
	ax = 0
	ay = hY
	az = hZ
T:
	if ay == 0 {
		goto t
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < h4 {
		goto t
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = h5
	if h5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
t:
	if az == 0 {
		goto u
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h6 {
		goto u
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = h7
	if h7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
u:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bh == 0 {
		goto v
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < h8 {
		goto v
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = h9
	if h9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bi == 0 {
		goto w
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ia {
		goto w
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ib
	if ib != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
w:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bj == 0 {
		aN = ax
		goto i
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ic {
		aN = ax
		goto i
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = id
	if id != 0 {
		aN = ax
		goto i
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	aN = ax
	goto i
O:
	switch l2 + -2 {
	case 0:
		bu = bo
		goto U
	case 1:
		goto bt
	default:
		goto bj
	}
P:
	is = m.G1
	it = Fn11038(m, l3, l1+l2<<2, b+64, b+88, l2, bp, is+29583)
	a = m.M
	if it < 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ce != 0 {
		aP = ce
		goto bu
	}
	iu = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[119])))
	cf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cf {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cf + 1
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aO
	aP = aO
bu:
	if 1 < uint32(l2) {
		y = aP
		goto f
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if iv == 0 {
		ie = l2
		goto S
	}
	bt = l2 + 1
	if bt == 2 {
		y = aP
		goto f
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b+88+bt<<2)))
	if iw == 0 {
		ie = bt
		goto S
	}
	y = aP
	goto f
Q:
	bs = *(*int32)(unsafe.Add(a, uint32(l1)))
	cd = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < cd {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = cd + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bs
	goto P
R:
	br = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < cc {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = cc + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	goto Q
bi:
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < cb {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = cb + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	goto R
U:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ch {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = ch + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ci {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ci + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	if bu != 0 {
		y = bu
		goto f
	}
	ix = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[119])))
	cj = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cj {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cj + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aR
	y = aR
	goto f
bt:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < cg {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cg + 1
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aQ
	bu = aQ
	goto U
bk:
	ck = aA + 5543
	goto bl
bm:
	cl = 2
	goto bn
bo:
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co == 0 {
		goto V
	}
	iE = m.G18
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = m.Env.PyErr_GivenExceptionMatches(m, co, iF)
	a = m.M
	if iG != 0 {
		goto bD
	}
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	Q = bz
	R = bz
	S = 2068
	goto c
V:
	bA = Fn10904(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	if bA != 0 {
		aC = bA
		goto bq
	}
	cp = 0
	Q = cp
	R = cp
	S = 2068
	goto c
bD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
br:
	cs = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
W:
	if cq == 0 {
		goto bE
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if aS < 1073741824 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
X:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	iH = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	D = m.Env.PyObject_VectorcallMethod(m, iI, b+64, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	cu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cu {
		goto Y
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cv
	if cv != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	cx = 2070
	if D == cw {
		e = h
		f = bB
		g = cx
		goto a
	}
	iJ = m.G9
	if D == iJ {
		goto Z
	}
	iK = m.G10
	if D == iK {
		goto Z
	}
	iL = m.G5
	if D != iL {
		goto bG
	}
Z:
	iM = m.G9
	cA = base.B2i32(D == iM)
bH:
	cB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cB {
		goto aa
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cC
	if cC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aa:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cD
	if cA != 0 {
		c = h
		j = cD
		goto ab
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iO
	iP = m.G26
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	ah = Fn10894(m, iQ, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	if ah != 0 {
		goto bI
	}
	hY = h
	hZ = bC
	h0 = 2071
	goto bs
ac:
	e = 0
	f = h
	g = 2074
	goto a
ad:
	e = i
	f = q
	g = 2079
	goto a
ae:
	e = i
	f = q
	g = 2081
	goto a
ab:
	jZ = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[122])))
	j0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(j0)+72))
	if d0 == 0 {
		goto bJ
	}
	j1 = m.T0[d0].(func(*base.Module, int32, int32) int32)(m, d, dZ)
	a = m.M
	z = j1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	d1 = 2085
	if z == 0 {
		e = c
		f = j
		g = d1
		goto a
	}
	j3 = m.G9
	if z == j3 {
		goto af
	}
	j4 = m.G10
	if z == j4 {
		goto af
	}
	j5 = m.G5
	if z != j5 {
		goto bL
	}
af:
	j6 = m.G9
	d3 = base.B2i32(z == j6)
bM:
	d4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d4 {
		goto ag
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	if d3 != 0 {
		goto bN
	}
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d6
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j8
	j9 = m.G26
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	ap = Fn10894(m, ka, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	if ap != 0 {
		goto bO
	}
	ae = c
	af = j
	ag = 2086
	goto d
bE:
	iR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(iR)+87)))
	if iS&16 == 0 {
		goto bP
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if aU < 1073741824 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
ah:
	cG = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	E = m.Env.PyObject_VectorcallMethod(m, iU, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	cH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cH {
		goto ai
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cI
	if cI != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ai:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cJ
	if E == cJ {
		goto ac
	}
	iV = m.G9
	if E == iV {
		goto aj
	}
	iW = m.G10
	if E == iW {
		goto aj
	}
	iX = m.G5
	if E != iX {
		goto bR
	}
aj:
	iY = m.G9
	cL = base.B2i32(E == iY)
bS:
	cM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cM {
		goto ak
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cN
	if cN != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ak:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bD
	if cL == bD {
		goto bT
	}
	q = h
bU:
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cQ
	cR = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[117])))
	bF = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[118])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, i1, bF, i2)
	a = m.M
	if aD == cQ {
		goto bV
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < cS {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = cS + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	J = aD
bX:
	ja = *(*int32)(unsafe.Add(a, uint32(J)+4))
	jb = m.G23
	if ja == jb {
		goto bY
	}
	c2 = b + 68
	aj = 0
	aE = J
	c3 = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	i = Fn10894(m, aE, c2, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = i
	if aj == 0 {
		goto x
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c4 {
		goto x
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c5
	if c5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
x:
	c6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c7 {
		goto al
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c8
	if c8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if i != 0 {
		goto b0
	}
	e = c6
	f = q
	g = 2076
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(h))) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if aS == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aS + 2
	goto X
bG:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if cz < cy {
		e = h
		f = cy
		g = cx
		goto a
	}
	cA = cz
	goto bH
bI:
	aT = 0
	Fn10935(m, ah, aT, aT, aT)
	a = m.M
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cE {
		goto am
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cF
	if cF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ae = h
	af = aT
	ag = 2071
	goto d
bP:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bH
	i6 = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i7
	i8 = m.G15
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	ai = Fn10894(m, i9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	if ai != 0 {
		goto b1
	}
	Q = bH
	R = 0
	S = 2083
	goto c
bQ:
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = h
	if aU == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aU + 2
	goto ah
bR:
	cK = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if cK < 0 {
		goto ac
	}
	cL = cK
	goto bS
bT:
	iZ = m.G1
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[124])))
	bE = m.Env.PyNumber_InPlaceAdd(m, h, i0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bE
	if bE == 0 {
		Q = bD
		R = h
		S = 2075
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cO {
		goto an
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cP
	if cP != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	q = bE
	goto bU
bV:
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT == 0 {
		goto ao
	}
	i3 = m.G18
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = m.Env.PyErr_GivenExceptionMatches(m, cT, i4)
	a = m.M
	if i5 != 0 {
		goto b2
	}
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cU
	e = cU
	f = q
	g = 2076
	goto a
ao:
	bG = Fn10904(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
	if bG != 0 {
		J = bG
		goto bX
	}
	e = 0
	f = q
	g = 2076
	goto a
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ao
b1:
	aV = 0
	Fn10935(m, ai, aV, aV, aV)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cV {
		goto ap
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cW
	if cW != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ap:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cX
	e = cX
	f = aV
	g = 2083
	goto a
bY:
	aW = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cY {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cY + 1
b3:
	cZ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cZ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cZ + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto aq
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aq:
	c2 = b + 64
	aj = aW
	aE = aX
	c3 = 2
	goto bZ
b0:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c9
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[127])))
	dc = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[128])))
	jc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(jc)+76))
	if dd == c9 {
		goto b5
	}
	jd = m.T0[dd].(func(*base.Module, int32, int32, int32) int32)(m, i, dc, db)
	a = m.M
	de = jd
b6:
	if 0 <= de {
		goto b7
	}
	e = i
	f = q
	g = 2077
	goto a
b5:
	je = m.Env.PyObject_SetAttr(m, i, dc, db)
	a = m.M
	de = je
	goto b6
b7:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[127])))
	dh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[129])))
	jf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	di = *(*int32)(unsafe.Add(a, uint32(jf)+76))
	if di == 0 {
		goto b8
	}
	jg = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, i, dh, dg)
	a = m.M
	dj = jg
b9:
	if 0 <= dj {
		goto ca
	}
	e = i
	f = q
	g = 2078
	goto a
b8:
	jh = m.Env.PyObject_SetAttr(m, i, dh, dg)
	a = m.M
	dj = jh
	goto b9
ca:
	ji = *(*int32)(unsafe.Add(a, uint32(y)+4))
	jj = m.G12
	jk = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[130])))
	if ji != jj {
		goto cb
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bI&1 == 0 {
		goto cc
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < dk {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = dk + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	u = ak
ce:
	js = *(*int32)(unsafe.Add(a, uint32(u)+4))
	jt = m.G12
	if js != jt {
		goto cf
	}
	dp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dp&1 == 0 {
		goto cg
	}
	dq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dq {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dq + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	dt = u
ci:
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < du {
		goto ar
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dv
	if dv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	jy = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[131])))
	T = Fn11126(m, dt, jz, 16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	if T != 0 {
		goto cj
	}
	Q = i
	R = q
	S = 2079
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	if al != 0 {
		u = al
		goto ce
	}
	Q = i
	R = q
	S = 2079
	goto c
ck:
	dn = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if dl != 0 {
		goto cl
	}
	do = dn
cm:
	jr = m.Env.PyLong_FromLong(m, do|16384)
	a = m.M
	al = jr
	goto j
cb:
	jq = m.Env.PyNumber_Or(m, ak, y)
	a = m.M
	al = jq
	goto j
cc:
	dl = bI & 2
	dm = int32(uint32(bI) >> 3)
	if dm == 1 {
		goto ck
	}
	if dm != 2 {
		goto cn
	}
	mI = int64(*(*uint32)(unsafe.Add(a, uint32(y)+16)))
	mJ = int64(*(*uint32)(unsafe.Add(a, uint32(y)+12)))
	in = mI<<30 | mJ
	if dl != 0 {
		goto co
	}
	io = in
cp:
	jl = m.Env.PyLong_FromLongLong(m, io|16384)
	a = m.M
	al = jl
	goto j
cn:
	jm = m.G12
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+48))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+60))
	jp = m.T0[jo].(func(*base.Module, int32, int32) int32)(m, ak, y)
	a = m.M
	al = jp
	goto j
co:
	io = 0 - in
	goto cp
cl:
	do = 0 - dn
	goto cm
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aY
	if aY == 0 {
		goto ad
	}
	dt = aY
	goto ci
cf:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[132])))
	jx = m.Env.PyNumber_And(m, u, jw)
	a = m.M
	aY = jx
	goto as
cg:
	dr = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if dp&2 == 0 {
		ds = dr
		goto cq
	}
	ds = 1073741824 - dr
cq:
	ju = m.Env.PyLong_FromLong(m, ds&65535)
	a = m.M
	aY = ju
	goto as
cj:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < dw {
		goto at
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = dx
	if dx != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
at:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dy
	jA = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[133])))
	jB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(jB)+76))
	if dA == dy {
		goto cr
	}
	jC = m.T0[dA].(func(*base.Module, int32, int32, int32) int32)(m, i, dz, T)
	a = m.M
	dB = jC
cs:
	if dB < 0 {
		goto ad
	}
	dC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dC {
		goto au
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dD
	if dD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dE
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[127])))
	dH = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[134])))
	jE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(jE)+76))
	if dI == dE {
		goto ct
	}
	jF = m.T0[dI].(func(*base.Module, int32, int32, int32) int32)(m, i, dH, dG)
	a = m.M
	dJ = jF
cu:
	if 0 <= dJ {
		goto cv
	}
	e = i
	f = q
	g = 2080
	goto a
cr:
	jD = m.Env.PyObject_SetAttr(m, i, dz, T)
	a = m.M
	dB = jD
	goto cs
ct:
	jG = m.Env.PyObject_SetAttr(m, i, dH, dG)
	a = m.M
	dJ = jG
	goto cu
cv:
	jH = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[133])))
	jI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(jI)+72))
	if dL == 0 {
		goto cw
	}
	jJ = m.T0[dL].(func(*base.Module, int32, int32) int32)(m, i, dK)
	a = m.M
	s = jJ
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	if s != 0 {
		goto cy
	}
	Q = i
	R = q
	S = 2081
	goto c
cw:
	jK = m.Env.PyObject_GetAttr(m, i, dK)
	a = m.M
	s = jK
	goto cx
cy:
	jL = *(*int32)(unsafe.Add(a, uint32(s)+4))
	jM = m.G12
	jN = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[131])))
	if jL != jM {
		goto cz
	}
	bK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if bK&1 == 0 {
		goto cA
	}
	dM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dM {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = dM + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	ao = am
cC:
	dR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < dR {
		goto av
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dS
	if dS != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
av:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dT
	jV = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[133])))
	jW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(jW)+76))
	if dV == dT {
		goto cD
	}
	jX = m.T0[dV].(func(*base.Module, int32, int32, int32) int32)(m, i, dU, ao)
	a = m.M
	dW = jX
cE:
	if dW < 0 {
		goto ae
	}
	dX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dX {
		goto aw
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dY
	if dY != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aw:
	c = i
	j = q
	goto ab
k:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	if an == 0 {
		goto ae
	}
	ao = an
	goto cC
cF:
	dP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if dN != 0 {
		goto cG
	}
	dQ = dP
cH:
	jU = m.Env.PyLong_FromLong(m, dQ|16)
	a = m.M
	an = jU
	goto k
cz:
	jT = m.Env.PyNumber_InPlaceOr(m, s, am)
	a = m.M
	an = jT
	goto k
cA:
	dN = bK & 2
	dO = int32(uint32(bK) >> 3)
	if dO == 1 {
		goto cF
	}
	if dO != 2 {
		goto cI
	}
	mK = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	mL = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	ip = mK<<30 | mL
	if dN != 0 {
		goto cJ
	}
	iq = ip
cK:
	jO = m.Env.PyLong_FromLongLong(m, iq|16)
	a = m.M
	an = jO
	goto k
cI:
	jP = m.G12
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+48))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+60))
	jS = m.T0[jR].(func(*base.Module, int32, int32) int32)(m, s, am)
	a = m.M
	an = jS
	goto k
cJ:
	iq = 0 - ip
	goto cK
cG:
	dQ = 0 - dP
	goto cH
cD:
	jY = m.Env.PyObject_SetAttr(m, i, dU, ao)
	a = m.M
	dW = jY
	goto cE
bJ:
	j2 = m.Env.PyObject_GetAttr(m, d, dZ)
	a = m.M
	z = j2
	goto bK
bL:
	d2 = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	if d2 < 0 {
		e = c
		f = j
		g = d1
		goto a
	}
	d3 = d2
	goto bM
bN:
	kb = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[135])))
	kc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(kc)+72))
	if ea == 0 {
		goto cL
	}
	kd = m.T0[ea].(func(*base.Module, int32, int32) int32)(m, d, d9)
	a = m.M
	A = kd
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	eb = 2089
	if A == 0 {
		e = c
		f = j
		g = eb
		goto a
	}
	kf = m.G9
	if A == kf {
		goto ax
	}
	kg = m.G10
	if A == kg {
		goto ax
	}
	kh = m.G5
	if A != kh {
		goto cN
	}
ax:
	ki = m.G9
	ed = base.B2i32(A == ki)
cO:
	ee = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ee {
		goto ay
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ef
	if ef != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ay:
	if ed == 0 {
		goto cP
	}
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eg
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kk
	kl = m.G26
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	aq = Fn10894(m, km, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aq
	if aq != 0 {
		goto cQ
	}
	ae = c
	af = j
	ag = 2090
	goto d
bO:
	bL = 0
	Fn10935(m, ap, bL, bL, bL)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < d7 {
		goto az
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = d8
	if d8 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e = c
	f = j
	g = 2086
	goto a
cL:
	ke = m.Env.PyObject_GetAttr(m, d, d9)
	a = m.M
	A = ke
	goto cM
cN:
	ec = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if ec < 0 {
		e = c
		f = j
		g = eb
		goto a
	}
	ed = ec
	goto cO
cP:
	kn = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[137])))
	ko = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(ko)+72))
	if ek == 0 {
		goto cR
	}
	kp = m.T0[ek].(func(*base.Module, int32, int32) int32)(m, d, ej)
	a = m.M
	U = kp
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	B = 2094
	if U == 0 {
		e = c
		f = j
		g = B
		goto a
	}
	kr = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(U)+4))
	em = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[138])))
	V = m.Env.X_PyType_Lookup(m, el, em)
	a = m.M
	if V == 0 {
		goto cT
	}
	ks = *(*int32)(unsafe.Add(a, uint32(V)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ks)+136))
	if en != 0 {
		goto cU
	}
	eo = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eo {
		o = V
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = eo + 1
	o = V
aA:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eq
	kt = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(U)+4))
	es = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[139])))
	W = m.Env.X_PyType_Lookup(m, er, es)
	a = m.M
	if W == eq {
		goto cV
	}
	bN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	et = *(*int32)(unsafe.Add(a, uint32(bN)+136))
	if et != 0 {
		goto cW
	}
	eu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < eu {
		K = W
		bP = bN
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = eu + 1
	K = W
	bP = bN
aB:
	kv = m.G23
	if bP == kv {
		goto cX
	}
	aF = K
	ez = 0
	eA = b + 68
	eB = -2147483648
cY:
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ez
	kw = Fn10894(m, aF, eA, eB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = kw
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a0 == eC {
		goto y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eD {
		goto y
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eE
	if eE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	eF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eF {
		goto aC
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eG
	if eG != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if a1 == 0 {
		goto z
	}
	eH = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eH {
		goto aD
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eI
	if eI != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	eJ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < eJ {
		goto aE
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = eK
	if eK != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aE:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	bS = kx
cZ:
	X = *(*int32)(unsafe.Add(a, uint32(bS)))
	if X == 0 {
		goto c0
	}
	ky = m.G5
	if X != ky {
		goto c1
	}
c0:
	eL = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if eL != 0 {
		bS = eL
		goto cZ
	}
	bT = 0
	a3 = bT
	F = bT
	G = bT
c2:
	kA = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[140])))
	kB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kB)+72))
	if eP == 0 {
		goto c3
	}
	kC = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, d, eO)
	a = m.M
	v = kC
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	eQ = 2095
	if v == 0 {
		a7 = eQ
		goto l
	}
	kE = m.G9
	if v == kE {
		goto aF
	}
	kF = m.G10
	if v == kF {
		goto aF
	}
	kG = m.G5
	if v != kG {
		goto c5
	}
aF:
	kH = m.G9
	eT = base.B2i32(v == kH)
c6:
	eU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eU {
		goto aG
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = eV
	if eV != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aG:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = eW
	if eT == eW {
		goto aH
	}
	kI = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[122])))
	kJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(kJ)+72))
	if eY == 0 {
		goto c7
	}
	kK = m.T0[eY].(func(*base.Module, int32, int32) int32)(m, d, eX)
	a = m.M
	p = kK
c8:
	bV = 2096
	eZ = 0
	if p != 0 {
		goto c9
	}
	k = eZ
	l = 0
	n = bV
b:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hb
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a8 == hb {
		goto A
	}
	hc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < hc {
		goto A
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = hd
	if hd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
A:
	ac = l
	I = k
	ad = n
g:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = he
	if I == he {
		goto B
	}
	hf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hf {
		goto B
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hg
	if hg != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
B:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hh
	if ac == hh {
		bb = ad
		goto C
	}
	a9 = ac
	ba = ad
da:
	hi = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hi {
		bb = ba
		goto C
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hj
	if hj != 0 {
		bb = ba
		goto C
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	bb = ba
C:
	hk = m.G1
	Fn10885(m, hk+29567, bb, hk+2805)
	a = m.M
	Fn10886(m, a2, b+100, b+108, b+104)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if aw == 0 {
		goto D
	}
	mp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mp)+64))
	if hl != 0 {
		goto db
	}
	mq = m.Env.PyObject_Call(m, o, aw, int32(0))
	a = m.M
	C = mq
aI:
	hn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < hn {
		goto aJ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ho
	if ho != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aJ:
	hp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hp {
		goto aK
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hq
	if hq != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aK:
	if C == 0 {
		goto D
	}
	mx = m.G9
	if C == mx {
		goto aL
	}
	my = m.G10
	if C == my {
		goto aL
	}
	mz = m.G5
	if C != mz {
		goto dc
	}
aL:
	mA = m.G9
	b8 = base.B2i32(C == mA)
dd:
	hr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hr {
		goto aM
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hs
	if hs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aM:
	if b8 < 0 {
		goto D
	}
	if b8 != 0 {
		goto de
	}
	mC = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10926(m, mC, at, au, av)
	a = m.M
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b9
D:
	ht = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	bc = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = a3
	if bc == 0 {
		goto E
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hu {
		goto E
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hv
	if hv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
E:
	if G == 0 {
		goto F
	}
	hw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hw {
		goto F
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hx
	if hx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if F == 0 {
		e = c
		f = j
		g = B
		goto a
	}
	hy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hy {
		e = c
		f = j
		g = B
		goto a
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hz
	if hz != 0 {
		e = c
		f = j
		g = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	e = c
	f = j
	g = B
	goto a
cQ:
	bM = 0
	Fn10935(m, aq, bM, bM, bM)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eh {
		goto aN
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ei
	if ei != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e = c
	f = j
	g = 2090
	goto a
cR:
	kq = m.Env.PyObject_GetAttr(m, d, ej)
	a = m.M
	U = kq
	goto cS
e:
	hR = m.G5
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < hS {
		ax = hR
		ay = c
		az = j
		goto T
	}
	hT = m.G5
	*(*int32)(unsafe.Add(a, uint32(hT))) = hS + 1
	ax = hT
	ay = c
	az = j
	goto T
aO:
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	goto e
l:
	ha = 0
	k = ha
	l = ha
	n = a7
	goto b
aP:
	fF = 0
	fG = Fn11059(m, H, aJ)
	a = m.M
	if fF <= fG {
		goto df
	}
	k = H
	l = fF
	n = fv
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	ac = aH
	I = fD
	ad = fE
	goto g
aR:
	fD = H
	fE = 2098
	goto aQ
cT:
	ld = m.G4
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	m.Env.PyErr_SetObject(m, le, em)
	a = m.M
	e = c
	f = j
	g = B
	goto a
cU:
	ep = m.T0[en].(func(*base.Module, int32, int32, int32) int32)(m, V, U, el)
	a = m.M
	if ep == 0 {
		e = c
		f = j
		g = B
		goto a
	}
	o = ep
	goto aA
z:
	fB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fB {
		e = c
		f = j
		g = B
		goto a
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	if fC != 0 {
		e = c
		f = j
		g = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = c
	f = j
	g = B
	goto a
cV:
	lb = m.G4
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	m.Env.PyErr_SetObject(m, lc, es)
	a = m.M
	goto z
cW:
	bO = m.T0[et].(func(*base.Module, int32, int32, int32) int32)(m, W, U, er)
	a = m.M
	if bO == 0 {
		goto z
	}
	ku = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	K = bO
	bP = ku
	goto aB
cX:
	aZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	bQ = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ev {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ev + 1
dg:
	ew = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ew {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ew + 1
dh:
	ex = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ex {
		goto aS
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aS:
	aF = bQ
	ez = aZ
	eA = b + 64
	eB = 1
	goto cY
c1:
	eM = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eM {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = eM + 1
di:
	bU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < eN {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = eN + 1
dj:
	kz = m.Env.PyException_GetTraceback(m, X)
	a = m.M
	a3 = X
	F = kz
	G = bU
	goto c2
c3:
	kD = m.Env.PyObject_GetAttr(m, d, eO)
	a = m.M
	v = kD
	goto c4
c5:
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if eS < eR {
		k = v
		l = eR
		n = eQ
		goto b
	}
	eT = eS
	goto c6
dk:
	fz = *(*int32)(unsafe.Add(a, uint32(p)))
	if fz < 1073741824 {
		goto dl
	}
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b0
	a9 = p
	ba = 2096
	goto da
aH:
	kS = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[122])))
	kT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if fe == 0 {
		goto dm
	}
	kU = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, d, fd)
	a = m.M
	w = kU
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	ff = 2097
	aH = 0
	if w != 0 {
		goto do
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fg
	ac = aH
	I = fg
	ad = ff
	goto g
c7:
	kL = m.Env.PyObject_GetAttr(m, d, eX)
	a = m.M
	p = kL
	goto c8
c9:
	e0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e0 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = e0 + 1
dp:
	kM = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[141])))
	kN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if e2 == 0 {
		goto dq
	}
	kO = m.T0[e2].(func(*base.Module, int32, int32) int32)(m, d, e1)
	a = m.M
	Y = kO
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Y
	if Y == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aG = m.Env.PyObject_VectorcallMethod(m, kR, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	e3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e3 {
		goto aT
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e4
	if e4 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < e5 {
		goto aU
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = e6
	if e6 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aU:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < e8 {
		goto aV
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = e9
	if e9 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aV:
	fa = 0
	if aG == fa {
		k = e7
		l = fa
		n = bV
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fb {
		goto aW
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fc
	if fc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	goto aH
dq:
	kP = m.Env.PyObject_GetAttr(m, d, e1)
	a = m.M
	Y = kP
	goto dr
dm:
	kV = m.Env.PyObject_GetAttr(m, d, fd)
	a = m.M
	w = kV
	goto dn
do:
	fh = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fh {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = fh + 1
ds:
	bW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	L = m.Env.PyObject_VectorcallMethod(m, kX, b+64, int32(-2147483647), bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	fi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fi {
		goto G
	}
	bX = fi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		fk = bX
		goto dt
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fj {
		goto G
	}
	fk = fj
dt:
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fl
	if fl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	if L == fm {
		fD = bW
		fE = ff
		goto aQ
	}
	kY = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[144])))
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(kZ)+76))
	if fo == 0 {
		goto du
	}
	k0 = m.T0[fo].(func(*base.Module, int32, int32, int32) int32)(m, c, fn, L)
	a = m.M
	fp = k0
dv:
	fq = 0
	if fq <= fp {
		goto dw
	}
	k = L
	l = fq
	n = 2097
	goto b
du:
	k1 = m.Env.PyObject_SetAttr(m, c, fn, L)
	a = m.M
	fp = k1
	goto dv
dw:
	fr = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fr {
		goto aX
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fs
	if fs != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aX:
	k2 = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[145])))
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if fu == 0 {
		goto dx
	}
	k4 = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, c, ft)
	a = m.M
	H = k4
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	fv = 2098
	if H == 0 {
		a7 = fv
		goto l
	}
	fw = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[117])))
	bY = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[146])))
	k7 = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, k6, bY, k7)
	a = m.M
	if aI == 0 {
		goto dz
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fx {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = fx + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = aI
	goto aP
dx:
	k5 = m.Env.PyObject_GetAttr(m, c, ft)
	a = m.M
	H = k5
	goto dy
dz:
	fy = m.Env.PyErr_Occurred(m)
	a = m.M
	if fy == 0 {
		goto aY
	}
	k8 = m.G18
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_GivenExceptionMatches(m, fy, k9)
	a = m.M
	if la != 0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto aR
aY:
	bZ = Fn10904(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	if bZ != 0 {
		aJ = bZ
		goto aP
	}
	goto aR
dB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
dl:
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fA
	if fA != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
dC:
	k = eZ
	l = p
	n = bV
	goto b
df:
	fH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fH {
		goto aZ
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fI
	if fI != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fJ {
		goto a0
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fK
	if fK != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a0:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fL
	if fG == fL {
		goto m
	}
	lf = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[147])))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(lg)+72))
	if fN == 0 {
		goto dD
	}
	lh = m.T0[fN].(func(*base.Module, int32, int32) int32)(m, c, fM)
	a = m.M
	Z = lh
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	if Z != 0 {
		goto dF
	}
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fO
	ac = aH
	I = fO
	ad = 2100
	goto g
m:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	f4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f4 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f4 + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ls = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f5 = 0
	a4 = m.Env.PyObject_VectorcallMethod(m, lt, b+64, int32(-2147483646), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f6 {
		goto a1
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f7
	if f7 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if a4 != 0 {
		goto dH
	}
	k = f5
	l = 0
	n = 2102
	goto b
dD:
	li = m.Env.PyObject_GetAttr(m, c, fM)
	a = m.M
	Z = li
	goto dE
dF:
	fP = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[117])))
	b1 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[149])))
	lk = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, lj, b1, lk)
	a = m.M
	if aK == 0 {
		goto dI
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fQ {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = fQ + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aK
	ar = aK
dK:
	fS = 2100
	aa = Fn11127(m, Z, ar, 1)
	a = m.M
	if aa != 0 {
		goto dL
	}
	k = ar
	l = 0
	n = fS
	goto b
dI:
	fR = m.Env.PyErr_Occurred(m)
	a = m.M
	if fR == 0 {
		goto a2
	}
	ll = m.G18
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	ln = m.Env.PyErr_GivenExceptionMatches(m, fR, lm)
	a = m.M
	if ln != 0 {
		goto dM
	}
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b2
	k = b2
	l = b2
	n = 2100
	goto b
a2:
	b3 = Fn10904(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b3
	if b3 != 0 {
		ar = b3
		goto dK
	}
	a7 = 2100
	goto l
dM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
dL:
	fT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fT {
		goto a3
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fU
	if fU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fV {
		goto a4
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = fW
	if fW != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a4:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fX
	lo = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[147])))
	lp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(lp)+76))
	if fZ == fX {
		goto dN
	}
	lq = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, c, fY, aa)
	a = m.M
	f0 = lq
dO:
	f1 = 0
	if f0 < f1 {
		k = f1
		l = aa
		n = fS
		goto b
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f2 {
		goto m
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f3
	if f3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto m
dN:
	lr = m.Env.PyObject_SetAttr(m, c, fY, aa)
	a = m.M
	f0 = lr
	goto dO
dH:
	f8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < f8 {
		goto a5
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = f9
	if f9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a5:
	lu = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[150])))
	lv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(lv)+76))
	if gb == 0 {
		goto dP
	}
	lw = m.G9
	lx = m.T0[gb].(func(*base.Module, int32, int32, int32) int32)(m, d, ga, lw)
	a = m.M
	gc = lx
dQ:
	aL = 0
	if aL <= gc {
		goto dR
	}
	k = aL
	l = 0
	n = 2103
	goto b
dP:
	ly = m.G9
	lz = m.Env.PyObject_SetAttr(m, d, ga, ly)
	a = m.M
	gc = lz
	goto dQ
dR:
	lA = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[151])))
	lB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ge = *(*int32)(unsafe.Add(a, uint32(lB)+72))
	if ge == 0 {
		goto dS
	}
	lC = m.T0[ge].(func(*base.Module, int32, int32) int32)(m, d, gd)
	a = m.M
	r = lC
dT:
	b4 = 2105
	if r != 0 {
		goto dU
	}
	k = aL
	l = 0
	n = b4
	goto b
dS:
	lD = m.Env.PyObject_GetAttr(m, d, gd)
	a = m.M
	r = lD
	goto dT
dU:
	lE = *(*int32)(unsafe.Add(a, uint32(r)+4))
	lF = m.G31
	if lE != lF {
		goto dV
	}
	gf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gf <= a5 {
		goto a6
	}
	if a5 <= gf>>1 {
		goto a6
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gg {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gg + 1
dW:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a5 + 1
	lG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	*(*int32)(unsafe.Add(a, uint32(lG+a5<<2))) = c
n:
	gj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gj {
		goto a7
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gk
	if gk != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a7:
	lK = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[152])))
	lL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gm == 0 {
		goto dX
	}
	lM = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, d, gl)
	a = m.M
	N = lM
dY:
	b5 = 2106
	if N != 0 {
		goto dZ
	}
	k = aL
	l = 0
	n = b5
	goto b
dV:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	a6 = m.Env.PyObject_VectorcallMethod(m, lJ, b+64, int32(-2147483646), int32(0))
	a = m.M
	if a6 != 0 {
		goto d0
	}
	k = 0
	l = r
	n = b4
	goto b
a6:
	lH = m.Env.PyList_Append(m, r, c)
	a = m.M
	if 0 <= lH {
		goto n
	}
	k = 0
	l = r
	n = b4
	goto b
d0:
	gh = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gh {
		goto n
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = gi
	if gi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto n
dX:
	lN = m.Env.PyObject_GetAttr(m, d, gl)
	a = m.M
	N = lN
	goto dY
dZ:
	lO = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[154])))
	lP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if gp == 0 {
		goto d1
	}
	lQ = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, c, gn)
	a = m.M
	O = lQ
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	if O == 0 {
		k = aL
		l = N
		n = b5
		goto b
	}
	lS = m.Env.PyObject_SetItem(m, N, O, c)
	a = m.M
	if 0 <= lS {
		goto d3
	}
	k = O
	l = N
	n = b5
	goto b
d1:
	lR = m.Env.PyObject_GetAttr(m, c, gn)
	a = m.M
	O = lR
	goto d2
d3:
	gq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gq {
		goto a8
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gr
	if gr != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a8:
	gs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gs {
		goto a9
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gt
	if gt != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a9:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gu
	lT = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[122])))
	lU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if gw == gu {
		goto d4
	}
	lV = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, d, gv)
	a = m.M
	t = lV
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	if t != 0 {
		goto d6
	}
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gx
	ac = aH
	I = gx
	ad = 2107
	goto g
d4:
	lW = m.Env.PyObject_GetAttr(m, d, gv)
	a = m.M
	t = lW
	goto d5
d6:
	gy = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gy {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gy + 1
d7:
	gz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gz {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gz + 1
d8:
	lX = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lX
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	gA = 0
	as = m.Env.PyObject_VectorcallMethod(m, lZ, b+64, int32(-2147483646), gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = as
	gB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gB {
		goto ba
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gC
	if gC != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	if as == 0 {
		k = gA
		l = t
		n = 2107
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aM = m.Env.PyObject_VectorcallMethod(m, l5, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aM
	gD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gD {
		goto bb
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gE
	if gE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bb:
	gF = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gF {
		goto bc
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gG
	if gG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bc:
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gI {
		goto bd
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gJ
	if gJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aM == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
		ac = aH
		I = gH
		ad = 2107
		goto g
	}
	gK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gK {
		goto be
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gL
	if gL != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
be:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gM
	l6 = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[122])))
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if gO == gM {
		goto d9
	}
	l8 = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, d, gN)
	a = m.M
	x = l8
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	b6 = 2108
	if x == 0 {
		a7 = b6
		goto l
	}
	gP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gP {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gP + 1
eb:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gQ
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	P = m.Env.PyObject_VectorcallMethod(m, mb, b+64, int32(-2147483647), gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	gR = *(*int32)(unsafe.Add(a, uint32(x)))
	if gR < 1073741824 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
H:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gV
	if P != 0 {
		goto ed
	}
	k = 0
	l = gV
	n = b6
	goto b
d9:
	l9 = m.Env.PyObject_GetAttr(m, d, gN)
	a = m.M
	x = l9
	goto ea
ec:
	b7 = gR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b7
	if b7 == 0 {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gT = b7
ef:
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gU
	if gU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto H
ee:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gS {
		goto H
	}
	gT = gS
	goto ef
ed:
	mc = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[141])))
	md = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(md)+76))
	if gX == 0 {
		goto eg
	}
	me = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, d, gW, P)
	a = m.M
	gY = me
eh:
	gZ = 0
	if gY < gZ {
		k = P
		l = gZ
		n = b6
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < g0 {
		goto bf
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = g1
	if g1 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bf:
	g2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g2
	Fn10863(m, G)
	a = m.M
	Fn10863(m, a3)
	a = m.M
	Fn10863(m, F)
	a = m.M
	mg = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[157])))
	mh = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mh)+64))
	if g4 != 0 {
		goto ei
	}
	mi = m.Env.PyObject_Call(m, o, g3, int32(0))
	a = m.M
	ab = mi
I:
	g6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g6 {
		goto bg
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = g7
	if g7 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bg:
	if ab == 0 {
		e = c
		f = j
		g = B
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g8 {
		goto e
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = g9
	if g9 != 0 {
		goto e
	}
	hQ = ab
	goto aO
eg:
	mf = m.Env.PyObject_SetAttr(m, d, gW, P)
	a = m.M
	gY = mf
	goto eh
ei:
	mj = m.G1
	mk = m.Env.Py_EnterRecursiveCall(m, mj+10430)
	a = m.M
	if mk != 0 {
		ab = g2
		goto I
	}
	g5 = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, o, g3, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if g5 != 0 {
		ab = g5
		goto I
	}
	ml = m.Env.PyErr_Occurred(m)
	a = m.M
	if ml != 0 {
		goto ej
	}
	mm = m.G1
	mn = m.G19
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	m.Env.PyErr_SetString(m, mo, mm+41256)
	a = m.M
ej:
	ab = 0
	goto I
de:
	if at == 0 {
		goto J
	}
	hA = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hA {
		goto J
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hB
	if hB != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
J:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hC
	if au == hC {
		goto K
	}
	hD = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hD {
		goto K
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hE
	if hE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
K:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hF
	if av == hF {
		goto L
	}
	hG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hG {
		goto L
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hH
	if hH != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	hI = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = a3
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hJ
	if bd == hJ {
		goto M
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hK {
		goto M
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hL
	if hL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
M:
	if G == 0 {
		goto N
	}
	hM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hM {
		goto N
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hN
	if hN != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if F == 0 {
		goto e
	}
	hO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hO {
		goto e
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hP
	if hP != 0 {
		goto e
	}
	hQ = F
	goto aO
db:
	mr = m.G1
	ms = m.Env.Py_EnterRecursiveCall(m, mr+10430)
	a = m.M
	if ms != 0 {
		goto bh
	}
	hm = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, o, aw, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if hm != 0 {
		C = hm
		goto aI
	}
	mt = m.Env.PyErr_Occurred(m)
	a = m.M
	if mt != 0 {
		goto bh
	}
	mu = m.G1
	mv = m.G19
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	m.Env.PyErr_SetString(m, mw, mu+41256)
	a = m.M
bh:
	C = 0
	goto aI
dc:
	mB = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	b8 = mB
	goto dd
}
