//go:build !arm64 && !amd64

package p34

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p33"
	"unsafe"
)

func Fn389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn1083(m *base.Module, l0 int32) int32 {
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
	l = Fn945(m, l0, b5, b5)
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
	Fn778(m, nV+58310, aD, nV+2244)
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
	d = Fn770(m, fl, fm, fn)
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
	e5 = Fn960(m, ok)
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
	c5 = Fn781(m, c4)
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
	c7 = Fn781(m, c6)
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
	oB = m.Env.PyErr_Format(m, oA, oy+71074, b+16)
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
	n = Fn945(m, v, b8, b8)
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
	o0 = m.Env.PyErr_Format(m, oZ, oX+71074, b+256)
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
	tp = Fn1032(m)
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
	o = Fn945(m, c, ca, ca)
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
	aU = Fn945(m, c, bo, bo)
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
	px = Fn770(m, bs, gx, gv)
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
	fL = Fn960(m, oV)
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
	bQ = Fn945(m, d, -1, 1)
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
	sh = Fn770(m, aL, cv, cw)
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
	jU = 29034
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jT + jU
	rX = m.G34
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_Format(m, rY, jT+55203, b+240)
	a = m.M
	ed = dF
	goto ad
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gS
	jR = m.G1
	if aG != 0 {
		goto d3
	}
	jS = 29034
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jR + jS
	rU = m.G34
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_Format(m, rV, jR+55203, b+80)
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
	f9 = Fn960(m, pk)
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
	dh = Fn781(m, dg)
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
	pR = m.Env.PyErr_Format(m, pQ, pO+71074, b+96)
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
	gq = Fn781(m, di)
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
	pJ = Fn1032(m)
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
	pE = m.Env.PyErr_Format(m, pD, pB+106052, b+48)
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
	gK = 29034
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gJ + gK
	pF = m.G34
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_Format(m, pG, gJ+55203, b+64)
	a = m.M
	e = dm
	f = aF
	goto a
ev:
	gK = 106588
	goto ew
er:
	gW = 0
	pK = m.T0[dq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	pL = Fn1035(m, pK, 2)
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
	qg = Fn770(m, bx, hr, hq)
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
	rA = Fn770(m, bH, jc, ja)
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
	hk = Fn781(m, dx)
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
	qn = m.Env.PyErr_Format(m, qm, qk+106052, b+208)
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
	hF = 29034
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hE + hF
	qo = m.G34
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.Env.PyErr_Format(m, qp, hE+55203, b+224)
	a = m.M
e9:
	at = 0
	au = c
	av = 1264
	aw = g
	ax = hD
	goto j
fa:
	hF = 106588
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
	qs = Fn1032(m)
	a = m.M
	if qs == dF {
		goto dZ
	}
	ed = dF
	goto ad
fd:
	qt = m.T0[dE].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	qu = Fn1035(m, qt, 2)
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
	h4 = Fn781(m, dG)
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
	S = Fn770(m, bA, ig, ie)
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
	ap = Fn945(m, d, -1, 1)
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
	aq = Fn945(m, d, -2, 1)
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
	dP = Fn781(m, dO)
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
	i5 = Fn781(m, dQ)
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
	rM = Fn1032(m)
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
	rH = m.Env.PyErr_Format(m, rG, rE+106052, b+112)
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
	jp = 29034
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jo + jp
	rI = m.G34
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_Format(m, rJ, jo+55203, b+128)
	a = m.M
	e = dU
	f = aY
	goto a
fQ:
	jp = 106588
	goto fR
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jw
	jD = m.G1
	if aZ != 0 {
		goto fS
	}
	jE = 29034
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jD + jE
	rP = m.G34
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = m.Env.PyErr_Format(m, rQ, jD+55203, b+144)
	a = m.M
	d7 = ct
	goto ag
fL:
	jz = 0
	rN = m.T0[dX].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	rO = Fn1035(m, rN, 2)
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
	jE = 106588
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
	jS = 106588
	goto d4
d0:
	jU = 106588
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
	st = m.Env.PyErr_Format(m, ss, sq+71074, b+32)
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
	d0 = Fn781(m, dZ)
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
	a1 = Fn770(m, bR, kC, kB)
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
	sA = Fn1013(m, d, -1, a1, 1)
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
	ld = Fn781(m, ef)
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
	Fn778(m, cI+58310, a2, cI+2244)
	a = m.M
	Fn938(m, ao, b+276, b+284, b+280)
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
	q = Fn770(m, bW, lN, lM)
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
	lH = Fn781(m, er)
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
	tc = m.Env.PyErr_Format(m, tb, s9+106052, b+160)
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
	l1 = 29034
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lZ + l1
	td = m.G34
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	tf = m.Env.PyErr_Format(m, te, lZ+55203, b+176)
	a = m.M
	cM = ev
	goto D
gF:
	l1 = 106588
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
	ti = Fn1035(m, th, 2)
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
	mR = 29034
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mQ + mR
	tq = m.G34
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.Env.PyErr_Format(m, tr, mQ+55203, b+192)
	a = m.M
	a8 = eE
	a9 = bX
	ba = 0
	bb = aA
	goto f
gH:
	mR = 106588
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
	*(*int32)(unsafe.Add(a, uint32(b))) = nm + 29308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tC
	tD = m.G16
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = m.Env.PyErr_Format(m, tE, nm+28805, b)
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
	tI = Fn770(m, b3, nr, ns)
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
	Fn813(m, b4, eP, eP)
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
func Fn1095(m *base.Module, l0 int32) int32 {
	a := m.M
	var cw, ov, b, fz, fA, fB, ow, dZ, ox, bq, fC, fD, oy, oz, oA, fE int32
	var d0, ah, oB, oC, cx, cy, fF, fG, fH, fI, br, aV, fJ, fK, fL, c int32
	var fM, fN, fO, fP, fQ, d1, bs, oD, fR, oE, oF, oG, oH, oI, fS, fT int32
	var oJ, fU, oK, bt, aW, oL, cz, fV, oM, d2, oN, bu, fW, fX, oO, oP int32
	var oQ, fY, oR, d3, oS, bv, fZ, f0, oT, f1, f2, f3, f4, oU, f5, f6 int32
	var oV, d4, oW, bw, f7, f8, oX, oY, oZ, f9, o0, d5, o1, ai, o2, o3 int32
	var cA, cB, ga, gb, gc, gd, bx, aX, ge, gf, z, gg, gh, cC, gi, gj int32
	var gk, o4, aj, gl, o5, o6, gm, gn, cD, gp, o7, gq, cE, gr, gs, by int32
	var o8, o9, pa, pb, pc, d6, pd, gt, gu, pe, pf, pg, ph, bz, gv, bA int32
	var gw, bB, bC, gx, J, pi, gy, gz, d7, pj, d8, aY, bD, gA, gB, gC int32
	var cF, pk, pl, d9, gD, pm, pn, po, ea, gE, gF, gG, gH, gI, pp, pq int32
	var pr, ps, gJ, gK, gL, gM, gN, gO, bE, bF, bG, pt, gP, pu, gQ, pv int32
	var gR, gS, e, f, pw, px, py, pz, gT, gU, gV, cG, pA, pB, ak, cH int32
	var pC, gW, pD, gX, pE, pF, T, gY, gZ, pG, cI, g0, cJ, pH, pI, al int32
	var g1, pJ, pK, g2, pL, pM, pN, pO, pP, pQ, cK, cL, g3, g4, g5, g6 int32
	var bH, eb, g7, g8, aZ, g9, ha, hb, hc, hd, he, ec, hf, hg, a0, am int32
	var pR, ed, aA, pS, hh, ee, hi, ef, hj, pT, aB, E, K, hk, hl, pU int32
	var eg, pV, bI, hm, hn, pW, pX, pY, ho, eh, hp, an, pZ, p0, cM, cN int32
	var hq, hr, hs, ht, a1, bJ, hu, hv, A, hw, hx, ei, hy, hz, hA, hB int32
	var p1, p2, hC, hD, cO, hE, p3, hF, cP, hG, hH, bK, p4, p5, p6, p7 int32
	var ej, hI, hJ, p8, p9, qa, bL, hK, bM, hL, bN, bO, hM, L, hN, hO int32
	var ek, qb, el, ab, bP, hP, hQ, hR, qc, hS, hT, qd, qe, qf, qg, qh int32
	var hU, hV, hW, hX, hY, hZ, h0, h1, h2, ao, bQ, ap, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, Q, cQ, id, ie, aq, ig, ih, ii, cR, ij int32
	var ik, cS, il, im, cT, in, io, ar, cU, ip, a2, iq, a3, ir, n, ac int32
	var is, qi, em, qj, bR, it, iu, qk, ql, qm, iv, en, aC, qn, iw, qo int32
	var ix, qp, qq, o, iy, iz, qr, qs, qt, qu, iA, qv, iB, eo, iC, ep int32
	var eq, iD, iE, er, iF, qw, bS, iG, es, et, iH, qx, iI, eu, a4, qy int32
	var qz, qA, cV, ev, iJ, ew, iK, qB, iL, ex, iM, qC, iN, bT, ey, qD int32
	var cW, iO, iP, iQ, qE, qF, cX, iR, iS, iT, iU, iV, iW, cY, iX, as int32
	var qG, ez, aD, qH, iY, eA, iZ, eB, i0, qI, aE, F, N, i1, i2, qJ int32
	var eC, qK, bU, i3, i4, qL, qM, qN, eD, eE, eF, at, qO, qP, cZ, c0 int32
	var i5, i6, i7, i8, a5, bV, i9, ja, B, jb, jc, c1, jd, je, jf, qQ int32
	var qR, jg, jh, c2, ji, qS, jj, c3, jk, jl, bW, qT, qU, qV, qW, eG int32
	var jm, jn, qX, qY, qZ, eH, bX, jo, bY, jp, eI, eJ, jq, jr, js, O int32
	var jt, ju, eK, q0, eL, au, bZ, jv, jw, jx, jy, q1, jz, jA, q2, q3 int32
	var q4, q5, q6, jB, jC, aF, aG, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var R, S, c4, jM, jN, jO, jP, jQ, jR, c5, jS, jT, av, eM, jU, a6 int32
	var jV, a7, jW, ad, p, jX, q7, eN, q8, b0, jY, jZ, q9, ra, rb, j0 int32
	var ae, rc, j1, rd, j2, re, rf, v, j3, j4, rg, rh, ri, rj, j5, rk int32
	var j6, eO, j7, eP, eQ, j8, j9, eR, ka, rl, b1, kb, eS, eT, kc, rm int32
	var kd, eU, a8, rn, ro, rp, c6, eV, ke, eW, kf, rq, kg, eX, kh, rr int32
	var ki, b2, eY, rs, c7, kj, kk, rt, ru, c8, kl, km, kn, ko, kp, kq int32
	var c9, kr, da, a9, w, ks, rv, kt, rw, rx, ry, rz, b3, eZ, ku, kv int32
	var rA, kw, rB, rC, rD, rE, rF, kx, rG, ky, rH, b4, kz, rI, kA, db int32
	var kB, kC, b5, aw, kD, rJ, e0, rK, b6, kE, kF, rL, rM, rN, kG, aH int32
	var kH, kI, kJ, kK, kL, rO, rP, rQ, rR, dc, kM, rS, e1, rT, b7, kN int32
	var kO, rU, rV, rW, kP, af, rX, rY, b8, b9, kQ, kR, e2, e3, kS, kT int32
	var ax, dd, aI, de, kU, ca, kV, kW, kX, kY, df, kZ, k0, k1, dg, k2 int32
	var k3, k4, dh, k5, k6, k7, di, k8, k9, la, lb, lc, ld, le, lf, lg int32
	var U, V, dj, lh, li, lj, dk, lk, ll, lm, dl, ln, lo, lp, dm, lq int32
	var lr, ls, lt, lu, lv, lw, cb, cc, W, X, Y, lx, dn, ly, lz, lA int32
	var lB, lC, lD, lE, ba, bb, bc, lF, do, lG, lH, lI, lJ, lK, lL, lM int32
	var lN, lO, d, i, rZ, dp, e4, e5, lP, r0, lQ, lR, lS, r1, r2, r3 int32
	var r4, r5, lT, r6, r7, r8, e6, lU, lV, r9, sa, lW, dq, lX, sb, lY int32
	var sc, sd, se, e7, dr, lZ, l1, sf, sg, sh, si, l2, l3, l4, ds, x int32
	var bd, sj, l5, e8, sk, sl, sm, sn, cd, e9, l6, l7, so, l8, sp, sq int32
	var sr, ss, st, l9, su, ma, sv, ce, mb, sw, mc, be, md, me, fa, fb int32
	var bf, mf, sx, fc, sy, cf, mg, mh, sz, sA, sB, mi, fd, cg, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, sC, fe, sD, dt, mt, mu, sE, sF int32
	var sG, mv, mw, sH, sI, mx, ff, my, bg, ag, fg, mz, mA, aJ, sJ, sK int32
	var sL, du, dv, mB, mC, mD, mE, mF, bh, ch, mG, C, mH, mI, mJ, mK int32
	var mL, mM, ci, mN, sM, sN, mO, mP, dw, mQ, sO, mR, dx, mS, mT, cj int32
	var sP, sQ, sR, sS, fh, mU, mV, sT, sU, sV, ck, mW, cl, mX, cm, cn int32
	var mY, P, mZ, m0, fi, sW, fj, bi, co, m1, m2, m3, fk, sX, m4, m5 int32
	var sY, sZ, s0, m6, s1, s2, m7, m8, m9, na, nb, nc, nd, ne, nf, D int32
	var cp, j, ng, nh, ni, nj, s3, nk, s4, nl, s5, s6, aK, nm, nn, s7 int32
	var s8, no, np, nq, nr, s9, dy, ta, dz, tb, tc, aL, cq, fl, td, te int32
	var ay, tf, ns, tg, nt, th, ti, Z, nu, nv, tj, tk, bj, bk, nw, nx int32
	var fm, fn, ny, nz, dA, aM, dB, cr, tl, tm, bl, nA, nB, fo, tn, nC int32
	var nD, nE, nF, nG, to, tp, aN, cs, fp, tq, tr, az, ts, nH, tt, nI int32
	var tu, tv, aa, nJ, nK, tw, tx, bm, bn, nL, nM, fq, fr, nN, nO, dC int32
	var aO, dD, ct, ty, tz, bo, nP, nQ, fs, tA, nR, nS, nT, nU, nV, nW int32
	var nX, cu, cv, tB, ft, nY, nZ, bp, fu, dE, n0, n1, tC, fv, n2, g int32
	var h, n3, aP, aQ, fw, G, H, I, fx, dF, dG, dH, dI, dJ, dK, dL int32
	var q, r, k, s, t, u, y, l, dM, n4, n5, dN, n6, n7, dO, n8 int32
	var n9, dP, oa, ob, dQ, oc, od, dR, oe, of, og, oh, oi, oj, ok, fy int32
	var dS, dT, dU, dV, dW, dX, ol, om, dY, aR, aS, aT, aU, on, oo, op int32
	var oq, or, os, ot, ou int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pb, pg, pr, pO, p7, qa, qf, qF, qW, qZ, q4, ru, r5, sS, sV, s0
	cw = 0
	ov = m.G0
	b = ov - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cw
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cw
	fz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < fz {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = fz + 1
co:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fA
	fB = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[1])))
	dZ = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[23])))
	ox = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, ow, dZ, ox)
	a = m.M
	if bq == fA {
		goto cp
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fC {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fC + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bq
	ah = bq
cr:
	oB = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	oC = m.G32
	if oB == oC {
		goto cs
	}
	br = ah
	aV = 0
	fJ = -2147483648
	fK = b + 252
ct:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aV
	c = Fn770(m, br, fK, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c
	if aV == fL {
		goto B
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fM {
		goto B
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fN
	if fN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
B:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fP {
		goto aP
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fQ
	if fQ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	if c != 0 {
		goto cu
	}
	d1 = fO
aQ:
	bs = 0
	dF = bs
	dG = d1
	dH = bs
	dI = bs
	dJ = bs
	dK = 1499
	dL = bs
C:
	q = dF
	r = l0
	k = dG
	s = dH
	t = dI
	u = dJ
	y = dK
	l = dL
b:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dM == 0 {
		goto D
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < n4 {
		goto D
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = n5
	if n5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
D:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dN == 0 {
		goto E
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < n6 {
		goto E
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = n7
	if n7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
E:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dO == 0 {
		goto F
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < n8 {
		goto F
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = n9
	if n9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
F:
	dP = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dP == 0 {
		goto G
	}
	oa = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oa {
		goto G
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ob
	if ob != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
G:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dQ == 0 {
		goto H
	}
	oc = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < oc {
		goto H
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = od
	if od != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
H:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dR == 0 {
		goto I
	}
	oe = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < oe {
		goto I
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = of
	if of != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
I:
	if l == 0 {
		goto J
	}
	og = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < og {
		goto J
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = oh
	if oh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if k == 0 {
		goto K
	}
	oi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < oi {
		goto K
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = oj
	if oj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	ok = m.G1
	Fn778(m, ok+8645, y, ok+2244)
	a = m.M
	fy = 0
	if s == fy {
		dY = fy
		aR = q
		aS = r
		aT = t
		aU = u
		goto L
	}
	dS = fy
	dT = q
	dU = r
	dV = s
	dW = t
	dX = u
cv:
	ol = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ol {
		dY = dS
		aR = dT
		aS = dU
		aT = dW
		aU = dX
		goto L
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = om
	if om != 0 {
		dY = dS
		aR = dT
		aS = dU
		aT = dW
		aU = dX
		goto L
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
	dY = dS
	aR = dT
	aS = dU
	aT = dW
	aU = dX
L:
	if aT == 0 {
		goto M
	}
	on = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < on {
		goto M
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = oo
	if oo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
M:
	if aR == 0 {
		goto N
	}
	op = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < op {
		goto N
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = oq
	if oq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
N:
	if aU == 0 {
		goto O
	}
	or = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < or {
		goto O
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = os
	if os != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
O:
	if aS == 0 {
		goto P
	}
	ot = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ot {
		goto P
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ou
	if ou != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
P:
	m.G0 = b + 256
	return dY
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	oD = m.G5
	fR = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < fR {
		goto cw
	}
	oE = m.G5
	*(*int32)(unsafe.Add(a, uint32(oE))) = fR + 1
cw:
	oF = m.G26
	if l0 == oF {
		goto aR
	}
	oG = m.G14
	if l0 == oG {
		goto aR
	}
	oH = m.G5
	if l0 != oH {
		goto cx
	}
aR:
	oI = m.G26
	fU = base.B2i32(l0 == oI)
cy:
	oK = m.G5
	if fU != 0 {
		goto cz
	}
	e = l0
	f = oK
aS:
	pw = m.G26
	if e == pw {
		goto aT
	}
	px = m.G14
	if e == px {
		goto aT
	}
	py = m.G5
	if e != py {
		goto cA
	}
aT:
	pz = m.G26
	gV = base.B2i32(e == pz)
cB:
	if gV != 0 {
		goto cC
	}
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cG
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[2])))
	ak = Fn767(m, pB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ak
	cH = 1504
	if ak == cG {
		aP = cG
		aQ = cH
		goto g
	}
	pC = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[3])))
	pD = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if gX == 0 {
		goto cD
	}
	pE = m.T0[gX].(func(*base.Module, int32, int32) int32)(m, ak, gW)
	a = m.M
	T = pE
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = T
	if T == 0 {
		aP = cG
		aQ = cH
		goto g
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gY {
		goto aU
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gZ
	if gZ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aU:
	pG = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[24])))
	g0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < g0 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = g0 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cI
	cJ = 0
	pH = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[22])))
	al = m.Env.PyObject_VectorcallMethod(m, pI, b+248, int32(-2147483646), cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = al
	Fn744(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cJ
	if al != 0 {
		goto cG
	}
	aP = cJ
	aQ = 1505
g:
	fw = 0
	q = fw
	r = e
	k = aP
	s = c
	t = f
	u = fw
	y = aQ
	l = fw
	goto b
cp:
	fD = m.Env.PyErr_Occurred(m)
	a = m.M
	if fD == 0 {
		goto aV
	}
	oy = m.G20
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = m.Env.PyErr_GivenExceptionMatches(m, fD, oz)
	a = m.M
	if oA != 0 {
		goto cH
	}
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fE
	d1 = fE
	goto aQ
aV:
	d0 = Fn781(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d0
	if d0 != 0 {
		ah = d0
		goto cr
	}
	d1 = 0
	goto aQ
cH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aV
cs:
	cx = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < fF {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = fF + 1
cI:
	fG = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < fG {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = fG + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cy
	fH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fH {
		goto aW
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fI
	if fI != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aW:
	br = cy
	aV = cx
	fJ = 1
	fK = b + 248
	goto ct
c:
	fx = 0
	dF = fx
	dG = G
	dH = c
	dI = H
	dJ = fx
	dK = I
	dL = fx
	goto C
cx:
	fS = 0
	fT = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	oJ = m.G5
	if fS <= fT {
		fU = fT
		goto cy
	}
	G = fS
	H = oJ
	I = 1501
	goto c
cz:
	bt = 0
	aW = Fn945(m, l0, bt, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aW
	oL = m.G5
	cz = 1501
	if aW == bt {
		G = bt
		H = oL
		I = cz
		goto c
	}
	fV = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[1])))
	d2 = *(*int32)(unsafe.Add(a, uint32(fV)+uint32(_consts[25])))
	oN = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bu = m.Env.X_PyDict_GetItem_KnownHash(m, oM, d2, oN)
	a = m.M
	if bu == 0 {
		goto cK
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < fW {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = fW + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bu
	bv = bu
cM:
	fZ = 0
	f0 = m.Env.PySequence_Contains(m, bv, aW)
	a = m.M
	oT = m.G5
	if f0 < fZ {
		G = fZ
		H = oT
		I = cz
		goto c
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < f1 {
		goto aX
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = f2
	if f2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f3 {
		goto aY
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = f4
	if f4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	oU = m.G5
	if f0 == 1 {
		goto cN
	}
	e = l0
	f = oU
	goto aS
cK:
	fX = m.Env.PyErr_Occurred(m)
	a = m.M
	if fX == 0 {
		goto aZ
	}
	oO = m.G20
	oP = *(*int32)(unsafe.Add(a, uint32(oO)))
	oQ = m.Env.PyErr_GivenExceptionMatches(m, fX, oP)
	a = m.M
	if oQ != 0 {
		goto cO
	}
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fY
	oR = m.G5
	G = fY
	H = oR
	I = cz
	goto c
aZ:
	d3 = Fn781(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d3
	oS = m.G5
	if d3 == 0 {
		G = bt
		H = oS
		I = cz
		goto c
	}
	bv = d3
	goto cM
cO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aZ
cN:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = f5
	f6 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[1])))
	d4 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[26])))
	oW = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, oV, d4, oW)
	a = m.M
	if bw == f5 {
		goto cP
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f7 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = f7 + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bw
	ai = bw
cR:
	o2 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	o3 = m.G32
	if o2 == o3 {
		goto cS
	}
	bx = ai
	aX = 0
	ge = b + 252
	gf = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aX
	z = Fn770(m, bx, ge, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = z
	if aX == 0 {
		goto Q
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < gg {
		goto Q
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = gh
	if gh != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
Q:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cC
	gi = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gi {
		goto a0
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = gj
	if gj != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a0:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = gk
	o4 = m.G5
	aj = 1502
	if z == gk {
		G = cC
		H = o4
		I = aj
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	o5 = m.G13
	if gl == o5 {
		goto cU
	}
	o6 = m.G11
	if gl != o6 {
		goto cV
	}
	gm = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if gm != 2 {
		by = gm
		goto a1
	}
	gn = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < gp {
		gq = gn
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = gp + 1
	o7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gq = o7
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < gr {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = gr + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cE
	bB = cE
	bC = cD
a2:
	gx = *(*int32)(unsafe.Add(a, uint32(z)))
	if gx <= 1073741823 {
		goto cY
	}
	bE = b + 236
	bF = bB
	bG = bC
v:
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	pt = m.G5
	gP = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < gP {
		goto a3
	}
	pu = m.G5
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(pu))) = gQ
	if gQ != 0 {
		goto a3
	}
	pv = m.G5
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	gR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gR {
		goto a4
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = gS
	if gS != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	e = bF
	f = bG
	goto aS
cP:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto a5
	}
	oX = m.G20
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_GivenExceptionMatches(m, f8, oY)
	a = m.M
	if oZ != 0 {
		goto cZ
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = f9
	o0 = m.G5
	G = f9
	H = o0
	I = 1502
	goto c
a5:
	d5 = Fn781(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = d5
	o1 = m.G5
	if d5 != 0 {
		ai = d5
		goto cR
	}
	G = 0
	H = o1
	I = 1502
	goto c
cZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a5
cS:
	cA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ga {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = ga + 1
c0:
	gb = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gb {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = gb + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cB
	gc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gc {
		goto a6
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gd
	if gd != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a6:
	bx = cB
	aX = cA
	ge = b + 248
	gf = 2
	goto cT
a7:
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
	bE = gL
	bF = gM
	bG = gN
	goto v
cY:
	gJ = gx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gJ
	gK = b + 236
	if gJ != 0 {
		bE = gK
		bF = bB
		bG = bC
		goto v
	}
	gL = gK
	gM = bB
	gN = bC
	gO = z
	goto a7
cV:
	J = m.Env.PyObject_GetIter(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = J
	pi = m.G5
	if J == 0 {
		G = cC
		H = pi
		I = aj
		goto c
	}
	gy = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gy {
		goto a8
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gz
	if gz != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
a8:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = d7
	pj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(pj)+112))
	aY = m.T0[d8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aY
	if aY == d7 {
		gA = d7
		goto c2
	}
	bD = m.T0[d8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bD
	if bD != 0 {
		goto c3
	}
	gA = 1
c2:
	gB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gB {
		goto a9
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gC
	if gC != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a9:
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cF
	pk = m.G5
	pl = Fn1032(m)
	a = m.M
	if pl == cF {
		goto c4
	}
	d9 = 0
	dF = d9
	dG = cF
	dH = c
	dI = pk
	dJ = d9
	dK = aj
	dL = d9
	goto C
c5:
	bz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bz
	gv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < gv {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = gv + 1
c6:
	bA = *(*int32)(unsafe.Add(a, uint32(z)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bA
	gw = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < gw {
		bB = bA
		bC = bz
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = gw + 1
	bB = bA
	bC = bz
	goto a2
a1:
	if by < 3 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	o8 = m.G1
	o9 = m.G34
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_Format(m, pa, o8+106052, b+176)
	a = m.M
	pc = m.G5
	G = cC
	H = pc
	I = aj
	goto c
cU:
	gs = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if gs == 2 {
		goto c5
	}
	by = gs
	goto a1
c7:
	d6 = 0
	pd = m.G5
	if by < d6 {
		G = d6
		H = pd
		I = aj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = by
	gt = m.G1
	if by == 1 {
		goto c8
	}
	gu = 29034
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gt + gu
	pe = m.G34
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_Format(m, pf, gt+55203, b+192)
	a = m.M
	ph = m.G5
	G = d6
	H = ph
	I = aj
	goto c
c8:
	gu = 106588
	goto c9
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = gA
	gH = m.G1
	if aY != 0 {
		goto da
	}
	gI = 29034
db:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = gH + gI
	pp = m.G34
	pq = *(*int32)(unsafe.Add(a, uint32(pp)))
	pr = m.Env.PyErr_Format(m, pq, gH+55203, b+208)
	a = m.M
	ps = m.G5
	G = cF
	H = ps
	I = aj
	goto c
c3:
	gD = 0
	pm = m.T0[d8].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	pn = Fn1035(m, pm, 2)
	a = m.M
	po = m.G5
	if !(gD <= pn) {
		ea = 0
		dF = ea
		dG = gD
		dH = c
		dI = po
		dJ = ea
		dK = aj
		dL = ea
		goto C
	}
	gE = *(*int32)(unsafe.Add(a, uint32(J)))
	if !(gE <= 1073741823) {
		bE = b + 232
		bF = bD
		bG = aY
		goto v
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gF
	gG = b + 232
	if gF == 0 {
		gL = gG
		gM = bD
		gN = aY
		gO = J
		goto a7
	}
	bE = gG
	bF = bD
	bG = aY
	goto v
da:
	gI = 106588
	goto db
cA:
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if gT <= gU {
		gV = gU
		goto cB
	}
	aP = gT
	aQ = 1503
	goto g
cC:
	a0 = b + 252
	am = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(am)+92))
	ed = pR
dc:
	aA = *(*int32)(unsafe.Add(a, uint32(ed)))
	if aA == 0 {
		goto dd
	}
	pS = m.G5
	if aA != pS {
		goto de
	}
dd:
	hh = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if hh != 0 {
		ed = hh
		goto dc
	}
	ee = 0
	aB = ee
	E = ee
	K = ee
df:
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hk
	hl = m.G1
	pU = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[1])))
	eg = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[27])))
	pV = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, pU, eg, pV)
	a = m.M
	if bI == hk {
		goto dg
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hm {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = hm + 1
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bI
	an = bI
di:
	pZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	p0 = m.G32
	if pZ == p0 {
		goto dj
	}
	a1 = 0
	bJ = an
	hu = a0
	hv = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a1
	A = Fn770(m, bJ, hu, hv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = A
	if a1 == 0 {
		goto R
	}
	hw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hw {
		goto R
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = hx
	if hx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
R:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ei
	hy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hy {
		goto ba
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hz
	if hz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ba:
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hA
	if A == hA {
		Q = ei
		goto d
	}
	hB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	p1 = m.G13
	if hB == p1 {
		goto dl
	}
	p2 = m.G11
	if hB != p2 {
		goto dm
	}
	hC = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if hC != 2 {
		bK = hC
		goto bb
	}
	hD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < hE {
		hF = hD
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = hE + 1
	p3 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hF = p3
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(hF)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hG {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hG + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cP
	bN = cO
	bO = cP
bc:
	hM = *(*int32)(unsafe.Add(a, uint32(A)))
	if hM <= 1073741823 {
		goto dp
	}
	ao = bN
	bQ = b + 236
	ap = bO
w:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h3
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h4 {
		goto bd
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h5
	if h5 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bd:
	h6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = h6
	if E == h6 {
		goto S
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h7 {
		goto S
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h8
	if h8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if aB == 0 {
		goto T
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h9 {
		goto T
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ia
	if ia != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
T:
	if K == 0 {
		d = ao
		i = ap
		goto h
	}
	ib = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ib {
		d = ao
		i = ap
		goto h
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ic
	if ic != 0 {
		d = ao
		i = ap
		goto h
	}
	lN = ao
	lO = ap
dq:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	d = lN
	i = lO
h:
	rZ = m.G5
	if f == rZ {
		goto be
	}
	dp = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = dp
	e4 = 0
	e5 = 1516
	if dp == e4 {
		g = e4
		h = e5
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lP {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = lP + 1
dr:
	r0 = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	*(*int32)(unsafe.Add(a, uint32(r0))) = f
	lQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+56))
	if lR == 0 {
		goto ds
	}
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+8))
	if lS != 0 {
		goto dt
	}
ds:
	r1 = *(*int32)(unsafe.Add(a, uint32(lQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r1
	r2 = m.G1
	r3 = m.G16
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = m.Env.PyErr_Format(m, r4, r2+10588, b+64)
	a = m.M
	g = e4
	h = e5
a:
	n3 = 0
	q = d
	r = i
	k = g
	s = c
	t = f
	u = n3
	y = h
	l = n3
	goto b
cD:
	pF = m.Env.PyObject_GetAttr(m, ak, gW)
	a = m.M
	T = pF
	goto cE
cG:
	g1 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	pJ = m.G33
	if g1 == pJ {
		goto du
	}
	pK = m.G5
	if al != pK {
		g2 = m.G1
		pL = *(*int32)(unsafe.Add(a, uint32(g1)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = g2 + 29308
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = pL
		pM = m.G16
		pN = *(*int32)(unsafe.Add(a, uint32(pM)))
		pO = m.Env.PyErr_Format(m, pN, g2+28805, b)
		a = m.M
		aP = cJ
		aQ = 1505
		goto g
	}
du:
	pP = *(*int32)(unsafe.Add(a, uint32(T)+4))
	pQ = m.G32
	if pP == pQ {
		goto dv
	}
	bH = T
	eb = 0
	g7 = b + 252
	g8 = -2147483647
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = al
	aZ = Fn770(m, bH, g7, g8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aZ
	Fn744(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	g9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < g9 {
		goto bf
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ha
	if ha != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bf:
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < hc {
		goto bg
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = hd
	if hd != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bg:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = he
	if aZ == he {
		aP = hb
		aQ = cH
		goto g
	}
	ec = 0
	Fn813(m, aZ, ec, ec)
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hf {
		goto bh
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hg
	if hg != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	aP = ec
	aQ = cH
	goto g
dv:
	cK = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(T)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < g3 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = g3 + 1
dx:
	g4 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < g4 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = g4 + 1
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cL
	g5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < g5 {
		goto bi
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = g6
	if g6 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bi:
	bH = cL
	eb = cK
	g7 = b + 248
	g8 = 2
	goto dw
de:
	hi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hi {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = hi + 1
dz:
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < hj {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = hj + 1
dA:
	pT = m.Env.PyException_GetTraceback(m, aA)
	a = m.M
	aB = aA
	E = ef
	K = pT
	goto df
j:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if cR == 0 {
		goto U
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ij {
		goto U
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = ik
	if ik != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
U:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if cS == 0 {
		goto V
	}
	il = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < il {
		goto V
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = im
	if im != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
V:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if cT == 0 {
		goto W
	}
	in = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < in {
		goto W
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = io
	if io != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
W:
	ar = *(*int32)(unsafe.Add(a, uint32(am)+88))
	cU = 0
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ar
	if ar != 0 {
		goto dB
	}
	ip = 0
	n = ip
	ac = ip
X:
	is = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[1])))
	em = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[2])))
	qj = *(*int32)(unsafe.Add(a, uint32(em)+12))
	bR = m.Env.X_PyDict_GetItem_KnownHash(m, qi, em, qj)
	a = m.M
	if bR == 0 {
		goto dC
	}
	it = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < it {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = it + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bR
	aC = bR
dE:
	qn = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[3])))
	qo = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(qo)+72))
	if ix == 0 {
		goto dF
	}
	qp = m.T0[ix].(func(*base.Module, int32, int32) int32)(m, aC, iw)
	a = m.M
	o = qp
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = o
	if o == 0 {
		goto bj
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iy {
		goto bk
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iz
	if iz != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	if n == o {
		cW = 1
		goto Y
	}
	qr = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+84))
	if -1 < qs {
		goto Z
	}
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if qt&64 == 0 {
		goto Z
	}
	qu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iA = *(*int32)(unsafe.Add(a, uint32(qu)+84))
	if -1 < iA {
		goto bl
	}
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if qv&64 == 0 {
		goto bl
	}
	iB = 1
	if n == o {
		bS = iB
		goto k
	}
	eo = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if eo == 0 {
		goto dH
	}
	iC = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	if 1 <= iC {
		goto dI
	}
	iG = 0
dJ:
	cW = iG
Y:
	iO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iO {
		goto bm
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iP
	if iP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bm:
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = iQ
	if ar == iQ {
		goto bn
	}
	qE = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	if qE == ac {
		goto bn
	}
	qF = m.Env.PyException_SetTraceback(m, ar, ac)
	a = m.M
bn:
	cX = *(*int32)(unsafe.Add(a, uint32(am)+88))
	*(*int32)(unsafe.Add(a, uint32(am)+88)) = ar
	if cX == 0 {
		goto aa
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < iR {
		goto aa
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = iS
	if iS != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aa:
	if n == 0 {
		goto ab
	}
	iT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iT {
		goto ab
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iU
	if iU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	if ac == 0 {
		goto ac
	}
	iV = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iV {
		goto ac
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iW
	if iW != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cY
	if cW != 0 {
		goto dK
	}
	ba = cY
	bb = 1507
	bc = 0
l:
	lF = *(*int32)(unsafe.Add(a, uint32(am)+92))
	do = *(*int32)(unsafe.Add(a, uint32(lF)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = aB
	if do == 0 {
		goto ad
	}
	lG = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lG {
		goto ad
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lH
	if lH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ad:
	if E == 0 {
		goto ae
	}
	lI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lI {
		goto ae
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lJ
	if lJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	lK = 0
	if K == lK {
		goto af
	}
	lL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lL {
		goto af
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lM
	if lM != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
af:
	q = 0
	r = e
	k = ba
	s = c
	t = f
	u = lK
	y = bb
	l = bc
	goto b
m:
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ig
	if aq == ig {
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ih {
		goto j
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ii
	if ii != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto j
d:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cQ == 0 {
		aq = Q
		goto m
	}
	id = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < id {
		aq = Q
		goto m
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ie
	if ie != 0 {
		aq = Q
		goto m
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	aq = Q
	goto m
dg:
	hn = m.Env.PyErr_Occurred(m)
	a = m.M
	if hn == 0 {
		goto bo
	}
	pW = m.G20
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_GivenExceptionMatches(m, hn, pX)
	a = m.M
	if pY != 0 {
		goto dL
	}
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ho
	Q = ho
	goto d
bo:
	eh = Fn781(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = eh
	hp = 0
	if eh == hp {
		Q = hp
		goto d
	}
	an = eh
	goto di
dL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
dj:
	cM = *(*int32)(unsafe.Add(a, uint32(an)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(an)+8))
	hq = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < hq {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = hq + 1
dM:
	hr = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < hr {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = hr + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cN
	hs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hs {
		goto bp
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ht
	if ht != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bp:
	a1 = cM
	bJ = cN
	hu = b + 248
	hv = 2
	goto dk
bq:
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
	ao = hZ
	bQ = h0
	ap = h2
	goto w
dp:
	hX = hM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hX
	hY = b + 236
	if hX != 0 {
		ao = bN
		bQ = hY
		ap = bO
		goto w
	}
	hZ = bN
	h0 = hY
	h1 = A
	h2 = bO
	goto bq
dm:
	L = m.Env.PyObject_GetIter(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = L
	if L != 0 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	goto j
dP:
	bL = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bL
	hK = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hK {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hK + 1
dQ:
	bM = *(*int32)(unsafe.Add(a, uint32(A)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bM
	hL = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hL {
		bN = bL
		bO = bM
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = hL + 1
	bN = bL
	bO = bM
	goto bc
bb:
	if bK < 3 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	p4 = m.G1
	p5 = m.G34
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_Format(m, p6, p4+106052, b+128)
	a = m.M
	Q = ei
	goto d
dl:
	hH = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if hH == 2 {
		goto dP
	}
	bK = hH
	goto bb
dR:
	ej = 0
	if bK < ej {
		Q = ej
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bK
	hI = m.G1
	if bK == 1 {
		goto dS
	}
	hJ = 29034
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hI + hJ
	p8 = m.G34
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)))
	qa = m.Env.PyErr_Format(m, p9, hI+55203, b+144)
	a = m.M
	Q = ej
	goto d
dS:
	hJ = 106588
	goto dT
dO:
	hN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hN {
		goto br
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hO
	if hO != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
br:
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ek
	qb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	el = *(*int32)(unsafe.Add(a, uint32(qb)+112))
	ab = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ab
	if ab == ek {
		hP = ek
		goto dU
	}
	bP = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bP
	if bP != 0 {
		goto dV
	}
	hP = 1
dU:
	hQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hQ {
		goto bs
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hR
	if hR != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	qc = Fn1032(m)
	a = m.M
	if qc != 0 {
		aq = ab
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hP
	hS = m.G1
	if ab != 0 {
		goto dW
	}
	hT = 29034
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hS + hT
	qd = m.G34
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_Format(m, qe, hS+55203, b+160)
	a = m.M
	Q = ab
	goto d
dV:
	qg = m.T0[el].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	qh = Fn1035(m, qg, 2)
	a = m.M
	if qh < 0 {
		Q = ab
		goto d
	}
	hU = *(*int32)(unsafe.Add(a, uint32(L)))
	if hU <= 1073741823 {
		goto dY
	}
	ao = ab
	bQ = b + 244
	ap = bP
	goto w
dW:
	hT = 106588
	goto dX
dY:
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hV
	hW = b + 244
	if hV == 0 {
		hZ = ab
		h0 = hW
		h1 = L
		h2 = bP
		goto bq
	}
	ao = ab
	bQ = hW
	ap = bP
	goto w
dB:
	a2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a2
	iq = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < iq {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = iq + 1
dZ:
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = a3
	if a3 == 0 {
		n = a2
		ac = 0
		goto X
	}
	ir = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ir {
		n = a2
		ac = a3
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ir + 1
	n = a2
	ac = a3
	goto X
bt:
	ba = lE
	bb = 1508
	bc = 0
	goto l
bj:
	lE = 0
	goto bt
dC:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto bu
	}
	qk = m.G20
	ql = *(*int32)(unsafe.Add(a, uint32(qk)))
	qm = m.Env.PyErr_GivenExceptionMatches(m, iu, ql)
	a = m.M
	if qm != 0 {
		goto d0
	}
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iv
	lE = iv
	goto bt
bu:
	en = Fn781(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = en
	if en == 0 {
		goto bj
	}
	aC = en
	goto dE
d0:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
dF:
	qq = m.Env.PyObject_GetAttr(m, aC, iw)
	a = m.M
	o = qq
	goto dG
Z:
	qD = m.Env.PyErr_GivenExceptionMatches(m, n, o)
	a = m.M
	cW = qD
	goto Y
bl:
	if iA&67108864 == 0 {
		goto Z
	}
	es = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if 1 <= es {
		goto d1
	}
	ey = 0
bv:
	cW = ey
	goto Y
k:
	iG = bS
	goto dJ
dH:
	er = n
d2:
	if er == 0 {
		goto d3
	}
	iF = *(*int32)(unsafe.Add(a, uint32(er)+128))
	if iF != o {
		er = iF
		goto d2
	}
	bS = iB
	goto k
dI:
	ep = eo + 16
	eq = iC + -1
d4:
	iD = *(*int32)(unsafe.Add(a, uint32(ep)))
	iE = base.B2i32(iD == o)
	if iD == o {
		bS = iE
		goto k
	}
	if eq != 0 {
		ep = ep + 4
		eq = eq + -1
		goto d4
	}
	bS = iE
	goto k
d3:
	qw = m.G23
	bS = base.B2i32(o == qw)
	goto k
d1:
	et = o + 16
	iH = es
d5:
	qx = *(*int32)(unsafe.Add(a, uint32(et)))
	if n == qx {
		goto d6
	}
	iI = iH + -1
	if iI != 0 {
		et = et + 4
		iH = iI
		goto d5
	}
	eu = 0
d7:
	a4 = *(*int32)(unsafe.Add(a, uint32(o+16+eu<<2)))
	qy = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+84))
	if -1 < qz {
		goto n
	}
	qA = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if qA&64 == 0 {
		goto n
	}
	cV = 1
	if n == a4 {
		bT = cV
		goto o
	}
	ev = *(*int32)(unsafe.Add(a, uint32(n)+172))
	if ev == 0 {
		goto d8
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if iJ < 1 {
		goto n
	}
	ew = ev + 16
	iK = iJ
d9:
	qB = *(*int32)(unsafe.Add(a, uint32(ew)))
	if qB == a4 {
		bT = cV
		goto o
	}
	iL = iK + -1
	if iL == 0 {
		goto n
	}
	ew = ew + 4
	iK = iL
	goto d9
d6:
	ey = 1
	goto bv
o:
	ey = bT
	goto bv
ea:
	bT = 0
	goto o
n:
	iN = eu + 1
	if iN != es {
		eu = iN
		goto d7
	}
	goto ea
d8:
	ex = n
eb:
	if ex == 0 {
		goto ec
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if iM != a4 {
		ex = iM
		goto eb
	}
	bT = cV
	goto o
ec:
	qC = m.G23
	if a4 == qC {
		bT = cV
		goto o
	}
	goto n
dK:
	iX = m.G1
	Fn778(m, iX+8645, 1507, iX+2244)
	a = m.M
	Fn938(m, am, b+240, b+232, b+236)
	a = m.M
	as = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	qG = *(*int32)(unsafe.Add(a, uint32(as)+92))
	ez = qG
ed:
	aD = *(*int32)(unsafe.Add(a, uint32(ez)))
	if aD == 0 {
		goto ee
	}
	qH = m.G5
	if aD != qH {
		goto ef
	}
ee:
	iY = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	if iY != 0 {
		ez = iY
		goto ed
	}
	eA = 0
	aE = eA
	F = eA
	N = eA
eg:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = i1
	i2 = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[1])))
	eC = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[28])))
	qK = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, qJ, eC, qK)
	a = m.M
	if bU == i1 {
		goto eh
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < i3 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = i3 + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bU
	at = bU
ej:
	qO = *(*int32)(unsafe.Add(a, uint32(at)+4))
	qP = m.G32
	if qO == qP {
		goto ek
	}
	a5 = 0
	bV = at
	i9 = a0
	ja = -2147483647
el:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = a5
	B = Fn770(m, bV, i9, ja)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = B
	if a5 == 0 {
		goto ag
	}
	jb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jb {
		goto ag
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jc
	if jc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ag:
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c1
	jd = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < jd {
		goto bw
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = je
	if je != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bw:
	if B == 0 {
		eH = c1
		goto ah
	}
	jf = *(*int32)(unsafe.Add(a, uint32(B)+4))
	qQ = m.G13
	if jf == qQ {
		goto em
	}
	qR = m.G11
	if jf != qR {
		goto en
	}
	jg = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jg != 2 {
		bW = jg
		goto bx
	}
	jh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ji {
		jj = jh
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ji + 1
	qS = *(*int32)(unsafe.Add(a, uint32(B)+12))
	jj = qS
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(jj)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jk {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = jk + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c3
	eI = c2
	eJ = c3
by:
	jq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jq {
		goto bz
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jr
	if jr != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	aF = eI
	aG = eJ
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jD {
		goto bA
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jE
	if jE != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bA:
	jF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jF
	if F == jF {
		goto aj
	}
	jG = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jG {
		goto aj
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jH
	if jH != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aj:
	if aE == 0 {
		goto ak
	}
	jI = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jI {
		goto ak
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jJ
	if jJ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ak:
	if N == 0 {
		U = aF
		V = aG
		goto i
	}
	jK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jK {
		U = aF
		V = aG
		goto i
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jL
	if jL == 0 {
		lf = aF
		lg = aG
		goto bB
	}
	U = aF
	V = aG
i:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if dj == 0 {
		goto al
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lh {
		goto al
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = li
	if li != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
al:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = lj
	dk = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dk == lj {
		goto am
	}
	lk = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lk {
		goto am
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = ll
	if ll != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
am:
	lm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lm
	dl = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if dl == lm {
		goto an
	}
	ln = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < ln {
		goto an
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lo
	if lo != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
an:
	lp = *(*int32)(unsafe.Add(a, uint32(am)+92))
	dm = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = aB
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = lq
	if dm == lq {
		goto ao
	}
	lr = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lr {
		goto ao
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ls
	if ls != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
ao:
	if E == 0 {
		goto ap
	}
	lt = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < lt {
		goto ap
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = lu
	if lu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ap:
	if K == 0 {
		d = U
		i = V
		goto h
	}
	lv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < lv {
		d = U
		i = V
		goto h
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lw
	if lw == 0 {
		lN = U
		lO = V
		goto dq
	}
	d = U
	i = V
	goto h
ef:
	iZ = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iZ {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = iZ + 1
eq:
	eB = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < i0 {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = i0 + 1
er:
	qI = m.Env.PyException_GetTraceback(m, aD)
	a = m.M
	aE = aD
	F = eB
	N = qI
	goto eg
f:
	lx = *(*int32)(unsafe.Add(a, uint32(as)+92))
	dn = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(lx))) = aE
	if dn == 0 {
		goto aq
	}
	ly = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ly {
		goto aq
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lz
	if lz != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aq:
	if F == 0 {
		goto ar
	}
	lA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lA {
		goto ar
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lB
	if lB != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ar:
	if N == 0 {
		ba = W
		bb = X
		bc = Y
		goto l
	}
	lC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lC {
		ba = W
		bb = X
		bc = Y
		goto l
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lD
	if lD != 0 {
		ba = W
		bb = X
		bc = Y
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	ba = W
	bb = X
	bc = Y
	goto l
p:
	W = cb
	X = cc
	Y = 0
	goto f
bC:
	cb = 0
	cc = 1511
	goto p
as:
	cb = 0
	cc = 1514
	goto p
bB:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	U = lf
	V = lg
	goto i
e:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if c4 == 0 {
		goto at
	}
	jM = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jM {
		goto at
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jN
	if jN != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
at:
	if R == 0 {
		goto au
	}
	jO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jO {
		goto au
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jP
	if jP != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	if S == 0 {
		goto av
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jQ {
		goto av
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jR
	if jR != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if c5 == 0 {
		goto aw
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < jS {
		goto aw
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = jT
	if jT != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aw:
	av = *(*int32)(unsafe.Add(a, uint32(as)+88))
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = av
	if av != 0 {
		goto es
	}
	jU = 0
	ad = jU
	p = jU
ax:
	jX = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	eN = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[2])))
	q8 = *(*int32)(unsafe.Add(a, uint32(eN)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, q7, eN, q8)
	a = m.M
	if b0 == 0 {
		goto et
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jY {
		ae = b0
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = jY + 1
	ae = b0
bD:
	rc = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[3])))
	rd = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if j2 == 0 {
		goto eu
	}
	re = m.T0[j2].(func(*base.Module, int32, int32) int32)(m, ae, j1)
	a = m.M
	v = re
ev:
	if v != 0 {
		goto ew
	}
	W = 0
	X = 1511
	Y = ae
	goto f
eh:
	i4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i4 == 0 {
		goto bE
	}
	qL = m.G20
	qM = *(*int32)(unsafe.Add(a, uint32(qL)))
	qN = m.Env.PyErr_GivenExceptionMatches(m, i4, qM)
	a = m.M
	if qN != 0 {
		goto ex
	}
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eD
	R = eD
	S = eD
	goto e
bE:
	eE = Fn781(m, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = eE
	eF = 0
	if eE == eF {
		R = eF
		S = eF
		goto e
	}
	at = eE
	goto ej
ex:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
ek:
	cZ = *(*int32)(unsafe.Add(a, uint32(at)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	i5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < i5 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = i5 + 1
ey:
	i6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < i6 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = i6 + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c0
	i7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i7 {
		goto bF
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = i8
	if i8 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bF:
	a5 = cZ
	bV = c0
	i9 = b + 248
	ja = 2
	goto el
en:
	js = 0
	O = m.Env.PyObject_GetIter(m, B)
	a = m.M
	if O == js {
		R = c1
		S = js
		goto e
	}
	jt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jt {
		goto bG
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ju
	if ju != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bG:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eK
	q0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eL = *(*int32)(unsafe.Add(a, uint32(q0)+112))
	au = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	if au == eK {
		jv = eK
		goto eA
	}
	bZ = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bZ
	if bZ != 0 {
		goto eB
	}
	jv = 1
eA:
	jw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jw {
		goto bH
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jx
	if jx != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bH:
	jy = 0
	q1 = Fn1032(m)
	a = m.M
	if q1 != 0 {
		R = au
		S = jy
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = jv
	jz = m.G1
	if au != 0 {
		goto eC
	}
	jA = 29034
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = jz + jA
	q2 = m.G34
	q3 = *(*int32)(unsafe.Add(a, uint32(q2)))
	q4 = m.Env.PyErr_Format(m, q3, jz+55203, b+112)
	a = m.M
	R = au
	S = jy
	goto e
eE:
	bX = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = bX
	jo = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < jo {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = jo + 1
eF:
	bY = *(*int32)(unsafe.Add(a, uint32(B)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bY
	jp = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jp {
		eI = bX
		eJ = bY
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = jp + 1
	eI = bX
	eJ = bY
	goto by
ah:
	R = eH
	S = 0
	goto e
bx:
	if bW < 3 {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	qT = m.G1
	qU = m.G34
	qV = *(*int32)(unsafe.Add(a, uint32(qU)))
	qW = m.Env.PyErr_Format(m, qV, qT+106052, b+80)
	a = m.M
	R = c1
	S = 0
	goto e
em:
	jl = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if jl == 2 {
		goto eE
	}
	bW = jl
	goto bx
eG:
	eG = 0
	if bW < eG {
		eH = eG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bW
	jm = m.G1
	if bW == 1 {
		goto eH
	}
	jn = 29034
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jm + jn
	qX = m.G34
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, jm+55203, b+96)
	a = m.M
	eH = eG
	goto ah
eH:
	jn = 106588
	goto eI
eB:
	q5 = m.T0[eL].(func(*base.Module, int32) int32)(m, O)
	a = m.M
	q6 = Fn1035(m, q5, 2)
	a = m.M
	if 0 <= q6 {
		goto eJ
	}
	R = au
	S = O
	goto e
eC:
	jA = 106588
	goto eD
eJ:
	jB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jB {
		aF = au
		aG = bZ
		goto ai
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jC
	if jC != 0 {
		aF = au
		aG = bZ
		goto ai
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	aF = au
	aG = bZ
	goto ai
es:
	a6 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = a6
	jV = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jV {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = jV + 1
eK:
	a7 = *(*int32)(unsafe.Add(a, uint32(av)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = a7
	if a7 == 0 {
		ad = 0
		p = a6
		goto ax
	}
	jW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < jW {
		ad = a7
		p = a6
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = jW + 1
	ad = a7
	p = a6
	goto ax
et:
	jZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jZ == 0 {
		goto eL
	}
	q9 = m.G20
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	rb = m.Env.PyErr_GivenExceptionMatches(m, jZ, ra)
	a = m.M
	if rb == 0 {
		goto bC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eL:
	j0 = Fn781(m, eN)
	a = m.M
	if j0 == 0 {
		goto bC
	}
	ae = j0
	goto bD
eu:
	rf = m.Env.PyObject_GetAttr(m, ae, j1)
	a = m.M
	v = rf
	goto ev
ew:
	j3 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < j3 {
		goto bI
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = j4
	if j4 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bI:
	if p == v {
		c7 = 1
		goto ay
	}
	rg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	rh = *(*int32)(unsafe.Add(a, uint32(rg)+84))
	if -1 < rh {
		goto az
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if ri&64 == 0 {
		goto az
	}
	rj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j5 = *(*int32)(unsafe.Add(a, uint32(rj)+84))
	if -1 < j5 {
		goto bJ
	}
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(v)+87)))
	if rk&64 == 0 {
		goto bJ
	}
	j6 = 1
	if p == v {
		b1 = j6
		goto q
	}
	eO = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if eO == 0 {
		goto eM
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	if 1 <= j7 {
		goto eN
	}
	kb = 0
eO:
	c7 = kb
ay:
	kj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kj {
		goto bK
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kk
	if kk != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bK:
	if av == 0 {
		goto bL
	}
	rt = *(*int32)(unsafe.Add(a, uint32(av)+20))
	if rt == ad {
		goto bL
	}
	ru = m.Env.PyException_SetTraceback(m, av, ad)
	a = m.M
bL:
	c8 = *(*int32)(unsafe.Add(a, uint32(as)+88))
	*(*int32)(unsafe.Add(a, uint32(as)+88)) = av
	if c8 == 0 {
		goto aA
	}
	kl = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kl {
		goto aA
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = km
	if km != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aA:
	if p == 0 {
		goto aB
	}
	kn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kn {
		goto aB
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ko
	if ko != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aB:
	if ad == 0 {
		goto aC
	}
	kp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kp {
		goto aC
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kq
	if kq != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aC:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c9
	if c7 != 0 {
		goto eP
	}
	cb = c9
	cc = 1510
	goto p
az:
	rs = m.Env.PyErr_GivenExceptionMatches(m, p, v)
	a = m.M
	c7 = rs
	goto ay
bJ:
	if j5&67108864 == 0 {
		goto az
	}
	eS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if 1 <= eS {
		goto eQ
	}
	eY = 0
bM:
	c7 = eY
	goto ay
q:
	kb = b1
	goto eO
eM:
	eR = p
eR:
	if eR == 0 {
		goto eS
	}
	ka = *(*int32)(unsafe.Add(a, uint32(eR)+128))
	if ka != v {
		eR = ka
		goto eR
	}
	b1 = j6
	goto q
eN:
	eP = eO + 16
	eQ = j7 + -1
eT:
	j8 = *(*int32)(unsafe.Add(a, uint32(eP)))
	j9 = base.B2i32(j8 == v)
	if j8 == v {
		b1 = j9
		goto q
	}
	if eQ != 0 {
		eP = eP + 4
		eQ = eQ + -1
		goto eT
	}
	b1 = j9
	goto q
eS:
	rl = m.G23
	b1 = base.B2i32(v == rl)
	goto q
eQ:
	eT = v + 16
	kc = eS
eU:
	rm = *(*int32)(unsafe.Add(a, uint32(eT)))
	if p == rm {
		goto eV
	}
	kd = kc + -1
	if kd != 0 {
		eT = eT + 4
		kc = kd
		goto eU
	}
	eU = 0
eW:
	a8 = *(*int32)(unsafe.Add(a, uint32(v+16+eU<<2)))
	rn = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+84))
	if -1 < ro {
		goto r
	}
	rp = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if rp&64 == 0 {
		goto r
	}
	c6 = 1
	if p == a8 {
		b2 = c6
		goto s
	}
	eV = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if eV == 0 {
		goto eX
	}
	ke = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	if ke < 1 {
		goto r
	}
	eW = eV + 16
	kf = ke
eY:
	rq = *(*int32)(unsafe.Add(a, uint32(eW)))
	if rq == a8 {
		b2 = c6
		goto s
	}
	kg = kf + -1
	if kg == 0 {
		goto r
	}
	eW = eW + 4
	kf = kg
	goto eY
eV:
	eY = 1
	goto bM
s:
	eY = b2
	goto bM
eZ:
	b2 = 0
	goto s
r:
	ki = eU + 1
	if ki != eS {
		eU = ki
		goto eW
	}
	goto eZ
eX:
	eX = p
e0:
	if eX == 0 {
		goto e1
	}
	kh = *(*int32)(unsafe.Add(a, uint32(eX)+128))
	if kh != a8 {
		eX = kh
		goto e0
	}
	b2 = c6
	goto s
e1:
	rr = m.G23
	if a8 == rr {
		b2 = c6
		goto s
	}
	goto r
eP:
	kr = m.G1
	Fn778(m, kr+8645, 1510, kr+2244)
	a = m.M
	Fn938(m, as, b+224, b+244, b+228)
	a = m.M
	da = 0
	a9 = 1512
	w = Fn945(m, e, da, da)
	a = m.M
	if w == da {
		cb = da
		cc = a9
		goto p
	}
	ks = 0
	rv = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[29])))
	if w == kt {
		db = ks
		goto aD
	}
	rw = m.G5
	if w == rw {
		goto bN
	}
	rx = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ry = m.G33
	if rx != ry {
		goto e2
	}
	rz = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if rz != 1 {
		goto bN
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eZ = b3 & 32
	ku = int32(uint32(b3)>>2) & 7
	if ku == 1 {
		goto e3
	}
	if ku != 2 {
		goto e4
	}
	if eZ == 0 {
		goto e5
	}
	if b3&64 != 0 {
		goto e6
	}
	kv = 28
e7:
	rA = int32(*(*uint16)(unsafe.Add(a, uint32(w+kv))))
	b4 = rA
x:
	if b4 == 92 {
		db = ks
		goto aD
	}
bN:
	db = 1
aD:
	kB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kB {
		goto bO
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kC
	if kC != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bO:
	if db == 0 {
		goto bP
	}
	b5 = 0
	aw = Fn945(m, e, b5, b5)
	a = m.M
	if aw != 0 {
		goto e8
	}
	W = 0
	X = a9
	Y = b5
	goto f
e2:
	kz = 0
	rI = m.Env.PyObject_RichCompare(m, w, kt, int32(3))
	a = m.M
	kA = Fn960(m, rI)
	a = m.M
	if kz <= kA {
		db = kA
		goto aD
	}
	W = w
	X = a9
	Y = kz
	goto f
e4:
	if eZ == 0 {
		goto e9
	}
	if b3&64 != 0 {
		goto fa
	}
	kx = 28
fb:
	ky = w + kx
fc:
	rH = *(*int32)(unsafe.Add(a, uint32(ky)))
	b4 = rH
	goto x
e5:
	rE = *(*int32)(unsafe.Add(a, uint32(w)+28))
	rF = int32(*(*uint16)(unsafe.Add(a, uint32(rE))))
	b4 = rF
	goto x
e3:
	if eZ == 0 {
		goto fd
	}
	if b3&64 != 0 {
		goto fe
	}
	kw = 28
ff:
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(w+kw))))
	b4 = rB
	goto x
e6:
	kv = 20
	goto e7
fd:
	rC = *(*int32)(unsafe.Add(a, uint32(w)+28))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(rC))))
	b4 = rD
	goto x
fe:
	kw = 20
	goto ff
e9:
	rG = *(*int32)(unsafe.Add(a, uint32(w)+28))
	ky = rG
	goto fc
fa:
	kx = 20
	goto fb
bP:
	kM = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[1])))
	e1 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[30])))
	rT = *(*int32)(unsafe.Add(a, uint32(e1)+12))
	b7 = m.Env.X_PyDict_GetItem_KnownHash(m, rS, e1, rT)
	a = m.M
	if b7 == 0 {
		goto fg
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < kN {
		af = b7
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = kN + 1
	af = b7
bQ:
	rX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	rY = m.G32
	if rX == rY {
		goto fh
	}
	ax = 0
	dd = -2147483648
	aI = af
	de = a0
aE:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ax
	ca = Fn770(m, aI, de, dd)
	a = m.M
	if ax == kU {
		goto aF
	}
	kV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < kV {
		goto aF
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kW
	if kW != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aF:
	kX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kX {
		goto bR
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kY
	if kY != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bR:
	if ca == 0 {
		goto as
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if df == 0 {
		goto aG
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kZ {
		goto aG
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = k0
	if k0 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aG:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = k1
	dg = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if dg == k1 {
		goto aH
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < k2 {
		goto aH
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = k3
	if k3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aH:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = k4
	dh = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if dh == k4 {
		goto aI
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < k5 {
		goto aI
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = k6
	if k6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
aI:
	k7 = *(*int32)(unsafe.Add(a, uint32(as)+92))
	di = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k7))) = aE
	k8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = k8
	if di == k8 {
		goto aJ
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < k9 {
		goto aJ
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = la
	if la != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
aJ:
	if F == 0 {
		goto aK
	}
	lb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < lb {
		goto aK
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = lc
	if lc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aK:
	if N != 0 {
		goto fi
	}
	U = ca
	V = e
	goto i
e8:
	kD = m.G1
	rJ = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[1])))
	e0 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[31])))
	rK = *(*int32)(unsafe.Add(a, uint32(e0)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, rJ, e0, rK)
	a = m.M
	if b6 == 0 {
		goto fj
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < kE {
		aH = b6
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = kE + 1
	aH = b6
bS:
	kH = m.Env.PySequence_Contains(m, aH, aw)
	a = m.M
	if 0 <= kH {
		goto fk
	}
	W = aw
	X = a9
	Y = aH
	goto f
fj:
	kF = m.Env.PyErr_Occurred(m)
	a = m.M
	if kF == 0 {
		goto fl
	}
	rL = m.G20
	rM = *(*int32)(unsafe.Add(a, uint32(rL)))
	rN = m.Env.PyErr_GivenExceptionMatches(m, kF, rM)
	a = m.M
	if rN == 0 {
		W = aw
		X = a9
		Y = b5
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fl:
	kG = Fn781(m, e0)
	a = m.M
	if kG == 0 {
		W = aw
		X = a9
		Y = b5
		goto f
	}
	aH = kG
	goto bS
fk:
	kI = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kI {
		goto bT
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kJ
	if kJ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bT:
	kK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kK {
		goto bU
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kL
	if kL != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bU:
	if kH != 1 {
		goto bP
	}
	rO = m.Env.PyThreadState_Get(m)
	a = m.M
	rP = *(*int32)(unsafe.Add(a, uint32(b)+224))
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+244))
	rR = *(*int32)(unsafe.Add(a, uint32(b)+228))
	Fn803(m, rO, rP, rQ, rR)
	a = m.M
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dc
	cb = dc
	cc = 1513
	goto p
fg:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto fm
	}
	rU = m.G20
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_GivenExceptionMatches(m, kO, rV)
	a = m.M
	if rW == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fm:
	kP = Fn781(m, e1)
	a = m.M
	if kP == 0 {
		goto as
	}
	af = kP
	goto bQ
fh:
	b8 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < kQ {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = kQ + 1
fn:
	kR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < kR {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = kR + 1
fo:
	e2 = 1
	e3 = b + 248
	kS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < kS {
		ax = b9
		dd = e2
		aI = b8
		de = e3
		goto aE
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kT
	if kT != 0 {
		ax = b9
		dd = e2
		aI = b8
		de = e3
		goto aE
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ax = b9
	dd = e2
	aI = b8
	de = e3
	goto aE
fi:
	ld = *(*int32)(unsafe.Add(a, uint32(N)))
	if !(ld <= 1073741823) {
		U = ca
		V = e
		goto i
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = le
	if le != 0 {
		U = ca
		V = e
		goto i
	}
	lf = ca
	lg = e
	goto bB
be:
	r9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sa = m.G11
	if r9 != sa {
		goto fp
	}
	lW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if lW <= dq {
		goto bV
	}
	if dq <= lW>>1 {
		goto bV
	}
	lX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < lX {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = lX + 1
fq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dq + 1
	sb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(sb+dq<<2))) = d
y:
	sf = m.G26
	if i == sf {
		goto bW
	}
	sg = m.G14
	if i == sg {
		goto bW
	}
	sh = m.G5
	if i != sh {
		goto fr
	}
bW:
	si = m.G26
	l4 = base.B2i32(i == si)
fs:
	if l4 != 0 {
		goto ft
	}
	nZ = 0
fu:
	bp = i
	fu = nZ
fv:
	dE = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dE
	if dE != 0 {
		goto fw
	}
	q = d
	r = bp
	k = 0
	s = c
	t = f
	u = fu
	y = 1527
	l = 0
	goto b
dt:
	lT = 0
	r6 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[32])))
	r8 = m.T0[lS].(func(*base.Module, int32, int32, int32) int32)(m, d, r7, dp)
	a = m.M
	if r8 < lT {
		g = lT
		h = e5
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	lU = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lU {
		goto bX
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lV
	if lV != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	goto be
bY:
	g = n2
	h = 1517
	goto a
fp:
	sd = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c
	e7 = 0
	dr = m.Env.PyObject_VectorcallMethod(m, se, b+248, int32(-2147483646), e7)
	a = m.M
	if dr == e7 {
		n2 = e7
		goto bY
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lZ {
		goto y
	}
	l1 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = l1
	if l1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	goto y
bV:
	lY = 0
	sc = m.Env.PyList_Append(m, c, d)
	a = m.M
	if lY <= sc {
		goto y
	}
	n2 = lY
	goto bY
fr:
	l2 = 0
	l3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if l2 <= l3 {
		l4 = l3
		goto fs
	}
	g = l2
	h = 1518
	goto a
ft:
	ds = 0
	x = Fn945(m, i, ds, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = x
	bd = 1518
	if x == ds {
		g = ds
		h = bd
		goto a
	}
	sj = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[29])))
	if x != l5 {
		goto fx
	}
	be = 1
t:
	md = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < md {
		goto bZ
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = me
	if me != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bZ:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fa
	if be != 0 {
		goto b0
	}
	fb = 0
	bf = Fn945(m, i, fb, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bf
	if bf == fb {
		g = fa
		h = bd
		goto a
	}
	mf = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[1])))
	fc = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[31])))
	sy = *(*int32)(unsafe.Add(a, uint32(fc)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, sx, fc, sy)
	a = m.M
	if cf == 0 {
		goto fy
	}
	mg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < mg {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = mg + 1
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cf
	cg = cf
fA:
	mj = 0
	mk = m.Env.PySequence_Contains(m, cg, bf)
	a = m.M
	if mj <= mk {
		goto fB
	}
	ml = 0
	q = d
	r = i
	k = ml
	s = c
	t = f
	u = mj
	y = bd
	l = ml
	goto b
fx:
	e8 = 0
	sk = m.G5
	if x == sk {
		be = e8
		goto t
	}
	sl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	sm = m.G33
	if sl != sm {
		goto fC
	}
	sn = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if sn != 1 {
		be = e8
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(x)+16))
	e9 = cd & 32
	l6 = int32(uint32(cd)>>2) & 7
	if l6 == 1 {
		goto fD
	}
	if l6 != 2 {
		goto fE
	}
	if e9 == 0 {
		goto fF
	}
	if cd&64 != 0 {
		goto fG
	}
	l7 = 28
fH:
	so = int32(*(*uint16)(unsafe.Add(a, uint32(x+l7))))
	ce = so
z:
	if ce != 92 {
		be = e8
		goto t
	}
	be = 1
	goto t
fC:
	mb = 0
	sw = m.Env.PyObject_RichCompare(m, x, l5, int32(2))
	a = m.M
	mc = Fn960(m, sw)
	a = m.M
	if mc < mb {
		g = mb
		h = bd
		goto a
	}
	be = mc
	goto t
fE:
	if e9 == 0 {
		goto fI
	}
	if cd&64 != 0 {
		goto fJ
	}
	l9 = 28
fK:
	ma = x + l9
fL:
	sv = *(*int32)(unsafe.Add(a, uint32(ma)))
	ce = sv
	goto z
fF:
	ss = *(*int32)(unsafe.Add(a, uint32(x)+28))
	st = int32(*(*uint16)(unsafe.Add(a, uint32(ss))))
	ce = st
	goto z
fD:
	if e9 == 0 {
		goto fM
	}
	if cd&64 != 0 {
		goto fN
	}
	l8 = 28
fO:
	sp = int32(*(*uint8)(unsafe.Add(a, uint32(x+l8))))
	ce = sp
	goto z
fG:
	l7 = 20
	goto fH
fM:
	sq = *(*int32)(unsafe.Add(a, uint32(x)+28))
	sr = int32(*(*uint8)(unsafe.Add(a, uint32(sq))))
	ce = sr
	goto z
fN:
	l8 = 20
	goto fO
fI:
	su = *(*int32)(unsafe.Add(a, uint32(x)+28))
	ma = su
	goto fL
fJ:
	l9 = 20
	goto fK
b0:
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mr
	ms = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[1])))
	fe = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[33])))
	sD = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, sC, fe, sD)
	a = m.M
	if dt == mr {
		goto fP
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < mt {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = mt + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dt
fR:
	sH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sI = m.G33
	if sH != sI {
		goto fS
	}
	mx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mx {
		goto fT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mx + 1
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c
	my = c
fU:
	bg = m.Env.PyNumber_Add(m, my, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bg
	ag = 1519
	if bg != 0 {
		goto fV
	}
	g = 0
	h = ag
	goto a
fy:
	mh = m.Env.PyErr_Occurred(m)
	a = m.M
	if mh == 0 {
		goto b1
	}
	sz = m.G20
	sA = *(*int32)(unsafe.Add(a, uint32(sz)))
	sB = m.Env.PyErr_GivenExceptionMatches(m, mh, sA)
	a = m.M
	if sB != 0 {
		goto fW
	}
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mi
	g = mi
	h = bd
	goto a
b1:
	fd = Fn781(m, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fd
	if fd == 0 {
		g = fa
		h = bd
		goto a
	}
	cg = fd
	goto fA
fW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b1
fB:
	mm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mm {
		goto b2
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mn
	if mn != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
b2:
	mo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < mp {
		goto b3
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = mq
	if mq != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	if mk != 0 {
		nZ = mo
		goto fu
	}
	goto b0
b4:
	g = 0
	h = 1519
	goto a
fP:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto b5
	}
	sE = m.G20
	sF = *(*int32)(unsafe.Add(a, uint32(sE)))
	sG = m.Env.PyErr_GivenExceptionMatches(m, mu, sF)
	a = m.M
	if sG != 0 {
		goto fX
	}
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mv
	g = mv
	h = 1519
	goto a
b5:
	mw = Fn781(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = mw
	if mw == 0 {
		goto b4
	}
	goto fR
fX:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b5
fS:
	ff = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ff
	if ff == 0 {
		goto b4
	}
	my = ff
	goto fU
fV:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+228))
	mz = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < mz {
		goto b6
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = mA
	if mA != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+240))
	sJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	sK = m.G32
	if sJ == sK {
		goto fY
	}
	sL = *(*int32)(unsafe.Add(a, uint32(b)+236))
	mF = -2147483647
	bh = sL
	ch = aJ
	mG = a0
fZ:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bh
	C = Fn770(m, ch, mG, mF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = C
	if bh == 0 {
		goto aL
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mH {
		goto aL
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mI
	if mI != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mJ {
		goto b7
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = mK
	if mK != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	mL = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mL {
		goto b8
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mM
	if mM != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b8:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ci
	if C == ci {
		g = ci
		h = ag
		goto a
	}
	mN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	sM = m.G13
	if mN == sM {
		goto f0
	}
	sN = m.G11
	if mN != sN {
		goto f1
	}
	mO = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if mO != 2 {
		cj = mO
		goto b9
	}
	mP = *(*int32)(unsafe.Add(a, uint32(C)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < mQ {
		mR = mP
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = mQ + 1
	sO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mR = sO
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(mR)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < mS {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = mS + 1
f3:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dx
	cm = dx
	cn = dw
ca:
	mY = *(*int32)(unsafe.Add(a, uint32(C)))
	if mY <= 1073741823 {
		goto f4
	}
	D = cm
	cp = b + 232
	j = cn
A:
	ng = 0
	*(*int32)(unsafe.Add(a, uint32(cp))) = ng
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < nh {
		goto cb
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ni
	if ni != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cb:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nj
	s3 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[17])))
	s4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	nl = *(*int32)(unsafe.Add(a, uint32(s4)+72))
	if nl == nj {
		goto f5
	}
	s5 = m.T0[nl].(func(*base.Module, int32, int32) int32)(m, j, nk)
	a = m.M
	aK = s5
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aK
	nm = 1520
	if aK == 0 {
		ft = nm
		goto aM
	}
	nn = 0
	s7 = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[34])))
	no = Fn959(m, aK, s8)
	a = m.M
	if nn <= no {
		goto f7
	}
	q = d
	r = D
	k = nn
	s = c
	t = f
	u = j
	y = nm
	l = 0
	goto b
fY:
	du = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < mB {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = mB + 1
f8:
	mC = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < mC {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = mC + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dv
	mD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mD {
		goto cc
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mE
	if mE != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cc:
	mF = 2
	bh = du
	ch = dv
	mG = b + 248
	goto fZ
cd:
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
	D = nd
	cp = ne
	j = nf
	goto A
f4:
	na = mY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = na
	nb = b + 232
	if na != 0 {
		D = cm
		cp = nb
		j = cn
		goto A
	}
	nc = C
	nd = cm
	ne = nb
	nf = cn
	goto cd
f1:
	P = m.Env.PyObject_GetIter(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = P
	if P == 0 {
		g = ci
		h = ag
		goto a
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < mZ {
		goto ce
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = m0
	if m0 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ce:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fi
	sW = *(*int32)(unsafe.Add(a, uint32(P)+4))
	fj = *(*int32)(unsafe.Add(a, uint32(sW)+112))
	bi = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bi
	if bi == fi {
		m1 = fi
		goto ga
	}
	co = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	if co != 0 {
		goto gb
	}
	m1 = 1
ga:
	m2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < m2 {
		goto cf
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m3
	if m3 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cf:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fk
	sX = Fn1032(m)
	a = m.M
	if sX != 0 {
		g = fk
		h = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m1
	m4 = m.G1
	if bi != 0 {
		goto gc
	}
	m5 = 29034
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m4 + m5
	sY = m.G34
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)))
	s0 = m.Env.PyErr_Format(m, sZ, m4+55203, b+48)
	a = m.M
	g = fk
	h = ag
	goto a
ge:
	ck = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ck
	mW = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < mW {
		goto gf
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = mW + 1
gf:
	cl = *(*int32)(unsafe.Add(a, uint32(C)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cl
	mX = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < mX {
		cm = cl
		cn = ck
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = mX + 1
	cm = cl
	cn = ck
	goto ca
b9:
	if cj < 3 {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	sP = m.G1
	sQ = m.G34
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)))
	sS = m.Env.PyErr_Format(m, sR, sP+106052, b+16)
	a = m.M
	g = ci
	h = ag
	goto a
f0:
	mT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if mT == 2 {
		goto ge
	}
	cj = mT
	goto b9
gg:
	fh = 0
	if cj < fh {
		g = fh
		h = ag
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cj
	mU = m.G1
	if cj == 1 {
		goto gh
	}
	mV = 29034
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mU + mV
	sT = m.G34
	sU = *(*int32)(unsafe.Add(a, uint32(sT)))
	sV = m.Env.PyErr_Format(m, sU, mU+55203, b+32)
	a = m.M
	g = fh
	h = ag
	goto a
gh:
	mV = 106588
	goto gi
gb:
	m6 = 0
	s1 = m.T0[fj].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	s2 = Fn1035(m, s1, 2)
	a = m.M
	if s2 < m6 {
		g = m6
		h = ag
		goto a
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if m7 <= 1073741823 {
		goto gj
	}
	D = co
	cp = b + 236
	j = bi
	goto A
gc:
	m5 = 106588
	goto gd
gj:
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = m8
	m9 = b + 236
	if m8 == 0 {
		nc = P
		nd = co
		ne = m9
		nf = bi
		goto cd
	}
	D = co
	cp = m9
	j = bi
	goto A
f5:
	s6 = m.Env.PyObject_GetAttr(m, j, nk)
	a = m.M
	aK = s6
	goto f6
aM:
	nY = 0
	q = d
	r = D
	k = nY
	s = c
	t = f
	u = j
	y = ft
	l = nY
	goto b
f7:
	np = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < np {
		goto cg
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = nq
	if nq != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cg:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nr
	s9 = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[8])))
	ta = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(ta)+72))
	if no == nr {
		goto gk
	}
	if dz == 0 {
		goto gl
	}
	tb = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	aL = tb
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aL
	cq = 1521
	if aL == 0 {
		ft = cq
		goto aM
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fl
	td = m.G1
	te = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[2])))
	ay = Fn767(m, te)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ay
	if ay != 0 {
		goto gn
	}
	q = d
	r = D
	k = fl
	s = c
	t = f
	u = j
	y = cq
	l = 0
	goto b
u:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(cu))) = cv
	tB = Fn1013(m, c, cv, j, cv)
	a = m.M
	if cv <= tB {
		bp = D
		fu = j
		goto fv
	}
	q = d
	r = D
	k = cv
	s = c
	t = f
	u = j
	y = 1526
	l = 0
	goto b
ch:
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
	cu = nX
	goto u
gk:
	if dz == 0 {
		goto gp
	}
	to = m.T0[dz].(func(*base.Module, int32, int32) int32)(m, c, dy)
	a = m.M
	aN = to
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aN
	cs = 1524
	if aN == 0 {
		ft = cs
		goto aM
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fp
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[2])))
	az = Fn767(m, tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = az
	if az != 0 {
		goto gr
	}
	q = d
	r = D
	k = fp
	s = c
	t = f
	u = j
	y = cs
	l = 0
	goto b
gl:
	tc = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	aL = tc
	goto gm
gn:
	tf = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[9])))
	tg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(tg)+72))
	if nt == 0 {
		goto gs
	}
	th = m.T0[nt].(func(*base.Module, int32, int32) int32)(m, ay, ns)
	a = m.M
	Z = th
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z
	if Z != 0 {
		goto gu
	}
	q = d
	r = D
	k = fl
	s = c
	t = f
	u = j
	y = cq
	l = 0
	goto b
gs:
	ti = m.Env.PyObject_GetAttr(m, ay, ns)
	a = m.M
	Z = ti
	goto gt
gu:
	nu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nu {
		goto ci
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nv
	if nv != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 0
	tj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	tk = m.G32
	if tj == tk {
		goto gv
	}
	dA = -2147483647
	aM = Z
	dB = a0
	cr = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cr
	tl = m.G1
	tm = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tm
	bl = Fn770(m, aM, dB, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bl
	Fn744(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	nA = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nA {
		goto cj
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nB
	if nB != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
cj:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fo
	if bl != 0 {
		goto gw
	}
	q = d
	r = D
	k = fo
	s = c
	t = f
	u = j
	y = cq
	l = 0
	goto b
gv:
	bj = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	nw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < nw {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = nw + 1
gx:
	nx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < nx {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = nx + 1
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bk
	fm = 2
	fn = b + 248
	ny = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ny {
		dA = fm
		aM = bk
		dB = fn
		cr = bj
		goto aN
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = nz
	if nz != 0 {
		dA = fm
		aM = bk
		dB = fn
		cr = bj
		goto aN
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	dA = fm
	aM = bk
	dB = fn
	cr = bj
	goto aN
gw:
	tn = Fn1023(m, aL, bl)
	a = m.M
	if tn == -1 {
		q = d
		r = D
		k = fo
		s = c
		t = f
		u = j
		y = cq
		l = 0
		goto b
	}
	nC = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nC {
		goto ck
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = nD
	if nD != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	nE = *(*int32)(unsafe.Add(a, uint32(bl)))
	if !(nE <= 1073741823) {
		cu = b + 244
		goto u
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = nF
	nG = b + 244
	if nF == 0 {
		nW = bl
		nX = nG
		goto ch
	}
	cu = nG
	goto u
gp:
	tp = m.Env.PyObject_GetAttr(m, c, dy)
	a = m.M
	aN = tp
	goto gq
gr:
	ts = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[36])))
	tt = *(*int32)(unsafe.Add(a, uint32(az)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(tt)+72))
	if nI == 0 {
		goto gz
	}
	tu = m.T0[nI].(func(*base.Module, int32, int32) int32)(m, az, nH)
	a = m.M
	aa = tu
gA:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = aa
	if aa != 0 {
		goto gB
	}
	q = d
	r = D
	k = fp
	s = c
	t = f
	u = j
	y = cs
	l = 0
	goto b
gz:
	tv = m.Env.PyObject_GetAttr(m, az, nH)
	a = m.M
	aa = tv
	goto gA
gB:
	nJ = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nJ {
		goto cl
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nK
	if nK != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = 0
	tw = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	tx = m.G32
	if tw == tx {
		goto gC
	}
	dC = -2147483647
	aO = aa
	dD = a0
	ct = 0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ct
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tz
	bo = Fn770(m, aO, dD, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bo
	Fn744(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = 0
	nP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < nP {
		goto cm
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = nQ
	if nQ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cm:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = fs
	if bo != 0 {
		goto gD
	}
	q = d
	r = D
	k = fs
	s = c
	t = f
	u = j
	y = cs
	l = 0
	goto b
gC:
	bm = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	nL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nL {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = nL + 1
gE:
	nM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nM {
		goto gF
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = nM + 1
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bn
	fq = 2
	fr = b + 248
	nN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nN {
		dC = fq
		aO = bn
		dD = fr
		ct = bm
		goto aO
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nO
	if nO != 0 {
		dC = fq
		aO = bn
		dD = fr
		ct = bm
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	dC = fq
	aO = bn
	dD = fr
	ct = bm
	goto aO
gD:
	tA = Fn1023(m, aN, bo)
	a = m.M
	if tA == -1 {
		q = d
		r = D
		k = fs
		s = c
		t = f
		u = j
		y = cs
		l = 0
		goto b
	}
	nR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < nR {
		goto cn
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = nS
	if nS != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	nT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if !(nT <= 1073741823) {
		cu = b + 232
		goto u
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nU
	nV = b + 232
	if nU != 0 {
		cu = nV
		goto u
	}
	nW = bo
	nX = nV
	goto ch
fw:
	n0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n0 {
		goto gG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n0 + 1
gG:
	*(*int32)(unsafe.Add(a, uint32(dE)+16)) = c
	n1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < n1 {
		fv = dE
		goto gH
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = n1 + 1
	tC = *(*int32)(unsafe.Add(a, uint32(b)+232))
	fv = tC
gH:
	*(*int32)(unsafe.Add(a, uint32(fv)+20)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 0
	dS = fv
	dT = d
	dU = bp
	dV = c
	dW = f
	dX = fu
	goto cv
}
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
	a := m.M
	var o, ti, b, c, Y, jg, tj, tk, tl, jh, tm, tn, to, tp, tq, tr int32
	var ts, ji, jj, jk, jl, tt, tu, tv, tw, tx, ty, tz, jm, jn, jo, jp int32
	var tA, tB, tC, tD, tE, tF, tG, jq, jr, js, jt, tH, tI, tJ, tK, tL int32
	var tM, tN, ju, jv, jw, jx, tO, tP, tQ, tR, tS, tT, tU, jy, jz, jA int32
	var jB, tV, tW, tX, d, jC, tY, tZ, t0, jD, t1, t2, t3, t4, t5, t6 int32
	var t7, jE, jF, jG, jH, t8, t9, ua, hu, e, g, aq, h, as, gv, i int32
	var aw, jI, ub, hv, uc, eU, jJ, jK, ud, ue, uf, jL, ax, hw, hx, bo int32
	var ay, ug, uh, ui, jM, uj, jN, jO, jP, jQ, hy, aT, eV, ak, uk, ul int32
	var um, jR, jS, jT, az, un, hz, gw, jU, bp, eW, aA, jV, jW, jX, jY int32
	var uo, up, hA, hB, jZ, j0, j1, j2, dM, j3, eX, j4, j, j5, j6, j7 int32
	var j8, j9, ka, hC, kb, uq, hD, ur, eY, kc, kd, us, ut, uu, ke, aL int32
	var kf, dN, hE, uv, uw, hF, hG, kg, kh, ki, kj, dO, kk, cK, kl, ux int32
	var cL, km, l, kn, ko, kp, kq, kr, ks, kt, ku, hH, kv, kw, kx, at int32
	var ky, uy, hI, uz, eZ, kz, kA, uA, uB, uC, kB, aU, uD, uE, hJ, hK int32
	var kC, kD, kE, kF, dP, e0, kG, kH, k, kI, kJ, kK, kL, hL, kM, uF int32
	var hM, uG, e1, kN, kO, uH, uI, uJ, kP, aV, uK, uL, hN, hO, kQ, kR int32
	var kS, kT, dQ, cM, kU, kV, uM, cN, kW, al, kX, kY, kZ, k0, k1, k2 int32
	var k3, k4, k5, k6, uN, uO, k7, k8, gx, k9, uP, la, hP, lb, lc, e2 int32
	var uQ, uR, uS, uT, hQ, ld, le, lf, uU, uV, uW, gy, lg, hR, lh, li int32
	var hS, lj, e3, e4, lk, ll, aB, lm, ln, uX, hT, cO, e5, lo, uY, uZ int32
	var aM, lp, lq, lr, ls, lt, f, n, u0, u1, bq, u2, lu, u3, lv, u4 int32
	var u5, aW, lw, lx, ly, lz, lA, lB, br, lC, lD, u6, u7, hU, hV, lE int32
	var lF, lG, lH, e6, hW, lI, lJ, aC, lK, lL, lM, u8, u9, lN, lO, lP int32
	var lQ, lR, gz, va, lS, e7, vb, gA, hX, gB, gC, lT, gD, U, e8, hY int32
	var hZ, e9, aE, p, ag, q, ah, ai, vc, vd, lU, ve, h0, lV, h1, lW int32
	var lX, h2, h3, lY, lZ, vf, vg, vh, ma, mb, mc, vi, vj, bs, vk, md int32
	var vl, me, vm, vn, aN, dR, mf, mg, vo, mh, mi, mj, mk, h4, aX, fa int32
	var aY, vp, vq, h5, h6, ml, mm, mn, mo, mp, fb, h7, mq, aD, mr, ms int32
	var mt, mu, mv, vr, vs, mw, mx, my, gE, mz, vt, mA, vu, gF, h8, gG int32
	var gH, mB, Q, gI, fc, mC, R, r, aF, S, s, t, vv, vw, mD, vx int32
	var h9, mE, ia, mF, mG, ib, ic, mH, mI, vy, vz, vA, mJ, mK, mL, vB int32
	var vC, vD, vE, mM, mN, fd, bt, gJ, ar, mO, vF, fe, mP, vG, mQ, mR int32
	var id, mS, vH, cP, mT, dS, vI, mU, mV, mW, vJ, mX, mY, mZ, m0, vK int32
	var vL, vM, m1, m2, vN, vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY int32
	var vZ, v0, v1, m3, m4, v2, v3, v4, v5, v6, v7, v8, m5, m6, v9, wa int32
	var wb, wc, wd, aG, we, wf, cQ, dT, wg, wh, dU, m7, m8, m9, na, wi int32
	var wj, ie, ig, nb, nc, nd, ne, nf, dV, gK, ng, nh, wk, cR, ni, nj int32
	var nk, nl, nm, nn, no, np, ih, nq, nr, ns, nt, gL, gM, gN, V, dW int32
	var wl, wm, bu, wn, wo, ii, ij, nu, nv, nw, nx, ff, ik, ny, nz, T int32
	var nA, nB, nC, nD, wp, wq, wr, bv, ws, wt, il, im, nE, nF, nG, nH int32
	var nI, nJ, cS, fg, wu, cT, nK, W, nL, nM, nN, nO, in, nP, wv, ww int32
	var nQ, nR, gO, nS, wx, io, gP, nT, wy, nU, ip, nV, nW, fh, wz, wA int32
	var wB, wC, nX, nY, nZ, wD, wE, wF, gQ, n0, gR, n1, iq, n2, n3, ir int32
	var n4, n5, fi, fj, fk, n6, n7, au, n8, n9, wG, wH, gS, dX, oa, wI int32
	var dY, wJ, fl, ob, wK, wL, oc, od, oe, of, og, oh, Z, aa, ab, wM int32
	var wN, wO, wP, oi, oj, cU, ok, ol, wQ, om, wR, on, wS, wT, bw, oo int32
	var dZ, wU, aO, op, oq, or, os, ot, ou, wV, wW, gT, ov, is, ow, ox int32
	var oy, oz, oA, wX, wY, wZ, w0, oB, oC, oD, d0, w1, w2, w3, aP, oE int32
	var oF, oG, oH, w4, w5, gU, oI, it, oJ, oK, oL, oM, oN, w6, w7, w8 int32
	var w9, oO, oP, oQ, oR, oS, xa, xb, gV, oT, oU, cV, cW, oV, iu, iv int32
	var iw, oW, oX, xc, xd, xe, xf, xg, oY, oZ, o0, o1, o2, o3, o4, o5 int32
	var o6, o7, o8, o9, d1, am, xh, xi, bx, xj, xk, ix, iy, pa, pb, pc int32
	var pd, fm, pe, iz, pf, X, pg, ph, pi, pj, xl, xm, xn, by, xo, xp int32
	var iA, iB, pk, pl, pm, pn, po, gW, pp, d2, xq, cX, pq, ac, pr, ps int32
	var pt, pu, pv, pw, px, py, pz, xr, xs, pA, pB, gX, pC, xt, iC, gY int32
	var pD, xu, pE, iD, pF, pG, fn, xv, xw, xx, xy, iE, pH, pI, pJ, xz int32
	var xA, xB, gZ, pK, g0, pL, iF, pM, pN, pO, pP, iG, fo, fp, fq, pQ int32
	var pR, av, pS, pT, xC, pU, xD, g1, d3, xE, d4, xF, fr, pV, xG, xH int32
	var pW, pX, pY, pZ, p0, p1, ad, ae, af, xI, xJ, xK, xL, p2, p3, p4 int32
	var p5, p6, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, xM, qh, xN, qi int32
	var xO, xP, bz, d5, qj, xQ, aQ, g2, qk, ql, qm, qn, qo, xR, xS, g3 int32
	var qp, iH, qq, qr, qs, qt, qu, xT, xU, xV, xW, qv, qw, qx, qy, qz int32
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, d6, xX, xY, xZ, aR, qJ, qK int32
	var qL, qM, x0, x1, g4, qN, iI, qO, qP, qQ, qR, qS, x2, x3, x4, x5 int32
	var qT, qU, qV, qW, qX, x6, x7, g5, qY, qZ, d7, d8, q0, q1, q2, q3 int32
	var q4, q5, q6, q7, q8, q9, iJ, iK, iL, ra, rb, x8, x9, ya, yb, yc int32
	var iM, iN, iO, rc, rd, re, rf, rg, rh, ri, rj, rk, iP, rl, rm, rn int32
	var ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, cY, ry, rz, rA, yd, rB int32
	var rC, ye, yf, yg, iQ, iR, rD, rE, rF, rG, rH, rI, d9, rJ, rK, rL int32
	var rM, bA, bB, rN, aZ, aS, rO, aH, rP, rQ, rR, rS, rT, rU, rV, rW int32
	var rX, rY, rZ, r0, r1, r2, iS, aI, iT, iU, ap, r3, an, aJ, aK, ao int32
	var r4, aj, iV, iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8 int32
	var i9, ja, jb, jc, jd, je, jf, r5, r6, r7, r8, r9, sa, sb, sc, sd int32
	var se, sf, sg, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, g6 int32
	var g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi, hj, hk, hl, hm int32
	var hn, ho, hp, hq, hr, ea, hs, ht, st, su, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk int32
	var dl, dm, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, sv, sw, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, sx, sy, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, sz, sA int32
	var eb, ec, ed, ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, ev, ew, ex, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, sB, sC int32
	var ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, eT, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, sD, sE, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, sF, gc, gd, ge, gf, gg, gh, sG, sH, gi, gj, gk, gl int32
	var gm, gn, gp, gq, gr, gs, gt, gu, sI, sJ, sK, sL, sM, sN, sO, sP int32
	var sQ, sR, sS, sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, s3, s4, s5 int32
	var s6, s7, s8, s9, ta, tb, tc, td, te, tf, tg, th int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = uT, uW, wC, wF, wU, w3, xg, xy, xB, xQ, xZ, yc, yg
	o = 0
	ti = m.G0
	b = ti - 176
	m.G0 = b
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto cz
	}
	Y = 0
	u = Y
	v = Y
	w = Y
	x = Y
	y = Y
	z = Y
	A = b
	B = o
	C = Y
	D = 594
	E = Y
	F = Y
	G = Y
	H = Y
	I = Y
	J = Y
	K = Y
	L = Y
	N = Y
	O = Y
	P = Y
a:
	sF = m.G1
	Fn5697(m, sF+55515, D, sF+1906)
	a = m.M
	gc = u
	gd = v
	ge = w
	gf = x
	gg = y
	gh = z
	sG = A
	sH = B
	gi = C
	gj = E
	gk = F
	gl = G
	gm = H
	gn = I
	gp = J
	gq = K
	gr = L
	gs = N
	gt = O
	gu = P
cA:
	if gi == 0 {
		goto C
	}
	sI = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < sI {
		goto C
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = sJ
	if sJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
C:
	if gg == 0 {
		goto D
	}
	sK = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < sK {
		goto D
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = sL
	if sL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
D:
	if gu == 0 {
		goto E
	}
	sM = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < sM {
		goto E
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = sN
	if sN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
E:
	if gt == 0 {
		goto F
	}
	sO = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < sO {
		goto F
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = sP
	if sP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
F:
	if gs == 0 {
		goto G
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < sQ {
		goto G
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = sR
	if sR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
G:
	if gr == 0 {
		goto H
	}
	sS = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < sS {
		goto H
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = sT
	if sT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
H:
	if gq == 0 {
		goto I
	}
	sU = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < sU {
		goto I
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = sV
	if sV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
I:
	if gp == 0 {
		goto J
	}
	sW = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < sW {
		goto J
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = sX
	if sX != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
J:
	if gn == 0 {
		goto K
	}
	sY = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < sY {
		goto K
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = sZ
	if sZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
K:
	if gm == 0 {
		goto L
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < s0 {
		goto L
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = s1
	if s1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
L:
	if gl == 0 {
		goto M
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < s2 {
		goto M
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = s3
	if s3 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
M:
	if gh == 0 {
		goto N
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < s4 {
		goto N
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = s5
	if s5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
N:
	if gd == 0 {
		goto O
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < s6 {
		goto O
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = s7
	if s7 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
O:
	if gk == 0 {
		goto P
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < s8 {
		goto P
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = s9
	if s9 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
P:
	if gj == 0 {
		goto Q
	}
	ta = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < ta {
		goto Q
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = tb
	if tb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
Q:
	if ge == 0 {
		goto R
	}
	tc = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < tc {
		goto R
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = td
	if td != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
R:
	if gf == 0 {
		goto S
	}
	te = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < te {
		goto S
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = tf
	if tf != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
S:
	if gc == 0 {
		goto T
	}
	tg = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < tg {
		goto T
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = th
	if th != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
T:
	m.G0 = sG + 176
	return sH
cz:
	jg = 0
	tj = m.G1
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[38])))
	tl = m.Env.PyDict_SetItem(m, c, tk, l0)
	a = m.M
	if tl < jg {
		r4 = jg
		goto ao
	}
	jh = 0
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[39])))
	to = m.Env.PyDict_SetItem(m, c, tn, l1)
	a = m.M
	if to < jh {
		r4 = jh
		goto ao
	}
	tp = m.G26
	if l3 == tp {
		goto ap
	}
	tq = m.G14
	if l3 == tq {
		goto ap
	}
	tr = m.G5
	if l3 != tr {
		goto cB
	}
ap:
	ts = m.G26
	jk = base.B2i32(l3 == ts)
cC:
	if jk == 0 {
		goto aq
	}
	jl = 0
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[40])))
	tv = m.Env.PyDict_SetItem(m, c, tu, l3)
	a = m.M
	if jl <= tv {
		goto aq
	}
	aJ = jl
	aK = 596
b:
	ao = 0
	u = aJ
	v = ao
	w = ao
	x = ao
	y = ao
	z = ao
	A = b
	B = o
	C = c
	D = aK
	E = ao
	F = ao
	G = ao
	H = ao
	I = ao
	J = ao
	K = ao
	L = ao
	N = ao
	O = ao
	P = ao
	goto a
e:
	sD = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < sD {
		u = co
		v = cp
		w = cr
		x = cs
		y = ct
		z = cu
		A = cv
		B = cw
		C = cx
		D = cy
		E = cz
		F = cA
		G = cB
		H = cC
		I = cD
		J = cE
		K = cF
		L = cG
		N = cH
		O = cI
		P = cJ
		goto a
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = sE
	if sE != 0 {
		u = co
		v = cp
		w = cr
		x = cs
		y = ct
		z = cu
		A = cv
		B = cw
		C = cx
		D = cy
		E = cz
		F = cA
		G = cB
		H = cC
		I = cD
		J = cE
		K = cF
		L = cG
		N = cH
		O = cI
		P = cJ
		goto a
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
	u = co
	v = cp
	w = cr
	x = cs
	y = ct
	z = cu
	A = cv
	B = cw
	C = cx
	D = cy
	E = cz
	F = cA
	G = cB
	H = cC
	I = cD
	J = cE
	K = cF
	L = cG
	N = cH
	O = cI
	P = cJ
	goto a
j:
	if eA == 0 {
		u = ey
		v = ez
		w = eB
		x = eC
		y = eD
		z = eE
		A = eF
		B = eG
		C = eH
		D = eI
		E = eJ
		F = eK
		G = eL
		H = eM
		I = eN
		J = eO
		K = eP
		L = eQ
		N = eR
		O = eS
		P = eT
		goto a
	}
	co = ey
	cp = ez
	cq = eA
	cr = eB
	cs = eC
	ct = eD
	cu = eE
	cv = eF
	cw = eG
	cx = eH
	cy = eI
	cz = eJ
	cA = eK
	cB = eL
	cC = eM
	cD = eN
	cE = eO
	cF = eP
	cG = eQ
	cH = eR
	cI = eS
	cJ = eT
	goto e
U:
	sB = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < sB {
		ey = fP
		ez = fQ
		eA = fS
		eB = fT
		eC = fU
		eD = fV
		eE = fW
		eF = fX
		eG = fY
		eH = fZ
		eI = f0
		eJ = f1
		eK = f2
		eL = f3
		eM = f4
		eN = f5
		eO = f6
		eP = f7
		eQ = f8
		eR = f9
		eS = ga
		eT = gb
		goto j
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = sC
	if sC != 0 {
		ey = fP
		ez = fQ
		eA = fS
		eB = fT
		eC = fU
		eD = fV
		eE = fW
		eF = fX
		eG = fY
		eH = fZ
		eI = f0
		eJ = f1
		eK = f2
		eL = f3
		eM = f4
		eN = f5
		eO = f6
		eP = f7
		eQ = f8
		eR = f9
		eS = ga
		eT = gb
		goto j
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
	ey = fP
	ez = fQ
	eA = fS
	eB = fT
	eC = fU
	eD = fV
	eE = fW
	eF = fX
	eG = fY
	eH = fZ
	eI = f0
	eJ = f1
	eK = f2
	eL = f3
	eM = f4
	eN = f5
	eO = f6
	eP = f7
	eQ = f8
	eR = f9
	eS = ga
	eT = gb
	goto j
k:
	if ed == 0 {
		ey = eb
		ez = ec
		eA = ee
		eB = ef
		eC = eg
		eD = eh
		eE = ei
		eF = ej
		eG = ek
		eH = el
		eI = em
		eJ = en
		eK = eo
		eL = ep
		eM = eq
		eN = er
		eO = es
		eP = et
		eQ = eu
		eR = ev
		eS = ew
		eT = ex
		goto j
	}
	fP = eb
	fQ = ec
	fR = ed
	fS = ee
	fT = ef
	fU = eg
	fV = eh
	fW = ei
	fX = ej
	fY = ek
	fZ = el
	f0 = em
	f1 = en
	f2 = eo
	f3 = ep
	f4 = eq
	f5 = er
	f6 = es
	f7 = et
	f8 = eu
	f9 = ev
	ga = ew
	gb = ex
	goto U
f:
	sz = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < sz {
		eb = b0
		ec = b1
		ed = b3
		ee = b4
		ef = b5
		eg = b6
		eh = b7
		ei = b8
		ej = b9
		ek = ca
		el = cb
		em = cc
		en = cd
		eo = ce
		ep = cf
		eq = cg
		er = ch
		es = ci
		et = cj
		eu = ck
		ev = cl
		ew = cm
		ex = cn
		goto k
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = sA
	if sA != 0 {
		eb = b0
		ec = b1
		ed = b3
		ee = b4
		ef = b5
		eg = b6
		eh = b7
		ei = b8
		ej = b9
		ek = ca
		el = cb
		em = cc
		en = cd
		eo = ce
		ep = cf
		eq = cg
		er = ch
		es = ci
		et = cj
		eu = ck
		ev = cl
		ew = cm
		ex = cn
		goto k
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	eb = b0
	ec = b1
	ed = b3
	ee = b4
	ef = b5
	eg = b6
	eh = b7
	ei = b8
	ej = b9
	ek = ca
	el = cb
	em = cc
	en = cd
	eo = ce
	ep = cf
	eq = cg
	er = ch
	es = ci
	et = cj
	eu = ck
	ev = cl
	ew = cm
	ex = cn
	goto k
c:
	if a2 == 0 {
		eb = a0
		ec = a1
		ed = a3
		ee = a4
		ef = a5
		eg = a6
		eh = a7
		ei = a8
		ej = a9
		ek = ba
		el = bb
		em = bc
		en = bd
		eo = be
		ep = bf
		eq = bg
		er = bh
		es = bi
		et = bj
		eu = bk
		ev = bl
		ew = bm
		ex = bn
		goto k
	}
	b0 = a0
	b1 = a1
	b2 = a2
	b3 = a3
	b4 = a4
	b5 = a5
	b6 = a6
	b7 = a7
	b8 = a8
	b9 = a9
	ca = ba
	cb = bb
	cc = bc
	cd = bd
	ce = be
	cf = bf
	cg = bg
	ch = bh
	ci = bi
	cj = bj
	ck = bk
	cl = bl
	cm = bm
	cn = bn
	goto f
l:
	sx = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < sx {
		a0 = dn
		a1 = do
		a2 = dp
		a3 = dq
		a4 = dr
		a5 = ds
		a6 = du
		a7 = dv
		a8 = dw
		a9 = dx
		ba = dy
		bb = dz
		bc = dA
		bd = dB
		be = dC
		bf = dD
		bg = dE
		bh = dF
		bi = dG
		bj = dH
		bk = dI
		bl = dJ
		bm = dK
		bn = dL
		goto c
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = sy
	if sy != 0 {
		a0 = dn
		a1 = do
		a2 = dp
		a3 = dq
		a4 = dr
		a5 = ds
		a6 = du
		a7 = dv
		a8 = dw
		a9 = dx
		ba = dy
		bb = dz
		bc = dA
		bd = dB
		be = dC
		bf = dD
		bg = dE
		bh = dF
		bi = dG
		bj = dH
		bk = dI
		bl = dJ
		bm = dK
		bn = dL
		goto c
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	a0 = dn
	a1 = do
	a2 = dp
	a3 = dq
	a4 = dr
	a5 = ds
	a6 = du
	a7 = dv
	a8 = dw
	a9 = dx
	ba = dy
	bb = dz
	bc = dA
	bd = dB
	be = dC
	bf = dD
	bg = dE
	bh = dF
	bi = dG
	bj = dH
	bk = dI
	bl = dJ
	bm = dK
	bn = dL
	goto c
q:
	if fy == 0 {
		a0 = fs
		a1 = ft
		a2 = fu
		a3 = fv
		a4 = fw
		a5 = fx
		a6 = fz
		a7 = fA
		a8 = fB
		a9 = b
		ba = o
		bb = fC
		bc = fD
		bd = fE
		be = fF
		bf = fG
		bg = fH
		bh = fI
		bi = fJ
		bj = fK
		bk = fL
		bl = fM
		bm = fN
		bn = fO
		goto c
	}
	dn = fs
	do = ft
	dp = fu
	dq = fv
	dr = fw
	ds = fx
	dt = fy
	du = fz
	dv = fA
	dw = fB
	dx = b
	dy = o
	dz = fC
	dA = fD
	dB = fE
	dC = fF
	dD = fG
	dE = fH
	dF = fI
	dG = fJ
	dH = fK
	dI = fL
	dJ = fM
	dK = fN
	dL = fO
	goto l
g:
	sv = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < sv {
		fs = bC
		ft = bD
		fu = bE
		fv = bF
		fw = bG
		fx = bH
		fy = bI
		fz = bJ
		fA = bK
		fB = bL
		fC = bM
		fD = bN
		fE = bO
		fF = bP
		fG = bQ
		fH = bR
		fI = bS
		fJ = bT
		fK = bU
		fL = bV
		fM = bW
		fN = bX
		fO = bY
		goto q
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = sw
	if sw != 0 {
		fs = bC
		ft = bD
		fu = bE
		fv = bF
		fw = bG
		fx = bH
		fy = bI
		fz = bJ
		fA = bK
		fB = bL
		fC = bM
		fD = bN
		fE = bO
		fF = bP
		fG = bQ
		fH = bR
		fI = bS
		fJ = bT
		fK = bU
		fL = bV
		fM = bW
		fN = bX
		fO = bY
		goto q
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	fs = bC
	ft = bD
	fu = bE
	fv = bF
	fw = bG
	fx = bH
	fy = bI
	fz = bJ
	fA = bK
	fB = bL
	fC = bM
	fD = bN
	fE = bO
	fF = bP
	fG = bQ
	fH = bR
	fI = bS
	fJ = bT
	fK = bU
	fL = bV
	fM = bW
	fN = bX
	fO = bY
	goto q
h:
	if dm == 0 {
		fs = cZ
		ft = c0
		fu = c1
		fv = c2
		fw = c3
		fx = c4
		fy = c5
		fz = c6
		fA = c7
		fB = c8
		fC = c9
		fD = da
		fE = db
		fF = dc
		fG = dd
		fH = de
		fI = df
		fJ = dg
		fK = dh
		fL = di
		fM = dj
		fN = dk
		fO = dl
		goto q
	}
	bC = cZ
	bD = c0
	bE = c1
	bF = c2
	bG = c3
	bH = c4
	bI = c5
	bJ = c6
	bK = c7
	bL = c8
	bM = c9
	bN = da
	bO = db
	bP = dc
	bQ = dd
	bR = de
	bS = df
	bT = dg
	bU = dh
	bV = di
	bW = dj
	bX = dk
	bY = dl
	bZ = dm
	goto g
r:
	st = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < st {
		goto ar
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = su
	if su != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
ar:
	cZ = ht
	c0 = g6
	c1 = g7
	c2 = hs
	c3 = hq
	c4 = g9
	c5 = g8
	c6 = ha
	c7 = hp
	c8 = hb
	c9 = ho
	da = hc
	db = hd
	dc = he
	dd = hf
	de = hg
	df = hh
	dg = hi
	dh = hj
	di = hk
	dj = hl
	dk = hm
	dl = hn
	dm = hr
	goto h
as:
	ss = 0
	g6 = r5
	g7 = r6
	g8 = r7
	g9 = r8
	ha = r9
	hb = sa
	hc = sb
	hd = sc
	he = sd
	hf = se
	hg = sf
	hh = sg
	hi = sh
	hj = si
	hk = sj
	hl = sk
	hm = sl
	hn = sm
	ho = sn
	hp = so
	hq = ss
	hr = sp
	ea = sq
	hs = ss
	ht = sr
	goto r
V:
	jf = 0
	r5 = iV
	r6 = jf
	r7 = jf
	r8 = iW
	r9 = iX
	sa = iY
	sb = iZ
	sc = i0
	sd = i1
	se = i2
	sf = i3
	sg = i4
	sh = i5
	si = i6
	sj = i7
	sk = i8
	sl = i9
	sm = ja
	sn = jb
	so = jc
	sp = jf
	sq = jd
	sr = je
	goto as
ao:
	aj = 0
	iV = aj
	iW = aj
	iX = aj
	iY = aj
	iZ = 594
	i0 = aj
	i1 = aj
	i2 = aj
	i3 = aj
	i4 = aj
	i5 = aj
	i6 = aj
	i7 = aj
	i8 = aj
	i9 = aj
	ja = aj
	jb = r4
	jc = aj
	jd = c
	je = aj
	goto V
cB:
	ji = 0
	jj = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if ji <= jj {
		jk = jj
		goto cC
	}
	aJ = ji
	aK = 595
	goto b
aq:
	tw = m.G26
	if l4 == tw {
		goto at
	}
	tx = m.G14
	if l4 == tx {
		goto at
	}
	ty = m.G5
	if l4 != ty {
		goto cD
	}
at:
	tz = m.G26
	jo = base.B2i32(l4 == tz)
cE:
	if jo == 0 {
		goto au
	}
	jp = 0
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[41])))
	tC = m.Env.PyDict_SetItem(m, c, tB, l4)
	a = m.M
	if jp <= tC {
		goto au
	}
	aJ = jp
	aK = 598
	goto b
cD:
	jm = 0
	jn = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if jm <= jn {
		jo = jn
		goto cE
	}
	aJ = jm
	aK = 597
	goto b
au:
	tD = m.G26
	if l9 == tD {
		goto av
	}
	tE = m.G14
	if l9 == tE {
		goto av
	}
	tF = m.G5
	if l9 != tF {
		goto cF
	}
av:
	tG = m.G26
	js = base.B2i32(l9 == tG)
cG:
	if js == 0 {
		goto aw
	}
	jt = 0
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[42])))
	tJ = m.Env.PyDict_SetItem(m, c, tI, l9)
	a = m.M
	if jt <= tJ {
		goto aw
	}
	aJ = jt
	aK = 600
	goto b
cF:
	jq = 0
	jr = m.Env.PyObject_IsTrue(m, l9)
	a = m.M
	if jq <= jr {
		js = jr
		goto cG
	}
	aJ = jq
	aK = 599
	goto b
aw:
	tK = m.G26
	if l10 == tK {
		goto ax
	}
	tL = m.G14
	if l10 == tL {
		goto ax
	}
	tM = m.G5
	if l10 != tM {
		goto cH
	}
ax:
	tN = m.G26
	jw = base.B2i32(l10 == tN)
cI:
	if jw == 0 {
		goto ay
	}
	jx = 0
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[43])))
	tQ = m.Env.PyDict_SetItem(m, c, tP, l10)
	a = m.M
	if jx <= tQ {
		goto ay
	}
	aJ = jx
	aK = 602
	goto b
cH:
	ju = 0
	jv = m.Env.PyObject_IsTrue(m, l10)
	a = m.M
	if ju <= jv {
		jw = jv
		goto cI
	}
	aJ = ju
	aK = 601
	goto b
ay:
	tR = m.G26
	if l11 == tR {
		goto az
	}
	tS = m.G14
	if l11 == tS {
		goto az
	}
	tT = m.G5
	if l11 != tT {
		goto cJ
	}
az:
	tU = m.G26
	jA = base.B2i32(l11 == tU)
cK:
	if jA == 0 {
		goto aA
	}
	jB = 0
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[44])))
	tX = m.Env.PyDict_SetItem(m, c, tW, l11)
	a = m.M
	if jB <= tX {
		goto aA
	}
	aJ = jB
	aK = 604
	goto b
cJ:
	jy = 0
	jz = m.Env.PyObject_IsTrue(m, l11)
	a = m.M
	if jy <= jz {
		jA = jz
		goto cK
	}
	aJ = jy
	aK = 603
	goto b
aA:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		aJ = 0
		aK = 605
		goto b
	}
	jC = 0
	tY = m.G1
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[45])))
	t0 = m.Env.PyDict_SetItem(m, d, tZ, l2)
	a = m.M
	if t0 < jC {
		r3 = jC
		goto aB
	}
	jD = 0
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[46])))
	t3 = m.Env.PyDict_SetItem(m, d, t2, c)
	a = m.M
	if t3 < jD {
		r3 = jD
		goto aB
	}
	t4 = m.G26
	if l8 == t4 {
		goto aC
	}
	t5 = m.G14
	if l8 == t5 {
		goto aC
	}
	t6 = m.G5
	if l8 != t6 {
		goto cL
	}
aC:
	t7 = m.G26
	jG = base.B2i32(l8 == t7)
cM:
	if jG == 0 {
		goto aD
	}
	jH = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[47])))
	ua = m.Env.PyDict_SetItem(m, d, t9, l8)
	a = m.M
	if jH <= ua {
		goto aD
	}
	iT = jH
	iU = 607
aE:
	ap = 0
	u = iT
	v = ap
	w = ap
	x = ap
	y = d
	z = ap
	A = b
	B = o
	C = c
	D = iU
	E = ap
	F = ap
	G = ap
	H = ap
	I = ap
	J = ap
	K = ap
	L = ap
	N = ap
	O = ap
	P = ap
	goto a
aB:
	an = 0
	iV = an
	iW = an
	iX = an
	iY = an
	iZ = 605
	i0 = an
	i1 = an
	i2 = an
	i3 = an
	i4 = an
	i5 = an
	i6 = an
	i7 = an
	i8 = an
	i9 = an
	ja = an
	jb = c
	jc = r3
	jd = d
	je = an
	goto V
cL:
	jE = 0
	jF = m.Env.PyObject_IsTrue(m, l8)
	a = m.M
	if jE <= jF {
		jG = jF
		goto cM
	}
	iT = jE
	iU = 606
	goto aE
aD:
	hu = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		iT = hu
		iU = 608
		goto aE
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		aq = 0
		u = hu
		v = aq
		w = aq
		x = aq
		y = d
		z = aq
		A = b
		B = o
		C = c
		D = 609
		E = aq
		F = aq
		G = aq
		H = aq
		I = aq
		J = aq
		K = aq
		L = aq
		N = aq
		O = aq
		P = e
		goto a
	}
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		as = 0
		u = hu
		v = as
		w = as
		x = as
		y = d
		z = as
		A = b
		B = o
		C = c
		D = 610
		E = as
		F = as
		G = as
		H = as
		I = as
		J = as
		K = as
		L = as
		N = as
		O = g
		P = e
		goto a
	}
	gv = 0
	i = m.Env.PySet_New(m, gv)
	a = m.M
	if i == 0 {
		aw = 0
		u = aw
		v = aw
		w = aw
		x = gv
		y = d
		z = aw
		A = b
		B = o
		C = c
		D = 611
		E = aw
		F = aw
		G = aw
		H = aw
		I = aw
		J = aw
		K = aw
		L = aw
		N = h
		O = g
		P = e
		goto a
	}
	jI = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[48])))
	hv = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[49])))
	uc = *(*int32)(unsafe.Add(a, uint32(hv)+12))
	eU = m.Env.X_PyDict_GetItem_KnownHash(m, ub, hv, uc)
	a = m.M
	if eU == 0 {
		goto cN
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jJ {
		ax = eU
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = jJ + 1
	ax = eU
aF:
	hw = 612
	hx = 0
	bo = m.Env.PySequence_List(m, l5)
	a = m.M
	if bo != 0 {
		goto cO
	}
	ay = 0
	rP = ay
	rQ = ay
	rR = ay
	rS = ay
	rT = ay
	rU = ay
	rV = ay
	rW = ay
	rX = ay
	rY = ay
	rZ = ay
	r0 = ay
	r1 = hx
cP:
	r2 = 0
	dn = rP
	do = rQ
	dp = rR
	dq = r2
	dr = r2
	ds = rS
	dt = ax
	du = rT
	dv = d
	dw = rU
	dx = b
	dy = o
	dz = c
	dA = hw
	dB = rV
	dC = rW
	dD = rX
	dE = rY
	dF = rZ
	dG = r0
	dH = r1
	dI = i
	dJ = h
	dK = g
	dL = e
	goto l
W:
	aI = 0
	u = aI
	v = aI
	w = aI
	x = iS
	y = d
	z = aI
	A = b
	B = o
	C = c
	D = 612
	E = aI
	F = aI
	G = aI
	H = aI
	I = aI
	J = aI
	K = aI
	L = i
	N = h
	O = g
	P = e
	goto a
cN:
	jK = m.Env.PyErr_Occurred(m)
	a = m.M
	if jK == 0 {
		goto cQ
	}
	ud = m.G20
	ue = *(*int32)(unsafe.Add(a, uint32(ud)))
	uf = m.Env.PyErr_GivenExceptionMatches(m, jK, ue)
	a = m.M
	if uf == 0 {
		iS = gv
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cQ:
	jL = Fn5700(m, hv)
	a = m.M
	if jL == 0 {
		iS = gv
		goto W
	}
	ax = jL
	goto aF
cO:
	ug = m.G5
	uh = m.G14
	ui = m.G26
	jM = base.B2i32(l6 == ui) | (base.B2i32(l6 == uh) | base.B2i32(l6 == ug))
	if jM != 1 {
		goto cR
	}
	uj = m.G26
	jP = base.B2i32(l6 == uj)
cS:
	if jP == 0 {
		goto cT
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < jQ {
		ak = l6
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = jQ + 1
	ak = l6
m:
	uk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ul = m.G11
	if uk != ul {
		goto aG
	}
	um = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, ak)
	a = m.M
	if um == 0 {
		goto aG
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if jR <= 1073741823 {
		goto cU
	}
	bp = ak
X:
	eW = m.Env.PyNumber_Add(m, bo, bp)
	a = m.M
	if eW != 0 {
		goto cV
	}
	aA = 0
	dn = aA
	do = aA
	dp = bo
	dq = aA
	dr = bp
	ds = aA
	dt = ax
	du = aA
	dv = d
	dw = aA
	dx = b
	dy = o
	dz = c
	dA = hw
	dB = aA
	dC = aA
	dD = aA
	dE = aA
	dF = aA
	dG = aA
	dH = hx
	dI = i
	dJ = h
	dK = g
	dL = e
	goto l
aH:
	aH = 0
	rP = aH
	rQ = aH
	rR = bo
	rS = aH
	rT = aH
	rU = aH
	rV = aH
	rW = aH
	rX = aH
	rY = aH
	rZ = aH
	r0 = rO
	r1 = aH
	goto cP
cR:
	jN = 0
	jO = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if jO < jN {
		rO = jN
		goto aH
	}
	jP = jO
	goto cS
cT:
	hy = 0
	aT = m.Env.PyList_New(m, hy)
	a = m.M
	if aT == hy {
		rO = hy
		goto aH
	}
	eV = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eV {
		ak = aT
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eV + 1
	if eV == 1073741823 {
		ak = aT
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eV
	if eV != 0 {
		ak = aT
		goto m
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	ak = aT
	goto m
aI:
	if 1073741823 < hz {
		bp = gw
		goto X
	}
	jU = hz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jU
	if jU != 0 {
		bp = gw
		goto X
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	bp = gw
	goto X
aG:
	jT = m.Env.PySequence_List(m, ak)
	a = m.M
	if jT != 0 {
		goto cW
	}
	az = 0
	dn = az
	do = az
	dp = bo
	dq = ak
	dr = az
	ds = az
	dt = ax
	du = az
	dv = d
	dw = az
	dx = b
	dy = o
	dz = c
	dA = hw
	dB = az
	dC = az
	dD = az
	dE = az
	dF = az
	dG = az
	dH = hx
	dI = i
	dJ = h
	dK = g
	dL = e
	goto l
cU:
	jS = jR + 1
	*(*int32)(unsafe.Add(a, uint32(ak))) = jS
	hz = jS
	gw = ak
	goto aI
cW:
	un = *(*int32)(unsafe.Add(a, uint32(ak)))
	hz = un
	gw = jT
	goto aI
cV:
	jV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jV {
		goto aJ
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jW
	if jW != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aJ:
	jX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jX {
		goto aK
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jY
	if jY != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
aK:
	uo = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	up = m.G32
	if uo == up {
		goto cX
	}
	dM = 0
	j3 = b + 148
	eX = ax
	j4 = -2147483647
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dM
	j = Fn5695(m, eX, j3, j4)
	a = m.M
	if dM == 0 {
		goto Y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < j5 {
		goto Y
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = j6
	if j6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
Y:
	j7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < j7 {
		goto aL
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = j8
	if j8 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
aL:
	j9 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < j9 {
		goto aM
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = ka
	if ka != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
aM:
	hC = 0
	if j == hC {
		iS = hC
		goto W
	}
	kb = m.G1
	uq = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[48])))
	hD = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[50])))
	ur = *(*int32)(unsafe.Add(a, uint32(hD)+12))
	eY = m.Env.X_PyDict_GetItem_KnownHash(m, uq, hD, ur)
	a = m.M
	if eY == 0 {
		goto cZ
	}
	kc = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < kc {
		aL = eY
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = kc + 1
	aL = eY
aN:
	kf = 0
	dN = m.Env.PySet_New(m, kf)
	a = m.M
	if dN != 0 {
		goto c0
	}
	hE = 0
	lw = aL
	lx = 613
	ly = hE
	lz = hE
	lA = hE
	lB = kf
c1:
	br = 0
	fP = br
	fQ = br
	fR = lw
	fS = br
	fT = br
	fU = br
	fV = d
	fW = br
	fX = b
	fY = o
	fZ = c
	f0 = lx
	f1 = br
	f2 = br
	f3 = ly
	f4 = lz
	f5 = lA
	f6 = lB
	f7 = j
	f8 = i
	f9 = h
	ga = g
	gb = e
	goto U
cX:
	hA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	jZ = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < jZ {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(hB))) = jZ + 1
c2:
	j0 = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < j0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = j0 + 1
c3:
	j1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < j1 {
		goto aO
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = j2
	if j2 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aO:
	dM = hB
	j3 = b + 144
	eX = hA
	j4 = 2
	goto cY
aP:
	aS = 0
	u = aS
	v = aS
	w = aS
	x = hC
	y = d
	z = aS
	A = b
	B = o
	C = c
	D = 613
	E = aS
	F = aS
	G = aS
	H = aS
	I = aS
	J = aS
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
cZ:
	kd = m.Env.PyErr_Occurred(m)
	a = m.M
	if kd == 0 {
		goto c4
	}
	us = m.G20
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = m.Env.PyErr_GivenExceptionMatches(m, kd, ut)
	a = m.M
	if uu == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	ke = Fn5700(m, hD)
	a = m.M
	if ke == 0 {
		goto aP
	}
	aL = ke
	goto aN
aQ:
	aZ = 0
	u = aZ
	v = aZ
	w = aZ
	x = rN
	y = d
	z = aZ
	A = b
	B = o
	C = c
	D = 614
	E = aZ
	F = aZ
	G = aZ
	H = aZ
	I = aZ
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
aR:
	rN = 0
	goto aQ
aS:
	bB = 0
	u = bB
	v = bB
	w = bB
	x = hL
	y = d
	z = bB
	A = b
	B = o
	C = c
	D = 615
	E = bB
	F = bB
	G = bB
	H = bB
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
aT:
	bA = 0
	eb = rJ
	ec = bA
	ed = rK
	ee = rL
	ef = bA
	eg = bA
	eh = d
	ei = bA
	ej = b
	ek = o
	el = c
	em = rM
	en = bA
	eo = bA
	ep = bA
	eq = bA
	er = k
	es = l
	et = j
	eu = i
	ev = h
	ew = g
	ex = e
	goto k
aU:
	d9 = 0
	iV = d9
	iW = d9
	iX = d9
	iY = rE
	iZ = rF
	i0 = d9
	i1 = d9
	i2 = rG
	i3 = rH
	i4 = k
	i5 = l
	i6 = j
	i7 = i
	i8 = h
	i9 = g
	ja = e
	jb = c
	jc = d
	jd = rI
	je = d9
	goto V
Z:
	rD = 0
	rE = rD
	rF = iQ
	rG = rD
	rH = iR
	rI = al
	goto aU
aV:
	rz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < rz {
		goto aW
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = rA
	if rA != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aW:
	yd = Fn5798(m)
	a = m.M
	if yd != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ry
	rB = m.G1
	if cO != 0 {
		goto c6
	}
	rC = 29034
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = rB + rC
	ye = m.G34
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_Format(m, yf, rB+55203, b+128)
	a = m.M
c5:
	rJ = 0
	rK = cO
	rL = 0
	rM = 615
	goto aT
aX:
	cY = 0
	u = cY
	v = cY
	w = cY
	x = cY
	y = d
	z = cY
	A = b
	B = o
	C = c
	D = 620
	E = cY
	F = cY
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
c8:
	lC = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < lC {
		goto aY
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = lD
	if lD != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aY:
	u6 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	u7 = m.G32
	if u6 == u7 {
		goto c9
	}
	e6 = aW
	hW = 0
	lI = b + 148
	lJ = -2147483647
da:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hW
	aC = Fn5695(m, e6, lI, lJ)
	a = m.M
	Fn5678(m, hW)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < lK {
		goto aZ
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = lL
	if lL != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
aZ:
	if aC == 0 {
		goto aX
	}
	lM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	u8 = m.G11
	if lM == u8 {
		goto db
	}
	u9 = m.G13
	if lM != u9 {
		goto dc
	}
db:
	lN = *(*int32)(unsafe.Add(a, uint32(aC)))
	if lN <= 1073741823 {
		goto dd
	}
	gD = 0
	U = aC
	e8 = 0
aa:
	hY = b + 148
	hZ = b + 144 | 4
	e9 = 0
	aE = gD
	p = e9
	ag = e9
	q = e9
	ah = e9
	ai = e9
n:
	if e8 != 0 {
		goto de
	}
	vc = *(*int32)(unsafe.Add(a, uint32(U)+4))
	vd = m.G11
	lU = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if vc != vd {
		goto df
	}
	if lU <= aE {
		goto s
	}
	ve = *(*int32)(unsafe.Add(a, uint32(U)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(ve+aE<<2)))
	lV = *(*int32)(unsafe.Add(a, uint32(h0)))
	if lV < 1073741824 {
		lX = lV
		h2 = h0
		goto a0
	}
	h3 = h0
a1:
	d1 = aE + 1
	am = h3
dg:
	Fn5678(m, q)
	a = m.M
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[51])))
	bx = Fn5692(m, xi)
	a = m.M
	if bx != 0 {
		goto dh
	}
	pj = 0
di:
	co = 0
	cp = p
	cq = U
	cr = ag
	cs = pj
	ct = d
	cu = am
	cv = b
	cw = o
	cx = c
	cy = 621
	cz = ah
	cA = ai
	cB = f
	cC = n
	cD = k
	cE = l
	cF = j
	cG = i
	cH = h
	cI = g
	cJ = e
	goto e
c0:
	uv = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	uw = m.G32
	if uv == uw {
		goto dj
	}
	dO = aL
	kk = b + 148
	cK = 0
	kl = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	ux = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[52])))
	if cL == 0 {
		kv = dO
		kw = cK
		kx = dN
		goto dl
	}
	km = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < km {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = km + 1
dm:
	l = m.Env.PyObject_Vectorcall(m, dO, kk, kl, cL)
	a = m.M
	if cK == 0 {
		goto ab
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kn {
		goto ab
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ko
	if ko != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ab:
	kp = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < kp {
		goto a2
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = kq
	if kq != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
a2:
	kr = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kr {
		goto a3
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ks
	if ks != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
a3:
	kt = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < kt {
		goto a4
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = ku
	if ku != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
a4:
	if l != 0 {
		goto dn
	}
	hH = 0
	kv = hH
	kw = hH
	kx = hH
dl:
	at = 0
	cZ = at
	c0 = at
	c1 = at
	c2 = kv
	c3 = at
	c4 = at
	c5 = kw
	c6 = at
	c7 = d
	c8 = at
	c9 = c
	da = 613
	db = at
	dc = at
	dd = at
	de = at
	df = at
	dg = at
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = kx
	goto h
dj:
	hF = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	kg = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < kg {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(hG))) = kg + 1
do:
	kh = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < kh {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = kh + 1
dp:
	ki = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ki {
		goto a5
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = kj
	if kj != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a5:
	dO = hF
	kk = b + 144
	cK = hG
	kl = 2
	goto dk
dn:
	ky = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[48])))
	hI = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[53])))
	uz = *(*int32)(unsafe.Add(a, uint32(hI)+12))
	eZ = m.Env.X_PyDict_GetItem_KnownHash(m, uy, hI, uz)
	a = m.M
	if eZ == 0 {
		goto dq
	}
	kz = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < kz {
		aU = eZ
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = kz + 1
	aU = eZ
a6:
	uD = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	uE = m.G32
	if uD == uE {
		goto dr
	}
	dP = 0
	e0 = aU
	kG = b + 148
	kH = -2147483647
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dP
	k = Fn5695(m, e0, kG, kH)
	a = m.M
	if dP == 0 {
		goto ac
	}
	kI = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kI {
		goto ac
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = kJ
	if kJ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
ac:
	kK = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < kK {
		goto a7
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = kL
	if kL != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
a7:
	hL = 0
	if k == hL {
		rN = hL
		goto aQ
	}
	kM = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[48])))
	hM = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[54])))
	uG = *(*int32)(unsafe.Add(a, uint32(hM)+12))
	e1 = m.Env.X_PyDict_GetItem_KnownHash(m, uF, hM, uG)
	a = m.M
	if e1 == 0 {
		goto dt
	}
	kN = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kN {
		aV = e1
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = kN + 1
	aV = e1
a8:
	uK = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	uL = m.G32
	if uK == uL {
		goto du
	}
	dQ = aV
	cM = 0
	kU = b + 144 | 4
	kV = -2147483648
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l12
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cM
	uM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[55])))
	if cN == 0 {
		k4 = dQ
		k5 = cM
		goto dw
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kW {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = kW + 1
dx:
	al = m.Env.PyObject_Vectorcall(m, dQ, kU, kV, cN)
	a = m.M
	if cM == 0 {
		goto ad
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kX {
		goto ad
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kY
	if kY != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ad:
	kZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kZ {
		goto a9
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = k0
	if k0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
a9:
	k1 = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < k1 {
		goto ba
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = k2
	if k2 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ba:
	if al != 0 {
		goto dy
	}
	k3 = 0
	k4 = k3
	k5 = k3
dw:
	rJ = 0
	rK = k4
	rL = k5
	rM = 615
	goto aT
dq:
	kA = m.Env.PyErr_Occurred(m)
	a = m.M
	if kA == 0 {
		goto dz
	}
	uA = m.G20
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_GivenExceptionMatches(m, kA, uB)
	a = m.M
	if uC == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	kB = Fn5700(m, hI)
	a = m.M
	if kB == 0 {
		goto aR
	}
	aU = kB
	goto a6
dr:
	hJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	kC = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < kC {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = kC + 1
dA:
	kD = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < kD {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(hJ))) = kD + 1
dB:
	kE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kE {
		goto bb
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kF
	if kF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bb:
	dP = hK
	e0 = hJ
	kG = b + 144
	kH = 2
	goto ds
dt:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto dC
	}
	uH = m.G20
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	uJ = m.Env.PyErr_GivenExceptionMatches(m, kO, uI)
	a = m.M
	if uJ == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dC:
	kP = Fn5700(m, hM)
	a = m.M
	if kP == 0 {
		goto aS
	}
	aV = kP
	goto a8
du:
	hN = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < kQ {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = kQ + 1
dD:
	kR = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < kR {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(hN))) = kR + 1
dE:
	kS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kS {
		goto bc
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kT
	if kT != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bc:
	dQ = hN
	cM = hO
	kU = b + 144
	kV = 1
	goto dv
dy:
	k6 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	uN = m.G13
	if k6 == uN {
		goto dF
	}
	uO = m.G11
	if k6 != uO {
		goto dG
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if k7 != 2 {
		e2 = k7
		goto bd
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	gx = *(*int32)(unsafe.Add(a, uint32(k8)))
	k9 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < k9 {
		la = k8
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = k9 + 1
	uP = *(*int32)(unsafe.Add(a, uint32(al)+12))
	la = uP
dH:
	hP = *(*int32)(unsafe.Add(a, uint32(la)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(hP)))
	if lb <= 1073741823 {
		li = lb
		hS = hP
		lj = gx
		goto be
	}
	e3 = hP
	e4 = gx
bf:
	lk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lk {
		f = e3
		n = e4
		goto t
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ll
	if ll == 0 {
		lr = e3
		ls = e4
		lt = al
		goto bg
	}
	f = e3
	n = e4
t:
	u0 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[56])))
	bq = Fn5692(m, u1)
	a = m.M
	if bq == 0 {
		goto aX
	}
	u2 = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[57])))
	u3 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	lv = *(*int32)(unsafe.Add(a, uint32(u3)+72))
	if lv == 0 {
		goto dI
	}
	u4 = m.T0[lv].(func(*base.Module, int32, int32) int32)(m, bq, lu)
	a = m.M
	aW = u4
dJ:
	if aW != 0 {
		goto c8
	}
	lw = bq
	lx = 620
	ly = f
	lz = n
	lA = k
	lB = l
	goto c1
bg:
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
	f = lr
	n = ls
	goto t
dK:
	lm = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < lm {
		goto bh
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ln
	if ln != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bh:
	uX = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(uX)+112))
	cO = m.T0[hT].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	if cO != 0 {
		goto dL
	}
	ry = 0
	goto aV
bi:
	iQ = 615
	iR = 0
	goto Z
dG:
	aB = m.Env.PyObject_GetIter(m, al)
	a = m.M
	if aB != 0 {
		goto dK
	}
	goto bi
be:
	*(*int32)(unsafe.Add(a, uint32(hS))) = li + 1
	e3 = hS
	e4 = lj
	goto bf
dM:
	gy = *(*int32)(unsafe.Add(a, uint32(al)+16))
	lg = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < lg {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = lg + 1
dN:
	hR = *(*int32)(unsafe.Add(a, uint32(al)+20))
	lh = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741824 <= lh {
		e3 = hR
		e4 = gy
		goto bf
	}
	li = lh
	hS = hR
	lj = gy
	goto be
bd:
	if e2 < 3 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	uQ = m.G1
	uR = m.G34
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_Format(m, uS, uQ+106052, b+96)
	a = m.M
	goto bi
dF:
	lc = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if lc == 2 {
		goto dM
	}
	e2 = lc
	goto bd
dO:
	hQ = 0
	ld = 615
	if e2 < hQ {
		iQ = ld
		iR = hQ
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = e2
	le = m.G1
	if e2 == 1 {
		goto dP
	}
	lf = 29034
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = le + lf
	uU = m.G34
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = m.Env.PyErr_Format(m, uV, le+55203, b+112)
	a = m.M
	iQ = ld
	iR = hQ
	goto Z
dP:
	lf = 106588
	goto dQ
dL:
	e5 = m.T0[hT].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	if e5 == 0 {
		ry = 1
		goto aV
	}
	lo = 0
	uY = m.T0[hT].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	uZ = Fn5795(m, uY, 2)
	a = m.M
	if !(lo <= uZ) {
		aM = 0
		bC = aM
		bD = aM
		bE = lo
		bF = cO
		bG = aB
		bH = aM
		bI = aM
		bJ = aM
		bK = d
		bL = aM
		bM = c
		bN = 615
		bO = aM
		bP = aM
		bQ = aM
		bR = aM
		bS = k
		bT = l
		bU = j
		bV = i
		bW = h
		bX = g
		bY = e
		bZ = e5
		goto g
	}
	lp = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lp {
		f = e5
		n = cO
		goto t
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lq
	if lq != 0 {
		f = e5
		n = cO
		goto t
	}
	lr = e5
	ls = cO
	lt = aB
	goto bg
dI:
	u5 = m.Env.PyObject_GetAttr(m, bq, lu)
	a = m.M
	aW = u5
	goto dJ
c9:
	hU = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < lE {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = lE + 1
dR:
	lF = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < lF {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = lF + 1
dS:
	lG = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < lG {
		goto bj
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lH
	if lH != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bj:
	e6 = hU
	hW = hV
	lI = b + 144
	lJ = 2
	goto da
bk:
	rx = 0
	g6 = rl
	g7 = rx
	g8 = rm
	g9 = ro
	ha = rp
	hb = rq
	hc = rr
	hd = rs
	he = rt
	hf = f
	hg = n
	hh = k
	hi = l
	hj = j
	hk = i
	hl = h
	hm = g
	hn = e
	ho = c
	hp = d
	hq = rn
	hr = ru
	ea = rv
	hs = rx
	ht = rw
	goto r
bl:
	iP = 0
	rl = rc
	rm = iP
	rn = rd
	ro = re
	rp = rf
	rq = rg
	rr = rh
	rs = ri
	rt = rj
	ru = iP
	rv = rk
	rw = iP
	goto bk
bm:
	if 1073741823 < hX {
		gD = gA
		U = gB
		e8 = gC
		goto aa
	}
	lT = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lT
	if lT != 0 {
		gD = gA
		U = gB
		e8 = gC
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	gD = gA
	U = gB
	e8 = gC
	goto aa
dc:
	lQ = 620
	lR = 0
	gz = m.Env.PyObject_GetIter(m, aC)
	a = m.M
	if gz != 0 {
		goto dT
	}
	rE = lR
	rF = lQ
	rG = f
	rH = n
	rI = aC
	goto aU
dd:
	lO = lN + 1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lO
	lP = 0
	gA = lP
	hX = lO
	gB = aC
	gC = lP
	goto bm
dT:
	va = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(va)+112))
	if lS == 0 {
		e7 = 0
		rc = e7
		rd = gz
		re = e7
		rf = e7
		rg = lR
		rh = lQ
		ri = e7
		rj = e7
		rk = aC
		goto bl
	}
	vb = *(*int32)(unsafe.Add(a, uint32(aC)))
	gA = -1
	hX = vb
	gB = gz
	gC = lS
	goto bm
ae:
	rc = X
	rd = U
	re = ag
	rf = iN
	rg = am
	rh = iO
	ri = ah
	rj = ai
	rk = ac
	goto bl
af:
	ra = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ra {
		goto bn
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = rb
	if rb != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bn:
	x8 = Fn5798(m)
	a = m.M
	if x8 != 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iJ
	x9 = m.G1
	ya = m.G34
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	yc = m.Env.PyErr_Format(m, yb, x9+55203, b+32)
	a = m.M
dU:
	iM = 0
	cZ = iM
	c0 = X
	c1 = iM
	c2 = iM
	c3 = U
	c4 = ag
	c5 = iK
	c6 = 0
	c7 = d
	c8 = am
	c9 = c
	da = 623
	db = ah
	dc = ai
	dd = f
	de = n
	df = k
	dg = l
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = d3
	goto h
bo:
	bC = q0
	bD = X
	bE = q1
	bF = q2
	bG = U
	bH = q3
	bI = q4
	bJ = q5
	bK = d
	bL = am
	bM = c
	bN = q6
	bO = q7
	bP = q8
	bQ = f
	bR = n
	bS = k
	bT = l
	bU = j
	bV = i
	bW = h
	bX = g
	bY = e
	bZ = q9
	goto g
i:
	ey = 0
	ez = X
	eA = U
	eB = af
	eC = d7
	eD = d
	eE = am
	eF = b
	eG = o
	eH = c
	eI = d8
	eJ = ae
	eK = ad
	eL = f
	eM = n
	eN = k
	eO = l
	eP = j
	eQ = i
	eR = h
	eS = g
	eT = e
	goto j
bp:
	d7 = 0
	d8 = 631
	goto i
dV:
	d7 = 0
	d8 = 633
	goto i
bq:
	if qI == 0 {
		goto u
	}
	d6 = m.Env.PyDict_New(m)
	a = m.M
	if d6 == 0 {
		goto br
	}
	xX = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[58])))
	xZ = m.Env.PyDict_SetDefaultRef(m, e, xY, d6, b+144)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aR != 0 {
		goto dW
	}
	qJ = 0
	fP = qJ
	fQ = X
	fR = d6
	fS = U
	fT = af
	fU = qJ
	fV = d
	fW = am
	fX = b
	fY = o
	fZ = c
	f0 = 633
	f1 = ae
	f2 = ad
	f3 = f
	f4 = n
	f5 = k
	f6 = l
	f7 = j
	f8 = i
	f9 = h
	ga = g
	gb = e
	goto U
bs:
	qH = 0
	dn = qx
	do = qy
	dp = qH
	dq = qH
	dr = qz
	ds = qA
	dt = qB
	du = qC
	dv = d
	dw = qD
	dx = b
	dy = o
	dz = c
	dA = qE
	dB = qF
	dC = qG
	dD = f
	dE = n
	dF = k
	dG = l
	dH = j
	dI = i
	dJ = h
	dK = g
	dL = e
	goto l
bt:
	if qg == 0 {
		goto v
	}
	xM = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[59])))
	xN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qi = *(*int32)(unsafe.Add(a, uint32(xN)+72))
	if qi == 0 {
		goto dX
	}
	xO = m.T0[qi].(func(*base.Module, int32, int32) int32)(m, X, qh)
	a = m.M
	bz = xO
dY:
	if bz == 0 {
		goto bp
	}
	d5 = m.Env.PyDict_New(m)
	a = m.M
	if d5 != 0 {
		goto dZ
	}
	qj = 0
	qx = qj
	qy = X
	qz = U
	qA = af
	qB = bz
	qC = qj
	qD = am
	qE = 631
	qF = ae
	qG = ad
	goto bs
bu:
	qf = 0
	cZ = p4
	c0 = p5
	c1 = qf
	c2 = p6
	c3 = p7
	c4 = p8
	c5 = qf
	c6 = p9
	c7 = d
	c8 = qa
	c9 = c
	da = qb
	db = qc
	dc = qd
	dd = f
	de = n
	df = k
	dg = l
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = qe
	goto h
s:
	mb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < mb {
		goto bv
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = mc
	if mc != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bv:
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[56])))
	bs = Fn5692(m, vj)
	a = m.M
	if bs == 0 {
		goto bw
	}
	vk = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[57])))
	vl = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	me = *(*int32)(unsafe.Add(a, uint32(vl)+72))
	if me == 0 {
		goto d0
	}
	vm = m.T0[me].(func(*base.Module, int32, int32) int32)(m, bs, md)
	a = m.M
	aN = vm
d1:
	if aN != 0 {
		goto d2
	}
	dR = 0
	bC = dR
	bD = p
	bE = dR
	bF = dR
	bG = dR
	bH = ag
	bI = dR
	bJ = dR
	bK = d
	bL = q
	bM = c
	bN = 636
	bO = ah
	bP = ai
	bQ = f
	bR = n
	bS = k
	bT = l
	bU = j
	bV = i
	bW = h
	bX = g
	bY = e
	bZ = bs
	goto g
de:
	lY = m.T0[e8].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if lY != 0 {
		d1 = aE
		am = lY
		goto dg
	}
	lZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if lZ == 0 {
		goto s
	}
	vf = m.G15
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	vh = Fn5719(m, lZ, vg)
	a = m.M
	if vh != 0 {
		goto d3
	}
	ma = 0
	co = ma
	cp = p
	cq = U
	cr = ag
	cs = ma
	ct = d
	cu = q
	cv = b
	cw = o
	cx = c
	cy = 620
	cz = ah
	cA = ai
	cB = f
	cC = n
	cD = k
	cE = l
	cF = j
	cG = i
	cH = h
	cI = g
	cJ = e
	goto e
a0:
	*(*int32)(unsafe.Add(a, uint32(h2))) = lX + 1
	h3 = h2
	goto a1
df:
	if lU <= aE {
		goto s
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(U+16+aE<<2)))
	lW = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < lW {
		h3 = h1
		goto a1
	}
	lX = lW
	h2 = h1
	goto a0
d3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
bw:
	o9 = 0
	u = o9
	v = p
	w = ag
	x = o9
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 636
	E = ah
	F = ai
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
d0:
	vn = m.Env.PyObject_GetAttr(m, bs, md)
	a = m.M
	aN = vn
	goto d1
d2:
	mf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < mf {
		goto bx
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = mg
	if mg != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bx:
	if jM == 0 {
		goto d4
	}
	vo = m.G26
	mj = base.B2i32(l6 == vo)
d5:
	if mj == 0 {
		goto d6
	}
	mk = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < mk {
		aY = l6
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = mk + 1
	aY = l6
o:
	vp = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	vq = m.G32
	if vp == vq {
		goto d7
	}
	mp = -2147483647
	fb = aN
	h7 = 0
	mq = hY
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = h7
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	aD = Fn5695(m, fb, mq, mp)
	a = m.M
	Fn5678(m, h7)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < mr {
		goto by
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ms
	if ms != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
by:
	mt = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < mt {
		goto bz
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = mu
	if mu != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
bz:
	if aD == 0 {
		goto bw
	}
	mv = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	vr = m.G11
	if mv == vr {
		goto d9
	}
	vs = m.G13
	if mv != vs {
		goto ea
	}
d9:
	mw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if mw <= 1073741823 {
		goto eb
	}
	Q = aD
	gI = 0
	fc = 0
ag:
	mC = 0
	R = mC
	r = ag
	aF = gI
	S = mC
	s = ah
	t = ai
p:
	if fc != 0 {
		goto ec
	}
	vv = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	vw = m.G11
	mD = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if vv != vw {
		goto ed
	}
	if mD <= aF {
		goto w
	}
	vx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(vx+aF<<2)))
	mE = *(*int32)(unsafe.Add(a, uint32(h9)))
	if mE < 1073741824 {
		mG = mE
		ib = h9
		goto bA
	}
	ic = h9
bB:
	V = ic
	dW = aF + 1
ee:
	Fn5678(m, S)
	a = m.M
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[51])))
	bu = Fn5692(m, wm)
	a = m.M
	if bu != 0 {
		goto ef
	}
	nD = 0
eg:
	b0 = R
	b1 = p
	b2 = Q
	b3 = 0
	b4 = nD
	b5 = r
	b6 = V
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = 637
	cd = s
	ce = t
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
bC:
	o8 = 0
	b0 = o8
	b1 = p
	b2 = o4
	b3 = o5
	b4 = o6
	b5 = ag
	b6 = o8
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = o7
	cd = ah
	ce = ai
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
bD:
	o4 = aN
	o5 = 0
	o6 = o3
	o7 = 636
	goto bC
d4:
	mh = 0
	mi = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if mi < mh {
		o3 = mh
		goto bD
	}
	mj = mi
	goto d5
d6:
	h4 = 0
	aX = m.Env.PyList_New(m, h4)
	a = m.M
	if aX == h4 {
		o3 = h4
		goto bD
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fa {
		aY = aX
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fa + 1
	if fa == 1073741823 {
		aY = aX
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fa
	if fa != 0 {
		aY = aX
		goto o
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	aY = aX
	goto o
d7:
	h5 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	ml = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < ml {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = ml + 1
eh:
	mm = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < mm {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = mm + 1
ei:
	mn = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < mn {
		goto bE
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = mo
	if mo != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bE:
	mp = 2
	fb = h5
	h7 = h6
	mq = b + 144
	goto d8
bF:
	if 1073741823 < h8 {
		Q = gF
		gI = gG
		fc = gH
		goto ag
	}
	mB = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mB
	if mB != 0 {
		Q = gF
		gI = gG
		fc = gH
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	Q = gF
	gI = gG
	fc = gH
	goto ag
ea:
	gE = m.Env.PyObject_GetIter(m, aD)
	a = m.M
	if gE != 0 {
		goto ej
	}
	mz = 0
	co = mz
	cp = p
	cq = aD
	cr = ag
	cs = mz
	ct = d
	cu = q
	cv = b
	cw = o
	cx = c
	cy = 636
	cz = ah
	cA = ai
	cB = f
	cC = n
	cD = k
	cE = l
	cF = j
	cG = i
	cH = h
	cI = g
	cJ = e
	goto e
eb:
	mx = mw + 1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mx
	my = 0
	gF = aD
	h8 = mx
	gG = my
	gH = my
	goto bF
ej:
	vt = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	mA = *(*int32)(unsafe.Add(a, uint32(vt)+112))
	if mA == 0 {
		o4 = gE
		o5 = 0
		o6 = aD
		o7 = 636
		goto bC
	}
	vu = *(*int32)(unsafe.Add(a, uint32(aD)))
	gF = gE
	h8 = vu
	gG = -1
	gH = mA
	goto bF
bG:
	o2 = 0
	a0 = T
	a1 = p
	a2 = Q
	a3 = o2
	a4 = o2
	a5 = oY
	a6 = V
	a7 = d
	a8 = q
	a9 = b
	ba = o
	bb = c
	bc = oZ
	bd = o0
	be = o1
	bf = f
	bg = n
	bh = k
	bi = l
	bj = j
	bk = i
	bl = h
	bm = g
	bn = e
	goto c
bH:
	a0 = T
	a1 = p
	a2 = Q
	a3 = nX
	a4 = W
	a5 = r
	a6 = V
	a7 = d
	a8 = q
	a9 = b
	ba = o
	bb = c
	bc = in
	bd = s
	be = t
	bf = f
	bg = n
	bh = k
	bi = l
	bj = j
	bk = i
	bl = h
	bm = g
	bn = e
	goto c
ah:
	oW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < oW {
		goto bI
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = oX
	if oX != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bI:
	xc = Fn5798(m)
	a = m.M
	if xc != 0 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iu
	xd = m.G1
	xe = m.G34
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	xg = m.Env.PyErr_Format(m, xf, xd+55203, b+80)
	a = m.M
ek:
	cZ = T
	c0 = p
	c1 = Q
	c2 = iw
	c3 = 0
	c4 = r
	c5 = 0
	c6 = V
	c7 = d
	c8 = q
	c9 = c
	da = 639
	db = s
	dc = t
	dd = f
	de = n
	df = k
	dg = l
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = dX
	goto h
bJ:
	oY = Z
	oZ = oV
	o0 = aa
	o1 = ab
	goto bG
el:
	a0 = T
	a1 = p
	a2 = Q
	a3 = cV
	a4 = 0
	a5 = Z
	a6 = V
	a7 = d
	a8 = q
	a9 = b
	ba = o
	bb = c
	bc = cW
	bd = aa
	be = ab
	bf = f
	bg = n
	bh = k
	bi = l
	bj = j
	bk = i
	bl = h
	bm = g
	bn = e
	goto c
w:
	mK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mK {
		goto bK
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mL
	if mL != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bK:
	vB = m.G26
	if f == vB {
		goto bL
	}
	vC = m.G14
	if f == vC {
		goto bL
	}
	vD = m.G5
	if f != vD {
		goto em
	}
bL:
	vE = m.G26
	mN = base.B2i32(f == vE)
en:
	if mN == 0 {
		goto x
	}
	fd = 0
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == fd {
		gL = fd
		gM = fd
		gN = fd
		goto ai
	}
	gJ = 0
	ar = m.Env.PySequence_List(m, f)
	a = m.M
	if ar == gJ {
		gL = gJ
		gM = gJ
		gN = gJ
		goto ai
	}
	mO = 0
	vF = m.Env.PyList_Sort(m, ar)
	a = m.M
	if mO <= vF {
		goto eo
	}
	gL = 0
	gM = ar
	gN = mO
ai:
	Fn5678(m, gL)
	a = m.M
	cZ = R
	c0 = p
	c1 = bt
	c2 = 0
	c3 = gM
	c4 = r
	c5 = fd
	c6 = S
	c7 = d
	c8 = q
	c9 = c
	da = 653
	db = s
	dc = t
	dd = f
	de = n
	df = k
	dg = l
	dh = j
	di = i
	dj = h
	dk = g
	dl = e
	dm = gN
	goto h
ec:
	mH = m.T0[fc].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	if mH != 0 {
		V = mH
		dW = aF
		goto ee
	}
	mI = m.Env.PyErr_Occurred(m)
	a = m.M
	if mI == 0 {
		goto w
	}
	vy = m.G15
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = Fn5719(m, mI, vz)
	a = m.M
	if vA != 0 {
		goto ep
	}
	mJ = 0
	b0 = R
	b1 = p
	b2 = Q
	b3 = mJ
	b4 = mJ
	b5 = r
	b6 = S
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = 636
	cd = s
	ce = t
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
bA:
	*(*int32)(unsafe.Add(a, uint32(ib))) = mG + 1
	ic = ib
	goto bB
ed:
	if mD <= aF {
		goto w
	}
	ia = *(*int32)(unsafe.Add(a, uint32(Q+16+aF<<2)))
	mF = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < mF {
		ic = ia
		goto bB
	}
	mG = mF
	ib = ia
	goto bA
ep:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
em:
	mM = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= mM {
		mN = mM
		goto en
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 652
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
bM:
	gL = cP
	gM = nt
	gN = ar
	goto ai
x:
	vN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if vN == 0 {
		goto bN
	}
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[60])))
	vQ = m.Env.PyDict_SetItem(m, d, vP, e)
	a = m.M
	if 0 <= vQ {
		goto bN
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 655
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
eo:
	fe = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fe {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fe + 1
	if fe == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aj:
	mP = 0
	vG = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if vG < 1 {
		mX = mP
		goto bO
	}
	mQ = 0
	mR = mP
	id = mQ
	mS = mQ
eq:
	vH = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	cP = *(*int32)(unsafe.Add(a, uint32(vH+id)))
	mT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < mT {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = mT + 1
er:
	Fn5678(m, mR)
	a = m.M
	dS = Fn5833(m, f, cP)
	a = m.M
	if dS != 0 {
		goto es
	}
	nt = 0
	goto bM
bO:
	mY = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < mY {
		goto bP
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = mZ
	if mZ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bP:
	Fn5678(m, mX)
	a = m.M
	m0 = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[61])))
	vM = m.Env.PyDict_SetItem(m, e, vL, bt)
	a = m.M
	if m0 <= vM {
		goto et
	}
	b0 = R
	b1 = p
	b2 = bt
	b3 = 0
	b4 = m0
	b5 = r
	b6 = S
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = 653
	cd = s
	ce = t
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
eu:
	mX = cP
	goto bO
es:
	vI = m.Env.PyDict_SetItem(m, bt, cP, dS)
	a = m.M
	if vI != 0 {
		nt = dS
		goto bM
	}
	mU = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mU {
		goto bQ
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = mV
	if mV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bQ:
	mW = mS + 1
	vJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if mW < vJ {
		mR = cP
		id = id + 4
		mS = mW
		goto eq
	}
	goto eu
et:
	m1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < m1 {
		goto x
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = m2
	if m2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	goto x
bN:
	vR = m.G1
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[62])))
	vT = m.Env.PyDict_SetItem(m, d, vS, g)
	a = m.M
	if !(0 <= vT) {
		u = R
		v = p
		w = r
		x = S
		y = d
		z = q
		A = b
		B = o
		C = c
		D = 656
		E = s
		F = t
		G = f
		H = n
		I = k
		J = l
		K = j
		L = i
		N = h
		O = g
		P = e
		goto a
	}
	vU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if vU == 0 {
		goto ev
	}
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[63])))
	vX = m.Env.PyDict_SetItem(m, d, vW, h)
	a = m.M
	if !(0 <= vX) {
		u = R
		v = p
		w = r
		x = S
		y = d
		z = q
		A = b
		B = o
		C = c
		D = 658
		E = s
		F = t
		G = f
		H = n
		I = k
		J = l
		K = j
		L = i
		N = h
		O = g
		P = e
		goto a
	}
ev:
	vY = m.G26
	if l7 == vY {
		goto bR
	}
	vZ = m.G14
	if l7 == vZ {
		goto bR
	}
	v0 = m.G5
	if l7 != v0 {
		goto ew
	}
bR:
	v1 = m.G26
	m4 = base.B2i32(l7 == v1)
ex:
	if m4 == 0 {
		goto bS
	}
	v2 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[64])))
	v4 = m.Env.PyDict_SetItem(m, d, v3, l7)
	a = m.M
	if 0 <= v4 {
		goto bS
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 660
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
ew:
	m3 = m.Env.PyObject_IsTrue(m, l7)
	a = m.M
	if 0 <= m3 {
		m4 = m3
		goto ex
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 659
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
bS:
	v5 = m.G26
	if l13 == v5 {
		goto bT
	}
	v6 = m.G14
	if l13 == v6 {
		goto bT
	}
	v7 = m.G5
	if l13 != v7 {
		goto ey
	}
bT:
	v8 = m.G26
	m6 = base.B2i32(l13 == v8)
ez:
	if m6 == 0 {
		goto bU
	}
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[65])))
	wb = m.Env.PyDict_SetItem(m, d, wa, l13)
	a = m.M
	if 0 <= wb {
		goto bU
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 662
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
ey:
	m5 = m.Env.PyObject_IsTrue(m, l13)
	a = m.M
	if 0 <= m5 {
		m6 = m5
		goto ez
	}
	u = R
	v = p
	w = r
	x = S
	y = d
	z = q
	A = b
	B = o
	C = c
	D = 661
	E = s
	F = t
	G = f
	H = n
	I = k
	J = l
	K = j
	L = i
	N = h
	O = g
	P = e
	goto a
bU:
	wc = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[66])))
	aG = Fn5692(m, wd)
	a = m.M
	if aG == 0 {
		u = R
		v = p
		w = r
		x = S
		y = d
		z = q
		A = b
		B = o
		C = c
		D = 663
		E = s
		F = t
		G = f
		H = n
		I = k
		J = l
		K = j
		L = i
		N = h
		O = g
		P = e
		goto a
	}
	we = m.G1
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[67])))
	cQ = Fn5692(m, wf)
	a = m.M
	if cQ == 0 {
		co = R
		cp = p
		cq = aG
		cr = r
		cs = S
		ct = d
		cu = q
		cv = b
		cw = o
		cx = c
		cy = 663
		cz = s
		cA = t
		cB = f
		cC = n
		cD = k
		cE = l
		cF = j
		cG = i
		cH = h
		cI = g
		cJ = e
		goto e
	}
	dT = m.Env.PyDict_Copy(m, d)
	a = m.M
	if dT == 0 {
		qx = R
		qy = p
		qz = aG
		qA = r
		qB = cQ
		qC = S
		qD = q
		qE = 663
		qF = s
		qG = t
		goto bs
	}
	wg = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[68])))
	dU = Fn5731(m, cQ, wh, dT)
	a = m.M
	if dU == 0 {
		rl = p
		rm = cQ
		rn = aG
		ro = r
		rp = S
		rq = q
		rr = 663
		rs = s
		rt = t
		ru = 0
		rv = dT
		rw = R
		goto bk
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < m7 {
		goto bV
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = m8
	if m8 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bV:
	m9 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < m9 {
		goto bW
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = na
	if na != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bW:
	wi = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	wj = m.G32
	if wi == wj {
		goto eA
	}
	nf = -2147483647
	dV = aG
	gK = 0
	ng = hZ
eB:
	nh = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gK
	wk = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[69])))
	if cR == 0 {
		nq = dU
		nr = dV
		ns = gK
		goto eC
	}
	ni = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ni {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ni + 1
eD:
	nj = m.Env.PyObject_Vectorcall(m, dV, ng, nf, cR)
	a = m.M
	Fn5678(m, gK)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < nk {
		goto bX
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = nl
	if nl != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
bX:
	nm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nm {
		goto bY
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nn
	if nn != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bY:
	no = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < no {
		goto bZ
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = np
	if np != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bZ:
	if nj != 0 {
		goto eE
	}
	ih = 0
	nq = ih
	nr = ih
	ns = ih
eC:
	p4 = R
	p5 = p
	p6 = nq
	p7 = nr
	p8 = r
	p9 = S
	qa = q
	qb = 663
	qc = s
	qd = t
	qe = ns
	goto bu
eA:
	ie = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	nb = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < nb {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = nb + 1
eF:
	nc = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < nc {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = nc + 1
eG:
	nd = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nd {
		goto b0
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ne
	if ne != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
b0:
	nf = 2
	dV = ie
	gK = ig
	ng = b + 144
	goto eB
eE:
	gc = R
	gd = p
	ge = r
	gf = S
	gg = d
	gh = q
	sG = b
	sH = nj
	gi = c
	gj = s
	gk = t
	gl = f
	gm = n
	gn = k
	gp = l
	gq = j
	gr = i
	gs = h
	gt = g
	gu = e
	goto cA
eH:
	Fn5678(m, R)
	a = m.M
	wp = m.G5
	if T == wp {
		R = T
		aF = dW
		S = V
		goto p
	}
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[70])))
	bv = Fn5692(m, wr)
	a = m.M
	if bv != 0 {
		goto eI
	}
	b0 = T
	b1 = p
	b2 = Q
	b3 = 0
	b4 = nC
	b5 = r
	b6 = V
	b7 = d
	b8 = q
	b9 = b
	ca = o
	cb = c
	cc = 639
	cd = s
	ce = t
	cf = f
	cg = n
	ch = k
	ci = l
	cj = j
	ck = i
	cl = h
	cm = g
	cn = e
	goto f
ef:
	wn = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	wo = m.G32
	if wn == wo {
		goto eJ
	}
	ff = bu
	ik = 0
	ny = -2147483647
	nz = hY
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ik
	T = Fn5695(m, ff, nz, ny)
	a = m.M
	Fn5678(m, ik)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < nA {
		goto b1
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = nB
	if nB != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
b1:
	nC = 0
	if T != 0 {
		goto eH
	}
	nD = nC
	goto eg
eJ:
	ii = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	nu = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < nu {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(ij))) = nu + 1
eL:
	nv = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < nv {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(ii))) = nv + 1
eM:
	nw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < nw {
		goto b2
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = nx
	if nx != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
b2:
	ff = ii
	ik = ij
	ny = 2
	nz = b + 144
	goto eK
eI:
	ws = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	wt = m.G32
	if ws == wt {
		goto eN
	}
	nI = -2147483648
	nJ = hZ
	cS = bv
	fg = 0
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l12
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fg
	wu = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[71])))
	if cT == 0 {
		goto eP
	}
	nK = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nK {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = nK + 1
eQ:
	W = m.Env.PyObject_Vectorcall(m, cS, nJ, nI, cT)
	a = m.M
	Fn5678(m, fg)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < nL {
		goto b3
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = nM
	if nM != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
b3:
	nN = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nN {
		goto b4
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = nO
	if nO != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
b4:
	in = 639
	if W == 0 {
		oY = r
		oZ = in
		o0 = s
		o1 = t
		goto bG
	}
	nP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	wv = m.G13
	if nP == wv {
		goto eR
	}
	ww = m.G11
	if nP != ww {
		goto eS
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if nQ != 3 {
		fh = nQ
		goto b5
	}
	nR = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(nR)))
	nS = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < nS {
		io = nR
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = nS + 1
	wx = *(*int32)(unsafe.Add(a, uint32(W)+12))
	io = wx
eT:
	gP = *(*int32)(unsafe.Add(a, uint32(io)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < nT {
		nU = io
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(gP))) = nT + 1
	wy = *(*int32)(unsafe.Add(a, uint32(W)+12))
	nU = wy
eU:
	ip = *(*int32)(unsafe.Add(a, uint32(nU)+8))
	nV = *(*int32)(unsafe.Add(a, uint32(ip)))
	if nV <= 1073741823 {
		n3 = nV
		ir = ip
		n4 = gP
		n5 = gO
		goto b6
	}
	fi = ip
	fj = gP
	fk = gO
b7:
	n6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < n6 {
		Z = fi
		aa = fj
		ab = fk
		goto y
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = n7
	if n7 == 0 {
		oe = W
		of = fi
		og = fj
		oh = fk
		goto b8
	}
	Z = fi
	aa = fj
	ab = fk
y:
	Fn5678(m, t)
	a = m.M
	Fn5678(m, s)
	a = m.M
	Fn5678(m, r)
	a = m.M
	wM = m.G26
	if ab == wM {
		goto b9
	}
	wN = m.G14
	if ab == wN {
		goto b9
	}
	wO = m.G5
	if ab != wO {
		goto eV
	}
b9:
	wP = m.G26
	ol = base.B2i32(ab == wP)
eW:
	if ol == 0 {
		goto z
	}
	wQ = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[59])))
	wR = *(*int32)(unsafe.Add(a, uint32(T)+4))
	on = *(*int32)(unsafe.Add(a, uint32(wR)+72))
	if on == 0 {
		goto eX
	}
	wS = m.T0[on].(func(*base.Module, int32, int32) int32)(m, T, om)
	a = m.M
	bw = wS
eY:
	oo = 647
	if bw == 0 {
		oV = oo
		goto bJ
	}
	dZ = m.Env.PyDict_New(m)
	a = m.M
	if dZ == 0 {
		cV = bw
		cW = oo
		goto d
	}
	wU = m.Env.PyDict_SetDefaultRef(m, h, bw, dZ, b+144)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aO != 0 {
		goto eZ
	}
	op = 0
	bC = T
	bD = p
	bE = Q
	bF = bw
	bG = op
	bH = Z
	bI = op
	bJ = V
	bK = d
	bL = q
	bM = c
	bN = 647
	bO = aa
	bP = ab
	bQ = f
	bR = n
	bS = k
	bT = l
	bU = j
	bV = i
	bW = h
	bX = g
	bY = e
	bZ = dZ
	goto g
eN:
	il = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	im = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	nE = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < nE {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(im))) = nE + 1
e0:
	nF = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < nF {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = nF + 1
e1:
	nG = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < nG {
		goto ca
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = nH
	if nH != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ca:
	nI = 1
	nJ = b + 144
	cS = il
	fg = im
	goto eO
d:
	goto el
eP:
	cU = 0
	ok = 639
	if fg == cU {
		bC = T
		bD = p
		bE = Q
		bF = cU
		bG = cU
		bH = r
		bI = cU
		bJ = V
		bK = d
		bL = q
		bM = c
		bN = ok
		bO = s
		bP = t
		bQ = f
		bR = n
		bS = k
		bT = l
		bU = j
		bV = i
		bW = h
		bX = g
		bY = e
		bZ = cS
		goto g
	}
	g6 = p
	g7 = Q
	g8 = cU
	g9 = r
	ha = V
	hb = q
	hc = ok
	hd = s
	he = t
	hf = f
	hg = n
	hh = k
	hi = l
	hj = j
	hk = i
	hl = h
	hm = g
	hn = e
	ho = c
	hp = d
	hq = cU
	hr = cS
	ea = fg
	hs = cU
	ht = T
	goto r
b8:
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
	Z = of
	aa = og
	ab = oh
	goto y
e2:
	n8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < n8 {
		goto cb
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = n9
	if n9 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cb:
	wG = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(wH)+112))
	dX = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if dX != 0 {
		goto e3
	}
	oa = 0
	iu = wG + 29034
	iv = oa
	iw = oa
	goto ah
cc:
	a0 = T
	a1 = p
	a2 = Q
	a3 = 0
	a4 = W
	a5 = r
	a6 = V
	a7 = d
	a8 = q
	a9 = b
	ba = o
	bb = c
	bc = in
	bd = s
	be = t
	bf = f
	bg = n
	bh = k
	bi = l
	bj = j
	bk = i
	bl = h
	bm = g
	bn = e
	goto c
eS:
	au = m.Env.PyObject_GetIter(m, W)
	a = m.M
	if au != 0 {
		goto e2
	}
	goto cc
b6:
	*(*int32)(unsafe.Add(a, uint32(ir))) = n3 + 1
	fi = ir
	fj = n4
	fk = n5
	goto b7
e4:
	gQ = *(*int32)(unsafe.Add(a, uint32(W)+16))
	n0 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < n0 {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = n0 + 1
e5:
	gR = *(*int32)(unsafe.Add(a, uint32(W)+20))
	n1 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < n1 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = n1 + 1
e6:
	iq = *(*int32)(unsafe.Add(a, uint32(W)+24))
	n2 = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741824 <= n2 {
		fi = iq
		fj = gR
		fk = gQ
		goto b7
	}
	n3 = n2
	ir = iq
	n4 = gR
	n5 = gQ
	goto b6
b5:
	if fh < 4 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	wz = m.G1
	wA = m.G34
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = m.Env.PyErr_Format(m, wB, wz+106052, b+48)
	a = m.M
	goto cc
eR:
	nW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if nW == 3 {
		goto e4
	}
	fh = nW
	goto b5
e7:
	nX = 0
	if fh < nX {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fh
	nY = m.G1
	if fh == 1 {
		goto e8
	}
	nZ = 29034
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nY + nZ
	wD = m.G34
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	wF = m.Env.PyErr_Format(m, wE, nY+55203, b+64)
	a = m.M
	goto bH
e8:
	nZ = 106588
	goto e9
e3:
	wI = m.G1
	dY = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if dY == 0 {
		iu = wI + 106588
		iv = 1
		iw = 0
		goto ah
	}
	wJ = m.G1
	fl = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if fl == 0 {
		iu = wJ + 29034
		iv = 2
		iw = dY
		goto ah
	}
	ob = 0
	wK = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	wL = Fn5795(m, wK, 3)
	a = m.M
	if !(ob <= wL) {
		g6 = p
		g7 = Q
		g8 = au
		g9 = r
		ha = V
		hb = q
		hc = 639
		hd = s
		he = t
		hf = f
		hg = n
		hh = k
		hi = l
		hj = j
		hk = i
		hl = h
		hm = g
		hn = e
		ho = c
		hp = d
		hq = ob
		hr = dX
		ea = fl
		hs = dY
		ht = T
		goto r
	}
	oc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < oc {
		Z = fl
		aa = dY
		ab = dX
		goto y
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = od
	if od != 0 {
		Z = fl
		aa = dY
		ab = dX
		goto y
	}
	oe = au
	of = fl
	og = dY
	oh = dX
	goto b8
eV:
	oi = 0
	oj = m.Env.PyObject_IsTrue(m, ab)
	a = m.M
	if oi <= oj {
		ol = oj
		goto eW
	}
	cV = oi
	cW = 646
	goto d
z:
	wX = m.G26
	if aa == wX {
		goto cd
	}
	wY = m.G14
	if aa == wY {
		goto cd
	}
	wZ = m.G5
	if aa != wZ {
		goto fa
	}
cd:
	w0 = m.G26
	oD = base.B2i32(aa == w0)
fb:
	if oD == 0 {
		goto A
	}
	d0 = m.Env.PyDict_New(m)
	a = m.M
	if d0 != 0 {
		goto fc
	}
	oV = 649
	goto bJ
eX:
	wT = m.Env.PyObject_GetAttr(m, T, om)
	a = m.M
	bw = wT
	goto eY
eZ:
	oq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < oq {
		goto ce
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = or
	if or != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ce:
	os = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < os {
		goto cf
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ot
	if ot != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cf:
	ou = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ou {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ou + 1
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ab
	wV = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aO
	gT = m.Env.PyObject_VectorcallMethod(m, wW, b+144, int32(-2147483646), int32(0))
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ov {
		goto ak
	}
	is = ov + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = is
	if is != 0 {
		ox = is
		goto fe
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ow {
		goto ak
	}
	ox = ow
fe:
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = oy
	if oy != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ak:
	if gT == 0 {
		cV = 0
		cW = 647
		goto d
	}
	oz = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < oz {
		goto z
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = oA
	if oA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	goto z
fa:
	oB = 0
	oC = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if oB <= oC {
		oD = oC
		goto fb
	}
	cV = oB
	cW = 648
	goto d
A:
	w6 = m.G26
	if Z == w6 {
		goto cg
	}
	w7 = m.G14
	if Z == w7 {
		goto cg
	}
	w8 = m.G5
	if Z != w8 {
		goto ff
	}
cg:
	w9 = m.G26
	oQ = base.B2i32(Z == w9)
fg:
	if oQ == 0 {
		R = T
		r = Z
		aF = dW
		S = V
		s = aa
		t = ab
		goto p
	}
	oR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < oR {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = oR + 1
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	oS = 0
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[72])))
	gV = m.Env.PyObject_VectorcallMethod(m, xb, b+144, int32(-2147483646), oS)
	a = m.M
	Fn5678(m, f)
	a = m.M
	if gV != 0 {
		goto fi
	}
	cV = oS
	cW = 651
	goto d
fc:
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[58])))
	w3 = m.Env.PyDict_SetDefaultRef(m, e, w2, d0, b+144)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aP == 0 {
		oE = 0
		r5 = p
		r6 = Q
		r7 = oE
		r8 = Z
		r9 = V
		sa = q
		sb = 649
		sc = aa
		sd = ab
		se = f
		sf = n
		sg = k
		sh = l
		si = j
		sj = i
		sk = h
		sl = g
		sm = e
		sn = c
		so = d
		sp = oE
		sq = d0
		sr = T
		goto as
	}
	oF = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < oF {
		goto ch
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = oG
	if oG != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ch:
	oH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oH {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = oH + 1
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aP
	gU = m.Env.PyObject_VectorcallMethod(m, w5, b+144, int32(-2147483646), int32(0))
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oI {
		goto al
	}
	it = oI + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = it
	if it != 0 {
		oK = it
		goto fk
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < oJ {
		goto al
	}
	oK = oJ
fk:
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = oL
	if oL != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
al:
	if gU == 0 {
		cV = 0
		cW = 649
		goto d
	}
	oM = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < oM {
		goto A
	}
	oN = oM + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = oN
	if oN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
	goto A
ff:
	oO = 0
	oP = m.Env.PyObject_IsTrue(m, Z)
	a = m.M
	if oO <= oP {
		oQ = oP
		goto fg
	}
	cV = oO
	cW = 650
	goto d
fi:
	oT = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < oT {
		R = T
		r = Z
		aF = dW
		S = V
		s = aa
		t = ab
		goto p
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = oU
	if oU != 0 {
		R = T
		r = Z
		aF = dW
		S = V
		s = aa
		t = ab
		goto p
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
	R = T
	r = Z
	aF = dW
	S = V
	s = aa
	t = ab
	goto p
fl:
	Fn5678(m, p)
	a = m.M
	xl = m.G5
	if X == xl {
		aE = d1
		p = X
		q = am
		goto n
	}
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[70])))
	by = Fn5692(m, xn)
	a = m.M
	if by != 0 {
		goto fm
	}
	co = 0
	cp = X
	cq = U
	cr = ag
	cs = pi
	ct = d
	cu = am
	cv = b
	cw = o
	cx = c
	cy = 623
	cz = ah
	cA = ai
	cB = f
	cC = n
	cD = k
	cE = l
	cF = j
	cG = i
	cH = h
	cI = g
	cJ = e
	goto e
dh:
	xj = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	xk = m.G32
	if xj == xk {
		goto fn
	}
	fm = bx
	pe = hY
	iz = 0
	pf = -2147483647
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = iz
	X = Fn5695(m, fm, pe, pf)
	a = m.M
	Fn5678(m, iz)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < pg {
		goto ci
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = ph
	if ph != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ci:
	pi = 0
	if X != 0 {
		goto fl
	}
	pj = pi
	goto di
fn:
	ix = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	pa = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < pa {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(iy))) = pa + 1
fp:
	pb = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < pb {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = pb + 1
fq:
	pc = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pc {
		goto cj
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pd
	if pd != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cj:
	fm = ix
	pe = b + 144
	iz = iy
	pf = 2
	goto fo
fm:
	xo = *(*int32)(unsafe.Add(a, uint32(by)+4))
	xp = m.G32
	if xo == xp {
		goto fr
	}
	po = hZ
	gW = 0
	pp = -2147483648
	d2 = by
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l12
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gW
	xq = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[71])))
	if cX == 0 {
		pw = gW
		px = d2
		goto ft
	}
	pq = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pq {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = pq + 1
fu:
	ac = m.Env.PyObject_Vectorcall(m, d2, po, pp, cX)
	a = m.M
	Fn5678(m, gW)
	a = m.M
	pr = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < pr {
		goto ck
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ps
	if ps != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ck:
	pt = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < pt {
		goto cl
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = pu
	if pu != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
cl:
	if ac != 0 {
		goto fv
	}
	pv = 0
	pw = pv
	px = pv
ft:
	py = 0
	p4 = py
	p5 = X
	p6 = pw
	p7 = U
	p8 = ag
	p9 = py
	qa = am
	qb = 623
	qc = ah
	qd = ai
	qe = px
	goto bu
fr:
	iA = *(*int32)(unsafe.Add(a, uint32(by)+8))
	iB = *(*int32)(unsafe.Add(a, uint32(by)+12))
	pk = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < pk {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = pk + 1
fw:
	pl = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < pl {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = pl + 1
fx:
	pm = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pm {
		goto cm
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pn
	if pn != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
cm:
	po = b + 144
	gW = iB
	pp = 1
	d2 = iA
	goto fs
fv:
	pz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	xr = m.G13
	if pz == xr {
		goto fy
	}
	xs = m.G11
	if pz != xs {
		goto fz
	}
	pA = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if pA != 3 {
		fn = pA
		goto cn
	}
	pB = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(pB)))
	pC = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < pC {
		iC = pB
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(gX))) = pC + 1
	xt = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	iC = xt
fA:
	gY = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	pD = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < pD {
		pE = iC
		goto fB
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = pD + 1
	xu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	pE = xu
fB:
	iD = *(*int32)(unsafe.Add(a, uint32(pE)+8))
	pF = *(*int32)(unsafe.Add(a, uint32(iD)))
	if pF <= 1073741823 {
		pN = pF
		pO = gX
		pP = gY
		iG = iD
		goto co
	}
	fo = gX
	fp = gY
	fq = iD
cp:
	pQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < pQ {
		ad = fo
		ae = fp
		af = fq
		goto B
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = pR
	if pR == 0 {
		pY = ac
		pZ = fo
		p0 = fp
		p1 = fq
		goto cq
	}
	ad = fo
	ae = fp
	af = fq
B:
	Fn5678(m, ai)
	a = m.M
	Fn5678(m, ah)
	a = m.M
	Fn5678(m, ag)
	a = m.M
	xI = m.G26
	if ad == xI {
		goto cr
	}
	xJ = m.G14
	if ad == xJ {
		goto cr
	}
	xK = m.G5
	if ad != xK {
		goto fC
	}
cr:
	xL = m.G26
	qg = base.B2i32(ad == xL)
	goto bt
cq:
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
	ad = pZ
	ae = p0
	af = p1
	goto B
fD:
	pS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < pS {
		goto cs
	}
	pT = pS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = pT
	if pT != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cs:
	xC = m.G1
	pU = 0
	xD = *(*int32)(unsafe.Add(a, uint32(av)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(xD)+112))
	d3 = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if d3 != 0 {
		goto fE
	}
	iJ = xC + 29034
	iK = pU
	iL = 0
	goto af
ct:
	iN = 0
	iO = 623
	goto ae
fz:
	av = m.Env.PyObject_GetIter(m, ac)
	a = m.M
	if av != 0 {
		goto fD
	}
	goto ct
co:
	*(*int32)(unsafe.Add(a, uint32(iG))) = pN + 1
	fo = pO
	fp = pP
	fq = iG
	goto cp
fF:
	gZ = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	pK = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < pK {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = pK + 1
fG:
	g0 = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	pL = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < pL {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = pL + 1
fH:
	iF = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	pM = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741824 <= pM {
		fo = gZ
		fp = g0
		fq = iF
		goto cp
	}
	pN = pM
	pO = gZ
	pP = g0
	iG = iF
	goto co
cn:
	if fn < 4 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	xv = m.G1
	xw = m.G34
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	xy = m.Env.PyErr_Format(m, xx, xv+106052, b)
	a = m.M
	goto ct
fy:
	pG = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if pG == 3 {
		goto fF
	}
	fn = pG
	goto cn
fI:
	iE = 0
	pH = 623
	if fn < iE {
		iN = iE
		iO = pH
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fn
	pI = m.G1
	if fn == 1 {
		goto fJ
	}
	pJ = 29034
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pI + pJ
	xz = m.G34
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	xB = m.Env.PyErr_Format(m, xA, pI+55203, b+16)
	a = m.M
	iN = iE
	iO = pH
	goto ae
fJ:
	pJ = 106588
	goto fK
fE:
	xE = m.G1
	d4 = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if d4 == 0 {
		iJ = xE + 106588
		iK = pU
		iL = 1
		goto af
	}
	xF = m.G1
	fr = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if fr == 0 {
		iJ = xF + 29034
		iK = d4
		iL = 2
		goto af
	}
	pV = 0
	xG = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	xH = Fn5795(m, xG, 3)
	a = m.M
	if !(pV <= xH) {
		q0 = 0
		q1 = av
		q2 = fr
		q3 = ag
		q4 = d4
		q5 = pV
		q6 = 623
		q7 = ah
		q8 = ai
		q9 = d3
		goto bo
	}
	pW = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < pW {
		ad = d3
		ae = d4
		af = fr
		goto B
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = pX
	if pX != 0 {
		ad = d3
		ae = d4
		af = fr
		goto B
	}
	pY = av
	pZ = d3
	p0 = d4
	p1 = fr
	goto cq
fC:
	p2 = 0
	p3 = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	if p2 <= p3 {
		qg = p3
		goto bt
	}
	d7 = p2
	d8 = 630
	goto i
v:
	xT = m.G26
	if ae == xT {
		goto cu
	}
	xU = m.G14
	if ae == xU {
		goto cu
	}
	xV = m.G5
	if ae != xV {
		goto fL
	}
cu:
	xW = m.G26
	qI = base.B2i32(ae == xW)
	goto bq
dX:
	xP = m.Env.PyObject_GetAttr(m, X, qh)
	a = m.M
	bz = xP
	goto dY
dZ:
	xQ = m.Env.PyDict_SetDefaultRef(m, g, bz, d5, b+144)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aQ == 0 {
		g2 = 0
		q0 = g2
		q1 = g2
		q2 = g2
		q3 = af
		q4 = bz
		q5 = g2
		q6 = 631
		q7 = ae
		q8 = ad
		q9 = d5
		goto bo
	}
	qk = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qk {
		goto cv
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ql
	if ql != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cv:
	qm = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < qm {
		goto cw
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = qn
	if qn != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
cw:
	qo = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qo {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qo + 1
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ad
	xR = m.G1
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	g3 = m.Env.PyObject_VectorcallMethod(m, xS, b+144, int32(-2147483646), int32(0))
	a = m.M
	qp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qp {
		goto am
	}
	iH = qp + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iH
	if iH != 0 {
		qr = iH
		goto fN
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	qq = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qq {
		goto am
	}
	qr = qq
fN:
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qs
	if qs != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
am:
	if g3 == 0 {
		goto bp
	}
	qt = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < qt {
		goto v
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = qu
	if qu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	goto v
fL:
	qv = 0
	qw = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if qv <= qw {
		qI = qw
		goto bq
	}
	d7 = qv
	d8 = 632
	goto i
br:
	goto dV
u:
	x2 = m.G26
	if af == x2 {
		goto cx
	}
	x3 = m.G14
	if af == x3 {
		goto cx
	}
	x4 = m.G5
	if af != x4 {
		goto fO
	}
cx:
	x5 = m.G26
	qV = base.B2i32(af == x5)
fP:
	if qV == 0 {
		aE = d1
		p = X
		ag = af
		q = am
		ah = ae
		ai = ad
		goto n
	}
	qW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qW {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = qW + 1
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = f
	qX = 0
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[72])))
	g5 = m.Env.PyObject_VectorcallMethod(m, x7, b+144, int32(-2147483646), qX)
	a = m.M
	Fn5678(m, f)
	a = m.M
	if g5 != 0 {
		goto fR
	}
	d7 = qX
	d8 = 635
	goto i
dW:
	qK = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < qK {
		goto cy
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = qL
	if qL != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
cy:
	qM = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qM {
		goto fS
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = qM + 1
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ae
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	g4 = m.Env.PyObject_VectorcallMethod(m, x1, b+144, int32(-2147483646), int32(0))
	a = m.M
	qN = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qN {
		goto an
	}
	iI = qN + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iI
	if iI != 0 {
		qP = iI
		goto fT
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	qO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qO {
		goto an
	}
	qP = qO
fT:
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = qQ
	if qQ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
an:
	if g4 == 0 {
		goto br
	}
	qR = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < qR {
		goto u
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = qS
	if qS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
	goto u
fO:
	qT = 0
	qU = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if qT <= qU {
		qV = qU
		goto fP
	}
	d7 = qT
	d8 = 634
	goto i
fR:
	qY = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < qY {
		aE = d1
		p = X
		ag = af
		q = am
		ah = ae
		ai = ad
		goto n
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = qZ
	if qZ != 0 {
		aE = d1
		p = X
		ag = af
		q = am
		ah = ae
		ai = ad
		goto n
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
	aE = d1
	p = X
	ag = af
	q = am
	ah = ae
	ai = ad
	goto n
c6:
	rC = 106588
	goto c7
}
func Fn12254(m *base.Module, l0 int32) int32 {
	a := m.M
	var an, iX, b, iY, cP, iZ, i0, i1, cQ, cR, bk, V, cS, cT, cU, cV int32
	var cW, cX, bW, i2, i3, i4, i5, bX, cY, bY, cZ, i6, bZ, i7, c0, b0 int32
	var i8, c1, b1, c2, c3, b2, c4, c5, b3, y, aW, c6, c7, b4, i9, ja int32
	var aA, bl, ao, jb, jc, c8, c9, jd, da, db, b5, aX, je, jf, b6, bm int32
	var b7, b8, bn, bo, b9, bp, ca, cb, jg, jh, dc, dd, bq, ji, br, de int32
	var df, jj, dg, dh, jk, O, di, jl, dj, jm, dk, jn, dl, jo, dm, jp int32
	var dn, jq, do, jr, dp, js, dq, dr, ds, cc, dt, jt, ju, jv, du, cd int32
	var jw, dv, z, jx, dw, jy, dx, jz, dy, jA, dz, jB, dA, jC, dB, jD int32
	var dC, jE, dD, jF, dE, jG, dF, jH, dG, bs, jI, jJ, dH, aY, dI, dJ int32
	var dK, dL, jK, jL, dM, jM, jN, jO, jP, dN, ce, jQ, jR, jS, jT, dO int32
	var cf, jU, jV, dP, dQ, jW, jX, dR, jY, dS, jZ, dT, j0, dU, j1, dV int32
	var j2, dW, dX, j3, cg, j4, j5, W, dY, dZ, j6, j7, j8, d0, d1, d2 int32
	var d3, j9, d4, ka, X, kb, d5, aB, d6, kc, kd, ke, d7, d8, ch, d9 int32
	var ea, aZ, eb, kf, kg, aC, kh, ki, aD, ec, kj, kk, kl, ci, cj, km int32
	var kn, ko, ed, ee, ef, eg, bt, kp, kq, kr, bu, ks, kt, ku, kv, eh int32
	var kw, kx, ky, kz, ei, kA, kB, kC, kD, kE, ej, kF, kG, aE, a0, ek int32
	var a1, el, kH, kI, kJ, em, en, kK, kL, Y, ck, kM, eo, kN, ep, kO int32
	var kP, ap, eq, er, kQ, kR, Z, es, kS, et, kT, eu, kU, kV, aq, ev int32
	var ew, aF, ex, ey, ez, eA, eB, kW, kX, aa, kY, eC, kZ, eD, k0, k1 int32
	var ar, eE, eF, aG, eG, eH, eI, eJ, eK, eL, eM, eN, k2, k3, k4, eO int32
	var eP, eQ, k5, k6, k7, aH, eR, eS, eT, k8, k9, la, eU, eV, eW, lb int32
	var lc, ld, aI, eX, eY, eZ, le, lf, lg, e0, e1, e2, lh, li, lj, aJ int32
	var e3, e4, lk, ll, lm, e5, e6, ln, lo, e7, v, e8, e9, P, bv, bw int32
	var cl, fa, fb, as, cm, fc, lp, lq, n, fd, lr, ls, fe, ff, a2, lt int32
	var lu, lv, lw, ab, lx, ly, lz, lA, fg, lB, lC, fh, fi, fj, fk, a3 int32
	var lD, lE, lF, lG, ac, lH, lI, lJ, lK, fl, lL, lM, fm, fn, fo, fp int32
	var lN, lO, at, lP, fq, fr, fs, lQ, lR, lS, ft, fu, fv, fw, fx, fy int32
	var fz, fA, cn, A, lT, lU, aK, fB, fC, lV, lW, lX, fD, fE, lY, lZ int32
	var aL, fF, l1, l2, l3, fG, fH, l4, l5, aM, fI, bx, l6, l7, l8, fJ int32
	var fK, a4, l9, aN, fL, fM, fN, fO, fP, ma, mb, mc, fQ, fR, fS, md int32
	var me, ad, mf, fT, mg, fU, mh, mi, au, fV, fW, mj, mk, aO, ml, mm int32
	var aP, fX, fY, fZ, f0, f1, f2, f3, mn, mo, mp, f4, f5, co, mq, mr int32
	var ae, ms, f6, mt, f7, mu, mv, av, j, by, f8, f9, ga, mw, mx, aQ int32
	var cp, my, mz, aR, gb, gc, gd, ge, cq, gf, mA, mB, mC, gg, gh, w int32
	var Q, gi, mD, gj, mE, gk, mF, gl, mG, gm, mH, gn, mI, gp, gq, mJ int32
	var mK, mL, gr, gs, mM, mN, mO, gt, gu, mP, mQ, mR, gv, gw, mS, mT int32
	var mU, gx, gy, mV, mW, mX, cr, gz, mY, mZ, m0, gA, gB, a5, m1, m2 int32
	var m3, m4, G, a6, m5, bz, m6, m7, gC, m8, m9, af, na, gD, nb, gE int32
	var nc, nd, bA, gF, gG, ne, nf, bB, gH, ng, nh, ni, gI, gJ, a7, nj int32
	var nk, nl, nm, B, cs, nn, bC, no, np, gK, nq, nr, ct, ns, nt, nu int32
	var ag, nv, gL, nw, gM, nx, ny, cu, gN, gO, nz, nA, cv, gP, nB, nC int32
	var nD, gQ, gR, bD, bE, nE, nF, o, nG, nH, nI, nJ, gS, gT, gU, aw int32
	var gV, nK, nL, H, a8, cw, I, gW, gX, nM, nN, nO, gY, gZ, cx, nP int32
	var nQ, ah, nR, g0, nS, g1, nT, nU, ax, g2, g3, nV, nW, aS, nX, nY int32
	var aT, g4, g5, g6, g7, g8, g9, bF, ha, nZ, n0, n1, hb, hc, bG, cy int32
	var n2, n3, n4, n5, a9, n6, n7, n8, n9, C, hd, oa, he, ob, oc, hf int32
	var od, oe, ai, of, hg, og, hh, oh, oi, bH, aU, hi, hj, hk, oj, hl int32
	var ok, ol, cz, om, on, bI, hm, oo, op, oq, hn, ho, ba, or, os, ot int32
	var ou, D, cA, ov, bJ, ow, ox, hp, oy, oz, aj, hq, oA, hr, oB, hs int32
	var oC, oD, bK, ht, hu, hv, hw, hx, oE, bL, oF, oG, cB, oH, oI, bM int32
	var hy, hz, oJ, oK, oL, hA, hB, oM, oN, R, ay, cC, hC, oO, oP, p int32
	var l, cD, oQ, hD, hE, oR, oS, J, k, hF, oT, oU, oV, oW, hG, oX int32
	var oY, oZ, o0, hH, o1, o2, o3, o4, hI, o5, o6, o7, o8, hJ, o9, pa int32
	var pb, pc, hK, pd, pe, pf, pg, cE, ph, pi, pj, pk, bb, pl, pm, pn int32
	var po, S, pp, bc, pq, pr, ps, hL, pt, pu, hM, hN, hO, hP, bd, be int32
	var pv, pw, px, py, x, pz, bN, pA, pB, hQ, pC, pD, ak, pE, hR, pF int32
	var hS, pG, pH, cF, hT, hU, pI, pJ, pK, pL, pM, hV, pN, pO, hW, hX int32
	var hY, hZ, h0, bf, pP, pQ, pR, pS, T, pT, pU, cG, h1, pV, pW, pX int32
	var h2, pY, pZ, h3, h4, h5, h6, p0, p1, az, p2, h7, h8, p3, p4, p5 int32
	var h9, ia, ib, ic, id, ie, ig, ih, aV, ii, ij, p6, p7, p8, ik, il int32
	var im, in, io, ip, cH, cI, iq, K, L, bg, bh, g, h, i, ir, is int32
	var it, N, cJ, cK, iu, iv, iw, ix, iy, iz, p9, qa, qb, cL, iA, iB int32
	var iC, q, E, F, iD, c, d, e, f, iE, bO, bP, bQ, bR, bS, iF int32
	var iG, r, s, t, u, bT, iH, iI, al, bi, am, bj, bU, iJ, iK, iL int32
	var iM, iN, iO, qc, iP, qd, qe, cM, iQ, bV, qf, iR, iS, qg, qh, qi int32
	var qj, U, qk, ql, iT, cN, cO int32
	var iU, iV, iW float64
	_, _, _, _, _, _, _, _, _, _, _, _ = i6, lx, lH, lP, m5, nn, oa, ov, pp, pz, pT, p2
	an = 0
	iX = m.G0
	b = iX - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	iY = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[73])))
	if cP == an {
		goto aW
	}
	if cP == l0 {
		cN = b
		cO = an
		goto s
	}
	iZ = m.G1
	i0 = m.G6
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	m.Env.PyErr_SetString(m, i1, iZ+103013)
	a = m.M
	cN = b
	cO = -1
s:
	m.G0 = cN + 272
	return cO
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cQ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cQ + 1
aX:
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[73]))) = l0
	bk = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[74]))) = bk
	V = 1
	if bk == 0 {
		q = V
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < cS {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = cS + 1
aY:
	cT = m.G1
	cU = m.Env.PyImport_AddModuleRef(m, cT+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[75]))) = cU
	if cU == 0 {
		q = V
		goto c
	}
	cV = m.G1
	cW = m.Env.PyImport_AddModuleRef(m, cV+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[76]))) = cW
	if cW == 0 {
		q = V
		goto c
	}
	cX = 0
	bW = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[73])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[75])))
	i4 = m.Env.PyObject_SetAttrString(m, i2, bW+87779, i3)
	a = m.M
	if i4 < cX {
		E = cX
		F = V
		goto d
	}
	i5 = m.G7
	bX = *(*int32)(unsafe.Add(a, uint32(i5)))
	if bX&-65536 == 51314688 {
		goto t
	}
	cY = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(bX) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(bX)>>(uint(cY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY + 43406
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY + 57446
	cZ = b + 64
	i6 = m.Env.PyOS_snprintf(m, cZ, int32(200), bY+78798, b+cY)
	a = m.M
	bZ = 0
	i7 = m.Env.PyErr_WarnEx(m, bZ, cZ, int32(1))
	a = m.M
	if bZ <= i7 {
		goto t
	}
	c0 = 0
	c = bZ
	d = 1
	e = c0
	f = c0
a:
	iE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if iE == 0 {
		r = c
		s = d
		t = e
		u = f
		goto e
	}
	bO = c
	bP = d
	bQ = e
	bR = f
	bS = iE
aZ:
	iF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < iF {
		r = bO
		s = bP
		t = bQ
		u = bR
		goto e
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = iG
	if iG != 0 {
		r = bO
		s = bP
		t = bQ
		u = bR
		goto e
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	r = bO
	s = bP
	t = bQ
	u = bR
e:
	bT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bT == 0 {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iH {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iI
	if iI != 0 {
		al = r
		bi = s
		am = t
		bj = u
		goto l
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
	al = r
	bi = s
	am = t
	bj = u
l:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bU == 0 {
		goto m
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iJ {
		goto m
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iK
	if iK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
m:
	if al == 0 {
		goto n
	}
	iL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < iL {
		goto n
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = iM
	if iM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	if am == 0 {
		goto o
	}
	iN = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iN {
		goto o
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iO
	if iO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	qc = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[73])))
	if iP == 0 {
		goto a0
	}
	qd = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(qd)+uint32(_consts[74])))
	if bj^1|base.B2i32(qe == 0) != 0 {
		bV = iP
		goto a1
	}
	cM = m.G1
	Fn12266(m, cM+43401, bi, cM+2383)
	a = m.M
	iQ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[73])))
	if iQ == 0 {
		U = b
		goto i
	}
	bV = iQ
a1:
	qf = m.G1
	*(*int32)(unsafe.Add(a, uint32(qf)+uint32(_consts[73]))) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iR {
		U = b
		goto i
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iS
	if iS != 0 {
		U = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	U = b
i:
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[73])))
	if ql != 0 {
		goto a2
	}
	iT = -1
a3:
	cN = U
	cO = iT
	goto s
d:
	iD = 0
	c = E
	d = F
	e = iD
	f = iD
	goto a
c:
	E = 0
	F = q
	goto d
t:
	b0 = 0
	i8 = m.G1
	c1 = m.Env.PyTuple_New(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[77]))) = c1
	if c1 == b0 {
		E = b0
		F = V
		goto d
	}
	b1 = 0
	c2 = m.G1
	c3 = m.Env.PyBytes_FromStringAndSize(m, c2+106588, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[78]))) = c3
	if c3 == b1 {
		E = b1
		F = V
		goto d
	}
	b2 = 0
	c4 = m.G1
	c5 = m.Env.PyUnicode_FromStringAndSize(m, c4+106588, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[79]))) = c5
	if c5 == b2 {
		E = b2
		F = V
		goto d
	}
	b3 = 0
	y = m.Env.PyBytes_FromStringAndSize(m, b3, int32(4740))
	a = m.M
	if y == b3 {
		E = b3
		F = V
		goto d
	}
	aW = y + 16
	c6 = 0
	c7 = c6
	b4 = c6
a4:
	i9 = m.G1
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(i9+695296+b4))))
	aA = c7
	bl = ja | 65280
	ao = b4 + 1
a5:
	if bl&1 == 0 {
		goto a6
	}
	jb = m.G1
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(jb+695296+ao))))
	*(*uint8)(unsafe.Add(a, uint32(aW+aA))) = uint8(jc)
	c8 = 1
	bn = aA + c8
	bo = ao + c8
a7:
	if 4740 <= uint32(bn) {
		goto a8
	}
	if bl&512 == 0 {
		c7 = bn
		b4 = bo
		goto a4
	}
	aA = bn
	bl = int32(uint32(bl) >> 1)
	ao = bo
	goto a5
a8:
	if bo != 3123 {
		goto a9
	}
	b9 = 0
	bp = b9
	ca = b9
	cb = b9
ba:
	jg = m.G1
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(jg+694608+bp))))
	dc = jh & 2047
	dd = 0
	bq = m.Env.PyUnicode_DecodeUTF8(m, aW+ca, dc, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	if bq == dd {
		br = bq
		goto u
	}
	if uint32(cb) < 44 {
		br = bq
		goto u
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	ji = *(*int32)(unsafe.Add(a, uint32(b)+64))
	br = ji
u:
	if br != 0 {
		goto bb
	}
	de = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < de {
		goto v
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = df
	if df != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	E = 0
	F = 1
	goto d
a6:
	c9 = ao + 2
	jd = m.G1
	da = jd + 695296 + ao
	db = int32(*(*int8)(unsafe.Add(a, uint32(da))))
	b5 = db & 255
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(da+1))))
	if db <= -1 {
		goto bc
	}
	b6 = c9
	bm = aX
	b7 = b5
w:
	b8 = bm + 3
	if b8 == 0 {
		goto bd
	}
	base.MemoryCopy(m, aW+aA, aW+(aA-(b7+bm))+-3, b8)
bd:
	bn = b8 + aA
	bo = b6
	goto a7
bc:
	if !(base.I32_extend8_s(aX) < 0) {
		b6 = c9
		bm = aX & 31
		b7 = aX<<2&384 + b5
		goto w
	}
	je = m.G1
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(je+695296+ao+2))))
	b6 = ao + 3
	bm = jf
	b7 = aX<<7&16256 + b5
	goto w
x:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	E = 0
	F = iC
	goto d
a9:
	p9 = m.G1
	qa = m.G6
	qb = *(*int32)(unsafe.Add(a, uint32(qa)))
	m.Env.PyErr_SetString(m, qb, p9+77302)
	a = m.M
	cL = 1
	iA = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iA {
		E = 0
		F = cL
		goto d
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iB
	if iB != 0 {
		E = 0
		F = cL
		goto d
	}
	iC = cL
	goto x
be:
	jk = m.G1
	O = aW + dg
	di = m.Env.PyBytes_FromStringAndSize(m, O, int32(684))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[80]))) = di
	if di == 0 {
		goto h
	}
	jl = m.G1
	dj = m.Env.PyBytes_FromStringAndSize(m, O+684, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[81]))) = dj
	if dj == 0 {
		goto h
	}
	jm = m.G1
	dk = m.Env.PyBytes_FromStringAndSize(m, O+705, int32(102))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[82]))) = dk
	if dk == 0 {
		goto h
	}
	jn = m.G1
	dl = m.Env.PyBytes_FromStringAndSize(m, O+807, int32(384))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[83]))) = dl
	if dl == 0 {
		goto h
	}
	jo = m.G1
	dm = m.Env.PyBytes_FromStringAndSize(m, O+1191, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[84]))) = dm
	if dm == 0 {
		goto h
	}
	jp = m.G1
	dn = m.Env.PyBytes_FromStringAndSize(m, O+1261, int32(406))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[85]))) = dn
	if dn == 0 {
		goto h
	}
	jq = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, O+1667, int32(132))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[86]))) = do
	if do == 0 {
		goto h
	}
	jr = m.G1
	dp = m.Env.PyBytes_FromStringAndSize(m, O+1799, int32(82))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[87]))) = dp
	if dp == 0 {
		goto h
	}
	js = m.G1
	dq = m.Env.PyBytes_FromStringAndSize(m, O+1881, int32(58))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[88]))) = dq
	if dq == 0 {
		goto h
	}
	dr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dr {
		goto y
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ds
	if ds != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	cc = 152
bf:
	dt = 1
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt+1026916+cc)))
	jv = m.Env.PyObject_Hash(m, ju)
	a = m.M
	if jv == -1 {
		q = dt
		goto c
	}
	du = cc + 4
	if du != 864 {
		cc = du
		goto bf
	}
	cd = 0
	jw = m.G1
	dv = m.Env.PyLong_FromLong(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[89]))) = dv
	if dv == cd {
		E = cd
		F = dt
		goto d
	}
	z = 1
	jx = m.G1
	dw = m.Env.PyLong_FromLong(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[90]))) = dw
	if dw == 0 {
		q = z
		goto c
	}
	jy = m.G1
	dx = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[91]))) = dx
	if dx == 0 {
		q = z
		goto c
	}
	jz = m.G1
	dy = m.Env.PyLong_FromLong(m, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[92]))) = dy
	if dy == 0 {
		q = z
		goto c
	}
	jA = m.G1
	dz = m.Env.PyLong_FromLong(m, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[93]))) = dz
	if dz == 0 {
		q = z
		goto c
	}
	jB = m.G1
	dA = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[94]))) = dA
	if dA == 0 {
		q = z
		goto c
	}
	jC = m.G1
	dB = m.Env.PyLong_FromLong(m, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[95]))) = dB
	if dB == 0 {
		q = z
		goto c
	}
	jD = m.G1
	dC = m.Env.PyLong_FromLong(m, int32(55296))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[96]))) = dC
	if dC == 0 {
		q = z
		goto c
	}
	jE = m.G1
	dD = m.Env.PyLong_FromLong(m, int32(56319))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[97]))) = dD
	if dD == 0 {
		q = z
		goto c
	}
	jF = m.G1
	dE = m.Env.PyLong_FromLong(m, int32(56320))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[98]))) = dE
	if dE == 0 {
		q = z
		goto c
	}
	jG = m.G1
	dF = m.Env.PyLong_FromLong(m, int32(57343))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[99]))) = dF
	if dF == 0 {
		q = z
		goto c
	}
	jH = m.G1
	dG = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[100]))) = dG
	if dG == 0 {
		q = z
		goto c
	}
	bs = 0
	jI = m.Env.PyErr_Occurred(m)
	a = m.M
	if jI != 0 {
		N = bs
		goto f
	}
	jJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = jJ
	dH = 1
	aY = m.Env.PyTuple_Pack(m, dH, b)
	a = m.M
	if aY == 0 {
		goto bg
	}
	dI = m.G1
	dJ = Fn12255(m, 0, dI+900000, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[101]))) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < dK {
		dM = dJ
		goto bh
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = dL
	if dL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bi:
	jK = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[101])))
	dM = jL
bh:
	if dM != 0 {
		goto bj
	}
bg:
	jM = m.Env.PyErr_Occurred(m)
	a = m.M
	if jM != 0 {
		cJ = bs
		cK = dH
		goto p
	}
bj:
	jN = m.Env.PyErr_Occurred(m)
	a = m.M
	if jN != 0 {
		N = bs
		goto f
	}
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[102])))
	if jP == 0 {
		goto z
	}
	dN = 0
	ce = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[73])))
	jR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[103])))
	jS = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[104])))
	jT = m.Env.PyObject_SetAttr(m, jQ, jR, jS)
	a = m.M
	if dN <= jT {
		goto z
	}
	dO = 1
	c = 0
	d = dO
	e = dN
	f = dO
	goto a
bb:
	jj = m.G1
	*(*int32)(unsafe.Add(a, uint32(jj+1026916+bp+152))) = br
	dg = ca + dc
	dh = cb + 1
	if dh != 169 {
		bp = bp + 4
		ca = dg
		cb = dh
		goto ba
	}
	goto be
h:
	iu = 1
	iv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < iv {
		iy = 0
		goto bk
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iw
	ix = 0
	if iw == ix {
		iC = iu
		goto x
	}
	iy = ix
bk:
	iz = 0
	c = iz
	d = iu
	e = iy
	f = iz
	goto a
p:
	c = cJ
	d = cK
	e = 0
	f = 1
	goto a
f:
	cJ = N
	cK = 1
	goto p
z:
	cf = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cf == 0 {
		N = bs
		goto f
	}
	jU = m.G1
	jV = m.Env.PyDict_GetItemString(m, cf, jU+43406)
	a = m.M
	if jV != 0 {
		goto bl
	}
	dP = 0
	dQ = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[73])))
	jX = m.Env.PyDict_SetItemString(m, cf, dQ+43406, jW)
	a = m.M
	if jX < dP {
		N = dP
		goto f
	}
bl:
	dR = 0
	jY = Fn12256(m)
	a = m.M
	if jY < dR {
		N = dR
		goto f
	}
	dS = 0
	jZ = Fn12257(m)
	a = m.M
	if jZ < dS {
		N = dS
		goto f
	}
	dT = 0
	j0 = Fn12258(m)
	a = m.M
	if j0 < dT {
		N = dT
		goto f
	}
	dU = 0
	j1 = Fn12259(m)
	a = m.M
	if j1 < dU {
		N = dU
		goto f
	}
	dV = 0
	j2 = Fn12260(m)
	a = m.M
	if j2 < dV {
		N = dV
		goto f
	}
	dW = 0
	dX = 1
	j3 = Fn12261(m)
	a = m.M
	if !(dW <= j3) {
		c = dW
		d = 1
		e = 0
		f = dX
		goto a
	}
	cg = 0
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[105])))
	W = Fn12262(m, j5, cg, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	if W != 0 {
		goto bm
	}
	g = cg
	h = 3
	i = dX
b:
	c = g
	d = h
	e = 0
	f = i
	goto a
A:
	bO = 0
	bP = ir
	bQ = is
	bR = 1
	bS = it
	goto aZ
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	dY = 0
	dZ = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[74])))
	j7 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[105])))
	j8 = m.Env.PyDict_SetItem(m, j6, j7, W)
	a = m.M
	if !(dY <= j8) {
		ir = 3
		is = dY
		it = W
		goto A
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < d0 {
		goto B
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = d1
	if d1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
B:
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d2
	d3 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j9
	d4 = 1
	ka = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[107])))
	X = Fn12262(m, ka, b+64, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	if X == 0 {
		g = d2
		h = 5
		i = d4
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	kb = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[106])))
	aB = Fn12263(m, X, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	if aB == 0 {
		ir = 5
		is = 0
		it = X
		goto A
	}
	d6 = 0
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[74])))
	ke = m.Env.PyDict_SetItem(m, kd, d5, aB)
	a = m.M
	if !(d6 <= ke) {
		g = d6
		h = 5
		i = 1
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d7 {
		goto C
	}
	d8 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d8
	if d8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
C:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	d9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < d9 {
		goto D
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ea
	if ea != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
D:
	aZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn12264(m, aZ, b+60, b+48, b+44)
	a = m.M
	eb = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[109])))
	aC = Fn12262(m, kg, b+64, 1)
	a = m.M
	if aC == 0 {
		ci = ch
		goto E
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[108])))
	aD = Fn12263(m, aC, ki)
	a = m.M
	if aD == 0 {
		ci = ch
		goto E
	}
	ec = m.G1
	kj = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[74])))
	kk = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[110])))
	kl = m.Env.PyDict_SetItem(m, kj, kk, aD)
	a = m.M
	if 0 <= kl {
		goto bn
	}
	ci = aD
E:
	Fn12253(m, aC)
	a = m.M
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cj
	Fn12253(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cj
	km = m.G3
	kn = *(*int32)(unsafe.Add(a, uint32(km)))
	ko = Fn12265(m, aZ, kn)
	a = m.M
	if ko != 0 {
		goto bo
	}
	eh = 7
bp:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kx = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12268(m, aZ, kw, kx, ky)
	a = m.M
	g = cj
	h = eh
	i = 1
	goto b
F:
	ej = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kG
	aE = Fn12269(m, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aE
	a0 = 1
	ek = 11
	if aE == 0 {
		bg = ek
		bh = a0
		goto k
	}
	a1 = 0
	el = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[74])))
	kI = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[113])))
	kJ = m.Env.PyDict_SetItem(m, kH, kI, aE)
	a = m.M
	if kJ < a1 {
		g = a1
		h = ek
		i = a0
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < em {
		goto G
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = en
	if en != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
G:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[105])))
	Y = Fn12270(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Y
	ck = 13
	if Y == 0 {
		g = a1
		h = ck
		i = a0
		goto b
	}
	kM = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[114])))
	kN = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if ep == 0 {
		goto bq
	}
	kO = m.T0[ep].(func(*base.Module, int32, int32) int32)(m, Y, eo)
	a = m.M
	ap = kO
br:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ap
	if ap == 0 {
		g = a1
		h = ck
		i = a0
		goto b
	}
	eq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < eq {
		goto H
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = er
	if er != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
H:
	kQ = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[105])))
	Z = Fn12270(m, kR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	es = 0
	if Z == es {
		c = a1
		d = ck
		e = es
		f = a0
		goto a
	}
	kS = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[115])))
	kT = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(kT)+72))
	if eu == 0 {
		goto bs
	}
	kU = m.T0[eu].(func(*base.Module, int32, int32) int32)(m, Z, et)
	a = m.M
	aq = kU
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	if aq == 0 {
		goto I
	}
	ev = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ev {
		goto J
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ew
	if ew != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
J:
	aF = Fn12271(m, ap, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aF
	if aF == 0 {
		goto K
	}
	ex = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ex {
		goto L
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ey
	if ey != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
L:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto M
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
M:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[105])))
	aa = Fn12270(m, kX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	if aa == 0 {
		iq = ez
		goto N
	}
	kY = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[116])))
	kZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if eD == 0 {
		goto bu
	}
	k0 = m.T0[eD].(func(*base.Module, int32, int32) int32)(m, aa, eC)
	a = m.M
	ar = k0
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	if ar == 0 {
		goto K
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eE {
		goto O
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = eF
	if eF != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
O:
	aG = Fn12271(m, aF, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	if aG == 0 {
		goto I
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eG {
		goto P
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eH
	if eH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
P:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eJ {
		goto Q
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eK
	if eK != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Q:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eL
	eM = 1
	eN = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[74])))
	k3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[117])))
	k4 = m.Env.PyDict_SetItem(m, k2, k3, aG)
	a = m.M
	if eL <= k4 {
		goto bw
	}
	g = eI
	h = 13
	i = eM
	goto b
