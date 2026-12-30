//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p37"
	"unsafe"
)

func Fn270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn260(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4955(m *base.Module, l0 int32) int32 {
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
	dI = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[0])))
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
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[0]))) = l0
	cd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[1]))) = cd
	cz = 0
	if cd != 0 {
		goto bu
	}
	j = cz
	k = 1
b:
	q5 = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[0])))
	if kA == 0 {
		goto bv
	}
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[1])))
	if j^1|base.B2i32(q7 == 0) != 0 {
		cy = kA
		goto bw
	}
	dG = m.G1
	Fn4974(m, dG+13159, k, dG+960)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[0])))
	if kB == 0 {
		goto g
	}
	cy = kB
bw:
	q8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[0]))) = 0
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
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[0])))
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
	m.Env.PyErr_SetString(m, kJ, kH+100247)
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
	dN = m.Env.PyImport_AddModuleRef(m, dM+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[2]))) = dN
	if dN == 0 {
		j = cz
		k = 1
		goto b
	}
	dO = m.G1
	dP = m.Env.PyImport_AddModuleRef(m, dO+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[3]))) = dP
	if dP == 0 {
		j = cz
		k = 1
		goto b
	}
	dQ = 0
	cA = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[0])))
	kL = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[2])))
	kM = m.Env.PyObject_SetAttrString(m, kK, cA+79008, kL)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cC + 13164
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cC + 43003
	dS = b + 48
	kO = m.Env.PyOS_snprintf(m, dS, int32(200), cC+57353, b+dR)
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
	*(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[4]))) = dV
	if dV == 0 {
		j = dU
		k = 1
		goto b
	}
	dW = 0
	dX = m.G1
	dY = m.Env.PyBytes_FromStringAndSize(m, dX+104795, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[5]))) = dY
	if dY == 0 {
		j = dW
		k = 1
		goto b
	}
	dZ = 0
	d0 = m.G1
	d1 = m.Env.PyUnicode_FromStringAndSize(m, d0+104795, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[6]))) = d1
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
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(kR+355840+cF))))
	aP = d3
	ce = kS | 65280
	aF = cF + 1
bC:
	if ce&1 == 0 {
		goto bD
	}
	kT = m.G1
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(kT+355840+aF))))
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
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(kY+355216+ci))))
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
	d6 = kV + 355840 + aF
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
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(kW+355840+aF+2))))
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
	m.Env.PyErr_SetString(m, q4, q2+56996)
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
	*(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[7]))) = ee
	if ee == 0 {
		goto h
	}
	k2 = m.G1
	ef = m.Env.PyBytes_FromStringAndSize(m, aQ+30, int32(49))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[8]))) = ef
	if ef == 0 {
		goto h
	}
	k3 = m.G1
	eg = m.Env.PyBytes_FromStringAndSize(m, aQ+79, int32(34))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[9]))) = eg
	if eg == 0 {
		goto h
	}
	k4 = m.G1
	eh = m.Env.PyBytes_FromStringAndSize(m, aQ+113, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[10]))) = eh
	if eh == 0 {
		goto h
	}
	k5 = m.G1
	ei = m.Env.PyBytes_FromStringAndSize(m, aQ+135, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[11]))) = ei
	if ei == 0 {
		goto h
	}
	k6 = m.G1
	ej = m.Env.PyBytes_FromStringAndSize(m, aQ+159, int32(59))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[12]))) = ej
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
	k8 = *(*int32)(unsafe.Add(a, uint32(k7+833620+cN)))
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
	ep = Fn4956(m, 0, eo+712480, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[13]))) = ep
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
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[13])))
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
	*(*int32)(unsafe.Add(a, uint32(k0+833620+ci+136))) = ck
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
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[14])))
	if lh == 0 {
		goto bQ
	}
	cO = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[0])))
	lj = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[15])))
	lk = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[16])))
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
	ln = m.Env.PyDict_GetItemString(m, cP, lm+13164)
	a = m.M
	if ln != 0 {
		goto bR
	}
	et = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[0])))
	lp = m.Env.PyDict_SetItemString(m, cP, et+13164, lo)
	a = m.M
	if lp < 0 {
		goto f
	}
bR:
	lq = Fn4957(m)
	a = m.M
	if lq < 0 {
		goto f
	}
	lr = Fn4958(m)
	a = m.M
	if lr < 0 {
		goto f
	}
	ls = Fn4959(m)
	a = m.M
	if ls < 0 {
		goto f
	}
	aR = 1
	lt = Fn4960(m)
	a = m.M
	if !(0 <= lt) {
		j = aR
		k = 1
		goto b
	}
	cQ = m.G1
	rf = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = rf
	lu = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = lu
	cR = 0
	lv = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[19])))
	X = Fn4961(m, lv, b+48, 3, cR, cR)
	a = m.M
	if X == 0 {
		j = aR
		k = 5
		goto b
	}
	cS = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[18])))
	ev = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[20])))
	aS = 5
	ew = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[17])))
	aT = Fn4962(m, X, ew)
	a = m.M
	if aT == 0 {
		ae = aS
		af = cR
		ag = X
		goto e
	}
	ex = 0
	lw = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[1])))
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
	aU = Fn4962(m, X, ev)
	a = m.M
	if aU == 0 {
		bj = aS
		bk = X
		goto i
	}
	eA = 0
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[1])))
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
	aV = Fn4962(m, X, eu)
	a = m.M
	if aV == 0 {
		bj = aS
		bk = X
		goto i
	}
	eD = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[1])))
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
	lF = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lF
	cT = 0
	lG = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[22])))
	aG = Fn4961(m, lG, b+48, 1, cT, cT)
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
	eK = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[21])))
	aW = Fn4962(m, aG, eK)
	a = m.M
	if aW == 0 {
		ae = eJ
		af = cT
		ag = aG
		goto e
	}
	eL = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[1])))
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
	lL = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lL
	cU = 0
	lM = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[24])))
	aH = Fn4961(m, lM, b+48, 1, cU, cU)
	a = m.M
	if aH == 0 {
		j = 1
		k = 8
		goto b
	}
	eR = 8
	lN = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[23])))
	aX = Fn4962(m, aH, eS)
	a = m.M
	if aX == 0 {
		ae = eR
		af = cU
		ag = aH
		goto e
	}
	eT = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[1])))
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
	lR = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lR
	cV = 0
	lS = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[26])))
	aI = Fn4961(m, lS, b+48, 1, cV, cV)
	a = m.M
	if aI == 0 {
		j = 1
		k = 10
		goto b
	}
	eZ = 10
	lT = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[25])))
	aY = Fn4962(m, aI, e0)
	a = m.M
	if aY == 0 {
		ae = eZ
		af = cV
		ag = aI
		goto e
	}
	e1 = 0
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[1])))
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
	lX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[28])))
	e6 = 1
	lZ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[29])))
	aJ = Fn4961(m, lY, b+48, e6, lZ, e6)
	a = m.M
	if aJ == 0 {
		j = 1
		k = 12
		goto b
	}
	e7 = 12
	l1 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[27])))
	aZ = Fn4962(m, aJ, e8)
	a = m.M
	if aZ == 0 {
		bj = e7
		bk = aJ
		goto i
	}
	e9 = 0
	l2 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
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
	l5 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[31])))
	fe = 1
	l7 = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[32])))
	aK = Fn4961(m, l6, b+48, fe, l7, fe)
	a = m.M
	if aK == 0 {
		j = 1
		k = 13
		goto b
	}
	ff = 13
	l8 = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[30])))
	a0 = Fn4962(m, aK, fg)
	a = m.M
	if a0 == 0 {
		bj = ff
		bk = aK
		goto i
	}
	fh = 0
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[1])))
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
	mc = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	md = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[33])))
	me = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[34])))
	mf = m.Env.PyDict_SetItem(m, mc, md, me)
	a = m.M
	if !(0 <= mf) {
		j = 1
		k = 15
		goto b
	}
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[30])))
	a1 = Fn4963(m, mh)
	a = m.M
	if a1 == 0 {
		j = 1
		k = 28
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	cZ = 0
	fm = 28
	Y = Fn4964(m, a1, b+48|4, -2147483648)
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
	mi = m.G25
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
	mv = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	mx = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ft = 31
	fu = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	a2 = Fn4965(m, b+48, 3, mx+ft, fu<<25>>(uint(ft)%32)+int32(uint32(fu)>>2)&7)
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
	my = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[1])))
	mz = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[37])))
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
	I = Fn4970(m, H)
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
	mn = m.G23
	if c0 == mn {
		mo = m.G23
		mp = *(*int32)(unsafe.Add(a, uint32(mo)+44))
		mq = m.T0[mp].(func(*base.Module, int32) int32)(m, Y)
		a = m.M
		cl = mq
		goto al
	}
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[6])))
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
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[18])))
	a3 = Fn4963(m, mC)
	a = m.M
	if a3 == 0 {
		j = 1
		k = 29
		goto b
	}
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[38])))
	a4 = Fn4966(m, a3, mE)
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
	mF = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[1])))
	mG = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[39])))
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
	mI = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[4])))
	fH = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[40])))
	mJ = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[41])))
	mK = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[42])))
	z = Fn4967(m, fG, mI, fH, fH, mJ, mK)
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
	mL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[43])))
	mM = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[44])))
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
	mO = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[45])))
	mP = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[46])))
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
	mR = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[47])))
	mS = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[48])))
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
	mU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[49])))
	mV = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[41])))
	mW = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	mX = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[50])))
	as = Fn4968(m, bo+712352, c3, mU, mV, mW, mX)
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
	m0 = m.G10
	m1 = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[51])))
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
	m4 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[47])))
	m5 = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[44])))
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
	m7 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[52])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[41])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[1])))
	na = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[53])))
	au = Fn4968(m, bq+712368, c4, m7, m8, m9, na)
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
	nd = m.G10
	ne = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[54])))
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
	nh = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[4])))
	ni = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[40])))
	f1 = 82
	nj = m.G8
	aL = Fn4969(m, nj, ni, nh, z)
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
	nl = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[1])))
	nm = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[40])))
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
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[40])))
	a6 = Fn4963(m, np)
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
	aa = Fn4970(m, E)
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
	ak = Fn4971(m, aa)
	a = m.M
	if ak == 0 {
		by = 101
		bz = E
		bA = aa
		goto o
	}
	cp = 101
	c6 = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[55])))
	ns = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[41])))
	nt = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[56])))
	av = Fn4967(m, ak, aa, ge, ge, ns, nt)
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
	nv = m.Env.PyDict_SetItemString(m, av, nu+79956, E)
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
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[55])))
	aM = Fn4969(m, ak, nx, aa, av)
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
	nJ = m.Env.PyDict_SetItemString(m, o, nI+79956, F)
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
	nz = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	nA = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[55])))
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
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[40])))
	a7 = Fn4963(m, nD)
	a = m.M
	if a7 == 0 {
		j = 1
		k = 105
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	nE = m.G14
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
	p = Fn4970(m, F)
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
	s = Fn4971(m, p)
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
	gz = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[57])))
	nG = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[41])))
	nH = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[58])))
	o = Fn4967(m, s, p, gz, gz, nG, nH)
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
	nK = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[59])))
	nL = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[60])))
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
	nN = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[43])))
	nO = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[44])))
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
	nQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[47])))
	nR = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[48])))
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
	nT = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[61])))
	nU = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[41])))
	nV = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[1])))
	nW = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[62])))
	al = Fn4968(m, bs+712384, c9, nT, nU, nV, nW)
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
	n0 = m.G10
	n1 = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[51])))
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
	n4 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[63])))
	n5 = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[64])))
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
	n7 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[47])))
	n8 = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[21])))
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
	oa = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[65])))
	ob = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[41])))
	oc = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[1])))
	od = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[66])))
	az = Fn4968(m, bu+712400, 2, oa, ob, oc, od)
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
	aN = Fn4972(m, az)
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
	og = m.G10
	oh = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[67])))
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
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[57])))
	aA = Fn4969(m, s, ol, p, o)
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
	Fn4973(m, C, aA)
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
	on = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[1])))
	oo = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[57])))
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
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[40])))
	ba = Fn4963(m, or)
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
	A = Fn4970(m, G)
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
	N = Fn4971(m, A)
	a = m.M
	if N == da {
		j2 = bb
		j3 = A
		j4 = da
		j5 = G
		goto ai
	}
	db = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[68])))
	ou = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[41])))
	ov = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[69])))
	D = Fn4967(m, N, A, hp, hp, ou, ov)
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
	ox = m.Env.PyDict_SetItemString(m, D, ow+79956, G)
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
	oy = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[43])))
	oz = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[44])))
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
	oB = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[47])))
	oC = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[48])))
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
	oE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[70])))
	oF = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[41])))
	oG = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[1])))
	oH = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[71])))
	am = Fn4968(m, bw+712416, 0, oE, oF, oG, oH)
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
	oL = m.G10
	oM = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[51])))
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
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[68])))
	aB = Fn4969(m, N, oQ, A, D)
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
	Fn4973(m, ad, aB)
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
	oS = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[1])))
	oT = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[68])))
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
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[55])))
	bc = Fn4963(m, oW)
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
	Q = Fn4971(m, I)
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
	hU = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[72])))
	oX = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[41])))
	oY = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[73])))
	O = Fn4967(m, Q, I, hU, hU, oX, oY)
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
	o0 = m.Env.PyDict_SetItemString(m, O, oZ+79956, H)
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
	o1 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[43])))
	o2 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[44])))
	o3 = m.Env.PyDict_SetItem(m, aw, o1, o2)
	a = m.M
	if o3 < 0 {
		goto D
	}
	h0 = m.G1
	o4 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[47])))
	o5 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[48])))
	o6 = m.Env.PyDict_SetItem(m, aw, o4, o5)
	a = m.M
	if o6 < 0 {
		goto D
	}
	bB = m.G1
	h1 = 0
	o7 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[74])))
	o8 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[41])))
	o9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[1])))
	pa = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[75])))
	ao = Fn4968(m, bB+712432, h1, o7, o8, o9, pa)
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
	pe = m.G10
	pf = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[51])))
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
	pj = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[72])))
	aC = Fn4969(m, Q, pj, I, O)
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
	Fn4973(m, an, aC)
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
	pl = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[1])))
	pm = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[72])))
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
	pp = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[55])))
	bd = Fn4963(m, pp)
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
	K = Fn4970(m, J)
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
	R = Fn4971(m, K)
	a = m.M
	if R == dh {
		j2 = df
		j3 = J
		j4 = K
		j5 = dh
		goto ai
	}
	di = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[76])))
	pq = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[41])))
	pr = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[77])))
	P = Fn4967(m, R, K, ip, ip, pq, pr)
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
	pt = m.Env.PyDict_SetItemString(m, P, ps+79956, J)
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
	pu = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[43])))
	pv = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[44])))
	pw = m.Env.PyDict_SetItem(m, ax, pu, pv)
	a = m.M
	if pw < it {
		do = it
		goto F
	}
	iv = 0
	iw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[47])))
	py = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[48])))
	pz = m.Env.PyDict_SetItem(m, ax, px, py)
	a = m.M
	if pz < iv {
		do = iv
		goto F
	}
	dk = 0
	bD = m.G1
	pA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[78])))
	pB = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[41])))
	pC = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[1])))
	pD = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[79])))
	aq = Fn4968(m, bD+712448, dk, pA, pB, pC, pD)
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
	pH = m.G10
	pI = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[51])))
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
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[76])))
	aD = Fn4969(m, R, pM, K, P)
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
	Fn4973(m, ap, aD)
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
	pO = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[1])))
	pP = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[76])))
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
	pS = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[55])))
	be = Fn4963(m, pS)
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
	n = Fn4970(m, L)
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
	q = Fn4971(m, n)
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
	iV = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[80])))
	pT = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[41])))
	pU = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[81])))
	l = Fn4967(m, q, n, iV, iV, pT, pU)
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
	pW = m.Env.PyDict_SetItemString(m, l, pV+79956, L)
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
	pX = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[82])))
	pY = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[83])))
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
	p1 = m.G10
	p2 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[84])))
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
	p5 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[85])))
	p6 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[86])))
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
	p8 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[87])))
	p9 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[88])))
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
	qb = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[89])))
	qc = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[90])))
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
	qe = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[91])))
	qf = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[92])))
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
	qh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[93])))
	qi = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[94])))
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
	qk = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[95])))
	ql = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[96])))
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
	qo = m.G10
	qp = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[82])))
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
	qs = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[97])))
	qt = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[23])))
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
	qv = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[98])))
	qw = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[17])))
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
	qy = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[47])))
	qz = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[48])))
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
	qB = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[99])))
	qC = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[41])))
	qD = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[1])))
	qE = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[100])))
	ar = Fn4968(m, bF+712464, dn, qB, qC, qD, qE)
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
	qI = m.G10
	qJ = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[51])))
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
	qN = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[80])))
	aE = Fn4969(m, q, qN, n, l)
	a = m.M
	if aE == 0 {
		cu = r
		cv = 0
		goto p
	}
	qO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	Fn4973(m, r, aE)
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
	qP = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[1])))
	qQ = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[80])))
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
	qT = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[27])))
	bg = Fn4963(m, qT)
	a = m.M
	if bg == 0 {
		goto bn
	}
	qU = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[15])))
	bH = Fn4963(m, qV)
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
	bh = Fn4964(m, bg, b+44, -2147483647)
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
	qW = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[1])))
	qX = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[101])))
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
	qZ = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[1])))
	q0 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[102])))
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
	m.Env.PyErr_SetString(m, rc, ra+13159)
	a = m.M
	goto g
bx:
	kE = 0
	goto by
}
func Fn5226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	lk = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[103])))
	cO = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[104])))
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
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[105])))
	af = Fn5052(m, lr)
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
	Fn5078(m, kQ+47236, s, kQ+1639)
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
	lm = m.G17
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
	bV = Fn5081(m, cO)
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
	lz = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[103])))
	cY = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[106])))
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
	lF = m.G22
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
	lG = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lG
	ai = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[108])))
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
	e0 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[109])))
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
	lQ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[103])))
	c4 = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[110])))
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
	lV = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[103])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[111])))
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
	fw = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[112])))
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
	lt = m.G22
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
	lu = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = lv
	ag = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[115])))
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
	Fn5034(m, cR)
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
	Fn5112(m, aU, eu, eu)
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
	lK = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[103])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[116])))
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
	lB = m.G17
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_GivenExceptionMatches(m, eC, lC)
	a = m.M
	if lD != 0 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto h
aX:
	cZ = Fn5081(m, cY)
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
	lM = m.G17
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_GivenExceptionMatches(m, fh, lN)
	a = m.M
	if lO != 0 {
		goto cB
	}
	aR = 591
	goto o
