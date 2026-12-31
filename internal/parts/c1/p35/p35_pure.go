//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p34"
	"unsafe"
)

func Fn1086(m *base.Module, l0 int32) int32 {
	a := m.M
	var c2, n2, b, eS, n3, n4, n5, n6, eT, eU, eV, b5, l, eW, eX, n7 int32
	var eY, n8, n9, oa, ob, bd, c3, eZ, e0, oc, e1, od, oe, of, og, oh int32
	var e2, oi, e3, oj, be, e4, ok, e5, bf, e6, e7, e8, e9, ol, c4, om int32
	var bg, fa, fb, on, oo, op, fc, c5, fd, oq, c6, or, bh, fe, ff, os int32
	var ot, ou, fg, c7, an, ov, ow, b6, c8, fh, fi, fj, fk, fl, aQ, fm int32
	var fn, fo, d, fp, fq, c9, fr, fs, da, ft, fu, fv, ox, oy, oz, oA int32
	var oB, fw, oC, oD, v, fx, b7, fy, fz, oE, oF, oG, oH, fA, fB, fC int32
	var b8, n, fD, oI, fE, db, oJ, oK, oL, oM, bi, dc, fF, fG, oN, fH int32
	var oO, oP, oQ, oR, oS, fI, oT, fJ, oU, bj, fK, oV, fL, aR, fM, fN int32
	var fO, fP, fQ, fR, oW, oX, oY, oZ, o0, fS, o1, o2, dd, de, fT, bk int32
	var fU, fV, aS, aT, b9, aE, c, g, o3, o4, o5, fW, o6, fX, fY, fZ int32
	var ca, o, f0, f1, o7, f2, o8, o9, pa, pb, bl, df, f3, f4, pc, f5 int32
	var pd, pe, pf, pg, ph, f6, pi, f7, pj, bm, f8, pk, f9, bn, ga, gb int32
	var gc, bo, aU, cb, gd, pl, dg, pm, bp, ge, gf, pn, po, pp, dh, bq int32
	var aV, gg, gh, gi, gj, gk, gl, gm, pq, di, pr, br, gn, gp, ps, pt int32
	var pu, gq, V, pv, pw, cc, dj, gr, gs, gt, gu, gv, gw, gx, bs, px int32
	var cd, gy, gz, gA, gB, ce, aF, r, gC, py, pz, gD, gE, dk, gF, pA int32
	var gG, dl, gH, gI, bt, pB, pC, pD, pE, dm, gJ, gK, pF, pG, pH, cf int32
	var gL, dn, gM, do, gN, gO, D, gP, gQ, dp, pI, dq, aG, gR, gS, gT int32
	var gU, gV, pJ, gW, pK, pL, gX, gY, cg, gZ, g0, pM, g1, g2, g3, g4 int32
	var g5, pN, pO, pP, pQ, pR, g6, pS, pT, J, dr, pU, bu, pV, pW, ds int32
	var pX, pY, pZ, W, p0, p1, p2, p3, p4, dt, g7, g8, g9, p5, bv, ha int32
	var hb, hc, ao, p6, du, aH, p7, hd, dv, he, dw, hf, p8, aI, w, x int32
	var hg, hh, p9, dx, qa, bw, hi, hj, qb, qc, qd, hk, X, qe, qf, ch int32
	var dy, hl, hm, hn, ho, hp, bx, hq, hr, qg, ci, hs, ht, hu, hv, s int32
	var hw, qh, qi, hx, hy, dz, hz, qj, hA, dA, hB, hC, by, qk, ql, qm int32
	var qn, hD, hE, hF, qo, qp, qq, cj, hG, dB, hH, dC, hI, hJ, hK, E int32
	var hL, hM, hN, dD, qr, dE, aW, hO, hP, hQ, hR, dF, qs, qt, qu, hS int32
	var hT, h, hU, hV, i, hW, hX, hY, qv, hZ, qw, h0, qx, qy, y, h1 int32
	var qz, dG, qA, bz, h2, h3, qB, qC, qD, h4, Y, qE, h5, qF, h6, qG int32
	var qH, R, h7, h8, h9, qI, qJ, ck, dH, ia, ib, ic, id, ie, bA, aX int32
	var ig, qK, qL, S, ih, ii, ij, ik, dI, qM, qN, il, cl, im, qO, in int32
	var qP, qQ, qR, dJ, cm, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, Z, iB, ap, cn, qS, iC, qT, iD, qU, qV, F, iE, iF, qW int32
	var bB, qX, qY, dK, qZ, q0, q1, aa, q2, q3, q4, q5, q6, dL, iG, iH int32
	var iI, q7, bC, iJ, iK, iL, aq, co, q8, iM, q9, iN, ra, rb, G, iO int32
	var iP, rc, bD, rd, re, dM, rf, rg, rh, ab, ri, rj, rk, rl, rm, dN int32
	var iQ, iR, iS, rn, bE, iT, iU, iV, iW, iX, ro, dO, rp, bF, iY, iZ int32
	var rq, rr, rs, i0, dP, i1, i2, rt, dQ, ru, bG, i3, i4, rv, rw, rx int32
	var i5, ac, ry, rz, cp, dR, i6, i7, i8, i9, ja, jb, jc, bH, rA, cq int32
	var jd, je, jf, jg, cr, aY, t, jh, rB, rC, ji, jj, dS, jk, rD, jl int32
	var dT, jm, jn, bI, rE, rF, rG, rH, dU, jo, jp, rI, rJ, rK, cs, jq int32
	var dV, jr, bJ, js, H, jt, ju, dW, rL, dX, aZ, jv, jw, jx, jy, ct int32
	var rM, jz, rN, rO, jA, jB, jC, jD, jE, rP, rQ, rR, jF, jG, jH, jI int32
	var jJ, bK, bL, jK, jL, jM, rS, jN, jO, rT, jP, jQ, jR, jS, rU, rV int32
	var rW, jT, jU, rX, rY, rZ, jV, r0, jW, r1, jX, r2, r3, dY, cu, aJ int32
	var jY, r4, dZ, r5, bM, jZ, j0, r6, r7, r8, d0, aK, r9, j1, sa, j2 int32
	var sb, sc, ad, j3, j4, j5, sd, se, bN, bO, j6, j7, d1, d2, j8, j9 int32
	var ar, aL, cv, cw, sf, sg, sh, ka, kb, kc, kd, ae, T, si, sj, ke int32
	var cx, kf, sk, kg, sl, sm, sn, d3, cy, kh, ki, kj, kk, kl, km, kn int32
	var cz, ko, kp, so, d4, kq, kr, ks, sp, sq, sr, ss, st, kt, su, sv int32
	var d5, d6, ku, bP, kv, d7, kw, as, bQ, sw, sx, cA, cB, kx, ky, kz int32
	var kA, a0, bR, kB, kC, sy, sz, a1, kD, kE, kF, kG, kH, kI, d8, kJ int32
	var kK, sA, kL, kM, kN, kO, d9, kP, ea, eb, ec, ed, kQ, kR, kS, kT int32
	var kU, at, au, av, aw, ax, cC, kV, kW, kX, kY, kZ, af, a2, ag, ay int32
	var cD, k0, k1, k2, k3, k4, cE, k5, k6, az, ee, k7, a3, k8, a4, k9 int32
	var ah, k, la, sB, ef, sC, bS, lb, lc, sD, sE, sF, ld, ai, sG, le int32
	var sH, lf, sI, sJ, p, lg, lh, li, sK, sL, sM, sN, lj, sO, lk, eg int32
	var ll, eh, ei, lm, ln, ej, lo, sP, bT, lp, ek, el, lq, sQ, lr, em int32
	var a5, sR, sS, sT, cF, en, ls, eo, lt, sU, lu, ep, lv, sV, lw, bU int32
	var eq, sW, cG, lx, ly, sX, sY, cH, lz, lA, lB, lC, lD, lE, a6, cI int32
	var sZ, er, s0, bV, lF, lG, s1, s2, s3, lH, aj, s4, s5, es, et, lI int32
	var lJ, lK, lL, bW, a7, lM, lN, q, lO, lP, lQ, lR, cJ, bX, lS, s6 int32
	var s7, lT, lU, cK, lV, s8, lW, eu, lX, lY, bY, s9, ta, tb, tc, ev int32
	var lZ, l1, td, te, tf, cL, l2, ew, l3, ex, l4, l5, bZ, b0, l6, l7 int32
	var I, cM, l8, l9, ma, tg, ey, aA, b1, mb, th, ti, mc, md, me, mf int32
	var mg, aB, aC, mh, mi, mj, mk, cN, ml, mm, mn, cO, mo, mp, mq, cP int32
	var mr, ms, mt, cQ, mu, mv, mw, mx, my, mz, mA, u, j, tj, tk, mB int32
	var cR, mC, tl, mD, tm, tn, to, ez, cS, mE, mF, mG, eA, eB, eC, eD int32
	var z, A, B, C, mH, mI, mJ, mK, mL, mM, mN, mO, mP, eE, tp, mQ int32
	var mR, tq, tr, ts, mS, mT, mU, mV, eF, a8, a9, ba, bb, eG, eH, eI int32
	var eJ, eK, mW, cT, mX, mY, mZ, m0, m1, m2, m3, m4, e, f, m5, m6 int32
	var m7, m8, m9, na, nb, aM, tt, nc, tu, nd, tv, tw, U, eL, ne, nf int32
	var tx, aN, ng, ty, tz, nh, b2, ni, nj, nk, nl, tA, tB, nm, tC, tD int32
	var tE, tF, tG, tH, eM, eN, nn, no, np, nq, bc, nr, ns, b3, tI, nt int32
	var nu, eO, nv, nw, nx, ny, nz, b4, eP, nA, nB, K, L, nC, nD, nE int32
	var nF, nG, eQ, ak, N, aD, al, am, O, P, Q, cU, nH, nI, nJ, nK int32
	var cV, nL, nM, nN, nO, cW, nP, nQ, nR, nS, nT, nU, nV, eR, cX, cY int32
	var cZ, c0, nW, nX, aO, c1, aP, nY, nZ, n0, n1 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oB, o0, pE, pH, pR, qn, qq, rH, rK, rR, rW, rZ, st, sY, tc, tf
	_, _ = ts, tF
	c2 = 0
	n2 = m.G0
	b = n2 - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = c2
	eS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eS {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eS + 1
cs:
	n3 = m.G26
	if l0 == n3 {
		goto aG
	}
	n4 = m.G14
	if l0 == n4 {
		goto aG
	}
	n5 = m.G5
	if l0 != n5 {
		goto ct
	}
aG:
	n6 = m.G26
	eV = base.B2i32(l0 == n6)
cu:
	if eV == 0 {
		goto cv
	}
	b5 = 0
	l = Fn948(m, l0, b5, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l
	eW = 1251
	if l == b5 {
		K = b5
		L = eW
		goto c
	}
	eX = 0
	n7 = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[0])))
	if l == eY {
		bf = eX
		goto n
	}
	n8 = m.G5
	if l != n8 {
		goto cw
	}
	bf = 1
n:
	e6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e6 {
		goto aH
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = e7
	if e7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aH:
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e8
	if bf == e8 {
		goto cx
	}
cv:
	e9 = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[1])))
	c4 = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[2])))
	om = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, ol, c4, om)
	a = m.M
	if bg == 0 {
		goto cy
	}
	fa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fa {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = fa + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bg
	aM = bg
cA:
	tt = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[3])))
	tu = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	nd = *(*int32)(unsafe.Add(a, uint32(tu)+72))
	if nd == 0 {
		goto cB
	}
	tv = m.T0[nd].(func(*base.Module, int32, int32) int32)(m, aM, nc)
	a = m.M
	U = tv
cC:
	eL = 1252
	if U != 0 {
		goto cD
	}
	K = 0
	L = eL
c:
	nC = 0
	nD = K
	nE = L
	nF = nC
	nG = nC
cE:
	eQ = 0
	ak = l0
	N = nD
	aD = nE
	al = eQ
	am = eQ
	O = nF
	P = nG
	Q = eQ
e:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cU == 0 {
		goto E
	}
	nH = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < nH {
		goto E
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = nI
	if nI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
E:
	if Q == 0 {
		goto F
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < nJ {
		goto F
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = nK
	if nK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
F:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cV == 0 {
		goto G
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < nL {
		goto G
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = nM
	if nM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
G:
	if P == 0 {
		goto H
	}
	nN = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < nN {
		goto H
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = nO
	if nO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
H:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cW == 0 {
		goto I
	}
	nP = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < nP {
		goto I
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = nQ
	if nQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
I:
	if O == 0 {
		goto J
	}
	nR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < nR {
		goto J
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = nS
	if nS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
J:
	if N == 0 {
		goto K
	}
	nT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < nT {
		goto K
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = nU
	if nU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	nV = m.G1
	Fn780(m, nV+59044, aD, nV+2244)
	a = m.M
	eR = 0
	if al == eR {
		aO = ak
		c1 = eR
		aP = am
		goto L
	}
	cX = ak
	cY = eR
	cZ = al
	c0 = am
cF:
	nW = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nW {
		aO = cX
		c1 = cY
		aP = c0
		goto L
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nX
	if nX != 0 {
		aO = cX
		c1 = cY
		aP = c0
		goto L
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	aO = cX
	c1 = cY
	aP = c0
L:
	if aP == 0 {
		goto M
	}
	nY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nY {
		goto M
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = nZ
	if nZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
M:
	if aO == 0 {
		goto N
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < n0 {
		goto N
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = n1
	if n1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
N:
	m.G0 = b + 288
	return c1
ct:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if eT <= eU {
		eV = eU
		goto cu
	}
	K = eT
	L = 1251
	goto c
cx:
	fd = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[1])))
	c6 = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[4])))
	or = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, oq, c6, or)
	a = m.M
	if bh == 0 {
		goto cG
	}
	fe = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fe {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fe + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bh
	an = bh
cI:
	ov = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ow = m.G32
	if ov == ow {
		goto cJ
	}
	fl = an
	aQ = 0
	fm = b + 268
	fn = -2147483648
cK:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fo
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aQ
	d = Fn772(m, fl, fm, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d
	if aQ == fo {
		goto O
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fp {
		goto O
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fq
	if fq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
O:
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+280))
	fr = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fr {
		goto aI
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = fs
	if fs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aI:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = da
	if d != 0 {
		goto cL
	}
	K = da
	L = 1254
	goto c
cw:
	n9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oa = m.G33
	if n9 != oa {
		goto cM
	}
	ob = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if ob != 1 {
		goto cN
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	c3 = bd & 32
	eZ = int32(uint32(bd)>>2) & 7
	if eZ == 1 {
		goto cO
	}
	if eZ != 2 {
		goto cP
	}
	if c3 == 0 {
		goto cQ
	}
	if bd&64 != 0 {
		goto cR
	}
	e0 = 28
cS:
	oc = int32(*(*uint16)(unsafe.Add(a, uint32(l+e0))))
	be = oc
o:
	if be == 34 {
		bf = eX
		goto n
	}
cN:
	bf = 1
	goto n
cM:
	e4 = 0
	ok = m.Env.PyObject_RichCompare(m, l, eY, int32(3))
	a = m.M
	e5 = Fn963(m, ok)
	a = m.M
	if e5 < e4 {
		K = e4
		L = eW
		goto c
	}
	bf = e5
	goto n
cP:
	if c3 == 0 {
		goto cT
	}
	if bd&64 != 0 {
		goto cU
	}
	e2 = 28
cV:
	e3 = l + e2
cW:
	oj = *(*int32)(unsafe.Add(a, uint32(e3)))
	be = oj
	goto o
cQ:
	og = *(*int32)(unsafe.Add(a, uint32(l)+28))
	oh = int32(*(*uint16)(unsafe.Add(a, uint32(og))))
	be = oh
	goto o
cO:
	if c3 == 0 {
		goto cX
	}
	if bd&64 != 0 {
		goto cY
	}
	e1 = 28
cZ:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(l+e1))))
	be = od
	goto o
cR:
	e0 = 20
	goto cS
cX:
	oe = *(*int32)(unsafe.Add(a, uint32(l)+28))
	of = int32(*(*uint8)(unsafe.Add(a, uint32(oe))))
	be = of
	goto o
cY:
	e1 = 20
	goto cZ
cT:
	oi = *(*int32)(unsafe.Add(a, uint32(l)+28))
	e3 = oi
	goto cW
cU:
	e2 = 20
	goto cV
cy:
	fb = m.Env.PyErr_Occurred(m)
	a = m.M
	if fb == 0 {
		goto aJ
	}
	on = m.G20
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_GivenExceptionMatches(m, fb, oo)
	a = m.M
	if op != 0 {
		goto c0
	}
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fc
	K = fc
	L = 1252
	goto c
aJ:
	c5 = Fn783(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c5
	if c5 != 0 {
		aM = c5
		goto cA
	}
	K = 0
	L = 1252
	goto c
c0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
cG:
	ff = m.Env.PyErr_Occurred(m)
	a = m.M
	if ff == 0 {
		goto aK
	}
	os = m.G20
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_GivenExceptionMatches(m, ff, ot)
	a = m.M
	if ou != 0 {
		goto c1
	}
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = fg
	K = fg
	L = 1254
	goto c
aK:
	c7 = Fn783(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = c7
	if c7 != 0 {
		an = c7
		goto cI
	}
	K = 0
	L = 1254
	goto c
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
cJ:
	b6 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fh {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fh + 1
c2:
	fi = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fi {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fi + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b6
	fj = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fj {
		goto aL
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fk
	if fk != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aL:
	fl = b6
	aQ = c8
	fm = b + 264
	fn = 1
	goto cK
cL:
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+56))
	if fu == 0 {
		goto c4
	}
	fv = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	if fv != 0 {
		goto c5
	}
c4:
	ox = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ox
	oy = m.G1
	oz = m.G16
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_Format(m, oA, oy+71878, b+16)
	a = m.M
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fw
	fx = fw
c6:
	b7 = 0
	ak = l0
	N = fx
	aD = 1255
	al = d
	am = b7
	O = b7
	P = b7
	Q = b7
	goto e
c7:
	fy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fy {
		goto aM
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = fz
	if fz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	oE = m.G26
	if v == oE {
		goto aN
	}
	oF = m.G14
	if v == oF {
		goto aN
	}
	oG = m.G5
	if v != oG {
		goto c8
	}
aN:
	oH = m.G26
	fC = base.B2i32(v == oH)
c9:
	if fC == 0 {
		goto aO
	}
	b8 = 0
	n = Fn948(m, v, b8, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n
	fD = 1256
	if n == b8 {
		aS = b8
		aT = fD
		goto g
	}
	oI = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[0])))
	if n != fE {
		goto da
	}
	aR = 1
h:
	fM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fM {
		goto aP
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fN
	if fN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aP:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fO
	if aR == fO {
		goto aO
	}
	fP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+56))
	if fQ == 0 {
		goto db
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	if fR != 0 {
		goto dc
	}
db:
	oW = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = oW
	oX = m.G1
	oY = m.G16
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.Env.PyErr_Format(m, oZ, oX+71878, b+256)
	a = m.M
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fS
	aS = fS
	aT = 1257
g:
	b9 = 0
	ak = v
	N = aS
	aD = aT
	al = d
	am = b9
	O = b9
	P = b9
	Q = b9
	goto e
c5:
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[5])))
	v = m.T0[fv].(func(*base.Module, int32, int32) int32)(m, l0, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = v
	if v != 0 {
		goto c7
	}
	fx = da
	goto c6
aQ:
	ak = c
	N = m8
	aD = m9
	al = d
	am = g
	O = na
	P = nb
	Q = 0
	goto e
aR:
	m8 = m5
	m9 = m6
	na = m7
	nb = 0
	goto aQ
a:
	m5 = e
	m6 = f
	m7 = 0
	goto aR
aS:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = m4
	e = m4
	f = m3
	goto a
aT:
	e = aV
	f = 1260
	goto a
aU:
	m8 = gV
	m9 = aF
	na = 0
	nb = aG
	goto aQ
P:
	mW = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	cT = *(*int32)(unsafe.Add(a, uint32(mW)))
	*(*int32)(unsafe.Add(a, uint32(mW))) = aI
	if cT == 0 {
		goto Q
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mX {
		goto Q
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mY
	if mY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
Q:
	if w == 0 {
		goto R
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mZ {
		goto R
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = m0
	if m0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	if x == 0 {
		goto S
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < m1 {
		goto S
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = m2
	if m2 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	ak = af
	N = eG
	aD = eH
	al = d
	am = ag
	O = eK
	P = eI
	Q = eJ
	goto e
f:
	eG = a8
	eH = a9
	eI = ba
	eJ = 0
	eK = bb
	goto P
aV:
	eF = 0
	a8 = eF
	a9 = 1268
	ba = eF
	bb = eF
	goto f
aW:
	mV = 0
	a8 = mT
	a9 = mU
	ba = mV
	bb = mV
	goto f
aX:
	mS = 0
	a8 = a6
	a9 = 1269
	ba = mS
	bb = mS
	goto f
aY:
	mO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mO {
		goto aZ
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mP
	if mP != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aZ:
	eE = 0
	tp = Fn1035(m)
	a = m.M
	if tp == eE {
		goto dd
	}
	a8 = eE
	a9 = bX
	ba = 0
	bb = aA
	goto f
a0:
	mM = 0
	ak = mH
	N = mI
	aD = mJ
	al = d
	am = mL
	O = mK
	P = mM
	Q = mM
	goto e
b:
	mH = z
	mI = A
	mJ = B
	mK = 0
	mL = C
	goto a0
T:
	*(*int32)(unsafe.Add(a, uint32(eA))) = 0
	cX = eB
	cY = eC
	cZ = d
	c0 = eD
	goto cF
aO:
	aE = b + 268
	c = v
	g = 0
p:
	o3 = m.G5
	o4 = m.G14
	o5 = m.G26
	fW = base.B2i32(c == o5) | (base.B2i32(c == o4) | base.B2i32(c == o3))
	if fW != 1 {
		goto de
	}
	o6 = m.G26
	fZ = base.B2i32(c == o6)
df:
	if fZ == 0 {
		goto a1
	}
	ca = 0
	o = Fn948(m, c, ca, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = o
	f0 = 1258
	if o == ca {
		e = ca
		f = f0
		goto a
	}
	f1 = 0
	o7 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[0])))
	if o == f2 {
		bn = f1
		goto q
	}
	o8 = m.G5
	if o != o8 {
		goto dg
	}
	bn = 1
q:
	ga = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ga {
		goto a2
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gb
	if gb != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a2:
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gc
	if bn == gc {
		goto a1
	}
	bo = 0
	aU = Fn948(m, c, bo, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = aU
	cb = 1259
	if aU == bo {
		e = bo
		f = cb
		goto a
	}
	gd = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[1])))
	dg = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[6])))
	pm = *(*int32)(unsafe.Add(a, uint32(dg)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, pl, dg, pm)
	a = m.M
	if bp == 0 {
		goto dh
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ge {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = ge + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bp
	bq = bp
dj:
	aV = 0
	gg = m.Env.PySequence_Contains(m, bq, aU)
	a = m.M
	if gg < aV {
		e = aV
		f = cb
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gh {
		goto a3
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = gi
	if gi != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gj {
		goto a4
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gk
	if gk != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if gg != 1 {
		goto dk
	}
	gl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gl
	gm = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[1])))
	di = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[7])))
	pr = *(*int32)(unsafe.Add(a, uint32(di)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, pq, di, pr)
	a = m.M
	if br == gl {
		goto dl
	}
	gn = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < gn {
		V = br
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = gn + 1
	V = br
a5:
	pv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pw = m.G32
	if pv == pw {
		goto dm
	}
	gv = -2147483647
	gw = 0
	gx = aE
	bs = V
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = gw
	px = Fn772(m, bs, gx, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = px
	cd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cd == 0 {
		goto U
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gy {
		goto U
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gz
	if gz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < gA {
		goto a6
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = gB
	if gB != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a6:
	ce = 0
	aF = 1260
	r = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if r == ce {
		e = ce
		f = aF
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	py = m.G13
	if gC == py {
		goto do
	}
	pz = m.G11
	if gC != pz {
		goto dp
	}
	gD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gD != 2 {
		bt = gD
		goto a7
	}
	gE = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < gF {
		gG = gE
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = gF + 1
	pA = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gG = pA
dq:
	dl = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gH {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gH + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dl
	do = dk
a8:
	gN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gN {
		goto a9
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gO
	if gO != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	cg = do
V:
	if g == 0 {
		goto W
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gZ {
		goto W
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = g0
	if g0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	pM = *(*int32)(unsafe.Add(a, uint32(b)+280))
	g1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g1 {
		goto ba
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g2
	if g2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	u = pM
	j = cg
d:
	tj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tk = m.G11
	if tj != tk {
		goto ds
	}
	mB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mB <= cR {
		goto bb
	}
	if cR <= mB>>1 {
		goto bb
	}
	mC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < mC {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = mC + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cR + 1
	tl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(tl+cR<<2))) = j
du:
	c = u
	g = j
	goto p
c8:
	fA = 0
	fB = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if fA <= fB {
		fC = fB
		goto c9
	}
	aS = fA
	aT = 1256
	goto g
da:
	db = 0
	oJ = m.G5
	if n == oJ {
		aR = db
		goto h
	}
	oK = *(*int32)(unsafe.Add(a, uint32(n)+4))
	oL = m.G33
	if oK != oL {
		goto dv
	}
	oM = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if oM != 1 {
		aR = db
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)+16))
	dc = bi & 32
	fF = int32(uint32(bi)>>2) & 7
	if fF == 1 {
		goto dw
	}
	if fF != 2 {
		goto dx
	}
	if dc == 0 {
		goto dy
	}
	if bi&64 != 0 {
		goto dz
	}
	fG = 28
dA:
	oN = int32(*(*uint16)(unsafe.Add(a, uint32(n+fG))))
	bj = oN
r:
	if bj != 34 {
		aR = db
		goto h
	}
	aR = 1
	goto h
dv:
	fK = 0
	oV = m.Env.PyObject_RichCompare(m, n, fE, int32(2))
	a = m.M
	fL = Fn963(m, oV)
	a = m.M
	if fL < fK {
		aS = fK
		aT = fD
		goto g
	}
	aR = fL
	goto h
dx:
	if dc == 0 {
		goto dB
	}
	if bi&64 != 0 {
		goto dC
	}
	fI = 28
dD:
	fJ = n + fI
dE:
	oU = *(*int32)(unsafe.Add(a, uint32(fJ)))
	bj = oU
	goto r
dy:
	oR = *(*int32)(unsafe.Add(a, uint32(n)+28))
	oS = int32(*(*uint16)(unsafe.Add(a, uint32(oR))))
	bj = oS
	goto r
dw:
	if dc == 0 {
		goto dF
	}
	if bi&64 != 0 {
		goto dG
	}
	fH = 28
dH:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(n+fH))))
	bj = oO
	goto r
dz:
	fG = 20
	goto dA
dF:
	oP = *(*int32)(unsafe.Add(a, uint32(n)+28))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(oP))))
	bj = oQ
	goto r
dG:
	fH = 20
	goto dH
dB:
	oT = *(*int32)(unsafe.Add(a, uint32(n)+28))
	fJ = oT
	goto dE
dC:
	fI = 20
	goto dD
dc:
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[5])))
	dd = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, v, o2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dd
	de = 0
	fT = 1257
	if dd == de {
		aS = de
		aT = fT
		goto g
	}
	bk = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bk
	if bk == 0 {
		aS = de
		aT = fT
		goto g
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fU {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fU + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(bk)+20)) = dd
	*(*int32)(unsafe.Add(a, uint32(bk)+16)) = d
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fV
	eA = b + 280
	eB = v
	eC = bk
	eD = fV
	goto T
de:
	fX = 0
	fY = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if fX <= fY {
		fZ = fY
		goto df
	}
	e = fX
	f = 1258
	goto a
i:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cD == 0 {
		goto X
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < k0 {
		goto X
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = k1
	if k1 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
X:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = k2
	if ay == k2 {
		goto Y
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < k3 {
		goto Y
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = k4
	if k4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Y:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cE == 0 {
		goto Z
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < k5 {
		goto Z
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = k6
	if k6 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
Z:
	az = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = az
	if az != 0 {
		goto dJ
	}
	k7 = 0
	ah = k7
	k = k7
aa:
	la = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[1])))
	ef = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[2])))
	sC = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, sB, ef, sC)
	a = m.M
	if bS == 0 {
		goto dK
	}
	lb = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < lb {
		ai = bS
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = lb + 1
	ai = bS
bc:
	sG = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[3])))
	sH = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	lf = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	if lf == 0 {
		goto dL
	}
	sI = m.T0[lf].(func(*base.Module, int32, int32) int32)(m, ai, le)
	a = m.M
	p = sI
dM:
	if p != 0 {
		goto dN
	}
	lg = 0
	a8 = lg
	a9 = 1268
	ba = ai
	bb = lg
	goto f
j:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cC == 0 {
		goto ab
	}
	kV = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kV {
		goto ab
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kW
	if kW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
ab:
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = kX
	if at == kX {
		af = au
		a2 = av
		ag = aw
		ay = ax
		goto i
	}
	kY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kY {
		af = au
		a2 = av
		ag = aw
		ay = ax
		goto i
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kZ
	if kZ != 0 {
		af = au
		a2 = av
		ag = aw
		ay = ax
		goto i
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	af = au
	a2 = av
	ag = aw
	ay = ax
	goto i
ac:
	kU = 0
	at = kU
	au = c
	av = 1264
	aw = g
	ax = kU
	goto j
bd:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = kT
	af = kQ
	a2 = kR
	ag = kS
	ay = kT
	goto i
ad:
	at = ed
	au = c
	av = hK
	aw = g
	ax = aW
	goto j
ae:
	at = ea
	au = i
	av = eb
	aw = h
	ax = ec
	goto j
be:
	kP = 0
	ea = kP
	eb = 1265
	ec = kP
	goto ae
af:
	ea = 0
	eb = h7
	ec = d9
	goto ae
bf:
	mH = i
	mI = 0
	mJ = kN
	mK = kO
	mL = h
	goto a0
bg:
	bQ = Fn948(m, d, -1, 1)
	a = m.M
	if bQ != 0 {
		goto dO
	}
	z = i
	A = Z
	B = 1276
	C = h
	goto b
bh:
	e = aV
	f = 1278
	goto a
ag:
	kw = 0
	ak = c
	N = d7
	aD = aY
	al = d
	am = g
	O = kw
	P = kw
	Q = aZ
	goto e
bi:
	if jV != 0 {
		goto dP
	}
	r0 = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[8])))
	r1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(r1)+72))
	if jX == 0 {
		goto dQ
	}
	r2 = m.T0[jX].(func(*base.Module, int32, int32) int32)(m, d, jW)
	a = m.M
	dY = r2
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dY
	cu = 0
	aJ = 1281
	if dY == cu {
		e = cu
		f = aJ
		goto a
	}
	jY = m.G1
	r4 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[1])))
	dZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[2])))
	r5 = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, r4, dZ, r5)
	a = m.M
	if bM == 0 {
		goto dS
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jZ {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = jZ + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bM
	aK = bM
dU:
	r9 = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[9])))
	sa = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(sa)+72))
	if j2 == 0 {
		goto dV
	}
	sb = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, aK, j1)
	a = m.M
	ad = sb
dW:
	if ad == 0 {
		e = cu
		f = aJ
		goto a
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j3 {
		goto bj
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j4
	if j4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bj:
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j5
	sd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	se = m.G32
	if sd == se {
		goto dX
	}
	ar = j5
	aL = ad
	cv = aE
	cw = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ar
	sf = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = sg
	sh = Fn772(m, aL, cv, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = sh
	if ar == 0 {
		goto ai
	}
	ka = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ka {
		goto ai
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kb
	if kb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	kc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < kc {
		goto bk
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kd
	if kd != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bk:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if ae != 0 {
		goto dY
	}
	e = 0
	f = aJ
	goto a
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hP
	jT = m.G1
	if aW != 0 {
		goto d0
	}
	jU = 29282
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jT + jU
	rX = m.G34
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_Format(m, rY, jT+55781, b+240)
	a = m.M
	ed = dF
	goto ad
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gS
	jR = m.G1
	if aG != 0 {
		goto d3
	}
	jS = 29282
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jR + jS
	rU = m.G34
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_Format(m, rV, jR+55781, b+80)
	a = m.M
	goto aU
a1:
	if fW == 0 {
		goto d5
	}
	rT = m.G26
	jV = base.B2i32(c == rT)
	goto bi
dg:
	o9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pa = m.G33
	if o9 != pa {
		goto d6
	}
	pb = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if pb != 1 {
		goto d7
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)+16))
	df = bl & 32
	f3 = int32(uint32(bl)>>2) & 7
	if f3 == 1 {
		goto d8
	}
	if f3 != 2 {
		goto d9
	}
	if df == 0 {
		goto ea
	}
	if bl&64 != 0 {
		goto eb
	}
	f4 = 28
ec:
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(o+f4))))
	bm = pc
s:
	if bm == 34 {
		bn = f1
		goto q
	}
d7:
	bn = 1
	goto q
d6:
	f8 = 0
	pk = m.Env.PyObject_RichCompare(m, o, f2, int32(3))
	a = m.M
	f9 = Fn963(m, pk)
	a = m.M
	if f9 < f8 {
		e = f8
		f = f0
		goto a
	}
	bn = f9
	goto q
d9:
	if df == 0 {
		goto ed
	}
	if bl&64 != 0 {
		goto ee
	}
	f6 = 28
ef:
	f7 = o + f6
eg:
	pj = *(*int32)(unsafe.Add(a, uint32(f7)))
	bm = pj
	goto s
ea:
	pg = *(*int32)(unsafe.Add(a, uint32(o)+28))
	ph = int32(*(*uint16)(unsafe.Add(a, uint32(pg))))
	bm = ph
	goto s
d8:
	if df == 0 {
		goto eh
	}
	if bl&64 != 0 {
		goto ei
	}
	f5 = 28
ej:
	pd = int32(*(*uint8)(unsafe.Add(a, uint32(o+f5))))
	bm = pd
	goto s
eb:
	f4 = 20
	goto ec
eh:
	pe = *(*int32)(unsafe.Add(a, uint32(o)+28))
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(pe))))
	bm = pf
	goto s
ei:
	f5 = 20
	goto ej
ed:
	pi = *(*int32)(unsafe.Add(a, uint32(o)+28))
	f7 = pi
	goto eg
ee:
	f6 = 20
	goto ef
dh:
	gf = m.Env.PyErr_Occurred(m)
	a = m.M
	if gf == 0 {
		goto ek
	}
	pn = m.G20
	po = *(*int32)(unsafe.Add(a, uint32(pn)))
	pp = m.Env.PyErr_GivenExceptionMatches(m, gf, po)
	a = m.M
	if pp == 0 {
		m3 = cb
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	dh = Fn783(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dh
	if dh == 0 {
		e = bo
		f = cb
		goto a
	}
	bq = dh
	goto dj
dk:
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+56))
	if g4 == 0 {
		goto el
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+4))
	if g5 != 0 {
		goto em
	}
el:
	pN = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = pN
	pO = m.G1
	pP = m.G16
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.Env.PyErr_Format(m, pQ, pO+71878, b+96)
	a = m.M
	g6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g6
	e = g6
	f = 1261
	goto a
dl:
	gp = m.Env.PyErr_Occurred(m)
	a = m.M
	if gp == 0 {
		goto en
	}
	ps = m.G20
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = m.Env.PyErr_GivenExceptionMatches(m, gp, pt)
	a = m.M
	if pu == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	gq = Fn783(m, di)
	a = m.M
	if gq == 0 {
		goto aT
	}
	V = gq
	goto a5