bx:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn12253(m, kz)
	a = m.M
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ei
	kA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn12253(m, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	kB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn12253(m, kB)
	a = m.M
	kC = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12268(m, aZ, kC, kD, kE)
	a = m.M
	goto F
bo:
	bu = m.G1
	Fn12266(m, bu+43406, 7, bu+2383)
	a = m.M
	Fn12267(m, aZ, b+56, b+52, b+40)
	a = m.M
	ks = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[74])))
	kt = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[110])))
	ku = m.G5
	kv = m.Env.PyDict_SetItem(m, ks, kt, ku)
	a = m.M
	if 0 <= kv {
		goto bx
	}
	eh = 9
	goto bp
bn:
	ed = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ed {
		goto R
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ee
	if ee != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ef = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ef {
		goto S
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eg
	if eg != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
S:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	kp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn12253(m, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	kq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn12253(m, kq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bt
	kr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn12253(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bt
	goto F
k:
	g = 0
	h = bg
	i = bh
	goto b
bq:
	kP = m.Env.PyObject_GetAttr(m, Y, eo)
	a = m.M
	ap = kP
	goto br
bs:
	kV = m.Env.PyObject_GetAttr(m, Z, et)
	a = m.M
	aq = kV
	goto bt
g:
	r = 0
	s = K
	t = L
	u = 1
	goto e
N:
	K = 13
	L = iq
	goto g
I:
	iq = 0
	goto N
K:
	g = 0
	h = 13
	i = 1
	goto b
bu:
	k1 = m.Env.PyObject_GetAttr(m, aa, eC)
	a = m.M
	ar = k1
	goto bv
bw:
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
	eQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eQ
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[118])))
	iU = Fn12272(m, k6)
	a = m.M
	if base.F64_ne(iU, float64(-1)) != 0 {
		goto by
	}
	k7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k7 != 0 {
		g = 0
		h = 15
		i = eM
		goto b
	}
by:
	aH = m.Env.PyFloat_FromDouble(m, iU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aH
	if aH == 0 {
		K = 15
		L = eQ
		goto g
	}
	eR = 0
	eS = 1
	eT = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[74])))
	k9 = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[119])))
	la = m.Env.PyDict_SetItem(m, k8, k9, aH)
	a = m.M
	if !(eR <= la) {
		g = eR
		h = 15
		i = eS
		goto b
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eU {
		goto U
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eV
	if eV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
U:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eW
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[120])))
	iV = Fn12272(m, lc)
	a = m.M
	if base.F64_ne(iV, float64(-1)) != 0 {
		goto bz
	}
	ld = m.Env.PyErr_Occurred(m)
	a = m.M
	if ld != 0 {
		g = 0
		h = 16
		i = eS
		goto b
	}