aZ:
	fi = Fn5081(m, c2)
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
	lS = m.G17
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	lU = m.Env.PyErr_GivenExceptionMatches(m, fl, lT)
	a = m.M
	if lU == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	c5 = Fn5081(m, c4)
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
	ft = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[109])))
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
	lX = m.G17
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, fs, lY)
	a = m.M
	if lZ == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cE:
	l3 = Fn5081(m, c6)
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
	me = m.G11
	mf = m.G12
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
	fC = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[117])))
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
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[118])))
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
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[119])))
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
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[120])))
	fH = m.G12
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
	mv = m.G12
	if f == mv {
		goto a4
	}
	mw = m.G11
	if f == mw {
		goto a4
	}
	mx = m.G5
	if f != mx {
		goto cN
	}
a4:
	my = m.G12
	fK = base.B2i32(f == my)
cO:
	if fK != 0 {
		goto Z
	}
	fL = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[103])))
	c9 = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[121])))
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
	mI = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[103])))
	de = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[121])))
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
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[122])))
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
	m9 = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[103])))
	dk = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[121])))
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
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[122])))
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
	mC = m.G17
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
	da = Fn5081(m, c9)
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
	mK = m.G17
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
	b3 = Fn5081(m, de)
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
	f2 = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[123])))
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
	Fn5034(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	aB = b6
	aC = b6
c9:
	gf = 1
	m3 = Fn5209(m, g, m2, b+32, b+68, b+72, gf)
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
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[124])))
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
	oP = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[103])))
	dz = *(*int32)(unsafe.Add(a, uint32(h9)+uint32(_consts[121])))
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
	id = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[125])))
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
	nH = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[103])))
	do = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[126])))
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
	g6 = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[127])))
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
	nU = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[103])))
	dr = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[121])))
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
	hl = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[128])))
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
	oa = m.G22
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
	ob = Fn5063(m, aJ, cd, ce, hu)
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
	hz = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[117])))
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
	gD = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[117])))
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
	nb = m.G17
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
	dl = Fn5081(m, dk)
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
	gI = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[117])))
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
	gT = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[112])))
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
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[129])))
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
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[129])))
	nF = m.G12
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
	nJ = m.G17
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
	dp = Fn5081(m, do)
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
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[130])))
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
	nW = m.G17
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
	ds = Fn5081(m, dr)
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
	hE = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[117])))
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
	hP = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[112])))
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
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[129])))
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
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[129])))
	oy = m.G12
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
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[131])))
	oC = m.G5
	K = Fn5208(m, l1, oB, oC)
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
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[132])))
	oL = m.G5
	P = Fn5208(m, l1, oK, oL)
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
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[131])))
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
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[132])))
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
	oR = m.G17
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
	dA = Fn5081(m, dz)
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
	oZ = m.G23
	if ij != oZ {
		goto d2
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o0 = m.G23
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
	pF = m.G22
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
	i7 = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[112])))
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
	ja = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[133])))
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
	o5 = m.G23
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
	o6 = m.G34
	iu = m.T0[it].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if o6 != iu {
		aO = iu
		goto i
	}
	o7 = m.G34
	iv = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < iv {
		goto r
	}
	o8 = m.G34
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(o8))) = iw
	if iw != 0 {
		goto r
	}
	o9 = m.G34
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
	pf = m.G13
	pg = *(*int32)(unsafe.Add(a, uint32(pf)))
	ph = m.Env.PyErr_Format(m, pg, pe+104640, b)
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
	pr = m.G34
	iO = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	if pr != iO {
		aO = iO
		goto i
	}
	ps = m.G34
	iP = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < iP {
		goto s
	}
	pt = m.G34
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(pt))) = iQ
	if iQ != 0 {
		goto s
	}
	pu = m.G34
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
	pA = m.G13
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_Format(m, pB, pz+104640, b+16)
	a = m.M
	goto b
ec:
	po = m.G23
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
	jg = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[134])))
	pQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jh = *(*int32)(unsafe.Add(a, uint32(pQ)+76))
	if jh == 0 {
		goto en
	}
	pR = m.G12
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
	pT = m.G12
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
	p0 = m.G19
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
	p6 = m.G19
	if a5 == p6 {
		bK = cA
		goto m
	}
	goto l
cu:
	jM = m.G1
	Fn5078(m, jM+47236, 586, jM+1639)
	a = m.M
	Fn5223(m, aw, b+72, b+68, b+76)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jN {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = jN + 1
eD:
	jO = m.G1
	qa = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[103])))
	d4 = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[135])))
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
	jS = *(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[136])))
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
	qk = m.G22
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
	bO = Fn5063(m, aQ, cD, cE, jY)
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
	Fn5112(m, bO, j5, j5)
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
	Fn5223(m, bQ, b+64, b+60, b+56)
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
	qc = m.G17
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_GivenExceptionMatches(m, jQ, qd)
	a = m.M
	if qe != 0 {
		goto eL
	}
	X = 0
	goto j
bQ:
	jR = Fn5081(m, d4)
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
func Fn5267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32, l23 int32, l24 int32, l25 int32, l26 int32, l27 int32, l28 int32, l29 int32, l30 int32, l31 int32, l32 int32, l33 int32, l34 int32, l35 int32, l36 int32) int32 {
	a := m.M
	var pB, b, hb, hc, hd, he, hf, hg, pC, pD, pE, pF, hh, pG, an, hi int32
	var pH, hj, pI, pJ, P, pK, pL, fW, fX, hk, hl, hm, hn, eM, bt, ho int32
	var hp, fY, pM, pN, ao, hq, cq, hr, hs, ht, hu, hv, hw, hx, I, fZ int32
	var hy, hz, ap, hA, pO, pP, pQ, pR, hB, pS, pT, j, pU, hC, hD, hE int32
	var pV, f0, pW, cr, hF, hG, pX, pY, pZ, p0, p1, hH, C, hI, p2, f1 int32
	var p3, cs, hJ, hK, p4, p5, p6, p7, p8, hL, aq, p9, qa, f2, f3, hM int32
	var hN, hO, hP, hQ, ar, hR, bu, f4, qb, qc, as, hS, eN, hT, hU, hV int32
	var hW, hX, hY, hZ, h0, f5, h1, h2, h3, qd, at, h4, h5, h6, h7, h8 int32
	var qe, h9, ia, qf, f6, qg, ct, ib, ic, qh, qi, qj, id, au, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, ip, c, d, qk, ql, qm, qn, iq int32
	var qo, qp, k, qq, ir, is, it, qr, f7, qs, cu, iu, iv, qt, qu, qv int32
	var qw, qx, iw, D, ix, qy, f8, qz, cv, iy, iz, qA, qB, qC, qD, qE int32
	var iA, av, qF, qG, f9, ga, iB, iC, iD, iE, iF, iG, aw, bv, gb, qH int32
	var qI, ax, iH, eO, iI, iJ, iK, iL, iM, iN, iO, iP, gc, iQ, iR, iS int32
	var qJ, bw, iT, iU, iV, iW, iX, qK, iY, iZ, qL, gd, qM, cw, i0, i1 int32
	var qN, qO, qP, i2, ay, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd int32
	var e, f, qQ, qR, qS, qT, je, qU, bx, qV, jf, qW, qX, qY, qZ, Q int32
	var q0, q1, ge, gf, jg, jh, ji, jj, by, jk, jl, eP, gg, q2, q3, az int32
	var jm, cx, jn, jo, jp, jq, jr, js, jt, q4, cy, gh, ju, q5, jv, jw int32
	var eQ, jx, jy, jz, jA, jB, q6, q7, q8, q9, jC, ra, rb, aA, jD, jE int32
	var jF, jG, jH, rc, gi, rd, cz, jI, jJ, re, rf, rg, rh, ri, jK, E int32
	var jL, rj, gj, rk, cA, jM, jN, rl, rm, rn, ro, rp, jO, aB, rq, rr int32
	var gk, gl, jP, jQ, jR, jS, bz, jT, aC, jU, gm, rs, rt, aD, jV, eR int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, gn, j4, j5, j6, eS, j7, j8, j9 int32
	var ru, rv, ka, rw, kb, rx, ry, kc, rz, rA, rB, rC, h, g, rD, rE int32
	var rF, rG, kd, rH, aE, rI, ke, rJ, rK, rL, rM, kf, R, rN, rO, gp int32
	var gq, kg, kh, ki, kj, eT, kk, kl, bA, gr, rP, rQ, aF, km, cB, kn int32
	var ko, kp, kq, kr, ks, kt, eU, ku, eV, kv, rR, kw, kx, gs, eW, eX int32
	var cC, eY, rS, ky, rT, gt, rU, cD, kz, kA, rV, rW, rX, rY, rZ, kB int32
	var l, kC, eZ, kD, r0, kE, kF, cE, r1, r2, kG, kH, kI, kJ, aG, kK int32
	var r3, cF, r4, r5, r6, r7, r8, F, kL, kM, r9, sa, gu, sb, sc, sd int32
	var se, cG, kN, kO, kP, sf, kQ, sg, sh, kR, si, kS, bB, kT, kU, sj int32
	var sk, sl, S, kV, kW, kX, sm, sn, kY, so, sp, aH, kZ, k0, k1, sq int32
	var gv, sr, cH, k2, k3, ss, st, su, sv, sw, k4, aI, sx, sy, gw, gx int32
	var k5, k6, k7, k8, k9, aJ, bC, la, lb, sz, aK, lc, e0, ld, le, lf int32
	var lg, lh, li, lj, lk, ll, lm, e1, ln, lo, lp, lq, lr, gy, ls, lt int32
	var sA, sB, sC, sD, lu, lv, sE, lw, lx, sF, gz, sG, cI, ly, lz, lA int32
	var sH, sI, sJ, sK, sL, gA, sM, cJ, gB, lB, lC, lD, lE, lF, lG, lH int32
	var i, sN, sO, sP, sQ, lI, lJ, sR, lK, lL, sS, gC, sT, cK, lM, lN int32
	var lO, sU, sV, sW, sX, sY, gD, sZ, cL, gE, lP, lQ, s0, gF, s1, cM int32
	var lR, lS, s2, s3, s4, s5, s6, lT, G, lU, s7, gG, s8, cN, lV, lW int32
	var s9, ta, tb, tc, td, lX, J, te, tf, tg, th, lY, lZ, ma, mb, e2 int32
	var ti, tj, tk, tl, cO, tm, mc, e3, md, tn, me, mf, e4, mg, mh, mi int32
	var mj, mk, ml, to, gH, tp, cP, mm, mn, tq, tr, ts, tt, tu, mo, aL int32
	var mp, mq, mr, tv, ms, mt, mu, mv, mw, mx, my, mz, mA, tw, tx, mB int32
	var mC, mD, n, mE, mF, ty, gI, tz, cQ, mG, mH, tA, tB, tC, tD, tE int32
	var mI, aM, mJ, mK, mL, tF, mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV int32
	var mW, mX, K, tG, tH, tI, tJ, mY, tK, tL, bD, tM, mZ, m0, tN, gJ int32
	var tO, cR, m1, m2, tP, tQ, tR, tS, tT, m3, H, m4, tU, gK, tV, cS int32
	var m5, m6, tW, tX, tY, tZ, t0, m7, aN, t1, t2, gL, gM, m8, m9, na int32
	var nb, nc, bE, nd, aO, gN, t3, t4, aP, ne, e5, nf, ng, nh, ni, nj int32
	var nk, nl, nm, gO, nn, no, np, t5, nq, nr, ns, bF, nt, t6, gP, t7 int32
	var cT, nu, nv, t8, t9, ua, ub, uc, nw, L, ud, nx, ue, ny, uf, ug int32
	var N, gQ, gR, nz, nA, uh, ui, gS, gT, nB, nC, nD, nE, nF, aQ, bG int32
	var nG, uj, aR, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, uk, gU int32
	var gV, nS, nT, nU, nV, nW, nX, nY, nZ, e6, e7, n0, gW, gX, cU, n1 int32
	var n2, n3, n4, n5, n6, n7, n8, n9, oa, ob, bH, bI, T, oc, e8, od int32
	var oe, gY, gZ, cV, g0, g1, g2, cW, of, og, oh, e9, fa, fb, fc, fd int32
	var fe, ff, fg, fh, fi, fj, fk, fl, g3, bJ, g4, oi, oj, ok, cX, ol int32
	var om, on, oo, op, oq, g5, or, g6, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, O, b4, b5, b6 int32
	var b7, os, ul, ot, fm, ou, ov, aS, ow, ox, oy, oz, oA, oB, fn, g7 int32
	var g8, g9, oC, oD, oE, oF, fo, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, oG, U, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, cY, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, oH, oI, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, oJ, oK, oL, oM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, oW int32
	var oX, oY, oZ, o0, o1, o2, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, a8, a9, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, fA, fB, fC, fD, fE, fF, o3, o4, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, o5, o6, d5, d6, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, fG, fH, fI, fJ, fK int32
	var fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, o7, o8, ek, el, em, en int32
	var eo, ep, eq, er, es, fV, et, eu, ev, ew, o9, ha, ex, ey, ez, eA int32
	var eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, pa, pb, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, pc, pd, pe, pf, pg, ph, pi int32
	var pj, pk, pl, pm, pn, bn, bo, bp, bq, br, bs, eL, po, pp, pq, pr int32
	var ps, pt, pu, pv, pw, px, py, pz int32
	var pA int64
	_, _ = r1, si
	pB = m.G0
	b = pB - 160
	m.G0 = b
	hb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < hb {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = hb + 1
b4:
	hc = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hc {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hc + 1
b5:
	hd = *(*int32)(unsafe.Add(a, uint32(l14)))
	if 1073741823 < hd {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l14))) = hd + 1
b6:
	he = *(*int32)(unsafe.Add(a, uint32(l15)))
	if 1073741823 < he {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l15))) = he + 1
b7:
	hf = *(*int32)(unsafe.Add(a, uint32(l32)))
	if 1073741823 < hf {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l32))) = hf + 1
b8:
	hg = *(*int32)(unsafe.Add(a, uint32(l33)))
	if 1073741823 < hg {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(l33))) = hg + 1
b9:
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[137])))
	pE = m.Env.PyDict_Pop(m, l36, pD, b)
	a = m.M
	if pE != 0 {
		goto ca
	}
	pF = m.G5
	hh = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < hh {
		goto P
	}
	pG = m.G5
	*(*int32)(unsafe.Add(a, uint32(pG))) = hh + 1
P:
	pO = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[138])))
	pQ = m.Env.PyDict_Pop(m, l36, pP, b)
	a = m.M
	if pQ != 0 {
		goto cb
	}
	pR = m.G5
	hB = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < hB {
		goto cc
	}
	pS = m.G5
	*(*int32)(unsafe.Add(a, uint32(pS))) = hB + 1
cc:
	pT = m.G5
	c = l32
	d = pT
r:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[141])))
	qm = m.Env.PyDict_Pop(m, l36, ql, b)
	a = m.M
	if qm != 0 {
		goto cd
	}
	qn = m.G5
	iq = *(*int32)(unsafe.Add(a, uint32(qn)))
	if 1073741823 < iq {
		goto ce
	}
	qo = m.G5
	*(*int32)(unsafe.Add(a, uint32(qo))) = iq + 1
ce:
	qp = m.G5
	e = l33
	f = qp
s:
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[142])))
	qS = m.Env.PyDict_Pop(m, l36, qR, b)
	a = m.M
	if qS != 0 {
		goto cf
	}
	qT = m.G5
	je = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 1073741823 < je {
		goto Q
	}
	qU = m.G5
	*(*int32)(unsafe.Add(a, uint32(qU))) = je + 1
Q:
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[143])))
	q8 = m.Env.PyDict_Pop(m, l36, q7, b)
	a = m.M
	if q8 != 0 {
		goto cg
	}
	q9 = m.G5
	jC = *(*int32)(unsafe.Add(a, uint32(q9)))
	if 1073741823 < jC {
		goto ch
	}
	ra = m.G5
	*(*int32)(unsafe.Add(a, uint32(ra))) = jC + 1
ch:
	rb = m.G5
	h = rb
	g = l15
f:
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[144])))
	rF = m.Env.PyDict_Pop(m, l36, rE, b)
	a = m.M
	if rF != 0 {
		goto ci
	}
	rG = m.G5
	kd = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < kd {
		goto R
	}
	rH = m.G5
	*(*int32)(unsafe.Add(a, uint32(rH))) = kd + 1
R:
	rS = *(*int32)(unsafe.Add(a, uint32(l36)+8))
	if rS == 0 {
		goto h
	}
	ky = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[103])))
	gt = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[139])))
	rU = *(*int32)(unsafe.Add(a, uint32(gt)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, rT, gt, rU)
	a = m.M
	if cD == 0 {
		goto cj
	}
	kz = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kz {
		l = cD
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kz + 1
	l = cD
S:
	kC = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[145])))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[146])))
	if kD < 1 {
		goto T
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(eZ)+16))
	if r0 != 16 {
		goto T
	}
	kE = m.G1
	kF = kD + -1
	*(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[146]))) = kF
	cE = *(*int32)(unsafe.Add(a, uint32(kE+834452+kF<<2)+2472))
	pA = 0
	*(*int64)(unsafe.Add(a, uint32(cE)+8)) = pA
	*(*int64)(unsafe.Add(a, uint32(cE))) = pA
	r1 = m.Env.PyObject_Init(m, cE, eZ)
	a = m.M
	m.Env.PyObject_GC_Track(m, cE)
	a = m.M
	aG = cE
ck:
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = l36
	kK = *(*int32)(unsafe.Add(a, uint32(l36)))
	if 1073741823 < kK {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l36))) = kK + 1
cl:
	r3 = m.G2
	cF = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[147])))
	r5 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[148])))
	r6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[149])))
	r7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[150])))
	r8 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[151])))
	F = Fn5252(m, r4, r3+2699, r5, aG, r6, r7, r8)
	a = m.M
	if F == 0 {
		cG = aG
		goto t
	}
	kL = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kL {
		goto U
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kM
	if kM != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+60)))
	sa = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+60)) = uint8(sa)
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = gu
	if r9 == gu {
		goto cm
	}
	sb = m.G1
	sc = m.G26
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	m.Env.PyErr_SetString(m, sd, sb+43162)
	a = m.M
	se = m.G5
	gZ = F
	cV = se
	g0 = gu
	g1 = 1487
V:
	g2 = 0
	cY = l4
	cZ = l5
	c0 = l14
	c1 = g
	c2 = c
	c3 = e
	c4 = g2
	c5 = gZ
	c6 = cV
	c7 = g2
	c8 = g0
	c9 = g2
	da = l
	db = cV
	dc = g1
	dd = cV
	de = h
	df = f
	dg = d