dm:
	cc = *(*int32)(unsafe.Add(a, uint32(V)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = cc
	dj = *(*int32)(unsafe.Add(a, uint32(V)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gr {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gr + 1
eo:
	gs = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gs {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = gs + 1
ep:
	gt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gt {
		goto bl
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gu
	if gu != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bl:
	gv = 2
	gw = cc
	gx = b + 264
	bs = dj
	goto dn
dp:
	D = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if D == 0 {
		e = ce
		f = aF
		goto a
	}
	gP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gP {
		goto bm
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gQ
	if gQ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bm:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dp
	pI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(pI)+112))
	aG = m.T0[dq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	if aG == dp {
		gS = dp
		goto eq
	}
	gR = m.T0[dq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gR
	if gR != 0 {
		goto er
	}
	gS = 1
eq:
	gT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gT {
		goto bn
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gU
	if gU != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bn:
	gV = 0
	pJ = Fn1035(m)
	a = m.M
	if pJ == gV {
		goto d2
	}
	goto aU
es:
	cf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	gL = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gL {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gL + 1
et:
	dn = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dn
	gM = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < gM {
		do = cf
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = gM + 1
	do = cf
	goto a8
a7:
	if bt < 3 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	pB = m.G1
	pC = m.G34
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = m.Env.PyErr_Format(m, pD, pB+107006, b+48)
	a = m.M
	e = ce
	f = aF
	goto a
do:
	gI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if gI == 2 {
		goto es
	}
	bt = gI
	goto a7
eu:
	dm = 0
	if bt < dm {
		e = dm
		f = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	gJ = m.G1
	if bt == 1 {
		goto ev
	}
	gK = 29282
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gJ + gK
	pF = m.G34
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_Format(m, pG, gJ+55781, b+64)
	a = m.M
	e = dm
	f = aF
	goto a
ev:
	gK = 107542
	goto ew
er:
	gW = 0
	pK = m.T0[dq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	pL = Fn1038(m, pK, 2)
	a = m.M
	if !(gW <= pL) {
		ak = c
		N = gW
		aD = aF
		al = d
		am = g
		O = 0
		P = aG
		Q = D
		goto e
	}
	gX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gX {
		cg = aG
		goto V
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gY
	if gY != 0 {
		cg = aG
		goto V
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cg = aG
	goto V
em:
	pS = m.G1
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[11])))
	J = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, c, pT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = J
	dr = 1261
	if J == 0 {
		e = aV
		f = dr
		goto a
	}
	pU = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[12])))
	pV = m.G5
	if bu != pV {
		goto ex
	}
	pW = m.G5
	if J != pW {
		goto t
	}
	bv = 1
u:
	ha = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ha {
		goto bo
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hb
	if hb != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bo:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hc
	if bv == hc {
		goto ey
	}
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	p6 = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	du = p6
ez:
	aH = *(*int32)(unsafe.Add(a, uint32(du)))
	if aH == 0 {
		goto eA
	}
	p7 = m.G5
	if aH != p7 {
		goto eB
	}
eA:
	hd = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if hd != 0 {
		du = hd
		goto ez
	}
	dv = 0
	aI = dv
	w = dv
	x = dv
eC:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hg
	hh = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[1])))
	dx = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[13])))
	qa = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, p9, dx, qa)
	a = m.M
	if bw == hg {
		goto eD
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < hi {
		X = bw
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = hi + 1
	X = bw
bp:
	qe = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qf = m.G32
	if qe == qf {
		goto eE
	}
	hp = 0
	bx = X
	hq = -2147483647
	hr = aE
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = hp
	qg = Fn772(m, bx, hr, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = qg
	ci = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if ci == 0 {
		goto aj
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hs {
		goto aj
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ht
	if ht != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hu {
		goto bq
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = hv
	if hv != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bq:
	s = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if s != 0 {
		goto eG
	}
	kQ = c
	kR = 1264
	kS = g
	goto bd
eH:
	p5 = m.Env.PyUnicode_Equal(m, J, bu)
	a = m.M
	bv = base.B2i32(p5 != 0)
	goto u
t:
	W = m.Env.PyObject_RichCompare(m, J, bu, int32(2))
	a = m.M
	if W == 0 {
		e = aV
		f = dr
		goto a
	}
	p0 = m.G26
	if W == p0 {
		goto br
	}
	p1 = m.G14
	if W == p1 {
		goto br
	}
	p2 = m.G5
	if W != p2 {
		goto eI
	}
br:
	p3 = m.G26
	dt = base.B2i32(W == p3)
eJ:
	g7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g7 {
		goto bs
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g8
	if g8 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bs:
	g9 = 0
	if g9 <= dt {
		bv = dt
		goto u
	}
	m5 = 0
	m6 = dr
	m7 = g9
	goto aR
ex:
	ds = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pX = m.G25
	if ds == pX {
		goto t
	}
	pY = m.G27
	if ds != pY {
		goto eK
	}
	if J != bu {
		goto t
	}
	bv = 1
	goto u
eK:
	pZ = m.G33
	if ds != pZ {
		goto t
	}
	if J != bu {
		goto eH
	}
	bv = 1
	goto u
eI:
	p4 = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	dt = p4
	goto eJ
ey:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = i1
	i2 = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[1])))
	dQ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[14])))
	ru = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, rt, dQ, ru)
	a = m.M
	if bG == i1 {
		goto eL
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < i3 {
		ac = bG
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = i3 + 1
	ac = bG
bt:
	ry = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	rz = m.G32
	if ry == rz {
		goto eM
	}
	ja = -2147483647
	jb = 0
	jc = aE
	bH = ac
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = jb
	rA = Fn772(m, bH, jc, ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = rA
	cq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cq == 0 {
		goto ak
	}
	jd = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jd {
		goto ak
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = je
	if je != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	jf = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jf {
		goto bu
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jg
	if jg != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bu:
	cr = 0
	aY = 1278
	t = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if t == cr {
		e = cr
		f = aY
		goto a
	}
	jh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	rB = m.G13
	if jh == rB {
		goto eO
	}
	rC = m.G11
	if jh != rC {
		goto eP
	}
	ji = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if ji != 2 {
		bI = ji
		goto bv
	}
	jj = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < jk {
		jl = jj
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = jk + 1
	rD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	jl = rD
eQ:
	dT = *(*int32)(unsafe.Add(a, uint32(jl)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jm {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = jm + 1
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dT
	bJ = dS
bw:
	js = *(*int32)(unsafe.Add(a, uint32(t)))
	if js <= 1073741823 {
		goto eS
	}
	bK = b + 280
	bL = bJ
v:
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(bK))) = jK
	if g == jK {
		goto al
	}
	jL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jL {
		goto al
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = jM
	if jM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
al:
	rS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	jN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jN {
		goto bx
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jO
	if jO != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	u = rS
	j = bL
	goto d
eB:
	he = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < he {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = he + 1
eT:
	dw = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hf {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hf + 1
eU:
	p8 = m.Env.PyException_GetTraceback(m, aH)
	a = m.M
	aI = aH
	w = dw
	x = p8
	goto eC
eD:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto eV
	}
	qb = m.G20
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = m.Env.PyErr_GivenExceptionMatches(m, hj, qc)
	a = m.M
	if qd == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eV:
	hk = Fn783(m, dx)
	a = m.M
	if hk == 0 {
		goto ac
	}
	X = hk
	goto bp
eE:
	ch = *(*int32)(unsafe.Add(a, uint32(X)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ch
	dy = *(*int32)(unsafe.Add(a, uint32(X)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hl {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = hl + 1
eW:
	hm = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hm {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = hm + 1
eX:
	hn = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hn {
		goto by
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ho
	if ho != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
by:
	hp = ch
	bx = dy
	hq = 2
	hr = b + 264
	goto eF
eG:
	hw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	qh = m.G13
	if hw == qh {
		goto eY
	}
	qi = m.G11
	if hw != qi {
		goto eZ
	}
	hx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if hx != 2 {
		by = hx
		goto bz
	}
	hy = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hz {
		hA = hy
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = hz + 1
	qj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hA = qj
e0:
	dA = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hB {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = hB + 1
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dA
	dC = dz
bA:
	hI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hI {
		goto bB
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hJ
	if hJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	h = dC
am:
	if g == 0 {
		goto an
	}
	hU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hU {
		goto an
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hV
	if hV != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
an:
	i = *(*int32)(unsafe.Add(a, uint32(b)+280))
	hW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hW {
		goto bC
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hX
	if hX != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bC:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hY
	qv = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[8])))
	qw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(qw)+72))
	if h0 == hY {
		goto e2
	}
	qx = m.T0[h0].(func(*base.Module, int32, int32) int32)(m, d, hZ)
	a = m.M
	y = qx
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = y
	if y != 0 {
		goto e4
	}
	kQ = i
	kR = 1265
	kS = h
	goto bd
eZ:
	hK = 1264
	E = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if E != 0 {
		goto e5
	}
	hL = 0
	at = hL
	au = c
	av = hK
	aw = g
	ax = hL
	goto j
e6:
	cj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hG {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = hG + 1
e7:
	dB = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dB
	hH = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < hH {
		dC = cj
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = hH + 1
	dC = cj
	goto bA
bz:
	if by < 3 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = 2
	qk = m.G1
	ql = m.G34
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = m.Env.PyErr_Format(m, qm, qk+107006, b+208)
	a = m.M
	goto ac
eY:
	hC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if hC == 2 {
		goto e6
	}
	by = hC
	goto bz
e8:
	hD = 0
	if by < hD {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = by
	hE = m.G1
	if by == 1 {
		goto fa
	}
	hF = 29282
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hE + hF
	qo = m.G34
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.Env.PyErr_Format(m, qp, hE+55781, b+224)
	a = m.M
e9:
	at = 0
	au = c
	av = 1264
	aw = g
	ax = hD
	goto j
fa:
	hF = 107542
	goto fb
e5:
	hM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hM {
		goto bD
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hN
	if hN != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bD:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dD
	qr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(qr)+112))
	aW = m.T0[dE].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	if aW == dD {
		hP = dD
		goto fc
	}
	hO = m.T0[dE].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hO
	if hO != 0 {
		goto fd
	}
	hP = 1
fc:
	hQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hQ {
		goto bE
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hR
	if hR != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bE:
	dF = 0
	qs = Fn1035(m)
	a = m.M
	if qs == dF {
		goto dZ
	}
	ed = dF
	goto ad
fd:
	qt = m.T0[dE].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	qu = Fn1038(m, qt, 2)
	a = m.M
	if qu < 0 {
		ed = E
		goto ad
	}
	hS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hS {
		h = aW
		goto am
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = hT
	if hT != 0 {
		h = aW
		goto am
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	h = aW
	goto am
e2:
	qy = m.Env.PyObject_GetAttr(m, d, hZ)
	a = m.M
	y = qy
	goto e3
e4:
	h1 = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[1])))
	dG = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[2])))
	qA = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, qz, dG, qA)
	a = m.M
	if bz == 0 {
		goto fe
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < h2 {
		Y = bz
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = h2 + 1
	Y = bz
bF:
	qE = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[9])))
	qF = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	h6 = *(*int32)(unsafe.Add(a, uint32(qF)+72))
	if h6 == 0 {
		goto ff
	}
	qG = m.T0[h6].(func(*base.Module, int32, int32) int32)(m, Y, h5)
	a = m.M
	R = qG
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = R
	h7 = 1265
	if R != 0 {
		goto fh
	}
	ea = Y
	eb = h7
	ec = 0
	goto ae
fe:
	h3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h3 == 0 {
		goto fi
	}
	qB = m.G20
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = m.Env.PyErr_GivenExceptionMatches(m, h3, qC)
	a = m.M
	if qD == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fi:
	h4 = Fn783(m, dG)
	a = m.M
	if h4 == 0 {
		goto be
	}
	Y = h4
	goto bF
ff:
	qH = m.Env.PyObject_GetAttr(m, Y, h5)
	a = m.M
	R = qH
	goto fg
fh:
	h8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < h8 {
		goto bG
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = h9
	if h9 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bG:
	qI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	qJ = m.G32
	if qI == qJ {
		goto fj
	}
	ie = -2147483647
	bA = R
	aX = 0
	ig = aE
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aX
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = qL
	S = Fn772(m, bA, ig, ie)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = S
	if aX == 0 {
		goto ao
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < ih {
		goto ao
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = ii
	if ii != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ao:
	ij = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ij {
		goto bH
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ik
	if ik != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
bH:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dI
	if S == dI {
		d9 = dI
		goto af
	}
	qM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	qN = m.G11
	if qM != qN {
		goto fl
	}
	il = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if il <= cl {
		goto bI
	}
	if cl <= il>>1 {
		goto bI
	}
	im = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < im {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = im + 1
fm:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cl + 1
	qO = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(qO+cl<<2))) = S
w:
	iq = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iq {
		goto bJ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ir
	if ir != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < is {
		goto bK
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = it
	if it != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bK:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = iu
	if w == iu {
		goto ap
	}
	iv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iv {
		goto ap
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iw
	if iw != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ap:
	if aI == 0 {
		goto aq
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ix {
		goto aq
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = iy
	if iy != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	if x == 0 {
		goto ar
	}
	iz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iz {
		goto ar
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iA
	if iA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ar:
	Z = 0
	iB = m.Env.PyObject_Size(m, d)
	a = m.M
	if iB != -1 {
		goto fn
	}
	z = i
	A = Z
	B = 1272
	C = h
	goto b
fj:
	ck = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ia {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = ia + 1
fo:
	ib = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ib {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ib + 1
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = ck
	ic = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ic {
		goto bL
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = id
	if id != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bL:
	ie = 2
	bA = ck
	aX = dH
	ig = b + 264
	goto fk
fl:
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = y
	dJ = 0
	cm = m.Env.PyObject_VectorcallMethod(m, qR, b+264, int32(-2147483646), dJ)
	a = m.M
	if cm == dJ {
		d9 = dJ
		goto af
	}
	io = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < io {
		goto w
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ip
	if ip != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto w
bI:
	in = 0
	qP = m.Env.PyList_Append(m, y, S)
	a = m.M
	if qP < in {
		d9 = in
		goto af
	}
	goto w
fn:
	if iB < 2 {
		u = i
		j = h
		goto d
	}
	ap = Fn948(m, d, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = ap
	cn = 1273
	if ap == 0 {
		z = i
		A = Z
		B = cn
		C = h
		goto b
	}
	qS = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[17])))
	qT = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(qT)+72))
	if iD == 0 {
		goto fq
	}
	qU = m.T0[iD].(func(*base.Module, int32, int32) int32)(m, ap, iC)
	a = m.M
	F = qU
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = F
	if F == 0 {
		z = i
		A = Z
		B = cn
		C = h
		goto b
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iE {
		goto bM
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iF
	if iF != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	qW = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[18])))
	qX = m.G5
	if bB != qX {
		goto fs
	}
	qY = m.G5
	if F != qY {
		goto x
	}
	bC = 1
y:
	iJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iJ {
		goto bN
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iK
	if iK != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bN:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iL
	if bC == iL {
		u = i
		j = h
		goto d
	}
	aq = Fn948(m, d, -2, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aq
	co = 1274
	if aq == 0 {
		z = i
		A = Z
		B = co
		C = h
		goto b
	}
	q8 = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(q8)+uint32(_consts[17])))
	q9 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(q9)+72))
	if iN == 0 {
		goto ft
	}
	ra = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, aq, iM)
	a = m.M
	G = ra
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = G
	if G == 0 {
		z = i
		A = Z
		B = co
		C = h
		goto b
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iO {
		goto bO
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iP
	if iP != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	rc = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[19])))
	rd = m.G5
	if bD != rd {
		goto fv
	}
	re = m.G5
	if G != re {
		goto z
	}
	bE = 1
A:
	iT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iT {
		goto bP
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iU
	if iU != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bP:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = iV
	if bE == iV {
		u = i
		j = h
		goto d
	}
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = iW
	iX = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[1])))
	dO = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[20])))
	rp = *(*int32)(unsafe.Add(a, uint32(dO)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, ro, dO, rp)
	a = m.M
	if bF == iW {
		goto fw
	}
	iY = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iY {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iY + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = bF
	as = bF
	goto bg
fq:
	qV = m.Env.PyObject_GetAttr(m, ap, iC)
	a = m.M
	F = qV
	goto fr
fy:
	q7 = m.Env.PyUnicode_Equal(m, F, bB)
	a = m.M
	bC = base.B2i32(q7 != 0)
	goto y
x:
	aa = m.Env.PyObject_RichCompare(m, F, bB, int32(2))
	a = m.M
	if aa == 0 {
		z = i
		A = Z
		B = cn
		C = h
		goto b
	}
	q2 = m.G26
	if aa == q2 {
		goto bQ
	}
	q3 = m.G14
	if aa == q3 {
		goto bQ
	}
	q4 = m.G5
	if aa != q4 {
		goto fz
	}
bQ:
	q5 = m.G26
	dL = base.B2i32(aa == q5)
fA:
	iG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iG {
		goto bR
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iH
	if iH != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bR:
	iI = 0
	if iI <= dL {
		bC = dL
		goto y
	}
	kN = cn
	kO = iI
	goto bf
fs:
	dK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	qZ = m.G25
	if dK == qZ {
		goto x
	}
	q0 = m.G27
	if dK != q0 {
		goto fB
	}
	if F != bB {
		goto x
	}
	bC = 1
	goto y
fB:
	q1 = m.G33
	if dK != q1 {
		goto x
	}
	if F != bB {
		goto fy
	}
	bC = 1
	goto y
fz:
	q6 = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	dL = q6
	goto fA
ft:
	rb = m.Env.PyObject_GetAttr(m, aq, iM)
	a = m.M
	G = rb
	goto fu
fC:
	rn = m.Env.PyUnicode_Equal(m, G, bD)
	a = m.M
	bE = base.B2i32(rn != 0)
	goto A
z:
	ab = m.Env.PyObject_RichCompare(m, G, bD, int32(2))
	a = m.M
	if ab == 0 {
		z = i
		A = Z
		B = co
		C = h
		goto b
	}
	ri = m.G26
	if ab == ri {
		goto bS
	}
	rj = m.G14
	if ab == rj {
		goto bS
	}
	rk = m.G5
	if ab != rk {
		goto fD
	}
bS:
	rl = m.G26
	dN = base.B2i32(ab == rl)
fE:
	iQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iQ {
		goto bT
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iR
	if iR != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bT:
	iS = 0
	if dN < iS {
		kN = co
		kO = iS
		goto bf
	}
	bE = dN
	goto A
fv:
	dM = *(*int32)(unsafe.Add(a, uint32(G)+4))
	rf = m.G25
	if dM == rf {
		goto z
	}
	rg = m.G27
	if dM != rg {
		goto fF
	}
	if G != bD {
		goto z
	}
	bE = 1
	goto A
fF:
	rh = m.G33
	if dM != rh {
		goto z
	}
	if G != bD {
		goto fC
	}
	bE = 1
	goto A
fD:
	rm = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	dN = rm
	goto fE
fw:
	iZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if iZ == 0 {
		goto bU
	}
	rq = m.G20
	rr = *(*int32)(unsafe.Add(a, uint32(rq)))
	rs = m.Env.PyErr_GivenExceptionMatches(m, iZ, rr)
	a = m.M
	if rs != 0 {
		goto fG
	}
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = i0
	z = i
	A = i0
	B = 1275
	C = h
	goto b
bU:
	dP = Fn783(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dP
	if dP != 0 {
		as = dP
		goto bg
	}
	z = i
	A = Z
	B = 1275
	C = h
	goto b
fG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bU
eL:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto fH
	}
	rv = m.G20
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_GivenExceptionMatches(m, i4, rw)
	a = m.M
	if rx == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fH:
	i5 = Fn783(m, dQ)
	a = m.M
	if i5 == 0 {
		goto bh
	}
	ac = i5
	goto bt
eM:
	cp = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cp
	dR = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i6 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = i6 + 1
fI:
	i7 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < i7 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = i7 + 1
fJ:
	i8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i8 {
		goto bV
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = i9
	if i9 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bV:
	ja = 2
	jb = cp
	jc = b + 264
	bH = dR
	goto eN
bW:
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
	bK = jH
	bL = jJ
	goto v
eS:
	jF = js + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jF
	jG = b + 280
	if jF != 0 {
		bK = jG
		bL = bJ
		goto v
	}
	jH = jG
	jI = t
	jJ = bJ
	goto bW
eP:
	H = m.Env.PyObject_GetIter(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = H
	if H == 0 {
		e = cr
		f = aY
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jt {
		goto bX
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ju
	if ju != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bX:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = dW
	rL = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(rL)+112))
	aZ = m.T0[dX].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if aZ == dW {
		jw = dW
		goto fK
	}
	jv = m.T0[dX].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = jv
	if jv != 0 {
		goto fL
	}
	jw = 1
fK:
	jx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jx {
		goto bY
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jy
	if jy != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bY:
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ct
	rM = Fn1035(m)
	a = m.M
	if rM == ct {
		goto fM
	}
	d7 = ct
	goto ag
fN:
	cs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	jq = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jq {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = jq + 1
fO:
	dV = *(*int32)(unsafe.Add(a, uint32(t)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = dV
	jr = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < jr {
		bJ = cs
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = jr + 1
	bJ = cs
	goto bw
bv:
	if bI < 3 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 2
	rE = m.G1
	rF = m.G34
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_Format(m, rG, rE+107006, b+112)
	a = m.M
	e = cr
	f = aY
	goto a
eO:
	jn = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if jn == 2 {
		goto fN
	}
	bI = jn
	goto bv
fP:
	dU = 0
	if bI < dU {
		e = dU
		f = aY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bI
	jo = m.G1
	if bI == 1 {
		goto fQ
	}
	jp = 29282
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jo + jp
	rI = m.G34
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_Format(m, rJ, jo+55781, b+128)
	a = m.M
	e = dU
	f = aY
	goto a
fQ:
	jp = 107542
	goto fR
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jw
	jD = m.G1
	if aZ != 0 {
		goto fS
	}
	jE = 29282
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jD + jE
	rP = m.G34
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = m.Env.PyErr_Format(m, rQ, jD+55781, b+144)
	a = m.M
	d7 = ct
	goto ag
fL:
	jz = 0
	rN = m.T0[dX].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	rO = Fn1038(m, rN, 2)
	a = m.M
	if rO < jz {
		d7 = jz
		goto ag
	}
	jA = *(*int32)(unsafe.Add(a, uint32(H)))
	if !(jA <= 1073741823) {
		bK = b + 284
		bL = aZ
		goto v
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jB
	jC = b + 284
	if jB == 0 {
		jH = jC
		jI = H
		jJ = aZ
		goto bW
	}
	bK = jC
	bL = aZ
	goto v
fS:
	jE = 107542
	goto fT
d5:
	jP = 0
	jQ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if jP <= jQ {
		jV = jQ
		goto bi
	}
	e = jP
	f = 1280
	goto a
d3:
	jS = 107542
	goto d4
d0:
	jU = 107542
	goto d1
dP:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+56))
	if kr == 0 {
		goto fU
	}
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+4))
	if ks != 0 {
		goto fV
	}
fU:
	sp = *(*int32)(unsafe.Add(a, uint32(kq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = sp
	sq = m.G1
	sr = m.G16
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = m.Env.PyErr_Format(m, ss, sq+71878, b+32)
	a = m.M
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = kt
	e = kt
	f = 1284
	goto a
dQ:
	r3 = m.Env.PyObject_GetAttr(m, d, jW)
	a = m.M
	dY = r3
	goto dR
dS:
	j0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j0 == 0 {
		goto fW
	}
	r6 = m.G20
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)))
	r8 = m.Env.PyErr_GivenExceptionMatches(m, j0, r7)
	a = m.M
	if r8 == 0 {
		m3 = aJ
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fW:
	d0 = Fn783(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d0
	if d0 == 0 {
		e = cu
		f = aJ
		goto a
	}
	aK = d0
	goto dU
dV:
	sc = m.Env.PyObject_GetAttr(m, aK, j1)
	a = m.M
	ad = sc
	goto dW
dX:
	bN = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < j6 {
		goto fX
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = j6 + 1
fX:
	j7 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < j7 {
		goto fY
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = j7 + 1
fY:
	d1 = 2
	d2 = b + 264
	j8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < j8 {
		ar = bO
		aL = bN
		cv = d2
		cw = d1
		goto ah
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = j9
	if j9 != 0 {
		ar = bO
		aL = bN
		cv = d2
		cw = d1
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	ar = bO
	aL = bN
	cv = d2
	cw = d1
	goto ah
dY:
	T = *(*int32)(unsafe.Add(a, uint32(b)+280))
	si = *(*int32)(unsafe.Add(a, uint32(T)+4))
	sj = m.G11
	if si != sj {
		goto fZ
	}
	ke = *(*int32)(unsafe.Add(a, uint32(T)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if ke <= cx {
		goto bZ
	}
	if cx <= ke>>1 {
		goto bZ
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < kf {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = kf + 1
f0:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cx + 1
	sk = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(sk+cx<<2))) = ae
B:
	kj = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < kj {
		goto b0
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = kk
	if kk != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b0:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < km {
		goto b1
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = kn
	if kn != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
b1:
	cz = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cz
	if cz != 0 {
		goto f1
	}
	e = kl
	f = 1283
	goto a
fZ:
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = T
	d3 = 0
	cy = m.Env.PyObject_VectorcallMethod(m, sn, b+264, int32(-2147483646), d3)
	a = m.M
	if cy == d3 {
		e = d3
		f = aJ
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kh {
		goto B
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ki
	if ki != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	goto B
bZ:
	kg = 0
	sl = m.Env.PyList_Append(m, T, ae)
	a = m.M
	if sl < kg {
		e = kg
		f = aJ
		goto a
	}
	goto B
f1:
	ko = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ko {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ko + 1
f2:
	*(*int32)(unsafe.Add(a, uint32(cz)+16)) = d
	kp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < kp {
		d4 = cz
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = kp + 1
	so = *(*int32)(unsafe.Add(a, uint32(b)+276))
	d4 = so
f3:
	*(*int32)(unsafe.Add(a, uint32(d4)+20)) = c
	eA = b + 276
	eB = c
	eC = d4
	eD = g
	goto T
fV:
	su = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[5])))
	d5 = m.T0[ks].(func(*base.Module, int32, int32) int32)(m, c, sv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d5
	d6 = 0
	ku = 1284
	if d5 == d6 {
		e = d6
		f = ku
		goto a
	}
	bP = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = bP
	if bP == 0 {
		e = d6
		f = ku
		goto a
	}
	kv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kv {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = kv + 1
f4:
	*(*int32)(unsafe.Add(a, uint32(bP)+20)) = d5
	*(*int32)(unsafe.Add(a, uint32(bP)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = 0
	eA = b + 280
	eB = c
	eC = bP
	eD = g
	goto T
dO:
	sw = *(*int32)(unsafe.Add(a, uint32(as)+4))
	sx = m.G32
	if sw == sx {
		goto f5
	}
	a0 = 0
	bR = as
	kB = -2147483646
	kC = aE
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a0
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sz
	a1 = Fn772(m, bR, kC, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a1
	if a0 == 0 {
		goto as
	}
	kD = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kD {
		goto as
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kE
	if kE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	kF = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kF {
		goto b2
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kG
	if kG != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
b2:
	kH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kH {
		goto b3
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kI
	if kI != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
b3:
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = d8
	kJ = 1275
	if a1 == d8 {
		z = i
		A = d8
		B = kJ
		C = h
		goto b
	}
	kK = 0
	sA = Fn1016(m, d, -1, a1, 1)
	a = m.M
	if sA < kK {
		z = i
		A = kK
		B = kJ
		C = h
		goto b
	}
	kL = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kL {
		goto b4
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kM
	if kM != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = 0
	u = i
	j = h
	goto d
f5:
	cA = *(*int32)(unsafe.Add(a, uint32(as)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(as)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kx {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = kx + 1
f7:
	ky = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ky {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = ky + 1
f8:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = cB
	kz = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kz {
		goto b5
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kA
	if kA != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b5:
	a0 = cA
	bR = cB
	kB = 3
	kC = b + 264
	goto f6
dJ:
	a3 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a3
	k8 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < k8 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = k8 + 1
f9:
	a4 = *(*int32)(unsafe.Add(a, uint32(az)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a4
	if a4 == 0 {
		ah = 0
		k = a3
		goto aa
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < k9 {
		ah = a4
		k = a3
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = k9 + 1
	ah = a4
	k = a3
	goto aa
dK:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto ga
	}
	sD = m.G20
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_GivenExceptionMatches(m, lc, sE)
	a = m.M
	if sF == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ga:
	ld = Fn783(m, ef)
	a = m.M
	if ld == 0 {
		goto aV
	}
	ai = ld
	goto bc
dL:
	sJ = m.Env.PyObject_GetAttr(m, ai, le)
	a = m.M
	p = sJ
	goto dM
dN:
	lh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < lh {
		goto b6
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = li
	if li != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b6:
	if k == p {
		cG = 1
		goto at
	}
	sK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	sL = *(*int32)(unsafe.Add(a, uint32(sK)+84))
	if -1 < sL {
		goto au
	}
	sM = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if sM&64 == 0 {
		goto au
	}
	sN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lj = *(*int32)(unsafe.Add(a, uint32(sN)+84))
	if -1 < lj {
		goto b7
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if sO&64 == 0 {
		goto b7
	}
	lk = 1
	if k == p {
		bT = lk
		goto k
	}
	eg = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if eg == 0 {
		goto gb
	}
	ll = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	if 1 <= ll {
		goto gc
	}
	lp = 0
gd:
	cG = lp
at:
	lx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lx {
		goto b8
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ly
	if ly != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
b8:
	if az == 0 {
		goto b9
	}
	sX = *(*int32)(unsafe.Add(a, uint32(az)+20))
	if sX == ah {
		goto b9
	}
	sY = m.Env.PyException_SetTraceback(m, az, ah)
	a = m.M
b9:
	cH = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = az
	if cH == 0 {
		goto av
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < lz {
		goto av
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = lA
	if lA != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
av:
	if k == 0 {
		goto aw
	}
	lB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lB {
		goto aw
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = lC
	if lC != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aw:
	if ah == 0 {
		goto ax
	}
	lD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < lD {
		goto ax
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = lE
	if lE != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ax:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = a6
	if cG == a6 {
		mT = a6
		mU = a2
		goto aW
	}
	cI = m.G1
	Fn780(m, cI+59044, a2, cI+2244)
	a = m.M
	Fn941(m, ao, b+276, b+284, b+280)
	a = m.M
	sZ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[1])))
	er = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[14])))
	s0 = *(*int32)(unsafe.Add(a, uint32(er)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, sZ, er, s0)
	a = m.M
	if bV == 0 {
		goto ge
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lF {
		aj = bV
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = lF + 1
	aj = bV
ca:
	s4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	s5 = m.G32
	if s4 == s5 {
		goto gf
	}
	bW = aj
	a7 = 0
	lM = -2147483647
	lN = aE
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = a7
	q = Fn772(m, bW, lN, lM)
	a = m.M
	if a7 == 0 {
		goto ay
	}
	lO = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lO {
		goto ay
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lP
	if lP != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ay:
	lQ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < lQ {
		goto cb
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lR
	if lR != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cb:
	cJ = 0
	bX = 1269
	if q == cJ {
		mT = cJ
		mU = bX
		goto aW
	}
	lS = *(*int32)(unsafe.Add(a, uint32(q)+4))
	s6 = m.G13
	if lS == s6 {
		goto gh
	}
	s7 = m.G11
	if lS != s7 {
		goto gi
	}
	lT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lT != 2 {
		bY = lT
		goto cc
	}
	lU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(lU)))
	lV = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lV {
		lW = lU
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = lV + 1
	s8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	lW = s8
gj:
	eu = *(*int32)(unsafe.Add(a, uint32(lW)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(eu)))
	if lX <= 1073741823 {
		ex = eu
		l4 = lX
		l5 = cK
		goto cd
	}
	bZ = eu
	b0 = cK
ce:
	l6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < l6 {
		aB = bZ
		aC = b0
		goto C
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = l7
	if l7 == 0 {
		me = bZ
		mf = q
		mg = b0
		goto cf
	}
	aB = bZ
	aC = b0
C:
	if ag == 0 {
		goto az
	}
	mh = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mh {
		goto az
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mi
	if mi != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
az:
	mj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mj {
		goto cg
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mk
	if mk != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cg:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if cN == 0 {
		goto aA
	}
	ml = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < ml {
		goto aA
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = mm
	if mm != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aA:
	mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mn
	cO = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if cO == mn {
		goto aB
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < mo {
		goto aB
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = mp
	if mp != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aB:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = mq
	cP = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if cP == mq {
		goto aC
	}
	mr = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mr {
		goto aC
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ms
	if ms != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aC:
	mt = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	cQ = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(mt))) = aI
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = mu
	if cQ == mu {
		goto aD
	}
	mv = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < mv {
		goto aD
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = mw
	if mw != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aD:
	if w == 0 {
		goto aE
	}
	mx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < mx {
		goto aE
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = my
	if my != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aE:
	if x == 0 {
		u = aB
		j = aC
		goto d
	}
	mz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < mz {
		u = aB
		j = aC
		goto d
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = mA
	if mA != 0 {
		u = aB
		j = aC
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	u = aB
	j = aC
	goto d
au:
	sW = m.Env.PyErr_GivenExceptionMatches(m, k, p)
	a = m.M
	cG = sW
	goto at
b7:
	if lj&67108864 == 0 {
		goto au
	}
	ek = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if 1 <= ek {
		goto gk
	}
	eq = 0
ch:
	cG = eq
	goto at
k:
	lp = bT
	goto gd
gb:
	ej = k
gl:
	if ej == 0 {
		goto gm
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ej)+128))
	if lo != p {
		ej = lo
		goto gl
	}
	bT = lk
	goto k
gc:
	eh = eg + 16
	ei = ll + -1
gn:
	lm = *(*int32)(unsafe.Add(a, uint32(eh)))
	ln = base.B2i32(lm == p)
	if lm == p {
		bT = ln
		goto k
	}
	if ei != 0 {
		eh = eh + 4
		ei = ei + -1
		goto gn
	}
	bT = ln
	goto k
gm:
	sP = m.G23
	bT = base.B2i32(p == sP)
	goto k
gk:
	el = p + 16
	lq = ek
gp:
	sQ = *(*int32)(unsafe.Add(a, uint32(el)))
	if k == sQ {
		goto gq
	}
	lr = lq + -1
	if lr != 0 {
		el = el + 4
		lq = lr
		goto gp
	}
	em = 0
gr:
	a5 = *(*int32)(unsafe.Add(a, uint32(p+16+em<<2)))
	sR = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	sS = *(*int32)(unsafe.Add(a, uint32(sR)+84))
	if -1 < sS {
		goto l
	}
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+87)))
	if sT&64 == 0 {
		goto l
	}
	cF = 1
	if k == a5 {
		bU = cF
		goto m
	}
	en = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if en == 0 {
		goto gs
	}
	ls = *(*int32)(unsafe.Add(a, uint32(en)+8))
	if ls < 1 {
		goto l
	}
	eo = en + 16
	lt = ls
gt:
	sU = *(*int32)(unsafe.Add(a, uint32(eo)))
	if sU == a5 {
		bU = cF
		goto m
	}
	lu = lt + -1
	if lu == 0 {
		goto l
	}
	eo = eo + 4
	lt = lu
	goto gt
gq:
	eq = 1
	goto ch
m:
	eq = bU
	goto ch
gu:
	bU = 0
	goto m
l:
	lw = em + 1
	if lw != ek {
		em = lw
		goto gr
	}
	goto gu
gs:
	ep = k
gv:
	if ep == 0 {
		goto gw
	}
	lv = *(*int32)(unsafe.Add(a, uint32(ep)+128))
	if lv != a5 {
		ep = lv
		goto gv
	}
	bU = cF
	goto m
gw:
	sV = m.G23
	if a5 == sV {
		bU = cF
		goto m
	}
	goto l
ge:
	lG = m.Env.PyErr_Occurred(m)
	a = m.M
	if lG == 0 {
		goto gx
	}
	s1 = m.G20
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = m.Env.PyErr_GivenExceptionMatches(m, lG, s2)
	a = m.M
	if s3 == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gx:
	lH = Fn783(m, er)
	a = m.M
	if lH == 0 {
		goto aX
	}
	aj = lH
	goto ca
gf:
	es = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	et = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	lI = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < lI {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = lI + 1
gy:
	lJ = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < lJ {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = lJ + 1
gz:
	lK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < lK {
		goto ci
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = lL
	if lL != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ci:
	bW = es
	a7 = et
	lM = 2
	lN = b + 264
	goto gg
cf:
	m.Env.X_Py_Dealloc(m, mf)
	a = m.M
	aB = me
	aC = mg
	goto C
gA:
	l9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < l9 {
		goto cj
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ma
	if ma != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cj:
	tg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(tg)+112))
	aA = m.T0[ey].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if aA != 0 {
		goto gB
	}
	mN = 0
	goto aY
D:
	l8 = 0
	eG = cM
	eH = bX
	eI = l8
	eJ = q
	eK = l8
	goto P
gi:
	I = m.Env.PyObject_GetIter(m, q)
	a = m.M
	if I != 0 {
		goto gA
	}
	cM = cJ
	goto D
cd:
	*(*int32)(unsafe.Add(a, uint32(ex))) = l4 + 1
	bZ = ex
	b0 = l5
	goto ce
gC:
	cL = *(*int32)(unsafe.Add(a, uint32(q)+16))
	l2 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < l2 {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = l2 + 1
gD:
	ew = *(*int32)(unsafe.Add(a, uint32(q)+20))
	l3 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741824 <= l3 {
		bZ = ew
		b0 = cL
		goto ce
	}
	ex = ew
	l4 = l3
	l5 = cL
	goto cd
cc:
	if bY < 3 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 2
	s9 = m.G1
	ta = m.G34
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_Format(m, tb, s9+107006, b+160)
	a = m.M
	cM = cJ
	goto D
gh:
	lY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lY == 2 {
		goto gC
	}
	bY = lY
	goto cc
gE:
	ev = 0
	if bY < ev {
		cM = ev
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bY
	lZ = m.G1
	if bY == 1 {
		goto gF
	}
	l1 = 29282
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lZ + l1
	td = m.G34
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	tf = m.Env.PyErr_Format(m, te, lZ+55781, b+176)
	a = m.M
	cM = ev
	goto D
gF:
	l1 = 107542
	goto gG
gB:
	b1 = m.T0[ey].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if b1 == 0 {
		mN = 1
		goto aY
	}
	mb = 0
	th = m.T0[ey].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	ti = Fn1038(m, th, 2)
	a = m.M
	if !(mb <= ti) {
		eG = I
		eH = bX
		eI = b1
		eJ = mb
		eK = aA
		goto P
	}
	mc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mc {
		aB = b1
		aC = aA
		goto C
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = md
	if md != 0 {
		aB = b1
		aC = aA
		goto C
	}
	me = b1
	mf = I
	mg = aA
	goto cf
ck:
	z = u
	A = mG
	B = 1279
	C = j
	goto b
ds:
	tn = m.G1
	to = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = d
	ez = 0
	cS = m.Env.PyObject_VectorcallMethod(m, to, b+264, int32(-2147483646), ez)
	a = m.M
	if cS == ez {
		mG = ez
		goto ck
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < mE {
		c = u
		g = j
		goto p
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = mF
	if mF != 0 {
		c = u
		g = j
		goto p
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	goto du
bb:
	mD = 0
	tm = m.Env.PyList_Append(m, d, j)
	a = m.M
	if mD <= tm {
		c = u
		g = j
		goto p
	}
	mG = mD
	goto ck
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mN
	mQ = m.G1
	if aA != 0 {
		goto gH
	}
	mR = 29282
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mQ + mR
	tq = m.G34
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.Env.PyErr_Format(m, tr, mQ+55781, b+192)
	a = m.M
	a8 = eE
	a9 = bX
	ba = 0
	bb = aA
	goto f
gH:
	mR = 107542
	goto gI
cB:
	tw = m.Env.PyObject_GetAttr(m, aM, nc)
	a = m.M
	U = tw
	goto cC
cD:
	ne = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ne {
		goto cl
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nf
	if nf != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cl:
	tx = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aN
	ng = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ng {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ng + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = l0
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aN
	nh = 0
	b2 = m.Env.PyObject_VectorcallMethod(m, tz, b+264, int32(-2147483646), nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = b2
	ni = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ni {
		goto cm
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nj
	if nj != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cm:
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = nk
	if b2 == nk {
		goto gK
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	tA = m.G33
	if nl == tA {
		goto cn
	}
	tB = m.G5
	if b2 == tB {
		goto cn
	}
	nm = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(nl)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nm + 29556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tC
	tD = m.G16
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = m.Env.PyErr_Format(m, tE, nm+29047, b)
	a = m.M
gK:
	nD = nh
	nE = 1253
	nF = 0
	nG = U
	goto cE
cn:
	tG = *(*int32)(unsafe.Add(a, uint32(U)+4))
	tH = m.G32
	if tG == tH {
		goto gL
	}
	bc = 0
	nr = b + 268
	ns = -2147483647
	b3 = U
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = bc
	tI = Fn772(m, b3, nr, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = tI
	if bc == 0 {
		goto aF
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nt {
		goto aF
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nu
	if nu != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aF:
	eO = *(*int32)(unsafe.Add(a, uint32(b)+280))
	nv = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < nv {
		goto co
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = nw
	if nw != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
co:
	nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ny {
		goto cp
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nz
	if nz != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cp:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if b4 == 0 {
		K = nx
		L = eL
		goto c
	}
	eP = 0
	Fn815(m, b4, eP, eP)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nA {
		goto cq
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = nB
	if nB != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	K = eP
	L = eL
	goto c
gL:
	eM = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(U)+12))
	nn = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < nn {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = nn + 1
gN:
	no = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < no {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = no + 1
gO:
	np = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < np {
		goto cr
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = nq
	if nq != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cr:
	bc = eN
	nr = b + 264
	ns = 2
	b3 = eM
	goto gM
}
func Fn2050(m *base.Module, l0 int32) int32 {
	a := m.M
	var jn, g, jo, cO, jp, jq, jr, cP, cQ, bN, bY, cR, cS, cT, cU, cV int32
	var cW, bZ, js, jt, ju, jv, b0, cX, b1, cY, jw, cZ, b2, jx, c0, jy int32
	var c1, c2, c3, c4, c5, c6, c7, b3, E, a8, c8, c9, b4, jz, jA, aN int32
	var bO, aw, jB, jC, da, db, jD, dc, dd, b5, a9, jE, jF, b6, bP, b7 int32
	var b8, bQ, bR, b9, ca, bS, cb, jG, jH, de, df, bT, jI, bU, dg, dh int32
	var jJ, di, dj, cc, bV, dk, jK, dl, dm, cd, ce, dn, do, dp, dq, dr int32
	var cf, cg, jL, jM, jN, ds, L, jO, dt, jP, du, aO, jQ, dv, jR, dw int32
	var jS, dx, jT, dy, jU, dz, jV, jW, dA, ba, dB, dC, dD, dE, jX, jY int32
	var dF, jZ, j0, ch, j1, dG, j2, j3, j4, ci, j5, j6, j7, j8, cj, j9 int32
	var ka, dH, kb, kc, kd, ke, kf, kg, kh, ki, J, kj, ck, kk, kl, km int32
	var aP, dI, dJ, kn, ko, kp, dK, dL, dM, cl, kq, kr, aQ, dN, ks, kt int32
	var ku, dO, dP, dQ, cm, kv, kw, aR, dR, kx, ky, kz, dS, dT, dU, cn int32
	var kA, kB, aS, dV, kC, kD, kE, dW, dX, dY, bW, kF, kG, aT, dZ, kH int32
	var kI, kJ, d0, d1, d2, d3, kK, kL, ax, d4, kM, d5, aU, d6, d7, kN int32
	var kO, kP, d8, d9, ea, eb, ec, kQ, kR, ay, ed, kS, kT, aV, ee, ef int32
	var kU, kV, kW, eg, eh, ei, ej, kX, kY, W, kZ, ek, k0, el, k1, k2 int32
	var az, em, en, eo, ep, k3, k4, k5, eq, er, co, k6, k7, k8, k9, cp int32
	var la, lb, lc, ld, cq, le, lf, lg, lh, cr, li, lj, lk, ll, cs, lm int32
	var ln, lo, lp, ct, lq, lr, ls, lt, cu, lu, lv, lw, lx, es, ly, lz int32
	var bb, lA, lB, aW, et, eu, ev, ew, lC, lD, lE, ex, ey, ez, lF, lG int32
	var bc, lH, lI, aX, eA, eB, eC, eD, lJ, lK, lL, eE, eF, lM, lN, X int32
	var lO, eG, lP, eH, lQ, lR, I, eI, eJ, lS, lT, Y, lU, eK, lV, eL int32
	var lW, lX, N, eM, eN, eO, lY, lZ, Z, l1, eP, l2, eQ, l3, l4, aA int32
	var eR, eS, bd, eT, eU, eV, eW, l5, l6, aY, eX, eY, eZ, e0, e1, e2 int32
	var l7, l8, l9, e3, e4, ma, mb, aa, mc, e5, md, e6, me, mf, aZ, e7 int32
	var e8, mg, mh, a0, e9, fa, fb, fc, mi, mj, mk, fd, fe, ml, mm, ab int32
	var mn, ff, mo, fg, mp, mq, a1, fh, fi, mr, ms, a2, fj, fk, cv, fl int32
	var mt, mu, mv, fm, fn, mw, mx, ac, my, fo, mz, fp, mA, mB, O, fq int32
	var fr, mC, fs, mD, ft, mE, mF, aB, cw, fu, fv, fw, fx, mG, mH, mI int32
	var fy, fz, be, mJ, mK, mL, mM, aC, mN, fA, fB, mO, mP, mQ, fC, fD int32
	var bf, mR, mS, mT, mU, ad, mV, mW, cx, fE, fF, fG, mX, mY, mZ, fH int32
	var fI, fJ, cy, m0, fK, m1, f, fL, bg, m2, m3, m4, m5, P, m6, m7 int32
	var cz, fM, m8, m9, na, fN, nb, nc, fO, fP, fQ, fR, fS, bh, nd, ne int32
	var nf, ng, ae, nh, ni, nj, nk, fT, nl, nm, fU, fV, fW, fX, fY, bi int32
	var nn, no, np, nq, af, nr, ns, nt, nu, fZ, nv, nw, f0, f1, f2, f3 int32
	var f4, bj, nx, ny, nz, nA, Q, nB, nC, cA, f5, nD, nE, nF, f6, nG int32
	var nH, f7, f8, f9, ga, gb, bk, nI, nJ, nK, nL, ag, nM, nN, nO, nP int32
	var gc, nQ, nR, gd, ge, gf, gg, gh, bl, nS, nT, nU, nV, R, nW, nX int32
	var cB, gi, nY, nZ, n0, gj, n1, n2, gk, gl, gm, gn, gp, bm, n3, n4 int32
	var n5, n6, ah, n7, n8, n9, oa, gq, ob, oc, gr, gs, gt, gu, gv, od int32
	var oe, gw, of, aD, og, gx, gy, oh, oi, oj, gz, gA, gB, gC, gD, cC int32
	var ok, gE, ol, e, gF, bn, om, on, oo, op, ai, oq, or, os, ot, gG int32
	var ou, ov, gH, gI, gJ, gK, gL, bo, ow, ox, oy, oz, aj, oA, oB, oC int32
	var oD, gM, oE, oF, gN, gO, gP, gQ, gR, bp, oG, oH, oI, oJ, ak, oK int32
	var oL, oM, oN, gS, oO, oP, gT, gU, gV, gW, gX, bq, oQ, oR, oS, oT int32
	var al, oU, oV, oW, oX, gY, oY, oZ, gZ, g0, g1, g2, g3, br, o0, o1 int32
	var o2, o3, am, o4, o5, o6, o7, g4, o8, o9, g5, g6, g7, g8, g9, bs int32
	var pa, pb, pc, pd, an, pe, pf, pg, ph, ha, pi, pj, hb, hc, hd, he int32
	var hf, bt, pk, pl, pm, pn, ao, po, pp, pq, pr, hg, ps, pt, hh, hi int32
	var hj, hk, hl, bu, pu, pv, pw, px, ap, py, pz, pA, pB, hm, pC, pD int32
	var hn, ho, hp, hq, hr, bv, pE, pF, pG, pH, aq, pI, pJ, pK, pL, hs int32
	var pM, pN, ht, hu, hv, hw, hx, pO, pP, hy, pQ, aE, pR, cD, hz, pS int32
	var pT, pU, hA, hB, hC, hD, pV, B, hE, h, hF, hG, i, hH, hI, pW int32
	var d, hJ, hK, pX, pY, hL, hM, cE, j, hN, bw, pZ, p0, p1, p2, K int32
	var p3, p4, p5, cF, hO, p6, p7, p8, hP, p9, qa, hQ, hR, hS, hT, bx int32
	var qb, qc, qd, qe, ar, qf, qg, qh, qi, hU, qj, qk, hV, hW, hX, hY int32
	var by, ql, qm, qn, qo, S, qp, qq, cG, hZ, qr, qs, qt, h0, qu, qv int32
	var h1, h2, h3, h4, bz, qw, qx, qy, qz, T, qA, qB, qC, qD, qE, h5 int32
	var qF, qG, h6, h7, h8, h9, bA, qH, qI, qJ, qK, as, qL, qM, qN, qO int32
	var ia, qP, qQ, ib, ic, id, ie, bB, qR, qS, qT, qU, at, qV, qW, qX int32
	var qY, ig, qZ, q0, ih, ii, ij, ik, bC, q1, q2, q3, q4, U, q5, q6 int32
	var cH, il, q7, q8, q9, im, ra, rb, in, io, ip, iq, bD, rc, rd, re int32
	var rf, au, rg, rh, ri, rj, ir, rk, rl, is, it, iu, iv, bE, rm, rn int32
	var ro, rp, V, rq, rr, rs, rt, ru, iw, rv, rw, ix, iy, iz, rx, ry int32
	var av, rz, iA, iB, iC, iD, rA, rB, rC, iE, iF, iG, iH, iI, iJ, iK int32
	var iL, a3, iM, iN, rD, rE, rF, iO, iP, iQ, C, D, iR, iS, F, G int32
	var H, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, cI, q, r, s, t int32
	var u, w, v, x, y, z, A, i3, i4, k, l, n, o, p, i5, i6 int32
	var bF, bG, bH, bI, cJ, aF, aG, aH, aI, aJ, i7, i8, bJ, bK, bL, bM int32
	var a4, a5, a6, a7, i9, ja, aK, aL, aM, jb, jc, jd, je, jf, rG, rH int32
	var rI, cK, cL, jg, jh, b, c, rJ, ji, rK, rL, cM, jj, bX, rM, jk int32
	var jl, rN, rO, rP, rQ, rR, rS, jm, cN int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = jw, mN, mV, m6, nh, nr, nB, nM, nW, n7, og, oq, oA, oK, oU, o4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pe, po, py, pI, pR, p3, p4, qf, qp, qA, qB, qL, qV, q5, rg, rq
	_, _ = rr, rz
	jn = m.G0
	g = jn - 256
	m.G0 = g
	jo = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[23])))
	if cO == 0 {
		goto aV
	}
	if cO != l0 {
		goto aW
	}
	cN = 0
o:
	m.G0 = g + 256
	return cN
aV:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cP {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cP + 1
aX:
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[23]))) = l0
	bN = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[24]))) = bN
	bY = 0
	if bN != 0 {
		goto aY
	}
	b = bY
	c = 1
a:
	rJ = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[23])))
	if ji == 0 {
		goto aZ
	}
	rK = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[24])))
	if b^1|base.B2i32(rL == 0) != 0 {
		bX = ji
		goto a0
	}
	cM = m.G1
	Fn2071(m, cM+44254, c, cM+2406)
	a = m.M
	jj = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[23])))
	if jj == 0 {
		goto h
	}
	bX = jj
a0:
	rM = m.G1
	*(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[23]))) = 0
	jk = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jk {
		goto h
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = jl
	if jl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
h:
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[23])))
	if rS != 0 {
		goto a1
	}
	jm = -1
a2:
	cN = jm
	goto o
aW:
	jp = m.G1
	jq = m.G6
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	m.Env.PyErr_SetString(m, jr, jp+104047)
	a = m.M
	cN = -1
	goto o
aY:
	cR = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cR {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cR + 1
a3:
	cS = m.G1
	cT = m.Env.PyImport_AddModuleRef(m, cS+21141)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[25]))) = cT
	if cT == 0 {
		b = bY
		c = 1
		goto a
	}
	cU = m.G1
	cV = m.Env.PyImport_AddModuleRef(m, cU+68976)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[26]))) = cV
	if cV == 0 {
		b = bY
		c = 1
		goto a
	}
	cW = 0
	bZ = m.G1
	js = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[23])))
	jt = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[25])))
	ju = m.Env.PyObject_SetAttrString(m, js, bZ+88690, jt)
	a = m.M
	if !(cW <= ju) {
		b = cW
		c = 1
		goto a
	}
	jv = m.G7
	b0 = *(*int32)(unsafe.Add(a, uint32(jv)))
	if b0&-65536 == 51314688 {
		goto a4
	}
	cX = 16
	*(*int32)(unsafe.Add(a, uint32(g+32))) = int32(uint32(b0) >> 24)
	*(*int32)(unsafe.Add(a, uint32(g+36))) = int32(uint32(b0)>>(uint(cX)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 64424509443
	b1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b1 + 44259
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b1 + 58180
	cY = g + 48
	jw = m.Env.PyOS_snprintf(m, cY, int32(200), b1+79676, g+cX)
	a = m.M
	cZ = 1
	b2 = 0
	jx = m.Env.PyErr_WarnEx(m, b2, cY, cZ)
	a = m.M
	if jx < b2 {
		b = b2
		c = cZ
		goto a
	}
a4:
	c0 = 0
	jy = m.G1
	c1 = m.Env.PyTuple_New(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[27]))) = c1
	if c1 == 0 {
		b = c0
		c = 1
		goto a
	}
	c2 = 0
	c3 = m.G1
	c4 = m.Env.PyBytes_FromStringAndSize(m, c3+107542, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[28]))) = c4
	if c4 == 0 {
		b = c2
		c = 1
		goto a
	}
	c5 = 0
	c6 = m.G1
	c7 = m.Env.PyUnicode_FromStringAndSize(m, c6+107542, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[29]))) = c7
	if c7 == 0 {
		b = c5
		c = 1
		goto a
	}
	b3 = 0
	E = m.Env.PyBytes_FromStringAndSize(m, b3, int32(5425))
	a = m.M
	if E == b3 {
		b = b3
		c = 1
		goto a
	}
	a8 = E + 16
	c8 = 0
	c9 = c8
	b4 = c8
a5:
	jz = m.G1
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(jz+207840+b4))))
	aN = c9
	bO = jA | 65280
	aw = b4 + 1
a6:
	if bO&1 == 0 {
		goto a7
	}
	jB = m.G1
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(jB+207840+aw))))
	*(*uint8)(unsafe.Add(a, uint32(a8+aN))) = uint8(jC)
	da = 1
	bQ = aN + da
	bR = aw + da
a8:
	if 5425 <= uint32(bQ) {
		goto a9
	}
	if bO&512 == 0 {
		c9 = bQ
		b4 = bR
		goto a5
	}
	aN = bQ
	bO = int32(uint32(bO) >> 1)
	aw = bR
	goto a6
a9:
	if bR != 3897 {
		goto ba
	}
	b9 = 0
	ca = b9
	bS = b9
	cb = b9
bb:
	jG = m.G1
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(jG+206768+bS))))
	de = jH & 511
	df = 0
	bT = m.Env.PyUnicode_DecodeUTF8(m, a8+ca, de, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = bT
	if bT == df {
		bU = bT
		goto p
	}
	if uint32(cb) < 28 {
		bU = bT
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, g+48)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(g)+48))
	bU = jI
p:
	if bU != 0 {
		goto bc
	}
	dg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dg {
		goto q
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dh
	if dh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	b = 0
	c = 1
	goto a
a7:
	db = aw + 2
	jD = m.G1
	dc = jD + 207840 + aw
	dd = int32(*(*int8)(unsafe.Add(a, uint32(dc))))
	b5 = dd & 255
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(dc+1))))
	if dd <= -1 {
		goto bd
	}
	b6 = db
	bP = a9
	b7 = b5
r:
	b8 = bP + 3
	if b8 == 0 {
		goto be
	}
	base.MemoryCopy(m, a8+aN, a8+(aN-(b7+bP))+-3, b8)
be:
	bQ = b8 + aN
	bR = b6
	goto a8
bd:
	if !(base.I32_extend8_s(a9) < 0) {
		b6 = db
		bP = a9 & 31
		b7 = a9<<2&384 + b5
		goto r
	}
	jE = m.G1
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(jE+207840+aw+2))))
	b6 = aw + 3
	bP = jF
	b7 = a9<<7&16256 + b5
	goto r
ba:
	rG = m.G1
	rH = m.G6
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	m.Env.PyErr_SetString(m, rI, rG+78180)
	a = m.M
	cK = 0
	cL = 1
	jg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jg {
		b = cK
		c = cL
		goto a
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jh
	if jh != 0 {
		b = cK
		c = cL
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	b = cK
	c = cL
	goto a
bf:
	cc = di
	bV = -120
bg:
	dk = m.G1
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(dk+207712+bV+120))))
	dl = jK & 1023
	dm = m.Env.PyBytes_FromStringAndSize(m, a8+cc, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk+925796+bV+1356))) = dm
	if dm != 0 {
		goto bh
	}
	cd = 0
	ce = 1
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dn {
		b = cd
		c = ce
		goto a
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = do
	if do != 0 {
		b = cd
		c = ce
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	b = cd
	c = ce
	goto a
bc:
	jJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(jJ+925796+bS+304))) = bU
	di = ca + de
	dj = cb + 1
	if dj != 233 {
		ca = di
		bS = bS + 4
		cb = dj
		goto bb
	}
	goto bf
bi:
	dq = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dq {
		goto s
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dr
	if dr != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	cf = 304
bj:
	cg = 1
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL+925796+cf)))
	jN = m.Env.PyObject_Hash(m, jM)
	a = m.M
	if jN == -1 {
		goto bk
	}
	ds = cf + 4
	if ds == 1356 {
		goto bl
	}
	cf = ds
	goto bj
bh:
	dp = bV + 4
	if dp != 0 {
		cc = cc + dl
		bV = dp
		goto bg
	}
	goto bi
bl:
	L = 0
	jO = m.G1
	dt = m.Env.PyLong_FromLong(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[30]))) = dt
	if dt == L {
		b = L
		c = cg
		goto a
	}
	jP = m.G1
	du = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[31]))) = du
	if du == 0 {
		b = L
		c = cg
		goto a
	}
	aO = 1
	jQ = m.G1
	dv = m.Env.PyLong_FromLong(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[32]))) = dv
	if dv == 0 {
		b = L
		c = aO
		goto a
	}
	jR = m.G1
	dw = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[33]))) = dw
	if dw == 0 {
		b = L
		c = aO
		goto a
	}
	jS = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[34]))) = dx
	if dx == 0 {
		b = L
		c = aO
		goto a
	}
	jT = m.G1
	dy = m.Env.PyLong_FromLong(m, int32(78))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[35]))) = dy
	if dy == 0 {
		b = L
		c = aO
		goto a
	}
	jU = m.G1
	dz = m.Env.PyLong_FromLong(m, int32(1000000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[36]))) = dz
	if dz == 0 {
		b = L
		c = aO
		goto a
	}
	jV = m.Env.PyErr_Occurred(m)
	a = m.M
	if jV != 0 {
		goto f
	}
	jW = m.G8
	*(*int32)(unsafe.Add(a, uint32(g))) = jW
	dA = 1
	ba = m.Env.PyTuple_Pack(m, dA, g)
	a = m.M
	if ba == 0 {
		goto bm
	}
	dB = m.G1
	dC = Fn2051(m, 0, dB+733440, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[37]))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dD {
		dF = dC
		goto bn
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = dE
	if dE != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bo:
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[37])))
	dF = jY
bn:
	if dF != 0 {
		goto t
	}
bm:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto t
	}
	b = 1
	c = dA
	goto a
bk:
	b = 0
	c = cg
	goto a
f:
	jf = 1
	b = jf
	c = jf
	goto a
t:
	j0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j0 != 0 {
		goto f
	}
	ch = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[37])))
	dG = Fn2051(m, j1, ch+733528, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[38]))) = dG
	if dG != 0 {
		goto bp
	}
	j2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j2 != 0 {
		goto f
	}