bz:
	aI = m.Env.PyFloat_FromDouble(m, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	if aI == 0 {
		K = 16
		L = eW
		goto g
	}
	eX = 0
	eY = 1
	eZ = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[74])))
	lf = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[121])))
	lg = m.Env.PyDict_SetItem(m, le, lf, aI)
	a = m.M
	if !(eX <= lg) {
		g = eX
		h = 16
		i = eY
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e0 {
		goto V
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e1
	if e1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
V:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e2
	lh = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[122])))
	iW = Fn12272(m, li)
	a = m.M
	if base.F64_ne(iW, float64(-1)) != 0 {
		goto bA
	}
	lj = m.Env.PyErr_Occurred(m)
	a = m.M
	if lj != 0 {
		g = 0
		h = 17
		i = eY
		goto b
	}
bA:
	aJ = m.Env.PyFloat_FromDouble(m, iW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	if aJ == 0 {
		K = 17
		L = e2
		goto g
	}
	e3 = 0
	e4 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[74])))
	ll = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[123])))
	lm = m.Env.PyDict_SetItem(m, lk, ll, aJ)
	a = m.M
	if !(e3 <= lm) {
		g = e3
		h = 17
		i = 1
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < e5 {
		goto W
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e6
	if e6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
W:
	ln = m.G34
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lo
	e7 = 1
	v = m.Env.PyTuple_FromArray(m, b+64, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	if v == 0 {
		e8 = 0
		r = e8
		s = 20
		t = e8
		u = e7
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = v
	e9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < e9 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = e9 + 1
bB:
	P = Fn12273(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	bv = 1
	bw = 20
	cl = 0
	if P == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	fa = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fa {
		goto X
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fb
	if fb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
X:
	as = Fn12274(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	if as == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	cm = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[112])))
	lp = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[124])))
	lq = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[125])))
	n = Fn12275(m, as, P, fc, fc, lp, lq)
	a = m.M
	if n == 0 {
		c = 0
		d = bw
		e = cl
		f = bv
		goto a
	}
	if P == v {
		goto bC
	}
	fd = 0
	lr = m.G1
	ls = m.Env.PyDict_SetItemString(m, n, lr+88111, v)
	a = m.M
	if ls < fd {
		c = n
		d = bw
		e = fd
		f = bv
		goto a
	}