W:
	oH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < oH {
		b8 = cY
		b9 = cZ
		ca = c0
		cb = c1
		cc = c2
		cd = c3
		ce = c4
		cf = c6
		cg = c7
		ch = c8
		ci = c9
		cj = da
		ck = db
		cl = dc
		cm = dd
		cn = de
		co = df
		cp = dg
		goto i
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = oI
	if oI != 0 {
		b8 = cY
		b9 = cZ
		ca = c0
		cb = c1
		cc = c2
		cd = c3
		ce = c4
		cf = c6
		cg = c7
		ch = c8
		ci = c9
		cj = da
		ck = db
		cl = dc
		cm = dd
		cn = de
		co = df
		cp = dg
		goto i
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	b8 = cY
	b9 = cZ
	ca = c0
	cb = c1
	cc = c2
	cd = c3
	ce = c4
	cf = c6
	cg = c7
	ch = c8
	ci = c9
	cj = da
	ck = db
	cl = dc
	cm = dd
	cn = de
	co = df
	cp = dg
i:
	if cg == 0 {
		aT = b8
		aU = b9
		aV = ca
		aW = cb
		aX = cc
		aY = cd
		aZ = ce
		a0 = cf
		a1 = ch
		a2 = ci
		a3 = cj
		a4 = ck
		a5 = cl
		a6 = cm
		a7 = cn
		a8 = co
		a9 = cp
		goto g
	}
	dh = b8
	di = b9
	dj = ca
	dk = cb
	dl = cc
	dm = cd
	dn = ce
	do = cf
	dp = cg
	dq = ch
	dr = ci
	ds = cj
	dt = ck
	du = cl
	dv = cm
	dw = cn
	dx = co
	dy = cp
X:
	oJ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < oJ {
		aT = dh
		aU = di
		aV = dj
		aW = dk
		aX = dl
		aY = dm
		aZ = dn
		a0 = do
		a1 = dq
		a2 = dr
		a3 = ds
		a4 = dt
		a5 = du
		a6 = dv
		a7 = dw
		a8 = dx
		a9 = dy
		goto g
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = oK
	if oK != 0 {
		aT = dh
		aU = di
		aV = dj
		aW = dk
		aX = dl
		aY = dm
		aZ = dn
		a0 = do
		a1 = dq
		a2 = dr
		a3 = ds
		a4 = dt
		a5 = du
		a6 = dv
		a7 = dw
		a8 = dx
		a9 = dy
		goto g
	}
	oL = dh
	oM = di
	oN = dj
	oO = dk
	oP = dl
	oQ = dm
	oR = dn
	oS = do
	oT = dp
	oU = dq
	oV = dr
	oW = ds
	oX = dt
	oY = du
	oZ = dv
	o0 = dw
	o1 = dx
	o2 = dy
cn:
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
	aT = oL
	aU = oM
	aV = oN
	aW = oO
	aX = oP
	aY = oQ
	aZ = oR
	a0 = oS
	a1 = oU
	a2 = oV
	a3 = oW
	a4 = oX
	a5 = oY
	a6 = oZ
	a7 = o0
	a8 = o1
	a9 = o2
g:
	if a2 == 0 {
		dz = aT
		dA = aU
		dB = aV
		dC = aW
		dD = aX
		dE = aY
		dF = aZ
		dG = a0
		dH = a1
		dI = a3
		dJ = a4
		dK = a5
		dL = a6
		dM = a7
		dN = a8
		dO = a9
		goto u
	}
	fp = aT
	fq = aU
	fr = aV
	fs = aW
	ft = aX
	fu = aY
	fv = aZ
	fw = a0
	fx = a1
	fy = a2
	fz = a3
	fA = a4
	fB = a5
	fC = a6
	fD = a7
	fE = a8
	fF = a9
co:
	o3 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < o3 {
		dz = fp
		dA = fq
		dB = fr
		dC = fs
		dD = ft
		dE = fu
		dF = fv
		dG = fw
		dH = fx
		dI = fz
		dJ = fA
		dK = fB
		dL = fC
		dM = fD
		dN = fE
		dO = fF
		goto u
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = o4
	if o4 != 0 {
		dz = fp
		dA = fq
		dB = fr
		dC = fs
		dD = ft
		dE = fu
		dF = fv
		dG = fw
		dH = fx
		dI = fz
		dJ = fA
		dK = fB
		dL = fC
		dM = fD
		dN = fE
		dO = fF
		goto u
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
	dz = fp
	dA = fq
	dB = fr
	dC = fs
	dD = ft
	dE = fu
	dF = fv
	dG = fw
	dH = fx
	dI = fz
	dJ = fA
	dK = fB
	dL = fC
	dM = fD
	dN = fE
	dO = fF
u:
	if dI == 0 {
		d5 = dz
		d6 = dA
		d7 = dB
		d8 = dC
		d9 = dD
		ea = dE
		eb = dF
		ec = dG
		ed = dH
		ee = dJ
		ef = dK
		eg = dL
		eh = dM
		ei = dN
		ej = dO
		goto v
	}
	dP = dz
	dQ = dA
	dR = dB
	dS = dC
	dT = dD
	dU = dE
	dV = dF
	dW = dG
	dX = dH
	dY = dI
	dZ = dJ
	d0 = dK
	d1 = dL
	d2 = dM
	d3 = dN
	d4 = dO
Y:
	o5 = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < o5 {
		d5 = dP
		d6 = dQ
		d7 = dR
		d8 = dS
		d9 = dT
		ea = dU
		eb = dV
		ec = dW
		ed = dX
		ee = dZ
		ef = d0
		eg = d1
		eh = d2
		ei = d3
		ej = d4
		goto v
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = o6
	if o6 != 0 {
		d5 = dP
		d6 = dQ
		d7 = dR
		d8 = dS
		d9 = dT
		ea = dU
		eb = dV
		ec = dW
		ed = dX
		ee = dZ
		ef = d0
		eg = d1
		eh = d2
		ei = d3
		ej = d4
		goto v
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
	d5 = dP
	d6 = dQ
	d7 = dR
	d8 = dS
	d9 = dT
	ea = dU
	eb = dV
	ec = dW
	ed = dX
	ee = dZ
	ef = d0
	eg = d1
	eh = d2
	ei = d3
	ej = d4
v:
	if eb == 0 {
		ek = d5
		el = d6
		em = d7
		en = d8
		eo = d9
		ep = ea
		eq = ec
		er = ed
		es = ee
		fV = ef
		et = eg
		eu = eh
		ev = ei
		ew = ej
		goto w
	}
	fG = d5
	fH = d6
	fI = d7
	fJ = d8
	fK = d9
	fL = ea
	fM = eb
	fN = ec
	fO = ed
	fP = ee
	fQ = ef
	fR = eg
	fS = eh
	fT = ei
	fU = ej
cp:
	o7 = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < o7 {
		ek = fG
		el = fH
		em = fI
		en = fJ
		eo = fK
		ep = fL
		eq = fN
		er = fO
		es = fP
		fV = fQ
		et = fR
		eu = fS
		ev = fT
		ew = fU
		goto w
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = o8
	if o8 != 0 {
		ek = fG
		el = fH
		em = fI
		en = fJ
		eo = fK
		ep = fL
		eq = fN
		er = fO
		es = fP
		fV = fQ
		et = fR
		eu = fS
		ev = fT
		ew = fU
		goto w
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
	ek = fG
	el = fH
	em = fI
	en = fJ
	eo = fK
	ep = fL
	eq = fN
	er = fO
	es = fP
	fV = fQ
	et = fR
	eu = fS
	ev = fT
	ew = fU
w:
	o9 = m.G1
	Fn5078(m, o9+56303, fV, o9+1639)
	a = m.M
	ha = 0
	if eq == ha {
		ba = ek
		bb = el
		bc = em
		bd = en
		be = eo
		bf = ep
		bg = ha
		bh = er
		bi = es
		bj = et
		bk = eu
		bl = ev
		bm = ew
		goto x
	}
	ex = ek
	ey = el
	ez = em
	eA = en
	eB = eo
	eC = ep
	eD = eq
	eE = ha
	eF = er
	eG = es
	eH = et
	eI = eu
	eJ = ev
	eK = ew
Z:
	pa = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < pa {
		ba = ex
		bb = ey
		bc = ez
		bd = eA
		be = eB
		bf = eC
		bg = eE
		bh = eF
		bi = eG
		bj = eH
		bk = eI
		bl = eJ
		bm = eK
		goto x
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = pb
	if pb != 0 {
		ba = ex
		bb = ey
		bc = ez
		bd = eA
		be = eB
		bf = eC
		bg = eE
		bh = eF
		bi = eG
		bj = eH
		bk = eI
		bl = eJ
		bm = eK
		goto x
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	ba = ex
	bb = ey
	bc = ez
	bd = eA
	be = eB
	bf = eC
	bg = eE
	bh = eF
	bi = eG
	bj = eH
	bk = eI
	bl = eJ
	bm = eK
x:
	if bm == 0 {
		goto y
	}
	pc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pc {
		goto y
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pd
	if pd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
y:
	if bl == 0 {
		goto z
	}
	pe = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pe {
		goto z
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pf
	if pf != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
z:
	if bi == 0 {
		goto A
	}
	pg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < pg {
		goto A
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ph
	if ph != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
A:
	if bk == 0 {
		goto B
	}
	pi = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < pi {
		goto B
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = pj
	if pj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
B:
	if bj == 0 {
		goto C
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < pk {
		goto C
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = pl
	if pl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
C:
	if bh == 0 {
		bn = ba
		bo = bb
		bp = bc
		bq = bd
		br = be
		bs = bf
		eL = bg
		goto j
	}
	pm = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < pm {
		bn = ba
		bo = bb
		bp = bc
		bq = bd
		br = be
		bs = bf
		eL = bg
		goto j
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = pn
	if pn != 0 {
		bn = ba
		bo = bb
		bp = bc
		bq = bd
		br = be
		bs = bf
		eL = bg
		goto j
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	bn = ba
	bo = bb
	bp = bc
	bq = bd
	br = be
	bs = bf
	eL = bg
j:
	po = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < po {
		goto aa
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = pp
	if pp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
aa:
	pq = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pq {
		goto ab
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = pr
	if pr != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ab:
	ps = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ps {
		goto ac
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = pt
	if pt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ac:
	pu = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pu {
		goto ad
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pv
	if pv != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ad:
	pw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < pw {
		goto ae
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = px
	if px != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ae:
	py = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < py {
		goto af
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = pz
	if pz != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
af:
	m.G0 = b + 160
	return eL
b:
	if ab == 0 {
		b8 = U
		b9 = V
		ca = W
		cb = X
		cc = Y
		cd = Z
		ce = aa
		cf = ac
		cg = ad
		ch = ae
		ci = af
		cj = ag
		ck = ah
		cl = ai
		cm = aj
		cn = ak
		co = al
		cp = am
		goto i
	}
	cY = U
	cZ = V
	c0 = W
	c1 = X
	c2 = Y
	c3 = Z
	c4 = aa
	c5 = ab
	c6 = ac
	c7 = ad
	c8 = ae
	c9 = af
	da = ag
	db = ah
	dc = ai
	dd = aj
	de = ak
	df = al
	dg = am
	goto W
a:
	oG = m.G1
	Fn5078(m, oG+56303, u, oG+1639)
	a = m.M
	ex = o
	ey = p
	ez = q
	eA = r
	eB = s
	eC = t
	eD = v
	eE = 0
	eF = w
	eG = x
	eH = y
	eI = z
	eJ = A
	eK = B
	goto Z
ag:
	fo = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = l32
	t = l33
	u = oC
	v = oD
	w = oE
	x = fo
	y = oF
	z = fo
	A = fo
	B = fo
	goto a
D:
	oC = g7
	oD = g8
	oE = g9
	oF = 0
	goto ag
ah:
	fn = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = ox
	t = l33
	u = oy
	v = oz
	w = oA
	x = fn
	y = fn
	z = fn
	A = fn
	B = oB
	goto a
ai:
	ox = l32
	oy = 1441
	oz = ow
	oA = hC
	oB = j
	goto ah
aj:
	aS = 0
	fp = l4
	fq = l5
	fr = l14
	fs = l15
	ft = l32
	fu = l33
	fv = aS
	fw = ov
	fx = aS
	fy = C
	fz = aS
	fA = aS
	fB = 1443
	fC = aS
	fD = aS
	fE = aS
	fF = j
	goto co
k:
	os = *(*int32)(unsafe.Add(a, uint32(b1)))
	ul = m.G5
	if os <= 1073741823 {
		goto cq
	}
	aT = l4
	aU = bW
	aV = bX
	aW = bY
	aX = bZ
	aY = b0
	aZ = 0
	a0 = ul
	a1 = 0
	a2 = b2
	a3 = b3
	a4 = O
	a5 = b4
	a6 = O
	a7 = b5
	a8 = b6
	a9 = b7
	goto g
d:
	bW = bK
	bX = bL
	bY = bM
	bZ = bN
	b0 = bO
	b1 = bP
	b2 = bQ
	b3 = 0
	O = bR
	b4 = bS
	b5 = bT
	b6 = bU
	b7 = bV
	goto k
ak:
	g6 = 0
	bK = l5
	bL = l14
	bM = l15
	bN = l32
	bO = l33
	bP = l32
	bQ = g6
	bR = g6
	bS = h8
	bT = g6
	bU = or
	bV = j
	goto d
al:
	or = 0
	goto ak
am:
	g5 = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = c
	t = om
	u = on
	v = oo
	w = op
	x = g5
	y = g5
	z = g5
	A = oq
	B = d
	goto a
an:
	om = l33
	on = 1451
	oo = ol
	op = ir
	oq = k
	goto am
ao:
	cX = 0
	dP = l4
	dQ = l5
	dR = l14
	dS = l15
	dT = c
	dU = l33
	dV = cX
	dW = ok
	dX = cX
	dY = D
	dZ = cX
	d0 = 1453
	d1 = cX
	d2 = cX
	d3 = k
	d4 = d
	goto Y
ap:
	oj = 0
	bK = l5
	bL = l14
	bM = l15
	bN = c
	bO = l33
	bP = l33
	bQ = oj
	bR = oi
	bS = iX
	bT = oj
	bU = k
	bV = d
	goto d
aq:
	oi = 0
	goto ap
ar:
	o = l4
	p = l5
	q = l14
	r = l15
	s = c
	t = e
	u = 1471
	v = g4
	w = jE
	x = g4
	y = 0
	z = aA
	A = f
	B = d
	goto a
as:
	bJ = 0
	cY = l4
	cZ = l5
	c0 = l14
	c1 = l15
	c2 = c
	c3 = e
	c4 = bJ
	c5 = E
	c6 = g3
	c7 = bJ
	c8 = bJ
	c9 = bJ
	da = bJ
	db = g3
	dc = 1473
	dd = bJ
	de = aA
	df = f
	dg = d
	goto W
l:
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
	o = l4
	p = l5
	q = fb
	r = fc
	s = fd
	t = fe
	u = ff
	v = fg
	w = 0
	x = fh
	y = fi
	z = fj
	A = fk
	B = fl
	goto a
ca:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == 0 {
		hi = m.G1
		Fn5078(m, hi+56303, 1435, hi+1639)
		a = m.M
		bn = l4
		bo = l5
		bp = l14
		bq = l15
		br = l32
		bs = l33
		eL = 0
		goto j
	}
	pH = m.G5
	if an == pH {
		goto P
	}
	hj = 1437
	pI = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[105])))
	P = Fn5052(m, pJ)
	a = m.M
	if P == 0 {
		g7 = hj
		g8 = an
		g9 = 0
		goto D
	}
	pK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	pL = m.G22
	if pK == pL {
		goto cr
	}
	eM = 0
	bt = P
	ho = b + 4
	hp = -2147483647
cs:
	*(*int32)(unsafe.Add(a, uint32(b))) = eM
	fY = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pN
	ao = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[115])))
	if ao == 0 {
		hw = eM
		hx = bt
		goto ct
	}
	hq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hq {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = hq + 1
cu:
	cq = m.Env.PyObject_Vectorcall(m, bt, ho, hp, ao)
	a = m.M
	Fn5034(m, eM)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hr {
		goto at
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hs
	if hs != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
at:
	ht = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ht {
		goto au
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hu
	if hu != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
au:
	if cq != 0 {
		goto cv
	}
	hv = 0
	hw = hv
	hx = hv
ct:
	I = 0
	U = l4
	V = l5
	W = l14
	X = l15
	Y = l32
	Z = l33
	aa = I
	ab = hw
	ac = an
	ad = hx
	ae = I
	af = I
	ag = I
	ah = I
	ai = 1437
	aj = I
	ak = I
	al = I
	am = I
	goto b
cr:
	fW = *(*int32)(unsafe.Add(a, uint32(P)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < hk {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = hk + 1
cw:
	hl = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < hl {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = hl + 1
cx:
	hm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < hm {
		goto av
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hn
	if hn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
av:
	eM = fX
	bt = fW
	ho = b
	hp = 2
	goto cs
cv:
	fZ = 0
	Fn5112(m, cq, fZ, fZ)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < hy {
		g7 = hj
		g8 = an
		g9 = fZ
		goto D
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = hz
	ap = 0
	hA = 1437
	if hz == ap {
		fa = cq
		fb = l14
		fc = l15
		fd = l32
		fe = l33
		ff = hA
		fg = an
		fh = ap
		fi = ap
		fj = ap
		fk = ap
		fl = ap
		goto l
	}
	oC = hA
	oD = an
	oE = 0
	oF = ap
	goto ag
cb:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	pU = m.G5
	hC = 0
	if j == 0 {
		g7 = 1439
		g8 = pU
		g9 = hC
		goto D
	}
	hD = m.G5
	if j == hD {
		c = l32
		d = hD
		goto r
	}
	hE = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[103])))
	f0 = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[139])))
	pW = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, pV, f0, pW)
	a = m.M
	if cr == 0 {
		goto cy
	}
	hF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hF {
		C = cr
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hF + 1
	C = cr
aw:
	hI = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[103])))
	f1 = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[140])))
	p3 = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, p2, f1, p3)
	a = m.M
	if cs == 0 {
		goto cz
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hJ {
		aq = cs
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hJ + 1
	aq = cs
ax:
	p9 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	qa = m.G22
	if p9 == qa {
		goto cA
	}
	hQ = -2147483646
	ar = 0
	hR = b | 4
	bu = C
cB:
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	f4 = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qb
	qc = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qc
	as = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[156])))
	if as == 0 {
		h1 = aq
		h2 = ar
		h3 = bu
		goto cC
	}
	hS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hS {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = hS + 1
cD:
	eN = m.Env.PyObject_Vectorcall(m, bu, hR, hQ, as)
	a = m.M
	if ar == 0 {
		goto E
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hT {
		goto E
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hU
	if hU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
E:
	hV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hV {
		goto ay
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hW
	if hW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ay:
	hX = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hX {
		goto az
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hY
	if hY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
az:
	hZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hZ {
		goto aA
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h0
	if h0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aA:
	if eN != 0 {
		goto cE
	}
	f5 = 0
	h1 = f5
	h2 = f5
	h3 = f5
cC:
	qd = m.G5
	at = 0
	U = l4
	V = l5
	W = l14
	X = l15
	Y = l32
	Z = l33
	aa = at
	ab = h1
	ac = qd
	ad = h2
	ae = at
	af = h3
	ag = at
	ah = at
	ai = 1441
	aj = at
	ak = at
	al = at
	am = j
	goto b
cy:
	hG = m.Env.PyErr_Occurred(m)
	a = m.M
	if hG == 0 {
		goto cF
	}
	pX = m.G17
	pY = *(*int32)(unsafe.Add(a, uint32(pX)))
	pZ = m.G5
	p0 = m.Env.PyErr_GivenExceptionMatches(m, hG, pY)
	a = m.M
	if p0 == 0 {
		ow = pZ
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cF:
	p1 = m.G5
	hH = Fn5081(m, f0)
	a = m.M
	if hH == 0 {
		ow = p1
		goto ai
	}
	C = hH
	goto aw
cz:
	hK = m.Env.PyErr_Occurred(m)
	a = m.M
	if hK == 0 {
		goto cG
	}
	p4 = m.G17
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = m.G5
	p7 = m.Env.PyErr_GivenExceptionMatches(m, hK, p5)
	a = m.M
	if p7 == 0 {
		ov = p6
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cG:
	p8 = m.G5
	hL = Fn5081(m, f1)
	a = m.M
	if hL == 0 {
		ov = p8
		goto aj
	}
	aq = hL
	goto ax
cA:
	f2 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < hM {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = hM + 1
cH:
	hN = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < hN {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = hN + 1
cI:
	hO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hO {
		goto aB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hP
	if hP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aB:
	hQ = 3
	ar = f3
	hR = b
	bu = f2
	goto cB
cE:
	h4 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < h4 {
		goto aC
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = h5
	if h5 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
aC:
	h6 = *(*int32)(unsafe.Add(a, uint32(l32)))
	if 1073741823 < h6 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(l32))) = h6 + 1
cJ:
	h7 = 0
	h8 = 1446
	qe = m.G5
	h9 = Fn5254(m, l32, qe)
	a = m.M
	if h9 < h7 {
		or = h7
		goto ak
	}
	if h9 != 0 {
		ik = 0
		goto aD
	}
	ia = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[103])))
	f6 = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[157])))
	qg = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, qf, f6, qg)
	a = m.M
	if ct == 0 {
		goto cK
	}
	ib = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ib {
		au = ct
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = ib + 1
	au = ct
aE:
	ie = 0
	ig = Fn5254(m, l32, au)
	a = m.M
	if ie <= ig {
		goto cL
	}
	ih = 0
	bK = l5
	bL = l14
	bM = l15
	bN = l32
	bO = l33
	bP = l32
	bQ = au
	bR = ih
	bS = h8
	bT = ih
	bU = ie
	bV = j
	goto d
aD:
	il = *(*int32)(unsafe.Add(a, uint32(l32)))
	if 1073741823 < il {
		goto aF
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(l32))) = im
	if im != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l32)
	a = m.M
aF:
	if ik != 0 {
		c = l32
		d = j
		goto r
	}
	in = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < in {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = in + 1
cM:
	io = *(*int32)(unsafe.Add(a, uint32(l32)))
	if 1073741823 < io {
		goto aG
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(l32))) = ip
	if ip != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l32)
	a = m.M
aG:
	c = j
	d = j
	goto r
cK:
	ic = m.Env.PyErr_Occurred(m)
	a = m.M
	if ic == 0 {
		goto cN
	}
	qh = m.G17
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_GivenExceptionMatches(m, ic, qi)
	a = m.M
	if qj == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	id = Fn5081(m, f6)
	a = m.M
	if id == 0 {
		goto al
	}
	au = id
	goto aE
cL:
	ii = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ii {
		goto aH
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ij
	if ij != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aH:
	ik = base.B2i32(ig == 0)
	goto aD
cd:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	qq = m.G5
	ir = 0
	if k == 0 {
		ox = c
		oy = 1449
		oz = qq
		oA = ir
		oB = d
		goto ah
	}
	is = m.G5
	if k == is {
		e = l33
		f = is
		goto s
	}
	it = m.G1
	qr = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[103])))
	f7 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[139])))
	qs = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	cu = m.Env.X_PyDict_GetItem_KnownHash(m, qr, f7, qs)
	a = m.M
	if cu == 0 {
		goto cO
	}
	iu = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < iu {
		D = cu
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = iu + 1
	D = cu
aI:
	ix = m.G1
	qy = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[103])))
	f8 = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[140])))
	qz = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, qy, f8, qz)
	a = m.M
	if cv == 0 {
		goto cP
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < iy {
		av = cv
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = iy + 1
	av = cv
aJ:
	qF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	qG = m.G22
	if qF == qG {
		goto cQ
	}
	iF = -2147483646
	iG = b | 4
	aw = 0
	bv = D
cR:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	gb = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = qH
	qI = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = qI
	ax = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[156])))
	if ax == 0 {
		iQ = av
		iR = aw
		iS = bv
		goto cS
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iH {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = iH + 1
cT:
	eO = m.Env.PyObject_Vectorcall(m, bv, iG, iF, ax)
	a = m.M
	if aw == 0 {
		goto F
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iI {
		goto F
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iJ
	if iJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
F:
	iK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iK {
		goto aK
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iL
	if iL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aK:
	iM = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < iM {
		goto aL
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = iN
	if iN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	iO = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iO {
		goto aM
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iP
	if iP != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aM:
	if eO != 0 {
		goto cU
	}
	gc = 0
	iQ = gc
	iR = gc
	iS = gc
cS:
	qJ = m.G5
	bw = 0
	U = l4
	V = l5
	W = l14
	X = l15
	Y = c
	Z = l33
	aa = bw
	ab = iQ
	ac = qJ
	ad = bw
	ae = bw
	af = iR
	ag = iS
	ah = bw
	ai = 1451
	aj = bw
	ak = bw
	al = k
	am = d
	goto b
cO:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv == 0 {
		goto cV
	}
	qt = m.G17
	qu = *(*int32)(unsafe.Add(a, uint32(qt)))
	qv = m.G5
	qw = m.Env.PyErr_GivenExceptionMatches(m, iv, qu)
	a = m.M
	if qw == 0 {
		ol = qv
		goto an
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cV:
	qx = m.G5
	iw = Fn5081(m, f7)
	a = m.M
	if iw == 0 {
		ol = qx
		goto an
	}
	D = iw
	goto aI
cP:
	iz = m.Env.PyErr_Occurred(m)
	a = m.M
	if iz == 0 {
		goto cW
	}
	qA = m.G17
	qB = *(*int32)(unsafe.Add(a, uint32(qA)))
	qC = m.G5
	qD = m.Env.PyErr_GivenExceptionMatches(m, iz, qB)
	a = m.M
	if qD == 0 {
		ok = qC
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cW:
	qE = m.G5
	iA = Fn5081(m, f8)
	a = m.M
	if iA == 0 {
		ok = qE
		goto ao
	}
	av = iA
	goto aJ
cQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(D)+12))
	iB = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < iB {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = iB + 1
cX:
	iC = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < iC {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = iC + 1
cY:
	iD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < iD {
		goto aN
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = iE
	if iE != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aN:
	iF = 3
	iG = b
	aw = ga
	bv = f9
	goto cR
cU:
	iT = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < iT {
		goto aO
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = iU
	if iU != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
aO:
	iV = *(*int32)(unsafe.Add(a, uint32(l33)))
	if 1073741823 < iV {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(l33))) = iV + 1
cZ:
	iW = 0
	iX = 1456
	qK = m.G5
	iY = Fn5254(m, l33, qK)
	a = m.M
	if iY < iW {
		oi = iW
		goto ap
	}
	if iY != 0 {
		i8 = 0
		goto aP
	}
	iZ = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[103])))
	gd = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[157])))
	qM = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, qL, gd, qM)
	a = m.M
	if cw == 0 {
		goto c0
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < i0 {
		ay = cw
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = i0 + 1
	ay = cw
aQ:
	i3 = 0
	i4 = Fn5254(m, l33, ay)
	a = m.M
	if i3 <= i4 {
		goto c1
	}
	i5 = 0
	bW = l5
	bX = l14
	bY = l15
	bZ = c
	b0 = l33
	b1 = l33
	b2 = i5
	b3 = ay
	O = i3
	b4 = iX
	b5 = i5
	b6 = k
	b7 = d
	goto k
aP:
	i9 = *(*int32)(unsafe.Add(a, uint32(l33)))
	if 1073741823 < i9 {
		goto aR
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(l33))) = ja
	if ja != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, l33)
	a = m.M
aR:
	if i8 != 0 {
		e = l33
		f = k
		goto s
	}
	jb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < jb {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = jb + 1
c2:
	jc = *(*int32)(unsafe.Add(a, uint32(l33)))
	if 1073741823 < jc {
		goto aS
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(l33))) = jd
	if jd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, l33)
	a = m.M
aS:
	e = k
	f = k
	goto s
c0:
	i1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i1 == 0 {
		goto c3
	}
	qN = m.G17
	qO = *(*int32)(unsafe.Add(a, uint32(qN)))
	qP = m.Env.PyErr_GivenExceptionMatches(m, i1, qO)
	a = m.M
	if qP == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	i2 = Fn5081(m, gd)
	a = m.M
	if i2 == 0 {
		goto aq
	}
	ay = i2
	goto aQ
c1:
	i6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < i6 {
		goto aT
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = i7
	if i7 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aT:
	i8 = base.B2i32(i4 == 0)
	goto aP
cf:
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	qV = m.G5
	jf = 0
	if bx == 0 {
		om = e
		on = 1459
		oo = qV
		op = jf
		oq = f
		goto am
	}
	qW = m.G5
	if bx == qW {
		goto Q
	}
	qX = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[105])))
	qZ = m.G5
	Q = Fn5052(m, qY)
	a = m.M
	if Q == 0 {
		jz = qZ
		jA = jf
		goto aU
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	q1 = m.G22
	if q0 == q1 {
		goto c4
	}
	by = Q
	jk = b + 4
	jl = -2147483647
	eP = 0
c5:
	*(*int32)(unsafe.Add(a, uint32(b))) = eP
	gg = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q2
	q3 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q3
	az = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[115])))
	if az == 0 {
		js = by
		jt = eP
		goto c6
	}
	jm = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jm {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = jm + 1
c7:
	cx = m.Env.PyObject_Vectorcall(m, by, jk, jl, az)
	a = m.M
	Fn5034(m, eP)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jn {
		goto aV
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jo
	if jo != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aV:
	jp = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jp {
		goto aW
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = jq
	if jq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aW:
	if cx != 0 {
		goto c8
	}
	jr = 0
	js = jr
	jt = jr
c6:
	q4 = m.G5
	cy = 0
	b8 = l4
	b9 = l5
	ca = l14
	cb = l15
	cc = c
	cd = e
	ce = cy
	cf = q4
	cg = js
	ch = cy
	ci = cy
	cj = jt
	ck = bx
	cl = 1461
	cm = cy
	cn = cy
	co = f
	cp = d
	goto i
aU:
	jB = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = c
	t = e
	u = 1461
	v = jz
	w = jA
	x = bx
	y = jB
	z = jB
	A = f
	B = d
	goto a
c4:
	ge = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < jg {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(gf))) = jg + 1
c9:
	jh = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < jh {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(ge))) = jh + 1
da:
	ji = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ji {
		goto aX
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = jj
	if jj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aX:
	by = ge
	jk = b
	jl = 2
	eP = gf
	goto c5
c8:
	gh = 0
	Fn5112(m, cx, gh, gh)
	a = m.M
	ju = *(*int32)(unsafe.Add(a, uint32(cx)))
	q5 = m.G5
	if 1073741823 < ju {
		jz = q5
		jA = gh
		goto aU
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = jv
	jw = m.G5
	eQ = 0
	jx = 1461
	if jv == eQ {
		fa = cx
		fb = l14
		fc = l15
		fd = c
		fe = e
		ff = jx
		fg = jw
		fh = bx
		fi = eQ
		fj = eQ
		fk = f
		fl = d
		goto l
	}
	jy = 0
	o = l4
	p = l5
	q = l14
	r = l15
	s = c
	t = e
	u = jx
	v = jw
	w = jy
	x = bx
	y = eQ
	z = jy
	A = f
	B = d
	goto a
cg:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	jD = m.G5
	jE = 0
	if aA == 0 {
		jF = 0
		o = l4
		p = l5
		q = l14
		r = l15
		s = c
		t = e
		u = 1469
		v = jD
		w = jE
		x = jD
		y = jF
		z = jF
		A = f
		B = d
		goto a
	}
	jG = m.G5
	if aA == jG {
		h = jG
		g = l15
		goto f
	}
	jH = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[103])))
	gi = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[139])))
	rd = *(*int32)(unsafe.Add(a, uint32(gi)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, rc, gi, rd)
	a = m.M
	if cz == 0 {
		goto db
	}
	jI = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jI {
		E = cz
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = jI + 1
	E = cz
aY:
	jL = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[103])))
	gj = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[140])))
	rk = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	cA = m.Env.X_PyDict_GetItem_KnownHash(m, rj, gj, rk)
	a = m.M
	if cA == 0 {
		goto dc
	}
	jM = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jM {
		aB = cA
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jM + 1
	aB = cA
aZ:
	rq = *(*int32)(unsafe.Add(a, uint32(E)+4))
	rr = m.G22
	if rq == rr {
		goto dd
	}
	bz = E
	jT = -2147483646
	aC = 0
	jU = b | 4
de:
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	gm = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = rt
	aD = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[156])))
	if aD == 0 {
		j4 = bz
		j5 = aC
		j6 = aB
		goto df
	}
	jV = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jV {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = jV + 1
dg:
	eR = m.Env.PyObject_Vectorcall(m, bz, jU, jT, aD)
	a = m.M
	if aC == 0 {
		goto G
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jW {
		goto G
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jX
	if jX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
G:
	jY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < jY {
		goto a0
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = jZ
	if jZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a0:
	j0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < j0 {
		goto a1
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = j1
	if j1 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	j2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < j2 {
		goto a2
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = j3
	if j3 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a2:
	if eR != 0 {
		goto dh
	}
	gn = 0
	j4 = gn
	j5 = gn
	j6 = gn
df:
	eS = 0
	j7 = m.G5
	U = l4
	V = l5
	W = l14
	X = l15
	Y = c
	Z = e
	aa = eS
	ab = j4
	ac = j7
	ad = j5
	ae = eS
	af = eS
	ag = j6
	ah = j7
	ai = 1471
	aj = eS
	ak = aA
	al = f
	am = d
	goto b
db:
	jJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jJ == 0 {
		goto di
	}
	re = m.G17
	rf = *(*int32)(unsafe.Add(a, uint32(re)))
	rg = m.G5
	rh = m.Env.PyErr_GivenExceptionMatches(m, jJ, rf)
	a = m.M
	if rh == 0 {
		g4 = rg
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
di:
	ri = m.G5
	jK = Fn5081(m, gi)
	a = m.M
	if jK == 0 {
		g4 = ri
		goto ar
	}
	E = jK
	goto aY
dc:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN == 0 {
		goto dj
	}
	rl = m.G17
	rm = *(*int32)(unsafe.Add(a, uint32(rl)))
	rn = m.G5
	ro = m.Env.PyErr_GivenExceptionMatches(m, jN, rm)
	a = m.M
	if ro == 0 {
		g3 = rn
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	rp = m.G5
	jO = Fn5081(m, gj)
	a = m.M
	if jO == 0 {
		g3 = rp
		goto as
	}
	aB = jO
	goto aZ
dd:
	gk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < jP {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = jP + 1
dk:
	jQ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < jQ {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = jQ + 1
dl:
	jR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jR {
		goto a3
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jS
	if jS != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a3:
	bz = gk
	jT = 3
	aC = gl
	jU = b
	goto de
dh:
	j8 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < j8 {
		goto a4
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = j9
	if j9 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
a4:
	ru = m.G11
	if aA != ru {
		h = aA
		g = l15
		goto f
	}
	rv = m.G12
	ka = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < ka {
		goto dm
	}
	rw = m.G12
	*(*int32)(unsafe.Add(a, uint32(rw))) = ka + 1
dm:
	kb = *(*int32)(unsafe.Add(a, uint32(l15)))
	rx = m.G12
	ry = m.G11
	if 1073741823 < kb {
		h = ry
		g = rx
		goto f
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(l15))) = kc
	rz = m.G12
	rA = m.G11
	if kc != 0 {
		h = rA
		g = rz
		goto f
	}
	m.Env.X_Py_Dealloc(m, l15)
	a = m.M
	rB = m.G12
	rC = m.G11
	h = rC
	g = rB
	goto f
ci:
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	rI = m.G5
	ke = 0
	if aE != 0 {
		goto dn
	}
	eW = 1479
	eX = ke
	cC = rI
	eY = 0
H:
	o = l4
	p = l5
	q = l14
	r = g
	s = c
	t = e
	u = eW
	v = cC
	w = eX
	x = cC
	y = eY
	z = h
	A = f
	B = d
	goto a
dn:
	rJ = m.G5
	if aE == rJ {
		goto R
	}
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[105])))
	rM = m.G5
	kf = 1481
	R = Fn5052(m, rL)
	a = m.M
	if R == 0 {
		eW = kf
		eX = ke
		cC = rM
		eY = aE
		goto H
	}
	rN = *(*int32)(unsafe.Add(a, uint32(R)+4))
	rO = m.G22
	if rN == rO {
		goto do
	}
	eT = 0
	kk = b + 4
	kl = -2147483647
	bA = R
dp:
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	gr = m.G1
	rP = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = rP
	rQ = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = rQ
	aF = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[115])))
	if aF == 0 {
		ks = eT
		kt = bA
		goto dq
	}
	km = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < km {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = km + 1
dr:
	cB = m.Env.PyObject_Vectorcall(m, bA, kk, kl, aF)
	a = m.M
	Fn5034(m, eT)
	a = m.M
	kn = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kn {
		goto a5
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ko
	if ko != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a5:
	kp = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < kp {
		goto a6
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = kq
	if kq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a6:
	if cB != 0 {
		goto ds
	}
	kr = 0
	ks = kr
	kt = kr
dq:
	eU = 0
	ku = m.G5
	U = l4
	V = l5
	W = l14
	X = g
	Y = c
	Z = e
	aa = eU
	ab = ks
	ac = ku
	ad = eU
	ae = eU
	af = kt
	ag = eU
	ah = ku
	ai = 1481
	aj = aE
	ak = h
	al = f
	am = d
	goto b
do:
	gp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < kg {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(gq))) = kg + 1
dt:
	kh = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < kh {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(gp))) = kh + 1
du:
	ki = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ki {
		goto a7
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kj
	if kj != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a7:
	eT = gq
	kk = b
	kl = 2
	bA = gp
	goto dp
ds:
	eV = 0
	Fn5112(m, cB, eV, eV)
	a = m.M
	kv = *(*int32)(unsafe.Add(a, uint32(cB)))
	rR = m.G5
	if 1073741823 < kv {
		eW = kf
		eX = eV
		cC = rR
		eY = aE
		goto H
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kw
	kx = 1481
	gs = m.G5
	if kw == 0 {
		fa = cB
		fb = l14
		fc = g
		fd = c
		fe = e
		ff = kx
		fg = gs
		fh = gs
		fi = aE
		fj = h
		fk = f
		fl = d
		goto l
	}
	eW = kx
	eX = eV
	cC = gs
	eY = aE
	goto H
a8:
	o = l4
	p = l5
	q = l14
	r = g
	s = c
	t = e
	u = og
	v = e9
	w = oh
	x = e9
	y = e9
	z = h
	A = f
	B = d
	goto a
a9:
	og = 1484
	oh = 0
	e9 = of
	goto a8
I:
	dP = l4
	dQ = l5
	dR = l14
	dS = g
	dT = c
	dU = e
	dV = 0
	dW = cW
	dX = 0
	dY = l
	dZ = cW
	d0 = kN
	d1 = cW
	d2 = h
	d3 = f
	d4 = d
	goto Y
ba:
	gY = 0
	dh = l4
	di = l5
	dj = l14
	dk = g
	dl = c
	dm = e
	dn = gY
	do = e8
	dp = od
	dq = gY
	dr = gY
	ds = l
	dt = e8
	du = oe
	dv = e8
	dw = h
	dx = f
	dy = d
	goto X
bb:
	e8 = oc
	od = aH
	oe = 1488
	goto ba
m:
	sN = m.G12
	if l4 == sN {
		goto bc
	}
	sO = m.G11
	if l4 == sO {
		goto bc
	}
	sP = m.G5
	if l4 != sP {
		goto dv
	}
bc:
	sQ = m.G12
	lK = base.B2i32(l4 == sQ)
dw:
	if lK == 0 {
		goto c
	}
	lL = m.G1
	sS = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[103])))
	gC = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[157])))
	sT = *(*int32)(unsafe.Add(a, uint32(gC)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, sS, gC, sT)
	a = m.M
	if cK == 0 {
		goto dx
	}
	lM = *(*int32)(unsafe.Add(a, uint32(cK)))
	if lM < 1073741824 {
		goto dy
	}
	if l4 != cK {
		goto J
	}
c:
	mk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < mk {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = mk + 1
dz:
	ml = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[103])))
	gH = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[157])))
	tp = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	cP = m.Env.X_PyDict_GetItem_KnownHash(m, to, gH, tp)
	a = m.M
	if cP == 0 {
		goto dA
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mm {
		aL = cP
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = mm + 1
	aL = cP
bd:
	mp = 0
	mq = Fn5254(m, l5, aL)
	a = m.M
	mr = 1501
	tv = m.G5
	if mp <= mq {
		goto dB
	}
	bW = l5
	bX = i
	bY = g
	bZ = c
	b0 = e
	b1 = l5
	b2 = mp
	b3 = aL
	O = tv
	b4 = mr
	b5 = h
	b6 = f
	b7 = d
	goto k
n:
	lF = *(*int32)(unsafe.Add(a, uint32(l36)))
	if 1073741823 < lF {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(l36))) = lF + 1
dC:
	lG = *(*int32)(unsafe.Add(a, uint32(l14)))
	if 1073741823 < lG {
		i = l36
		goto m
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(l14))) = lH
	if lH != 0 {
		i = l36
		goto m
	}
	m.Env.X_Py_Dealloc(m, l14)
	a = m.M
	i = l36
	goto m