bp:
	j3 = m.G1
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[39])))
	if j4 == 0 {
		goto bq
	}
	ci = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[23])))
	j6 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[40])))
	j7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[41])))
	j8 = m.Env.PyObject_SetAttr(m, j5, j6, j7)
	a = m.M
	if j8 < 0 {
		goto f
	}
bq:
	cj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cj == 0 {
		goto f
	}
	j9 = m.G1
	ka = m.Env.PyDict_GetItemString(m, cj, j9+44259)
	a = m.M
	if ka != 0 {
		goto br
	}
	dH = m.G1
	kb = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[23])))
	kc = m.Env.PyDict_SetItemString(m, cj, dH+44259, kb)
	a = m.M
	if kc < 0 {
		goto f
	}
br:
	kd = Fn2052(m)
	a = m.M
	if kd < 0 {
		goto f
	}
	ke = Fn2053(m)
	a = m.M
	if ke < 0 {
		goto f
	}
	kf = Fn2054(m)
	a = m.M
	if kf < 0 {
		goto f
	}
	kg = Fn2055(m)
	a = m.M
	if kg < 0 {
		goto f
	}
	kh = Fn2056(m)
	a = m.M
	if kh < 0 {
		goto f
	}
	ki = Fn2057(m)
	a = m.M
	if ki < 0 {
		goto f
	}
	J = 1
	kj = Fn2058(m)
	a = m.M
	if !(0 <= kj) {
		b = J
		c = 1
		goto a
	}
	ck = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = km
	aP = Fn2059(m, g+48, 3)
	a = m.M
	if aP == 0 {
		b = J
		c = 7
		goto a
	}
	dI = 0
	dJ = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[24])))
	ko = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[45])))
	kp = m.Env.PyDict_SetItem(m, kn, ko, aP)
	a = m.M
	if dI <= kp {
		goto bs
	}
	dK = 0
	q = 7
	r = aP
	s = dI
	t = dK
	u = dK
c:
	w = q
	v = r
	x = s
	y = t
	z = u
	A = 0
e:
	i3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i3 {
		goto u
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i4
	if i4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if x == 0 {
		bF = w
		bG = y
		bH = z
		bI = A
		goto j
	}
	k = w
	l = x
	n = y
	o = z
	p = A
b:
	i5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < i5 {
		bF = k
		bG = n
		bH = o
		bI = p
		goto j
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = i6
	if i6 != 0 {
		bF = k
		bG = n
		bH = o
		bI = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bF = k
	bG = n
	bH = o
	bI = p
j:
	cJ = 0
	if bG == cJ {
		bJ = bF
		bK = cJ
		bL = bH
		bM = bI
		goto k
	}
	aF = bF
	aG = cJ
	aH = bG
	aI = bH
	aJ = bI
i:
	i7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < i7 {
		bJ = aF
		bK = aG
		bL = aI
		bM = aJ
		goto k
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = i8
	if i8 != 0 {
		bJ = aF
		bK = aG
		bL = aI
		bM = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	bJ = aF
	bK = aG
	bL = aI
	bM = aJ
k:
	if bL == 0 {
		aK = bJ
		aL = bK
		aM = bM
		goto l
	}
	a4 = bJ
	a5 = bK
	a6 = bL
	a7 = bM
m:
	i9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < i9 {
		aK = a4
		aL = a5
		aM = a7
		goto l
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = ja
	if ja != 0 {
		aK = a4
		aL = a5
		aM = a7
		goto l
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	aK = a4
	aL = a5
	aM = a7
l:
	if aL == 0 {
		goto n
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jb {
		goto n
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jc
	if jc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
n:
	if aM == 0 {
		b = J
		c = aK
		goto a
	}
	jd = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jd {
		b = J
		c = aK
		goto a
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = je
	if je != 0 {
		b = J
		c = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	b = J
	c = aK
	goto a
bs:
	dL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < dL {
		goto v
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = dM
	if dM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
v:
	cl = 0
	kq = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[46])))
	aQ = Fn2060(m, kr, cl, cl)
	a = m.M
	if aQ == 0 {
		b = J
		c = 13
		goto a
	}
	dN = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[24])))
	kt = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[46])))
	ku = m.Env.PyDict_SetItem(m, ks, kt, aQ)
	a = m.M
	if !(0 <= ku) {
		dO = 0
		q = 13
		r = aQ
		s = cl
		t = dO
		u = dO
		goto c
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dP {
		goto w
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dQ
	if dQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
w:
	cm = 0
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[47])))
	aR = Fn2060(m, kw, cm, cm)
	a = m.M
	if aR == 0 {
		b = J
		c = 14
		goto a
	}
	dR = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[24])))
	ky = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[47])))
	kz = m.Env.PyDict_SetItem(m, kx, ky, aR)
	a = m.M
	if !(0 <= kz) {
		dS = 0
		q = 14
		r = aR
		s = cm
		t = dS
		u = dS
		goto c
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < dT {
		goto x
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = dU
	if dU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
x:
	cn = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[48])))
	aS = Fn2060(m, kB, cn, cn)
	a = m.M
	if aS == 0 {
		b = J
		c = 16
		goto a
	}
	dV = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[24])))
	kD = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[49])))
	kE = m.Env.PyDict_SetItem(m, kC, kD, aS)
	a = m.M
	if !(0 <= kE) {
		dW = 0
		q = 16
		r = aS
		s = cn
		t = dW
		u = dW
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < dX {
		goto y
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = dY
	if dY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
y:
	bW = 0
	kF = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[50])))
	aT = Fn2060(m, kG, bW, bW)
	a = m.M
	if aT == 0 {
		b = J
		c = 17
		goto a
	}
	dZ = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[24])))
	kI = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[49])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aT)
	a = m.M
	if !(0 <= kJ) {
		d0 = 0
		q = 17
		r = aT
		s = bW
		t = d0
		u = d0
		goto c
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < d1 {
		goto z
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = d2
	if d2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
z:
	d3 = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kK
	kL = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[52])))
	ax = Fn2060(m, kL, g+48, 1)
	a = m.M
	if ax == 0 {
		b = 1
		c = 19
		goto a
	}
	d4 = 19
	kM = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[51])))
	aU = Fn2061(m, ax, d5)
	a = m.M
	if aU == 0 {
		d6 = 0
		q = d4
		r = ax
		s = bW
		t = d6
		u = d6
		goto c
	}
	d7 = 0
	kN = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[24])))
	kP = m.Env.PyDict_SetItem(m, kO, d5, aU)
	a = m.M
	if !(d7 <= kP) {
		q = d4
		r = ax
		s = aU
		t = d7
		u = 0
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < d8 {
		goto A
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = d9
	if d9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
A:
	ea = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ea {
		goto B
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = eb
	if eb != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
B:
	ec = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = kQ
	kR = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[49])))
	ay = Fn2060(m, kR, g+48, 1)
	a = m.M
	if ay == 0 {
		b = 1
		c = 20
		goto a
	}
	ed = 20
	kS = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[53])))
	aV = Fn2061(m, ay, kT)
	a = m.M
	if aV == 0 {
		i1 = ed
		i2 = ay
		goto C
	}
	ee = 0
	ef = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[24])))
	kV = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[54])))
	kW = m.Env.PyDict_SetItem(m, kU, kV, aV)
	a = m.M
	if ee <= kW {
		goto bt
	}
	q = ed
	r = ay
	s = aV
	t = ee
	u = 0
	goto c
C:
	cI = 0
	q = i1
	r = i2
	s = cI
	t = cI
	u = cI
	goto c
bt:
	eg = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eg {
		goto D
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = eh
	if eh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
D:
	ei = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ei {
		goto E
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ej
	if ej != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
E:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[54])))
	W = Fn2062(m, kY)
	a = m.M
	if W == 0 {
		b = 1
		c = 21
		goto a
	}
	kZ = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[55])))
	k0 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	el = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if el == 0 {
		goto bu
	}
	k1 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, W, ek)
	a = m.M
	az = k1
bv:
	if az != 0 {
		goto bw
	}
	i1 = 21
	i2 = W
	goto C
bu:
	k2 = m.Env.PyObject_GetAttr(m, W, ek)
	a = m.M
	az = k2
	goto bv
bw:
	em = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < em {
		goto F
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = en
	if en != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
F:
	eo = 0
	ep = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[24])))
	k4 = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[55])))
	k5 = m.Env.PyDict_SetItem(m, k3, k4, az)
	a = m.M
	if eo <= k5 {
		goto bx
	}
	F = 21
	G = az
	H = eo
g:
	iT = 0
	k = F
	l = G
	n = H
	o = iT
	p = iT
	goto b
G:
	b = 1
	c = 35
	goto a
H:
	i0 = 0
	aF = iX
	aG = i0
	aH = iY
	aI = i0
	aJ = iZ
	goto i
I:
	iW = 0
	a4 = iU
	a5 = iW
	a6 = iV
	a7 = iW
	goto m
J:
	b = 1
	c = 48
	goto a
K:
	b = 1
	c = 52
	goto a
bx:
	eq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < eq {
		goto L
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = er
	if er != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
L:
	co = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[24])))
	k7 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[56])))
	k8 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[57])))
	k9 = m.Env.PyDict_SetItem(m, k6, k7, k8)
	a = m.M
	if !(0 <= k9) {
		b = 1
		c = 23
		goto a
	}
	cp = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[24])))
	lb = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[58])))
	lc = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[59])))
	ld = m.Env.PyDict_SetItem(m, la, lb, lc)
	a = m.M
	if !(0 <= ld) {
		b = 1
		c = 24
		goto a
	}
	cq = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[24])))
	lf = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[60])))
	lg = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[61])))
	lh = m.Env.PyDict_SetItem(m, le, lf, lg)
	a = m.M
	if !(0 <= lh) {
		b = 1
		c = 25
		goto a
	}
	cr = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[24])))
	lj = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[62])))
	lk = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[63])))
	ll = m.Env.PyDict_SetItem(m, li, lj, lk)
	a = m.M
	if !(0 <= ll) {
		b = 1
		c = 26
		goto a
	}
	cs = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[24])))
	ln = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[64])))
	lo = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[65])))
	lp = m.Env.PyDict_SetItem(m, lm, ln, lo)
	a = m.M
	if !(0 <= lp) {
		b = 1
		c = 27
		goto a
	}
	ct = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[24])))
	lr = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[66])))
	ls = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[35])))
	lt = m.Env.PyDict_SetItem(m, lq, lr, ls)
	a = m.M
	if !(0 <= lt) {
		b = 1
		c = 28
		goto a
	}
	cu = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[24])))
	lv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[67])))
	lw = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[68])))
	lx = m.Env.PyDict_SetItem(m, lu, lv, lw)
	a = m.M
	if !(0 <= lx) {
		b = 1
		c = 29
		goto a
	}
	es = 31
	ly = m.G1
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[55])))
	bb = Fn2062(m, lz)
	a = m.M
	if bb == 0 {
		b = 1
		c = es
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = lB
	aW = Fn2063(m, bb, g+52, -2147483647)
	a = m.M
	et = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < et {
		goto M
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eu
	if eu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
M:
	if aW == 0 {
		b = 1
		c = es
		goto a
	}
	ev = 0
	ew = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[24])))
	lD = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[70])))
	lE = m.Env.PyDict_SetItem(m, lC, lD, aW)
	a = m.M
	if !(ev <= lE) {
		F = 31
		G = aW
		H = ev
		goto g
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ex {
		goto N
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ey
	if ey != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
N:
	ez = 32
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[55])))
	bc = Fn2062(m, lG)
	a = m.M
	if bc == 0 {
		b = 1
		c = ez
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	lH = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = lI
	aX = Fn2063(m, bc, g+52, -2147483647)
	a = m.M
	eA = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < eA {
		goto O
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = eB
	if eB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
O:
	if aX == 0 {
		b = 1
		c = ez
		goto a
	}
	eC = 0
	eD = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[24])))
	lK = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[72])))
	lL = m.Env.PyDict_SetItem(m, lJ, lK, aX)
	a = m.M
	if !(eC <= lL) {
		F = 32
		G = aX
		H = eC
		goto g
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eE {
		goto P
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eF
	if eF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
P:
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[46])))
	X = Fn2062(m, lN)
	a = m.M
	if X == 0 {
		goto G
	}
	lO = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[73])))
	lP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(lP)+72))
	if eH == 0 {
		goto by
	}
	lQ = m.T0[eH].(func(*base.Module, int32, int32) int32)(m, X, eG)
	a = m.M
	I = lQ