bC:
	fe = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fe {
		goto Y
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ff
	if ff != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Y:
	a2 = m.G1
	lt = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[126])))
	lu = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[124])))
	lv = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[74])))
	lw = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[127])))
	ab = Fn12276(m, a2+899856, lt, lu, lv, lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	if ab == 0 {
		r = n
		s = 31
		t = 0
		u = 1
		goto e
	}
	lx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lz = m.G9
	lA = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[128])))
	if ly != lz {
		goto bD
	}
	lB = m.Env.PyDict_SetItem(m, n, fg, ab)
	a = m.M
	fh = lB
bE:
	fi = 0
	if fi <= fh {
		goto bF
	}
	c = n
	d = 31
	e = fi
	f = 1
	goto a
bD:
	lC = m.Env.PyObject_SetItem(m, n, fg, ab)
	a = m.M
	fh = lC
	goto bE
bF:
	fj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fj {
		goto Z
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fk
	if fk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	a3 = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[129])))
	lE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[124])))
	lF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[74])))
	lG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[130])))
	ac = Fn12276(m, a3+899872, lD, lE, lF, lG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	if ac == 0 {
		r = n
		s = 42
		t = 0
		u = 1
		goto e
	}
	lH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	lI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lJ = m.G9
	lK = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[131])))
	if lI != lJ {
		goto bG
	}
	lL = m.Env.PyDict_SetItem(m, n, fl, ac)
	a = m.M
	fm = lL