be:
	og = 1491
	oh = lD
	e9 = lE
	goto a8
bf:
	lD = 0
	lE = lC
	goto be
h:
	i = l14
	goto m
cj:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA == 0 {
		goto dD
	}
	rV = m.G17
	rW = *(*int32)(unsafe.Add(a, uint32(rV)))
	rX = m.G5
	rY = m.Env.PyErr_GivenExceptionMatches(m, kA, rW)
	a = m.M
	if rY == 0 {
		of = rX
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	rZ = m.G5
	kB = Fn5081(m, gt)
	a = m.M
	if kB == 0 {
		of = rZ
		goto a9
	}
	l = kB
	goto S
cm:
	kR = m.G5
	si = Fn5094(m, F, kR, b)
	a = m.M
	kS = 0
	*(*uint8)(unsafe.Add(a, uint32(F)+60)) = uint8(kS)
	bB = *(*int32)(unsafe.Add(a, uint32(b)))
	if bB != 0 {
		goto dE
	}
	gZ = F
	cV = kR
	g0 = kS
	g1 = 1487
	goto V
t:
	kN = 1487
	kO = m.G1
	Fn5078(m, kO+27652, kN, kO+1639)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(cG)))
	sf = m.G5
	if 1073741823 < kP {
		cW = sf
		goto I
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kQ
	sg = m.G5
	if kQ != 0 {
		cW = sg
		goto I
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	sh = m.G5
	cW = sh
	goto I
T:
	r2 = *(*int32)(unsafe.Add(a, uint32(eZ)+152))
	kG = m.T0[r2].(func(*base.Module, int32, int32) int32)(m, eZ, 0)
	a = m.M
	if kG != 0 {
		aG = kG
		goto ck
	}
	kH = m.G5
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < kI {
		cG = kH
		goto t
	}
	kJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kI + 1
	cG = kJ
	goto t
dE:
	kT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < kT {
		goto bg
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = kU
	if kU != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bg:
	sj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[162])))
	sl = m.G5
	S = m.Env.PyUnicode_Join(m, sk, bB)
	a = m.M
	if S == 0 {
		e8 = sl
		od = bB
		oe = 1487
		goto ba
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < kV {
		goto bh
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = kW
	if kW != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bh:
	kX = m.G1
	sm = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sm
	sn = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sn
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	kY = *(*int32)(unsafe.Add(a, uint32(S)+16))
	so = *(*int32)(unsafe.Add(a, uint32(S)+8))
	sp = m.G5
	aH = Fn5269(m, b+148, so+123, kY<<25>>31+int32(uint32(kY)>>2)&7)
	a = m.M
	if aH == 0 {
		gZ = S
		cV = sp
		g0 = 0
		g1 = 1485
		goto V
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < kZ {
		goto bi
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = k0
	if k0 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bi:
	k1 = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[103])))
	gv = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[140])))
	sr = *(*int32)(unsafe.Add(a, uint32(gv)+12))
	cH = m.Env.X_PyDict_GetItem_KnownHash(m, sq, gv, sr)
	a = m.M
	if cH == 0 {
		goto dF
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < k2 {
		aI = cH
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = k2 + 1
	aI = cH
bj:
	sx = *(*int32)(unsafe.Add(a, uint32(l)+4))
	sy = m.G22
	if sx == sy {
		goto dG
	}
	k9 = b | 4
	aJ = 0
	bC = l
	la = -2147483646
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	lb = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = sz
	aK = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[156])))
	if aK == 0 {
		ln = aI
		lo = aH
		lp = aJ
		lq = bC
		goto dI
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lc {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = lc + 1
dJ:
	e0 = m.Env.PyObject_Vectorcall(m, bC, k9, la, aK)
	a = m.M
	if aJ == 0 {
		goto K
	}
	ld = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ld {
		goto K
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = le
	if le != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
K:
	lf = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < lf {
		goto bk
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lg
	if lg != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bk:
	lh = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lh {
		goto bl
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = li
	if li != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bl:
	lj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lj {
		goto bm
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = lk
	if lk != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bm:
	ll = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ll {
		goto bn
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = lm
	if lm != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bn:
	if e0 != 0 {
		goto dK
	}
	e1 = 0
	ln = e1
	lo = e1
	lp = e1
	lq = e1
dI:
	lr = 0
	gy = m.G5
	U = l4
	V = l5
	W = l14
	X = g
	Y = c
	Z = e
	aa = lr
	ab = ln
	ac = gy
	ad = lo
	ae = lr
	af = lp
	ag = lq
	ah = gy
	ai = 1484
	aj = gy
	ak = h
	al = f
	am = d
	goto b
dF:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 == 0 {
		goto dL
	}
	ss = m.G17
	st = *(*int32)(unsafe.Add(a, uint32(ss)))
	su = m.G5
	sv = m.Env.PyErr_GivenExceptionMatches(m, k3, st)
	a = m.M
	if sv == 0 {
		oc = su
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	sw = m.G5
	k4 = Fn5081(m, gv)
	a = m.M
	if k4 == 0 {
		oc = sw
		goto bb
	}
	aI = k4
	goto bj
dG:
	gw = *(*int32)(unsafe.Add(a, uint32(l)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(l)+12))
	k5 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < k5 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = k5 + 1
dM:
	k6 = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < k6 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(gw))) = k6 + 1
dN:
	k7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < k7 {
		goto bo
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = k8
	if k8 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bo:
	k9 = b
	aJ = gx
	bC = gw
	la = 3
	goto dH
dK:
	ls = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ls {
		goto bp
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = lt
	if lt != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
bp:
	sA = m.G12
	if l14 == sA {
		goto bq
	}
	sB = m.G11
	if l14 == sB {
		goto bq
	}
	sC = m.G5
	if l14 != sC {
		goto dO
	}
bq:
	sD = m.G12
	lw = base.B2i32(l14 == sD)
dP:
	if lw == 0 {
		goto n
	}
	lx = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[103])))
	gz = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[157])))
	sG = *(*int32)(unsafe.Add(a, uint32(gz)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, sF, gz, sG)
	a = m.M
	if cI == 0 {
		goto dQ
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cI)))
	if ly < 1073741824 {
		goto dR
	}
	if l14 == cI {
		goto n
	}
	goto h
dO:
	lu = 0
	lv = m.Env.PyObject_IsTrue(m, l14)
	a = m.M
	sE = m.G5
	if lv < lu {
		lD = lu
		lE = sE
		goto be
	}
	lw = lv
	goto dP
br:
	if 1073741823 < gB {
		goto bs
	}
	lB = gB + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lB
	if lB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	if l14 == cJ {
		goto n
	}
	goto h
dQ:
	lA = m.Env.PyErr_Occurred(m)
	a = m.M
	if lA == 0 {
		goto dS
	}
	sH = m.G17
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = m.G5
	sK = m.Env.PyErr_GivenExceptionMatches(m, lA, sI)
	a = m.M
	if sK == 0 {
		lC = sJ
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	sL = m.G5
	gA = Fn5081(m, gz)
	a = m.M
	if gA == 0 {
		lC = sL
		goto bf
	}
	sM = *(*int32)(unsafe.Add(a, uint32(gA)))
	cJ = gA
	gB = sM
	goto br
dR:
	lz = ly + 1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lz
	cJ = cI
	gB = lz
	goto br
bs:
	if l14 == cJ {
		goto n
	}
	goto h
e:
	o = l4
	p = l5
	q = i
	r = g
	s = c
	t = e
	u = bH
	v = T
	w = bI
	x = T
	y = T
	z = h
	A = f
	B = d
	goto a
dv:
	lI = 0
	lJ = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	sR = m.G5
	if lI <= lJ {
		lK = lJ
		goto dw
	}
	bH = 1495
	bI = lI
	T = sR
	goto e
bt:
	bH = 1496
	bI = 0
	T = ob
	goto e
bu:
	bH = 1497
	bI = 0
	T = oa
	goto e
bv:
	bK = l5
	bL = i
	bM = g
	bN = c
	bO = e
	bP = G
	bQ = 0
	bR = n9
	bS = 1497
	bT = h
	bU = f
	bV = d
	goto d
J:
	lQ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[103])))
	gF = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[165])))
	s1 = *(*int32)(unsafe.Add(a, uint32(gF)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, s0, gF, s1)
	a = m.M
	if cM == 0 {
		goto dT
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lR {
		G = cM
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = lR + 1
	G = cM
bw:
	lU = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[103])))
	gG = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[166])))
	s8 = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, s7, gG, s8)
	a = m.M
	if cN == 0 {
		goto dU
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lV {
		J = cN
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = lV + 1
	J = cN
bx:
	te = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	tf = int32(*(*uint8)(unsafe.Add(a, uint32(te)+87)))
	if tf&16 != 0 {
		goto by
	}
	tg = m.Env.PyObject_IsInstance(m, l4, G)
	a = m.M
	if tg != 0 {
		goto by
	}
	th = m.Env.PyObject_IsInstance(m, l4, J)
	a = m.M
	lY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lY {
		goto bz
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lZ
	if lZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bz:
	ma = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ma {
		goto bA
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mb
	if mb != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bA:
	if th != 0 {
		goto c
	}
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e2
	ti = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tj
	tk = m.G13
	tl = *(*int32)(unsafe.Add(a, uint32(tk)))
	cO = Fn5063(m, tl, b+4, -2147483647, e2)
	a = m.M
	tm = m.G5
	mc = 1499
	if cO == e2 {
		bH = mc
		bI = e2
		T = tm
		goto e
	}
	e3 = 0
	Fn5112(m, cO, e3, e3)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(cO)))
	tn = m.G5
	if 1073741823 < md {
		bH = mc
		bI = e3
		T = tn
		goto e
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = me
	mf = 1499
	e4 = m.G5
	if me == 0 {
		fa = cO
		fb = i
		fc = g
		fd = c
		fe = e
		ff = mf
		fg = e4
		fh = e4
		fi = e4
		fj = h
		fk = f
		fl = d
		goto l
	}
	bH = mf
	bI = e3
	T = e4
	goto e
bB:
	if 1073741823 < gE {
		goto bC
	}
	lP = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lP
	if lP != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	if l4 != cL {
		goto J
	}
	goto c
dx:
	lO = m.Env.PyErr_Occurred(m)
	a = m.M
	if lO == 0 {
		goto dV
	}
	sU = m.G17
	sV = *(*int32)(unsafe.Add(a, uint32(sU)))
	sW = m.G5
	sX = m.Env.PyErr_GivenExceptionMatches(m, lO, sV)
	a = m.M
	if sX == 0 {
		ob = sW
		goto bt
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dV:
	sY = m.G5
	gD = Fn5081(m, gC)
	a = m.M
	if gD == 0 {
		ob = sY
		goto bt
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(gD)))
	cL = gD
	gE = sZ
	goto bB
dy:
	lN = lM + 1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lN
	cL = cK
	gE = lN
	goto bB
bC:
	if l4 == cL {
		goto c
	}
	goto J
dT:
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		goto dW
	}
	s2 = m.G17
	s3 = *(*int32)(unsafe.Add(a, uint32(s2)))
	s4 = m.G5
	s5 = m.Env.PyErr_GivenExceptionMatches(m, lS, s3)
	a = m.M
	if s5 == 0 {
		oa = s4
		goto bu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	s6 = m.G5
	lT = Fn5081(m, gF)
	a = m.M
	if lT == 0 {
		oa = s6
		goto bu
	}
	G = lT
	goto bw
dU:
	lW = m.Env.PyErr_Occurred(m)
	a = m.M
	if lW == 0 {
		goto dX
	}
	s9 = m.G17
	ta = *(*int32)(unsafe.Add(a, uint32(s9)))
	tb = m.G5
	tc = m.Env.PyErr_GivenExceptionMatches(m, lW, ta)
	a = m.M
	if tc == 0 {
		n9 = tb
		goto bv
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	td = m.G5
	lX = Fn5081(m, gG)
	a = m.M
	if lX == 0 {
		n9 = td
		goto bv
	}
	J = lX
	goto bx
by:
	mg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mg {
		goto bD
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mh
	if mh != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bD:
	mi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < mi {
		goto c
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = mj
	if mj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
bE:
	bK = l5
	bL = i
	bM = g
	bN = c
	bO = e
	bP = l5
	bQ = n6
	bR = n7
	bS = n8
	bT = h
	bU = f
	bV = d
	goto d
bF:
	n6 = 0
	n7 = n5
	n8 = 1501
	goto bE
dA:
	mn = m.Env.PyErr_Occurred(m)
	a = m.M
	if mn == 0 {
		goto dY
	}
	tq = m.G17
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.G5
	tt = m.Env.PyErr_GivenExceptionMatches(m, mn, tr)
	a = m.M
	if tt == 0 {
		n5 = ts
		goto bF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dY:
	tu = m.G5
	mo = Fn5081(m, gH)
	a = m.M
	if mo == 0 {
		n5 = tu
		goto bF
	}
	aL = mo
	goto bd
dB:
	ms = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ms {
		goto bG
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = mt
	if mt != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bG:
	if mq != 0 {
		goto dZ
	}
	mu = 0
	mv = m.G5
	mw = Fn5254(m, l5, mv)
	a = m.M
	if mw < mu {
		n6 = mu
		n7 = mv
		n8 = mr
		goto bE
	}
	mx = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < mx {
		goto bH
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = my
	if my != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
bH:
	if mw != 0 {
		goto o
	}
	n = l5
p:
	mE = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < mE {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = mE + 1
d0:
	mF = m.G1
	ty = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[103])))
	gI = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[157])))
	tz = *(*int32)(unsafe.Add(a, uint32(gI)+12))
	cQ = m.Env.X_PyDict_GetItem_KnownHash(m, ty, gI, tz)
	a = m.M
	if cQ == 0 {
		goto d1
	}
	mG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < mG {
		aM = cQ
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = mG + 1
	aM = cQ
bI:
	mJ = 0
	mK = Fn5254(m, l4, aM)
	a = m.M
	mL = 1504
	tF = m.G5
	if mJ <= mK {
		goto d2
	}
	bW = n
	bX = i
	bY = g
	bZ = c
	b0 = e
	b1 = l4
	b2 = mJ
	b3 = aM
	O = tF
	b4 = mL
	b5 = h
	b6 = f
	b7 = d
	goto k
o:
	tw = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(tw)+87)))
	if tx&16 != 0 {
		goto d3
	}
	n = l5
	goto p
dZ:
	mz = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < mz {
		goto o
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = mA
	if mA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	goto o
d3:
	mB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mB {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = mB + 1
d4:
	mC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < mC {
		n = l2
		goto p
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = mD
	if mD != 0 {
		n = l2
		goto p
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	n = l2
	goto p
bJ:
	bK = n
	bL = i
	bM = g
	bN = c
	bO = e
	bP = l4
	bQ = n2
	bR = n3
	bS = n4
	bT = h
	bU = f
	bV = d
	goto d
bK:
	n2 = 0
	n3 = n1
	n4 = 1504
	goto bJ
d1:
	mH = m.Env.PyErr_Occurred(m)
	a = m.M
	if mH == 0 {
		goto d5
	}
	tA = m.G17
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = m.G5
	tD = m.Env.PyErr_GivenExceptionMatches(m, mH, tB)
	a = m.M
	if tD == 0 {
		n1 = tC
		goto bK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	tE = m.G5
	mI = Fn5081(m, gI)
	a = m.M
	if mI == 0 {
		n1 = tE
		goto bK
	}
	aM = mI
	goto bI
d2:
	mM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < mM {
		goto bL
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = mN
	if mN != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bL:
	if mK != 0 {
		goto d6
	}
	mO = 0
	mP = m.G5
	mQ = Fn5254(m, l4, mP)
	a = m.M
	if mQ < mO {
		n2 = mO
		n3 = mP
		n4 = mL
		goto bJ
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < mR {
		goto bM
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = mS
	if mS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
bM:
	if mQ != 0 {
		goto q
	}
	K = l4
L:
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[168])))
	tI = m.Env.PyDict_Pop(m, l36, tH, b)
	a = m.M
	if tI != 0 {
		goto d7
	}
	tJ = m.G5
	mY = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if 1073741823 < mY {
		goto d8
	}
	tK = m.G5
	*(*int32)(unsafe.Add(a, uint32(tK))) = mY + 1
d8:
	tL = m.G5
	bF = tL
bN:
	nt = m.G1
	t6 = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[103])))
	gP = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[121])))
	t7 = *(*int32)(unsafe.Add(a, uint32(gP)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, t6, gP, t7)
	a = m.M
	if cT == 0 {
		goto d9
	}
	nu = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nu {
		L = cT
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = nu + 1
	L = cT
bO:
	ud = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[169])))
	ue = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ny = *(*int32)(unsafe.Add(a, uint32(ue)+72))
	if ny == 0 {
		goto ea
	}
	uf = m.T0[ny].(func(*base.Module, int32, int32) int32)(m, L, nx)
	a = m.M
	N = uf