bz:
	if I != 0 {
		goto bA
	}
	iX = 35
	iY = X
	iZ = 0
	goto H
by:
	lR = m.Env.PyObject_GetAttr(m, X, eG)
	a = m.M
	I = lR
	goto bz
bA:
	eI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < eI {
		goto Q
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = eJ
	if eJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
Q:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[46])))
	Y = Fn2062(m, lT)
	a = m.M
	if Y == 0 {
		iU = 43
		iV = I
		goto I
	}
	lU = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[74])))
	lV = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if eL == 0 {
		goto bB
	}
	lW = m.T0[eL].(func(*base.Module, int32, int32) int32)(m, Y, eK)
	a = m.M
	N = lW
bC:
	if N != 0 {
		goto bD
	}
	eM = 0
	aF = 43
	aG = eM
	aH = Y
	aI = I
	aJ = eM
	goto i
bB:
	lX = m.Env.PyObject_GetAttr(m, Y, eK)
	a = m.M
	N = lX
	goto bC
bD:
	eN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eN {
		goto R
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = eO
	if eO != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
R:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[46])))
	Z = Fn2062(m, lZ)
	a = m.M
	if Z == 0 {
		a4 = 43
		a5 = N
		a6 = I
		a7 = 0
		goto m
	}
	l1 = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[75])))
	l2 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eQ = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if eQ == 0 {
		goto bE
	}
	l3 = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, Z, eP)
	a = m.M
	aA = l3
bF:
	if aA != 0 {
		goto bG
	}
	aF = 43
	aG = N
	aH = Z
	aI = I
	aJ = 0
	goto i
bE:
	l4 = m.Env.PyObject_GetAttr(m, Z, eP)
	a = m.M
	aA = l4
	goto bF
bG:
	eR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < eR {
		goto S
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eS
	if eS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	bd = Fn2064(m, N, aA)
	a = m.M
	if bd == 0 {
		a4 = 43
		a5 = N
		a6 = I
		a7 = aA
		goto m
	}
	eT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eT {
		goto T
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eU
	if eU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	eV = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eV {
		goto U
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eW
	if eW != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = l6
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = bd
	aY = Fn2063(m, I, g+52, -2147483646)
	a = m.M
	eX = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eX {
		goto V
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = eY
	if eY != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
V:
	eZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eZ {
		goto W
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e0
	if e0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
W:
	if aY == 0 {
		goto G
	}
	e1 = 0
	e2 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[24])))
	l8 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[77])))
	l9 = m.Env.PyDict_SetItem(m, l7, l8, aY)
	a = m.M
	if !(e1 <= l9) {
		F = 35
		G = aY
		H = e1
		goto g
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e3 {
		goto X
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e4
	if e4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
X:
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[46])))
	aa = Fn2062(m, mb)
	a = m.M
	if aa == 0 {
		goto J
	}
	mc = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[73])))
	md = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e6 = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if e6 == 0 {
		goto bH
	}
	me = m.T0[e6].(func(*base.Module, int32, int32) int32)(m, aa, e5)
	a = m.M
	aZ = me
bI:
	if aZ != 0 {
		goto bJ
	}
	iX = 48
	iY = aa
	iZ = 0
	goto H
bH:
	mf = m.Env.PyObject_GetAttr(m, aa, e5)
	a = m.M
	aZ = mf
	goto bI
bJ:
	e7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < e7 {
		goto Y
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = e8
	if e8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = mh
	a0 = Fn2063(m, aZ, g+52, -2147483647)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < e9 {
		goto Z
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fa
	if fa != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
Z:
	if a0 == 0 {
		goto J
	}
	fb = 0
	fc = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[24])))
	mj = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[79])))
	mk = m.Env.PyDict_SetItem(m, mi, mj, a0)
	a = m.M
	if !(fb <= mk) {
		F = 48
		G = a0
		H = fb
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fd {
		goto aa
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fe
	if fe != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aa:
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[46])))
	ab = Fn2062(m, mm)
	a = m.M
	if ab == 0 {
		goto K
	}
	mn = m.G1
	ff = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[73])))
	mo = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if fg == 0 {
		goto bK
	}
	mp = m.T0[fg].(func(*base.Module, int32, int32) int32)(m, ab, ff)
	a = m.M
	a1 = mp
bL:
	if a1 != 0 {
		goto bM
	}
	iU = 52
	iV = ab
	goto I
bK:
	mq = m.Env.PyObject_GetAttr(m, ab, ff)
	a = m.M
	a1 = mq
	goto bL
bM:
	fh = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fh {
		goto ab
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fi
	if fi != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = 0
	mr = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ms
	a2 = Fn2063(m, a1, g+52, -2147483647)
	a = m.M
	fj = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fj {
		goto ac
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fk
	if fk != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ac:
	if a2 == 0 {
		goto K
	}
	cv = 0
	fl = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[24])))
	mu = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[81])))
	mv = m.Env.PyDict_SetItem(m, mt, mu, a2)
	a = m.M
	if !(cv <= mv) {
		F = 52
		G = a2
		H = cv
		goto g
	}
	fm = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fm {
		goto ad
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn
	if fn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ad:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[49])))
	ac = Fn2062(m, mx)
	a = m.M
	if ac == 0 {
		b = 1
		c = 56
		goto a
	}
	my = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[82])))
	mz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fp = *(*int32)(unsafe.Add(a, uint32(mz)+72))
	if fp == 0 {
		goto bN
	}
	mA = m.T0[fp].(func(*base.Module, int32, int32) int32)(m, ac, fo)
	a = m.M
	O = mA
bO:
	if O == 0 {
		iR = ac
		iS = cv
		goto ae
	}
	fq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fq {
		goto af
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fr
	if fr != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	mC = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[83])))
	mD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mD)+72))
	if ft == 0 {
		goto bP
	}
	mE = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, O, fs)
	a = m.M
	aB = mE
bQ:
	if aB != 0 {
		goto bR
	}
	cw = 0
	aF = 56
	aG = cw
	aH = O
	aI = cw
	aJ = cw
	goto i
bN:
	mB = m.Env.PyObject_GetAttr(m, ac, fo)
	a = m.M
	O = mB
	goto bO
ae:
	F = 56
	G = iR
	H = iS
	goto g
bP:
	mF = m.Env.PyObject_GetAttr(m, O, fs)
	a = m.M
	aB = mF
	goto bQ
bR:
	fu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fu {
		goto ag
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fv
	if fv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ag:
	fw = 0
	fx = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[24])))
	mH = *(*int32)(unsafe.Add(a, uint32(fx)+uint32(_consts[83])))
	mI = m.Env.PyDict_SetItem(m, mG, mH, aB)
	a = m.M
	if mI < fw {
		iR = aB
		iS = fw
		goto ae
	}
	fy = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fy {
		goto ah
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fz
	if fz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ah:
	be = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[43])))
	mK = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[84])))
	mL = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[24])))
	mM = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[85])))
	aC = Fn2065(m, be+733008, mJ, mK, mL, mM)
	a = m.M
	if aC == 0 {
		b = 1
		c = 59
		goto a
	}
	mN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	fA = 0
	fB = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[24])))
	mP = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[43])))
	mQ = m.Env.PyDict_SetItem(m, mO, mP, aC)
	a = m.M
	if !(fA <= mQ) {
		F = 59
		G = aC
		H = fA
		goto g
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fC {
		goto ai
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fD
	if fD != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ai:
	bf = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[44])))
	mS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[84])))
	mT = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[24])))
	mU = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[86])))
	ad = Fn2065(m, bf+733024, mR, mS, mT, mU)
	a = m.M
	if ad == 0 {
		b = 1
		c = 159
		goto a
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	mW = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = cx
	fE = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fE {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fE + 1
bS:
	fF = 0
	fG = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[24])))
	mY = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[44])))
	mZ = m.Env.PyDict_SetItem(m, mX, mY, ad)
	a = m.M
	if !(fF <= mZ) {
		F = 159
		G = ad
		H = fF
		goto g
	}
	fH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fH {
		goto aj
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fI
	if fI != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aj:
	fJ = 0
	cy = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[27])))
	fK = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[42])))
	m1 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[84])))
	f = Fn2066(m, fJ, m0, fK, fK, m1)
	a = m.M
	if f == 0 {
		b = 1
		c = 184
		goto a
	}
	fL = 185
	bg = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[88])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[84])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[24])))
	m5 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[89])))
	P = Fn2065(m, bg+733040, m2, m3, m4, m5)
	a = m.M
	if P == 0 {
		F = fL
		G = f
		H = fJ
		goto g
	}
	m6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	m7 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(P)+64)) = cz
	fM = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fM {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fM + 1
bT:
	m8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m9 = m.G9
	na = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[91])))
	if m8 != m9 {
		goto bU
	}
	nb = m.Env.PyDict_SetItem(m, f, fN, P)
	a = m.M
	fO = nb
bV:
	fP = 0
	if fP <= fO {
		goto bW
	}
	k = fL
	l = f
	n = P
	o = fP
	p = 0
	goto b
bU:
	nc = m.Env.PyObject_SetItem(m, f, fN, P)
	a = m.M
	fO = nc
	goto bV
bW:
	fQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fQ {
		goto ak
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fR
	if fR != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	fS = 232
	bh = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[92])))
	ne = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[84])))
	nf = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[24])))
	ng = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[93])))
	ae = Fn2065(m, bh+733056, nd, ne, nf, ng)
	a = m.M
	if ae == 0 {
		C = fS
		D = f
		goto d
	}
	nh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nj = m.G9
	nk = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[94])))
	if ni != nj {
		goto bX
	}
	nl = m.Env.PyDict_SetItem(m, f, fT, ae)
	a = m.M
	fU = nl
bY:
	fV = 0
	if fV <= fU {
		goto bZ
	}
	k = fS
	l = f
	n = ae
	o = fV
	p = 0
	goto b
d:
	F = C
	G = D
	H = 0
	goto g
bX:
	nm = m.Env.PyObject_SetItem(m, f, fT, ae)
	a = m.M
	fU = nm
	goto bY
bZ:
	fW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fW {
		goto al
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fX
	if fX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
al:
	fY = 264
	bi = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[95])))
	no = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[84])))
	np = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[24])))
	nq = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[96])))
	af = Fn2065(m, bi+733072, nn, no, np, nq)
	a = m.M
	if af == 0 {
		C = fY
		D = f
		goto d
	}
	nr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	ns = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nt = m.G9
	nu = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[97])))
	if ns != nt {
		goto b0
	}
	nv = m.Env.PyDict_SetItem(m, f, fZ, af)
	a = m.M
	f0 = nv
b1:
	f1 = 0
	if f1 <= f0 {
		goto b2
	}
	k = fY
	l = f
	n = af
	o = f1
	p = 0
	goto b
b0:
	nw = m.Env.PyObject_SetItem(m, f, fZ, af)
	a = m.M
	f0 = nw
	goto b1
b2:
	f2 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f2 {
		goto am
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f3
	if f3 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	f4 = 270
	bj = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[98])))
	ny = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[84])))
	nz = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[24])))
	nA = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[99])))
	Q = Fn2065(m, bj+733088, nx, ny, nz, nA)
	a = m.M
	if Q == 0 {
		C = f4
		D = f
		goto d
	}
	nB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	nC = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(Q)+64)) = cA
	f5 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < f5 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = f5 + 1
b3:
	nD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nE = m.G9
	nF = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[101])))
	if nD != nE {
		goto b4
	}
	nG = m.Env.PyDict_SetItem(m, f, f6, Q)
	a = m.M
	f7 = nG
b5:
	f8 = 0
	if f8 <= f7 {
		goto b6
	}
	k = f4
	l = f
	n = Q
	o = f8
	p = 0
	goto b
b4:
	nH = m.Env.PyObject_SetItem(m, f, f6, Q)
	a = m.M
	f7 = nH
	goto b5
b6:
	f9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < f9 {
		goto an
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ga
	if ga != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	gb = 313
	bk = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[102])))
	nJ = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[84])))
	nK = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[24])))
	nL = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[103])))
	ag = Fn2065(m, bk+733104, nI, nJ, nK, nL)
	a = m.M
	if ag == 0 {
		C = gb
		D = f
		goto d
	}
	nM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	nN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nO = m.G9
	nP = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[104])))
	if nN != nO {
		goto b7
	}
	nQ = m.Env.PyDict_SetItem(m, f, gc, ag)
	a = m.M
	gd = nQ
b8:
	ge = 0
	if ge <= gd {
		goto b9
	}
	k = gb
	l = f
	n = ag
	o = ge
	p = 0
	goto b
b7:
	nR = m.Env.PyObject_SetItem(m, f, gc, ag)
	a = m.M
	gd = nR
	goto b8
b9:
	gf = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gf {
		goto ao
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gg
	if gg != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ao:
	gh = 318
	bl = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[105])))
	nT = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[84])))
	nU = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[24])))
	nV = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[106])))
	R = Fn2065(m, bl+733120, nS, nT, nU, nV)
	a = m.M
	if R == 0 {
		C = gh
		D = f
		goto d
	}
	nW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nX = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cB
	gi = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gi {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gi + 1
ca:
	nY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nZ = m.G9
	n0 = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[108])))
	if nY != nZ {
		goto cb
	}
	n1 = m.Env.PyDict_SetItem(m, f, gj, R)
	a = m.M
	gk = n1
cc:
	gl = 0
	if gl <= gk {
		goto cd
	}
	k = gh
	l = f
	n = R
	o = gl
	p = 0
	goto b
cb:
	n2 = m.Env.PyObject_SetItem(m, f, gj, R)
	a = m.M
	gk = n2
	goto cc
cd:
	gm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gm {
		goto ap
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gn
	if gn != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	gp = 398
	bm = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[109])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[84])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[24])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[110])))
	ah = Fn2065(m, bm+733136, n3, n4, n5, n6)
	a = m.M
	if ah == 0 {
		C = gp
		D = f
		goto d
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	n8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n9 = m.G9
	oa = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[111])))
	if n8 != n9 {
		goto ce
	}
	ob = m.Env.PyDict_SetItem(m, f, gq, ah)
	a = m.M
	gr = ob
cf:
	gs = 0
	if gs <= gr {
		goto cg
	}
	k = gp
	l = f
	n = ah
	o = gs
	p = 0
	goto b
ce:
	oc = m.Env.PyObject_SetItem(m, f, gq, ah)
	a = m.M
	gr = oc
	goto cf
cg:
	gt = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gt {
		goto aq
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gu
	if gu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aq:
	gv = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[27])))
	oe = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[42])))
	gw = 184
	of = m.G8
	aD = Fn2067(m, of, oe, od, f)
	a = m.M
	if aD == 0 {
		C = gw
		D = f
		goto d
	}
	og = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	gx = 0
	gy = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[24])))
	oi = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[42])))
	oj = m.Env.PyDict_SetItem(m, oh, oi, aD)
	a = m.M
	if !(gx <= oj) {
		k = gw
		l = f
		n = aD
		o = gx
		p = 0
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gz {
		goto ar
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gA
	if gA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ar:
	gB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gB {
		goto as
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gC
	if gC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	gD = 0
	cC = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[27])))
	gE = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[112])))
	ol = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[84])))
	e = Fn2066(m, gD, ok, gE, gE, ol)
	a = m.M
	if e == 0 {
		b = 1
		c = 417
		goto a
	}
	gF = 418
	bn = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[113])))
	on = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[84])))
	oo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[24])))
	op = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[114])))
	ai = Fn2065(m, bn+733152, om, on, oo, op)
	a = m.M
	if ai == 0 {
		F = gF
		G = e
		H = gD
		goto g
	}
	oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	or = *(*int32)(unsafe.Add(a, uint32(e)+4))
	os = m.G9
	ot = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[91])))
	if or != os {
		goto ch
	}
	ou = m.Env.PyDict_SetItem(m, e, gG, ai)
	a = m.M
	gH = ou
ci:
	gI = 0
	if gI <= gH {
		goto cj
	}
	k = gF
	l = e
	n = ai
	o = gI
	p = 0
	goto b
ch:
	ov = m.Env.PyObject_SetItem(m, e, gG, ai)
	a = m.M
	gH = ov
	goto ci
cj:
	gJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gJ {
		goto at
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gK
	if gK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
at:
	gL = 426
	bo = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[115])))
	ox = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[84])))
	oy = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[24])))
	oz = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[116])))
	aj = Fn2065(m, bo+733168, ow, ox, oy, oz)
	a = m.M
	if aj == 0 {
		C = gL
		D = e
		goto d
	}
	oA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	oB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oC = m.G9
	oD = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[117])))
	if oB != oC {
		goto ck
	}
	oE = m.Env.PyDict_SetItem(m, e, gM, aj)
	a = m.M
	gN = oE
cl:
	gO = 0
	if gO <= gN {
		goto cm
	}
	k = gL
	l = e
	n = aj
	o = gO
	p = 0
	goto b
ck:
	oF = m.Env.PyObject_SetItem(m, e, gM, aj)
	a = m.M
	gN = oF
	goto cl
cm:
	gP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gP {
		goto au
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gQ
	if gQ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
au:
	gR = 430
	bp = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[118])))
	oH = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[84])))
	oI = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[24])))
	oJ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[119])))
	ak = Fn2065(m, bp+733184, oG, oH, oI, oJ)
	a = m.M
	if ak == 0 {
		C = gR
		D = e
		goto d
	}
	oK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	oL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oM = m.G9
	oN = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[94])))
	if oL != oM {
		goto cn
	}
	oO = m.Env.PyDict_SetItem(m, e, gS, ak)
	a = m.M
	gT = oO
co:
	gU = 0
	if gU <= gT {
		goto cp
	}
	k = gR
	l = e
	n = ak
	o = gU
	p = 0
	goto b
cn:
	oP = m.Env.PyObject_SetItem(m, e, gS, ak)
	a = m.M
	gT = oP
	goto co
cp:
	gV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gV {
		goto av
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gW
	if gW != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
av:
	gX = 433
	bq = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[120])))
	oR = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[84])))
	oS = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[24])))
	oT = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[121])))
	al = Fn2065(m, bq+733200, oQ, oR, oS, oT)
	a = m.M
	if al == 0 {
		C = gX
		D = e
		goto d
	}
	oU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	oV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	oW = m.G9
	oX = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[122])))
	if oV != oW {
		goto cq
	}
	oY = m.Env.PyDict_SetItem(m, e, gY, al)
	a = m.M
	gZ = oY
cr:
	g0 = 0
	if g0 <= gZ {
		goto cs
	}
	k = gX
	l = e
	n = al
	o = g0
	p = 0
	goto b
cq:
	oZ = m.Env.PyObject_SetItem(m, e, gY, al)
	a = m.M
	gZ = oZ
	goto cr
cs:
	g1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g1 {
		goto aw
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = g2
	if g2 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aw:
	g3 = 444
	br = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[123])))
	o1 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[84])))
	o2 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[24])))
	o3 = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[124])))
	am = Fn2065(m, br+733216, o0, o1, o2, o3)
	a = m.M
	if am == 0 {
		C = g3
		D = e
		goto d
	}
	o4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	o5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o6 = m.G9
	o7 = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[125])))
	if o5 != o6 {
		goto ct
	}
	o8 = m.Env.PyDict_SetItem(m, e, g4, am)
	a = m.M
	g5 = o8
cu:
	g6 = 0
	if g6 <= g5 {
		goto cv
	}
	k = g3
	l = e
	n = am
	o = g6
	p = 0
	goto b
ct:
	o9 = m.Env.PyObject_SetItem(m, e, g4, am)
	a = m.M
	g5 = o9
	goto cu
cv:
	g7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < g7 {
		goto ax
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = g8
	if g8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ax:
	g9 = 447
	bs = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[126])))
	pb = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[84])))
	pc = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[24])))
	pd = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[127])))
	an = Fn2065(m, bs+733232, pa, pb, pc, pd)
	a = m.M
	if an == 0 {
		C = g9
		D = e
		goto d
	}
	pe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pg = m.G9
	ph = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[128])))
	if pf != pg {
		goto cw
	}
	pi = m.Env.PyDict_SetItem(m, e, ha, an)
	a = m.M
	hb = pi
cx:
	hc = 0
	if hc <= hb {
		goto cy
	}
	k = g9
	l = e
	n = an
	o = hc
	p = 0
	goto b
cw:
	pj = m.Env.PyObject_SetItem(m, e, ha, an)
	a = m.M
	hb = pj
	goto cx
cy:
	hd = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hd {
		goto ay
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = he
	if he != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ay:
	hf = 484
	bt = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[129])))
	pl = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[84])))
	pm = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[24])))
	pn = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[130])))
	ao = Fn2065(m, bt+733248, pk, pl, pm, pn)
	a = m.M
	if ao == 0 {
		C = hf
		D = e
		goto d
	}
	po = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	pp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pq = m.G9
	pr = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[131])))
	if pp != pq {
		goto cz
	}
	ps = m.Env.PyDict_SetItem(m, e, hg, ao)
	a = m.M
	hh = ps
cA:
	hi = 0
	if hi <= hh {
		goto cB
	}
	k = hf
	l = e
	n = ao
	o = hi
	p = 0
	goto b
cz:
	pt = m.Env.PyObject_SetItem(m, e, hg, ao)
	a = m.M
	hh = pt
	goto cA
cB:
	hj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < hj {
		goto az
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = hk
	if hk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
az:
	hl = 490
	bu = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[132])))
	pv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[84])))
	pw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[24])))
	px = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[133])))
	ap = Fn2065(m, bu+733264, pu, pv, pw, px)
	a = m.M
	if ap == 0 {
		C = hl
		D = e
		goto d
	}
	py = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pA = m.G9
	pB = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[134])))
	if pz != pA {
		goto cC
	}
	pC = m.Env.PyDict_SetItem(m, e, hm, ap)
	a = m.M
	hn = pC
cD:
	ho = 0
	if ho <= hn {
		goto cE
	}
	k = hl
	l = e
	n = ap
	o = ho
	p = 0
	goto b
cC:
	pD = m.Env.PyObject_SetItem(m, e, hm, ap)
	a = m.M
	hn = pD
	goto cD
cE:
	hp = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hp {
		goto aA
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hq
	if hq != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aA:
	hr = 512
	bv = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[135])))
	pF = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[84])))
	pG = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[24])))
	pH = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[136])))
	aq = Fn2065(m, bv+733280, pE, pF, pG, pH)
	a = m.M
	if aq == 0 {
		C = hr
		D = e
		goto d
	}
	pI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	pJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pK = m.G9
	pL = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[137])))
	if pJ != pK {
		goto cF
	}
	pM = m.Env.PyDict_SetItem(m, e, hs, aq)
	a = m.M
	ht = pM
cG:
	hu = 0
	if hu <= ht {
		goto cH
	}
	k = hr
	l = e
	n = aq
	o = hu
	p = 0
	goto b
cF:
	pN = m.Env.PyObject_SetItem(m, e, hs, aq)
	a = m.M
	ht = pN
	goto cG
cH:
	hv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hv {
		goto aB
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hw
	if hw != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aB:
	hx = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[27])))
	pP = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[112])))
	hy = 417
	pQ = m.G8
	aE = Fn2067(m, pQ, pP, pO, e)
	a = m.M
	if aE == 0 {
		C = hy
		D = e
		goto d
	}
	pR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	cD = 0
	hz = m.G1
	pS = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[24])))
	pT = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[112])))
	pU = m.Env.PyDict_SetItem(m, pS, pT, aE)
	a = m.M
	if !(cD <= pU) {
		k = hy
		l = e
		n = aE
		o = cD
		p = 0
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hA {
		goto aC
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = hB
	if hB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aC:
	hC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hC {
		goto aD
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hD
	if hD != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aD:
	pV = m.G11
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = pV
	B = m.Env.PyTuple_FromArray(m, g+48, int32(1))
	a = m.M
	if B == 0 {
		b = 1
		c = 545
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hE {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = hE + 1
cI:
	h = Fn2068(m, B)
	a = m.M
	if h == 0 {
		k = 545
		l = B
		n = B
		o = cD
		p = 0
		goto b
	}
	hF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hF {
		goto aE
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hG
	if hG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aE:
	i = Fn2069(m, h)
	a = m.M
	if i != 0 {
		goto cJ
	}
	hJ = 0
cK:
	w = 545
	v = h
	x = B
	y = hJ
	z = 0
	A = 0
	goto e
cL:
	if h == B {
		goto aF
	}
	hK = 0
	pX = m.G1
	pY = m.Env.PyDict_SetItemString(m, d, pX+89022, B)
	a = m.M
	if hK <= pY {
		goto aF
	}
	w = 545
	v = h
	x = B
	y = i
	z = d
	A = hK
	goto e
cJ:
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[138])))
	pW = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[84])))
	d = Fn2066(m, i, h, hI, hI, pW)
	a = m.M
	if d != 0 {
		goto cL
	}
	hJ = i
	goto cK
aF:
	hL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hL {
		goto aG
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hM
	if hM != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aG:
	cE = 0
	j = m.Env.PyList_New(m, cE)
	a = m.M
	if j == 0 {
		w = 545
		v = h
		x = 0
		y = i
		z = d
		A = cE
		goto e
	}
	hN = 547
	bw = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[139])))
	p0 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[84])))
	p1 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[24])))
	p2 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[140])))
	K = Fn2065(m, bw+733296, pZ, p0, p1, p2)
	a = m.M
	if K == 0 {
		w = hN
		v = h
		x = j
		y = i
		z = d
		A = cE
		goto e
	}
	p3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	p4 = m.Env.PyList_Append(m, j, K)
	a = m.M
	p5 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(K)+64)) = cF
	hO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < hO {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = hO + 1
cM:
	p6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p7 = m.G9
	p8 = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[91])))
	if p6 != p7 {
		goto cN
	}
	p9 = m.Env.PyDict_SetItem(m, d, hP, K)
	a = m.M
	hQ = p9
cO:
	if 0 <= hQ {
		goto cP
	}
	w = hN
	v = h
	x = j
	y = i
	z = d
	A = K
	goto e
cN:
	qa = m.Env.PyObject_SetItem(m, d, hP, K)
	a = m.M
	hQ = qa
	goto cO
cP:
	hR = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hR {
		goto aH
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hS
	if hS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aH:
	hT = 551
	bx = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[142])))
	qc = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[84])))
	qd = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[24])))
	qe = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[143])))
	ar = Fn2065(m, bx+733312, qb, qc, qd, qe)
	a = m.M
	if ar == 0 {
		q = hT
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	qg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qh = m.G9
	qi = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[144])))
	if qg != qh {
		goto cQ
	}
	qj = m.Env.PyDict_SetItem(m, d, hU, ar)
	a = m.M
	hV = qj
cR:
	if hV < 0 {
		w = hT
		v = h
		x = j
		y = i
		z = d
		A = ar
		goto e
	}
	hW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hW {
		goto aI
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hX
	if hX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aI:
	hY = 554
	by = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[145])))
	qm = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[84])))
	qn = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[24])))
	qo = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[146])))
	S = Fn2065(m, by+733328, ql, qm, qn, qo)
	a = m.M
	if S == 0 {
		q = hY
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	qq = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cG
	hZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < hZ {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = hZ + 1
cS:
	qr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qs = m.G9
	qt = m.G1
	h0 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[147])))
	if qr != qs {
		goto cT
	}
	qu = m.Env.PyDict_SetItem(m, d, h0, S)
	a = m.M
	h1 = qu
cU:
	if h1 < 0 {
		w = hY
		v = h
		x = j
		y = i
		z = d
		A = S
		goto e
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h2 {
		goto aJ
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h3
	if h3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aJ:
	h4 = 559
	bz = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[148])))
	qx = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[84])))
	qy = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[24])))
	qz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[149])))
	T = Fn2065(m, bz+733344, qw, qx, qy, qz)
	a = m.M
	if T == 0 {
		q = h4
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	qB = m.Env.PyList_Append(m, j, T)
	a = m.M
	qC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qD = m.G9
	qE = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[150])))
	if qC != qD {
		goto cV
	}
	qF = m.Env.PyDict_SetItem(m, d, h5, T)
	a = m.M
	h6 = qF
cW:
	if h6 < 0 {
		w = h4
		v = h
		x = j
		y = i
		z = d
		A = T
		goto e
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h7 {
		goto aK
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h8
	if h8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aK:
	h9 = 564
	bA = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[151])))
	qI = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[84])))
	qJ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[24])))
	qK = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[152])))
	as = Fn2065(m, bA+733360, qH, qI, qJ, qK)
	a = m.M
	if as == 0 {
		q = h9
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	qM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qN = m.G9
	qO = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[153])))
	if qM != qN {
		goto cX
	}
	qP = m.Env.PyDict_SetItem(m, d, ia, as)
	a = m.M
	ib = qP
cY:
	if ib < 0 {
		w = h9
		v = h
		x = j
		y = i
		z = d
		A = as
		goto e
	}
	ic = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ic {
		goto aL
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = id
	if id != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aL:
	ie = 568
	bB = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[154])))
	qS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[84])))
	qT = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[24])))
	qU = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[155])))
	at = Fn2065(m, bB+733376, qR, qS, qT, qU)
	a = m.M
	if at == 0 {
		q = ie
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	qV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	qX = m.G9
	qY = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[94])))
	if qW != qX {
		goto cZ
	}
	qZ = m.Env.PyDict_SetItem(m, d, ig, at)
	a = m.M
	ih = qZ
c0:
	if ih < 0 {
		w = ie
		v = h
		x = j
		y = i
		z = d
		A = at
		goto e
	}
	ii = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ii {
		goto aM
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ij
	if ij != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aM:
	ik = 572
	bC = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[156])))
	q2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[84])))
	q3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[24])))
	q4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[157])))
	U = Fn2065(m, bC+733392, q1, q2, q3, q4)
	a = m.M
	if U == 0 {
		q = ik
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	q5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	q6 = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = cH
	il = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < il {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = il + 1
c1:
	q7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q8 = m.G9
	q9 = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[159])))
	if q7 != q8 {
		goto c2
	}
	ra = m.Env.PyDict_SetItem(m, d, im, U)
	a = m.M
	in = ra
c3:
	if in < 0 {
		w = ik
		v = h
		x = j
		y = i
		z = d
		A = U
		goto e
	}
	io = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < io {
		goto aN
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ip
	if ip != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aN:
	iq = 578
	bD = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[160])))
	rd = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[84])))
	re = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[24])))
	rf = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[161])))
	au = Fn2065(m, bD+733408, rc, rd, re, rf)
	a = m.M
	if au == 0 {
		q = iq
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	rg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ri = m.G9
	rj = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[162])))
	if rh != ri {
		goto c4
	}
	rk = m.Env.PyDict_SetItem(m, d, ir, au)
	a = m.M
	is = rk
c5:
	if is < 0 {
		w = iq
		v = h
		x = j
		y = i
		z = d
		A = au
		goto e
	}
	it = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < it {
		goto aO
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iu
	if iu != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aO:
	iv = 581
	bE = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[163])))
	rn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[84])))
	ro = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[24])))
	rp = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[164])))
	V = Fn2065(m, bE+733424, rm, rn, ro, rp)
	a = m.M
	if V == 0 {
		q = iv
		r = h
		s = j
		t = i
		u = d
		goto c
	}
	rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	rr = m.Env.PyList_Append(m, j, V)
	a = m.M
	rs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rt = m.G9
	ru = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ru)+uint32(_consts[165])))
	if rs != rt {
		goto c6
	}
	rv = m.Env.PyDict_SetItem(m, d, iw, V)
	a = m.M
	ix = rv
c7:
	if ix < 0 {
		w = iv
		v = h
		x = j
		y = i
		z = d
		A = V
		goto e
	}
	iy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iy {
		goto aP
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iz
	if iz != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aP:
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[138])))
	av = Fn2067(m, i, ry, h, d)
	a = m.M
	if av != 0 {
		goto c8
	}
	w = 545
	v = h
	x = j
	y = i
	z = d
	A = 0
	goto e
cQ:
	qk = m.Env.PyObject_SetItem(m, d, hU, ar)
	a = m.M
	hV = qk
	goto cR
cT:
	qv = m.Env.PyObject_SetItem(m, d, h0, S)
	a = m.M
	h1 = qv
	goto cU
cV:
	qG = m.Env.PyObject_SetItem(m, d, h5, T)
	a = m.M
	h6 = qG
	goto cW
cX:
	qQ = m.Env.PyObject_SetItem(m, d, ia, as)
	a = m.M
	ib = qQ
	goto cY
cZ:
	q0 = m.Env.PyObject_SetItem(m, d, ig, at)
	a = m.M
	ih = q0
	goto c0
c2:
	rb = m.Env.PyObject_SetItem(m, d, im, U)
	a = m.M
	in = rb
	goto c3
c4:
	rl = m.Env.PyObject_SetItem(m, d, ir, au)
	a = m.M
	is = rl
	goto c5
c6:
	rw = m.Env.PyObject_SetItem(m, d, iw, V)
	a = m.M
	ix = rw
	goto c7