bH:
	fn = 0
	if fn <= fm {
		goto bI
	}
	c = n
	d = 42
	e = fn
	f = 1
	goto a
bG:
	lM = m.Env.PyObject_SetItem(m, n, fl, ac)
	a = m.M
	fm = lM
	goto bH
bI:
	fo = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fo {
		goto aa
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fp
	if fp != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aa:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[112])))
	at = Fn12277(m, as, lO, P, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	if at == 0 {
		r = n
		s = 20
		t = 0
		u = 1
		goto e
	}
	lP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	fq = 0
	fr = 1
	fs = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[74])))
	lR = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[112])))
	lS = m.Env.PyDict_SetItem(m, lQ, lR, at)
	a = m.M
	if !(fq <= lS) {
		c = n
		d = 20
		e = fq
		f = fr
		goto a
	}
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ft {
		goto ab
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fu
	if fu != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fv {
		goto ac
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	fx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fx {
		goto ad
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fy
	if fy != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ad:
	fz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fz {
		goto ae
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fA
	if fA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ae:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cn
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		g = cn
		h = 47
		i = fr
		goto b
	}
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[123])))
	aK = Fn12270(m, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aK
	if aK != 0 {
		goto bJ
	}
	cH = 47
	cI = 0
af:
	r = A
	s = cH
	t = cI
	u = 1
	goto e
bJ:
	fB = 0
	fC = 47
	lV = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[132])))
	lX = m.Env.PyDict_SetItem(m, A, lW, aK)
	a = m.M
	if lX < fB {
		ip = fB
		goto ag
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fD {
		goto ah
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fE
	if fE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ah:
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[121])))
	aL = Fn12270(m, lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	if aL != 0 {
		goto bK
	}
	cH = 48
	cI = 0
	goto af
ag:
	c = A
	d = fC
	e = ip
	f = 1
	goto a
bK:
	fF = 0
	l1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[133])))
	l3 = m.Env.PyDict_SetItem(m, A, l2, aL)
	a = m.M
	if l3 < fF {
		ip = fF
		goto ag
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fG {
		goto ai
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fH
	if fH != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ai:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[119])))
	aM = Fn12270(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aM
	if aM == 0 {
		cH = 49
		cI = 0
		goto af
	}
	fI = 0
	bx = 1
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[119])))
	l8 = m.Env.PyDict_SetItem(m, A, l7, aM)
	a = m.M
	if !(fI <= l8) {
		c = A
		d = fC
		e = fI
		f = bx
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < fJ {
		goto aj
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fK
	if fK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aj:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	l9 = m.G10
	aN = Fn12278(m, l9, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aN
	Fn12253(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	fL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fL {
		goto ak
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fM
	if fM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ak:
	fN = 46
	if aN == 0 {
		g = a4
		h = fN
		i = bx
		goto b
	}
	fO = 0
	fP = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[74])))
	mb = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[134])))
	mc = m.Env.PyDict_SetItem(m, ma, mb, aN)
	a = m.M
	if !(fO <= mc) {
		c = 0
		d = fN
		e = fO
		f = bx
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fQ {
		goto al
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fR
	if fR != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fS
	md = m.G1
	me = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[105])))
	ad = Fn12270(m, me)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	if ad == 0 {
		g = fS
		h = 53
		i = bx
		goto b
	}
	mf = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[135])))
	mg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(mg)+72))
	if fU == 0 {
		goto bL
	}
	mh = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, ad, fT)
	a = m.M
	au = mh
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = au
	if au != 0 {
		goto bN
	}
	K = 53
	L = 0
	goto g