eb:
	gQ = m.G5
	if N != 0 {
		goto ec
	}
	gR = 0
	dh = K
	di = n
	dj = i
	dk = g
	dl = c
	dm = e
	dn = gR
	do = gQ
	dp = L
	dq = bF
	dr = gR
	ds = gR
	dt = gQ
	du = 1515
	dv = gQ
	dw = h
	dx = f
	dy = d
	goto X
q:
	mV = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mV {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = mV + 1
ed:
	mW = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < mW {
		K = l2
		goto L
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = mX
	if mX != 0 {
		K = l2
		goto L
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	K = l2
	goto L
d6:
	mT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < mT {
		goto q
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = mU
	if mU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	goto q
M:
	o = K
	p = n
	q = i
	r = g
	s = c
	t = e
	u = gW
	v = cU
	w = gX
	x = cU
	y = cU
	z = h
	A = f
	B = d
	goto a
bP:
	gW = 1509
	gX = bD
	cU = n0
	goto M
bQ:
	fG = K
	fH = n
	fI = i
	fJ = g
	fK = c
	fL = e
	fM = H
	fN = e7
	fO = bD
	fP = e7
	fQ = 1511
	fR = e7
	fS = h
	fT = f
	fU = d
	goto cp
bR:
	U = K
	V = n
	W = i
	X = g
	Y = c
	Z = e
	aa = nT
	ab = nU
	ac = e6
	ad = nV
	ae = nW
	af = nX
	ag = nY
	ah = e6
	ai = nZ
	aj = e6
	ak = h
	al = f
	am = d
	goto b
d7:
	bD = *(*int32)(unsafe.Add(a, uint32(b)))
	tM = m.G5
	if bD == 0 {
		gW = 1507
		gX = 0
		cU = tM
		goto M
	}
	mZ = m.G5
	if bD == mZ {
		bF = mZ
		goto bN
	}
	m0 = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[103])))
	gJ = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[139])))
	tO = *(*int32)(unsafe.Add(a, uint32(gJ)+12))
	cR = m.Env.X_PyDict_GetItem_KnownHash(m, tN, gJ, tO)
	a = m.M
	if cR == 0 {
		goto ee
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < m1 {
		H = cR
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = m1 + 1
	H = cR
bS:
	m4 = m.G1
	tU = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[103])))
	gK = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[140])))
	tV = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, tU, gK, tV)
	a = m.M
	if cS == 0 {
		goto ef
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < m5 {
		aN = cS
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = m5 + 1
	aN = cS
bT:
	t1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	t2 = m.G22
	if t1 == t2 {
		goto eg
	}
	nc = -2147483646
	bE = H
	nd = b | 4
	aO = 0
eh:
	*(*int32)(unsafe.Add(a, uint32(b))) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	gN = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t3
	t4 = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t4
	aP = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[156])))
	if aP == 0 {
		nn = bE
		no = aN
		np = aO
		goto ei
	}
	ne = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ne {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ne + 1
ej:
	e5 = m.Env.PyObject_Vectorcall(m, bE, nd, nc, aP)
	a = m.M
	if aO == 0 {
		goto N
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nf {
		goto N
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ng
	if ng != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	nh = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nh {
		goto bU
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ni
	if ni != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bU:
	nj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nj {
		goto bV
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nk
	if nk != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bV:
	nl = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < nl {
		goto bW
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = nm
	if nm != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bW:
	if e5 != 0 {
		goto ek
	}
	gO = 0
	nn = gO
	no = gO
	np = gO
ei:
	t5 = m.G5
	nq = 0
	nT = nn
	nU = no
	nV = nq
	nW = bD
	nX = nq
	nY = np
	nZ = 1509
	e6 = t5
	goto bR
ee:
	m2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m2 == 0 {
		goto el
	}
	tP = m.G17
	tQ = *(*int32)(unsafe.Add(a, uint32(tP)))
	tR = m.G5
	tS = m.Env.PyErr_GivenExceptionMatches(m, m2, tQ)
	a = m.M
	if tS == 0 {
		n0 = tR
		goto bP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
el:
	tT = m.G5
	m3 = Fn5081(m, gJ)
	a = m.M
	if m3 == 0 {
		n0 = tT
		goto bP
	}
	H = m3
	goto bS
ef:
	m6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m6 == 0 {
		goto em
	}
	tW = m.G17
	tX = *(*int32)(unsafe.Add(a, uint32(tW)))
	tY = m.G5
	tZ = m.Env.PyErr_GivenExceptionMatches(m, m6, tX)
	a = m.M
	if tZ == 0 {
		e7 = tY
		goto bQ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
em:
	t0 = m.G5
	m7 = Fn5081(m, gK)
	a = m.M
	if m7 == 0 {
		e7 = t0
		goto bQ
	}
	aN = m7
	goto bT
eg:
	gL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	gM = *(*int32)(unsafe.Add(a, uint32(H)+12))
	m8 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < m8 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = m8 + 1
en:
	m9 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < m9 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = m9 + 1
eo:
	na = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < na {
		goto bX
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nb
	if nb != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bX:
	nc = 3
	bE = gL
	nd = b
	aO = gM
	goto eh
ek:
	nr = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < nr {
		goto bY
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = ns
	if ns != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
bY:
	bF = bD
	goto bN
bZ:
	gW = 1515
	gX = bF
	cU = nS
	goto M
d9:
	nv = m.Env.PyErr_Occurred(m)
	a = m.M
	if nv == 0 {
		goto ep
	}
	t8 = m.G17
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)))
	ua = m.G5
	ub = m.Env.PyErr_GivenExceptionMatches(m, nv, t9)
	a = m.M
	if ub == 0 {
		nS = ua
		goto bZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	uc = m.G5
	nw = Fn5081(m, gP)
	a = m.M
	if nw == 0 {
		nS = uc
		goto bZ
	}
	L = nw
	goto bO
ea:
	ug = m.Env.PyObject_GetAttr(m, L, nx)
	a = m.M
	N = ug
	goto eb
ec:
	nz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nz {
		goto b0
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = nA
	if nA != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
b0:
	uh = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ui = m.G22
	if uh == ui {
		goto eq
	}
	nF = b | 4
	aQ = 0
	bG = N
	nG = -2147483647
er:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l35
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l34
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l31
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l30
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l29
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l28
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l27
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l26
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l25
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l24
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l22
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l23
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l20
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l19
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l18
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l17
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l21
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l13
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l12
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l11
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l10
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l9
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = aQ
	uj = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[171])))
	if aR == 0 {
		nQ = aQ
		nR = bG
		goto es
	}
	nH = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nH {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = nH + 1
et:
	nI = m.Env.PyObject_Vectorcall(m, bG, nF, nG, aR)
	a = m.M
	if aQ == 0 {
		goto O
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nJ {
		goto O
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nK
	if nK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
O:
	nL = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < nL {
		goto b1
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = nM
	if nM != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
b1:
	nN = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < nN {
		goto b2
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = nO
	if nO != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
b2:
	if nI != 0 {
		goto eu
	}
	nP = 0
	nQ = nP
	nR = nP
es:
	uk = m.G5
	gU = 0
	nT = nQ
	nU = nR
	nV = gU
	nW = bF
	nX = gU
	nY = gU
	nZ = 1515
	e6 = uk
	goto bR
eq:
	gS = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	nB = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nB {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(gT))) = nB + 1
ev:
	nC = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < nC {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = nC + 1
ew:
	nD = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nD {
		goto b3
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nE
	if nE != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
b3:
	nF = b
	aQ = gT
	bG = gS
	nG = 2
	goto er
eu:
	gV = m.G5
	ex = K
	ey = n
	ez = i
	eA = g
	eB = c
	eC = e
	eD = gV
	eE = nI
	eF = bF
	eG = gV
	eH = gV
	eI = h
	eJ = f
	eK = d
	goto Z
cq:
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ot
	fm = 0
	ou = m.G5
	if ot != 0 {
		aT = l4
		aU = bW
		aV = bX
		aW = bY
		aX = bZ
		aY = b0
		aZ = fm
		a0 = ou
		a1 = fm
		a2 = b2
		a3 = b3
		a4 = O
		a5 = b4
		a6 = O
		a7 = b5
		a8 = b6
		a9 = b7
		goto g
	}
	oL = l4
	oM = bW
	oN = bX
	oO = bY
	oP = bZ
	oQ = b0
	oR = fm
	oS = ou
	oT = b1
	oU = fm
	oV = b2
	oW = b3
	oX = O
	oY = b4
	oZ = O
	o0 = b5
	o1 = b6
	o2 = b7
	goto cn
}
func Fn5793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	mL = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mL
	rv = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[173])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(dY)+uint32(_consts[174])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = cG + 62240
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cG + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cG + 21106
	mO = m.G13
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_Format(m, mP, cG+104387, b)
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
	Fn5516(m, mI+62200, 1775, mI+2659)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dT + 62240
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dT + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT + 21106
	rs = m.G13
	rt = *(*int32)(unsafe.Add(a, uint32(rs)))
	ru = m.Env.PyErr_Format(m, rt, dT+104387, b+32)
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
	mY = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[176])))
	fR = 1
	m0 = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[177])))
	bs = Fn5501(m, mZ, b+64, fR, m0, fR)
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
	Fn5516(m, l7+62200, ag, l7+2659)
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
	mS = Fn5653(m, l3, fA, b+64, b+96, l2, cF, mR+62240)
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
	mN = Fn5653(m, l3, fA, b+64, b+96, l2, cF, mM+62240)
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
	k5 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[178])))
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
	q5 = m.G25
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
	rj = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[180])))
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
	cq = Fn5688(m, b+64, 4, rl+rm+44, lc<<(uint(ld)%32)>>(uint(le)%32)+int32(uint32(lc)>>(uint(lf)%32))&lg|(lb<<(uint(ld)%32)>>(uint(le)%32)+int32(uint32(lb)>>(uint(lf)%32))&lg))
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
	m8 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m8
	ec = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[182])))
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
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[183])))
	bP = Fn5502(m, bu, m7)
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
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[175])))
	bO = Fn5502(m, bs, m2)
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
	m3 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = m3
	m4 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[184])))
	fY = 1
	m5 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[185])))
	bu = Fn5501(m, m4, b+64, fY, m5, fY)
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
	nf = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nf
	ee = 0
	ng = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[182])))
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
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[181])))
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
	nd = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nd
	ed = 0
	ne = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[187])))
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
	ni = m.G12
	if l == ni {
		goto aB
	}
	nj = m.G11
	if l == nj {
		goto aB
	}
	nk = m.G5
	if l != nk {
		goto cn
	}