c8:
	rz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	Fn2070(m, j, av)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iA {
		goto aQ
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iB
	if iB != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aQ:
	iC = 0
	iD = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[24])))
	rB = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[138])))
	rC = m.Env.PyDict_SetItem(m, rA, rB, av)
	a = m.M
	if !(iC <= rC) {
		w = 545
		v = h
		x = iC
		y = i
		z = d
		A = av
		goto e
	}
	iE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iE {
		goto aR
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iF
	if iF != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aR:
	iG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iG {
		goto aS
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iH
	if iH != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	iI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iI {
		goto aT
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iJ
	if iJ != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aT:
	iK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iK {
		goto aU
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iL
	if iL != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aU:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		goto f
	}
	iM = 0
	iN = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[24])))
	rE = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[166])))
	rF = m.Env.PyDict_SetItem(m, rD, rE, a3)
	a = m.M
	if !(iM <= rF) {
		iO = 0
		q = 1
		r = a3
		s = iM
		t = iO
		u = iO
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < iP {
		goto h
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = iQ
	if iQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto h
aZ:
	rN = m.Env.PyErr_Occurred(m)
	a = m.M
	if rN != 0 {
		goto h
	}
	rO = m.G1
	rP = m.G3
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	m.Env.PyErr_SetString(m, rQ, rO+44254)
	a = m.M
	goto h
a1:
	jm = 0
	goto a2
}
func Fn5010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var uQ, b, ku, ev, kv, uR, kw, kx, cM, uS, hk, uT, ky, kz, kA, kB int32
	var kC, h, kD, kE, uU, hl, uV, cN, kF, kG, uW, uX, uY, kH, aJ, uZ int32
	var u0, hm, hn, kI, kJ, kK, kL, cO, kM, cs, kN, kO, n, kP, kQ, kR int32
	var kS, ew, u1, kT, u2, kU, u3, u4, bD, N, u5, u6, u7, u8, kV, u9 int32
	var va, kW, C, i, kX, kY, c, P, k, R, kZ, o, U, ho, t, as int32
	var k0, vb, vc, k1, k2, k3, ex, at, vd, k4, aK, u, ey, hp, k5, k6 int32
	var aR, d, e, r, f, g, j, p, s, aA, ve, vf, k7, vg, hq, k8 int32
	var hr, k9, la, hs, ht, lb, lc, vh, vi, vj, ld, le, lf, vk, hu, vl int32
	var cP, lg, lh, vm, vn, vo, li, aL, vp, vq, cQ, cR, lj, lk, hv, hw int32
	var ll, lm, bE, aS, ez, eA, vr, ln, ct, lo, lp, lq, lr, vs, eB, ls int32
	var lt, lu, lv, vt, lw, vu, lx, vv, vw, v, hx, vx, vy, vz, vA, aT int32
	var vB, ly, vC, lz, vD, vE, bF, lA, lB, lC, lD, lE, vF, vG, hy, vH int32
	var vI, vJ, lF, vK, lG, vL, vM, aM, vN, lH, vO, lI, vP, vQ, eC, lJ int32
	var lK, A, lL, lM, lN, vR, lO, vS, lP, vT, vU, cu, eD, lQ, lR, vV int32
	var vW, bG, lS, vX, lT, vY, vZ, v0, v1, v2, lU, lV, v3, lW, v4, lX int32
	var v5, v6, aB, lY, lZ, l3, v7, v8, l4, aC, l5, hz, l6, l7, l8, l9 int32
	var ma, v9, wa, mb, mc, wb, wc, md, me, mf, mg, mh, wd, we, wf, wg int32
	var mi, mj, mk, wh, wi, eE, ml, mm, z, mn, wj, hA, wk, cS, mo, mp int32
	var wl, wm, wn, mq, aF, cv, wo, wp, hB, hC, mr, ms, mt, mu, cw, bH int32
	var mv, mw, wq, bI, mx, S, my, mz, mA, mB, mC, mD, mE, mF, hD, mG int32
	var mH, mI, mJ, wr, ws, mK, mL, eF, mM, wt, mN, hE, mO, mP, cT, wu int32
	var wv, ww, wx, hF, mQ, mR, mS, wy, wz, wA, eG, mT, hG, mU, mV, hH int32
	var mW, cU, cV, mX, mY, aw, mZ, m0, wB, hI, bJ, cW, m1, wC, wD, cX int32
	var m2, m3, m4, m5, m6, y, B, wE, wF, m7, wG, m8, wH, wI, aN, m9 int32
	var wJ, na, wK, nb, wL, wM, bK, nc, nd, ne, wN, wO, aG, cY, nf, ng int32
	var wP, wQ, wR, wS, nh, ni, eH, nj, nk, nl, nm, wT, wU, nn, no, np int32
	var eI, nq, wV, nr, hJ, H, eJ, ns, au, av, aD, wW, wX, nt, wY, hK int32
	var nu, hL, nv, nw, hM, hN, nx, ny, wZ, w0, w1, nz, nA, cx, I, nB int32
	var nC, nD, w2, w3, nE, w4, w5, w6, D, nF, nG, nH, nI, nJ, nK, nL int32
	var nM, hO, cy, nN, nO, nP, nQ, hP, cZ, nR, hQ, cz, hR, nS, nT, aH int32
	var nU, nV, nW, nX, w7, w8, w9, xa, xb, nY, xc, xd, cA, nZ, xe, n0 int32
	var n1, cB, n2, n3, hS, n4, xf, xg, xh, n5, n6, n7, n8, n9, oa, ob int32
	var oc, od, oe, hT, hU, hV, of, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, hW, hX, og, oh, oi, da, db, eK, oj, ok, ol, om, on, xi, oo int32
	var op, xj, xk, xl, eL, hY, hZ, h0, h1, h2, h3, eM, eN, h4, h5, h6 int32
	var oq, or, os, ot, ou, ov, ow, ox, oy, dc, oz, oA, oB, eO, oC, oD int32
	var dd, oE, oF, q, cC, oG, oH, bL, oI, oJ, xm, h7, xn, de, oK, oL int32
	var xo, xp, xq, oM, bM, oN, oO, oP, oQ, oR, oS, oT, oU, oV, xr, oW int32
	var xs, oX, xt, xu, bN, oY, oZ, o0, o1, o2, xv, xw, xx, o3, o4, aO int32
	var o5, o6, df, w, o7, o8, o9, xy, h8, xz, dg, pa, pb, xA, xB, xC int32
	var pc, aP, xD, xE, h9, ia, pd, pe, pf, pg, cD, ph, bO, pi, xF, bP int32
	var pj, l, pk, pl, pm, pn, po, pp, pq, pr, ps, aU, pt, pu, pv, eP int32
	var pw, xG, px, py, aV, xH, xI, pz, pA, pB, pC, aW, pD, pE, xJ, dh int32
	var xK, xL, xM, xN, xO, cE, pF, pG, xP, eQ, di, eR, pH, ib, pI, pJ int32
	var pK, pL, pM, pN, pO, eS, pP, xQ, pQ, pR, bQ, xR, xS, pS, pT, pU int32
	var pV, aX, pW, pX, xT, dj, xU, xV, xW, xX, xY, aY, pY, pZ, ic, cF int32
	var dk, eT, p0, id, p1, p2, p3, p4, p5, p6, T, p7, p8, p9, qa, qb int32
	var xZ, x0, qc, qd, eU, qe, x1, qf, ie, qg, qh, dl, x2, x3, x4, x5 int32
	var ig, qi, qj, qk, x6, x7, x8, eV, ql, ih, qm, qn, ii, qo, dm, dn int32
	var qp, qq, ax, qr, qs, x9, ij, bR, do, qt, ya, yb, dp, qu, qv, qw int32
	var qx, qy, x, E, qz, qA, qB, qC, qD, yc, ik, yd, dq, qE, qF, ye int32
	var yf, yg, qG, aQ, yh, yi, il, im, qH, qI, qJ, qK, bS, cG, qL, qM int32
	var yj, yk, bT, qN, O, qO, qP, qQ, qR, qS, qT, qU, qV, qW, in, qX int32
	var qY, qZ, yl, io, ym, dr, q0, q1, q2, yn, yo, yp, ip, yq, ds, iq int32
	var q3, q4, yr, ys, yt, yu, yv, yw, aZ, q5, q6, yx, ir, yy, dt, q7 int32
	var q8, yz, yA, yB, q9, bU, ra, rb, rc, rd, re, rf, rg, yC, yD, cH int32
	var rh, ri, eW, yE, rj, rk, rl, yF, yG, rm, rn, ro, eX, yH, rp, yI int32
	var J, is, eY, F, G, aI, yJ, yK, rq, yL, it, rr, iu, rs, rt, iv int32
	var iw, ru, rv, yM, yN, yO, rw, rx, ry, rz, yP, rA, yQ, rB, yR, yS int32
	var bV, rC, yT, rD, rE, rF, a0, K, du, rG, yU, yV, rH, rI, eZ, rJ int32
	var yW, rK, ix, rL, rM, dv, yX, yY, yZ, y0, iy, rN, rO, rP, y1, y2 int32
	var y3, e0, rQ, iz, rR, iA, rS, rT, dw, dx, rU, rV, iB, ay, rW, rX int32
	var y4, iC, bW, dy, rY, y5, y6, cI, rZ, r0, r1, r2, r3, aE, Q, r4 int32
	var r5, r6, r7, iD, r8, r9, sa, y7, y8, cJ, sb, sc, sd, se, y9, sf int32
	var sg, sh, si, sj, za, sk, sl, zb, zc, zd, dz, dA, dB, dC, dD, dE int32
	var dF, sm, sn, so, sp, sq, sr, ss, dG, st, su, sv, sw, sx, sy, sz int32
	var sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, e1, e2, e3 int32
	var e4, e5, e6, sN, sO, sP, sQ, sR, ze, sS, sT, zf, zg, zh, iE, e7 int32
	var e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, az, iF, iG, sU int32
	var sV, sW, sX, sY, sZ, bX, bY, fk, fl, s0, s1, s2, s3, s4, s5, s6 int32
	var s7, s8, s9, ta, tb, tc, td, te, tf, tg, dH, iH, iI, iJ, iK, iL int32
	var iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh int32
	var ji, jj, jk, jl, jm, jn, jo, jp, jq, jr, th, fm, fn, cK, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, fH, fI, fJ, fK, ti, tj, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ int32
	var tk, tl, tm, tn, to, dI, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz, tA, jR, jS, jT int32
	var jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, tB, tC, tD, tE, tF, tG int32
	var tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, tS, j4, tT, tU int32
	var tV, tW, cL, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, tX int32
	var tY, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, tZ, t0, cq, f2, f3, f4, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, gq, gr, t1, t2, j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf int32
	var kg, kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, gs, gt int32
	var gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, t3, t4, gR, gS, gT, gU, gV, gW, gX int32
	var gY, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, cr, hc int32
	var hd, t5, t6, he, hf, hg, L, V, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, t7, t8 int32
	var t9, eb, ec, hh, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ua, ub, uc, ud, ue, uf, ug, uh, ui, uj int32
	var uk, ul, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux, uy, uz int32
	var uA, uB, uC, uD, uE, uF, uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP int32
	var hi, hj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = uS, v1, wx, wA, xb, xl, xH, xR, x5, x8, yw, y0, y3, zd, zh
	uQ = m.G0
	b = uQ - 224
	m.G0 = b
	ku = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[167])))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[168])))
	if kv < 1 {
		goto aF
	}
	uR = *(*int32)(unsafe.Add(a, uint32(ev)+16))
	if uR != 12 {
		goto aF
	}
	kw = m.G1
	kx = kv + -1
	*(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[168]))) = kx
	cM = *(*int32)(unsafe.Add(a, uint32(kw+946612+kx<<2)+3752))
	*(*int32)(unsafe.Add(a, uint32(cM)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(cM))) = 0
	uS = m.Env.PyObject_Init(m, cM, ev)
	a = m.M
	m.Env.PyObject_GC_Track(m, cM)
	a = m.M
	h = cM
cG:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	kD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kD {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kD + 1
cH:
	kE = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[169])))
	hl = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[170])))
	uV = *(*int32)(unsafe.Add(a, uint32(hl)+12))
	cN = m.Env.X_PyDict_GetItem_KnownHash(m, uU, hl, uV)
	a = m.M
	if cN == 0 {
		goto cI
	}
	kF = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kF {
		aJ = cN
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = kF + 1
	aJ = cN
aG:
	uZ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	u0 = m.G32
	if uZ == u0 {
		goto cJ
	}
	cO = aJ
	kM = b + 196
	cs = 0
	kN = -2147483647
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	kO = 0
	n = Fn4655(m, cO, kM, kN, kO)
	a = m.M
	if cs == kO {
		goto B
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kP {
		goto B
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kQ
	if kQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
B:
	kR = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kR {
		goto aH
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kS
	if kS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aH:
	ew = 0
	if n != 0 {
		goto cL
	}
	he = ew
	hf = h
	hg = 1009
C:
	L = 0
	V = b
	W = L
	X = he
	Y = hf
	Z = hg
	aa = L
	ab = L
	ac = L
	ad = L
	ae = L
	af = L
	ag = L
	ah = L
	ai = L
	aj = L
	ak = L
	al = L
	am = L
	an = L
	ao = L
	ap = L
	aq = L
	ar = L
a:
	t7 = m.G1
	Fn4659(m, t7+23388, Z, t7+1823)
	a = m.M
	t8 = 0
	t9 = V
	eb = W
	ec = X
	hh = Y
	ed = aa
	ee = ab
	ef = ac
	eg = ad
	eh = ae
	ei = af
	ej = ag
	ek = ah
	el = ai
	em = aj
	en = ak
	eo = al
	ep = am
	eq = an
	er = ao
	es = ap
	et = aq
	eu = ar
cM:
	if ed == 0 {
		goto D
	}
	ua = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ua {
		goto D
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ub
	if ub != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
D:
	if eu == 0 {
		goto E
	}
	uc = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < uc {
		goto E
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = ud
	if ud != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
E:
	if et == 0 {
		goto F
	}
	ue = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ue {
		goto F
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = uf
	if uf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
F:
	if es == 0 {
		goto G
	}
	ug = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ug {
		goto G
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = uh
	if uh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
G:
	if er == 0 {
		goto H
	}
	ui = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ui {
		goto H
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = uj
	if uj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
H:
	if eq == 0 {
		goto I
	}
	uk = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < uk {
		goto I
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = ul
	if ul != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
I:
	if ep == 0 {
		goto J
	}
	um = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < um {
		goto J
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = un
	if un != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
J:
	if eo == 0 {
		goto K
	}
	uo = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < uo {
		goto K
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = up
	if up != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
K:
	if en == 0 {
		goto L
	}
	uq = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < uq {
		goto L
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ur
	if ur != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
L:
	if em == 0 {
		goto M
	}
	us = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < us {
		goto M
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = ut
	if ut != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
M:
	if el == 0 {
		goto N
	}
	uu = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < uu {
		goto N
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = uv
	if uv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
N:
	if ek == 0 {
		goto O
	}
	uw = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < uw {
		goto O
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ux
	if ux != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
O:
	if ej == 0 {
		goto P
	}
	uy = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < uy {
		goto P
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = uz
	if uz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
P:
	if ei == 0 {
		goto Q
	}
	uA = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < uA {
		goto Q
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = uB
	if uB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
Q:
	if eh == 0 {
		goto R
	}
	uC = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < uC {
		goto R
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = uD
	if uD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
R:
	if eg == 0 {
		goto S
	}
	uE = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < uE {
		goto S
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = uF
	if uF != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
S:
	if ef == 0 {
		goto T
	}
	uG = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < uG {
		goto T
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = uH
	if uH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
T:
	if ee == 0 {
		goto U
	}
	uI = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < uI {
		goto U
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = uJ
	if uJ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
U:
	if eb == 0 {
		goto V
	}
	uK = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < uK {
		goto V
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = uL
	if uL != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
V:
	if ec == 0 {
		goto W
	}
	uM = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < uM {
		goto W
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = uN
	if uN != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
W:
	uO = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < uO {
		goto aI
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = uP
	if uP != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
aI:
	m.G0 = t9 + 224
	return t8
aF:
	hk = 0
	uT = *(*int32)(unsafe.Add(a, uint32(ev)+152))
	ky = m.T0[uT].(func(*base.Module, int32, int32) int32)(m, ev, hk)
	a = m.M
	if ky != 0 {
		h = ky
		goto cG
	}
	kz = 1004
	kA = m.G5
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < kB {
		he = hk
		hf = kA
		hg = kz
		goto C
	}
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(kC))) = kB + 1
	he = hk
	hf = kC
	hg = kz
	goto C
aJ:
	he = 0
	hf = h
	hg = 1009
	goto C
cI:
	kG = m.Env.PyErr_Occurred(m)
	a = m.M
	if kG == 0 {
		goto cN
	}
	uW = m.G20
	uX = *(*int32)(unsafe.Add(a, uint32(uW)))
	uY = m.Env.PyErr_GivenExceptionMatches(m, kG, uX)
	a = m.M
	if uY == 0 {
		goto aJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cN:
	kH = Fn4666(m, hl)
	a = m.M
	if kH == 0 {
		goto aJ
	}
	aJ = kH
	goto aG
cJ:
	hm = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	kI = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < kI {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(hn))) = kI + 1
cO:
	kJ = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < kJ {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(hm))) = kJ + 1
cP:
	kK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kK {
		goto aK
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kL
	if kL != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aK:
	cO = hm
	kM = b + 192
	cs = hn
	kN = 2
	goto cK
cL:
	u1 = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[171])))
	u2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	kU = *(*int32)(unsafe.Add(a, uint32(u2)+72))
	if kU == 0 {
		goto cQ
	}
	u3 = m.T0[kU].(func(*base.Module, int32, int32) int32)(m, l0, kT)
	a = m.M
	bD = u3
cR:
	if bD != 0 {
		goto cS
	}
	N = 0
	V = b
	W = N
	X = ew
	Y = h
	Z = 1011
	aa = n
	ab = N
	ac = N
	ad = N
	ae = N
	af = N
	ag = N
	ah = N
	ai = N
	aj = N
	ak = N
	al = N
	am = N
	an = N
	ao = N
	ap = N
	aq = N
	ar = N
	goto a
cQ:
	u4 = m.Env.PyObject_GetAttr(m, l0, kT)
	a = m.M
	bD = u4
	goto cR
cS:
	u5 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[172])))
	u7 = m.Env.PyObject_GetOptionalAttr(m, bD, u6, b+192)
	a = m.M
	if u7 != 0 {
		goto cT
	}
	u8 = m.G26
	kV = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < kV {
		goto cU
	}
	u9 = m.G26
	*(*int32)(unsafe.Add(a, uint32(u9))) = kV + 1
cU:
	va = m.G26
	i = va
cV:
	kX = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kX {
		goto aL
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = kY
	if kY != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aL:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto cW
	}
	P = 0
	V = b
	W = P
	X = ew
	Y = h
	Z = 1013
	aa = n
	ab = P
	ac = P
	ad = P
	ae = P
	af = P
	ag = P
	ah = P
	ai = P
	aj = P
	ak = P
	al = P
	am = P
	an = P
	ao = P
	ap = P
	aq = P
	ar = i
	goto a
k:
	if cr == 0 {
		goto X
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < t5 {
		goto X
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = t6
	if t6 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
X:
	V = gR
	W = hc
	X = hd
	Y = gS
	Z = gT
	aa = gU
	ab = gV
	ac = gW
	ad = gX
	ae = gY
	af = gZ
	ag = g0
	ah = g1
	ai = g2
	aj = g3
	ak = g4
	al = g5
	am = g6
	an = g7
	ao = g8
	ap = g9
	aq = ha
	ar = hb
	goto a
aM:
	t3 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < t3 {
		gR = gs
		gS = gu
		gT = gv
		gU = gw
		gV = gx
		gW = gy
		gX = gz
		gY = gA
		gZ = gB
		g0 = gC
		g1 = gD
		g2 = gE
		g3 = gF
		g4 = gG
		g5 = gH
		g6 = gI
		g7 = gJ
		g8 = gK
		g9 = gL
		ha = gM
		hb = gN
		cr = gO
		hc = gP
		hd = gQ
		goto k
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = t4
	if t4 != 0 {
		gR = gs
		gS = gu
		gT = gv
		gU = gw
		gV = gx
		gW = gy
		gX = gz
		gY = gA
		gZ = gB
		g0 = gC
		g1 = gD
		g2 = gE
		g3 = gF
		g4 = gG
		g5 = gH
		g6 = gI
		g7 = gJ
		g8 = gK
		g9 = gL
		ha = gM
		hb = gN
		cr = gO
		hc = gP
		hd = gQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
	gR = gs
	gS = gu
	gT = gv
	gU = gw
	gV = gx
	gW = gy
	gX = gz
	gY = gA
	gZ = gB
	g0 = gC
	g1 = gD
	g2 = gE
	g3 = gF
	g4 = gG
	g5 = gH
	g6 = gI
	g7 = gJ
	g8 = gK
	g9 = gL
	ha = gM
	hb = gN
	cr = gO
	hc = gP
	hd = gQ
	goto k
aN:
	if j6 == 0 {
		gR = j5
		gS = j7
		gT = j8
		gU = j9
		gV = ka
		gW = kb
		gX = kc
		gY = kd
		gZ = ke
		g0 = kf
		g1 = kg
		g2 = kh
		g3 = ki
		g4 = kj
		g5 = kk
		g6 = kl
		g7 = km
		g8 = kn
		g9 = ko
		ha = kp
		hb = kq
		cr = kr
		hc = ks
		hd = kt
		goto k
	}
	gs = j5
	gt = j6
	gu = j7
	gv = j8
	gw = j9
	gx = ka
	gy = kb
	gz = kc
	gA = kd
	gB = ke
	gC = kf
	gD = kg
	gE = kh
	gF = ki
	gG = kj
	gH = kk
	gI = kl
	gJ = km
	gK = kn
	gL = ko
	gM = kp
	gN = kq
	gO = kr
	gP = ks
	gQ = kt
	goto aM
l:
	if cq == 0 {
		goto Y
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < t1 {
		goto Y
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = t2
	if t2 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
Y:
	j5 = f2
	j6 = f3
	j7 = f4
	j8 = f5
	j9 = f7
	ka = f8
	kb = f9
	kc = ga
	kd = gb
	ke = gc
	kf = gd
	kg = ge
	kh = gf
	ki = gg
	kj = gh
	kk = gn
	kl = f6
	km = gi
	kn = gj
	ko = gk
	kp = gl
	kq = gm
	kr = gp
	ks = gq
	kt = gr
	goto aN
f:
	tZ = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < tZ {
		cq = bZ
		f2 = b0
		f3 = b1
		f4 = b2
		f5 = b3
		f6 = b4
		f7 = b5
		f8 = b6
		f9 = b7
		ga = b8
		gb = b9
		gc = ca
		gd = cb
		ge = cc
		gf = cd
		gg = ce
		gh = cf
		gi = cg
		gj = ch
		gk = ci
		gl = cj
		gm = ck
		gn = cl
		gp = cm
		gq = co
		gr = cp
		goto l
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = t0
	if t0 != 0 {
		cq = bZ
		f2 = b0
		f3 = b1
		f4 = b2
		f5 = b3
		f6 = b4
		f7 = b5
		f8 = b6
		f9 = b7
		ga = b8
		gb = b9
		gc = ca
		gd = cb
		ge = cc
		gf = cd
		gg = ce
		gh = cf
		gi = cg
		gj = ch
		gk = ci
		gl = cj
		gm = ck
		gn = cl
		gp = cm
		gq = co
		gr = cp
		goto l
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	cq = bZ
	f2 = b0
	f3 = b1
	f4 = b2
	f5 = b3
	f6 = b4
	f7 = b5
	f8 = b6
	f9 = b7
	ga = b8
	gb = b9
	gc = ca
	gd = cb
	ge = cc
	gf = cd
	gg = ce
	gh = cf
	gi = cg
	gj = ch
	gk = ci
	gl = cj
	gm = ck
	gn = cl
	gp = cm
	gq = co
	gr = cp
	goto l
c:
	if bA == 0 {
		cq = bc
		f2 = bd
		f3 = be
		f4 = bf
		f5 = bg
		f6 = bh
		f7 = bi
		f8 = bj
		f9 = bk
		ga = bl
		gb = bm
		gc = bn
		gd = bo
		ge = bp
		gf = bq
		gg = br
		gh = bs
		gi = bt
		gj = bu
		gk = bv
		gl = bw
		gm = bx
		gn = by
		gp = bz
		gq = bB
		gr = bC
		goto l
	}
	bZ = bc
	b0 = bd
	b1 = be
	b2 = bf
	b3 = bg
	b4 = bh
	b5 = bi
	b6 = bj
	b7 = bk
	b8 = bl
	b9 = bm
	ca = bn
	cb = bo
	cc = bp
	cd = bq
	ce = br
	cf = bs
	cg = bt
	ch = bu
	ci = bv
	cj = bw
	ck = bx
	cl = by
	cm = bz
	cn = bA
	co = bB
	cp = bC
	goto f
Z:
	tX = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < tX {
		bc = dJ
		bd = dK
		be = dL
		bf = dN
		bg = dO
		bh = dP
		bi = dQ
		bj = dR
		bk = dS
		bl = dT
		bm = dU
		bn = dV
		bo = dW
		bp = dX
		bq = dY
		br = dZ
		bs = d0
		bt = d1
		bu = d2
		bv = d3
		bw = d4
		bx = d5
		by = d6
		bz = d7
		bA = d8
		bB = d9
		bC = ea
		goto c
	}
	tY = tX + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = tY
	if tY != 0 {
		bc = dJ
		bd = dK
		be = dL
		bf = dN
		bg = dO
		bh = dP
		bi = dQ
		bj = dR
		bk = dS
		bl = dT
		bm = dU
		bn = dV
		bo = dW
		bp = dX
		bq = dY
		br = dZ
		bs = d0
		bt = d1
		bu = d2
		bv = d3
		bw = d4
		bx = d5
		by = d6
		bz = d7
		bA = d8
		bB = d9
		bC = ea
		goto c
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
	bc = dJ
	bd = dK
	be = dL
	bf = dN
	bg = dO
	bh = dP
	bi = dQ
	bj = dR
	bk = dS
	bl = dT
	bm = dU
	bn = dV
	bo = dW
	bp = dX
	bq = dY
	br = dZ
	bs = d0
	bt = d1
	bu = d2
	bv = d3
	bw = d4
	bx = d5
	by = d6
	bz = d7
	bA = d8
	bB = d9
	bC = ea
	goto c
aO:
	cL = 0
	dJ = tT
	dK = b
	dL = tU
	dM = bL
	dN = h
	dO = tV
	dP = q
	dQ = n
	dR = cL
	dS = cL
	dT = cL
	dU = cL
	dV = d
	dW = e
	dX = r
	dY = f
	dZ = g
	d0 = j
	d1 = t
	d2 = o
	d3 = k
	d4 = c
	d5 = i
	d6 = p
	d7 = tW
	d8 = u
	d9 = cL
	ea = cL
	goto Z
aP:
	j4 = 0
	tT = j4
	tU = j4
	tV = 1020
	tW = j4
	goto aO
m:
	tS = 0
	bZ = fL
	b0 = b
	b1 = tS
	b2 = h
	b3 = fM
	b4 = fN
	b5 = n
	b6 = fO
	b7 = fP
	b8 = fQ
	b9 = fR
	ca = fS
	cb = fT
	cc = fU
	cd = fV
	ce = fW
	cf = fX
	cg = t
	ch = o
	ci = k
	cj = c
	ck = i
	cl = fY
	cm = tS
	cn = fZ
	co = f0
	cp = f1
	goto f
aQ:
	tR = 0
	fL = tR
	fM = tC
	fN = tD
	fO = tE
	fP = tF
	fQ = tG
	fR = tH
	fS = tI
	fT = tJ
	fU = tK
	fV = tL
	fW = tM
	fX = tN
	fY = tO
	fZ = tP
	f0 = tQ
	f1 = tR
	goto m
aa:
	tB = 0
	tC = jR
	tD = jS
	tE = tB
	tF = jT
	tG = jU
	tH = jV
	tI = jW
	tJ = jX
	tK = jY
	tL = jZ
	tM = j0
	tN = j1
	tO = j2
	tP = j3
	tQ = tB
	goto aQ
aR:
	jR = tp
	jS = tq
	jT = 0
	jU = tr
	jV = ts
	jW = tt
	jX = tu
	jY = tv
	jZ = tw
	j0 = tx
	j1 = ty
	j2 = tz
	j3 = tA
	goto aa
b:
	tp = a1
	tq = a2
	tr = 0
	ts = a3
	tt = a4
	tu = a5
	tv = a6
	tw = a7
	tx = a8
	ty = a9
	tz = ba
	tA = bb
	goto aR
aS:
	dI = 0
	fL = tk
	fM = tl
	fN = q
	fO = dI
	fP = dI
	fQ = dI
	fR = tm
	fS = d
	fT = e
	fU = r
	fV = f
	fW = g
	fX = tn
	fY = to
	fZ = u
	f0 = dI
	f1 = dI
	goto m
aT:
	a1 = 1023
	a2 = q
	a3 = 0
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = j
	ba = w
	bb = u
	goto b
aU:
	if ju == 0 {
		bc = js
		bd = b
		be = jt
		bf = h
		bg = jv
		bh = jw
		bi = n
		bj = jx
		bk = jy
		bl = jz
		bm = jA
		bn = jB
		bo = jC
		bp = jD
		bq = jE
		br = jF
		bs = jG
		bt = jH
		bu = jI
		bv = jJ
		bw = jK
		bx = jL
		by = jM
		bz = jN
		bA = jO
		bB = jP
		bC = jQ
		goto c
	}
	dJ = js
	dK = b
	dL = jt
	dM = ju
	dN = h
	dO = jv
	dP = jw
	dQ = n
	dR = jx
	dS = jy
	dT = jz
	dU = jA
	dV = jB
	dW = jC
	dX = jD
	dY = jE
	dZ = jF
	d0 = jG
	d1 = jH
	d2 = jI
	d3 = jJ
	d4 = jK
	d5 = jL
	d6 = jM
	d7 = jN
	d8 = jO
	d9 = jP
	ea = jQ
	goto Z
n:
	ti = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ti {
		goto aV
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = tj
	if tj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aV:
	js = fm
	jt = fn
	ju = fo
	jv = fp
	jw = fr
	jx = fq
	jy = fI
	jz = fs
	jA = ft
	jB = fu
	jC = fv
	jD = fw
	jE = fx
	jF = fy
	jG = fz
	jH = fC
	jI = fD
	jJ = fE
	jK = fF
	jL = fG
	jM = fH
	jN = fB
	jO = fK
	jP = fJ
	jQ = fA
	goto aU
ab:
	th = 0
	fm = i4
	fn = th
	cK = i5
	fo = i6
	fp = i7
	fq = i8
	fr = i9
	fs = ja
	ft = jb
	fu = jc
	fv = jd
	fw = je
	fx = jf
	fy = jg
	fz = jh
	fA = ji
	fB = th
	fC = jj
	fD = jk
	fE = jl
	fF = jm
	fG = jn
	fH = jo
	fI = jp
	fJ = jq
	fK = jr
	goto n
ac:
	i4 = 0
	i5 = iH
	i6 = iI
	i7 = iJ
	i8 = iK
	i9 = iL
	ja = iM
	jb = iN
	jc = iO
	jd = iP
	je = iQ
	jf = iR
	jg = iS
	jh = iT
	ji = iU
	jj = iV
	jk = iW
	jl = iX
	jm = iY
	jn = iZ
	jo = i0
	jp = i1
	jq = i2
	jr = i3
	goto ab
cT:
	kW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if kW != 0 {
		i = kW
		goto cV
	}
	C = 0
	iH = bD
	iI = C
	iJ = 1010
	iK = C
	iL = C
	iM = C
	iN = C
	iO = C
	iP = C
	iQ = C
	iR = C
	iS = C
	iT = C
	iU = C
	iV = C
	iW = C
	iX = C
	iY = C
	iZ = C
	i0 = C
	i1 = C
	i2 = C
	i3 = C
	goto ac
cW:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		R = 0
		V = b
		W = R
		X = ew
		Y = h
		Z = 1014
		aa = n
		ab = R
		ac = R
		ad = R
		ae = R
		af = R
		ag = R
		ah = R
		ai = R
		aj = R
		ak = R
		al = R
		am = R
		an = R
		ao = R
		ap = R
		aq = c
		ar = i
		goto a
	}
	kZ = 0
	o = m.Env.PySet_New(m, kZ)
	a = m.M
	if o == 0 {
		U = 0
		V = b
		W = U
		X = kZ
		Y = h
		Z = 1016
		aa = n
		ab = U
		ac = U
		ad = U
		ae = U
		af = U
		ag = U
		ah = U
		ai = U
		aj = U
		ak = U
		al = U
		am = U
		an = U
		ao = U
		ap = k
		aq = c
		ar = i
		goto a
	}
	ho = 0
	t = m.Env.PySet_New(m, ho)
	a = m.M
	if t == 0 {
		as = 0
		V = b
		W = as
		X = ho
		Y = h
		Z = 1017
		aa = n
		ab = as
		ac = as
		ad = as
		ae = as
		af = as
		ag = as
		ah = as
		ai = as
		aj = as
		ak = as
		al = as
		am = as
		an = as
		ao = o
		ap = k
		aq = c
		ar = i
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	vb = m.G11
	if k0 == vb {
		goto cX
	}
	vc = m.G13
	if k0 != vc {
		goto cY
	}
cX:
	k1 = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < k2 {
		u = n
		ey = k1
		hp = k1
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = k2 + 1
	k3 = 0
	u = n
	ey = k3
	hp = k3
aW:
	k5 = b + 196
	k6 = b + 192 | 4
	aR = 0
	d = aR
	e = aR
	r = aR
	f = aR
	g = aR
	j = aR
	p = aR
	s = aR
	aA = hp
g:
	if ey != 0 {
		goto cZ
	}
	ve = *(*int32)(unsafe.Add(a, uint32(u)+4))
	vf = m.G11
	k7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ve != vf {
		goto c0
	}
	if k7 <= aA {
		goto o
	}
	vg = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hq = *(*int32)(unsafe.Add(a, uint32(vg+aA<<2)))
	k8 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if k8 < 1073741824 {
		la = k8
		hs = hq
		goto aX
	}
	ht = hq
aY:
	q = ht
	cC = aA + 1
c1:
	if s == 0 {
		goto ad
	}
	oG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < oG {
		goto ad
	}
	oH = oG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = oH
	if oH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	bL = *(*int32)(unsafe.Add(a, uint32(h)+8))
	oI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oI {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = oI + 1
c2:
	oJ = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[169])))
	h7 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[173])))
	xn = *(*int32)(unsafe.Add(a, uint32(h7)+12))
	de = m.Env.X_PyDict_GetItem_KnownHash(m, xm, h7, xn)
	a = m.M
	if de == 0 {
		goto c3
	}
	oK = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < oK {
		bM = de
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = oK + 1
	bM = de
aZ:
	oN = m.Env.PyObject_IsInstance(m, bL, bM)
	a = m.M
	if oN != -1 {
		goto c4
	}
	oO = 0
	tT = bM
	tU = oO
	tV = 1020
	tW = oO
	goto aO
cY:
	ex = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if ex == 0 {
		at = 0
		V = b
		W = at
		X = ho
		Y = h
		Z = 1019
		aa = n
		ab = at
		ac = at
		ad = at
		ae = at
		af = at
		ag = at
		ah = at
		ai = at
		aj = at
		ak = at
		al = at
		am = at
		an = t
		ao = o
		ap = k
		aq = c
		ar = i
		goto a
	}
	vd = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(vd)+112))
	if k4 != 0 {
		u = ex
		ey = k4
		hp = -1
		goto aW
	}
	aK = 0
	a1 = 1019
	a2 = aK
	a3 = aK
	a4 = aK
	a5 = aK
	a6 = aK
	a7 = aK
	a8 = aK
	a9 = aK
	ba = aK
	bb = ex
	goto b
a0:
	dH = 0
	iH = s8
	iI = dH
	iJ = s9
	iK = dH
	iL = q
	iM = ta
	iN = tb
	iO = tc
	iP = td
	iQ = te
	iR = tf
	iS = tg
	iT = l
	iU = dH
	iV = t
	iW = o
	iX = k
	iY = c
	iZ = i
	i0 = w
	i1 = dH
	i2 = dH
	i3 = u
	goto ac
a1:
	s8 = s0
	s9 = s1
	ta = 0
	tb = s2
	tc = s3
	td = s4
	te = s5
	tf = s6
	tg = s7
	goto a0
p:
	a1 = fk
	a2 = q
	a3 = fl
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = l
	ba = w
	bb = u
	goto b
a2:
	bY = 0
	i4 = aY
	i5 = cF
	i6 = bY
	i7 = 1028
	i8 = bY
	i9 = q
	ja = bY
	jb = bY
	jc = d
	jd = e
	je = r
	jf = f
	jg = g
	jh = l
	ji = bY
	jj = t
	jk = o
	jl = k
	jm = c
	jn = i
	jo = w
	jp = bY
	jq = bY
	jr = u
	goto ab
a3:
	bX = 0
	bZ = bX
	b0 = b
	b1 = sU
	b2 = h
	b3 = sV
	b4 = q
	b5 = n
	b6 = bX
	b7 = bX
	b8 = bX
	b9 = sW
	ca = d
	cb = e
	cc = sX
	cd = sY
	ce = sZ
	cf = l
	cg = t
	ch = o
	ci = k
	cj = c
	ck = i
	cl = w
	cm = bX
	cn = u
	co = bX
	cp = bX
	goto f
ae:
	sU = T
	sV = iF
	sW = iG
	sX = r
	sY = f
	sZ = g
	goto a3
af:
	az = 0
	if e9 == az {
		bc = e7
		bd = b
		be = e8
		bf = h
		bg = fa
		bh = fb
		bi = n
		bj = az
		bk = az
		bl = fc
		bm = fd
		bn = d
		bo = e
		bp = fe
		bq = ff
		br = fg
		bs = fh
		bt = t
		bu = o
		bv = k
		bw = c
		bx = i
		by = fi
		bz = az
		bA = fj
		bB = az
		bC = az
		goto c
	}
	fm = e7
	fn = e8
	cK = e9
	fo = az
	fp = fa
	fq = az
	fr = fb
	fs = fc
	ft = fd
	fu = d
	fv = e
	fw = fe
	fx = ff
	fy = fg
	fz = fh
	fA = az
	fB = az
	fC = t
	fD = o
	fE = k
	fF = c
	fG = i
	fH = fi
	fI = az
	fJ = az
	fK = fj
	goto n
a4:
	sQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < sQ {
		goto a5
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = sR
	if sR != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a5:
	ze = Fn4931(m)
	a = m.M
	if ze != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = sP
	sS = m.G1
	if bR != 0 {
		goto c6
	}
	sT = 29282
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = sS + sT
	zf = m.G34
	zg = *(*int32)(unsafe.Add(a, uint32(zf)))
	zh = m.Env.PyErr_Format(m, zg, sS+55781, b+96)
	a = m.M
c5:
	iE = 0
	e7 = iE
	e8 = 0
	e9 = bR
	fa = 1028
	fb = q
	fc = iE
	fd = iE
	fe = r
	ff = f
	fg = g
	fh = l
	fi = w
	fj = u
	goto af
a6:
	a1 = 1033
	a2 = q
	a3 = 0
	a4 = d
	a5 = e
	a6 = r
	a7 = x
	a8 = E
	a9 = l
	ba = w
	bb = u
	goto b
a7:
	a1 = sN
	a2 = q
	a3 = sO
	a4 = d
	a5 = e
	a6 = O
	a7 = x
	a8 = E
	a9 = l
	ba = w
	bb = u
	goto b
q:
	sN = e6
	sO = 0
	goto a7
a8:
	sU = aZ
	sV = 1036
	sW = 0
	sX = O
	sY = x
	sZ = E
	goto a3
r:
	s0 = e1
	s1 = e2
	s2 = e3
	s3 = e4
	s4 = e5
	s5 = O
	s6 = x
	s7 = E
	goto a1
a9:
	sM = 0
	fm = sM
	fn = st
	cK = su
	fo = sv
	fp = sw
	fq = sx
	fr = sy
	fs = sz
	ft = sA
	fu = sB
	fv = sC
	fw = sD
	fx = sE
	fy = sF
	fz = sG
	fA = sH
	fB = sM
	fC = t
	fD = o
	fE = k
	fF = c
	fG = i
	fH = sI
	fI = sJ
	fJ = sK
	fK = sL
	goto n
ba:
	dG = 0
	st = sm
	su = sn
	sv = dG
	sw = so
	sx = dG
	sy = q
	sz = sp
	sA = sq
	sB = sr
	sC = ss
	sD = O
	sE = x
	sF = E
	sG = l
	sH = dG
	sI = w
	sJ = dG
	sK = dG
	sL = u
	goto a9
h:
	sm = dA
	sn = dB
	so = dC
	sp = 0
	sq = dD
	sr = dE
	ss = dF
	goto ba
c8:
	si = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < si {
		goto bb
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = sj
	if sj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bb:
	za = Fn4931(m)
	a = m.M
	if za != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sh
	sk = m.G1
	if bW != 0 {
		goto da
	}
	sl = 29282
db:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sk + sl
	zb = m.G34
	zc = *(*int32)(unsafe.Add(a, uint32(zb)))
	zd = m.Env.PyErr_Format(m, zc, sk+55781, b+48)
	a = m.M
c9:
	dz = 0
	iH = J
	iI = bW
	iJ = iB
	iK = dz
	iL = q
	iM = dz
	iN = 0
	iO = F
	iP = G
	iQ = O
	iR = x
	iS = E
	iT = l
	iU = dz
	iV = t
	iW = o
	iX = k
	iY = c
	iZ = i
	i0 = w
	i1 = dz
	i2 = dz
	i3 = u
	goto ac
d:
	if p == 0 {
		goto ag
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < o7 {
		goto ag
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = o8
	if o8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ag:
	o9 = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[169])))
	h8 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[174])))
	xz = *(*int32)(unsafe.Add(a, uint32(h8)+12))
	dg = m.Env.X_PyDict_GetItem_KnownHash(m, xy, h8, xz)
	a = m.M
	if dg == 0 {
		goto dc
	}
	pa = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < pa {
		aP = dg
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = pa + 1
	aP = dg
bc:
	xD = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	xE = m.G32
	if xD == xE {
		goto dd
	}
	cD = aP
	ph = -2147483647
	bO = 0
	pi = k5
de:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bO
	xF = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[175])))
	if bP == 0 {
		pr = cD
		ps = bO
		goto df
	}
	pj = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pj {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = pj + 1
dg:
	l = m.Env.PyObject_Vectorcall(m, cD, pi, ph, bP)
	a = m.M
	if bO == 0 {
		goto ah
	}
	pk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < pk {
		goto ah
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = pl
	if pl != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ah:
	pm = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pm {
		goto bd
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = pn
	if pn != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bd:
	po = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < po {
		goto be
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = pp
	if pp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
be:
	if l != 0 {
		goto dh
	}
	pq = 0
	pr = pq
	ps = pq
df:
	aU = 0
	js = pr
	jt = aU
	ju = ps
	jv = 1023
	jw = q
	jx = aU
	jy = aU
	jz = aU
	jA = aU
	jB = d
	jC = e
	jD = r
	jE = f
	jF = g
	jG = j
	jH = t
	jI = o
	jJ = k
	jK = c
	jL = i
	jM = w
	jN = aU
	jO = u
	jP = aU
	jQ = aU
	goto aU
di:
	xv = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[172])))
	xx = m.Env.PyObject_GetOptionalAttr(m, bN, xw, b+192)
	a = m.M
	if xx != 0 {
		goto dj
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o3 + 1
dk:
	aO = i
dl:
	o5 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < o5 {
		goto bf
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = o6
	if o6 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bf:
	df = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < df {
		w = aO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = df + 1
	if df == 1073741823 {
		w = aO
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = df
	if df != 0 {
		w = aO
		goto d
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	w = aO
	goto d
bg:
	a1 = oZ
	a2 = o0
	a3 = o1
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = j
	ba = p
	bb = o2
	goto b
bh:
	oZ = oE
	o0 = s
	o1 = 0
	o2 = oF
	goto bg
o:
	ld = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ld {
		goto bi
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = le
	if le != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bi:
	lf = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[169])))
	hu = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[176])))
	vl = *(*int32)(unsafe.Add(a, uint32(hu)+12))
	cP = m.Env.X_PyDict_GetItem_KnownHash(m, vk, hu, vl)
	a = m.M
	if cP == 0 {
		goto dm
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < lg {
		aL = cP
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = lg + 1
	aL = cP
bj:
	vp = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	vq = m.G32
	if vp == vq {
		goto dn
	}
	bE = aL
	aS = 0
	ez = -2147483646
	eA = k5
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aS
	vr = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = vr
	ln = 0
	ct = Fn4655(m, bE, eA, ez, ln)
	a = m.M
	if aS == ln {
		goto aj
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < lo {
		goto aj
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lp
	if lp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aj:
	lq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < lq {
		goto bk
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = lr
	if lr != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bk:
	if ct == 0 {
		goto ak
	}
	vs = m.G1
	eB = Fn5000(m, vs+946960, c, ct)
	a = m.M
	if eB != 0 {
		goto do
	}
	oE = 1048
	oF = ct
	goto bh
cZ:
	lb = m.T0[ey].(func(*base.Module, int32) int32)(m, u)
	a = m.M
	if lb != 0 {
		q = lb
		cC = aA
		goto c1
	}
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto o
	}
	vh = m.G15
	vi = *(*int32)(unsafe.Add(a, uint32(vh)))
	vj = Fn4694(m, lc, vi)
	a = m.M
	if vj != 0 {
		goto dp
	}
	oE = 1019
	oF = u
	goto bh
aX:
	*(*int32)(unsafe.Add(a, uint32(hs))) = la + 1
	ht = hs
	goto aY
c0:
	if k7 <= aA {
		goto o
	}
	hr = *(*int32)(unsafe.Add(a, uint32(u+16+aA<<2)))
	k9 = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < k9 {
		ht = hr
		goto aY
	}
	la = k9
	hs = hr
	goto aX
dp:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bl:
	dd = 0
	V = b
	W = dd
	X = oC
	Y = h
	Z = oD
	aa = n
	ab = dd
	ac = dd
	ad = dd
	ae = dd
	af = d
	ag = e
	ah = r
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
ak:
	oC = 0
	oD = 1048
	goto bl
dm:
	lh = m.Env.PyErr_Occurred(m)
	a = m.M
	if lh == 0 {
		goto dq
	}
	vm = m.G20
	vn = *(*int32)(unsafe.Add(a, uint32(vm)))
	vo = m.Env.PyErr_GivenExceptionMatches(m, lh, vn)
	a = m.M
	if vo == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	li = Fn4666(m, hu)
	a = m.M
	if li == 0 {
		goto ak
	}
	aL = li
	goto bj
dn:
	cQ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	lj = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < lj {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = lj + 1
dr:
	lk = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < lk {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = lk + 1
ds:
	hv = 3
	hw = b + 192
	ll = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ll {
		bE = cQ
		aS = cR
		ez = hv
		eA = hw
		goto ai
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = lm
	if lm != 0 {
		bE = cQ
		aS = cR
		ez = hv
		eA = hw
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	bE = cQ
	aS = cR
	ez = hv
	eA = hw
	goto ai
do:
	ls = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ls {
		goto bm
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lt
	if lt != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bm:
	lu = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < lu {
		goto bn
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = lv
	if lv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bn:
	vt = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[171])))
	vu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(vu)+72))
	if lx == 0 {
		goto dt
	}
	vv = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, l0, lw)
	a = m.M
	v = vv
du:
	hx = 0
	if v != 0 {
		goto dv
	}
	oC = hx
	oD = 1050
	goto bl
dt:
	vw = m.Env.PyObject_GetAttr(m, l0, lw)
	a = m.M
	v = vw
	goto du
dv:
	vx = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[177])))
	if vy == 0 {
		goto bo
	}
	vz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[178])))
	aT = Fn4654(m, vA)
	a = m.M
	if aT == 0 {
		oz = hx
		goto bp
	}
	vB = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(vB)+uint32(_consts[179])))
	vC = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(vC)+72))
	if lz == 0 {
		goto dw
	}
	vD = m.T0[lz].(func(*base.Module, int32, int32) int32)(m, aT, ly)
	a = m.M
	bF = vD
dx:
	if bF != 0 {
		goto dy
	}
	ot = aT
	ou = 1051
dz:
	ov = ot
	ow = ou
	ox = 0
	oy = r
dA:
	dc = 0
	gs = b
	gt = ov
	gu = h
	gv = ow
	gw = n
	gx = dc
	gy = dc
	gz = ox
	gA = v
	gB = d
	gC = e
	gD = oy
	gE = f
	gF = g
	gG = j
	gH = p
	gI = s
	gJ = t
	gK = o
	gL = k
	gM = c
	gN = i
	gO = dc
	gP = dc
	gQ = dc
	goto aM
bq:
	eO = 0
	V = b
	W = eO
	X = oA
	Y = h
	Z = oB
	aa = n
	ab = eO
	ac = eO
	ad = eO
	ae = v
	af = d
	ag = e
	ah = r
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
bp:
	oA = oz
	oB = 1051
	goto bq
br:
	tp = or
	tq = s
	tr = 0
	ts = v
	tt = d
	tu = e
	tv = r
	tw = f
	tx = g
	ty = j
	tz = p
	tA = os
	goto aR
bo:
	vJ = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[180])))
	vK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(vK)+72))
	if lG == 0 {
		goto dB
	}
	vL = m.T0[lG].(func(*base.Module, int32, int32) int32)(m, v, lF)
	a = m.M
	aM = vL
dC:
	if aM != 0 {
		goto dD
	}
	oA = hx
	oB = 1052
	goto bq
dw:
	vE = m.Env.PyObject_GetAttr(m, aT, ly)
	a = m.M
	bF = vE
	goto dx
dy:
	lA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lA {
		goto bs
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lB
	if lB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bs:
	lC = m.Env.PyObject_IsInstance(m, v, bF)
	a = m.M
	if lC == -1 {
		or = 1051
		os = bF
		goto br
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < lD {
		goto bt
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = lE
	if lE != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bt:
	if lC != 0 {
		goto bo
	}
	vF = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[181])))
	hy = 0
	vH = m.G12
	vI = *(*int32)(unsafe.Add(a, uint32(vH)))
	Fn4693(m, vI, vG, hy, hy)
	a = m.M
	oz = hy
	goto bp
dB:
	vM = m.Env.PyObject_GetAttr(m, v, lF)
	a = m.M
	aM = vM
	goto dC
dD:
	vN = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[182])))
	vO = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	lI = *(*int32)(unsafe.Add(a, uint32(vO)+72))
	if lI == 0 {
		goto dE
	}
	vP = m.T0[lI].(func(*base.Module, int32, int32) int32)(m, aM, lH)
	a = m.M
	eC = vP
dF:
	if eC != 0 {
		goto dG
	}
	or = 1052
	os = aM
	goto br
dE:
	vQ = m.Env.PyObject_GetAttr(m, aM, lH)
	a = m.M
	eC = vQ
	goto dF
dG:
	lJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < lJ {
		goto bu
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lK
	if lK != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bu:
	A = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if A == 0 {
		ot = eC
		ou = 1052
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = eC
	lL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lL {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lL + 1
dH:
	if r == 0 {
		goto al
	}
	lM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < lM {
		goto al
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = lN
	if lN != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
al:
	vR = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[183])))
	vS = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(vS)+72))
	if lP == 0 {
		goto dI
	}
	vT = m.T0[lP].(func(*base.Module, int32, int32) int32)(m, v, lO)
	a = m.M
	cu = vT
dJ:
	eD = 0
	if cu != 0 {
		goto dK
	}
	eM = eD
	eN = 1054
am:
	h4 = 0
	h5 = eM
	h6 = eN
bv:
	oq = 0
	V = b
	W = h4
	X = h5
	Y = h
	Z = h6
	aa = n
	ab = oq
	ac = oq
	ad = A
	ae = v
	af = d
	ag = e
	ah = c
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
dI:
	vU = m.Env.PyObject_GetAttr(m, v, lO)
	a = m.M
	cu = vU
	goto dJ
dK:
	lQ = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < lQ {
		goto bw
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lR
	if lR != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bw:
	if cu == l1 {
		z = c
		goto e
	}
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bG = Fn5000(m, vV+946980, t, vW)
	a = m.M
	if bG != 0 {
		goto dL
	}
	eM = eD
	eN = 1055
	goto am
an:
	jR = h1
	jS = s
	jT = h2
	jU = A
	jV = v
	jW = d
	jX = e
	jY = c
	jZ = f
	j0 = g
	j1 = j
	j2 = p
	j3 = h3
	goto aa
e:
	mn = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[169])))
	hA = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[184])))
	wk = *(*int32)(unsafe.Add(a, uint32(hA)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, wj, hA, wk)
	a = m.M
	if cS == 0 {
		goto dM
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < mo {
		aF = cS
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = mo + 1
	aF = cS
bx:
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv != 0 {
		goto dN
	}
	ov = aF
	ow = 1060
	ox = A
	oy = z
	goto dA
dL:
	lS = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	vX = m.G44
	if lS != vX {
		lT = m.G1
		vY = *(*int32)(unsafe.Add(a, uint32(lS)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = lT + 13096
		*(*int32)(unsafe.Add(a, uint32(b)+180)) = vY
		vZ = m.G16
		v0 = *(*int32)(unsafe.Add(a, uint32(vZ)))
		v1 = m.Env.PyErr_Format(m, v0, lT+29047, b+176)
		a = m.M
		h1 = 1055
		h2 = 0
		h3 = bG
		goto an
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	lU = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < lU {
		goto by
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = lV
	if lV != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
by:
	if v2 != 0 {
		z = c
		goto e
	}
	v3 = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[185])))
	v4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(v4)+72))
	if lX == 0 {
		goto dO
	}
	v5 = m.T0[lX].(func(*base.Module, int32, int32) int32)(m, l1, lW)
	a = m.M
	aB = v5
dP:
	lY = 1056
	if aB == 0 {
		eM = eD
		eN = lY
		goto am
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lZ {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = lZ + 1
dQ:
	l3 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v7
	v8 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aB
	l4 = 0
	aC = m.Env.PyObject_VectorcallMethod(m, v8, b+192, int32(-2147483646), l4)
	a = m.M
	l5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < l5 {
		goto ao
	}
	hz = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hz
	if hz != 0 {
		l7 = hz
		goto dR
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < l6 {
		goto ao
	}
	l7 = l6
dR:
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = l8
	if l8 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ao:
	if aC != 0 {
		goto dS
	}
	h4 = l4
	h5 = 0
	h6 = lY
	goto bv
dO:
	v6 = m.Env.PyObject_GetAttr(m, l1, lW)
	a = m.M
	aB = v6
	goto dP
dS:
	l9 = 0
	ma = 1056
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[188])))
	mb = Fn4981(m, aC, wa)
	a = m.M
	if mb < l9 {
		h1 = ma
		h2 = l9
		h3 = aC
		goto an
	}
	if mb != 0 {
		goto dT
	}
	mc = 0
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[189])))
	md = Fn4981(m, aC, wc)
	a = m.M
	if md < mc {
		h1 = ma
		h2 = mc
		h3 = aC
		goto an
	}
	me = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < me {
		goto bz
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mf
	if mf != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bz:
	if md != 0 {
		goto s
	}
dU:
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[190])))
	eE = Fn4654(m, wi)
	a = m.M
	if eE != 0 {
		goto dV
	}
	eM = 0
	eN = 1058
	goto am