bL:
	mi = m.Env.PyObject_GetAttr(m, ad, fT)
	a = m.M
	au = mi
	goto bM
bN:
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fV {
		goto am
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fW
	if fW != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
am:
	mj = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[117])))
	aO = Fn12270(m, mk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	if aO == 0 {
		g = 0
		h = 53
		i = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aO
	aP = Fn12278(m, au, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aP
	fX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fX {
		goto an
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = fY
	if fY != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	fZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fZ {
		goto ao
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = f0
	if f0 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	if aP == 0 {
		K = 53
		L = f1
		goto g
	}
	f2 = 0
	f3 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[74])))
	mo = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[137])))
	mp = m.Env.PyDict_SetItem(m, mn, mo, aP)
	a = m.M
	if !(f2 <= mp) {
		g = f2
		h = 53
		i = 1
		goto b
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < f4 {
		goto ap
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = f5
	if f5 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ap:
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = co
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[105])))
	ae = Fn12270(m, mr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	if ae == 0 {
		al = co
		bi = 54
		am = 0
		bj = 1
		goto l
	}
	ms = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[135])))
	mt = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f7 = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if f7 == 0 {
		goto bO
	}
	mu = m.T0[f7].(func(*base.Module, int32, int32) int32)(m, ae, f6)
	a = m.M
	av = mu