aB:
	nl = m.G12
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
	np = m.G22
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
	I = Fn5509(m, aM, cL, cM)
	a = m.M
	nr = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5484(m, nr)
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
	nv = m.G25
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
	nI = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[187])))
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
	nw = m.G24
	if ek != nw {
		goto cA
	}
	nx = m.G24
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
	nA = m.G23
	if ek == nA {
		nB = m.G23
		nC = *(*int32)(unsafe.Add(a, uint32(nB)+44))
		nD = m.T0[nC].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		cN = nD
		goto aF
	}
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[188])))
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
	gP = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[189])))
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
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[190])))
	bZ = Fn5503(m, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bZ
	hD = 1815
	if bZ == 0 {
		eX = cP
		goto aI
	}
	oz = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[191])))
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
	oE = m.G22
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
	b1 = Fn5509(m, b0, hN, hO)
	a = m.M
	Fn5484(m, ev)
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
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[181])))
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
	hz = m.G12
	er = base.B2i32(ai == hz)
	if ai == hz {
		aQ = er
		h = ai
		i = by
		goto g
	}
	ov = m.G11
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
	nV = m.G22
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
	am = Fn5509(m, aP, cQ, cR)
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
	nW = m.G12
	if am == nW {
		goto aP
	}
	nX = m.G11
	if am == nX {
		goto aP
	}
	nY = m.G5
	if am != nY {
		goto cS
	}
aP:
	nZ = m.G12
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
	cT = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[192])))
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
	oo = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[193])))
	bY = Fn5685(m, b+124, oo)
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
	oq = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[194])))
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
	hb = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[189])))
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
	n9 = m.G25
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
	oa = m.G24
	if eo != oa {
		goto c7
	}
	ob = m.G24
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
	oe = m.G23
	if eo == oe {
		of = m.G23
		og = *(*int32)(unsafe.Add(a, uint32(of)+44))
		oh = m.T0[og].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		cW = oh
		goto aX
	}
	oi = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[188])))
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
	or = m.G12
	if an == or {
		goto aY
	}
	os = m.G11
	if an == os {
		goto aY
	}
	ot = m.G5
	if an != ot {
		goto c8
	}
aY:
	ou = m.G12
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
	oH = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[182])))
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
	oF = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(hR)+uint32(_consts[187])))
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
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[197])))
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
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[198])))
	h6 = Fn5679(m, j, oM)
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
	oX = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[182])))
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
	oO = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[197])))
	oP = m.G12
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
	oS = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[200])))
	h9 = Fn5679(m, j, oS)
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
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[197])))
	oV = m.G11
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
	ii = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[201])))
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
	o4 = m.G12
	if aj == o4 {
		goto a5
	}
	o5 = m.G11
	if aj == o5 {
		goto a5
	}
	o6 = m.G5
	if aj != o6 {
		goto dk
	}
a5:
	o7 = m.G12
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
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[202])))
	pD = m.Env.PyObject_IsInstance(m, J, pC)
	a = m.M
	if pD != 0 {
		goto a7
	}
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[203])))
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
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[204])))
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
	ip = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[205])))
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
	pc = m.G10
	pd = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[206])))
	if ir == pc {
		goto dt
	}
	pe = m.G38
	if ir != pe {
		goto du
	}
dt:
	pf = Fn5674(m, as, is)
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
	iv = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[199])))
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
	pl = m.G12
	if q == pl {
		goto bb
	}
	pm = m.G11
	if q == pm {
		goto bb
	}
	pn = m.G5
	if q != pn {
		goto dA
	}
bb:
	po = m.G12
	iB = base.B2i32(q == po)
dB:
	if iB == 0 {
		goto bc
	}
	pp = m.G12
	if r == pp {
		goto bd
	}
	pq = m.G11
	if r == pq {
		goto bd
	}
	pr = m.G5
	if r != pr {
		goto dC
	}
bd:
	ps = m.G12
	iE = base.B2i32(r == ps)