s:
	wd = m.G26
	if c == wd {
		goto bA
	}
	we = m.G14
	if c == we {
		goto bA
	}
	wf = m.G5
	if c != wf {
		goto dW
	}
bA:
	wg = m.G26
	mk = base.B2i32(c == wg)
dX:
	if mk != 0 {
		z = c
		goto e
	}
	goto dU
dT:
	mg = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < mg {
		goto s
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = mh
	if mh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto s
dW:
	mi = 0
	mj = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if mi <= mj {
		mk = mj
		goto dX
	}
	h4 = mi
	h5 = 0
	h6 = 1056
	goto bv
dV:
	ml = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ml {
		z = eE
		goto e
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mm
	if mm != 0 {
		z = eE
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = eE
	goto e
bB:
	h0 = 0
	V = b
	W = h0
	X = eD
	Y = h
	Z = 1059
	aa = n
	ab = h0
	ac = h0
	ad = A
	ae = v
	af = d
	ag = e
	ah = z
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
dM:
	mp = m.Env.PyErr_Occurred(m)
	a = m.M
	if mp == 0 {
		goto dY
	}
	wl = m.G20
	wm = *(*int32)(unsafe.Add(a, uint32(wl)))
	wn = m.Env.PyErr_GivenExceptionMatches(m, mp, wm)
	a = m.M
	if wn == 0 {
		goto bB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dY:
	mq = Fn4666(m, hA)
	a = m.M
	if mq == 0 {
		goto bB
	}
	aF = mq
	goto bx
dN:
	wo = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	wp = m.G32
	if wo == wp {
		goto dZ
	}
	cw = aF
	bH = 0
	mv = -2147483648
	mw = k6
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bH
	wq = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[191])))
	if bI == 0 {
		mG = cv
		mH = cw
		mI = bH
		goto d1
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mx {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = mx + 1
d2:
	S = m.Env.PyObject_Vectorcall(m, cw, mw, mv, bI)
	a = m.M
	if bH == 0 {
		goto ap
	}
	my = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < my {
		goto ap
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = mz
	if mz != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ap:
	mA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mA {
		goto bC
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = mB
	if mB != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bC:
	mC = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mC {
		goto bD
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = mD
	if mD != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bD:
	mE = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < mE {
		goto bE
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = mF
	if mF != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bE:
	if S != 0 {
		goto d3
	}
	hD = 0
	mG = hD
	mH = hD
	mI = hD
d1:
	e7 = mG
	e8 = mH
	e9 = mI
	fa = 1059
	fb = s
	fc = A
	fd = v
	fe = z
	ff = f
	fg = g
	fh = j
	fi = p
	fj = 0
	goto af
dZ:
	hB = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	mr = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < mr {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = mr + 1
d4:
	ms = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < ms {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = ms + 1
d5:
	mt = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < mt {
		goto bF
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = mu
	if mu != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bF:
	cw = hB
	bH = hC
	mv = 1
	mw = b + 192
	goto d0
d3:
	mJ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	wr = m.G13
	if mJ == wr {
		goto d6
	}
	ws = m.G11
	if mJ != ws {
		goto d7
	}
	mK = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if mK != 2 {
		cT = mK
		goto bG
	}
	mL = *(*int32)(unsafe.Add(a, uint32(S)+12))
	eF = *(*int32)(unsafe.Add(a, uint32(mL)))
	mM = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < mM {
		mN = mL
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = mM + 1
	wt = *(*int32)(unsafe.Add(a, uint32(S)+12))
	mN = wt
d8:
	hE = *(*int32)(unsafe.Add(a, uint32(mN)+4))
	mO = *(*int32)(unsafe.Add(a, uint32(hE)))
	if mO <= 1073741823 {
		mV = mO
		hH = hE
		mW = eF
		goto bH
	}
	cU = hE
	cV = eF
bI:
	mX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mX {
		y = cU
		B = cV
		goto t
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mY
	if mY == 0 {
		m4 = cU
		m5 = cV
		m6 = S
		goto bJ
	}
	y = cU
	B = cV
t:
	wE = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if wE == 0 {
		goto bK
	}
	wF = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[185])))
	wG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m8 = *(*int32)(unsafe.Add(a, uint32(wG)+72))
	if m8 == 0 {
		goto d9
	}
	wH = m.T0[m8].(func(*base.Module, int32, int32) int32)(m, l1, m7)
	a = m.M
	aN = wH
ea:
	if aN != 0 {
		goto eb
	}
	m9 = 0
	V = b
	W = m9
	X = m9
	Y = h
	Z = 1062
	aa = n
	ab = y
	ac = B
	ad = A
	ae = v
	af = d
	ag = e
	ah = z
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
aq:
	jR = hY
	jS = s
	jT = hZ
	jU = A
	jV = v
	jW = d
	jX = e
	jY = z
	jZ = f
	j0 = g
	j1 = j
	j2 = p
	j3 = S
	goto aa
bL:
	om = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < om {
		goto bM
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = on
	if on != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bM:
	xi = Fn4931(m)
	a = m.M
	if xi != 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ol
	oo = m.G1
	if bJ != 0 {
		goto ed
	}
	op = 29282
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = oo + op
	xj = m.G34
	xk = *(*int32)(unsafe.Add(a, uint32(xj)))
	xl = m.Env.PyErr_Format(m, xk, oo+55781, b+160)
	a = m.M
ec:
	eL = 0
	j5 = b
	j6 = bJ
	j7 = h
	j8 = 1059
	j9 = n
	ka = eL
	kb = eL
	kc = A
	kd = v
	ke = d
	kf = e
	kg = z
	kh = f
	ki = g
	kj = j
	kk = p
	kl = s
	km = t
	kn = o
	ko = k
	kp = c
	kq = i
	kr = 0
	ks = eL
	kt = eL
	goto aN
u:
	eK = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if eK != 0 {
		goto ef
	}
	V = b
	W = da
	X = db
	Y = h
	Z = 1072
	aa = n
	ab = y
	ac = B
	ad = A
	ae = v
	af = d
	ag = e
	ah = z
	ai = f
	aj = g
	ak = j
	al = p
	am = s
	an = t
	ao = o
	ap = k
	aq = c
	ar = i
	goto a
bK:
	oi = 0
	da = oi
	db = oi
	goto u
bN:
	tC = og
	tD = s
	tE = y
	tF = B
	tG = A
	tH = v
	tI = d
	tJ = e
	tK = z
	tL = f
	tM = g
	tN = j
	tO = p
	tP = oh
	tQ = 0
	goto aQ
ar:
	fL = hW
	fM = hX
	fN = s
	fO = y
	fP = B
	fQ = A
	fR = v
	fS = d
	fT = e
	fU = z
	fV = f
	fW = g
	fX = j
	fY = p
	fZ = H
	f0 = I
	f1 = D
	goto m
i:
	dJ = c0
	dK = b
	dL = c1
	dM = c2
	dN = h
	dO = c3
	dP = s
	dQ = n
	dR = c4
	dS = c5
	dT = A
	dU = v
	dV = d
	dW = e
	dX = z
	dY = f
	dZ = g
	d0 = j
	d1 = t
	d2 = o
	d3 = k
	d4 = c
	d5 = i
	d6 = p
	d7 = c6
	d8 = c7
	d9 = c8
	ea = c9
	goto Z
bJ:
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
	y = m4
	B = m5
	goto t
eg:
	mZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mZ {
		goto bO
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = m0
	if m0 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bO:
	wB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(wB)+112))
	bJ = m.T0[hI].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	if bJ != 0 {
		goto eh
	}
	ol = 0
	goto bL
bP:
	hY = 1059
	hZ = 0
	goto aq
d7:
	aw = m.Env.PyObject_GetIter(m, S)
	a = m.M
	if aw != 0 {
		goto eg
	}
	goto bP
bH:
	*(*int32)(unsafe.Add(a, uint32(hH))) = mV + 1
	cU = hH
	cV = mW
	goto bI
ei:
	eG = *(*int32)(unsafe.Add(a, uint32(S)+16))
	mT = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < mT {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = mT + 1
ej:
	hG = *(*int32)(unsafe.Add(a, uint32(S)+20))
	mU = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741824 <= mU {
		cU = hG
		cV = eG
		goto bI
	}
	mV = mU
	hH = hG
	mW = eG
	goto bH
bG:
	if cT < 3 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	wu = m.G1
	wv = m.G34
	ww = *(*int32)(unsafe.Add(a, uint32(wv)))
	wx = m.Env.PyErr_Format(m, ww, wu+107006, b+128)
	a = m.M
	goto bP
d6:
	mP = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if mP == 2 {
		goto ei
	}
	cT = mP
	goto bG
ek:
	hF = 0
	mQ = 1059
	if cT < hF {
		hY = mQ
		hZ = hF
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cT
	mR = m.G1
	if cT == 1 {
		goto el
	}
	mS = 29282
em:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mR + mS
	wy = m.G34
	wz = *(*int32)(unsafe.Add(a, uint32(wy)))
	wA = m.Env.PyErr_Format(m, wz, mR+55781, b+144)
	a = m.M
	hY = mQ
	hZ = hF
	goto aq
el:
	mS = 107542
	goto em
eh:
	cW = m.T0[hI].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	if cW == 0 {
		ol = 1
		goto bL
	}
	m1 = 0
	wC = m.T0[hI].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	wD = Fn4934(m, wC, 2)
	a = m.M
	if !(m1 <= wD) {
		cX = 0
		c0 = aw
		c1 = bJ
		c2 = cW
		c3 = 1059
		c4 = cX
		c5 = cX
		c6 = m1
		c7 = cX
		c8 = cX
		c9 = cX
		goto i
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < m2 {
		y = cW
		B = bJ
		goto t
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = m3
	if m3 != 0 {
		y = cW
		B = bJ
		goto t
	}
	m4 = cW
	m5 = bJ
	m6 = aw
	goto bJ
d9:
	wI = m.Env.PyObject_GetAttr(m, l1, m7)
	a = m.M
	aN = wI
	goto ea
eb:
	wJ = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[187])))
	wK = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(wK)+72))
	if nb == 0 {
		goto en
	}
	wL = m.T0[nb].(func(*base.Module, int32, int32) int32)(m, aN, na)
	a = m.M
	bK = wL
eo:
	if bK != 0 {
		goto ep
	}
	og = 1062
	oh = aN
	goto bN
en:
	wM = m.Env.PyObject_GetAttr(m, aN, na)
	a = m.M
	bK = wM
	goto eo
ep:
	nc = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nc {
		goto bQ
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nd
	if nd != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bQ:
	ne = 0
	wN = m.G1
	wO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[192])))
	aG = Fn4697(m, bK, wO, ne)
	a = m.M
	if aG == 0 {
		cY = 0
		c0 = cY
		c1 = cY
		c2 = bK
		c3 = 1062
		c4 = y
		c5 = B
		c6 = ne
		c7 = cY
		c8 = cY
		c9 = cY
		goto i
	}
	nf = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < nf {
		goto bR
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ng
	if ng != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bR:
	wP = m.G26
	if aG == wP {
		goto bS
	}
	wQ = m.G14
	if aG == wQ {
		goto bS
	}
	wR = m.G5
	if aG != wR {
		goto eq
	}
bS:
	wS = m.G26
	nj = base.B2i32(aG == wS)
er:
	nk = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nk {
		goto bT
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = nl
	if nl != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bT:
	if nj == 0 {
		goto bK
	}
	nm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	wT = m.G11
	if nm == wT {
		goto es
	}
	wU = m.G13
	if nm != wU {
		goto et
	}
es:
	nn = 0
	no = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < no {
		hJ = nn
		H = y
		eJ = nn
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = no + 1
	np = 0
	hJ = np
	H = y
	eJ = np
bU:
	ns = 0
	au = ns
	av = ns
	aD = hJ
j:
	if eJ != 0 {
		goto eu
	}
	wW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	wX = m.G11
	nt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if wW != wX {
		goto ev
	}
	if nt <= aD {
		goto v
	}
	wY = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(wY+aD<<2)))
	nu = *(*int32)(unsafe.Add(a, uint32(hK)))
	if nu < 1073741824 {
		nw = nu
		hM = hK
		goto bV
	}
	hN = hK
bW:
	cx = aD + 1
	I = hN
ew:
	if au == 0 {
		goto as
	}
	nB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < nB {
		goto as
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = nC
	if nC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
as:
	nD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	w2 = m.G9
	w3 = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[193])))
	if nD == w2 {
		goto ex
	}
	w4 = m.G10
	if nD != w4 {
		goto ey
	}
ex:
	w5 = Fn4993(m, I, nE)
	a = m.M
	D = w5
ez:
	nF = 0
	if D != 0 {
		goto eA
	}
	nG = nF
	nH = 1065
	nI = I
eB:
	fL = nG
	fM = nH
	fN = s
	fO = y
	fP = B
	fQ = A
	fR = v
	fS = d
	fT = e
	fU = z
	fV = f
	fW = g
	fX = j
	fY = p
	fZ = H
	f0 = nI
	f1 = av
	goto m
at:
	of = 0
	c0 = of
	c1 = of
	c2 = hT
	c3 = hU
	c4 = y
	c5 = B
	c6 = hV
	c7 = H
	c8 = I
	c9 = D
	goto i
bX:
	bc = n8
	bd = b
	be = n9
	bf = h
	bg = oa
	bh = s
	bi = n
	bj = y
	bk = B
	bl = A
	bm = v
	bn = d
	bo = e
	bp = z
	bq = f
	br = g
	bs = j
	bt = t
	bu = o
	bv = k
	bw = c
	bx = i
	by = p
	bz = ob
	bA = oc
	bB = od
	bC = oe
	goto c
eq:
	nh = 0
	ni = m.Env.PyObject_IsTrue(m, aG)
	a = m.M
	if nh <= ni {
		nj = ni
		goto er
	}
	eH = 0
	n8 = eH
	n9 = eH
	oa = 1062
	ob = nh
	oc = aG
	od = eH
	oe = eH
	goto bX
et:
	eI = m.Env.PyObject_GetIter(m, y)
	a = m.M
	if eI == 0 {
		nq = 0
		V = b
		W = nq
		X = nq
		Y = h
		Z = 1064
		aa = n
		ab = y
		ac = B
		ad = A
		ae = v
		af = d
		ag = e
		ah = z
		ai = f
		aj = g
		ak = j
		al = p
		am = s
		an = t
		ao = o
		ap = k
		aq = c
		ar = i
		goto a
	}
	wV = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	nr = *(*int32)(unsafe.Add(a, uint32(wV)+112))
	if nr != 0 {
		hJ = -1
		H = eI
		eJ = nr
		goto bU
	}
	og = 1064
	oh = eI
	goto bN
eA:
	if av == 0 {
		goto au
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < nJ {
		goto au
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = nK
	if nK != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
au:
	nL = 1066
	nM = m.Env.PyObject_Size(m, D)
	a = m.M
	if nM == -1 {
		hW = nF
		hX = nL
		goto ar
	}
	if nM < 2 {
		au = I
		av = D
		aD = cx
		goto j
	}
	hO = 0
	cy = Fn4965(m, D, 1, hO)
	a = m.M
	if cy == hO {
		hW = hO
		hX = nL
		goto ar
	}
	nN = 0
	nO = m.Env.PyDict_Contains(m, k, cy)
	a = m.M
	if nN <= nO {
		goto eC
	}
	hT = cy
	hU = 1066
	hV = nN
	goto at
v:
	nz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nz {
		da = au
		db = av
		goto u
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nA
	if nA != 0 {
		da = au
		db = av
		goto u
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	da = au
	db = av
	goto u
eu:
	nx = m.T0[eJ].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	if nx != 0 {
		cx = aD
		I = nx
		goto ew
	}
	ny = m.Env.PyErr_Occurred(m)
	a = m.M
	if ny == 0 {
		goto v
	}
	wZ = m.G15
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = Fn4694(m, ny, w0)
	a = m.M
	if w1 != 0 {
		goto eD
	}
	nG = 0
	nH = 1064
	nI = au
	goto eB
bV:
	*(*int32)(unsafe.Add(a, uint32(hM))) = nw + 1
	hN = hM
	goto bW
ev:
	if nt <= aD {
		goto v
	}
	hL = *(*int32)(unsafe.Add(a, uint32(H+16+aD<<2)))
	nv = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < nv {
		hN = hL
		goto bW
	}
	nw = nv
	hM = hL
	goto bV
eD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
ey:
	w6 = m.Env.PyObject_GetItem(m, I, nE)
	a = m.M
	D = w6
	goto ez
eC:
	nP = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < nP {
		goto bY
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = nQ
	if nQ != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bY:
	if nO != 1 {
		au = I
		av = D
		aD = cx
		goto j
	}
	hP = 0
	cZ = Fn4965(m, D, hP, hP)
	a = m.M
	if cZ == 0 {
		hW = hP
		hX = 1068
		goto ar
	}
	nR = 1069
	hQ = 0
	cz = Fn4965(m, D, 1, hQ)
	a = m.M
	if cz == 0 {
		bZ = 0
		b0 = b
		b1 = cZ
		b2 = h
		b3 = nR
		b4 = s
		b5 = n
		b6 = y
		b7 = B
		b8 = A
		b9 = v
		ca = d
		cb = e
		cc = z
		cd = f
		ce = g
		cf = j
		cg = t
		ch = o
		ci = k
		cj = c
		ck = i
		cl = p
		cm = hQ
		cn = H
		co = I
		cp = D
		goto f
	}
	hR = Fn4993(m, k, cz)
	a = m.M
	if hR == 0 {
		bZ = cz
		b0 = b
		b1 = cZ
		b2 = h
		b3 = nR
		b4 = s
		b5 = n
		b6 = y
		b7 = B
		b8 = A
		b9 = v
		ca = d
		cb = e
		cc = z
		cd = f
		ce = g
		cf = j
		cg = t
		ch = o
		ci = k
		cj = c
		ck = i
		cl = p
		cm = hQ
		cn = H
		co = I
		cp = D
		goto f
	}
	nS = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < nS {
		goto bZ
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = nT
	if nT != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bZ:
	aH = m.Env.PyList_New(m, int32(2))
	a = m.M
	if aH == 0 {
		st = cZ
		su = hR
		sv = 0
		sw = 1068
		sx = y
		sy = s
		sz = A
		sA = v
		sB = d
		sC = e
		sD = z
		sE = f
		sF = g
		sG = j
		sH = D
		sI = p
		sJ = B
		sK = I
		sL = H
		goto a9
	}
	nU = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(nU)+4)) = hR
	*(*int32)(unsafe.Add(a, uint32(nU))) = cZ
	nV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+56))
	if nW == 0 {
		goto eE
	}
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+4))
	if nX != 0 {
		goto eF
	}
eE:
	w7 = *(*int32)(unsafe.Add(a, uint32(nV)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w7
	w8 = m.G1
	w9 = m.G16
	xa = *(*int32)(unsafe.Add(a, uint32(w9)))
	xb = m.Env.PyErr_Format(m, xa, w8+71878, b+112)
	a = m.M
	hT = aH
	hU = 1070
	hV = 0
	goto at
eF:
	nY = 1070
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[194])))
	cA = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, D, xd)
	a = m.M
	if cA == 0 {
		hT = aH
		hU = nY
		hV = 0
		goto at
	}
	nZ = 0
	xe = m.Env.PyList_Extend(m, aH, cA)
	a = m.M
	if !(nZ <= xe) {
		c0 = cA
		c1 = 0
		c2 = aH
		c3 = nY
		c4 = y
		c5 = B
		c6 = nZ
		c7 = H
		c8 = I
		c9 = D
		goto i
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < n0 {
		goto b0
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = n1
	if n1 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
b0:
	cB = m.Env.PyList_AsTuple(m, aH)
	a = m.M
	n2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < n2 {
		goto b1
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = n3
	if n3 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
b1:
	if cB == 0 {
		hS = 0
		n8 = hS
		n9 = hS
		oa = 1068
		ob = hS
		oc = H
		od = I
		oe = D
		goto bX
	}
	n4 = 0
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[193])))
	xh = m.Env.PyObject_SetItem(m, I, xg, cB)
	a = m.M
	if !(n4 <= xh) {
		n5 = 0
		c0 = n5
		c1 = n5
		c2 = cB
		c3 = 1067
		c4 = y
		c5 = B
		c6 = n4
		c7 = H
		c8 = I
		c9 = D
		goto i
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < n6 {
		au = I
		av = D
		aD = cx
		goto j
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = n7
	if n7 != 0 {
		au = I
		av = D
		aD = cx
		goto j
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	au = I
	av = D
	aD = cx
	goto j
ef:
	oj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < oj {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = oj + 1
eG:
	*(*int32)(unsafe.Add(a, uint32(eK)+16)) = B
	ok = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ok {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ok + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(eK)+20)) = y
	t8 = eK
	t9 = b
	eb = da
	ec = db
	hh = h
	ed = n
	ee = y
	ef = B
	eg = A
	eh = v
	ei = d
	ej = e
	ek = z
	el = f
	em = g
	en = j
	eo = p
	ep = s
	eq = t
	er = o
	es = k
	et = c
	eu = i
	goto cM
ed:
	op = 107542
	goto ee
c3:
	oL = m.Env.PyErr_Occurred(m)
	a = m.M
	if oL == 0 {
		goto eI
	}
	xo = m.G20
	xp = *(*int32)(unsafe.Add(a, uint32(xo)))
	xq = m.Env.PyErr_GivenExceptionMatches(m, oL, xp)
	a = m.M
	if xq == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eI:
	oM = Fn4666(m, h7)
	a = m.M
	if oM == 0 {
		goto aP
	}
	bM = oM
	goto aZ
c4:
	oP = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < oP {
		goto b2
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = oQ
	if oQ != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
b2:
	oR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < oR {
		goto b3
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = oS
	if oS != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
b3:
	if oN != 0 {
		goto eJ
	}
	oT = m.G14
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < oU {
		w = oT
		goto d
	}
	oV = m.G14
	*(*int32)(unsafe.Add(a, uint32(oV))) = oU + 1
	w = oV
	goto d
eJ:
	xr = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[171])))
	xs = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oX = *(*int32)(unsafe.Add(a, uint32(xs)+72))
	if oX == 0 {
		goto eK
	}
	xt = m.T0[oX].(func(*base.Module, int32, int32) int32)(m, q, oW)
	a = m.M
	bN = xt
eL:
	oY = 0
	if bN != 0 {
		goto di
	}
	oZ = 1021
	o0 = q
	o1 = oY
	o2 = u
	goto bg
eK:
	xu = m.Env.PyObject_GetAttr(m, q, oW)
	a = m.M
	bN = xu
	goto eL
dj:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if o4 != 0 {
		aO = o4
		goto dl
	}
	tk = bN
	tl = 1020
	tm = oY
	tn = j
	to = p
	goto aS
dc:
	pb = m.Env.PyErr_Occurred(m)
	a = m.M
	if pb == 0 {
		goto eM
	}
	xA = m.G20
	xB = *(*int32)(unsafe.Add(a, uint32(xA)))
	xC = m.Env.PyErr_GivenExceptionMatches(m, pb, xB)
	a = m.M
	if xC == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eM:
	pc = Fn4666(m, h8)
	a = m.M
	if pc == 0 {
		goto aT
	}
	aP = pc
	goto bc
dd:
	h9 = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	pd = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < pd {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = pd + 1
eN:
	pe = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < pe {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = pe + 1
eO:
	pf = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < pf {
		goto b4
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = pg
	if pg != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b4:
	cD = h9
	ph = 2
	bO = ia
	pi = b + 192
	goto de
dh:
	if j == 0 {
		goto av
	}
	pt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < pt {
		goto av
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = pu
	if pu != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
av:
	pv = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[195])))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[196])))
	if pw < 1 {
		goto b5
	}
	xG = *(*int32)(unsafe.Add(a, uint32(eP)+16))
	if xG != 36 {
		goto b5
	}
	px = m.G1
	py = pw + -1
	*(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[196]))) = py
	aV = *(*int32)(unsafe.Add(a, uint32(px+946612+py<<2)+3788))
	*(*int32)(unsafe.Add(a, uint32(aV)+32)) = 0
	hi = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+24)) = hi
	*(*int64)(unsafe.Add(a, uint32(aV)+16)) = hi
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = hi
	*(*int64)(unsafe.Add(a, uint32(aV))) = hi
	xH = m.Env.PyObject_Init(m, aV, eP)
	a = m.M
	m.Env.PyObject_GC_Track(m, aV)
	a = m.M
	aW = aV