bP:
	j = 1
	by = 54
	f8 = 0
	if av != 0 {
		goto bQ
	}
	c = 0
	d = by
	e = f8
	f = j
	goto a
bO:
	mv = m.Env.PyObject_GetAttr(m, ae, f6)
	a = m.M
	av = mv
	goto bP
bQ:
	f9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f9 {
		goto aq
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ga
	if ga != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aq:
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[117])))
	aQ = Fn12270(m, mx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	if aQ == 0 {
		c = av
		d = by
		e = f8
		f = j
		goto a
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	aR = Fn12278(m, av, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	Fn12253(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	gb = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gb {
		goto ar
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gc
	if gc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	gd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gd {
		goto as
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ge
	if ge != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	if aR == 0 {
		bg = by
		bh = j
		goto k
	}
	cq = 0
	gf = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[74])))
	mB = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[139])))
	mC = m.Env.PyDict_SetItem(m, mA, mB, aR)
	a = m.M
	if mC < cq {
		g = cq
		h = by
		i = j
		goto b
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gg {
		goto at
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gh
	if gh != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
at:
	w = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	Q = 56
	if w == 0 {
		g = cq
		h = Q
		i = j
		goto b
	}
	gi = 0
	mD = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[140])))
	mE = m.Env.PyDict_SetItem(m, w, gj, gj)
	a = m.M
	if mE < gi {
		g = gi
		h = Q
		i = j
		goto b
	}
	gk = 0
	mF = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[141])))
	mG = m.Env.PyDict_SetItem(m, w, gl, gl)
	a = m.M
	if mG < gk {
		g = gk
		h = Q
		i = j
		goto b
	}
	gm = 0
	mH = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[142])))
	mI = m.Env.PyDict_SetItem(m, w, gn, gn)
	a = m.M
	if mI < gm {
		g = gm
		h = Q
		i = j
		goto b
	}
	gp = 0
	gq = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[143])))
	mK = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[144])))
	mL = m.Env.PyDict_SetItem(m, w, mJ, mK)
	a = m.M
	if mL < gp {
		g = gp
		h = Q
		i = j
		goto b
	}
	gr = 0
	gs = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[145])))
	mN = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[146])))
	mO = m.Env.PyDict_SetItem(m, w, mM, mN)
	a = m.M
	if mO < gr {
		g = gr
		h = Q
		i = j
		goto b
	}
	gt = 0
	gu = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[147])))
	mQ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[148])))
	mR = m.Env.PyDict_SetItem(m, w, mP, mQ)
	a = m.M
	if mR < gt {
		g = gt
		h = Q
		i = j
		goto b
	}
	gv = 0
	gw = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[149])))
	mT = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[150])))
	mU = m.Env.PyDict_SetItem(m, w, mS, mT)
	a = m.M
	if mU < gv {
		g = gv
		h = Q
		i = j
		goto b
	}
	gx = 0
	gy = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[151])))
	mW = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[152])))
	mX = m.Env.PyDict_SetItem(m, w, mV, mW)
	a = m.M
	if !(gx <= mX) {
		c = 0
		d = Q
		e = gx
		f = j
		goto a
	}
	cr = 0
	gz = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[74])))
	mZ = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[153])))
	m0 = m.Env.PyDict_SetItem(m, mY, mZ, w)
	a = m.M
	if !(cr <= m0) {
		g = cr
		h = 55
		i = j
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gA {
		goto au
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gB
	if gB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
au:
	a5 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[154])))
	m2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[124])))
	m3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[74])))
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[155])))
	G = Fn12276(m, a5+899888, m1, m2, m3, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	a6 = 60
	if G == 0 {
		g = cr
		h = a6
		i = j
		goto b
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, G)
	a = m.M
	bz = 0
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[156])))
	gC = m.Env.PyObject_CallObject(m, m7, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+56)) = gC
	if gC == 0 {
		c = 0
		d = a6
		e = bz
		f = j
		goto a
	}
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[137])))
	af = Fn12270(m, m9)
	a = m.M
	if af == 0 {
		c = 0
		d = a6
		e = bz
		f = j
		goto a
	}
	na = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[157])))
	nb = *(*int32)(unsafe.Add(a, uint32(af)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(nb)+72))
	if gE == 0 {
		goto bR
	}
	nc = m.T0[gE].(func(*base.Module, int32, int32) int32)(m, af, gD)
	a = m.M
	bA = nc
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA
	if bA == 0 {
		c = af
		d = a6
		e = bz
		f = j
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gF {
		goto av
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gG
	if gG != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
av:
	ne = *(*int32)(unsafe.Add(a, uint32(G)+56))
	*(*int32)(unsafe.Add(a, uint32(ne)+8)) = bA
	nf = m.G2
	*(*int32)(unsafe.Add(a, uint32(G)+72)) = nf + 6983
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bB
	gH = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[74])))
	nh = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[154])))
	ni = m.Env.PyDict_SetItem(m, ng, nh, G)
	a = m.M
	if ni < bB {
		g = bB
		h = a6
		i = j
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gI {
		goto aw
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gJ
	if gJ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aw:
	a7 = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[158])))
	nk = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[124])))
	nl = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[74])))
	nm = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[159])))
	B = Fn12276(m, a7+899904, nj, nk, nl, nm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B
	cs = 70
	if B == 0 {
		g = bB
		h = cs
		i = j
		goto b
	}
	nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, B)
	a = m.M
	bC = 0
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[160])))
	gK = m.Env.PyObject_CallObject(m, np, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+56)) = gK
	if gK == bC {
		g = bC
		h = cs
		i = j
		goto b
	}
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[153])))
	ct = Fn12270(m, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ct
	if ct == 0 {
		goto q
	}
	ns = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(ns)+8)) = ct
	nt = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[139])))
	ag = Fn12270(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	if ag == 0 {
		goto q
	}
	nv = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[157])))
	nw = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(nw)+72))
	if gM == 0 {
		goto bT
	}
	nx = m.T0[gM].(func(*base.Module, int32, int32) int32)(m, ag, gL)
	a = m.M
	cu = nx
bU:
	if cu == 0 {
		goto q
	}
	gN = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gN {
		goto ax
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gO
	if gO != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ax:
	nz = *(*int32)(unsafe.Add(a, uint32(B)+56))
	*(*int32)(unsafe.Add(a, uint32(nz)+12)) = cu
	nA = m.G2
	*(*int32)(unsafe.Add(a, uint32(B)+72)) = nA + 6984
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cv
	gP = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[74])))
	nC = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[158])))
	nD = m.Env.PyDict_SetItem(m, nB, nC, B)
	a = m.M
	if cv <= nD {
		goto bV
	}
	c = 0
	d = cs
	e = cv
	f = j
	goto a
bR:
	nd = m.Env.PyObject_GetAttr(m, af, gD)
	a = m.M
	bA = nd
	goto bS
q:
	c = bC
	d = 71
	e = 0
	f = j
	goto a
bT:
	ny = m.Env.PyObject_GetAttr(m, ag, gL)
	a = m.M
	cu = ny
	goto bU
bV:
	gQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gQ {
		goto ay
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gR
	if gR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bD
	bE = 131
	nE = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[110])))
	o = Fn12270(m, nF)
	a = m.M
	if o == bD {
		g = bD
		h = bE
		i = j
		goto b
	}
	nG = m.G26
	if o == nG {
		goto az
	}
	nH = m.G14
	if o == nH {
		goto az
	}
	nI = m.G5
	if o != nI {
		goto bW
	}
az:
	nJ = m.G26
	gU = base.B2i32(o == nJ)
bX:
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if gU != 0 {
		goto bY
	}
	if 1073741823 < aw {
		goto aA
	}
	gV = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gV
	if gV != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aA:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[158])))
	H = Fn12270(m, nL)
	a = m.M
	if H == 0 {
		g = bD
		h = bE
		i = j
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a8 < 1073741824 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	I = H
j:
	gW = 0
	gX = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[74])))
	nN = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[108])))
	nO = m.Env.PyDict_SetItem(m, nM, nN, I)
	a = m.M
	if gW <= nO {
		goto b0
	}
	c = 0
	d = bE
	e = gW
	f = j
	goto a
bW:
	gS = 0
	gT = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if gS <= gT {
		gU = gT
		goto bX
	}
	c = o
	d = bE
	e = gS
	f = j
	goto a
aB:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	I = cw
	goto j
bZ:
	*(*int32)(unsafe.Add(a, uint32(H))) = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = H
	if a8 == 1073741823 {
		I = H
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a8
	if a8 != 0 {
		I = H
		goto j
	}
	cw = H
	goto aB
bY:
	if !(aw < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
		I = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if aw == 1073741823 {
		I = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw == 0 {
		cw = o
		goto aB
	}
	I = o
	goto j
b0:
	gY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gY {
		goto aC
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gZ
	if gZ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cx
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[105])))
	ah = Fn12270(m, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	if ah == cx {
		in = cx
		io = j
		goto aD
	}
	nR = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[135])))
	nS = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if g1 == 0 {
		goto b1
	}
	nT = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, ah, g0)
	a = m.M
	ax = nT
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	if ax != 0 {
		goto b3
	}
	K = 133
	L = 0
	goto g
aD:
	g = in
	h = 133
	i = io
	goto b
b1:
	nU = m.Env.PyObject_GetAttr(m, ah, g0)
	a = m.M
	ax = nU
	goto b2
b3:
	g2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g2 {
		goto aE
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g3
	if g3 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aE:
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[117])))
	aS = Fn12270(m, nW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aS
	if aS == 0 {
		g = 0
		h = 133
		i = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	nX = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	aT = Fn12278(m, ax, b+68, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aT
	g4 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < g4 {
		goto aF
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = g5
	if g5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < g6 {
		goto aG
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = g7
	if g7 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aG:
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g8
	if aT == 0 {
		K = 133
		L = g8
		goto g
	}
	g9 = 0
	bF = 1
	ha = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[74])))
	n0 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[162])))
	n1 = m.Env.PyDict_SetItem(m, nZ, n0, aT)
	a = m.M
	if n1 < g9 {
		in = g9
		io = bF
		goto aD
	}
	hb = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aH:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	cy = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[74])))
	n3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[163])))
	n4 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[164])))
	n5 = m.Env.PyDict_SetItem(m, n2, n3, n4)
	a = m.M
	if !(bG <= n5) {
		g = bG
		h = 134
		i = bF
		goto b
	}
	a9 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[165])))
	n7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[124])))
	n8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[74])))
	n9 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[166])))
	C = Fn12276(m, a9+899920, n6, n7, n8, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	hd = 137
	if C == 0 {
		g = bG
		h = hd
		i = bF
		goto b
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	he = 0
	ob = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[160])))
	hf = m.Env.PyObject_CallObject(m, oc, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+56)) = hf
	if hf == 0 {
		c = 0
		d = hd
		e = he
		f = bF
		goto a
	}
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[162])))
	ai = Fn12270(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	if ai == 0 {
		K = 138
		L = 0
		goto g
	}
	of = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[157])))
	og = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if hh == 0 {
		goto b4
	}
	oh = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, ai, hg)
	a = m.M
	bH = oh
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	aU = 1
	hi = 138
	if bH == 0 {
		bg = hi
		bh = aU
		goto k
	}
	hj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hj {
		goto aI
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hk
	if hk != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aI:
	oj = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(oj)+8)) = bH
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hl
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[163])))
	cz = Fn12270(m, ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cz
	if cz != 0 {
		goto b6
	}
	c = 0
	d = hi
	e = hl
	f = aU
	goto a
b4:
	oi = m.Env.PyObject_GetAttr(m, ai, hg)
	a = m.M
	bH = oi
	goto b5
b6:
	om = *(*int32)(unsafe.Add(a, uint32(C)+56))
	*(*int32)(unsafe.Add(a, uint32(om)+12)) = cz
	on = m.G2
	*(*int32)(unsafe.Add(a, uint32(C)+72)) = on + 6985
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	hm = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[74])))
	op = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[165])))
	oq = m.Env.PyDict_SetItem(m, oo, op, C)
	a = m.M
	if !(bI <= oq) {
		c = bI
		d = 137
		e = 0
		f = aU
		goto a
	}
	hn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hn {
		goto aJ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ho
	if ho != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aJ:
	ba = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[167])))
	os = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[124])))
	ot = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[74])))
	ou = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[168])))
	D = Fn12276(m, ba+899936, or, os, ot, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = D
	cA = 221
	if D == 0 {
		g = bI
		h = cA
		i = aU
		goto b
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	bJ = 0
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[160])))
	hp = m.Env.PyObject_CallObject(m, ox, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+56)) = hp
	if hp == bJ {
		g = bJ
		h = cA
		i = aU
		goto b
	}
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[162])))
	aj = Fn12270(m, oz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	hq = 0
	if aj == hq {
		c = bJ
		d = cA
		e = hq
		f = aU
		goto a
	}
	oA = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[157])))
	oB = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(oB)+72))
	if hs == 0 {
		goto b7
	}
	oC = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, aj, hr)
	a = m.M
	bK = oC
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bK
	ht = 221
	hu = 1
	if bK != 0 {
		goto b9
	}
	hv = 0
	r = hv
	s = ht
	t = hv
	u = hu
	goto e
b7:
	oD = m.Env.PyObject_GetAttr(m, aj, hr)
	a = m.M
	bK = oD
	goto b8
b9:
	hw = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hw {
		goto aK
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hx
	if hx != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aK:
	oE = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(oE)+8)) = bK
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bL
	oF = m.G1
	oG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[163])))
	cB = Fn12270(m, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cB
	if cB == bL {
		r = bL
		s = ht
		t = bL
		u = hu
		goto e
	}
	oH = *(*int32)(unsafe.Add(a, uint32(D)+56))
	*(*int32)(unsafe.Add(a, uint32(oH)+12)) = cB
	oI = m.G2
	*(*int32)(unsafe.Add(a, uint32(D)+72)) = oI + 6986
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	hy = 1
	hz = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[74])))
	oK = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[167])))
	oL = m.Env.PyDict_SetItem(m, oJ, oK, D)
	a = m.M
	if !(bM <= oL) {
		g = bM
		h = 221
		i = hy
		goto b
	}
	hA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hA {
		goto aL
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hB
	if hB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aL:
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[169])))
	R = Fn12273(m, oN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = R
	if R == 0 {
		g = bM
		h = 266
		i = hy
		goto b
	}
	ay = Fn12274(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	if ay == 0 {
		K = 266
		L = 0
		goto g
	}
	cC = m.G1
	hC = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[111])))
	oO = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[124])))
	oP = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[170])))
	p = Fn12275(m, ay, R, hC, hC, oO, oP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p
	l = 1
	cD = 0
	if p == cD {
		im = cD
		goto aM
	}
	oQ = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[169])))
	if R == hD {
		goto aN
	}
	hE = 0
	oR = m.G1
	oS = m.Env.PyDict_SetItemString(m, p, oR+88111, hD)
	a = m.M
	if hE <= oS {
		goto aN
	}
	c = 0
	d = 266
	e = hE
	f = l
	goto a
aM:
	c = im
	d = 266
	e = 0
	f = l
	goto a
aN:
	J = 296
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		g = cD
		h = J
		i = l
		goto b
	}
	hF = 0
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[171])))
	oV = m.G5
	oW = m.Env.PyDict_SetItem(m, k, oU, oV)
	a = m.M
	if !(hF <= oW) {
		c = k
		d = J
		e = hF
		f = l
		goto a
	}
	hG = 0
	oX = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[172])))
	oZ = m.G5
	o0 = m.Env.PyDict_SetItem(m, k, oY, oZ)
	a = m.M
	if !(hG <= o0) {
		c = k
		d = J
		e = hG
		f = l
		goto a
	}
	hH = 0
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[173])))
	o3 = m.G5
	o4 = m.Env.PyDict_SetItem(m, k, o2, o3)
	a = m.M
	if !(hH <= o4) {
		c = k
		d = J
		e = hH
		f = l
		goto a
	}
	hI = 0
	o5 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[174])))
	o7 = m.G5
	o8 = m.Env.PyDict_SetItem(m, k, o6, o7)
	a = m.M
	if !(hI <= o8) {
		c = k
		d = J
		e = hI
		f = l
		goto a
	}
	hJ = 0
	o9 = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[175])))
	pb = m.G26
	pc = m.Env.PyDict_SetItem(m, k, pa, pb)
	a = m.M
	if !(hJ <= pc) {
		c = k
		d = J
		e = hJ
		f = l
		goto a
	}
	hK = 0
	pd = m.G1
	pe = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[176])))
	pf = m.G5
	pg = m.Env.PyDict_SetItem(m, k, pe, pf)
	a = m.M
	if !(hK <= pg) {
		c = k
		d = J
		e = hK
		f = l
		goto a
	}
	cE = 0
	ph = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[177])))
	pj = m.G5
	pk = m.Env.PyDict_SetItem(m, k, pi, pj)
	a = m.M
	if !(cE <= pk) {
		c = k
		d = J
		e = cE
		f = l
		goto a
	}
	bb = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[178])))
	pm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[124])))
	pn = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[74])))
	po = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[179])))
	S = Fn12276(m, bb+899952, pl, pm, pn, po)
	a = m.M
	if S == 0 {
		c = k
		d = J
		e = cE
		f = l
		goto a
	}
	pp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+68)) = k
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc + 1
	if bc == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	pq = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pr = m.G9
	ps = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[128])))
	if pq != pr {
		goto ca
	}
	pt = m.Env.PyDict_SetItem(m, p, hL, S)
	a = m.M
	hM = pt
cb:
	hN = 0
	if hN <= hM {
		goto cc
	}
	c = hN
	d = J
	e = S
	f = l
	goto a
ca:
	pu = m.Env.PyObject_SetItem(m, p, hL, S)
	a = m.M
	hM = pu
	goto cb
cc:
	hO = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hO {
		goto aO
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hP
	if hP != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aO:
	bd = 353
	be = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[180])))
	pw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[124])))
	px = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[74])))
	py = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[181])))
	x = Fn12276(m, be+899968, pv, pw, px, py)
	a = m.M
	if x == 0 {
		bg = bd
		bh = l
		goto k
	}
	pz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x)
	a = m.M
	bN = 0
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[156])))
	hQ = m.Env.PyObject_CallObject(m, pB, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = hQ
	if hQ == bN {
		c = bN
		d = bd
		e = x
		f = l
		goto a
	}
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[162])))
	ak = Fn12270(m, pD)
	a = m.M
	if ak == 0 {
		c = bN
		d = bd
		e = x
		f = l
		goto a
	}
	pE = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[157])))
	pF = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(pF)+72))
	if hS == 0 {
		goto cd
	}
	pG = m.T0[hS].(func(*base.Module, int32, int32) int32)(m, ak, hR)
	a = m.M
	cF = pG
ce:
	if cF != 0 {
		goto cf
	}
	c = ak
	d = bd
	e = x
	f = l
	goto a
cd:
	pH = m.Env.PyObject_GetAttr(m, ak, hR)
	a = m.M
	cF = pH
	goto ce
cf:
	hT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hT {
		goto aP
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hU
	if hU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aP:
	pI = *(*int32)(unsafe.Add(a, uint32(x)+56))
	*(*int32)(unsafe.Add(a, uint32(pI)+8)) = cF
	pJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(x)+72)) = pJ + 6987
	pK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pL = m.G9
	pM = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[182])))
	if pK != pL {
		goto cg
	}
	pN = m.Env.PyDict_SetItem(m, p, hV, x)
	a = m.M
	hW = pN
ch:
	hX = 0
	if hW < hX {
		c = hX
		d = bd
		e = x
		f = l
		goto a
	}
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto aQ
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hZ
	if hZ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aQ:
	h0 = 364
	bf = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[183])))
	pQ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[124])))
	pR = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[74])))
	pS = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[184])))
	T = Fn12276(m, bf+899984, pP, pQ, pR, pS)
	a = m.M
	if T == 0 {
		bg = h0
		bh = l
		goto k
	}
	pT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	pU = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = cG
	h1 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < h1 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = h1 + 1
ci:
	pV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	pW = m.G9
	pX = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[186])))
	if pV != pW {
		goto cj
	}
	pY = m.Env.PyDict_SetItem(m, p, h2, T)
	a = m.M
	h3 = pY
ck:
	h4 = 0
	if h3 < h4 {
		c = h4
		d = h0
		e = T
		f = l
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aR:
	p0 = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[111])))
	az = Fn12277(m, ay, p1, R, p)
	a = m.M
	if az != 0 {
		goto cl
	}
	im = 0
	goto aM
cg:
	pO = m.Env.PyObject_SetItem(m, p, hV, x)
	a = m.M
	hW = pO
	goto ch
cj:
	pZ = m.Env.PyObject_SetItem(m, p, h2, T)
	a = m.M
	h3 = pZ
	goto ck
cl:
	p2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	h7 = 0
	h8 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[74])))
	p4 = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[111])))
	p5 = m.Env.PyDict_SetItem(m, p3, p4, az)
	a = m.M
	if !(h7 <= p5) {
		c = h7
		d = 266
		e = az
		f = l
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < h9 {
		goto aS
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ia
	if ia != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	ib = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ib {
		goto aT
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ic
	if ic != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	id = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < id {
		goto aU
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ie
	if ie != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ig {
		goto aV
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ih
	if ih != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aV:
	aV = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aV
	if aV == 0 {
		cJ = 0
		cK = 1
		goto p
	}
	ii = 0
	ij = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[74])))
	p7 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[187])))
	p8 = m.Env.PyDict_SetItem(m, p6, p7, aV)
	a = m.M
	if p8 < ii {
		N = ii
		goto f
	}
	ik = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ik {
		U = b
		goto i
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = il
	if il != 0 {
		U = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	U = b
	goto i
a0:
	qg = m.Env.PyErr_Occurred(m)
	a = m.M
	if qg != 0 {
		U = b
		goto i
	}
	qh = m.G1
	qi = m.G3
	qj = *(*int32)(unsafe.Add(a, uint32(qi)))
	m.Env.PyErr_SetString(m, qj, qh+43401)
	a = m.M
	U = b
	goto i
a2:
	iT = 0
	goto a3
}