dD:
	if iE == 0 {
		goto bc
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	pt = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pu
	pv = m.G26
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	b2 = Fn5509(m, pw, b+68, -2147483647)
	a = m.M
	if b2 == ex {
		iO = ex
		goto be
	}
	c1 = 0
	Fn5551(m, b2, c1, c1, c1)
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
	px = m.G12
	if r == px {
		goto bg
	}
	py = m.G11
	if r == py {
		goto bg
	}
	pz = m.G5
	if r != pz {
		goto dE
	}
bg:
	pA = m.G12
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
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[208])))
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
	qU = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[209])))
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
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[210])))
	qY = m.G12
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
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[211])))
	az = Fn5503(m, pO)
	a = m.M
	if az == 0 {
		kF = ey
		goto bj
	}
	pP = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[212])))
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
	qB = m.G25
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
	qN = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qN
	qO = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	qP = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ko = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	kp = Fn5688(m, b+64, 3, qP+70, ko<<25>>31+int32(uint32(ko)>>2)&7)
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
	pU = m.G22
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
	aA = Fn5509(m, b4, i9, ja)
	a = m.M
	Fn5484(m, eB)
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
	jd = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[215])))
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
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[216])))
	Q = Fn5503(m, p0)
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
	qm = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[216])))
	af = Fn5503(m, qm)
	a = m.M
	if af == db {
		aT = jR
		aU = db
		goto h
	}
	qn = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[217])))
	aw = Fn5503(m, qo)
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
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[217])))
	ao = Fn5503(m, p2)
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
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[218])))
	c7 = Fn5503(m, p4)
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
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[219])))
	eC = Fn5503(m, p6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = eC
	if eC == 0 {
		goto bk
	}
	p7 = m.G8
	eD = Fn5504(m, p7, eC)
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
	jp = Fn5504(m, ao, aC)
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
	qg = m.G22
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
	ak = Fn5509(m, b5, jy, jz)
	a = m.M
	Fn5484(m, eI)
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
	qj = m.G22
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
	da = Fn5509(m, qk, c8, c9)
	a = m.M
	Fn5484(m, b7)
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
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[218])))
	eP = Fn5503(m, qq)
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
	b8 = Fn5504(m, aw, aD)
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
	qw = m.G22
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
	R = Fn5509(m, b9, j2, j3)
	a = m.M
	qy = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn5484(m, qy)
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
	qA = m.G22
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
	dg = Fn5509(m, aS, de, df)
	a = m.M
	Fn5484(m, cc)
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
	qC = m.G24
	if b3 == qC {
		qD = m.G24
		qE = *(*int32)(unsafe.Add(a, uint32(qD)+44))
		qF = m.T0[qE].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ah = qF
		goto v
	}
	qG = m.G23
	if b3 == qG {
		qH = m.G23
		qI = *(*int32)(unsafe.Add(a, uint32(qH)+44))
		qJ = m.T0[qI].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		ah = qJ
		goto v
	}
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[188])))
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
	qR = m.G26
	qS = *(*int32)(unsafe.Add(a, uint32(qR)))
	cd = Fn5509(m, qS, b+120, -2147483647)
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
	Fn5551(m, cd, dh, dh, dh)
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
	q6 = m.G24
	if e3 != q6 {
		goto el
	}
	q7 = m.G24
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
	ra = m.G23
	if e3 == ra {
		rb = m.G23
		rc = *(*int32)(unsafe.Add(a, uint32(rb)+44))
		rd = m.T0[rc].(func(*base.Module, int32) int32)(m, S)
		a = m.M
		dj = rd
		goto bJ
	}
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[188])))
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
	ro = m.G13
	rp = *(*int32)(unsafe.Add(a, uint32(ro)))
	cr = Fn5509(m, rp, b+120, -2147483647)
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
	Fn5551(m, cr, fa, fa, fa)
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
func Fn9080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f9, b, ce, ga, aN, cf, bv, cg, bw, ch, bx, gb, gc, by, ci, bz int32
	var cj, aO, gd, ge, gf, bA, gg, gh, ck, bB, bC, cl, gi, cm, cn, bD int32
	var Y, Z, gj, gk, gl, gm, co, gn, bE, aa, aP, gp, gq, gr, p, cp int32
	var ab, cq, Q, ac, bF, d, cr, cs, gs, gt, ct, cu, cv, gu, gv, gw int32
	var gx, c, gy, cw, cx, gz, gA, gB, gC, cy, cz, gD, cA, gE, gF, gG int32
	var gH, gI, cB, cC, cD, gJ, cE, gK, cF, gL, cG, cH, cI, gM, cJ, cK int32
	var cL, e, cM, gN, gO, gP, cN, gQ, gR, gS, cO, gT, cP, gU, gV, q int32
	var gW, gX, gY, gZ, g0, cQ, cR, g1, g2, g3, aQ, bG, g4, cS, g5, cT int32
	var g6, g7, g8, cU, g9, bH, ha, al, cV, cW, hb, hc, hd, he, hf, cX int32
	var C, hg, hh, am, an, cY, cZ, bI, bJ, c0, c1, J, R, aR, aS, bK int32
	var s, c2, c3, c4, c5, c6, hi, c7, hj, hk, c8, aT, c9, bL, da, db int32
	var dc, hl, hm, dd, hn, bM, ho, ao, de, df, hp, hq, hr, hs, ht, dg int32
	var D, hu, hv, ap, aq, dh, di, bN, bO, dj, dk, K, S, aU, aV, bP int32
	var t, dl, dm, dn, do, dp, dq, dr, hw, hx, bQ, ds, bR, dt, du, dv int32
	var dw, hy, dx, hz, dy, hA, hB, bS, l, dz, dA, hC, hD, aW, dB, dC int32
	var hE, hF, hG, dD, L, hH, dE, hI, dF, hJ, hK, E, hL, dG, dH, hM int32
	var hN, ar, as, dI, dJ, bT, bU, dK, dL, T, at, aX, aY, dM, au, dN int32
	var dO, aZ, dP, bV, dQ, dR, dS, dT, hO, dU, hP, dV, hQ, hR, hS, dW int32
	var hT, bW, hU, av, dX, dY, hV, hW, hX, hY, hZ, dZ, a0, d0, d1, d2 int32
	var d3, d4, d5, d6, d7, F, h0, h1, aw, ax, d8, d9, bX, bY, ea, eb int32
	var N, U, a1, a2, bZ, u, ec, ed, ee, ef, eg, h2, eh, h3, h4, v int32
	var ei, b0, ej, ek, el, h5, em, en, h6, h7, h8, h9, ia, b1, eo, ep int32
	var ib, ic, eq, er, es, id, ie, et, ig, eu, ih, w, b2, n, ii, ev int32
	var ew, ex, ij, ik, il, im, in, io, ip, a3, ey, ez, iq, eA, ir, eB int32
	var is, it, r, iu, iv, iw, ix, iy, eC, ad, ae, af, ag, ah, ai, eD int32
	var eE, eF, eG, iz, iA, iB, iC, O, iD, eH, iE, eI, iF, iG, G, eJ int32
	var eK, iH, iI, ay, az, eL, eM, b3, b4, eN, eO, V, aA, a4, a5, eP int32
	var aB, eQ, eR, a6, iJ, b5, eS, iK, eT, iL, iM, o, iN, iO, b6, eU int32
	var iP, iQ, a7, eV, eW, eX, eY, iR, iS, x, eZ, e0, e1, e2, iT, iU int32
	var b7, e3, b8, e4, e5, e6, e7, iV, e8, e9, iW, iX, y, fa, fb, fc int32
	var fd, iY, iZ, a8, fe, b9, ff, fg, fh, fi, i0, fj, i1, i2, a9, ba int32
	var fk, fl, ca, fm, fn, fo, fp, i3, fq, i4, i5, i6, P, i7, fr, i8 int32
	var fs, i9, ja, H, bb, bc, bd, ft, jb, fu, jc, jd, fv, fw, je, jf int32
	var aC, aD, fx, fy, cb, cc, fz, fA, be, W, aE, bf, fB, aF, fC, fD int32
	var bg, jg, bh, cd, aj, fE, fF, fG, fH, fI, z, A, B, I, X, fJ int32
	var ak, fK, fL, fM, bi, bj, bk, bl, bm, bn, bo, fN, fO, f, g, h int32
	var i, j, k, fP, aG, aH, aI, bp, aJ, aK, fQ, fR, fS, fT, fU, fV int32
	var fW, fX, fY, fZ, bq, f0, f1, br, f2, f3, aL, bs, jh, ji, jj, bt int32
	var f4, f5, bu, f6, f7, f8, aM int32
	var jk int64
	_, _, _, _, _ = gf, gH, gP, in, jj
	f9 = m.G0
	b = f9 - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	ce = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ga
	jk = *(*int64)(unsafe.Add(a, uint32(ce)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jk
	if l3 == 0 {
		goto L
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN < 0 {
		goto e
	}
	if aN == 0 {
		goto L
	}
	cf = l1 + l2<<2
	switch l2 {
	case 0:
		goto aE
	case 1:
		goto M
	case 2:
		goto aF
	default:
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO + 4572
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aO + 21106
	gd = m.G13
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = m.Env.PyErr_Format(m, ge, aO+104387, b+48)
	a = m.M
f:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bu == 0 {
		goto k
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < f6 {
		goto k
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = f7
	if f7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
k:
	f8 = m.G1
	Fn8910(m, f8+4544, 341, f8+1306)
	a = m.M
	aM = 0
g:
	m.G0 = b + 128
	return aM
e:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bt == 0 {
		goto f
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f4 {
		goto f
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f5
	if f5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	bs = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs + 4572
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bs + 21106
	jh = m.G13
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = m.Env.PyErr_Format(m, ji, bs+104387, b+80)
	a = m.M
	goto e
aH:
	aL = Y + 2
	goto c
aI:
	aL = Y + 3
	goto c
h:
	gn = m.G5
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aP = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < aP {
		goto N
	}
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(gp))) = aP + 1
	if aP == 1073741823 {
		goto N
	}
	gq = m.G5
	*(*int32)(unsafe.Add(a, uint32(gq))) = aP + 2
N:
	gr = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[222])))
	cp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cp {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cp + 1
aJ:
	ab = b + 108
	cq = 0
	Q = cq
	ac = cq
	bF = 16
aK:
	d = *(*int32)(unsafe.Add(a, uint32(p+bF)))
	cr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cr {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cr + 1
aL:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gs = m.G25
	if cs == gs {
		goto aM
	}
	gt = m.G5
	if d != gt {
		goto aN
	}
aM:
	if ac == 0 {
		goto l
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ct {
		goto l
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cu
	if cu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
l:
	cv = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	gu = m.G10
	if cv == gu {
		goto aO
	}
	gv = m.G38
	if cv != gv {
		goto aP
	}
aO:
	gw = Fn9076(m, bE, d)
	a = m.M
	c = gw
aQ:
	gy = m.G5
	if c != 0 {
		goto aR
	}
	ad = d
	ae = Q
	af = 345
	ag = gy
	ah = p
	ai = 0
i:
	eD = m.G5
	if ah == 0 {
		f = ad
		g = ae
		h = eD
		i = af
		j = ag
		k = ai
		goto a
	}
	bi = ad
	bj = ae
	bk = eD
	bl = af
	bm = ag
	bn = ah
	bo = ai
aS:
	fN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fN {
		f = bi
		g = bj
		h = bk
		i = bl
		j = bm
		k = bo
		goto a
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fO
	if fO != 0 {
		f = bi
		g = bj
		h = bk
		i = bl
		j = bm
		k = bo
		goto a
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	f = bi
	g = bj
	h = bk
	i = bl
	j = bm
	k = bo
a:
	fP = m.G1
	Fn8910(m, fP+4544, i, fP+1306)
	a = m.M
	aG = f
	aH = 0
	aI = g
	bp = h
	aJ = j
	aK = k
aT:
	fQ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fQ {
		goto O
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fR
	if fR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
O:
	if aJ == 0 {
		goto m
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < fS {
		goto m
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = fT
	if fT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
m:
	if aG == 0 {
		goto n
	}
	fU = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fU {
		goto n
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fV
	if fV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
n:
	if aI == 0 {
		goto o
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < fW {
		goto o
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = fX
	if fX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
o:
	if aK == 0 {
		goto p
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fY {
		goto p
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fZ
	if fZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
p:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bq == 0 {
		goto q
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < f0 {
		goto q
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = f1
	if f1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
q:
	br = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if br == 0 {
		aM = aH
		goto g
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < f2 {
		aM = aH
		goto g
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = f3
	if f3 != 0 {
		aM = aH
		goto g
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	aM = aH
	goto g
P:
	ck = (2 - l2) & 3
	if ck == 0 {
		bD = l2
		goto aU
	}
	bB = l2
	bC = b + 120 + l2<<2
	cl = ck
aV:
	gi = *(*int32)(unsafe.Add(a, uint32(bC)))
	if gi == 0 {
		aL = bB
		goto c
	}
	cm = bB + 1
	cn = cl + -1
	if cn != 0 {
		bB = cm
		bC = bC + 4
		cl = cn
		goto aV
	}
	bD = cm
aU:
	if uint32(l2+1) < 3 {
		goto h
	}
	Y = bD
	Z = b + 120 + bD<<2
aW:
	gj = *(*int32)(unsafe.Add(a, uint32(Z)))
	if gj == 0 {
		aL = Y
		goto c
	}
	gk = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if gk != 0 {
		goto aX
	}
	aL = Y + 1
	goto c
aE:
	bA = 0
	gg = m.G1
	gh = Fn9038(m, l3, cf, b+104, bA, b+120, l2, aN, gg+4572, bA)
	a = m.M
	if gh < bA {
		goto e
	}
	goto P
L:
	if l2 != 2 {
		goto aG
	}
	by = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ci + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < cj {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = cj + 1
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bz
	goto h
M:
	bw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ch = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ch {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ch + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	bx = 0
	gb = m.G1
	gc = Fn9038(m, l3, cf, b+104, bx, b+120, l2, aN, gb+4572, bx)
	a = m.M
	if gc < bx {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto P
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = cg + 1
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	goto M
aX:
	gl = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	if gl == 0 {
		goto aH
	}
	gm = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	if gm == 0 {
		goto aI
	}
	co = Y + 4
	if co != 2 {
		Y = co
		Z = Z + 16
		goto aW
	}
	goto h
b:
	fJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fJ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = fJ + 1
a2:
	ak = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if ak != 0 {
		goto a3
	}
	bi = d
	bj = z
	bk = A
	bl = 381
	bm = B
	bn = I
	bo = X
	goto aS
a4:
	aj = 0
	Fn8945(m, aF, aj, aj, aj)
	a = m.M
	fE = *(*int32)(unsafe.Add(a, uint32(aF)))
	fF = m.G5
	if fE <= 1073741823 {
		goto a5
	}
	f = d
	g = fF
	h = fF
	i = bg
	j = e
	k = aj
	goto a
r:
	f = d
	g = bh
	h = bh
	i = cd
	j = e
	k = 0
	goto a
a6:
	fv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fv {
		goto Q
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fw
	if fw != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Q:
	je = *(*int32)(unsafe.Add(a, uint32(H)+4))
	jf = m.G22
	if je == jf {
		goto a7
	}
	be = -2147483648
	W = H
	aE = 0
	bf = ab
s:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = fB
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	aF = Fn8906(m, W, bf, be, fB)
	a = m.M
	Fn8880(m, aE)
	a = m.M
	fC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fC {
		goto R
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fD
	if fD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
R:
	bg = 352
	jg = m.G5
	if aF != 0 {
		goto a4
	}
	bh = jg
	cd = bg
	goto r
S:
	ft = *(*int32)(unsafe.Add(a, uint32(bb)))
	jb = m.G5
	if 1073741823 < ft {
		f = d
		g = c
		h = jb
		i = bc
		j = e
		k = bd
		goto a
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fu
	jc = m.G5
	if fu != 0 {
		f = d
		g = c
		h = jc
		i = bc
		j = e
		k = bd
		goto a
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	jd = m.G5
	f = d
	g = c
	h = jd
	i = bc
	j = e
	k = bd
	goto a
T:
	fo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fo {
		goto U
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fp
	if fp != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	i3 = m.G11
	fq = m.G5
	if fn != 0 {
		goto a8
	}
	z = fq
	A = fq
	B = e
	I = i3
	X = 0
	goto b
V:
	f = d
	g = c
	h = fm
	i = 355
	j = e
	k = 0
	goto a
W:
	f = d
	g = c
	h = ca
	i = 357
	j = e
	k = ca
	goto a
X:
	fl = m.G5
	f = d
	g = c
	h = fl
	i = fk
	j = e
	k = fl
	goto a
j:
	iN = m.G11
	if b2 != 0 {
		goto a9
	}
	z = c
	A = o
	B = e
	I = iN
	X = n
	goto b
Y:
	eF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eF {
		goto Z
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eG
	if eG != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	iz = m.G5
	if eE == 0 {
		o = iz
		goto j
	}
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[223])))
	iC = m.G5
	O = Fn8897(m, iB)
	a = m.M
	if O != 0 {
		goto ba
	}
	f = d
	g = c
	h = iC
	i = 372
	j = e
	k = n
	goto a
t:
	ii = m.G5
	if w == ii {
		goto bb
	}
	ev = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)+56))
	if ew == 0 {
		goto bc
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	if ex != 0 {
		goto bd
	}
bc:
	ij = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ij
	ik = m.G1
	il = m.G13
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = m.Env.PyErr_Format(m, im, ik+52717, b+16)
	a = m.M
	f = d
	g = c
	h = w
	i = 370
	j = e
	k = n
	goto a
u:
	h0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	h1 = m.G22
	if h0 == h1 {
		goto be
	}
	N = 0
	U = F
	a1 = -2147483648
	a2 = ab
v:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	u = Fn8906(m, U, a2, a1, bZ)
	a = m.M
	if N == bZ {
		goto w
	}
	ec = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ec {
		goto w
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ed
	if ed != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
w:
	ee = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ee {
		goto aa
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ef
	if ef != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aa:
	eg = 364
	h2 = m.G5
	if u == 0 {
		f = d
		g = c
		h = h2
		i = eg
		j = e
		k = l
		goto a
	}
	eh = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < eh {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = eh + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	h3 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	v = m.Env.PyObject_VectorcallMethod(m, h4, b+104, int32(-2147483646), int32(0))
	a = m.M
	ei = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ei {
		goto x
	}
	b0 = ei + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b0
	if b0 != 0 {
		ek = b0
		goto bg
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ej {
		goto x
	}
	ek = ej
bg:
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = el
	if el != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
x:
	h5 = m.G5
	if v == 0 {
		f = d
		g = c
		h = h5
		i = eg
		j = e
		k = l
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < em {
		goto ab
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = en
	if en != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	h6 = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[225])))
	if h7 == 0 {
		goto ac
	}
	h8 = m.G5
	if v != h8 {
		goto ac
	}
	h9 = m.G52
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	b1 = 0
	Fn8945(m, ia, b1, b1, b1)
	a = m.M
	fk = 365
	goto X
ad:
	d6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < d6 {
		goto ae
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = d7
	if d7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ae:
	ad = d1
	ae = d0
	af = d2
	ag = d3
	ah = d4
	ai = d5
	goto i
d:
	if c != 0 {
		goto bh
	}
	cM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cM + 4792
	gN = m.G35
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = m.Env.PyErr_Format(m, gO, cM+5851, b)
	a = m.M
	cN = 0
	gQ = m.G5
	f = d
	g = cN
	h = gQ
	i = 350
	j = e
	k = cN
	goto a
af:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = cL
	goto d
bi:
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	gM = m.G5
	if 1073741823 < cI {
		e = gM
		goto d
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	cK = m.G5
	if cJ != 0 {
		e = cK
		goto d
	}
	cL = cK
	goto af
bj:
	cD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cD {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cD + 1
bk:
	gJ = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < cE {
		goto ag
	}
	gK = m.G5
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = cF
	if cF != 0 {
		goto ag
	}
	gL = m.G5
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
ag:
	cG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cG {
		e = d
		goto d
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cH
	if cH == 0 {
		cL = d
		goto af
	}
	e = d
	goto d
ah:
	if cB != 0 {
		goto bj
	}
	cC = bF + 4
	if cC == 28 {
		goto bi
	}
	Q = c
	ac = d
	bF = cC
	goto aK
aN:
	cA = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cA + 21491
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gE
	gF = m.G13
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = m.Env.PyErr_Format(m, gG, cA+21069, b+32)
	a = m.M
	gI = m.G5
	a0 = d
	d0 = Q
	d1 = ac
	d2 = 344
	d3 = gI
	d4 = p
	d5 = 0
	goto ad
aP:
	gx = m.Env.PyObject_GetItem(m, bE, d)
	a = m.M
	c = gx
	goto aQ
aR:
	if Q == 0 {
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cw {
		goto y
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cx
	if cx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
y:
	gz = m.G12
	if c == gz {
		goto ai
	}
	gA = m.G11
	if c == gA {
		goto ai
	}
	gB = m.G5
	if c != gB {
		goto bl
	}
ai:
	gC = m.G12
	cB = base.B2i32(c == gC)
	goto ah
bl:
	cy = 0
	cz = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	gD = m.G5
	if cy <= cz {
		cB = cz
		goto ah
	}
	ad = d
	ae = c
	af = 346
	ag = gD
	ah = p
	ai = cy
	goto i
bh:
	gR = m.G5
	if c != gR {
		goto bm
	}
	gS = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[226])))
	gT = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(gT)+72))
	if cP == 0 {
		goto bn
	}
	gU = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, aa, cO)
	a = m.M
	q = gU
bo:
	gW = m.G5
	if q != 0 {
		goto bp
	}
	bh = gW
	cd = 351
	goto r
bm:
	g2 = m.G5
	g3 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(g3)+uint32(_consts[227])))
	if e != g2 {
		goto bq
	}
	bG = m.G5
	g4 = m.G11
	if aQ == bG {
		goto z
	}
	z = c
	A = bG
	B = bG
	I = g4
	X = 0
	goto b
bn:
	gV = m.Env.PyObject_GetAttr(m, aa, cO)
	a = m.M
	q = gV
	goto bo
bp:
	gX = m.G12
	if q == gX {
		goto aj
	}
	gY = m.G11
	if q == gY {
		goto aj
	}
	gZ = m.G5
	if q != gZ {
		goto br
	}
aj:
	g0 = m.G12
	fn = base.B2i32(q == g0)
	goto T
br:
	cQ = 0
	cR = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	g1 = m.G5
	if cQ <= cR {
		fn = cR
		goto T
	}
	ad = d
	ae = g1
	af = 351
	ag = e
	ah = q
	ai = cQ
	goto i
z:
	cU = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[228])))
	bH = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[229])))
	ha = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	al = m.Env.X_PyDict_GetItem_KnownHash(m, g9, bH, ha)
	a = m.M
	if al == 0 {
		goto bs
	}
	cV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cV {
		C = al
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = cV + 1
	C = al
ak:
	hg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hh = m.G22
	if hg == hh {
		goto bt
	}
	J = 0
	R = C
	aR = -2147483648
	aS = ab
A:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	s = Fn8906(m, R, aS, aR, bK)
	a = m.M
	if J == bK {
		goto B
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c3
	if c3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
B:
	c4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < c4 {
		goto al
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = c5
	if c5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	c6 = 355
	hi = m.G5
	if s != 0 {
		goto bu
	}
	f = d
	g = c
	h = hi
	i = c6
	j = e
	k = 0
	goto a
bq:
	cS = m.G5
	g5 = m.G11
	cT = 0
	if aQ == cS {
		z = c
		A = cS
		B = e
		I = g5
		X = cT
		goto b
	}
	if e == aQ {
		goto z
	}
	g6 = m.G11
	g7 = m.G5
	g8 = m.Env.PyUnicode_Equal(m, e, aQ)
	a = m.M
	if g8 == 0 {
		z = c
		A = g7
		B = e
		I = g6
		X = cT
		goto b
	}
	goto z
bs:
	cW = m.Env.PyErr_Occurred(m)
	a = m.M
	if cW == 0 {
		goto bv
	}
	hb = m.G17
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.G5
	he = m.Env.PyErr_GivenExceptionMatches(m, cW, hc)
	a = m.M
	if he == 0 {
		fm = hd
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bv:
	hf = m.G5
	cX = Fn8913(m, bH)
	a = m.M
	if cX == 0 {
		fm = hf
		goto V
	}
	C = cX
	goto ak
bt:
	am = *(*int32)(unsafe.Add(a, uint32(C)+8))
	an = *(*int32)(unsafe.Add(a, uint32(C)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cY {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = cY + 1
bw:
	cZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cZ {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = cZ + 1
bx:
	bI = 1
	bJ = b + 104
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c0 {
		J = an
		R = am
		aR = bI
		aS = bJ
		goto A
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c1
	if c1 != 0 {
		J = an
		R = am
		aR = bI
		aS = bJ
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	J = an
	R = am
	aR = bI
	aS = bJ
	goto A
bu:
	c7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c7 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c7 + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	hj = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	c8 = 0
	aT = m.Env.PyObject_VectorcallMethod(m, hk, b+104, int32(-2147483646), c8)
	a = m.M
	c9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c9 {
		goto C
	}
	bL = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		db = bL
		goto bz
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	da = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < da {
		goto C
	}
	db = da
bz:
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = dc
	if dc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	hl = m.G5
	if aT == 0 {
		f = d
		g = c
		h = hl
		i = c6
		j = e
		k = c8
		goto a
	}
	hm = m.G5
	if aT == hm {
		goto bA
	}
	bS = 0
	l = aT
bB:
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dz {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = dz + 1
bC:
	dA = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aW = m.Env.PyObject_VectorcallMethod(m, hD, b+104, int32(-2147483646), int32(0))
	a = m.M
	dB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dB {
		goto am
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dC
	if dC != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
am:
	hE = m.G5
	if aW == 0 {
		f = d
		g = c
		h = hE
		i = 362
		j = e
		k = l
		goto a
	}
	hO = m.G5
	dU = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < dU {
		goto an
	}
	hP = m.G5
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = dV
	if dV != 0 {
		goto an
	}
	hQ = m.G5
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
an:
	hR = m.G5
	if aT != hR {
		goto bD
	}
	w = aW
	b2 = bS
	n = l
	goto t
bE:
	hF = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[223])))
	dD = m.G5
	L = Fn8897(m, hG)
	a = m.M
	if L != 0 {
		goto bF
	}
	f = d
	g = c
	h = dD
	i = 359
	j = e
	k = dD
	goto a
bA:
	dd = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[228])))
	bM = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[232])))
	ho = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	ao = m.Env.X_PyDict_GetItem_KnownHash(m, hn, bM, ho)
	a = m.M
	if ao == 0 {
		goto bG
	}
	de = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < de {
		D = ao
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = de + 1
	D = ao
ao:
	hu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	hv = m.G22
	if hu == hv {
		goto bH
	}
	K = 0
	S = D
	aU = -2147483648
	aV = ab
D:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	t = Fn8906(m, S, aV, aU, bP)
	a = m.M
	if K == bP {
		goto E
	}
	dl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < dl {
		goto E
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dm
	if dm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
E:
	dn = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dn {
		goto ap
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = do
	if do != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ap:
	dp = 357
	dq = m.G5
	if t != 0 {
		goto bI
	}
	f = d
	g = c
	h = dq
	i = dp
	j = e
	k = dq
	goto a
bG:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bJ
	}
	hp = m.G17
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	hr = m.G5
	hs = m.Env.PyErr_GivenExceptionMatches(m, df, hq)
	a = m.M
	if hs == 0 {
		ca = hr
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bJ:
	ht = m.G5
	dg = Fn8913(m, bM)
	a = m.M
	if dg == 0 {
		ca = ht
		goto W
	}
	D = dg
	goto ao
bH:
	ap = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dh {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = dh + 1
bK:
	di = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < di {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = di + 1
bL:
	bN = 1
	bO = b + 104
	dj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dj {
		K = aq
		S = ap
		aU = bN
		aV = bO
		goto D
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dk
	if dk != 0 {
		K = aq
		S = ap
		aU = bN
		aV = bO
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	K = aq
	S = ap
	aU = bN
	aV = bO
	goto D
bI:
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dr {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = dr + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c
	hw = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	bQ = m.Env.PyObject_VectorcallMethod(m, hx, b+104, int32(-2147483646), int32(0))
	a = m.M
	ds = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ds {
		goto F
	}
	bR = ds + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		du = bR
		goto bN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dt {
		goto F
	}
	du = dt
bN:
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dv
	if dv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	dw = m.G5
	if bQ == 0 {
		f = d
		g = c
		h = dw
		i = dp
		j = e
		k = dw
		goto a
	}
	hy = m.G5
	dx = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < dx {
		goto aq
	}
	hz = m.G5
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = dy
	if dy != 0 {
		goto aq
	}
	hA = m.G5
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
aq:
	hB = m.G5
	if bQ == hB {
		goto bE
	}
	bS = 1
	l = bQ
	goto bB
bF:
	hH = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[233])))
	hI = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(hI)+72))
	if dF == 0 {
		goto bO
	}
	hJ = m.T0[dF].(func(*base.Module, int32, int32) int32)(m, L, dE)
	a = m.M
	E = hJ
bP:
	hL = m.G5
	if E != 0 {
		goto bQ
	}
	a0 = L
	d0 = c
	d1 = d
	d2 = 359
	d3 = e
	d4 = 0
	d5 = hL
	goto ad
bO:
	hK = m.Env.PyObject_GetAttr(m, L, dE)
	a = m.M
	E = hK
	goto bP
bQ:
	dG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < dG {
		goto ar
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = dH
	if dH != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ar:
	hM = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hN = m.G22
	if hM == hN {
		goto bR
	}
	T = E
	at = 0
	aX = -2147483648
	aY = ab
G:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dM
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	au = Fn8906(m, T, aY, aX, dM)
	a = m.M
	Fn8880(m, at)
	a = m.M
	dN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dN {
		goto as
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dO
	if dO != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
as:
	aZ = 359
	dP = m.G5
	if au != 0 {
		goto bS
	}
	f = d
	g = c
	h = dP
	i = aZ
	j = e
	k = dP
	goto a
bR:
	ar = *(*int32)(unsafe.Add(a, uint32(E)+8))
	as = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dI {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = dI + 1
bT:
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dJ {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = dJ + 1
bU:
	bT = 1
	bU = b + 104
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dK {
		T = ar
		at = as
		aX = bT
		aY = bU
		goto G
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dL
	if dL != 0 {
		T = ar
		at = as
		aX = bT
		aY = bU
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	T = ar
	at = as
	aX = bT
	aY = bU
	goto G
bS:
	bV = 0
	Fn8945(m, au, bV, bV, bV)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(au)))
	dR = m.G5
	if !(dQ <= 1073741823) {
		f = d
		g = c
		h = dR
		i = aZ
		j = e
		k = dR
		goto a
	}
	dS = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dS
	dT = m.G5
	if dS != 0 {
		f = d
		g = c
		h = dT
		i = aZ
		j = e
		k = dT
		goto a
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	fk = aZ
	goto X
bD:
	hS = m.G5
	if aW != hS {
		w = aW
		b2 = bS
		n = l
		goto t
	}
	dW = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[228])))
	bW = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[232])))
	hU = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	av = m.Env.X_PyDict_GetItem_KnownHash(m, hT, bW, hU)
	a = m.M
	if av == 0 {
		goto bV
	}
	dX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dX {
		F = av
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dX + 1
	F = av
	goto u
bV:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto at
	}
	hV = m.G17
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = m.G5
	hY = m.Env.PyErr_GivenExceptionMatches(m, dY, hW)
	a = m.M
	if hY != 0 {
		goto bW
	}
	f = d
	g = c
	h = hX
	i = 364
	j = e
	k = l
	goto a
at:
	hZ = m.G5
	dZ = Fn8913(m, bW)
	a = m.M
	if dZ != 0 {
		F = dZ
		goto u
	}
	f = d
	g = c
	h = hZ
	i = 364
	j = e
	k = l
	goto a
bW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto at
be:
	aw = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(F)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < d8 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = d8 + 1
bX:
	d9 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < d9 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = d9 + 1
bY:
	bX = 1
	bY = b + 104
	ea = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ea {
		N = ax
		U = aw
		a1 = bX
		a2 = bY
		goto v
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eb
	if eb != 0 {
		N = ax
		U = aw
		a1 = bX
		a2 = bY
		goto v
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	N = ax
	U = aw
	a1 = bX
	a2 = bY
	goto v
ac:
	eo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eo + 1
bZ:
	ep = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	eq = m.Env.PyObject_VectorcallMethod(m, ic, b+104, int32(-2147483646), int32(0))
	a = m.M
	er = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < er {
		goto au
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = es
	if es != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
au:
	id = m.G5
	if eq == 0 {
		f = d
		g = c
		h = id
		i = 366
		j = e
		k = v
		goto a
	}
	ie = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < et {
		goto av
	}
	ig = m.G5
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = eu
	if eu != 0 {
		goto av
	}
	ih = m.G5
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
av:
	w = eq
	b2 = 1
	n = v
	goto t
bb:
	iq = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[234])))
	ir = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(ir)+72))
	if eB == 0 {
		goto b0
	}
	is = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, aa, eA)
	a = m.M
	r = is
b1:
	iu = m.G5
	if r != 0 {
		goto b2
	}
	f = d
	g = c
	h = iu
	i = 371
	j = e
	k = n
	goto a
bd:
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[235])))
	a3 = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, w, ip)
	a = m.M
	if a3 == 0 {
		f = d
		g = c
		h = w
		i = 370
		j = e
		k = n
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ey {
		o = a3
		goto j
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ez
	if ez != 0 {
		o = a3
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = a3
	goto j
b0:
	it = m.Env.PyObject_GetAttr(m, aa, eA)
	a = m.M
	r = it
	goto b1
b2:
	iv = m.G12
	if r == iv {
		goto aw
	}
	iw = m.G11
	if r == iw {
		goto aw
	}
	ix = m.G5
	if r != ix {
		goto b3
	}
aw:
	iy = m.G12
	eE = base.B2i32(r == iy)
	goto Y
b3:
	eC = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= eC {
		eE = eC
		goto Y
	}
	ad = d
	ae = c
	af = 371
	ag = e
	ah = r
	ai = n
	goto i
ba:
	iD = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[236])))
	iE = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(iE)+72))
	if eI == 0 {
		goto b4
	}
	iF = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, O, eH)
	a = m.M
	G = iF
b5:
	if G != 0 {
		goto b6
	}
	bb = O
	bc = 372
	bd = n
	goto S
b4:
	iG = m.Env.PyObject_GetAttr(m, O, eH)
	a = m.M
	G = iG
	goto b5
b6:
	eJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eJ {
		goto ax
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = eK
	if eK != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ax:
	iH = *(*int32)(unsafe.Add(a, uint32(G)+4))
	iI = m.G22
	if iH == iI {
		goto b7
	}
	V = G
	aA = 0
	a4 = -2147483648
	a5 = ab
H:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = Fn8906(m, V, a5, a4, eP)
	a = m.M
	Fn8880(m, aA)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eQ {
		goto ay
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eR
	if eR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ay:
	a6 = 372
	iJ = m.G5
	if aB == 0 {
		f = d
		g = c
		h = iJ
		i = a6
		j = e
		k = n
		goto a
	}
	b5 = 0
	Fn8945(m, aB, b5, b5, b5)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(aB)))
	iK = m.G5
	if 1073741823 < eS {
		f = d
		g = c
		h = iK
		i = a6
		j = e
		k = n
		goto a
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = eT
	iL = m.G5
	if eT != 0 {
		f = d
		g = c
		h = iL
		i = a6
		j = e
		k = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	iM = m.G5
	f = d
	g = c
	h = iM
	i = a6
	j = e
	k = n
	goto a
b7:
	ay = *(*int32)(unsafe.Add(a, uint32(G)+8))
	az = *(*int32)(unsafe.Add(a, uint32(G)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eL {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = eL + 1
b8:
	eM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eM {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eM + 1
b9:
	b3 = 1
	b4 = b + 104
	eN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eN {
		V = ay
		aA = az
		a4 = b3
		a5 = b4
		goto H
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eO
	if eO != 0 {
		V = ay
		aA = az
		a4 = b3
		a5 = b4
		goto H
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	V = ay
	aA = az
	a4 = b3
	a5 = b4
	goto H
a9:
	iO = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[237])))
	eU = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < eU {
		a7 = b6
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = eU + 1
	iP = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[237])))
	a7 = iQ
ca:
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto az
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
az:
	eX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eX {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eX + 1
cb:
	eY = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	x = m.Env.PyObject_VectorcallMethod(m, iS, b+104, int32(-2147483646), int32(0))
	a = m.M
	eZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eZ {
		goto aA
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e0
	if e0 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if x == 0 {
		goto aB
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e1 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = e1 + 1
cc:
	e2 = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	b7 = m.Env.PyObject_VectorcallMethod(m, iU, b+104, int32(-2147483646), int32(0))
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e3 {
		goto I
	}
	b8 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b8
	if b8 != 0 {
		e5 = b8
		goto cd
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < e4 {
		goto I
	}
	e5 = e4
cd:
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
I:
	if b7 == 0 {
		goto aB
	}
	Fn8880(m, c)
	a = m.M
	e7 = m.G5
	iV = m.G12
	if o == e7 {
		a9 = e7
		ba = iV
		goto J
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e8 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = e8 + 1
ce:
	e9 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	y = m.Env.PyObject_VectorcallMethod(m, iX, b+104, int32(-2147483646), int32(0))
	a = m.M
	fa = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fa {
		goto aC
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fb
	if fb != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aC:
	if y == 0 {
		goto aD
	}
	fc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fc {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = fc + 1
cf:
	fd = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	a8 = m.Env.PyObject_VectorcallMethod(m, iZ, b+104, int32(-2147483646), int32(0))
	a = m.M
	fe = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fe {
		goto K
	}
	b9 = fe + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b9
	if b9 != 0 {
		fg = b9
		goto cg
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ff {
		goto K
	}
	fg = ff
cg:
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fh
	if fh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	if a8 == 0 {
		goto aD
	}
	fi = *(*int32)(unsafe.Add(a, uint32(o)))
	i0 = m.G12
	if 1073741823 < fi {
		a9 = a8
		ba = i0
		goto J
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fj
	i1 = m.G12
	if fj != 0 {
		a9 = a8
		ba = i1
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i2 = m.G12
	a9 = a8
	ba = i2
J:
	z = b7
	A = a9
	B = a7
	I = ba
	X = n
	goto b
aB:
	f = d
	g = c
	h = o
	i = 377
	j = a7
	k = n
	goto a
aD:
	f = d
	g = b7
	h = o
	i = 379
	j = a7
	k = n
	goto a
a8:
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[223])))
	i6 = m.G5
	P = Fn8897(m, i5)
	a = m.M
	if P == 0 {
		bh = i6
		cd = 352
		goto r
	}
	i7 = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[233])))
	i8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(i8)+72))
	if fs == 0 {
		goto ch
	}
	i9 = m.T0[fs].(func(*base.Module, int32, int32) int32)(m, P, fr)
	a = m.M
	H = i9
ci:
	if H != 0 {
		goto a6
	}
	bb = P
	bc = 352
	bd = 0
	goto S
ch:
	ja = m.Env.PyObject_GetAttr(m, P, fr)
	a = m.M
	H = ja
	goto ci
a7:
	aC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fx {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fx + 1
cj:
	fy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fy {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fy + 1
ck:
	cb = 1
	cc = b + 104
	fz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < fz {
		be = cb
		W = aC
		aE = aD
		bf = cc
		goto s
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = fA
	if fA != 0 {
		be = cb
		W = aC
		aE = aD
		bf = cc
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	be = cb
	W = aC
	aE = aD
	bf = cc
	goto s
a5:
	fG = fE + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fG
	fH = m.G5
	if fG != 0 {
		f = d
		g = fH
		h = fH
		i = bg
		j = e
		k = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	fI = m.G5
	f = d
	g = fI
	h = fI
	i = bg
	j = e
	k = aj
	goto a
a3:
	fK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fK {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = fK + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = z
	fL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fL {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = fL + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = A
	fM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fM {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fM + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(ak)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(ak)+24)) = B
	aG = d
	aH = ak
	aI = z
	bp = A
	aJ = B
	aK = X
	goto aT
}