eP:
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = h
	pD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pD {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = pD + 1
eQ:
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = l
	pE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pE {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = pE + 1
eR:
	xJ = m.G2
	dh = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[197])))
	xL = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[198])))
	xM = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[199])))
	xN = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[200])))
	xO = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[201])))
	cE = Fn4943(m, xK, xJ+2557, xL, aW, xM, xN, xO)
	a = m.M
	if cE == 0 {
		di = aW
		goto aw
	}
	pF = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < pF {
		goto b6
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = pG
	if pG != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
b6:
	xP = m.G1
	eQ = Fn5000(m, xP+947000, t, cE)
	a = m.M
	if eQ == 0 {
		s0 = cE
		s1 = 1024
		s2 = 0
		s3 = d
		s4 = e
		s5 = r
		s6 = f
		s7 = g
		goto a1
	}
	pK = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < pK {
		goto b7
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = pL
	if pL != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
b7:
	pM = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < pM {
		goto b8
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = pN
	if pN != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
b8:
	pO = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[202])))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[203])))
	if pP < 1 {
		goto b9
	}
	xQ = *(*int32)(unsafe.Add(a, uint32(eS)+16))
	if xQ != 32 {
		goto b9
	}
	pQ = m.G1
	pR = pP + -1
	*(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[203]))) = pR
	bQ = *(*int32)(unsafe.Add(a, uint32(pQ+946612+pR<<2)+3824))
	hj = 0
	*(*int64)(unsafe.Add(a, uint32(bQ)+24)) = hj
	*(*int64)(unsafe.Add(a, uint32(bQ)+16)) = hj
	*(*int64)(unsafe.Add(a, uint32(bQ)+8)) = hj
	*(*int64)(unsafe.Add(a, uint32(bQ))) = hj
	xR = m.Env.PyObject_Init(m, bQ, eS)
	a = m.M
	m.Env.PyObject_GC_Track(m, bQ)
	a = m.M
	aX = bQ
eS:
	*(*int32)(unsafe.Add(a, uint32(aX)+8)) = h
	pW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pW {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = pW + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = l
	pX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < pX {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = pX + 1
eU:
	xT = m.G2
	dj = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[197])))
	xV = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[204])))
	xW = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[199])))
	xX = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[200])))
	xY = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[201])))
	aY = Fn4943(m, xU, xT+2558, xV, aX, xW, xX, xY)
	a = m.M
	if aY == 0 {
		dk = aX
		goto ax
	}
	pY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < pY {
		goto ca
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = pZ
	if pZ != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ca:
	ic = 0
	cF = Fn4965(m, l, ic, ic)
	a = m.M
	if cF != 0 {
		goto eV
	}
	tk = aY
	tl = 1029
	tm = ic
	tn = l
	to = w
	goto aS
aw:
	eR = 1025
	pH = m.G1
	Fn4659(m, pH+34628, eR, pH+1823)
	a = m.M
	ib = 0
	pI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < pI {
		fk = eR
		fl = ib
		goto p
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = pJ
	if pJ != 0 {
		fk = eR
		fl = ib
		goto p
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
	a1 = eR
	a2 = q
	a3 = ib
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = l
	ba = w
	bb = u
	goto b
b5:
	xI = *(*int32)(unsafe.Add(a, uint32(eP)+152))
	pz = m.T0[xI].(func(*base.Module, int32, int32) int32)(m, eP, 0)
	a = m.M
	if pz != 0 {
		aW = pz
		goto eP
	}
	pA = m.G5
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < pB {
		di = pA
		goto aw
	}
	pC = m.G5
	*(*int32)(unsafe.Add(a, uint32(pC))) = pB + 1
	di = pC
	goto aw
eV:
	p3 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+112))
	if p4 == 0 {
		goto eW
	}
	p5 = m.T0[p4].(func(*base.Module, int32) int32)(m, aY)
	a = m.M
	if p5 != 0 {
		T = p5
		goto eX
	}
	p6 = Fn4944(m, cF)
	a = m.M
	if p6 == 0 {
		goto a2
	}
	T = p6
eX:
	p7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < p7 {
		goto cb
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = p8
	if p8 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cb:
	p9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < p9 {
		goto cc
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = qa
	if qa != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
cc:
	qb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	xZ = m.G13
	if qb == xZ {
		goto eY
	}
	x0 = m.G11
	if qb != x0 {
		goto eZ
	}
	qc = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if qc != 2 {
		dl = qc
		goto cd
	}
	qd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(qd)))
	qe = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < qe {
		qf = qd
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = qe + 1
	x1 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	qf = x1
e0:
	ie = *(*int32)(unsafe.Add(a, uint32(qf)+4))
	qg = *(*int32)(unsafe.Add(a, uint32(ie)))
	if qg <= 1073741823 {
		qn = qg
		ii = ie
		qo = eU
		goto ce
	}
	dm = ie
	dn = eU
cf:
	qp = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qp {
		x = dm
		E = dn
		goto w
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qq
	if qq == 0 {
		qw = T
		qx = dm
		qy = dn
		goto cg
	}
	x = dm
	E = dn
w:
	if g == 0 {
		goto ay
	}
	qz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < qz {
		goto ay
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = qA
	if qA != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ay:
	if f == 0 {
		goto az
	}
	qB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qB {
		goto az
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = qC
	if qC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
az:
	qD = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[169])))
	ik = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[205])))
	yd = *(*int32)(unsafe.Add(a, uint32(ik)+12))
	dq = m.Env.X_PyDict_GetItem_KnownHash(m, yc, ik, yd)
	a = m.M
	if dq == 0 {
		goto e1
	}
	qE = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < qE {
		aQ = dq
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = qE + 1
	aQ = dq
ch:
	yh = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	yi = m.G32
	if yh == yi {
		goto e2
	}
	bS = 0
	cG = aQ
	qL = -2147483646
	qM = k6
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bS
	yj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = yj
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = x
	yk = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[206])))
	if bT == 0 {
		qV = bS
		qW = cG
		goto e4
	}
	qN = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qN {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = qN + 1
e5:
	O = m.Env.PyObject_Vectorcall(m, cG, qM, qL, bT)
	a = m.M
	if bS == 0 {
		goto aA
	}
	qO = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < qO {
		goto aA
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = qP
	if qP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aA:
	qQ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < qQ {
		goto ci
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = qR
	if qR != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ci:
	qS = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < qS {
		goto cj
	}
	qT = qS + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = qT
	if qT != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
cj:
	if O != 0 {
		goto e6
	}
	qU = 0
	qV = qU
	qW = qU
e4:
	in = 0
	e7 = qV
	e8 = in
	e9 = qW
	fa = 1033
	fb = q
	fc = in
	fd = in
	fe = r
	ff = x
	fg = E
	fh = l
	fi = w
	fj = u
	goto af
ax:
	eT = 1029
	p0 = m.G1
	Fn4659(m, p0+34628, eT, p0+1823)
	a = m.M
	id = 0
	p1 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < p1 {
		fk = eT
		fl = id
		goto p
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = p2
	if p2 != 0 {
		fk = eT
		fl = id
		goto p
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	a1 = eT
	a2 = q
	a3 = id
	a4 = d
	a5 = e
	a6 = r
	a7 = f
	a8 = g
	a9 = l
	ba = w
	bb = u
	goto b
b9:
	xS = *(*int32)(unsafe.Add(a, uint32(eS)+152))
	pS = m.T0[xS].(func(*base.Module, int32, int32) int32)(m, eS, 0)
	a = m.M
	if pS != 0 {
		aX = pS
		goto eS
	}
	pT = m.G5
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	if 1073741823 < pU {
		dk = pT
		goto ax
	}
	pV = m.G5
	*(*int32)(unsafe.Add(a, uint32(pV))) = pU + 1
	dk = pV
	goto ax
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	q5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < q5 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = q5 + 1
e7:
	q6 = m.G1
	yx = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[169])))
	ir = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[173])))
	yy = *(*int32)(unsafe.Add(a, uint32(ir)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, yx, ir, yy)
	a = m.M
	if dt == 0 {
		goto e8
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < q7 {
		bU = dt
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = q7 + 1
	bU = dt
ck:
	ra = m.Env.PyObject_IsInstance(m, aZ, bU)
	a = m.M
	if ra != -1 {
		goto e9
	}
	dA = aZ
	dB = bU
	dC = 1036
	dD = 0
	dE = d
	dF = e
	goto h
cl:
	e6 = 1034
	goto q
eW:
	ys = *(*int32)(unsafe.Add(a, uint32(p3)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ys
	yt = m.G1
	yu = m.G16
	yv = *(*int32)(unsafe.Add(a, uint32(yu)))
	yw = m.Env.PyErr_Format(m, yv, yt+38654, b)
	a = m.M
	goto a2
cg:
	m.Env.X_Py_Dealloc(m, qw)
	a = m.M
	x = qx
	E = qy
	goto w
fa:
	qr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < qr {
		goto cm
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = qs
	if qs != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cm:
	x9 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(x9)+112))
	bR = m.T0[ij].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	if bR != 0 {
		goto fb
	}
	sP = 0
	goto a4
cn:
	iF = 1028
	iG = 0
	goto ae
eZ:
	ax = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if ax != 0 {
		goto fa
	}
	goto cn
ce:
	*(*int32)(unsafe.Add(a, uint32(ii))) = qn + 1
	dm = ii
	dn = qo
	goto cf
fc:
	eV = *(*int32)(unsafe.Add(a, uint32(T)+16))
	ql = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < ql {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = ql + 1
fd:
	ih = *(*int32)(unsafe.Add(a, uint32(T)+20))
	qm = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741824 <= qm {
		dm = ih
		dn = eV
		goto cf
	}
	qn = qm
	ii = ih
	qo = eV
	goto ce
cd:
	if dl < 3 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	x2 = m.G1
	x3 = m.G34
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)))
	x5 = m.Env.PyErr_Format(m, x4, x2+107006, b+64)
	a = m.M
	goto cn
eY:
	qh = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if qh == 2 {
		goto fc
	}
	dl = qh
	goto cd
fe:
	ig = 0
	qi = 1028
	if dl < ig {
		iF = qi
		iG = ig
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dl
	qj = m.G1
	if dl == 1 {
		goto ff
	}
	qk = 29282
fg:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = qj + qk
	x6 = m.G34
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)))
	x8 = m.Env.PyErr_Format(m, x7, qj+55781, b+80)
	a = m.M
	iF = qi
	iG = ig
	goto ae
ff:
	qk = 107542
	goto fg
fb:
	do = m.T0[ij].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	if do == 0 {
		sP = 1
		goto a4
	}
	qt = 0
	ya = m.T0[ij].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	yb = Fn4934(m, ya, 2)
	a = m.M
	if !(qt <= yb) {
		dp = 0
		i4 = do
		i5 = bR
		i6 = ax
		i7 = 1028
		i8 = dp
		i9 = q
		ja = dp
		jb = qt
		jc = d
		jd = e
		je = r
		jf = f
		jg = g
		jh = l
		ji = dp
		jj = t
		jk = o
		jl = k
		jm = c
		jn = i
		jo = w
		jp = dp
		jq = dp
		jr = u
		goto ab
	}
	qu = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qu {
		x = do
		E = bR
		goto w
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qv
	if qv != 0 {
		x = do
		E = bR
		goto w
	}
	qw = ax
	qx = do
	qy = bR
	goto cg
e1:
	qF = m.Env.PyErr_Occurred(m)
	a = m.M
	if qF == 0 {
		goto fh
	}
	ye = m.G20
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_GivenExceptionMatches(m, qF, yf)
	a = m.M
	if yg == 0 {
		goto a6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fh:
	qG = Fn4666(m, ik)
	a = m.M
	if qG == 0 {
		goto a6
	}
	aQ = qG
	goto ch
e2:
	il = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	im = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	qH = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < qH {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = qH + 1
fi:
	qI = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < qI {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = qI + 1
fj:
	qJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qJ {
		goto co
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qK
	if qK != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
co:
	bS = im
	cG = il
	qL = 3
	qM = b + 192
	goto e3
e6:
	if r == 0 {
		goto aB
	}
	qX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < qX {
		goto aB
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qY
	if qY != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	qZ = m.G1
	yl = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[169])))
	io = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[190])))
	ym = *(*int32)(unsafe.Add(a, uint32(io)+12))
	dr = m.Env.X_PyDict_GetItem_KnownHash(m, yl, io, ym)
	a = m.M
	if dr == 0 {
		goto fk
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if q0 < 1073741824 {
		goto fl
	}
	if O == dr {
		goto x
	}
cp:
	q4 = 0
	yr = m.Env.PyDict_SetItem(m, c, E, O)
	a = m.M
	if q4 <= yr {
		goto x
	}
	sN = 1035
	sO = q4
	goto a7
cq:
	if 1073741823 < iq {
		goto cr
	}
	q3 = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = q3
	if q3 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
	if O == ds {
		goto x
	}
	goto cp
fk:
	q2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q2 == 0 {
		goto fm
	}
	yn = m.G20
	yo = *(*int32)(unsafe.Add(a, uint32(yn)))
	yp = m.Env.PyErr_GivenExceptionMatches(m, q2, yo)
	a = m.M
	if yp == 0 {
		goto cl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fm:
	ip = Fn4666(m, io)
	a = m.M
	if ip == 0 {
		goto cl
	}
	yq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ds = ip
	iq = yq
	goto cq
fl:
	q1 = q0 + 1
	*(*int32)(unsafe.Add(a, uint32(dr))) = q1
	ds = dr
	iq = q1
	goto cq
cr:
	if O == ds {
		goto x
	}
	goto cp
e8:
	q8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if q8 == 0 {
		goto fn
	}
	yz = m.G20
	yA = *(*int32)(unsafe.Add(a, uint32(yz)))
	yB = m.Env.PyErr_GivenExceptionMatches(m, q8, yA)
	a = m.M
	if yB == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fn:
	q9 = Fn4666(m, ir)
	a = m.M
	if q9 == 0 {
		goto a8
	}
	bU = q9
	goto ck
e9:
	rb = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < rb {
		goto cs
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = rc
	if rc != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cs:
	rd = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < rd {
		goto ct
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = re
	if re != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ct:
	if ra == 0 {
		goto fo
	}
	rf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rf {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = rf + 1
fp:
	rg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = rg
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = x
	cH = m.Env.PyObject_VectorcallMethod(m, yD, b+192, int32(-2147483647), rg)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < rh {
		goto cu
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ri
	if ri != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cu:
	if cH != 0 {
		goto fq
	}
	e6 = 1037
	goto q
aC:
	F = d
	G = e
	aI = is
y:
	if eY != 0 {
		goto fr
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	yK = m.G11
	rq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if yJ != yK {
		goto fs
	}
	if rq <= aI {
		goto z
	}
	yL = *(*int32)(unsafe.Add(a, uint32(J)+12))
	it = *(*int32)(unsafe.Add(a, uint32(yL+aI<<2)))
	rr = *(*int32)(unsafe.Add(a, uint32(it)))
	if rr < 1073741824 {
		rt = rr
		iv = it
		goto cv
	}
	iw = it
cw:
	K = iw
	du = aI + 1
ft:
	rG = *(*int32)(unsafe.Add(a, uint32(K)+4))
	yU = m.G13
	if rG == yU {
		goto fu
	}
	yV = m.G11
	if rG != yV {
		goto fv
	}
	rH = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if rH != 2 {
		dv = rH
		goto cx
	}
	rI = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rJ = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < rJ {
		rK = rI
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = rJ + 1
	yW = *(*int32)(unsafe.Add(a, uint32(K)+12))
	rK = yW
fw:
	ix = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	rL = *(*int32)(unsafe.Add(a, uint32(ix)))
	if rL <= 1073741823 {
		iA = ix
		rS = eZ
		rT = rL
		goto cy
	}
	dw = ix
	dx = eZ
cz:
	rU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rU {
		aE = dw
		Q = dx
		goto A
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rV
	if rV == 0 {
		r1 = dw
		r2 = K
		r3 = dx
		goto cA
	}
	aE = dw
	Q = dx
A:
	if G == 0 {
		goto aD
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < r4 {
		goto aD
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = r5
	if r5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aD:
	if F == 0 {
		goto aE
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < r6 {
		goto aE
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = r7
	if r7 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	iD = 0
	r8 = Fn5013(m, Q, aE)
	a = m.M
	if iD <= r8 {
		goto fx
	}
	se = 1039
fy:
	s8 = J
	s9 = se
	ta = iD
	tb = 0
	tc = aE
	td = Q
	te = O
	tf = x
	tg = E
	goto a0
fo:
	yI = m.Env.PySet_Add(m, o, x)
	a = m.M
	if yI != -1 {
		r = O
		f = x
		g = E
		j = l
		p = w
		s = q
		aA = cC
		goto g
	}
	e6 = 1045
	goto q
fq:
	eW = 0
	yE = m.Env.PySet_Add(m, o, cH)
	a = m.M
	if yE == -1 {
		e1 = cH
		e2 = 1037
		e3 = eW
		e4 = d
		e5 = e
		goto r
	}
	rj = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < rj {
		goto cB
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = rk
	if rk != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
cB:
	rl = *(*int32)(unsafe.Add(a, uint32(l)+4))
	yF = m.G11
	if rl == yF {
		goto fz
	}
	yG = m.G13
	if rl != yG {
		goto fA
	}
fz:
	rm = 0
	rn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < rn {
		J = l
		is = rm
		eY = rm
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = rn + 1
	ro = 0
	J = l
	is = ro
	eY = ro
	goto aC
fA:
	eX = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if eX == 0 {
		e6 = 1038
		goto q
	}
	yH = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	rp = *(*int32)(unsafe.Add(a, uint32(yH)+112))
	if rp != 0 {
		J = eX
		is = -1
		eY = rp
		goto aC
	}
	e1 = eX
	e2 = 1038
	e3 = 0
	e4 = d
	e5 = e
	goto r
z:
	rw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < rw {
		goto cC
	}
	rx = rw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = rx
	if rx != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cC:
	ry = 0
	rz = Fn5013(m, E, x)
	a = m.M
	if ry <= rz {
		goto fB
	}
	rF = 1042
fC:
	a0 = 0
	bc = a0
	bd = b
	be = a0
	bf = h
	bg = rF
	bh = q
	bi = n
	bj = a0
	bk = a0
	bl = a0
	bm = a0
	bn = F
	bo = G
	bp = O
	bq = x
	br = E
	bs = l
	bt = t
	bu = o
	bv = k
	bw = c
	bx = i
	by = w
	bz = ry
	bA = u
	bB = a0
	bC = a0
	goto c
fr:
	ru = m.T0[eY].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	if ru != 0 {
		K = ru
		du = aI
		goto ft
	}
	rv = m.Env.PyErr_Occurred(m)
	a = m.M
	if rv == 0 {
		goto z
	}
	yM = m.G15
	yN = *(*int32)(unsafe.Add(a, uint32(yM)))
	yO = Fn4694(m, rv, yN)
	a = m.M
	if yO != 0 {
		goto fD
	}
	e1 = J
	e2 = 1038
	e3 = eW
	e4 = F
	e5 = G
	goto r
cv:
	*(*int32)(unsafe.Add(a, uint32(iv))) = rt + 1
	iw = iv
	goto cw
fs:
	if rq <= aI {
		goto z
	}
	iu = *(*int32)(unsafe.Add(a, uint32(J+16+aI<<2)))
	rs = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < rs {
		iw = iu
		goto cw
	}
	rt = rs
	iv = iu
	goto cv
fD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
fB:
	if rz == 0 {
		d = F
		e = G
		r = O
		f = x
		g = E
		j = l
		p = w
		s = q
		aA = cC
		goto g
	}
	yP = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[208])))
	yQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	rB = *(*int32)(unsafe.Add(a, uint32(yQ)+72))
	if rB == 0 {
		goto fE
	}
	yR = m.T0[rB].(func(*base.Module, int32, int32) int32)(m, q, rA)
	a = m.M
	bV = yR
fF:
	if bV != 0 {
		goto fG
	}
	rF = 1043
	goto fC
fE:
	yS = m.Env.PyObject_GetAttr(m, q, rA)
	a = m.M
	bV = yS
	goto fF
fG:
	rC = 0
	yT = m.Env.PyDict_SetItem(m, k, bV, x)
	a = m.M
	if !(rC <= yT) {
		e1 = bV
		e2 = 1043
		e3 = rC
		e4 = F
		e5 = G
		goto r
	}
	rD = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < rD {
		d = F
		e = G
		r = O
		f = x
		g = E
		j = l
		p = w
		s = q
		aA = cC
		goto g
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = rE
	if rE != 0 {
		d = F
		e = G
		r = O
		f = x
		g = E
		j = l
		p = w
		s = q
		aA = cC
		goto g
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	d = F
	e = G
	r = O
	f = x
	g = E
	j = l
	p = w
	s = q
	aA = cC
	goto g
cD:
	goto c8
cA:
	m.Env.X_Py_Dealloc(m, r2)
	a = m.M
	aE = r1
	Q = r3
	goto A
fv:
	iB = 1038
	ay = m.Env.PyObject_GetIter(m, K)
	a = m.M
	if ay == 0 {
		dA = K
		dB = J
		dC = iB
		dD = eW
		dE = F
		dF = G
		goto h
	}
	rW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < rW {
		goto cE
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rX
	if rX != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cE:
	y4 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(y4)+112))
	bW = m.T0[iC].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	if bW != 0 {
		goto fH
	}
	sh = 0
	goto cD
cy:
	*(*int32)(unsafe.Add(a, uint32(iA))) = rT + 1
	dw = iA
	dx = rS
	goto cz
fI:
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	rQ = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < rQ {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = rQ + 1
fJ:
	iz = *(*int32)(unsafe.Add(a, uint32(K)+20))
	rR = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741824 <= rR {
		dw = iz
		dx = e0
		goto cz
	}
	iA = iz
	rS = e0
	rT = rR
	goto cy
cx:
	if dv < 3 {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	yX = m.G1
	yY = m.G34
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)))
	y0 = m.Env.PyErr_Format(m, yZ, yX+107006, b+16)
	a = m.M
	dA = K
	dB = J
	dC = 1038
	dD = eW
	dE = F
	dF = G
	goto h
fu:
	rM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if rM == 2 {
		goto fI
	}
	dv = rM
	goto cx
fK:
	iy = 0
	rN = 1038
	if dv < iy {
		dA = K
		dB = J
		dC = rN
		dD = iy
		dE = F
		dF = G
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dv
	rO = m.G1
	if dv == 1 {
		goto fL
	}
	rP = 29282
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rO + rP
	y1 = m.G34
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)))
	y3 = m.Env.PyErr_Format(m, y2, rO+55781, b+32)
	a = m.M
	dA = K
	dB = J
	dC = rN
	dD = iy
	dE = F
	dF = G
	goto h
fL:
	rP = 107542
	goto fM
fH:
	dy = m.T0[iC].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	if dy == 0 {
		sh = 1
		goto cD
	}
	rY = 0
	y5 = m.T0[iC].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	y6 = Fn4934(m, y5, 2)
	a = m.M
	if !(rY <= y6) {
		cI = 0
		fm = dy
		fn = cI
		cK = J
		fo = bW
		fp = iB
		fq = cI
		fr = q
		fs = rY
		ft = cI
		fu = F
		fv = G
		fw = O
		fx = x
		fy = E
		fz = l
		fA = cI
		fB = ay
		fC = t
		fD = o
		fE = k
		fF = c
		fG = i
		fH = w
		fI = cI
		fJ = cI
		fK = u
		goto n
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < rZ {
		aE = dy
		Q = bW
		goto A
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = r0
	if r0 != 0 {
		aE = dy
		Q = bW
		goto A
	}
	r1 = dy
	r2 = ay
	r3 = bW
	goto cA
fN:
	y9 = m.Env.PySet_Add(m, o, cJ)
	a = m.M
	if y9 != -1 {
		goto fO
	}
	sm = cJ
	sn = J
	so = sd
	sp = iD
	sq = 0
	sr = aE
	ss = Q
	goto ba
fx:
	if r8 == 0 {
		F = aE
		G = Q
		aI = du
		goto y
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < r9 {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = r9 + 1
fP:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = sa
	y7 = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Q
	cJ = m.Env.PyObject_VectorcallMethod(m, y8, b+192, int32(-2147483647), sa)
	a = m.M
	sb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < sb {
		goto cF
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = sc
	if sc != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cF:
	sd = 1041
	if cJ != 0 {
		goto fN
	}
	se = sd
	goto fy
fO:
	sf = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < sf {
		F = aE
		G = Q
		aI = du
		goto y
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = sg
	if sg != 0 {
		F = aE
		G = Q
		aI = du
		goto y
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	F = aE
	G = Q
	aI = du
	goto y
da:
	sl = 107542
	goto db
c6:
	sT = 107542
	goto c7
}
func Fn6780(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn6753(m, l0)
	return a
}
func Fn11795(m *base.Module) int32 {
	a := m.M
	var ew, b, bW, c, q, ex, ey, ez, eA, eB, eC, eD, eE, eF, bX, i int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, eO, eP, bY, j, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, bZ, t, e1, e2, e3, e4, e5, e6, e7 int32
	var e8, b0, u, e9, fa, fb, fc, fd, fe, ff, fg, b1, F, fh, fi, fj int32
	var fk, fl, fm, b2, g, fn, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var b3, aB, fy, fz, fA, fB, fC, b4, aC, fD, fE, fF, fG, fH, b5, aD int32
	var fI, fJ, fK, fL, fM, b6, aE, fN, fO, fP, fQ, fR, b7, b8, bP, fS int32
	var fT, fU, fV, b9, aF, fW, fX, fY, fZ, f0, ca, aG, f1, f2, f3, f4 int32
	var f5, cb, aH, f6, f7, f8, f9, ga, cc, cd, bQ, gb, gc, gd, ge, ce int32
	var v, gf, gg, gh, gi, gj, gk, gl, gm, cf, aI, gn, gp, gq, gr, gs int32
	var cg, W, gt, gu, gv, gw, gx, gy, ch, aJ, gz, gA, gB, gC, gD, ci int32
	var aK, gE, gF, gG, gH, gI, cj, aL, gJ, gK, gL, gM, gN, ck, X, gO int32
	var gP, gQ, gR, gS, gT, cl, Y, gU, gV, gW, gX, gY, gZ, cm, k, g0 int32
	var g1, g2, g3, g4, g5, g6, g7, g8, cn, aM, g9, ha, hb, hc, hd, co int32
	var aN, he, hf, hg, hh, hi, cp, aO, hj, hk, hl, hm, hn, cq, aP, ho int32
	var hp, hq, hr, hs, cr, G, ht, hu, hv, hw, hx, hy, hz, cs, r, hA int32
	var hB, hC, hD, hE, hF, hG, hH, hI, ct, Z, hJ, hK, hL, hM, hN, hO int32
	var cu, e, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, cv int32
	var H, h2, h3, h4, h5, h6, h7, h8, cw, I, h9, ia, ib, ic, id, ie int32
	var ig, cx, J, ih, ii, ij, ik, il, im, in, cy, aa, io, ip, iq, ir int32
	var is, it, cz, aQ, iu, iv, iw, ix, iy, cA, aR, iz, iA, iB, iC, iD int32
	var cB, ab, iE, iF, iG, iH, iI, iJ, cC, ac, iK, iL, iM, iN, iO, iP int32
	var cD, ad, iQ, iR, iS, iT, iU, iV, cE, ae, iW, iX, iY, iZ, i0, i1 int32
	var cF, aS, i2, i3, i4, i5, i6, cG, aT, i7, i8, i9, ja, jb, cH, aU int32
	var jc, jd, je, jf, jg, cI, aV, jh, ji, jj, jk, jl, cJ, aW, jm, jn int32
	var jo, jp, jq, cK, h, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB int32
	var jC, cL, aX, jD, jE, jF, jG, jH, cM, aY, jI, jJ, jK, jL, jM, cN int32
	var w, jN, jO, jP, jQ, jR, jS, jT, jU, cO, af, jV, jW, jX, jY, jZ int32
	var j0, cP, ag, j1, j2, j3, j4, j5, j6, cQ, aZ, j7, j8, j9, ka, kb int32
	var cR, ah, kc, kd, ke, kf, kg, kh, cS, ai, ki, kj, kk, kl, km, kn int32
	var cT, a0, ko, kp, kq, kr, ks, cU, a1, kt, ku, kv, kw, kx, cV, a2 int32
	var ky, kz, kA, kB, kC, cW, a3, kD, kE, kF, kG, kH, cX, a4, kI, kJ int32
	var kK, kL, kM, cY, a5, kN, kO, kP, kQ, kR, cZ, aj, kS, kT, kU, kV int32
	var kW, kX, c0, a6, kY, kZ, k0, k1, k2, c1, ak, k3, k4, k5, k6, k7 int32
	var k8, c2, a7, k9, la, lb, lc, ld, c3, K, le, lf, lg, lh, li, lj int32
	var c4, a8, lk, ll, lm, ln, lo, c5, al, lp, lq, lr, ls, lt, lu, c6 int32
	var am, lv, lw, lx, ly, lz, lA, c7, an, lB, lC, lD, lE, lF, lG, c8 int32
	var a9, lH, lI, lJ, lK, lL, c9, ba, lM, lN, lO, lP, lQ, da, ao, lR int32
	var bR, lS, lT, lU, lV, db, bb, lW, lX, lY, lZ, l0, dc, bc, l1, l2 int32
	var l3, l4, l5, dd, bd, l6, l7, l8, l9, ma, de, be, mb, mc, md, me int32
	var mf, df, x, mg, mh, mi, mj, mk, ml, mm, mn, dg, y, mo, mp, mq int32
	var mr, ms, mt, mu, mv, dh, z, mw, mx, my, mz, mA, mB, mC, mD, di int32
	var ap, mE, mF, mG, mH, mI, mJ, dj, aq, mK, mL, mM, mN, mO, mP, dk int32
	var ar, mQ, mR, mS, mT, mU, dl, bf, mV, mW, mX, mY, mZ, dm, bg, m0 int32
	var m1, m2, m3, m4, dn, as, m5, bS, m6, m7, m8, m9, do, bh, na, nb int32
	var nc, nd, ne, dp, bi, nf, ng, nh, ni, nj, dq, bj, nk, nl, nm, nn int32
	var no, dr, bk, np, nq, nr, ns, nt, ds, bl, nu, nv, nw, nx, ny, dt int32
	var bm, nz, nA, nB, nC, nD, du, A, nE, nF, nG, nH, nI, nJ, nK, nL int32
	var dv, bn, nM, nN, nO, nP, nQ, dw, bo, nR, nS, nT, nU, nV, dx, L int32
	var nW, nX, nY, nZ, n0, n1, n2, dy, N, n3, n4, n5, n6, n7, n8, n9 int32
	var dz, bp, oa, ob, oc, od, oe, dA, bq, of, og, oh, oi, oj, dB, br int32
	var ok, ol, om, on, oo, dC, bs, op, oq, or, os, ot, dD, bt, ou, ov int32
	var ow, ox, oy, dE, bu, oz, oA, oB, oC, oD, dF, l, oE, oF, oG, oH int32
	var oI, oJ, oK, oL, oM, oN, dG, bv, oO, oP, oQ, oR, oS, dH, B, oT int32
	var oU, oV, oW, oX, oY, oZ, o0, dI, d, o1, o2, o3, o4, o5, o6, o7 int32
	var o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, dJ, O, pi, pj, pk, pl int32
	var pm, pn, po, dK, f, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz int32
	var pA, pB, dL, s, pC, pD, pE, pF, pG, pH, pI, pJ, pK, dM, n, pL int32
	var pM, pN, pO, pP, pQ, pR, pS, pT, pU, dN, at, pV, pW, pX, pY, pZ int32
	var p0, dO, C, p1, p2, p3, p4, p5, p6, p7, p8, dP, au, p9, qa, qb int32
	var qc, qd, dQ, D, qe, qf, qg, qh, qi, qj, qk, ql, dR, o, qm, qn int32
	var qo, qp, qq, qr, qs, qt, qu, qv, dS, P, qw, qx, qy, qz, qA, qB int32
	var qC, dT, Q, qD, qE, qF, qG, qH, qI, qJ, dU, bw, qK, qL, qM, qN int32
	var qO, dV, R, qP, qQ, qR, qS, qT, qU, qV, dW, bx, qW, qX, qY, qZ int32
	var q0, dX, by, q1, q2, q3, q4, q5, dY, bz, q6, q7, q8, q9, ra, dZ int32
	var av, rb, rc, rd, re, rf, rg, d0, S, rh, ri, d1, rj, rk, rl, rm int32
	var d2, aw, rn, ro, rp, rq, rr, rs, d3, bA, rt, ru, rv, rw, rx, d4 int32
	var T, ry, rz, bT, rA, rB, rC, rD, d5, ax, rE, rF, rG, rH, rI, rJ int32
	var d6, ay, rK, rL, rM, rN, rO, rP, d7, az, rQ, rR, rS, rT, rU, rV int32
	var d8, bB, rW, rX, rY, rZ, r0, d9, bC, r1, r2, r3, r4, r5, ea, bD int32
	var r6, r7, r8, r9, sa, eb, E, sb, sc, sd, se, sf, sg, sh, si, ec int32
	var bE, sj, sk, sl, sm, sn, ed, bF, so, sp, sq, sr, ss, ee, U, st int32
	var su, sv, sw, sx, sy, sz, ef, V, sA, sB, sC, sD, sE, sF, sG, eg int32
	var bG, sH, sI, sJ, sK, sL, eh, bH, sM, sN, sO, sP, sQ, ei, bI, sR int32
	var sS, sT, sU, sV, ej, bJ, sW, sX, sY, sZ, s0, ek, bK, s1, s2, s3 int32
	var s4, s5, el, bL, s6, s7, s8, s9, ta, em, bM, tb, tc, td, te, tf int32
	var en, p, tg, th, ti, tj, tk, tl, tm, tn, to, tp, eo, bN, tq, tr int32
	var ts, tt, tu, ep, aA, tv, tw, tx, ty, tz, tA, eq, er, es, bU, et int32
	var bV, eu, ev, bO int32
	var tB, tC, tD, tE, tF, tG, tH, tI int64
	ew = m.G0
	b = ew - 672
	m.G0 = b
	bW = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		bO = bW
		goto b
	}
	q = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	eE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216])))
	eF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[217])))
	bX = Fn11832(m, b+604, b+608, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[218]))) = bX
	if bX == 0 {
		goto a
	}
	i = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = eL
	tB = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = tB
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[223])))
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[217])))
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = eP
	bY = Fn11832(m, b+600, b+608, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225]))) = bY
	if bY == 0 {
		goto a
	}
	j = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231])))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = e0
	bZ = Fn11832(m, b+596, b+608, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233]))) = bZ
	if bZ == 0 {
		goto a
	}
	t = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[215])))
	e7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[239])))
	e8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[240])))
	b0 = Fn11832(m, b+592, b+608, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[241]))) = b0
	if b0 == 0 {
		goto a
	}
	u = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[215])))
	ff = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[243])))
	fg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[240])))
	b1 = Fn11832(m, b+588, b+608, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[244]))) = b1
	if b1 == 0 {
		goto a
	}
	F = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = fi
	tC = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[246])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = tC
	fj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[215])))
	fl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[248])))
	fm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[240])))
	b2 = Fn11832(m, b+584, b+608, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[249]))) = b2
	if b2 == 0 {
		goto a
	}
	g = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = fo
	tD = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = tD
	fp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[257])))
	fv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[227])))
	fw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215])))
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = fx
	b3 = Fn11832(m, b+580, b+608, fw, fv, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[259]))) = b3
	if b3 == 0 {
		goto a
	}
	aB = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[215])))
	fB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[262])))
	fC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[263])))
	b4 = Fn11832(m, b+576, b+608, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[264]))) = b4
	if b4 == 0 {
		goto a
	}
	aC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[215])))
	fG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[262])))
	fH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[263])))
	b5 = Fn11832(m, b+572, b+608, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[266]))) = b5
	if b5 == 0 {
		goto a
	}
	aD = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[215])))
	fL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[262])))
	fM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[268])))
	b6 = Fn11832(m, b+568, b+608, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[269]))) = b6
	if b6 == 0 {
		goto a
	}
	aE = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[215])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[262])))
	fR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[271])))
	b7 = Fn11832(m, b+564, b+608, fP, fQ, fR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[272]))) = b7
	if b7 == 0 {
		goto a
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = b8
	bP = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[215])))
	fU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[274])))
	fV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[275])))
	b9 = Fn11832(m, b+560, b+608, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[276]))) = b9
	if b9 == b8 {
		goto a
	}
	aF = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[215])))
	fZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[262])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[278])))
	ca = Fn11832(m, b+556, b+608, fY, fZ, f0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[279]))) = ca
	if ca == 0 {
		goto a
	}
	aG = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[280])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[215])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[262])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[268])))
	cb = Fn11832(m, b+552, b+608, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[281]))) = cb
	if cb == 0 {
		goto a
	}
	aH = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[215])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[262])))
	ga = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[271])))
	cc = Fn11832(m, b+548, b+608, f8, f9, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[283]))) = cc
	if cc == 0 {
		goto a
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = cd
	bQ = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[215])))
	gd = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[274])))
	ge = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[275])))
	ce = Fn11832(m, b+544, b+608, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[285]))) = ce
	if ce == cd {
		goto a
	}
	v = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[215])))
	gl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[239])))
	gm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[240])))
	cf = Fn11832(m, b+540, b+608, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[287]))) = cf
	if cf == 0 {
		goto a
	}
	aI = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[215])))
	gr = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[290])))
	gs = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[291])))
	cg = Fn11832(m, b+536, b+608, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[292]))) = cg
	if cg == 0 {
		goto a
	}
	W = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[215])))
	gx = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[295])))
	gy = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[296])))
	ch = Fn11832(m, b+532, b+608, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[297]))) = ch
	if ch == 0 {
		goto a
	}
	aJ = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[215])))
	gC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[299])))
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[300])))
	ci = Fn11832(m, b+528, b+608, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[301]))) = ci
	if ci == 0 {
		goto a
	}
	aK = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[215])))
	gH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[303])))
	gI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[304])))
	cj = Fn11832(m, b+524, b+608, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[305]))) = cj
	if cj == 0 {
		goto a
	}
	aL = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[215])))
	gM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[307])))
	gN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[308])))
	ck = Fn11832(m, b+520, b+608, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[309]))) = ck
	if ck == 0 {
		goto a
	}
	X = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[215])))
	gS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[312])))
	gT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[313])))
	cl = Fn11832(m, b+516, b+608, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[314]))) = cl
	if cl == 0 {
		goto a
	}
	Y = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[215])))
	gY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[318])))
	gZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[319])))
	cm = Fn11832(m, b+512, b+608, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[320]))) = cm
	if cm == 0 {
		goto a
	}
	k = m.G1
	tE = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = tE
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215])))
	g7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[324])))
	g8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[325])))
	cn = Fn11832(m, b+508, b+608, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[326]))) = cn
	if cn == 0 {
		goto a
	}
	aM = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[215])))
	hc = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[329])))
	hd = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[330])))
	co = Fn11832(m, b+504, b+608, hb, hc, hd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[331]))) = co
	if co == 0 {
		goto a
	}
	aN = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[215])))
	hh = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[333])))
	hi = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[334])))
	cp = Fn11832(m, b+500, b+608, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[335]))) = cp
	if cp == 0 {
		goto a
	}
	aO = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[215])))
	hm = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[337])))
	hn = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[338])))
	cq = Fn11832(m, b+496, b+608, hl, hm, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[339]))) = cq
	if cq == 0 {
		goto a
	}
	aP = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[215])))
	hr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[341])))
	hs = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[342])))
	cr = Fn11832(m, b+492, b+608, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[343]))) = cr
	if cr == 0 {
		goto a
	}
	G = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[215])))
	hy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[346])))
	hz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[347])))
	cs = Fn11832(m, b+488, b+608, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[348]))) = cs
	if cs == 0 {
		goto a
	}
	r = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[215])))
	hH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[352])))
	hI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[353])))
	ct = Fn11832(m, b+484, b+608, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[354]))) = ct
	if ct == 0 {
		goto a
	}
	Z = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[215])))
	hN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[358])))
	hO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[359])))
	cu = Fn11832(m, b+480, b+608, hM, hN, hO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[360]))) = cu
	if cu == 0 {
		goto a
	}
	e = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[368])))
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[369])))
	cv = Fn11832(m, b+476, b+608, hZ, h0, h1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[370]))) = cv
	if cv == 0 {
		goto a
	}
	H = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[215])))
	h7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[373])))
	h8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[374])))
	cw = Fn11832(m, b+472, b+608, h6, h7, h8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[375]))) = cw
	if cw == 0 {
		goto a
	}
	I = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[215])))
	ie = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[378])))
	ig = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[379])))
	cx = Fn11832(m, b+468, b+608, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[380]))) = cx
	if cx == 0 {
		goto a
	}
	J = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[215])))
	im = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[383])))
	in = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[384])))
	cy = Fn11832(m, b+464, b+608, il, im, in, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[385]))) = cy
	if cy == 0 {
		goto a
	}
	aa = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[215])))
	is = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[387])))
	it = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[388])))
	cz = Fn11832(m, b+460, b+608, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[389]))) = cz
	if cz == 0 {
		goto a
	}
	aQ = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[215])))
	ix = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[391])))
	iy = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[392])))
	cA = Fn11832(m, b+456, b+608, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[393]))) = cA
	if cA == 0 {
		goto a
	}
	aR = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[215])))
	iC = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[395])))
	iD = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[396])))
	cB = Fn11832(m, b+452, b+608, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[397]))) = cB
	if cB == 0 {
		goto a
	}
	ab = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[398])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[215])))
	iI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[399])))
	iJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[400])))
	cC = Fn11832(m, b+448, b+608, iH, iI, iJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[401]))) = cC
	if cC == 0 {
		goto a
	}
	ac = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[402])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[215])))
	iO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[403])))
	iP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[404])))
	cD = Fn11832(m, b+444, b+608, iN, iO, iP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[405]))) = cD
	if cD == 0 {
		goto a
	}
	ad = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[215])))
	iU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[407])))
	iV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[408])))
	cE = Fn11832(m, b+440, b+608, iT, iU, iV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[409]))) = cE
	if cE == 0 {
		goto a
	}
	ae = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[410])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[215])))
	i0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[411])))
	i1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[408])))
	cF = Fn11832(m, b+436, b+608, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[412]))) = cF
	if cF == 0 {
		goto a
	}
	aS = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[215])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[414])))
	i6 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[415])))
	cG = Fn11832(m, b+432, b+608, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[416]))) = cG
	if cG == 0 {
		goto a
	}
	aT = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[215])))
	ja = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[418])))
	jb = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[419])))
	cH = Fn11832(m, b+428, b+608, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[420]))) = cH
	if cH == 0 {
		goto a
	}
	aU = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[215])))
	jf = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[422])))
	jg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[423])))
	cI = Fn11832(m, b+424, b+608, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[424]))) = cI
	if cI == 0 {
		goto a
	}
	aV = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[215])))
	jk = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[426])))
	jl = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[427])))
	cJ = Fn11832(m, b+420, b+608, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[428]))) = cJ
	if cJ == 0 {
		goto a
	}
	aW = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[215])))
	jp = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[391])))
	jq = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[430])))
	cK = Fn11832(m, b+416, b+608, jo, jp, jq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[431]))) = cK
	if cK == 0 {
		goto a
	}
	h = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[432])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[434])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[435])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[436])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[215])))
	jA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[439])))
	jB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[440])))
	jC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = jC
	cL = Fn11832(m, b+412, b+608, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[442]))) = cL
	if cL == 0 {
		goto a
	}
	aX = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[215])))
	jG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[414])))
	jH = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[415])))
	cM = Fn11832(m, b+408, b+608, jF, jG, jH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[444]))) = cM
	if cM == 0 {
		goto a
	}
	aY = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[215])))
	jL = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[418])))
	jM = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[446])))
	cN = Fn11832(m, b+404, b+608, jK, jL, jM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[447]))) = cN
	if cN == 0 {
		goto a
	}
	w = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[215])))
	jT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[450])))
	jU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[451])))
	cO = Fn11832(m, b+400, b+608, jS, jT, jU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[452]))) = cO
	if cO == 0 {
		goto a
	}
	af = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[215])))
	jZ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[403])))
	j0 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[454])))
	cP = Fn11832(m, b+396, b+608, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[455]))) = cP
	if cP == 0 {
		goto a
	}
	ag = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[215])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[399])))
	j6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[457])))
	cQ = Fn11832(m, b+392, b+608, j4, j5, j6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[458]))) = cQ
	if cQ == 0 {
		goto a
	}
	aZ = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[215])))
	ka = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[422])))
	kb = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[460])))
	cR = Fn11832(m, b+388, b+608, j9, ka, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[461]))) = cR
	if cR == 0 {
		goto a
	}
	ah = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[215])))
	kg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[463])))
	kh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[464])))
	cS = Fn11832(m, b+384, b+608, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[465]))) = cS
	if cS == 0 {
		goto a
	}
	ai = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[215])))
	km = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[467])))
	kn = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[468])))
	cT = Fn11832(m, b+380, b+608, kl, km, kn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[469]))) = cT
	if cT == 0 {
		goto a
	}
	a0 = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[215])))
	kr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[471])))
	ks = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[472])))
	cU = Fn11832(m, b+376, b+608, kq, kr, ks, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[473]))) = cU
	if cU == 0 {
		goto a
	}
	a1 = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[215])))
	kw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[475])))
	kx = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[476])))
	cV = Fn11832(m, b+372, b+608, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[477]))) = cV
	if cV == 0 {
		goto a
	}
	a2 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[215])))
	kB = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[479])))
	kC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[480])))
	cW = Fn11832(m, b+368, b+608, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[481]))) = cW
	if cW == 0 {
		goto a
	}
	a3 = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[215])))
	kG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[483])))
	kH = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[480])))
	cX = Fn11832(m, b+364, b+608, kF, kG, kH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[484]))) = cX
	if cX == 0 {
		goto a
	}
	a4 = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[215])))
	kL = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[486])))
	kM = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[480])))
	cY = Fn11832(m, b+360, b+608, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[487]))) = cY
	if cY == 0 {
		goto a
	}
	a5 = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[488])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[215])))
	kQ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[489])))
	kR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[490])))
	cZ = Fn11832(m, b+356, b+608, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[491]))) = cZ
	if cZ == 0 {
		goto a
	}
	aj = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[492])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[215])))
	kW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[493])))
	kX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[494])))
	c0 = Fn11832(m, b+352, b+608, kV, kW, kX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[495]))) = c0
	if c0 == 0 {
		goto a
	}
	a6 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[215])))
	k1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[356])))
	k2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[497])))
	c1 = Fn11832(m, b+348, b+608, k0, k1, k2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[498]))) = c1
	if c1 == 0 {
		goto a
	}
	ak = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[499])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[215])))
	k7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[500])))
	k8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[501])))
	c2 = Fn11832(m, b+344, b+608, k6, k7, k8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[502]))) = c2
	if c2 == 0 {
		goto a
	}
	a7 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[215])))
	lc = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[504])))
	ld = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[505])))
	c3 = Fn11832(m, b+340, b+608, lb, lc, ld, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[506]))) = c3
	if c3 == 0 {
		goto a
	}
	K = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = lf
	tF = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = tF
	lg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[507])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[215])))
	li = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[229])))
	lj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[508])))
	c4 = Fn11832(m, b+336, b+608, lh, li, lj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[509]))) = c4
	if c4 == 0 {
		goto a
	}
	a8 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[510])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[215])))
	ln = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[511])))
	lo = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[512])))
	c5 = Fn11832(m, b+332, b+608, lm, ln, lo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[513]))) = c5
	if c5 == 0 {
		goto a
	}
	al = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[514])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[515])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[215])))
	lt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[517])))
	lu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[518])))
	c6 = Fn11832(m, b+328, b+608, ls, lt, lu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[519]))) = c6
	if c6 == 0 {
		goto a
	}
	am = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[215])))
	lz = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[521])))
	lA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[522])))
	c7 = Fn11832(m, b+324, b+608, ly, lz, lA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[523]))) = c7
	if c7 == 0 {
		goto a
	}
	an = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[524])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[215])))
	lF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[525])))
	lG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[526])))
	c8 = Fn11832(m, b+320, b+608, lE, lF, lG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[527]))) = c8
	if c8 == 0 {
		goto a
	}
	a9 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[528])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[215])))
	lK = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[529])))
	lL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[530])))
	c9 = Fn11832(m, b+316, b+608, lJ, lK, lL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[531]))) = c9
	if c9 == 0 {
		goto a
	}
	ba = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[532])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[215])))
	lP = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[533])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[534])))
	da = Fn11832(m, b+312, b+608, lO, lP, lQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[535]))) = da
	if da == 0 {
		goto a
	}
	ao = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lR
	bR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = bR
	lS = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[215])))
	lU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[537])))
	lV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[538])))
	db = Fn11832(m, b+308, b+608, lT, lU, lV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[539]))) = db
	if db == 0 {
		goto a
	}
	bb = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[540])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[215])))
	lZ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[541])))
	l0 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[542])))
	dc = Fn11832(m, b+304, b+608, lY, lZ, l0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[543]))) = dc
	if dc == 0 {
		goto a
	}
	bc = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l2
	l3 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[215])))
	l4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[545])))
	l5 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[546])))
	dd = Fn11832(m, b+300, b+608, l3, l4, l5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[547]))) = dd
	if dd == 0 {
		goto a
	}
	bd = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[215])))
	l9 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[549])))
	ma = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[530])))
	de = Fn11832(m, b+296, b+608, l8, l9, ma, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[550]))) = de
	if de == 0 {
		goto a
	}
	be = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[215])))
	me = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[552])))
	mf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[553])))
	df = Fn11832(m, b+292, b+608, md, me, mf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[554]))) = df
	if df == 0 {
		goto a
	}
	x = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	mm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[558])))
	mn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[559])))
	dg = Fn11832(m, b+288, b+608, ml, mm, mn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[560]))) = dg
	if dg == 0 {
		goto a
	}
	y = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[561])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[215])))
	mu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[564])))
	mv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[565])))
	dh = Fn11832(m, b+284, b+608, mt, mu, mv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[566]))) = dh
	if dh == 0 {
		goto a
	}
	z = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[215])))
	mC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[570])))
	mD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[571])))
	di = Fn11832(m, b+280, b+608, mB, mC, mD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[572]))) = di
	if di == 0 {
		goto a
	}
	ap = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[573])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[215])))
	mI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[574])))
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[575])))
	dj = Fn11832(m, b+276, b+608, mH, mI, mJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[576]))) = dj
	if dj == 0 {
		goto a
	}
	aq = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[577])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[215])))
	mO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[579])))
	mP = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[580])))
	dk = Fn11832(m, b+272, b+608, mN, mO, mP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[581]))) = dk
	if dk == 0 {
		goto a
	}
	ar = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = mR
	tG = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[583])))
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = base.I64_rotl(tG, int64(32))
	mS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[215])))
	mT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[584])))
	mU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[585])))
	dl = Fn11832(m, b+268, b+608, mS, mT, mU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[586]))) = dl
	if dl == 0 {
		goto a
	}
	bf = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[215])))
	mY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[588])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[589])))
	dm = Fn11832(m, b+264, b+608, mX, mY, mZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[590]))) = dm
	if dm == 0 {
		goto a
	}
	bg = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[591])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[215])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[529])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[592])))
	dn = Fn11832(m, b+260, b+608, m2, m3, m4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[593]))) = dn
	if dn == 0 {
		goto a
	}
	as = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = m5
	bS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = bS
	m6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[215])))
	m8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[537])))
	m9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[595])))
	do = Fn11832(m, b+256, b+608, m7, m8, m9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[596]))) = do
	if do == 0 {
		goto a
	}
	bh = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[597])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[215])))
	nd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[541])))
	ne = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[598])))
	dp = Fn11832(m, b+252, b+608, nc, nd, ne, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[599]))) = dp
	if dp == 0 {
		goto a
	}
	bi = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[215])))
	ni = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[511])))
	nj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[592])))
	dq = Fn11832(m, b+248, b+608, nh, ni, nj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[601]))) = dq
	if dq == 0 {
		goto a
	}
	bj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[602])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[215])))
	nn = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[545])))
	no = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[592])))
	dr = Fn11832(m, b+244, b+608, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[603]))) = dr
	if dr == 0 {
		goto a
	}
	bk = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[215])))
	ns = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[549])))
	nt = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[605])))
	ds = Fn11832(m, b+240, b+608, nr, ns, nt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[606]))) = ds
	if ds == 0 {
		goto a
	}
	bl = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[607])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[215])))
	nx = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[533])))
	ny = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[605])))
	dt = Fn11832(m, b+236, b+608, nw, nx, ny, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[608]))) = dt
	if dt == 0 {
		goto a
	}
	bm = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[609])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[215])))
	nC = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[610])))
	nD = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[611])))
	du = Fn11832(m, b+232, b+608, nB, nC, nD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[612]))) = du
	if du == 0 {
		goto a
	}
	A = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = nG
	nH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	nK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[584])))
	nL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[615])))
	dv = Fn11832(m, b+228, b+608, nJ, nK, nL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[616]))) = dv
	if dv == 0 {
		goto a
	}
	bn = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[617])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[215])))
	nP = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[475])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[618])))
	dw = Fn11832(m, b+224, b+608, nO, nP, nQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[619]))) = dw
	if dw == 0 {
		goto a
	}
	bo = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[620])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[215])))
	nU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[418])))
	nV = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[621])))
	dx = Fn11832(m, b+220, b+608, nT, nU, nV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[622]))) = dx
	if dx == 0 {
		goto a
	}
	L = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = nY
	nZ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[624])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[215])))
	n1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[399])))
	n2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[625])))
	dy = Fn11832(m, b+216, b+608, n0, n1, n2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[626]))) = dy
	if dy == 0 {
		goto a
	}
	N = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[627])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[215])))
	n8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[403])))
	n9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[629])))
	dz = Fn11832(m, b+212, b+608, n7, n8, n9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[630]))) = dz
	if dz == 0 {
		goto a
	}
	bp = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[215])))
	od = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[422])))
	oe = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[632])))
	dA = Fn11832(m, b+208, b+608, oc, od, oe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[633]))) = dA
	if dA == 0 {
		goto a
	}
	bq = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = of
	og = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = og
	oh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[215])))
	oi = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[213])))
	oj = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[635])))
	dB = Fn11832(m, b+204, b+608, oh, oi, oj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[636]))) = dB
	if dB == 0 {
		goto a
	}
	br = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[637])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[215])))
	on = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[479])))
	oo = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[638])))
	dC = Fn11832(m, b+200, b+608, om, on, oo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[639]))) = dC
	if dC == 0 {
		goto a
	}
	bs = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[640])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[215])))
	os = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[483])))
	ot = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[638])))
	dD = Fn11832(m, b+196, b+608, or, os, ot, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[641]))) = dD
	if dD == 0 {
		goto a
	}
	bt = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[642])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[215])))
	ox = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[486])))
	oy = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[638])))
	dE = Fn11832(m, b+192, b+608, ow, ox, oy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[643]))) = dE
	if dE == 0 {
		goto a
	}
	bu = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[215])))
	oC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[545])))
	oD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[645])))
	dF = Fn11832(m, b+188, b+608, oB, oC, oD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[646]))) = dF
	if dF == 0 {
		goto a
	}
	l = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[647])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oK
	oL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[215])))
	oM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[584])))
	oN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[648])))
	dG = Fn11832(m, b+184, b+608, oL, oM, oN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[649]))) = dG
	if dG == 0 {
		goto a
	}
	bv = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = oO
	oP = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[650])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[215])))
	oR = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[541])))
	oS = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[651])))
	dH = Fn11832(m, b+180, b+608, oQ, oR, oS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[652]))) = dH
	if dH == 0 {
		goto a
	}
	B = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[555])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[556])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[653])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[215])))
	oZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[558])))
	o0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[654])))
	dI = Fn11832(m, b+176, b+608, oY, oZ, o0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[655]))) = dI
	if dI == 0 {
		goto a
	}
	d = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[656])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[657])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[658])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[659])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = o6
	o7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[661])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[662])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[663])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = pc
	tH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[664])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = tH
	pd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[665])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[215])))
	pg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[564])))
	ph = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[666])))
	dJ = Fn11832(m, b+172, b+608, pf, pg, ph, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[667]))) = dJ
	if dJ == 0 {
		goto a
	}
	O = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[668])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[669])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[215])))
	pn = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[670])))
	po = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[671])))
	dK = Fn11832(m, b+168, b+608, pm, pn, po, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[672]))) = dK
	if dK == 0 {
		goto a
	}
	f = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = pp
	pq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = pq
	pr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[674])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[675])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[676])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[678])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[679])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = pw
	px = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[680])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = px
	py = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[681])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	pA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[682])))
	pB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[683])))
	dL = Fn11832(m, b+164, b+608, pz, pA, pB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[684]))) = dL
	if dL == 0 {
		goto a
	}
	s = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[685])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = pF
	pG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = pG
	pH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[686])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pH
	pI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[215])))
	pJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[574])))
	pK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[687])))
	dM = Fn11832(m, b+160, b+608, pI, pJ, pK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[688]))) = dM
	if dM == 0 {
		goto a
	}
	n = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[685])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = pQ
	pR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[689])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pR
	pS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[215])))
	pT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[552])))
	pU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[690])))
	dN = Fn11832(m, b+156, b+608, pS, pT, pU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[691]))) = dN
	if dN == 0 {
		goto a
	}
	at = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[693])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[215])))
	pZ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[579])))
	p0 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[694])))
	dO = Fn11832(m, b+152, b+608, pY, pZ, p0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[695]))) = dO
	if dO == 0 {
		goto a
	}
	C = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = p2
	p3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[696])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[697])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = p4
	p5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[215])))
	p7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[699])))
	p8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[700])))
	dP = Fn11832(m, b+148, b+608, p6, p7, p8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[701]))) = dP
	if dP == 0 {
		goto a
	}
	au = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[702])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = qa
	tI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[583])))
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = base.I64_rotl(tI, int64(32))
	qb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[215])))
	qc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[584])))
	qd = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[703])))
	dQ = Fn11832(m, b+144, b+608, qb, qc, qd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[704]))) = dQ
	if dQ == 0 {
		goto a
	}
	D = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qe
	qf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = qf
	qg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[706])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[708])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qi
	qj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[215])))
	qk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[552])))
	ql = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[709])))
	dR = Fn11832(m, b+140, b+608, qj, qk, ql, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[710]))) = dR
	if dR == 0 {
		goto a
	}
	o = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qm
	qn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = qn
	qo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[706])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = qo
	qp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[707])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = qp
	qq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = qr
	qs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[711])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = qs
	qt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	qu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[579])))
	qv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[712])))
	dS = Fn11832(m, b+136, b+608, qt, qu, qv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[713]))) = dS
	if dS == 0 {
		goto a
	}
	P = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = qx
	qy = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[714])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = qy
	qz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[715])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qz
	qA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[215])))
	qB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[716])))
	qC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[717])))
	dT = Fn11832(m, b+132, b+608, qA, qB, qC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[718]))) = dT
	if dT == 0 {
		goto a
	}
	Q = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = qE
	qF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[719])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[215])))
	qI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[418])))
	qJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[720])))
	dU = Fn11832(m, b+128, b+608, qH, qI, qJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[721]))) = dU
	if dU == 0 {
		goto a
	}
	bw = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[722])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[215])))
	qN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[422])))
	qO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[723])))
	dV = Fn11832(m, b+124, b+608, qM, qN, qO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[724]))) = dV
	if dV == 0 {
		goto a
	}
	R = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qP
	qQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = qQ
	qR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = qR
	qS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[725])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = qS
	qT = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[215])))
	qU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[399])))
	qV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[726])))
	dW = Fn11832(m, b+120, b+608, qT, qU, qV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[727]))) = dW
	if dW == 0 {
		goto a
	}
	bx = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qW
	qX = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[728])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qX
	qY = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[215])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[391])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[729])))
	dX = Fn11832(m, b+116, b+608, qY, qZ, q0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[730]))) = dX
	if dX == 0 {
		goto a
	}
	by = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = q1
	q2 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[731])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q2
	q3 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[215])))
	q4 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[697])))
	q5 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[732])))
	dY = Fn11832(m, b+112, b+608, q3, q4, q5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[733]))) = dY
	if dY == 0 {
		goto a
	}
	bz = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = q6
	q7 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[734])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q7
	q8 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[215])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[588])))
	ra = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[589])))
	dZ = Fn11832(m, b+108, b+608, q8, q9, ra, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[735]))) = dZ
	if dZ == 0 {
		goto a
	}
	av = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rb
	rc = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rc
	rd = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[736])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rd
	re = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[215])))
	rf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[511])))
	rg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[737])))
	d0 = Fn11832(m, b+104, b+608, re, rf, rg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[738]))) = d0
	if d0 == 0 {
		goto a
	}
	S = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rh
	ri = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ri
	d1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = d1
	rj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[739])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[215])))
	rl = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[529])))
	rm = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[740])))
	d2 = Fn11832(m, b+100, b+608, rk, rl, rm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[741]))) = d2
	if d2 == 0 {
		goto a
	}
	aw = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rn
	ro = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[742])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rp
	rq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[215])))
	rr = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[533])))
	rs = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[743])))
	d3 = Fn11832(m, b+96, b+608, rq, rr, rs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[744]))) = d3
	if d3 == 0 {
		goto a
	}
	bA = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rt
	ru = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[745])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ru
	rv = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[215])))
	rw = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[746])))
	rx = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[747])))
	d4 = Fn11832(m, b+92, b+608, rv, rw, rx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[748]))) = d4
	if d4 == 0 {
		goto a
	}
	T = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rz
	bT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bT
	rA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[749])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rA
	rB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[215])))
	rC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[537])))
	rD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[750])))
	d5 = Fn11832(m, b+88, b+608, rB, rC, rD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[751]))) = d5
	if d5 == 0 {
		goto a
	}
	ax = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rE
	rF = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rF
	rG = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[752])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rG
	rH = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[215])))
	rI = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[541])))
	rJ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[753])))
	d6 = Fn11832(m, b+84, b+608, rH, rI, rJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[754]))) = d6
	if d6 == 0 {
		goto a
	}
	ay = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rK
	rL = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rL
	rM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[755])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rM
	rN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[215])))
	rO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[545])))
	rP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[756])))
	d7 = Fn11832(m, b+80, b+608, rN, rO, rP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[757]))) = d7
	if d7 == 0 {
		goto a
	}
	az = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rQ
	rR = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[705])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rR
	rS = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[758])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rS
	rT = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[215])))
	rU = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[549])))
	rV = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[756])))
	d8 = Fn11832(m, b+76, b+608, rT, rU, rV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[759]))) = d8
	if d8 == 0 {
		goto a
	}
	bB = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rW
	rX = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[760])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rX
	rY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[215])))
	rZ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[705])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[761])))
	d9 = Fn11832(m, b+72, b+608, rY, rZ, r0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[762]))) = d9
	if d9 == 0 {
		goto a
	}
	bC = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[763])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[215])))
	r4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[764])))
	r5 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[765])))
	ea = Fn11832(m, b+68, b+608, r3, r4, r5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[766]))) = ea
	if ea == 0 {
		goto a
	}
	bD = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = r6
	r7 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[767])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[215])))
	r9 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[768])))
	sa = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[769])))
	eb = Fn11832(m, b+64, b+608, r8, r9, sa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[770]))) = eb
	if eb == 0 {
		goto a
	}
	E = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = sc
	sd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = sd
	se = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = se
	sf = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[771])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[215])))
	sh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[584])))
	si = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[615])))
	ec = Fn11832(m, b+60, b+608, sg, sh, si, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[772]))) = ec
	if ec == 0 {
		goto a
	}
	bE = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[773])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sk
	sl = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[215])))
	sm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[475])))
	sn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[618])))
	ed = Fn11832(m, b+56, b+608, sl, sm, sn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[774]))) = ed
	if ed == 0 {
		goto a
	}
	bF = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = so
	sp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[775])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[215])))
	sr = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[418])))
	ss = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[776])))
	ee = Fn11832(m, b+52, b+608, sq, sr, ss, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[777]))) = ee
	if ee == 0 {
		goto a
	}
	U = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = st
	su = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = su
	sv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = sv
	sw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[778])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[215])))
	sy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[399])))
	sz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[625])))
	ef = Fn11832(m, b+48, b+608, sx, sy, sz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[779]))) = ef
	if ef == 0 {
		goto a
	}
	V = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sA
	sB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = sB
	sC = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[627])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = sC
	sD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[780])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sD
	sE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[215])))
	sF = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[403])))
	sG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[629])))
	eg = Fn11832(m, b+44, b+608, sE, sF, sG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[781]))) = eg
	if eg == 0 {
		goto a
	}
	bG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[782])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sI
	sJ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[215])))
	sK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[422])))
	sL = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[632])))
	eh = Fn11832(m, b+40, b+608, sJ, sK, sL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[783]))) = eh
	if eh == 0 {
		goto a
	}
	bH = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sM
	sN = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[784])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = sN
	sO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[215])))
	sP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[213])))
	sQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[635])))
	ei = Fn11832(m, b+36, b+608, sO, sP, sQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[785]))) = ei
	if ei == 0 {
		goto a
	}
	bI = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sR
	sS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[786])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = sS
	sT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[215])))
	sU = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[479])))
	sV = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[638])))
	ej = Fn11832(m, b+32, b+608, sT, sU, sV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[787]))) = ej
	if ej == 0 {
		goto a
	}
	bJ = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sW
	sX = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[788])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = sX
	sY = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[215])))
	sZ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[483])))
	s0 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[638])))
	ek = Fn11832(m, b+28, b+608, sY, sZ, s0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[789]))) = ek
	if ek == 0 {
		goto a
	}
	bK = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[790])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[215])))
	s4 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[486])))
	s5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[638])))
	el = Fn11832(m, b+24, b+608, s3, s4, s5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[791]))) = el
	if el == 0 {
		goto a
	}
	bL = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = s6
	s7 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[792])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s7
	s8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[215])))
	s9 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[545])))
	ta = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[645])))
	em = Fn11832(m, b+20, b+608, s8, s9, ta, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[793]))) = em
	if em == 0 {
		goto a
	}
	bM = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = tb
	tc = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[794])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tc
	td = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[215])))
	te = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[549])))
	tf = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[795])))
	en = Fn11832(m, b+16, b+608, td, te, tf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[796]))) = en
	if en == 0 {
		goto a
	}
	p = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = tg
	th = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = th
	ti = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ti
	tj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[613])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[588])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = tl
	tm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[797])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = tm
	tn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	to = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[584])))
	tp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[798])))
	eo = Fn11832(m, b+12, b+608, tn, to, tp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[799]))) = eo
	if eo == 0 {
		goto a
	}
	bN = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[800])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = tr
	ts = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[215])))
	tt = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[746])))
	tu = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[801])))
	ep = Fn11832(m, b+8, b+608, ts, tt, tu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[802]))) = ep
	if ep == 0 {
		goto a
	}
	aA = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[803])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = tv
	tw = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[804])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = tw
	tx = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[805])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tx
	ty = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[215])))
	tz = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[806])))
	tA = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[807])))
	eq = Fn11832(m, b+4, b+608, ty, tz, tA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[808]))) = eq
	if eq == 0 {
		goto a
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < er {
		bO = 0
		goto b
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = es
	bU = 0
	if es == bU {
		ev = bU
		goto c
	}
	bO = bU
b:
	m.G0 = b + 672
	return bO
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bO = ev
	goto b
a:
	et = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < et {
		bO = bW
		goto b
	}
	bV = -1
	eu = et + bV
	*(*int32)(unsafe.Add(a, uint32(c))) = eu
	if eu != 0 {
		bO = bV
		goto b
	}
	ev = bV
	goto c
}
