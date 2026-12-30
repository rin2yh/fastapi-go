//go:build !arm64 && !amd64

package p31

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p30"
	"unsafe"
)

func Fn305(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, e, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)+48))
	e = m.G5
	if c != 0 {
		a = c
	} else {
		a = e
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(b, uint32(a))) = d + 1
	}
	return a
}
func Fn1314(m *base.Module, l0 int32) int32 {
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
	n3 = m.G33
	if l0 == n3 {
		goto aG
	}
	n4 = m.G34
	if l0 == n4 {
		goto aG
	}
	n5 = m.G5
	if l0 != n5 {
		goto ct
	}
aG:
	n6 = m.G33
	eV = base.B2i32(l0 == n6)
cu:
	if eV == 0 {
		goto cv
	}
	b5 = 0
	l = Fn1176(m, l0, b5, b5)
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
	Fn1009(m, nV+51783, aD, nV+2354)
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
	d = Fn1001(m, fl, fm, fn)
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
	oa = m.G15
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
	e5 = Fn1191(m, ok)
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
	on = m.G8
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
	c5 = Fn1012(m, c4)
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
	os = m.G8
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
	c7 = Fn1012(m, c6)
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
	oz = m.G26
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_Format(m, oA, oy+62991, b+16)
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
	oE = m.G33
	if v == oE {
		goto aN
	}
	oF = m.G34
	if v == oF {
		goto aN
	}
	oG = m.G5
	if v != oG {
		goto c8
	}
aN:
	oH = m.G33
	fC = base.B2i32(v == oH)
c9:
	if fC == 0 {
		goto aO
	}
	b8 = 0
	n = Fn1176(m, v, b8, b8)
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
	oY = m.G26
	oZ = *(*int32)(unsafe.Add(a, uint32(oY)))
	o0 = m.Env.PyErr_Format(m, oZ, oX+62991, b+256)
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
	tp = Fn1263(m)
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
	o4 = m.G34
	o5 = m.G33
	fW = base.B2i32(c == o5) | (base.B2i32(c == o4) | base.B2i32(c == o3))
	if fW != 1 {
		goto de
	}
	o6 = m.G33
	fZ = base.B2i32(c == o6)
df:
	if fZ == 0 {
		goto a1
	}
	ca = 0
	o = Fn1176(m, c, ca, ca)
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
	aU = Fn1176(m, c, bo, bo)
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
	px = Fn1001(m, bs, gx, gv)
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
	py = m.G16
	if gC == py {
		goto do
	}
	pz = m.G22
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
	tk = m.G22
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
	oL = m.G15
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
	fL = Fn1191(m, oV)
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
	bQ = Fn1176(m, d, -1, 1)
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
	sh = Fn1001(m, aL, cv, cw)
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
	jU = 26280
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jT + jU
	rX = m.G39
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.Env.PyErr_Format(m, rY, jT+49410, b+240)
	a = m.M
	ed = dF
	goto ad
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gS
	jR = m.G1
	if aG != 0 {
		goto d3
	}
	jS = 26280
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jR + jS
	rU = m.G39
	rV = *(*int32)(unsafe.Add(a, uint32(rU)))
	rW = m.Env.PyErr_Format(m, rV, jR+49410, b+80)
	a = m.M
	goto aU
a1:
	if fW == 0 {
		goto d5
	}
	rT = m.G33
	jV = base.B2i32(c == rT)
	goto bi
dg:
	o9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	pa = m.G15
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
	f9 = Fn1191(m, pk)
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
	pn = m.G8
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
	dh = Fn1012(m, dg)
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
	pP = m.G26
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.Env.PyErr_Format(m, pQ, pO+62991, b+96)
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
	ps = m.G8
	pt = *(*int32)(unsafe.Add(a, uint32(ps)))
	pu = m.Env.PyErr_GivenExceptionMatches(m, gp, pt)
	a = m.M
	if pu == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
en:
	gq = Fn1012(m, di)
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
	pJ = Fn1263(m)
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
	pC = m.G39
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = m.Env.PyErr_Format(m, pD, pB+98481, b+48)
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
	gK = 26280
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gJ + gK
	pF = m.G39
	pG = *(*int32)(unsafe.Add(a, uint32(pF)))
	pH = m.Env.PyErr_Format(m, pG, gJ+49410, b+64)
	a = m.M
	e = dm
	f = aF
	goto a
ev:
	gK = 99017
	goto ew
er:
	gW = 0
	pK = m.T0[dq].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	pL = Fn1266(m, pK, 2)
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
	qg = Fn1001(m, bx, hr, hq)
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
	p0 = m.G33
	if W == p0 {
		goto br
	}
	p1 = m.G34
	if W == p1 {
		goto br
	}
	p2 = m.G5
	if W != p2 {
		goto eI
	}
br:
	p3 = m.G33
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
	pX = m.G12
	if ds == pX {
		goto t
	}
	pY = m.G11
	if ds != pY {
		goto eK
	}
	if J != bu {
		goto t
	}
	bv = 1
	goto u
eK:
	pZ = m.G15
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
	rA = Fn1001(m, bH, jc, ja)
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
	rB = m.G16
	if jh == rB {
		goto eO
	}
	rC = m.G22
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
	qb = m.G8
	qc = *(*int32)(unsafe.Add(a, uint32(qb)))
	qd = m.Env.PyErr_GivenExceptionMatches(m, hj, qc)
	a = m.M
	if qd == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eV:
	hk = Fn1012(m, dx)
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
	qh = m.G16
	if hw == qh {
		goto eY
	}
	qi = m.G22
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
	ql = m.G39
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	qn = m.Env.PyErr_Format(m, qm, qk+98481, b+208)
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
	hF = 26280
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hE + hF
	qo = m.G39
	qp = *(*int32)(unsafe.Add(a, uint32(qo)))
	qq = m.Env.PyErr_Format(m, qp, hE+49410, b+224)
	a = m.M
e9:
	at = 0
	au = c
	av = 1264
	aw = g
	ax = hD
	goto j
fa:
	hF = 99017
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
	qs = Fn1263(m)
	a = m.M
	if qs == dF {
		goto dZ
	}
	ed = dF
	goto ad
fd:
	qt = m.T0[dE].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	qu = Fn1266(m, qt, 2)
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
	qB = m.G8
	qC = *(*int32)(unsafe.Add(a, uint32(qB)))
	qD = m.Env.PyErr_GivenExceptionMatches(m, h3, qC)
	a = m.M
	if qD == 0 {
		goto be
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fi:
	h4 = Fn1012(m, dG)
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
	S = Fn1001(m, bA, ig, ie)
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
	qN = m.G22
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
	ap = Fn1176(m, d, -1, 1)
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
	aq = Fn1176(m, d, -2, 1)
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
	q2 = m.G33
	if aa == q2 {
		goto bQ
	}
	q3 = m.G34
	if aa == q3 {
		goto bQ
	}
	q4 = m.G5
	if aa != q4 {
		goto fz
	}
bQ:
	q5 = m.G33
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
	qZ = m.G12
	if dK == qZ {
		goto x
	}
	q0 = m.G11
	if dK != q0 {
		goto fB
	}
	if F != bB {
		goto x
	}
	bC = 1
	goto y
fB:
	q1 = m.G15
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
	ri = m.G33
	if ab == ri {
		goto bS
	}
	rj = m.G34
	if ab == rj {
		goto bS
	}
	rk = m.G5
	if ab != rk {
		goto fD
	}
bS:
	rl = m.G33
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
	rf = m.G12
	if dM == rf {
		goto z
	}
	rg = m.G11
	if dM != rg {
		goto fF
	}
	if G != bD {
		goto z
	}
	bE = 1
	goto A
fF:
	rh = m.G15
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
	rq = m.G8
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
	dP = Fn1012(m, dO)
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
	rv = m.G8
	rw = *(*int32)(unsafe.Add(a, uint32(rv)))
	rx = m.Env.PyErr_GivenExceptionMatches(m, i4, rw)
	a = m.M
	if rx == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fH:
	i5 = Fn1012(m, dQ)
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
	rM = Fn1263(m)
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
	rF = m.G39
	rG = *(*int32)(unsafe.Add(a, uint32(rF)))
	rH = m.Env.PyErr_Format(m, rG, rE+98481, b+112)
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
	jp = 26280
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jo + jp
	rI = m.G39
	rJ = *(*int32)(unsafe.Add(a, uint32(rI)))
	rK = m.Env.PyErr_Format(m, rJ, jo+49410, b+128)
	a = m.M
	e = dU
	f = aY
	goto a
fQ:
	jp = 99017
	goto fR
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jw
	jD = m.G1
	if aZ != 0 {
		goto fS
	}
	jE = 26280
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jD + jE
	rP = m.G39
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)))
	rR = m.Env.PyErr_Format(m, rQ, jD+49410, b+144)
	a = m.M
	d7 = ct
	goto ag
fL:
	jz = 0
	rN = m.T0[dX].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	rO = Fn1266(m, rN, 2)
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
	jE = 99017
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
	jS = 99017
	goto d4
d0:
	jU = 99017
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
	sr = m.G26
	ss = *(*int32)(unsafe.Add(a, uint32(sr)))
	st = m.Env.PyErr_Format(m, ss, sq+62991, b+32)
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
	r6 = m.G8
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
	d0 = Fn1012(m, dZ)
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
	sj = m.G22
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
	a1 = Fn1001(m, bR, kC, kB)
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
	sA = Fn1244(m, d, -1, a1, 1)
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
	sD = m.G8
	sE = *(*int32)(unsafe.Add(a, uint32(sD)))
	sF = m.Env.PyErr_GivenExceptionMatches(m, lc, sE)
	a = m.M
	if sF == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ga:
	ld = Fn1012(m, ef)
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
	Fn1009(m, cI+51783, a2, cI+2354)
	a = m.M
	Fn1169(m, ao, b+276, b+284, b+280)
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
	q = Fn1001(m, bW, lN, lM)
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
	s6 = m.G16
	if lS == s6 {
		goto gh
	}
	s7 = m.G22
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
	sP = m.G30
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
	sV = m.G30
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
	s1 = m.G8
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)))
	s3 = m.Env.PyErr_GivenExceptionMatches(m, lG, s2)
	a = m.M
	if s3 == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gx:
	lH = Fn1012(m, er)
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
	ta = m.G39
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = m.Env.PyErr_Format(m, tb, s9+98481, b+160)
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
	l1 = 26280
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lZ + l1
	td = m.G39
	te = *(*int32)(unsafe.Add(a, uint32(td)))
	tf = m.Env.PyErr_Format(m, te, lZ+49410, b+176)
	a = m.M
	cM = ev
	goto D
gF:
	l1 = 99017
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
	ti = Fn1266(m, th, 2)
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
	mR = 26280
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mQ + mR
	tq = m.G39
	tr = *(*int32)(unsafe.Add(a, uint32(tq)))
	ts = m.Env.PyErr_Format(m, tr, mQ+49410, b+192)
	a = m.M
	a8 = eE
	a9 = bX
	ba = 0
	bb = aA
	goto f
gH:
	mR = 99017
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
	tA = m.G15
	if nl == tA {
		goto cn
	}
	tB = m.G5
	if b2 == tB {
		goto cn
	}
	nm = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(nl)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nm + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tC
	tD = m.G26
	tE = *(*int32)(unsafe.Add(a, uint32(tD)))
	tF = m.Env.PyErr_Format(m, tE, nm+26051, b)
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
	tI = Fn1001(m, b3, nr, ns)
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
	Fn1044(m, b4, eP, eP)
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
func Fn5799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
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
	Fn5664(m, sF+49688, D, sF+1996)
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
	tk = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[23])))
	tl = m.Env.PyDict_SetItem(m, c, tk, l0)
	a = m.M
	if tl < jg {
		r4 = jg
		goto ao
	}
	jh = 0
	tm = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[24])))
	to = m.Env.PyDict_SetItem(m, c, tn, l1)
	a = m.M
	if to < jh {
		r4 = jh
		goto ao
	}
	tp = m.G33
	if l3 == tp {
		goto ap
	}
	tq = m.G34
	if l3 == tq {
		goto ap
	}
	tr = m.G5
	if l3 != tr {
		goto cB
	}
ap:
	ts = m.G33
	jk = base.B2i32(l3 == ts)
cC:
	if jk == 0 {
		goto aq
	}
	jl = 0
	tt = m.G1
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[25])))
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
	tw = m.G33
	if l4 == tw {
		goto at
	}
	tx = m.G34
	if l4 == tx {
		goto at
	}
	ty = m.G5
	if l4 != ty {
		goto cD
	}
at:
	tz = m.G33
	jo = base.B2i32(l4 == tz)
cE:
	if jo == 0 {
		goto au
	}
	jp = 0
	tA = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[26])))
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
	tD = m.G33
	if l9 == tD {
		goto av
	}
	tE = m.G34
	if l9 == tE {
		goto av
	}
	tF = m.G5
	if l9 != tF {
		goto cF
	}
av:
	tG = m.G33
	js = base.B2i32(l9 == tG)
cG:
	if js == 0 {
		goto aw
	}
	jt = 0
	tH = m.G1
	tI = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[27])))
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
	tK = m.G33
	if l10 == tK {
		goto ax
	}
	tL = m.G34
	if l10 == tL {
		goto ax
	}
	tM = m.G5
	if l10 != tM {
		goto cH
	}
ax:
	tN = m.G33
	jw = base.B2i32(l10 == tN)
cI:
	if jw == 0 {
		goto ay
	}
	jx = 0
	tO = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[28])))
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
	tR = m.G33
	if l11 == tR {
		goto az
	}
	tS = m.G34
	if l11 == tS {
		goto az
	}
	tT = m.G5
	if l11 != tT {
		goto cJ
	}
az:
	tU = m.G33
	jA = base.B2i32(l11 == tU)
cK:
	if jA == 0 {
		goto aA
	}
	jB = 0
	tV = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[29])))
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
	tZ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[30])))
	t0 = m.Env.PyDict_SetItem(m, d, tZ, l2)
	a = m.M
	if t0 < jC {
		r3 = jC
		goto aB
	}
	jD = 0
	t1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[31])))
	t3 = m.Env.PyDict_SetItem(m, d, t2, c)
	a = m.M
	if t3 < jD {
		r3 = jD
		goto aB
	}
	t4 = m.G33
	if l8 == t4 {
		goto aC
	}
	t5 = m.G34
	if l8 == t5 {
		goto aC
	}
	t6 = m.G5
	if l8 != t6 {
		goto cL
	}
aC:
	t7 = m.G33
	jG = base.B2i32(l8 == t7)
cM:
	if jG == 0 {
		goto aD
	}
	jH = 0
	t8 = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[32])))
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
	ub = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[33])))
	hv = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[34])))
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
	ud = m.G8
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
	jL = Fn5667(m, hv)
	a = m.M
	if jL == 0 {
		iS = gv
		goto W
	}
	ax = jL
	goto aF
cO:
	ug = m.G5
	uh = m.G34
	ui = m.G33
	jM = base.B2i32(l6 == ui) | (base.B2i32(l6 == uh) | base.B2i32(l6 == ug))
	if jM != 1 {
		goto cR
	}
	uj = m.G33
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
	ul = m.G22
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
	j = Fn5662(m, eX, j3, j4)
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
	uq = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[33])))
	hD = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[35])))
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
	us = m.G8
	ut = *(*int32)(unsafe.Add(a, uint32(us)))
	uu = m.Env.PyErr_GivenExceptionMatches(m, kd, ut)
	a = m.M
	if uu == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	ke = Fn5667(m, hD)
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
	yd = Fn5765(m)
	a = m.M
	if yd != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ry
	rB = m.G1
	if cO != 0 {
		goto c6
	}
	rC = 26280
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = rB + rC
	ye = m.G39
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_Format(m, yf, rB+49410, b+128)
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
	aC = Fn5662(m, e6, lI, lJ)
	a = m.M
	Fn5645(m, hW)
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
	u8 = m.G22
	if lM == u8 {
		goto db
	}
	u9 = m.G16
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
	vd = m.G22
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
	Fn5645(m, q)
	a = m.M
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[36])))
	bx = Fn5659(m, xi)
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
	cL = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[37])))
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
	uy = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[33])))
	hI = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[38])))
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
	k = Fn5662(m, e0, kG, kH)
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
	uF = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[33])))
	hM = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[39])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(uM)+uint32(_consts[40])))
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
	uA = m.G8
	uB = *(*int32)(unsafe.Add(a, uint32(uA)))
	uC = m.Env.PyErr_GivenExceptionMatches(m, kA, uB)
	a = m.M
	if uC == 0 {
		goto aR
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	kB = Fn5667(m, hI)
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
	uH = m.G8
	uI = *(*int32)(unsafe.Add(a, uint32(uH)))
	uJ = m.Env.PyErr_GivenExceptionMatches(m, kO, uI)
	a = m.M
	if uJ == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dC:
	kP = Fn5667(m, hM)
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
	uN = m.G16
	if k6 == uN {
		goto dF
	}
	uO = m.G22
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
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[41])))
	bq = Fn5659(m, u1)
	a = m.M
	if bq == 0 {
		goto aX
	}
	u2 = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[42])))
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
	uR = m.G39
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_Format(m, uS, uQ+98481, b+96)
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
	lf = 26280
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = le + lf
	uU = m.G39
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = m.Env.PyErr_Format(m, uV, le+49410, b+112)
	a = m.M
	iQ = ld
	iR = hQ
	goto Z
dP:
	lf = 99017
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
	uZ = Fn5762(m, uY, 2)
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
	x8 = Fn5765(m)
	a = m.M
	if x8 != 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iJ
	x9 = m.G1
	ya = m.G39
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	yc = m.Env.PyErr_Format(m, yb, x9+49410, b+32)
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
	xY = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[43])))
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
	qh = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[44])))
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
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[41])))
	bs = Fn5659(m, vj)
	a = m.M
	if bs == 0 {
		goto bw
	}
	vk = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[42])))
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
	vf = m.G37
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	vh = Fn5686(m, lZ, vg)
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
	vo = m.G33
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
	aD = Fn5662(m, fb, mq, mp)
	a = m.M
	Fn5645(m, h7)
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
	vr = m.G22
	if mv == vr {
		goto d9
	}
	vs = m.G16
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
	vw = m.G22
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
	Fn5645(m, S)
	a = m.M
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[36])))
	bu = Fn5659(m, wm)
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
	xc = Fn5765(m)
	a = m.M
	if xc != 0 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iu
	xd = m.G1
	xe = m.G39
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	xg = m.Env.PyErr_Format(m, xf, xd+49410, b+80)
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
	vB = m.G33
	if f == vB {
		goto bL
	}
	vC = m.G34
	if f == vC {
		goto bL
	}
	vD = m.G5
	if f != vD {
		goto em
	}
bL:
	vE = m.G33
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
	Fn5645(m, gL)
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
	vy = m.G37
	vz = *(*int32)(unsafe.Add(a, uint32(vy)))
	vA = Fn5686(m, mI, vz)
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
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[45])))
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
	Fn5645(m, mR)
	a = m.M
	dS = Fn5800(m, f, cP)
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
	Fn5645(m, mX)
	a = m.M
	m0 = 0
	vK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[46])))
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
	vS = *(*int32)(unsafe.Add(a, uint32(vR)+uint32(_consts[47])))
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
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[48])))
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
	vY = m.G33
	if l7 == vY {
		goto bR
	}
	vZ = m.G34
	if l7 == vZ {
		goto bR
	}
	v0 = m.G5
	if l7 != v0 {
		goto ew
	}
bR:
	v1 = m.G33
	m4 = base.B2i32(l7 == v1)
ex:
	if m4 == 0 {
		goto bS
	}
	v2 = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[49])))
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
	v5 = m.G33
	if l13 == v5 {
		goto bT
	}
	v6 = m.G34
	if l13 == v6 {
		goto bT
	}
	v7 = m.G5
	if l13 != v7 {
		goto ey
	}
bT:
	v8 = m.G33
	m6 = base.B2i32(l13 == v8)
ez:
	if m6 == 0 {
		goto bU
	}
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[50])))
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
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+uint32(_consts[51])))
	aG = Fn5659(m, wd)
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
	wf = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[52])))
	cQ = Fn5659(m, wf)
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
	wh = *(*int32)(unsafe.Add(a, uint32(wg)+uint32(_consts[53])))
	dU = Fn5698(m, cQ, wh, dT)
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
	nh = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dU
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gK
	wk = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[54])))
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
	Fn5645(m, gK)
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
	Fn5645(m, R)
	a = m.M
	wp = m.G5
	if T == wp {
		R = T
		aF = dW
		S = V
		goto p
	}
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[55])))
	bv = Fn5659(m, wr)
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
	T = Fn5662(m, ff, nz, ny)
	a = m.M
	Fn5645(m, ik)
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
	cT = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[56])))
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
	Fn5645(m, fg)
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
	wv = m.G16
	if nP == wv {
		goto eR
	}
	ww = m.G22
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
	Fn5645(m, t)
	a = m.M
	Fn5645(m, s)
	a = m.M
	Fn5645(m, r)
	a = m.M
	wM = m.G33
	if ab == wM {
		goto b9
	}
	wN = m.G34
	if ab == wN {
		goto b9
	}
	wO = m.G5
	if ab != wO {
		goto eV
	}
b9:
	wP = m.G33
	ol = base.B2i32(ab == wP)
eW:
	if ol == 0 {
		goto z
	}
	wQ = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[44])))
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
	iu = wG + 26280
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
	wA = m.G39
	wB = *(*int32)(unsafe.Add(a, uint32(wA)))
	wC = m.Env.PyErr_Format(m, wB, wz+98481, b+48)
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
	nZ = 26280
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nY + nZ
	wD = m.G39
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	wF = m.Env.PyErr_Format(m, wE, nY+49410, b+64)
	a = m.M
	goto bH
e8:
	nZ = 99017
	goto e9
e3:
	wI = m.G1
	dY = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if dY == 0 {
		iu = wI + 99017
		iv = 1
		iw = 0
		goto ah
	}
	wJ = m.G1
	fl = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if fl == 0 {
		iu = wJ + 26280
		iv = 2
		iw = dY
		goto ah
	}
	ob = 0
	wK = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	wL = Fn5762(m, wK, 3)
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
	wX = m.G33
	if aa == wX {
		goto cd
	}
	wY = m.G34
	if aa == wY {
		goto cd
	}
	wZ = m.G5
	if aa != wZ {
		goto fa
	}
cd:
	w0 = m.G33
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
	wW = *(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[57])))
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
	w6 = m.G33
	if Z == w6 {
		goto cg
	}
	w7 = m.G34
	if Z == w7 {
		goto cg
	}
	w8 = m.G5
	if Z != w8 {
		goto ff
	}
cg:
	w9 = m.G33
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
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[57])))
	gV = m.Env.PyObject_VectorcallMethod(m, xb, b+144, int32(-2147483646), oS)
	a = m.M
	Fn5645(m, f)
	a = m.M
	if gV != 0 {
		goto fi
	}
	cV = oS
	cW = 651
	goto d
fc:
	w1 = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(w1)+uint32(_consts[43])))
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
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[57])))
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
	Fn5645(m, p)
	a = m.M
	xl = m.G5
	if X == xl {
		aE = d1
		p = X
		q = am
		goto n
	}
	xm = m.G1
	xn = *(*int32)(unsafe.Add(a, uint32(xm)+uint32(_consts[55])))
	by = Fn5659(m, xn)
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
	X = Fn5662(m, fm, pe, pf)
	a = m.M
	Fn5645(m, iz)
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
	cX = *(*int32)(unsafe.Add(a, uint32(xq)+uint32(_consts[56])))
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
	Fn5645(m, gW)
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
	xr = m.G16
	if pz == xr {
		goto fy
	}
	xs = m.G22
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
	Fn5645(m, ai)
	a = m.M
	Fn5645(m, ah)
	a = m.M
	Fn5645(m, ag)
	a = m.M
	xI = m.G33
	if ad == xI {
		goto cr
	}
	xJ = m.G34
	if ad == xJ {
		goto cr
	}
	xK = m.G5
	if ad != xK {
		goto fC
	}
cr:
	xL = m.G33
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
	iJ = xC + 26280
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
	xw = m.G39
	xx = *(*int32)(unsafe.Add(a, uint32(xw)))
	xy = m.Env.PyErr_Format(m, xx, xv+98481, b)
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
	pJ = 26280
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pI + pJ
	xz = m.G39
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	xB = m.Env.PyErr_Format(m, xA, pI+49410, b+16)
	a = m.M
	iN = iE
	iO = pH
	goto ae
fJ:
	pJ = 99017
	goto fK
fE:
	xE = m.G1
	d4 = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if d4 == 0 {
		iJ = xE + 99017
		iK = pU
		iL = 1
		goto af
	}
	xF = m.G1
	fr = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if fr == 0 {
		iJ = xF + 26280
		iK = d4
		iL = 2
		goto af
	}
	pV = 0
	xG = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	xH = Fn5762(m, xG, 3)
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
	xT = m.G33
	if ae == xT {
		goto cu
	}
	xU = m.G34
	if ae == xU {
		goto cu
	}
	xV = m.G5
	if ae != xV {
		goto fL
	}
cu:
	xW = m.G33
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
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[57])))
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
	x2 = m.G33
	if af == x2 {
		goto cx
	}
	x3 = m.G34
	if af == x3 {
		goto cx
	}
	x4 = m.G5
	if af != x4 {
		goto fO
	}
cx:
	x5 = m.G33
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
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[57])))
	g5 = m.Env.PyObject_VectorcallMethod(m, x7, b+144, int32(-2147483646), qX)
	a = m.M
	Fn5645(m, f)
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
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[57])))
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
	rC = 99017
	goto c7
}
func Fn7242(m *base.Module, l0 int32) int32 {
	a := m.M
	var kX, b, kY, dD, kZ, k0, k1, dE, dF, ca, cv, dG, dH, dI, dJ, dK int32
	var dL, cw, k2, k3, k4, k5, cx, dM, cy, dN, k6, dO, cz, k7, dP, k8 int32
	var dQ, dR, dS, dT, dU, dV, dW, cA, I, bx, dX, dY, cB, k9, la, a3 int32
	var cb, aL, lb, lc, dZ, d0, ld, d1, d2, cC, by, le, lf, cD, cc, cE int32
	var cF, cd, ce, cG, cH, cf, cI, lg, lh, d3, d4, cg, li, ch, d5, d6 int32
	var lj, d7, d8, cJ, ci, d9, lk, ea, eb, cK, cL, ec, ed, ee, ef, eg int32
	var cM, ab, ac, ll, lm, ln, eh, lo, ei, lp, ej, lq, ek, lr, el, ls int32
	var em, lt, en, lu, eo, lv, ep, lw, eq, bz, er, es, et, eu, lx, ly int32
	var cN, lz, lA, lB, ev, ew, ex, ey, ez, eA, eB, lC, lD, lE, lF, cO int32
	var lG, eC, lH, lI, lJ, cP, lK, lL, lM, lN, cQ, lO, lP, eD, lQ, lR int32
	var lS, lT, lU, lV, lW, lX, lY, lZ, l1, l2, l3, l4, l5, l6, l7, l8 int32
	var l9, ma, mb, eE, a4, eF, eG, mc, md, me, eH, eI, cR, mf, mg, a5 int32
	var eJ, mh, mi, mj, eK, eL, cS, mk, ml, a6, eM, mm, mn, mo, eN, eO int32
	var cT, mp, mq, a7, eP, mr, ms, mt, eQ, eR, cU, mu, mv, a8, eS, mw int32
	var mx, my, eT, eU, cV, mz, mA, a9, eV, mB, mC, mD, eW, eX, cW, mE int32
	var mF, ba, eY, mG, mH, mI, eZ, e0, cX, mJ, mK, bb, e1, mL, mM, mN int32
	var e2, e3, cY, mO, mP, bc, e4, mQ, mR, mS, e5, e6, cZ, mT, mU, bd int32
	var e7, mV, mW, mX, e8, e9, cj, mY, mZ, m0, be, c0, m1, m2, c1, fa int32
	var bf, m3, m4, m5, fb, fc, fd, fe, ff, c2, m6, m7, bg, fg, m8, m9 int32
	var na, fh, fi, c3, nb, nc, bh, fj, nd, ne, nf, fk, fl, c4, ng, nh int32
	var bi, fm, ni, nj, nk, fn, fo, c5, nl, nm, bj, fp, nn, no, np, fq int32
	var fr, c6, nq, nr, bk, fs, ns, nt, nu, ft, fu, c7, nv, nw, bl, fv int32
	var nx, ny, nz, fw, fx, c8, nA, nB, bm, fy, nC, nD, nE, fz, fA, c9 int32
	var nF, nG, bn, fB, nH, nI, nJ, fC, fD, nK, nL, ah, nM, fE, nN, fF int32
	var nO, nP, bo, fG, fH, fI, fJ, nQ, nR, bp, fK, fL, fM, fN, nS, nT int32
	var nU, fO, fP, bA, fQ, nV, nW, nX, nY, ai, nZ, n0, da, fR, fS, fT int32
	var n1, n2, n3, fU, fV, db, dc, n4, fW, n5, v, fX, bB, dd, n6, n7 int32
	var n8, n9, aj, oa, ob, oc, od, fY, oe, of, fZ, f0, f1, f2, ck, f3 int32
	var bC, og, oh, oi, oj, ad, ok, ol, de, f4, om, on, oo, f5, op, oq int32
	var f6, f7, f8, f9, cl, ga, bD, or, os, ot, ou, ak, ov, ow, ox, oy int32
	var gb, oz, oA, gc, gd, ge, gf, gg, oB, oC, gh, oD, aM, gi, oE, gj int32
	var gk, oF, oG, oH, gl, gm, gn, gp, oI, oJ, al, oK, gq, oL, gr, oM int32
	var oN, aN, gs, gt, gu, F, gv, gw, gx, cm, t, gy, gz, B, df, gA int32
	var gB, oO, h, gC, oP, oQ, gD, gE, gF, H, cn, gG, bE, oR, oS, oT int32
	var oU, ae, oV, oW, oX, oY, oZ, gH, o0, o1, gI, gJ, gK, co, gL, bF int32
	var o2, o3, o4, o5, am, o6, o7, o8, o9, gM, pa, pb, gN, gO, gP, cp int32
	var gQ, bG, pc, pd, pe, pf, an, pg, ph, pi, pj, gR, pk, pl, gS, gT int32
	var gU, cq, gV, bH, pm, pn, po, pp, ao, pq, pr, ps, pt, gW, pu, pv int32
	var gX, gY, gZ, pw, px, ap, py, g0, g1, g2, pz, pA, pB, g3, g4, g5 int32
	var g6, g7, g8, g9, ha, aq, dg, bI, pC, pD, pE, pF, aO, pG, hb, pH int32
	var pI, pJ, hc, hd, dh, di, pK, he, pL, V, hf, bJ, dj, pM, pN, pO int32
	var pP, ar, pQ, pR, pS, pT, hg, pU, pV, hh, hi, hj, hk, hl, pW, pX int32
	var hm, pY, aP, pZ, hn, ho, p0, p1, p2, hp, hq, hr, hs, dk, dl, p3 int32
	var ht, p4, f, hu, bK, dm, p5, p6, p7, p8, as, p9, qa, qb, qc, hv int32
	var qd, qe, hw, hx, hy, hz, hA, cr, bL, qf, qg, qh, qi, at, qj, qk int32
	var ql, qm, hB, qn, qo, hC, hD, hE, hF, hG, dn, bM, qp, qq, qr, qs int32
	var au, qt, qu, qv, qw, hH, qx, qy, hI, hJ, hK, hL, hM, do, bN, qz int32
	var qA, qB, qC, av, qD, qE, qF, qG, hN, qH, qI, hO, hP, hQ, hR, hS int32
	var dp, bO, qJ, qK, qL, qM, aw, qN, qO, qP, qQ, hT, qR, qS, hU, hV int32
	var hW, hX, hY, qT, qU, hZ, qV, aQ, qW, h0, h1, qX, qY, qZ, h2, h3 int32
	var h4, h5, q0, q1, ax, q2, h6, q3, h7, q4, q5, bq, h8, h9, ia, ib int32
	var q6, q7, br, ic, id, ie, ig, q8, q9, ra, ih, ii, rb, rc, ay, rd int32
	var ij, re, ik, rf, rg, bs, il, im, in, rh, ri, bt, io, ip, iq, ir int32
	var rj, rk, rl, is, it, bu, bP, iu, rm, rn, ro, iv, iw, ix, rp, rq int32
	var W, G, iy, cs, P, iz, iA, X, dq, iB, rr, rs, af, rt, ru, iC int32
	var iD, rv, rw, aR, rx, iE, ry, rz, rA, iF, iG, iH, iI, iJ, iK, iL int32
	var iM, bQ, rB, rC, rD, rE, aS, rF, iN, rG, rH, rI, iO, iP, u, bR int32
	var rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY int32
	var rZ, r0, bv, dr, r1, r2, r3, iQ, iR, r4, r5, az, r6, iS, r7, iT int32
	var r8, r9, aT, iU, iV, sa, sb, sc, iW, iX, iY, sd, se, sf, iZ, i0 int32
	var i, sg, sh, aA, si, i1, sj, i2, sk, sl, aU, i3, i4, ds, sm, sn int32
	var so, i5, i6, sp, sq, aB, sr, i7, ss, i8, st, su, aV, i9, ja, sv int32
	var sw, sx, jb, jc, sy, sz, aC, sA, jd, sB, je, sC, sD, aW, jf, jg int32
	var dt, sE, sF, sG, jh, ji, sH, sI, aD, sJ, jj, sK, jk, sL, sM, aX int32
	var jl, jm, sN, sO, sP, jn, jo, sQ, sR, aE, sS, jp, sT, jq, sU, sV int32
	var aY, jr, js, du, sW, sX, sY, jt, ju, sZ, s0, aF, s1, jv, s2, jw int32
	var s3, s4, aZ, jx, jy, s5, s6, s7, jz, jA, jB, s8, s9, ta, jC, jD int32
	var jE, dv, tb, jF, tc, g, bS, jG, td, te, tf, tg, aG, th, ti, tj int32
	var tk, jH, tl, tm, jI, jJ, jK, bT, jL, tn, to, tp, tq, aH, tr, ts int32
	var tt, tu, jM, tv, tw, jN, jO, jP, bU, jQ, tx, ty, tz, tA, aI, tB int32
	var tC, tD, tE, jR, tF, tG, jS, jT, jU, bV, jV, tH, tI, tJ, tK, aJ int32
	var tL, tM, tN, tO, jW, tP, tQ, jX, jY, jZ, bW, j0, tR, tS, tT, tU int32
	var aK, tV, tW, tX, tY, j1, tZ, t0, j2, j3, j4, j5, t1, t2, t3, a0 int32
	var t4, j6, t5, t6, t7, j7, j8, j9, ka, kb, t8, t9, ua, ub, bX, kc int32
	var uc, ud, ue, uf, a1, ug, kd, uh, ui, uj, ke, kf, bY, kg, uk, ul int32
	var um, un, a2, uo, kh, up, uq, ur, ki, kj, kk, us, ut, bZ, ct, kl int32
	var km, kn, ko, bw, kp, uu, uv, uw, kq, kr, ks, kt, ku, kv, kw, kx int32
	var ky, kz, kA, kB, kC, Y, Z, aa, kD, dw, dx, j, k, l, n, kE int32
	var J, Q, R, S, T, U, kF, kG, w, x, y, z, A, kH, kI, b0 int32
	var b1, b2, b3, K, L, N, O, kJ, kK, b4, b5, b6, C, D, E, kL int32
	var kM, b7, b8, b9, o, p, q, kN, kO, r, s, kP, ux, uy, uz, dy int32
	var dz, kQ, kR, c, d, e, uA, kS, uB, uC, dA, kT, cu, uD, kU, kV int32
	var uE, uF, uG, uH, ag, uI, uJ, kW, dB, dC int32
	var uK, uL int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k6, nZ, oa, ok, ov, oE, oV, oW, o6, pg, pq, py, pG, pQ, pZ, p9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qj, qt, qD, qN, qW, rx, rF, th, tr, tB, tL, tV, t4, ug, uo
	kX = m.G0
	b = kX - 256
	m.G0 = b
	kY = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[58])))
	if dD == 0 {
		goto bi
	}
	if dD != l0 {
		goto bj
	}
	dB = 0
	dC = b
p:
	m.G0 = dC + 256
	return dB
bi:
	dE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dE {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dE + 1
bk:
	dF = m.G1
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[58]))) = l0
	ca = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[59]))) = ca
	cv = 0
	if ca != 0 {
		goto bl
	}
	c = b
	d = cv
	e = 1
a:
	uA = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[58])))
	if kS == 0 {
		goto bm
	}
	uB = m.G1
	uC = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[59])))
	if d^1|base.B2i32(uC == 0) != 0 {
		cu = kS
		goto bn
	}
	dA = m.G1
	Fn7271(m, dA+7545, e, dA+1091)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[58])))
	if kT == 0 {
		ag = c
		goto k
	}
	cu = kT
bn:
	uD = m.G1
	*(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[58]))) = 0
	kU = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < kU {
		ag = c
		goto k
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = kV
	if kV != 0 {
		ag = c
		goto k
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	ag = c
k:
	uI = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[58])))
	if uJ != 0 {
		goto bo
	}
	kW = -1
bp:
	dB = kW
	dC = ag
	goto p
bj:
	kZ = m.G1
	k0 = m.G6
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	m.Env.PyErr_SetString(m, k1, kZ+91421)
	a = m.M
	dB = -1
	dC = b
	goto p
bl:
	dG = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < dG {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = dG + 1
bq:
	dH = m.G1
	dI = m.Env.PyImport_AddModuleRef(m, dH+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[60]))) = dI
	if dI == 0 {
		c = b
		d = cv
		e = 1
		goto a
	}
	dJ = m.G1
	dK = m.Env.PyImport_AddModuleRef(m, dJ+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[61]))) = dK
	if dK == 0 {
		c = b
		d = cv
		e = 1
		goto a
	}
	dL = 0
	cw = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[58])))
	k3 = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[60])))
	k4 = m.Env.PyObject_SetAttrString(m, k2, cw+79331, k3)
	a = m.M
	if !(dL <= k4) {
		c = b
		d = dL
		e = 1
		goto a
	}
	k5 = m.G7
	cx = *(*int32)(unsafe.Add(a, uint32(k5)))
	if cx&-65536 == 51314688 {
		goto br
	}
	dM = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(cx) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(cx)>>(uint(dM)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cy + 7550
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cy + 50919
	dN = b + 48
	k6 = m.Env.PyOS_snprintf(m, dN, int32(200), cy+70480, b+dM)
	a = m.M
	dO = 1
	cz = 0
	k7 = m.Env.PyErr_WarnEx(m, cz, dN, dO)
	a = m.M
	if k7 < cz {
		c = b
		d = cz
		e = dO
		goto a
	}
br:
	dP = 0
	k8 = m.G1
	dQ = m.Env.PyTuple_New(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[62]))) = dQ
	if dQ == 0 {
		c = b
		d = dP
		e = 1
		goto a
	}
	dR = 0
	dS = m.G1
	dT = m.Env.PyBytes_FromStringAndSize(m, dS+99017, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[63]))) = dT
	if dT == 0 {
		c = b
		d = dR
		e = 1
		goto a
	}
	dU = 0
	dV = m.G1
	dW = m.Env.PyUnicode_FromStringAndSize(m, dV+99017, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[64]))) = dW
	if dW == 0 {
		c = b
		d = dU
		e = 1
		goto a
	}
	cA = 0
	I = m.Env.PyBytes_FromStringAndSize(m, cA, int32(4889))
	a = m.M
	if I == cA {
		c = b
		d = cA
		e = 1
		goto a
	}
	bx = I + 16
	dX = 0
	dY = dX
	cB = dX
bs:
	k9 = m.G1
	la = int32(*(*uint8)(unsafe.Add(a, uint32(k9+387664+cB))))
	a3 = dY
	cb = la | 65280
	aL = cB + 1
bt:
	if cb&1 == 0 {
		goto bu
	}
	lb = m.G1
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(lb+387664+aL))))
	*(*uint8)(unsafe.Add(a, uint32(bx+a3))) = uint8(lc)
	dZ = 1
	cd = a3 + dZ
	ce = aL + dZ
bv:
	if 4889 <= uint32(cd) {
		goto bw
	}
	if cb&512 == 0 {
		dY = cd
		cB = ce
		goto bs
	}
	a3 = cd
	cb = int32(uint32(cb) >> 1)
	aL = ce
	goto bt
bw:
	if ce != 3711 {
		goto bx
	}
	cG = 0
	cH = cG
	cf = cG
	cI = cG
by:
	lg = m.G1
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(lg+386144+cf))))
	d3 = lh & 63
	d4 = 0
	cg = m.Env.PyUnicode_DecodeUTF8(m, bx+cH, d3, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cg
	if cg == d4 {
		ch = cg
		goto q
	}
	if uint32(cI) < 21 {
		ch = cg
		goto q
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ch = li
q:
	if ch != 0 {
		goto bz
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d5 {
		goto r
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = d6
	if d6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
r:
	c = b
	d = 0
	e = 1
	goto a
bu:
	d0 = aL + 2
	ld = m.G1
	d1 = ld + 387664 + aL
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(d1))))
	cC = d2 & 255
	by = int32(*(*uint8)(unsafe.Add(a, uint32(d1+1))))
	if d2 <= -1 {
		goto bA
	}
	cD = d0
	cc = by
	cE = cC
s:
	cF = cc + 3
	if cF == 0 {
		goto bB
	}
	base.MemoryCopy(m, bx+a3, bx+(a3-(cE+cc))+-3, cF)
bB:
	cd = cF + a3
	ce = cD
	goto bv
bA:
	if !(base.I32_extend8_s(by) < 0) {
		cD = d0
		cc = by & 31
		cE = by<<2&384 + cC
		goto s
	}
	le = m.G1
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(le+387664+aL+2))))
	cD = aL + 3
	cc = lf
	cE = by<<7&16256 + cC
	goto s
bx:
	ux = m.G1
	uy = m.G6
	uz = *(*int32)(unsafe.Add(a, uint32(uy)))
	m.Env.PyErr_SetString(m, uz, ux+69012)
	a = m.M
	dy = 1
	dz = 0
	kQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kQ {
		c = b
		d = dz
		e = dy
		goto a
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kR
	if kR != 0 {
		c = b
		d = dz
		e = dy
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = b
	d = dz
	e = dy
	goto a
bC:
	cJ = d7
	ci = -132
bD:
	d9 = m.G1
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(d9+387520+ci+132))))
	ea = lk & 511
	eb = m.Env.PyBytes_FromStringAndSize(m, bx+cJ, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d9+938804+ci+1856))) = eb
	if eb != 0 {
		goto bE
	}
	cK = 1
	cL = 0
	ec = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ec {
		c = b
		d = cL
		e = cK
		goto a
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ed
	if ed != 0 {
		c = b
		d = cL
		e = cK
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = b
	d = cL
	e = cK
	goto a
bz:
	lj = m.G1
	*(*int32)(unsafe.Add(a, uint32(lj+938804+cf+356))) = ch
	d7 = cH + d3
	d8 = cI + 1
	if d8 != 342 {
		cH = d7
		cf = cf + 4
		cI = d8
		goto by
	}
	goto bC
bF:
	ef = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ef {
		goto t
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eg
	if eg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	cM = 356
bG:
	ab = 1
	ac = 0
	ll = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(ll+938804+cM)))
	ln = m.Env.PyObject_Hash(m, lm)
	a = m.M
	if ln == -1 {
		c = b
		d = ac
		e = ab
		goto a
	}
	eh = cM + 4
	if eh != 1856 {
		cM = eh
		goto bG
	}
	lo = m.G1
	ei = m.Env.PyFloat_FromDouble(m, float64(0.01))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[65]))) = ei
	if ei == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lp = m.G1
	ej = m.Env.PyFloat_FromDouble(m, float64(0.999))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[66]))) = ej
	if ej == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lq = m.G1
	ek = m.Env.PyLong_FromLongLong(m, int64(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[67]))) = ek
	if ek == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lr = m.G1
	el = m.Env.PyLong_FromLongLong(m, int64(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[68]))) = el
	if el == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	ls = m.G1
	em = m.Env.PyLong_FromLongLong(m, int64(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[69]))) = em
	if em == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lt = m.G1
	en = m.Env.PyLong_FromLongLong(m, int64(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[70]))) = en
	if en == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lu = m.G1
	eo = m.Env.PyLong_FromLongLong(m, int64(1000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[71]))) = eo
	if eo == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lv = m.G1
	ep = m.Env.PyLong_FromLongLong(m, int64(4294967295))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[72]))) = ep
	if ep == 0 {
		c = b
		d = ac
		e = ab
		goto a
	}
	lw = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = lw
	eq = 1
	bz = m.Env.PyTuple_Pack(m, eq, b)
	a = m.M
	if bz == 0 {
		goto bH
	}
	er = m.G1
	es = Fn7243(m, 0, er+800160, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[73]))) = es
	et = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < et {
		cN = es
		goto bI
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = eu
	if eu != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bJ:
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[73])))
	cN = ly
bI:
	if cN != 0 {
		ev = cN
		goto u
	}
bH:
	lz = m.Env.PyErr_Occurred(m)
	a = m.M
	if lz == 0 {
		goto bK
	}
	c = b
	d = eq
	e = 1
	goto a
bE:
	ee = ci + 4
	if ee != 0 {
		cJ = cJ + ea
		ci = ee
		goto bD
	}
	goto bF
u:
	ew = m.G1
	ex = 0
	ey = Fn7243(m, ev, ew+800248, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[74]))) = ey
	if ey == ex {
		goto bL
	}
	ez = m.G1
	eA = 0
	eB = Fn7243(m, eA, ez+800268, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[75]))) = eB
	if eB != 0 {
		goto bM
	}
bL:
	lC = m.Env.PyErr_Occurred(m)
	a = m.M
	if lC != 0 {
		goto c
	}
bM:
	lD = m.Env.PyErr_Occurred(m)
	a = m.M
	if lD != 0 {
		goto c
	}
	lE = m.Env.PyErr_Occurred(m)
	a = m.M
	if lE != 0 {
		goto c
	}
	lF = m.Env.PyErr_Occurred(m)
	a = m.M
	if lF != 0 {
		goto c
	}
	cO = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[73])))
	eC = Fn7243(m, lG, cO+800832, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[76]))) = eC
	if eC != 0 {
		goto bN
	}
	lH = m.Env.PyErr_Occurred(m)
	a = m.M
	if lH != 0 {
		goto c
	}
bN:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[77])))
	if lJ == 0 {
		goto bO
	}
	cP = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[58])))
	lL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[78])))
	lM = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[79])))
	lN = m.Env.PyObject_SetAttr(m, lK, lL, lM)
	a = m.M
	if lN < 0 {
		goto c
	}
bO:
	cQ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cQ == 0 {
		goto c
	}
	lO = m.G1
	lP = m.Env.PyDict_GetItemString(m, cQ, lO+7550)
	a = m.M
	if lP != 0 {
		goto bP
	}
	eD = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[58])))
	lR = m.Env.PyDict_SetItemString(m, cQ, eD+7550, lQ)
	a = m.M
	if lR < 0 {
		goto c
	}
bP:
	lS = Fn7244(m)
	a = m.M
	if lS < 0 {
		goto c
	}
	lT = Fn7245(m)
	a = m.M
	if lT < 0 {
		goto c
	}
	lU = Fn7246(m)
	a = m.M
	if lU < 0 {
		goto c
	}
	lV = Fn7247(m)
	a = m.M
	if lV < 0 {
		goto c
	}
	lW = Fn7248(m)
	a = m.M
	if lW < 0 {
		goto c
	}
	lX = Fn7249(m)
	a = m.M
	if lX < 0 {
		goto c
	}
	lY = Fn7250(m)
	a = m.M
	if lY < 0 {
		goto c
	}
	lZ = Fn7251(m)
	a = m.M
	if lZ < 0 {
		goto c
	}
	l1 = Fn7252(m)
	a = m.M
	if l1 < 0 {
		goto c
	}
	l2 = Fn7253(m)
	a = m.M
	if l2 < 0 {
		goto c
	}
	l3 = Fn7254(m)
	a = m.M
	if l3 < 0 {
		goto c
	}
	l4 = Fn7255(m)
	a = m.M
	if l4 < 0 {
		goto c
	}
	l5 = Fn7256(m)
	a = m.M
	if l5 < 0 {
		goto c
	}
	l6 = Fn7257(m)
	a = m.M
	if l6 < 0 {
		goto c
	}
	l7 = Fn7258(m)
	a = m.M
	if l7 < 0 {
		goto c
	}
	l8 = Fn7259(m)
	a = m.M
	if l8 < 0 {
		goto c
	}
	l9 = Fn7260(m)
	a = m.M
	if l9 < 0 {
		goto c
	}
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[80])))
	eE = 0
	a4 = Fn7261(m, mb, eE, eE)
	a = m.M
	if a4 != 0 {
		goto bQ
	}
	r = b
	s = 10
d:
	c = r
	d = 1
	e = s
	goto a
bK:
	lA = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[73])))
	ev = lB
	goto u
c:
	kP = 1
	c = b
	d = kP
	e = kP
	goto a
bQ:
	eF = 0
	eG = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[59])))
	md = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[80])))
	me = m.Env.PyDict_SetItem(m, mc, md, a4)
	a = m.M
	if eF <= me {
		goto bR
	}
	j = a4
	k = 10
	l = eF
	n = 0
b:
	kE = 0
	J = j
	Q = k
	R = l
	S = kE
	T = kE
	U = n
h:
	kF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kF {
		goto v
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kG
	if kG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	if S == 0 {
		b0 = Q
		b1 = R
		b2 = T
		b3 = U
		goto l
	}
	w = Q
	x = R
	y = S
	z = T
	A = U
f:
	kH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < kH {
		b0 = w
		b1 = x
		b2 = z
		b3 = A
		goto l
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kI
	if kI != 0 {
		b0 = w
		b1 = x
		b2 = z
		b3 = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	b0 = w
	b1 = x
	b2 = z
	b3 = A
l:
	if b2 == 0 {
		b4 = b0
		b5 = b1
		b6 = b3
		goto m
	}
	K = b0
	L = b1
	N = b2
	O = b3
i:
	kJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kJ {
		b4 = K
		b5 = L
		b6 = O
		goto m
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kK
	if kK != 0 {
		b4 = K
		b5 = L
		b6 = O
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	b4 = K
	b5 = L
	b6 = O
m:
	if b6 == 0 {
		b7 = b
		b8 = b4
		b9 = b5
		goto n
	}
	C = b4
	D = b5
	E = b6
g:
	kL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < kL {
		b7 = b
		b8 = C
		b9 = D
		goto n
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = kM
	if kM != 0 {
		b7 = b
		b8 = C
		b9 = D
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	b7 = b
	b8 = C
	b9 = D
n:
	if b9 == 0 {
		r = b7
		s = b8
		goto d
	}
	o = b7
	p = b8
	q = b9
e:
	kN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kN {
		r = o
		s = p
		goto d
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kO
	if kO != 0 {
		r = o
		s = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = o
	s = p
	goto d
w:
	r = b
	s = 32
	goto d
bR:
	eH = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eH {
		goto x
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eI
	if eI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
x:
	cR = 0
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[81])))
	a5 = Fn7261(m, mg, cR, cR)
	a = m.M
	if a5 == 0 {
		r = b
		s = 11
		goto d
	}
	eJ = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[59])))
	mi = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[81])))
	mj = m.Env.PyDict_SetItem(m, mh, mi, a5)
	a = m.M
	if !(0 <= mj) {
		j = a5
		k = 11
		l = cR
		n = 0
		goto b
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eK {
		goto y
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eL
	if eL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
y:
	cS = 0
	mk = m.G1
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[82])))
	a6 = Fn7261(m, ml, cS, cS)
	a = m.M
	if a6 == 0 {
		r = b
		s = 12
		goto d
	}
	eM = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[59])))
	mn = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[82])))
	mo = m.Env.PyDict_SetItem(m, mm, mn, a6)
	a = m.M
	if !(0 <= mo) {
		j = a6
		k = 12
		l = cS
		n = 0
		goto b
	}
	eN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eN {
		goto z
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eO
	if eO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	cT = 0
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[83])))
	a7 = Fn7261(m, mq, cT, cT)
	a = m.M
	if a7 == 0 {
		r = b
		s = 13
		goto d
	}
	eP = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[59])))
	ms = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[83])))
	mt = m.Env.PyDict_SetItem(m, mr, ms, a7)
	a = m.M
	if !(0 <= mt) {
		j = a7
		k = 13
		l = cT
		n = 0
		goto b
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < eQ {
		goto A
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = eR
	if eR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
A:
	cU = 0
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[84])))
	a8 = Fn7261(m, mv, cU, cU)
	a = m.M
	if a8 == 0 {
		r = b
		s = 14
		goto d
	}
	eS = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[59])))
	mx = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[84])))
	my = m.Env.PyDict_SetItem(m, mw, mx, a8)
	a = m.M
	if !(0 <= my) {
		j = a8
		k = 14
		l = cU
		n = 0
		goto b
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eT {
		goto B
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eU
	if eU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
B:
	cV = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[85])))
	a9 = Fn7261(m, mA, cV, cV)
	a = m.M
	if a9 == 0 {
		r = b
		s = 15
		goto d
	}
	eV = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[59])))
	mC = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[85])))
	mD = m.Env.PyDict_SetItem(m, mB, mC, a9)
	a = m.M
	if !(0 <= mD) {
		j = a9
		k = 15
		l = cV
		n = 0
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < eW {
		goto C
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = eX
	if eX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
C:
	cW = 0
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[86])))
	ba = Fn7261(m, mF, cW, cW)
	a = m.M
	if ba == 0 {
		r = b
		s = 16
		goto d
	}
	eY = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[59])))
	mH = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[86])))
	mI = m.Env.PyDict_SetItem(m, mG, mH, ba)
	a = m.M
	if !(0 <= mI) {
		j = ba
		k = 16
		l = cW
		n = 0
		goto b
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < eZ {
		goto D
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = e0
	if e0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
D:
	cX = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[87])))
	bb = Fn7261(m, mK, cX, cX)
	a = m.M
	if bb == 0 {
		r = b
		s = 17
		goto d
	}
	e1 = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[59])))
	mM = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[87])))
	mN = m.Env.PyDict_SetItem(m, mL, mM, bb)
	a = m.M
	if !(0 <= mN) {
		j = bb
		k = 17
		l = cX
		n = 0
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < e2 {
		goto E
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = e3
	if e3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
E:
	cY = 0
	mO = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[88])))
	bc = Fn7261(m, mP, cY, cY)
	a = m.M
	if bc == 0 {
		r = b
		s = 18
		goto d
	}
	e4 = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[59])))
	mR = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[88])))
	mS = m.Env.PyDict_SetItem(m, mQ, mR, bc)
	a = m.M
	if !(0 <= mS) {
		j = bc
		k = 18
		l = cY
		n = 0
		goto b
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e5 {
		goto F
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e6
	if e6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
F:
	cZ = 0
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[89])))
	bd = Fn7261(m, mU, cZ, cZ)
	a = m.M
	if bd == 0 {
		r = b
		s = 19
		goto d
	}
	e7 = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[59])))
	mW = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[89])))
	mX = m.Env.PyDict_SetItem(m, mV, mW, bd)
	a = m.M
	if !(0 <= mX) {
		j = bd
		k = 19
		l = cZ
		n = 0
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < e8 {
		goto G
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = e9
	if e9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
G:
	cj = m.G1
	uK = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uK
	mY = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mY
	mZ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[93])))
	be = Fn7261(m, m0, b+48, 4)
	a = m.M
	if be == 0 {
		r = b
		s = 21
		goto d
	}
	c0 = m.G1
	uL = *(*int64)(unsafe.Add(a, uint32(c0)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = uL
	m1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = m2
	c1 = 0
bS:
	fa = *(*int32)(unsafe.Add(a, uint32(b+48+c1)))
	bf = Fn7262(m, be, fa)
	a = m.M
	if bf == 0 {
		goto H
	}
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[59])))
	m5 = m.Env.PyDict_SetItem(m, m4, fa, bf)
	a = m.M
	if m5 < 0 {
		goto H
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < fb {
		goto I
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = fc
	if fc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
I:
	fd = c1 + 4
	if fd != 16 {
		c1 = fd
		goto bS
	}
	fe = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fe {
		goto J
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ff
	if ff != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
J:
	c2 = 0
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[94])))
	bg = Fn7261(m, m7, c2, c2)
	a = m.M
	if bg != 0 {
		goto bT
	}
	r = b
	s = 23
	goto d
o:
	j = v
	k = dw
	l = dx
	n = 0
	goto b
j:
	kD = 0
	w = Y
	x = kD
	y = Z
	z = aa
	A = kD
	goto f
K:
	Y = kB
	Z = kC
	aa = 0
	goto j
L:
	J = kw
	Q = kx
	R = ky
	S = kz
	T = 0
	U = kA
	goto h
M:
	kw = ks
	kx = kt
	ky = ku
	kz = kv
	kA = 0
	goto L
H:
	ks = be
	kt = 21
	ku = 0
	kv = bf
	goto M
bT:
	fg = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[59])))
	m9 = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[94])))
	na = m.Env.PyDict_SetItem(m, m8, m9, bg)
	a = m.M
	if !(0 <= na) {
		j = bg
		k = 23
		l = c2
		n = 0
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fh {
		goto N
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fi
	if fi != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
N:
	c3 = 0
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[95])))
	bh = Fn7261(m, nc, c3, c3)
	a = m.M
	if bh == 0 {
		r = b
		s = 24
		goto d
	}
	fj = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[59])))
	ne = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[95])))
	nf = m.Env.PyDict_SetItem(m, nd, ne, bh)
	a = m.M
	if !(0 <= nf) {
		j = bh
		k = 24
		l = c3
		n = 0
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fk {
		goto O
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = fl
	if fl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
O:
	c4 = 0
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[96])))
	bi = Fn7261(m, nh, c4, c4)
	a = m.M
	if bi == 0 {
		r = b
		s = 25
		goto d
	}
	fm = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[59])))
	nj = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[95])))
	nk = m.Env.PyDict_SetItem(m, ni, nj, bi)
	a = m.M
	if !(0 <= nk) {
		j = bi
		k = 25
		l = c4
		n = 0
		goto b
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fn {
		goto P
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = fo
	if fo != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
P:
	c5 = 0
	nl = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[97])))
	bj = Fn7261(m, nm, c5, c5)
	a = m.M
	if bj == 0 {
		r = b
		s = 26
		goto d
	}
	fp = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[59])))
	no = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[95])))
	np = m.Env.PyDict_SetItem(m, nn, no, bj)
	a = m.M
	if !(0 <= np) {
		j = bj
		k = 26
		l = c5
		n = 0
		goto b
	}
	fq = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fq {
		goto Q
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fr
	if fr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
Q:
	c6 = 0
	nq = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[98])))
	bk = Fn7261(m, nr, c6, c6)
	a = m.M
	if bk == 0 {
		r = b
		s = 27
		goto d
	}
	fs = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[59])))
	nt = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[95])))
	nu = m.Env.PyDict_SetItem(m, ns, nt, bk)
	a = m.M
	if !(0 <= nu) {
		j = bk
		k = 27
		l = c6
		n = 0
		goto b
	}
	ft = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ft {
		goto R
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = fu
	if fu != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
R:
	c7 = 0
	nv = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[99])))
	bl = Fn7261(m, nw, c7, c7)
	a = m.M
	if bl == 0 {
		r = b
		s = 28
		goto d
	}
	fv = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[59])))
	ny = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[99])))
	nz = m.Env.PyDict_SetItem(m, nx, ny, bl)
	a = m.M
	if !(0 <= nz) {
		j = bl
		k = 28
		l = c7
		n = 0
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fw {
		goto S
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = fx
	if fx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
S:
	c8 = 0
	nA = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[100])))
	bm = Fn7261(m, nB, c8, c8)
	a = m.M
	if bm == 0 {
		r = b
		s = 29
		goto d
	}
	fy = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[59])))
	nD = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[100])))
	nE = m.Env.PyDict_SetItem(m, nC, nD, bm)
	a = m.M
	if !(0 <= nE) {
		j = bm
		k = 29
		l = c8
		n = 0
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fz {
		goto T
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fA
	if fA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
T:
	c9 = 0
	nF = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[101])))
	bn = Fn7261(m, nG, c9, c9)
	a = m.M
	if bn == 0 {
		r = b
		s = 30
		goto d
	}
	fB = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[59])))
	nI = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[102])))
	nJ = m.Env.PyDict_SetItem(m, nH, nI, bn)
	a = m.M
	if !(0 <= nJ) {
		j = bn
		k = 30
		l = c9
		n = 0
		goto b
	}
	fC = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fC {
		goto U
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = fD
	if fD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
U:
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[86])))
	ah = Fn7263(m, nL)
	a = m.M
	if ah == 0 {
		goto w
	}
	nM = m.G1
	fE = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[103])))
	nN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fF = *(*int32)(unsafe.Add(a, uint32(nN)+72))
	if fF == 0 {
		goto bU
	}
	nO = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, ah, fE)
	a = m.M
	bo = nO
bV:
	if bo != 0 {
		goto bW
	}
	fG = 0
	K = 32
	L = fG
	N = ah
	O = fG
	goto i
bU:
	nP = m.Env.PyObject_GetAttr(m, ah, fE)
	a = m.M
	bo = nP
	goto bV
bW:
	fH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fH {
		goto V
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fI
	if fI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
V:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fJ
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nR
	bp = Fn7264(m, bo, b+52, -2147483647, fJ)
	a = m.M
	fK = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < fK {
		goto W
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = fL
	if fL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
W:
	if bp == 0 {
		goto w
	}
	fM = 0
	fN = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[59])))
	nT = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[105])))
	nU = m.Env.PyDict_SetItem(m, nS, nT, bp)
	a = m.M
	if !(fM <= nU) {
		j = bp
		k = 32
		l = fM
		n = 0
		goto b
	}
	fO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fO {
		goto X
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fP
	if fP != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
X:
	bA = m.G1
	fQ = 0
	nV = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[106])))
	nW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[107])))
	nX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[59])))
	nY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[108])))
	ai = Fn7265(m, bA+799792, fQ, nV, fQ, nW, nX, nY)
	a = m.M
	if ai == 0 {
		r = b
		s = 35
		goto d
	}
	nZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	n0 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(ai)+64)) = da
	fR = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fR {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fR + 1
bX:
	fS = 0
	fT = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[59])))
	n2 = *(*int32)(unsafe.Add(a, uint32(fT)+uint32(_consts[106])))
	n3 = m.Env.PyDict_SetItem(m, n1, n2, ai)
	a = m.M
	if !(fS <= n3) {
		j = ai
		k = 35
		l = fS
		n = 0
		goto b
	}
	fU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fU {
		goto Y
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fV
	if fV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Y:
	db = 0
	dc = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[62])))
	fW = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[110])))
	n5 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[107])))
	v = Fn7266(m, db, n4, fW, fW, n5, db)
	a = m.M
	if v == 0 {
		r = b
		s = 40
		goto d
	}
	fX = 41
	bB = m.G1
	dd = 0
	n6 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[111])))
	n7 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[107])))
	n8 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[59])))
	n9 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[112])))
	aj = Fn7265(m, bB+799808, dd, n6, dd, n7, n8, n9)
	a = m.M
	if aj == dd {
		dw = fX
		dx = db
		goto o
	}
	oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(v)+4))
	oc = m.G23
	od = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[113])))
	if ob != oc {
		goto bY
	}
	oe = m.Env.PyDict_SetItem(m, v, fY, aj)
	a = m.M
	fZ = oe
bZ:
	f0 = 0
	if fZ < f0 {
		j = v
		k = fX
		l = f0
		n = aj
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f1 {
		goto Z
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f2
	if f2 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	ck = 0
	f3 = 44
	bC = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[114])))
	oh = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[107])))
	oi = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[59])))
	oj = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[115])))
	ad = Fn7265(m, bC+799824, ck, og, ck, oh, oi, oj)
	a = m.M
	if ad == ck {
		dw = f3
		dx = ck
		goto o
	}
	ok = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	ol = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = de
	f4 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < f4 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = f4 + 1
b0:
	om = *(*int32)(unsafe.Add(a, uint32(v)+4))
	on = m.G23
	oo = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[117])))
	if om != on {
		goto b1
	}
	op = m.Env.PyDict_SetItem(m, v, f5, ad)
	a = m.M
	f6 = op
b2:
	f7 = 0
	if f6 < f7 {
		j = v
		k = f3
		l = f7
		n = ad
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f8 {
		goto aa
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f9
	if f9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aa:
	cl = 0
	ga = 60
	bD = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[118])))
	os = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[107])))
	ot = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[59])))
	ou = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[119])))
	ak = Fn7265(m, bD+799840, cl, or, cl, os, ot, ou)
	a = m.M
	if ak == cl {
		dw = ga
		dx = cl
		goto o
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ox = m.G23
	oy = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[120])))
	if ow != ox {
		goto b3
	}
	oz = m.Env.PyDict_SetItem(m, v, gb, ak)
	a = m.M
	gc = oz
b4:
	gd = 0
	if gc < gd {
		j = v
		k = ga
		l = gd
		n = ak
		goto b
	}
	ge = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ge {
		goto ab
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gf
	if gf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ab:
	gg = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[62])))
	oC = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[110])))
	gh = 40
	oD = m.G10
	aM = Fn7267(m, oD, oC, oB, v)
	a = m.M
	if aM != 0 {
		goto b5
	}
	gi = 0
	j = v
	k = gh
	l = gi
	n = gi
	goto b
bY:
	of = m.Env.PyObject_SetItem(m, v, fY, aj)
	a = m.M
	fZ = of
	goto bZ
b1:
	oq = m.Env.PyObject_SetItem(m, v, f5, ad)
	a = m.M
	f6 = oq
	goto b2
b3:
	oA = m.Env.PyObject_SetItem(m, v, gb, ak)
	a = m.M
	gc = oA
	goto b4
b5:
	oE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	gj = 0
	gk = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[59])))
	oG = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[110])))
	oH = m.Env.PyDict_SetItem(m, oF, oG, aM)
	a = m.M
	if oH < gj {
		j = v
		k = gh
		l = gj
		n = aM
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gl {
		goto ac
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gm
	if gm != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ac:
	gn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gn {
		goto ad
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gp
	if gp != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ad:
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[80])))
	al = Fn7263(m, oJ)
	a = m.M
	if al == 0 {
		r = b
		s = 64
		goto d
	}
	oK = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[121])))
	oL = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(oL)+72))
	if gr == 0 {
		goto b6
	}
	oM = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, al, gq)
	a = m.M
	aN = oM
b7:
	if aN != 0 {
		goto b8
	}
	gs = 0
	j = al
	k = 64
	l = gs
	n = gs
	goto b
b6:
	oN = m.Env.PyObject_GetAttr(m, al, gq)
	a = m.M
	aN = oN
	goto b7
b8:
	gt = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gt {
		goto ae
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gu
	if gu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aN
	F = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if F == 0 {
		C = 64
		D = 0
		E = aN
		goto g
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gv {
		goto af
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gw
	if gw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
af:
	gx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gx {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gx + 1
b9:
	cm = 64
	t = Fn7268(m, F)
	a = m.M
	if t == 0 {
		j = F
		k = cm
		l = 0
		n = F
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gy {
		goto ag
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gz
	if gz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ag:
	B = Fn7269(m, t)
	a = m.M
	if B == 0 {
		ks = F
		kt = cm
		ku = 0
		kv = t
		goto M
	}
	df = 0
	gA = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[122])))
	oO = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[107])))
	h = Fn7266(m, B, t, gB, gB, oO, df)
	a = m.M
	if h == df {
		kw = F
		kx = cm
		ky = df
		kz = t
		kA = B
		goto L
	}
	if t == F {
		goto ca
	}
	gC = 0
	oP = m.G1
	oQ = m.Env.PyDict_SetItemString(m, h, oP+79663, F)
	a = m.M
	if oQ < gC {
		J = F
		Q = cm
		R = gC
		S = t
		T = h
		U = B
		goto h
	}
ca:
	gD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gD {
		goto ah
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gE
	if gE != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ah:
	gF = 0
	H = m.Env.PyList_New(m, gF)
	a = m.M
	if H == 0 {
		w = 64
		x = gF
		y = t
		z = h
		A = B
		goto f
	}
	cn = 0
	gG = 65
	bE = m.G1
	oR = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[123])))
	oS = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[107])))
	oT = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[59])))
	oU = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[124])))
	ae = Fn7265(m, bE+799856, cn, oR, cn, oS, oT, oU)
	a = m.M
	if ae == cn {
		J = H
		Q = gG
		R = cn
		S = t
		T = h
		U = B
		goto h
	}
	oV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	oW = m.Env.PyList_Append(m, H, ae)
	a = m.M
	oX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	oY = m.G23
	oZ = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[113])))
	if oX != oY {
		goto cb
	}
	o0 = m.Env.PyDict_SetItem(m, h, gH, ae)
	a = m.M
	gI = o0
cc:
	if 0 <= gI {
		goto cd
	}
	J = H
	Q = gG
	R = ae
	S = t
	T = h
	U = B
	goto h
cb:
	o1 = m.Env.PyObject_SetItem(m, h, gH, ae)
	a = m.M
	gI = o1
	goto cc
cd:
	gJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gJ {
		goto ai
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gK
	if gK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ai:
	co = 0
	gL = 70
	bF = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[125])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[107])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[59])))
	o5 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[126])))
	am = Fn7265(m, bF+799872, co, o2, co, o3, o4, o5)
	a = m.M
	if am == co {
		J = H
		Q = gL
		R = co
		S = t
		T = h
		U = B
		goto h
	}
	o6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	o7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	o8 = m.G23
	o9 = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[127])))
	if o7 != o8 {
		goto ce
	}
	pa = m.Env.PyDict_SetItem(m, h, gM, am)
	a = m.M
	gN = pa
cf:
	if 0 <= gN {
		goto cg
	}
	J = H
	Q = gL
	R = am
	S = t
	T = h
	U = B
	goto h
ce:
	pb = m.Env.PyObject_SetItem(m, h, gM, am)
	a = m.M
	gN = pb
	goto cf
cg:
	gO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gO {
		goto aj
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gP
	if gP != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aj:
	cp = 0
	gQ = 74
	bG = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[128])))
	pd = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[107])))
	pe = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[59])))
	pf = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[129])))
	an = Fn7265(m, bG+799888, cp, pc, cp, pd, pe, pf)
	a = m.M
	if an == cp {
		J = H
		Q = gQ
		R = cp
		S = t
		T = h
		U = B
		goto h
	}
	pg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	ph = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pi = m.G23
	pj = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[130])))
	if ph != pi {
		goto ch
	}
	pk = m.Env.PyDict_SetItem(m, h, gR, an)
	a = m.M
	gS = pk
ci:
	if 0 <= gS {
		goto cj
	}
	J = H
	Q = gQ
	R = an
	S = t
	T = h
	U = B
	goto h
ch:
	pl = m.Env.PyObject_SetItem(m, h, gR, an)
	a = m.M
	gS = pl
	goto ci
cj:
	gT = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gT {
		goto ak
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gU
	if gU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ak:
	cq = 0
	gV = 77
	bH = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[131])))
	pn = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[107])))
	po = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[59])))
	pp = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[132])))
	ao = Fn7265(m, bH+799904, cq, pm, cq, pn, po, pp)
	a = m.M
	if ao == cq {
		J = H
		Q = gV
		R = cq
		S = t
		T = h
		U = B
		goto h
	}
	pq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	pr = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ps = m.G23
	pt = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[133])))
	if pr != ps {
		goto ck
	}
	pu = m.Env.PyDict_SetItem(m, h, gW, ao)
	a = m.M
	gX = pu
cl:
	if 0 <= gX {
		goto cm
	}
	J = H
	Q = gV
	R = ao
	S = t
	T = h
	U = B
	goto h
ck:
	pv = m.Env.PyObject_SetItem(m, h, gW, ao)
	a = m.M
	gX = pv
	goto cl
cm:
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto al
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
al:
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[122])))
	ap = Fn7267(m, B, px, t, h)
	a = m.M
	if ap == 0 {
		J = H
		Q = 64
		R = 0
		S = t
		T = h
		U = B
		goto h
	}
	py = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	Fn7270(m, H, ap)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g0 {
		goto am
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g1
	if g1 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
am:
	g2 = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[59])))
	pA = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[122])))
	pB = m.Env.PyDict_SetItem(m, pz, pA, ap)
	a = m.M
	if !(0 <= pB) {
		w = 64
		x = ap
		y = t
		z = h
		A = B
		goto f
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < g3 {
		goto an
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = g4
	if g4 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
an:
	g5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < g5 {
		goto ao
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = g6
	if g6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ao:
	g7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g7 {
		goto ap
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = g8
	if g8 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ap:
	g9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g9 {
		goto aq
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ha
	if ha != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aq:
	aq = 1
	dg = 0
	bI = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[134])))
	pD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[107])))
	pE = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[59])))
	pF = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[135])))
	aO = Fn7265(m, bI+799920, dg, pC, dg, pD, pE, pF)
	a = m.M
	if aO == 0 {
		c = b
		d = aq
		e = 87
		goto a
	}
	pG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	hb = m.G1
	pH = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[59])))
	pI = *(*int32)(unsafe.Add(a, uint32(hb)+uint32(_consts[134])))
	pJ = m.Env.PyDict_SetItem(m, pH, pI, aO)
	a = m.M
	if !(0 <= pJ) {
		Y = 87
		Z = aO
		aa = dg
		goto j
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hc {
		goto ar
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hd
	if hd != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ar:
	dh = 0
	di = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[62])))
	he = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[136])))
	pL = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[107])))
	V = Fn7266(m, dh, pK, he, he, pL, dh)
	a = m.M
	if V == 0 {
		c = b
		d = aq
		e = 97
		goto a
	}
	hf = 98
	bJ = m.G1
	dj = 0
	pM = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[137])))
	pN = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[107])))
	pO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[59])))
	pP = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[138])))
	ar = Fn7265(m, bJ+799936, dj, pM, dj, pN, pO, pP)
	a = m.M
	if ar == dj {
		Y = hf
		Z = V
		aa = dh
		goto j
	}
	pQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pS = m.G23
	pT = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[113])))
	if pR != pS {
		goto cn
	}
	pU = m.Env.PyDict_SetItem(m, V, hg, ar)
	a = m.M
	hh = pU
co:
	hi = 0
	if hi <= hh {
		goto cp
	}
	w = hf
	x = 0
	y = V
	z = hi
	A = ar
	goto f
cn:
	pV = m.Env.PyObject_SetItem(m, V, hg, ar)
	a = m.M
	hh = pV
	goto co
cp:
	hj = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hj {
		goto as
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hk
	if hk != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
as:
	hl = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[62])))
	pX = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[136])))
	hm = 97
	pY = m.G10
	aP = Fn7267(m, pY, pX, pW, V)
	a = m.M
	if aP == 0 {
		kB = hm
		kC = V
		goto K
	}
	pZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	hn = 0
	ho = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[59])))
	p1 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[136])))
	p2 = m.Env.PyDict_SetItem(m, p0, p1, aP)
	a = m.M
	if !(hn <= p2) {
		w = hm
		x = 0
		y = V
		z = hn
		A = aP
		goto f
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hp {
		goto at
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hq
	if hq != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	hr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hr {
		goto au
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hs
	if hs != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
au:
	dk = 0
	dl = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[62])))
	ht = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[139])))
	p4 = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[107])))
	f = Fn7266(m, dk, p3, ht, ht, p4, dk)
	a = m.M
	if f == 0 {
		c = b
		d = aq
		e = 103
		goto a
	}
	hu = 104
	bK = m.G1
	dm = 0
	p5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[140])))
	p6 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[107])))
	p7 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[59])))
	p8 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[141])))
	as = Fn7265(m, bK+799952, dm, p5, dm, p6, p7, p8)
	a = m.M
	if as == dm {
		Y = hu
		Z = f
		aa = dk
		goto j
	}
	p9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qb = m.G23
	qc = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[113])))
	if qa != qb {
		goto cq
	}
	qd = m.Env.PyDict_SetItem(m, f, hv, as)
	a = m.M
	hw = qd
cr:
	hx = 0
	if hx <= hw {
		goto cs
	}
	w = hu
	x = 0
	y = f
	z = hx
	A = as
	goto f
cq:
	qe = m.Env.PyObject_SetItem(m, f, hv, as)
	a = m.M
	hw = qe
	goto cr
cs:
	hy = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < hy {
		goto av
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = hz
	if hz != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
av:
	hA = 111
	cr = 0
	bL = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[142])))
	qg = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[107])))
	qh = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[59])))
	qi = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[143])))
	at = Fn7265(m, bL+799968, cr, qf, cr, qg, qh, qi)
	a = m.M
	if at == cr {
		Y = hA
		Z = f
		aa = cr
		goto j
	}
	qj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	qk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ql = m.G23
	qm = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[144])))
	if qk != ql {
		goto ct
	}
	qn = m.Env.PyDict_SetItem(m, f, hB, at)
	a = m.M
	hC = qn
cu:
	hD = 0
	if hD <= hC {
		goto cv
	}
	w = hA
	x = 0
	y = f
	z = hD
	A = at
	goto f
ct:
	qo = m.Env.PyObject_SetItem(m, f, hB, at)
	a = m.M
	hC = qo
	goto cu
cv:
	hE = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < hE {
		goto aw
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = hF
	if hF != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aw:
	hG = 135
	dn = 0
	bM = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[145])))
	qq = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[107])))
	qr = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[59])))
	qs = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[146])))
	au = Fn7265(m, bM+799984, 8, qp, dn, qq, qr, qs)
	a = m.M
	if au == dn {
		Y = hG
		Z = f
		aa = dn
		goto j
	}
	qt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	qu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qv = m.G23
	qw = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[147])))
	if qu != qv {
		goto cw
	}
	qx = m.Env.PyDict_SetItem(m, f, hH, au)
	a = m.M
	hI = qx
cx:
	hJ = 0
	if hJ <= hI {
		goto cy
	}
	w = hG
	x = 0
	y = f
	z = hJ
	A = au
	goto f
cw:
	qy = m.Env.PyObject_SetItem(m, f, hH, au)
	a = m.M
	hI = qy
	goto cx
cy:
	hK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hK {
		goto ax
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hL
	if hL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ax:
	hM = 191
	do = 0
	bN = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[148])))
	qA = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[107])))
	qB = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[59])))
	qC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[149])))
	av = Fn7265(m, bN+800000, 8, qz, do, qA, qB, qC)
	a = m.M
	if av == do {
		Y = hM
		Z = f
		aa = do
		goto j
	}
	qD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	qE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qF = m.G23
	qG = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[150])))
	if qE != qF {
		goto cz
	}
	qH = m.Env.PyDict_SetItem(m, f, hN, av)
	a = m.M
	hO = qH
cA:
	hP = 0
	if hP <= hO {
		goto cB
	}
	w = hM
	x = 0
	y = f
	z = hP
	A = av
	goto f
cz:
	qI = m.Env.PyObject_SetItem(m, f, hN, av)
	a = m.M
	hO = qI
	goto cA
cB:
	hQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hQ {
		goto ay
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hR
	if hR != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ay:
	hS = 226
	dp = 0
	bO = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[151])))
	qK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[107])))
	qL = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[59])))
	qM = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[152])))
	aw = Fn7265(m, bO+800016, 8, qJ, dp, qK, qL, qM)
	a = m.M
	if aw == dp {
		Y = hS
		Z = f
		aa = dp
		goto j
	}
	qN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	qO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qP = m.G23
	qQ = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[153])))
	if qO != qP {
		goto cC
	}
	qR = m.Env.PyDict_SetItem(m, f, hT, aw)
	a = m.M
	hU = qR
cD:
	hV = 0
	if hV <= hU {
		goto cE
	}
	w = hS
	x = 0
	y = f
	z = hV
	A = aw
	goto f
cC:
	qS = m.Env.PyObject_SetItem(m, f, hT, aw)
	a = m.M
	hU = qS
	goto cD
cE:
	hW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hW {
		goto az
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hX
	if hX != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
az:
	hY = m.G1
	qT = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[62])))
	qU = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[139])))
	hZ = 103
	qV = m.G10
	aQ = Fn7267(m, qV, qU, qT, f)
	a = m.M
	if aQ == 0 {
		kB = hZ
		kC = f
		goto K
	}
	qW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	h0 = 0
	h1 = m.G1
	qX = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[59])))
	qY = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[139])))
	qZ = m.Env.PyDict_SetItem(m, qX, qY, aQ)
	a = m.M
	if !(h0 <= qZ) {
		w = hZ
		x = 0
		y = f
		z = h0
		A = aQ
		goto f
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h2 {
		goto aA
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h3
	if h3 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aA:
	h4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h4 {
		goto aB
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h5
	if h5 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aB:
	q0 = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[81])))
	ax = Fn7263(m, q1)
	a = m.M
	if ax == 0 {
		c = b
		d = aq
		e = 240
		goto a
	}
	q2 = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[154])))
	q3 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(q3)+72))
	if h7 == 0 {
		goto cF
	}
	q4 = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, ax, h6)
	a = m.M
	bq = q4
cG:
	if bq != 0 {
		goto cH
	}
	h8 = 0
	K = 240
	L = h8
	N = ax
	O = h8
	goto i
cF:
	q5 = m.Env.PyObject_GetAttr(m, ax, h6)
	a = m.M
	bq = q5
	goto cG
cH:
	h9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < h9 {
		goto aC
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ia
	if ia != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aC:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ib
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q7
	br = Fn7264(m, bq, b+52, -2147483647, ib)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ic {
		goto aD
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = id
	if id != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aD:
	if br == 0 {
		c = b
		d = aq
		e = 240
		goto a
	}
	ie = 0
	ig = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[59])))
	q9 = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[156])))
	ra = m.Env.PyDict_SetItem(m, q8, q9, br)
	a = m.M
	if !(ie <= ra) {
		Y = 240
		Z = br
		aa = ie
		goto j
	}
	ih = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ih {
		goto aE
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ii
	if ii != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aE:
	rb = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[83])))
	ay = Fn7263(m, rc)
	a = m.M
	if ay == 0 {
		c = b
		d = aq
		e = 241
		goto a
	}
	rd = m.G1
	ij = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[157])))
	re = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	ik = *(*int32)(unsafe.Add(a, uint32(re)+72))
	if ik == 0 {
		goto cI
	}
	rf = m.T0[ik].(func(*base.Module, int32, int32) int32)(m, ay, ij)
	a = m.M
	bs = rf
cJ:
	if bs != 0 {
		goto cK
	}
	C = 241
	D = 0
	E = ay
	goto g
cI:
	rg = m.Env.PyObject_GetAttr(m, ay, ij)
	a = m.M
	bs = rg
	goto cJ
cK:
	il = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < il {
		goto aF
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = im
	if im != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aF:
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = in
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ri
	bt = Fn7264(m, bs, b+52, -2147483647, in)
	a = m.M
	io = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < io {
		goto aG
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ip
	if ip != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aG:
	if bt == 0 {
		c = b
		d = aq
		e = 241
		goto a
	}
	iq = 0
	ir = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[59])))
	rk = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[158])))
	rl = m.Env.PyDict_SetItem(m, rj, rk, bt)
	a = m.M
	if !(iq <= rl) {
		Y = 241
		Z = bt
		aa = iq
		goto j
	}
	is = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < is {
		goto aH
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = it
	if it != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aH:
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		c = b
		d = aq
		e = 242
		goto a
	}
	bP = 0
	iu = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[59])))
	rn = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[159])))
	ro = m.Env.PyDict_SetItem(m, rm, rn, bu)
	a = m.M
	if !(bP <= ro) {
		iv = 0
		w = 242
		x = iv
		y = bu
		z = iv
		A = bP
		goto f
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iw {
		goto aI
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ix
	if ix != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aI:
	rp = m.G8
	rq = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rq
	W = 1
	G = m.Env.PyTuple_FromArray(m, b+48, W)
	a = m.M
	if G == 0 {
		c = b
		d = W
		e = 245
		goto a
	}
	iy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iy {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = iy + 1
cL:
	cs = 245
	P = Fn7268(m, G)
	a = m.M
	if P == 0 {
		w = cs
		x = 0
		y = G
		z = G
		A = bP
		goto f
	}
	iz = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iz {
		goto aJ
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iA
	if iA != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aJ:
	X = Fn7269(m, P)
	a = m.M
	if X == 0 {
		w = cs
		x = P
		y = G
		z = 0
		A = bP
		goto f
	}
	dq = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[160])))
	rr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[107])))
	rs = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[161])))
	af = Fn7266(m, X, P, iB, iB, rr, rs)
	a = m.M
	if af == 0 {
		w = cs
		x = P
		y = G
		z = X
		A = bP
		goto f
	}
	if P == G {
		goto cM
	}
	rt = m.G1
	ru = m.Env.PyDict_SetItemString(m, af, rt+79663, G)
	a = m.M
	if !(0 <= ru) {
		w = cs
		x = P
		y = G
		z = X
		A = af
		goto f
	}
cM:
	iC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iC {
		goto aK
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iD
	if iD != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aK:
	rv = m.G1
	rw = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[160])))
	aR = Fn7267(m, X, rw, P, af)
	a = m.M
	if aR == 0 {
		K = 245
		L = P
		N = X
		O = af
		goto i
	}
	rx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	iE = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[59])))
	rz = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[160])))
	rA = m.Env.PyDict_SetItem(m, ry, rz, aR)
	a = m.M
	if !(0 <= rA) {
		w = 245
		x = P
		y = aR
		z = X
		A = af
		goto f
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iF {
		goto aL
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iG
	if iG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aL:
	iH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iH {
		goto aM
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iI
	if iI != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aM:
	iJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iJ {
		goto aN
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iK
	if iK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	iL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iL {
		goto aO
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = iM
	if iM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aO:
	bQ = m.G1
	rB = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[162])))
	rC = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[107])))
	rD = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[59])))
	rE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[163])))
	aS = Fn7265(m, bQ+800032, 8, rB, 0, rC, rD, rE)
	a = m.M
	if aS == 0 {
		c = b
		d = W
		e = 249
		goto a
	}
	rF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	iN = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[59])))
	rH = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[162])))
	rI = m.Env.PyDict_SetItem(m, rG, rH, aS)
	a = m.M
	if !(0 <= rI) {
		o = b
		p = 249
		q = aS
		goto e
	}
	iO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iO {
		goto aP
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iP
	if iP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aP:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		c = b
		d = W
		e = 269
		goto a
	}
	bR = 269
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[164])))
	rL = m.G15
	rM = m.Env.PyDict_SetItem(m, u, rK, rL)
	a = m.M
	if rM < 0 {
		o = b
		p = bR
		q = u
		goto e
	}
	rN = m.G1
	rO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[165])))
	rP = m.G11
	rQ = m.Env.PyDict_SetItem(m, u, rO, rP)
	a = m.M
	if rQ < 0 {
		o = b
		p = bR
		q = u
		goto e
	}
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[166])))
	rT = m.G12
	rU = m.Env.PyDict_SetItem(m, u, rS, rT)
	a = m.M
	if rU < 0 {
		o = b
		p = bR
		q = u
		goto e
	}
	rV = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[167])))
	rX = m.G13
	rY = m.Env.PyDict_SetItem(m, u, rW, rX)
	a = m.M
	if rY < 0 {
		o = b
		p = bR
		q = u
		goto e
	}
	rZ = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[168])))
	bv = Fn7263(m, r0)
	a = m.M
	if bv == 0 {
		o = b
		p = bR
		q = u
		goto e
	}
	dr = 0
	r1 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[169])))
	r3 = m.Env.PyDict_SetItem(m, u, r2, bv)
	a = m.M
	if !(dr <= r3) {
		K = 269
		L = u
		N = bv
		O = dr
		goto i
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iQ {
		goto aQ
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = iR
	if iR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aQ:
	r4 = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[99])))
	az = Fn7263(m, r5)
	a = m.M
	if az == 0 {
		o = b
		p = 270
		q = u
		goto e
	}
	r6 = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[170])))
	r7 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	iT = *(*int32)(unsafe.Add(a, uint32(r7)+72))
	if iT == 0 {
		goto cN
	}
	r8 = m.T0[iT].(func(*base.Module, int32, int32) int32)(m, az, iS)
	a = m.M
	aT = r8
cO:
	if aT != 0 {
		goto cP
	}
	K = 270
	L = u
	N = az
	O = dr
	goto i
cN:
	r9 = m.Env.PyObject_GetAttr(m, az, iS)
	a = m.M
	aT = r9
	goto cO
cP:
	iU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < iU {
		goto aR
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = iV
	if iV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aR:
	sa = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[171])))
	sc = m.Env.PyDict_SetItem(m, u, sb, aT)
	a = m.M
	if !(0 <= sc) {
		C = 269
		D = u
		E = aT
		goto g
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iW {
		goto aS
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iX
	if iX != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aS:
	iY = m.G1
	sd = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[59])))
	se = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[172])))
	sf = m.Env.PyDict_SetItem(m, sd, se, u)
	a = m.M
	if !(0 <= sf) {
		o = b
		p = 268
		q = u
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iZ {
		goto aT
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = i0
	if i0 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aT:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i == 0 {
		c = b
		d = W
		e = 273
		goto a
	}
	sg = m.G1
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[95])))
	aA = Fn7263(m, sh)
	a = m.M
	if aA == 0 {
		o = b
		p = 273
		q = i
		goto e
	}
	si = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(si)+uint32(_consts[173])))
	sj = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(sj)+72))
	if i2 == 0 {
		goto cQ
	}
	sk = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, aA, i1)
	a = m.M
	aU = sk
cR:
	if aU != 0 {
		goto cS
	}
	C = 273
	D = i
	E = aA
	goto g
cQ:
	sl = m.Env.PyObject_GetAttr(m, aA, i1)
	a = m.M
	aU = sl
	goto cR
cS:
	i3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < i3 {
		goto aU
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = i4
	if i4 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aU:
	ds = 0
	sm = m.G1
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[174])))
	so = m.Env.PyDict_SetItem(m, i, sn, aU)
	a = m.M
	if !(ds <= so) {
		K = 273
		L = i
		N = aU
		O = ds
		goto i
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < i5 {
		goto aV
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = i6
	if i6 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aV:
	sp = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[95])))
	aB = Fn7263(m, sq)
	a = m.M
	if aB == 0 {
		o = b
		p = 273
		q = i
		goto e
	}
	sr = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[175])))
	ss = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(ss)+72))
	if i8 == 0 {
		goto cT
	}
	st = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, aB, i7)
	a = m.M
	aV = st
cU:
	if aV != 0 {
		goto cV
	}
	K = 273
	L = i
	N = aB
	O = ds
	goto i
cT:
	su = m.Env.PyObject_GetAttr(m, aB, i7)
	a = m.M
	aV = su
	goto cU
cV:
	i9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < i9 {
		goto aW
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ja
	if ja != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aW:
	sv = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[176])))
	sx = m.Env.PyDict_SetItem(m, i, sw, aV)
	a = m.M
	if !(0 <= sx) {
		C = 273
		D = i
		E = aV
		goto g
	}
	jb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jb {
		goto aX
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jc
	if jc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aX:
	sy = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[95])))
	aC = Fn7263(m, sz)
	a = m.M
	if aC == 0 {
		o = b
		p = 273
		q = i
		goto e
	}
	sA = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(sA)+uint32(_consts[177])))
	sB = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	je = *(*int32)(unsafe.Add(a, uint32(sB)+72))
	if je == 0 {
		goto cW
	}
	sC = m.T0[je].(func(*base.Module, int32, int32) int32)(m, aC, jd)
	a = m.M
	aW = sC
cX:
	if aW != 0 {
		goto cY
	}
	C = 273
	D = i
	E = aC
	goto g
cW:
	sD = m.Env.PyObject_GetAttr(m, aC, jd)
	a = m.M
	aW = sD
	goto cX
cY:
	jf = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < jf {
		goto aY
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = jg
	if jg != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aY:
	dt = 0
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[178])))
	sG = m.Env.PyDict_SetItem(m, i, sF, aW)
	a = m.M
	if !(dt <= sG) {
		K = 273
		L = i
		N = aW
		O = dt
		goto i
	}
	jh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jh {
		goto aZ
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ji
	if ji != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aZ:
	sH = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[95])))
	aD = Fn7263(m, sI)
	a = m.M
	if aD == 0 {
		o = b
		p = 274
		q = i
		goto e
	}
	sJ = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[179])))
	sK = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(sK)+72))
	if jk == 0 {
		goto cZ
	}
	sL = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, aD, jj)
	a = m.M
	aX = sL
c0:
	if aX != 0 {
		goto c1
	}
	K = 274
	L = i
	N = aD
	O = dt
	goto i
cZ:
	sM = m.Env.PyObject_GetAttr(m, aD, jj)
	a = m.M
	aX = sM
	goto c0
c1:
	jl = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < jl {
		goto a0
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = jm
	if jm != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a0:
	sN = m.G1
	sO = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[180])))
	sP = m.Env.PyDict_SetItem(m, i, sO, aX)
	a = m.M
	if !(0 <= sP) {
		C = 273
		D = i
		E = aX
		goto g
	}
	jn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jn {
		goto a1
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jo
	if jo != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
a1:
	sQ = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[95])))
	aE = Fn7263(m, sR)
	a = m.M
	if aE == 0 {
		o = b
		p = 274
		q = i
		goto e
	}
	sS = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[181])))
	sT = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(sT)+72))
	if jq == 0 {
		goto c2
	}
	sU = m.T0[jq].(func(*base.Module, int32, int32) int32)(m, aE, jp)
	a = m.M
	aY = sU
c3:
	if aY != 0 {
		goto c4
	}
	C = 274
	D = i
	E = aE
	goto g
c2:
	sV = m.Env.PyObject_GetAttr(m, aE, jp)
	a = m.M
	aY = sV
	goto c3
c4:
	jr = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jr {
		goto a2
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = js
	if js != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a2:
	du = 0
	sW = m.G1
	sX = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[182])))
	sY = m.Env.PyDict_SetItem(m, i, sX, aY)
	a = m.M
	if !(du <= sY) {
		K = 273
		L = i
		N = aY
		O = du
		goto i
	}
	jt = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jt {
		goto a3
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ju
	if ju != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a3:
	sZ = m.G1
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[95])))
	aF = Fn7263(m, s0)
	a = m.M
	if aF == 0 {
		o = b
		p = 274
		q = i
		goto e
	}
	s1 = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[183])))
	s2 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(s2)+72))
	if jw == 0 {
		goto c5
	}
	s3 = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, aF, jv)
	a = m.M
	aZ = s3
c6:
	if aZ != 0 {
		goto c7
	}
	K = 274
	L = i
	N = aF
	O = du
	goto i
c5:
	s4 = m.Env.PyObject_GetAttr(m, aF, jv)
	a = m.M
	aZ = s4
	goto c6
c7:
	jx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jx {
		goto a4
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jy
	if jy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a4:
	s5 = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+uint32(_consts[184])))
	s7 = m.Env.PyDict_SetItem(m, i, s6, aZ)
	a = m.M
	if !(0 <= s7) {
		C = 273
		D = i
		E = aZ
		goto g
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jz {
		goto a5
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jA
	if jA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a5:
	jB = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[59])))
	s9 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[185])))
	ta = m.Env.PyDict_SetItem(m, s8, s9, i)
	a = m.M
	if !(0 <= ta) {
		o = b
		p = 272
		q = i
		goto e
	}
	jC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jC {
		goto a6
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jD
	if jD != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a6:
	jE = 0
	dv = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[62])))
	jF = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[186])))
	tc = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[107])))
	g = Fn7266(m, jE, tb, jF, jF, tc, jE)
	a = m.M
	if g == 0 {
		c = b
		d = W
		e = 278
		goto a
	}
	bS = m.G1
	jG = 0
	td = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[187])))
	te = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[107])))
	tf = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[59])))
	tg = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[188])))
	aG = Fn7265(m, bS+800048, jG, td, jG, te, tf, tg)
	a = m.M
	if aG == 0 {
		o = b
		p = 279
		q = g
		goto e
	}
	th = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	ti = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tj = m.G23
	tk = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[113])))
	if ti != tj {
		goto c8
	}
	tl = m.Env.PyDict_SetItem(m, g, jH, aG)
	a = m.M
	jI = tl
c9:
	if 0 <= jI {
		goto da
	}
	C = 279
	D = g
	E = aG
	goto g
c8:
	tm = m.Env.PyObject_SetItem(m, g, jH, aG)
	a = m.M
	jI = tm
	goto c9
da:
	jJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jJ {
		goto a7
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jK
	if jK != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a7:
	bT = m.G1
	jL = 0
	tn = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[189])))
	to = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[107])))
	tp = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[59])))
	tq = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[190])))
	aH = Fn7265(m, bT+800064, jL, tn, jL, to, tp, tq)
	a = m.M
	if aH == 0 {
		o = b
		p = 284
		q = g
		goto e
	}
	tr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	ts = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tt = m.G23
	tu = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[191])))
	if ts != tt {
		goto db
	}
	tv = m.Env.PyDict_SetItem(m, g, jM, aH)
	a = m.M
	jN = tv
dc:
	if 0 <= jN {
		goto dd
	}
	C = 284
	D = g
	E = aH
	goto g
db:
	tw = m.Env.PyObject_SetItem(m, g, jM, aH)
	a = m.M
	jN = tw
	goto dc
dd:
	jO = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jO {
		goto a8
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jP
	if jP != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a8:
	bU = m.G1
	jQ = 0
	tx = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[192])))
	ty = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[107])))
	tz = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[59])))
	tA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[193])))
	aI = Fn7265(m, bU+800080, jQ, tx, jQ, ty, tz, tA)
	a = m.M
	if aI == 0 {
		o = b
		p = 298
		q = g
		goto e
	}
	tB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tD = m.G23
	tE = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[194])))
	if tC != tD {
		goto de
	}
	tF = m.Env.PyDict_SetItem(m, g, jR, aI)
	a = m.M
	jS = tF
df:
	if 0 <= jS {
		goto dg
	}
	C = 298
	D = g
	E = aI
	goto g
de:
	tG = m.Env.PyObject_SetItem(m, g, jR, aI)
	a = m.M
	jS = tG
	goto df
dg:
	jT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jT {
		goto a9
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jU
	if jU != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a9:
	bV = m.G1
	jV = 0
	tH = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[195])))
	tI = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[107])))
	tJ = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[59])))
	tK = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[196])))
	aJ = Fn7265(m, bV+800096, jV, tH, jV, tI, tJ, tK)
	a = m.M
	if aJ == 0 {
		o = b
		p = 312
		q = g
		goto e
	}
	tL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	tM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tN = m.G23
	tO = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[197])))
	if tM != tN {
		goto dh
	}
	tP = m.Env.PyDict_SetItem(m, g, jW, aJ)
	a = m.M
	jX = tP
di:
	if 0 <= jX {
		goto dj
	}
	C = 312
	D = g
	E = aJ
	goto g
dh:
	tQ = m.Env.PyObject_SetItem(m, g, jW, aJ)
	a = m.M
	jX = tQ
	goto di
dj:
	jY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < jY {
		goto ba
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jZ
	if jZ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ba:
	bW = m.G1
	j0 = 0
	tR = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[198])))
	tS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[107])))
	tT = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[59])))
	tU = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[199])))
	aK = Fn7265(m, bW+800112, j0, tR, j0, tS, tT, tU)
	a = m.M
	if aK == 0 {
		o = b
		p = 344
		q = g
		goto e
	}
	tV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	tW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	tX = m.G23
	tY = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[200])))
	if tW != tX {
		goto dk
	}
	tZ = m.Env.PyDict_SetItem(m, g, j1, aK)
	a = m.M
	j2 = tZ
dl:
	if 0 <= j2 {
		goto dm
	}
	C = 344
	D = g
	E = aK
	goto g
dk:
	t0 = m.Env.PyObject_SetItem(m, g, j1, aK)
	a = m.M
	j2 = t0
	goto dl
dm:
	j3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < j3 {
		goto bb
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = j4
	if j4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bb:
	j5 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[62])))
	t2 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[186])))
	t3 = m.G10
	a0 = Fn7267(m, t3, t2, t1, g)
	a = m.M
	if a0 == 0 {
		o = b
		p = 278
		q = g
		goto e
	}
	t4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a0)
	a = m.M
	j6 = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[59])))
	t6 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[186])))
	t7 = m.Env.PyDict_SetItem(m, t5, t6, a0)
	a = m.M
	if !(0 <= t7) {
		C = 278
		D = g
		E = a0
		goto g
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < j7 {
		goto bc
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = j8
	if j8 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bc:
	j9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j9 {
		goto bd
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ka
	if ka != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bd:
	kb = m.G1
	t8 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[59])))
	t9 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[201])))
	ua = m.G5
	ub = m.Env.PyDict_SetItem(m, t8, t9, ua)
	a = m.M
	if !(0 <= ub) {
		c = b
		d = W
		e = 367
		goto a
	}
	bX = m.G1
	kc = 0
	uc = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[200])))
	ud = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[107])))
	ue = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[59])))
	uf = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[202])))
	a1 = Fn7265(m, bX+800128, kc, uc, kc, ud, ue, uf)
	a = m.M
	if a1 == 0 {
		c = b
		d = W
		e = 370
		goto a
	}
	ug = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a1)
	a = m.M
	kd = m.G1
	uh = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[59])))
	ui = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[200])))
	uj = m.Env.PyDict_SetItem(m, uh, ui, a1)
	a = m.M
	if !(0 <= uj) {
		o = b
		p = 370
		q = a1
		goto e
	}
	ke = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < ke {
		goto be
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kf
	if kf != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
be:
	bY = m.G1
	kg = 0
	uk = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[203])))
	ul = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[107])))
	um = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[59])))
	un = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[204])))
	a2 = Fn7265(m, bY+800144, kg, uk, kg, ul, um, un)
	a = m.M
	if a2 == 0 {
		c = b
		d = W
		e = 381
		goto a
	}
	uo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	kh = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[59])))
	uq = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[203])))
	ur = m.Env.PyDict_SetItem(m, up, uq, a2)
	a = m.M
	if !(0 <= ur) {
		o = b
		p = 381
		q = a2
		goto e
	}
	ki = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ki {
		goto bf
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kj
	if kj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bf:
	kk = 394
	us = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[134])))
	bZ = Fn7263(m, ut)
	a = m.M
	if bZ == 0 {
		c = b
		d = W
		e = kk
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ct = Fn7264(m, bZ, b+52, -2147483648, 0)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < kl {
		goto bg
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = km
	if km != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bg:
	if ct == 0 {
		c = b
		d = W
		e = kk
		goto a
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kn {
		goto bh
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ko
	if ko != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bh:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		goto c
	}
	kp = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[59])))
	uv = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[205])))
	uw = m.Env.PyDict_SetItem(m, uu, uv, bw)
	a = m.M
	if !(0 <= uw) {
		o = b
		p = 1
		q = bw
		goto e
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < kq {
		ag = b
		goto k
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = kr
	if kr != 0 {
		ag = b
		goto k
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ag = b
	goto k
bm:
	uE = m.Env.PyErr_Occurred(m)
	a = m.M
	if uE != 0 {
		ag = c
		goto k
	}
	uF = m.G1
	uG = m.G3
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	m.Env.PyErr_SetString(m, uH, uF+7545)
	a = m.M
	ag = c
	goto k
bo:
	kW = 0
	goto bp
}
func Fn9329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, lI, b, df, dg, dh, e9, di, fa, dj, fb, dk, fc, dl, fd, dm int32
	var lJ, lK, fe, lL, ff, lM, fg, bk, fh, lN, fi, lO, fj, bl, lP, dn int32
	var lQ, do, lR, b7, fk, fl, b8, fm, dp, dq, dr, fn, ds, fo, dt, fp int32
	var lS, fq, lT, fr, du, lU, fs, lV, ft, bm, lW, fu, fv, lX, lY, lZ int32
	var P, Q, b9, c, g, aQ, fw, l4, fx, l5, fy, l6, l7, D, dv, fz int32
	var l8, l9, ma, mb, fA, fB, fC, fD, fE, mc, fF, md, fG, me, mf, E int32
	var fH, dw, mg, mh, R, fI, dx, fJ, fK, fL, mi, mj, mk, ml, fM, fN int32
	var fO, fP, fQ, mm, fR, mn, fS, mo, mp, mq, mr, fT, fU, ms, fV, mt int32
	var fW, mu, mv, Y, fX, mw, dy, mx, bn, fY, fZ, my, mz, mA, f0, ay int32
	var f1, f2, dz, f3, f4, f5, f6, f7, mB, dA, mC, bo, f8, f9, mD, mE int32
	var mF, ga, Z, mG, gb, mH, gc, mI, mJ, gd, ge, gf, gg, gh, mK, mL int32
	var gi, ca, gj, gk, mM, mN, T, mO, gl, mP, gm, mQ, mR, az, gn, mS int32
	var mT, dB, dC, gp, gq, gr, gs, gt, dD, gu, bp, bq, gv, gw, gx, gy int32
	var gz, cb, aR, gA, gB, gC, gD, mU, gE, mV, gF, mW, mX, gG, gH, mY int32
	var mZ, m0, m1, gI, gJ, gK, gL, gM, m2, dE, gN, m3, m4, gO, m5, gP int32
	var dF, gQ, d, gR, m6, m7, cc, cd, gS, gT, gU, gV, m8, gW, ce, m9 int32
	var na, nb, gX, o, nc, gY, dG, cf, nd, ne, nf, gZ, F, ng, g0, nh int32
	var g1, ni, nj, aA, cg, dH, nk, ch, nl, nm, nn, g2, aa, g3, g4, no int32
	var g5, g6, g7, np, nq, nr, ci, dI, dJ, dK, g8, f, dL, g9, ha, hb int32
	var hc, hd, he, cj, ns, nt, br, hf, hg, ck, nu, nv, bs, hh, hi, hj int32
	var hk, hl, hm, hn, nw, ho, nx, hp, ny, nz, p, hq, nA, hr, hs, nB int32
	var nC, nD, ht, nE, hu, nF, bt, hv, hw, ab, nG, nH, nI, nJ, hx, hy int32
	var hz, aS, nK, dM, hA, nL, nM, ac, hB, hC, nN, nO, hD, S, hE, hF int32
	var hG, nP, nQ, nR, nS, hH, hI, hJ, hK, hL, hM, aT, nT, nU, ad, nV int32
	var nW, dN, dO, hN, hO, hP, hQ, bu, dP, hR, hS, i, hT, hU, cl, hV int32
	var nX, nY, hW, hX, dQ, hY, nZ, dR, dS, hZ, n0, dT, dU, h0, n1, dV int32
	var dW, h1, n2, h2, dX, h3, h4, bv, n3, n4, n5, n6, dY, h5, h6, n7 int32
	var n8, n9, cm, h7, cn, h8, co, h9, dZ, ia, d0, ib, d1, d2, d3, ic int32
	var id, n, ie, ig, ih, oa, ob, aU, cp, ii, oc, ij, aV, od, bw, oe int32
	var ik, of, il, og, oh, im, in, cq, cr, io, ip, iq, ir, is, d4, it int32
	var iu, oi, iv, iw, j, e, oj, ok, ol, om, ix, iy, iz, bx, iA, on int32
	var d5, iB, oo, op, iC, d6, cs, oq, or, os, ot, d7, ou, ov, ow, ox int32
	var iD, iE, iF, oy, oz, iG, iH, iI, iJ, oA, oB, oC, iK, oD, iL, oE int32
	var oF, oG, oH, oI, ae, iM, d8, oJ, oK, af, oL, oM, d9, ea, iN, iO int32
	var iP, iQ, by, iR, eb, iS, aW, iT, iU, iV, oN, oO, bz, iW, iX, iY int32
	var iZ, ec, i0, ed, i1, i2, aB, oP, i3, oQ, i4, oR, oS, G, i5, aX int32
	var oT, oU, oV, oW, i6, i7, i8, i9, ja, oX, ct, oY, jb, oZ, o0, bA int32
	var o1, jc, o2, jd, o3, o4, cu, o5, je, o6, o7, bB, o8, jf, o9, jg int32
	var pa, pb, cv, h, k, bC, jh, pc, ee, ji, pd, pe, jj, pf, jk, cw int32
	var pg, ph, pi, pj, ef, pk, pl, pm, jl, jm, jn, pn, po, jo, jp, jq int32
	var jr, pp, pq, pr, ps, pt, pu, pv, pw, px, aY, js, py, pz, jt, U int32
	var ju, jv, jw, jx, cx, pA, pB, jy, eg, pC, pD, V, pE, pF, cy, eh int32
	var jz, jA, jB, jC, jD, bD, ei, jE, jF, bE, jG, jH, ej, jI, jJ, l int32
	var pG, jK, pH, jL, pI, pJ, cz, jM, jN, jO, ek, jP, jQ, jR, jS, pK int32
	var pL, jT, bF, jU, jV, jW, jX, jY, el, jZ, j0, pM, pN, j1, W, j2 int32
	var j3, j4, j5, j6, pO, cA, j7, pP, pQ, pR, j8, pS, j9, em, cB, pT int32
	var pU, pV, ka, ag, aZ, pW, pX, kb, pY, pZ, kc, kd, ke, kf, kg, bG int32
	var kh, ki, kj, kk, kl, km, kn, p0, p1, ko, bH, kp, kq, kr, ks, kt int32
	var ku, en, eo, ep, eq, er, es, aC, aD, aE, aF, aG, ah, ai, aj, ak int32
	var al, am, p2, p3, p4, p5, kv, kw, kx, p6, ky, p7, kz, p8, p9, aH int32
	var kA, et, qa, qb, cC, kB, kC, kD, kE, a0, a1, a2, a3, a4, a5, kF int32
	var kG, kH, eu, ev, kI, ew, ex, bI, bJ, bK, bL, kJ, kK, qc, qd, qe int32
	var qf, qg, an, ao, kL, cD, cE, cF, cG, cH, a6, ey, ez, eA, eB, a7 int32
	var kM, kN, bM, a8, a9, ba, q, r, s, t, eC, H, I, J, K, L int32
	var N, O, kO, kP, kQ, eD, eE, eF, eG, eH, eI, eJ, eK, eL, ap, aq int32
	var ar, as, at, au, av, aw, kR, kS, bN, bO, bP, bQ, bR, bS, bT, X int32
	var eM, eN, eO, eP, eQ, eR, bU, eS, eT, eU, eV, kT, kU, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, kV, kW, cS, cT, cU, cV, cW, cX, cY, cZ, c0, e6, bb, u, v int32
	var w, x, y, z, A, B, C, bc, bd, be, bf, bg, bh, bV, bi, ax int32
	var bj, c1, kX, kY, c2, kZ, k0, c3, k1, k2, k3, k4, k5, e7, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, k6, k7, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll, c4 int32
	var lm, ln, c5, lo, lp, c6, lq, lr, c7, ls, lt, c8, lu, lv, e8, c9 int32
	var qh, qi, qj, da, lw, lx, db, ly, lz, dc, lA, lB, dd, lC, lD, de int32
	var lE, lF, lG, b5 int32
	var lH, qk, ql, qm int64
	var qn float64
	_, _, _, _, _, _ = lW, lZ, n6, n9, qg, qj
	b6 = 0
	lI = m.G0
	b = lI - 224
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b6
	lH = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = lH
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = lH
	df = m.G1
	qk = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[207])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qm
	if l3 == b6 {
		goto V
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if dg < 0 {
		goto r
	}
	if dg == 0 {
		goto V
	}
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	case 2:
		goto Y
	case 3:
		goto Z
	case 4:
		goto aa
	case 5:
		goto bu
	default:
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	bm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 7415
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm + 26280
	lW = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bw
	}
	fu = bm + 7019
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	if l2 < 3 {
		goto by
	}
	fv = 5
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fv
	lX = m.G26
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_Format(m, lY, bm+98397, b)
	a = m.M
j:
	db = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if db == 0 {
		goto s
	}
	ly = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ly {
		goto s
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lz
	if lz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
s:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if dc == 0 {
		goto t
	}
	lA = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lA {
		goto t
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lB
	if lB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
t:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if dd == 0 {
		goto u
	}
	lC = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lC {
		goto u
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = lD
	if lD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
u:
	de = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if de == 0 {
		goto v
	}
	lE = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lE {
		goto v
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = lF
	if lF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
v:
	lG = m.G1
	Fn9099(m, lG+7388, 1198, lG+1117)
	a = m.M
	b5 = 0
k:
	m.G0 = b + 224
	return b5
r:
	da = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if da == 0 {
		goto j
	}
	lw = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lw {
		goto j
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lx
	if lx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
	goto j
w:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	c9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9 + 7415
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9 + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9 + 26280
	qh = m.G26
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_Format(m, qi, c9+98397, b+80)
	a = m.M
	goto r
e:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	g = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aQ
	fw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fw {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = fw + 1
bA:
	l4 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[209])))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fy == 0 {
		goto bB
	}
	l6 = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	D = l6
bC:
	dv = 1210
	fz = 0
	if D == fz {
		e6 = dv
		goto x
	}
	l8 = m.G33
	if D == l8 {
		goto ab
	}
	l9 = m.G34
	if D == l9 {
		goto ab
	}
	ma = m.G5
	if D != ma {
		goto bD
	}
ab:
	mb = m.G33
	fC = base.B2i32(D == mb)
bE:
	fD = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fD {
		goto ac
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fE
	if fE != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ac:
	if fC == 0 {
		goto y
	}
	mc = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[209])))
	md = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(md)+72))
	if fG == 0 {
		goto bF
	}
	me = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, c, fF)
	a = m.M
	E = me
bG:
	if E == 0 {
		e6 = dv
		goto x
	}
	fH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fH {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = fH + 1
bH:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dw
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	R = m.Env.PyObject_VectorcallMethod(m, mh, b+112, int32(-2147483647), dw)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fI {
		goto z
	}
	dx = fI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dx
	if dx != 0 {
		fK = dx
		goto bI
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fJ {
		goto z
	}
	fK = fJ
bI:
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fL
	if fL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
z:
	if R == 0 {
		a8 = g
		a9 = dw
		ba = dv
		goto f
	}
	mi = m.G33
	if R == mi {
		goto ad
	}
	mj = m.G34
	if R == mj {
		goto ad
	}
	mk = m.G5
	if R != mk {
		goto bJ
	}
ad:
	ml = m.G33
	fO = base.B2i32(R == ml)
bK:
	fP = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fP {
		goto ae
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fQ
	if fQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	if fO == 0 {
		goto y
	}
	mm = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[209])))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(mn)+76))
	if fS == 0 {
		goto bL
	}
	mo = m.G5
	mp = m.T0[fS].(func(*base.Module, int32, int32, int32) int32)(m, c, fR, mo)
	a = m.M
	fT = mp
bM:
	fU = 0
	if fU <= fT {
		goto y
	}
	q = g
	r = fU
	s = 0
	t = 1211
a:
	eC = 0
	H = eC
	I = q
	J = eC
	K = r
	L = s
	N = t
	O = eC
c:
	kO = 0
	u = H
	v = I
	w = J
	x = K
	y = kO
	z = L
	A = N
	B = O
	C = kO
b:
	bc = u
	bd = v
	be = w
	bf = x
	bg = y
	bh = z
	bV = A
	bi = B
	ax = 0
	bj = C
l:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c1 == 0 {
		goto A
	}
	kX = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kX {
		goto A
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = kY
	if kY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if c2 == 0 {
		goto B
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < kZ {
		goto B
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = k0
	if k0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
B:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+212))
	if c3 == 0 {
		goto C
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < k1 {
		goto C
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = k2
	if k2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
C:
	if ax == 0 {
		goto D
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < k3 {
		goto D
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = k4
	if k4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
D:
	k5 = m.G1
	Fn9099(m, k5+7388, bV, k5+1117)
	a = m.M
	e7 = 0
	if bf == e7 {
		aI = bc
		aJ = e7
		aK = bd
		aL = be
		aM = bg
		aN = bh
		aO = bi
		aP = bj
		goto E
	}
	bW = bc
	bX = e7
	bY = bd
	bZ = be
	b0 = bf
	b1 = bg
	b2 = bh
	b3 = bi
	b4 = bj
af:
	k6 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < k6 {
		aI = bW
		aJ = bX
		aK = bY
		aL = bZ
		aM = b1
		aN = b2
		aO = b3
		aP = b4
		goto E
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = k7
	if k7 != 0 {
		aI = bW
		aJ = bX
		aK = bY
		aL = bZ
		aM = b1
		aN = b2
		aO = b3
		aP = b4
		goto E
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	aI = bW
	aJ = bX
	aK = bY
	aL = bZ
	aM = b1
	aN = b2
	aO = b3
	aP = b4
E:
	if aN == 0 {
		goto F
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < k8 {
		goto F
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = k9
	if k9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
F:
	if aI == 0 {
		goto G
	}
	la = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < la {
		goto G
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lb
	if lb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
G:
	if aL == 0 {
		goto H
	}
	lc = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < lc {
		goto H
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ld
	if ld != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
H:
	if aO == 0 {
		goto I
	}
	le = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < le {
		goto I
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = lf
	if lf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
I:
	if aP == 0 {
		goto J
	}
	lg = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < lg {
		goto J
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = lh
	if lh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
J:
	if aM == 0 {
		goto K
	}
	li = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < li {
		goto K
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = lj
	if lj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
K:
	if aK == 0 {
		goto L
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < lk {
		goto L
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ll
	if ll != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
L:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if c4 == 0 {
		goto M
	}
	lm = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lm {
		goto M
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = ln
	if ln != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if c5 == 0 {
		goto N
	}
	lo = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lo {
		goto N
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = lp
	if lp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
N:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if c6 == 0 {
		goto O
	}
	lq = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lq {
		goto O
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = lr
	if lr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
O:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if c7 == 0 {
		goto P
	}
	ls = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ls {
		goto P
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lt
	if lt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if c8 == 0 {
		b5 = aJ
		goto k
	}
	lu = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < lu {
		b5 = aJ
		goto k
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = lv
	if lv != 0 {
		b5 = aJ
		goto k
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
	b5 = aJ
	goto k
V:
	switch l2 + -3 {
	case 0:
		dp = b6
		dq = 0
		goto ag
	case 1:
		fl = b6
		goto ah
	case 2:
		goto bN
	default:
		goto bv
	}
W:
	dm = 0
	lJ = m.G1
	lK = Fn9199(m, l3, l1+l2<<2, b+112, dm, b+144, l2, dg, lJ+7415, dm)
	a = m.M
	if lK < dm {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fe != 0 {
		bk = fe
		goto bO
	}
	lL = m.G34
	ff = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < ff {
		goto bP
	}
	lM = m.G34
	*(*int32)(unsafe.Add(a, uint32(lM))) = ff + 1
bP:
	fg = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	bk = fg
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fh != 0 {
		bl = fh
		goto bQ
	}
	lN = m.G34
	fi = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < fi {
		goto bR
	}
	lO = m.G34
	*(*int32)(unsafe.Add(a, uint32(lO))) = fi + 1
bR:
	fj = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fj
	bl = fj
bQ:
	if 2 < uint32(l2) {
		P = bl
		Q = bk
		goto e
	}
	lP = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if lP != 0 {
		goto bS
	}
	e8 = l2
	goto w
X:
	dl = *(*int32)(unsafe.Add(a, uint32(l1)))
	fd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < fd {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = fd + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dl
	goto W
Y:
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < fc {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = fc + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dk
	goto X
Z:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fb {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fb + 1
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dj
	goto Y
aa:
	di = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < fa {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = fa + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = di
	goto Z
bu:
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < e9 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = e9 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dh
	goto aa
bS:
	dn = l2 + 1
	if dn == 3 {
		P = bl
		Q = bk
		goto e
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b+144+dn<<2)))
	if lQ == 0 {
		e8 = dn
		goto w
	}
	do = l2 + 2
	if do == 3 {
		P = bl
		Q = bk
		goto e
	}
	lR = *(*int32)(unsafe.Add(a, uint32(b+144+do<<2)))
	if lR == 0 {
		e8 = do
		goto w
	}
	P = bl
	Q = bk
	goto e
ag:
	dr = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < fn {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = fn + 1
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < fo {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = fo + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(l1)))
	fp = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < fp {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = fp + 1
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dt
	if dq != 0 {
		du = dq
		goto b1
	}
	lS = m.G34
	fq = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < fq {
		goto b2
	}
	lT = m.G34
	*(*int32)(unsafe.Add(a, uint32(lT))) = fq + 1
b2:
	fr = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fr
	du = fr
b1:
	if dp != 0 {
		P = dp
		Q = du
		goto e
	}
	lU = m.G34
	fs = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < fs {
		goto b3
	}
	lV = m.G34
	*(*int32)(unsafe.Add(a, uint32(lV))) = fs + 1
b3:
	ft = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ft
	P = ft
	Q = du
	goto e
ah:
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fm {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fm + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b8
	dp = fl
	dq = b8
	goto ag
bN:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fk {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = fk + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	fl = b7
	goto ah
bw:
	fu = bm + 7679
	goto bx
by:
	fv = 3
	goto bz
bB:
	l7 = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	D = l7
	goto bC
x:
	bb = 0
	u = bb
	v = g
	w = bb
	x = bb
	y = fz
	z = bb
	A = e6
	B = bb
	C = bb
	goto b
m:
	bc = cU
	bd = cT
	be = 0
	bf = cV
	bg = c0
	bh = cW
	bV = cY
	bi = cX
	ax = cZ
	bj = cS
	goto l
ai:
	kV = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kV {
		cS = cI
		cT = cJ
		cU = cK
		cV = cM
		cW = cN
		cX = cO
		cY = cP
		cZ = cQ
		c0 = cR
		goto m
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kW
	if kW != 0 {
		cS = cI
		cT = cJ
		cU = cK
		cV = cM
		cW = cN
		cX = cO
		cY = cP
		cZ = cQ
		c0 = cR
		goto m
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	cS = cI
	cT = cJ
	cU = cK
	cV = cM
	cW = cN
	cX = cO
	cY = cP
	cZ = cQ
	c0 = cR
	goto m
aj:
	if eZ == 0 {
		cS = eW
		cT = eX
		cU = eY
		cV = e0
		cW = e1
		cX = e2
		cY = e3
		cZ = e4
		c0 = e5
		goto m
	}
	cI = eW
	cJ = eX
	cK = eY
	cL = eZ
	cM = e0
	cN = e1
	cO = e2
	cP = e3
	cQ = e4
	cR = e5
	goto ai
Q:
	kT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kT {
		goto ak
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kU
	if kU != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ak:
	eW = eU
	eX = eN
	eY = eM
	eZ = eO
	e0 = eP
	e1 = eQ
	e2 = eS
	e3 = eR
	e4 = eT
	e5 = eV
	goto aj
n:
	X = 0
	if bS == X {
		eW = X
		eX = bN
		eY = X
		eZ = bO
		e0 = bP
		e1 = bQ
		e2 = X
		e3 = bR
		e4 = bT
		e5 = X
		goto aj
	}
	eM = X
	eN = bN
	eO = bO
	eP = bP
	eQ = bQ
	eR = bR
	bU = bS
	eS = X
	eT = bT
	eU = X
	eV = X
	goto Q
g:
	kR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < kR {
		bN = aq
		bO = ar
		bP = as
		bQ = at
		bR = au
		bS = av
		bT = aw
		goto n
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = kS
	if kS != 0 {
		bN = aq
		bO = ar
		bP = as
		bQ = at
		bR = au
		bS = av
		bT = aw
		goto n
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	bN = aq
	bO = ar
	bP = as
	bQ = at
	bR = au
	bS = av
	bT = aw
	goto n
al:
	eL = 0
	if eE == eL {
		bN = eF
		bO = eG
		bP = eH
		bQ = eI
		bR = eJ
		bS = eK
		bT = eL
		goto n
	}
	ap = eE
	aq = eF
	ar = eG
	as = eH
	at = eI
	au = eJ
	av = eK
	aw = eL
	goto g
am:
	eD = 0
	eE = kP
	eF = g
	eG = eD
	eH = eD
	eI = eD
	eJ = 1210
	eK = kQ
	goto al
bD:
	fA = 0
	fB = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if fB < fA {
		kP = D
		kQ = fA
		goto am
	}
	fC = fB
	goto bE
f:
	q = a8
	r = a9
	s = 0
	t = ba
	goto a
y:
	ms = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[210])))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(mt)+72))
	if fW == 0 {
		goto b6
	}
	mu = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, c, fV)
	a = m.M
	Y = mu
b7:
	if Y != 0 {
		goto b8
	}
	e6 = 1232
	goto x
bF:
	mf = m.Env.PyObject_GetAttr(m, c, fF)
	a = m.M
	E = mf
	goto bG
bJ:
	fM = 0
	fN = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if fN < fM {
		kP = R
		kQ = fM
		goto am
	}
	fO = fN
	goto bK
bL:
	mq = m.G5
	mr = m.Env.PyObject_SetAttr(m, c, fR, mq)
	a = m.M
	fT = mr
	goto bM
b6:
	mv = m.Env.PyObject_GetAttr(m, c, fV)
	a = m.M
	Y = mv
	goto b7
b8:
	fX = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[211])))
	dy = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[212])))
	mx = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, mw, dy, mx)
	a = m.M
	if bn == 0 {
		goto b9
	}
	fY = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fY {
		ay = bn
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fY + 1
	ay = bn
an:
	f1 = 0
	f2 = Fn9212(m, Y, ay)
	a = m.M
	if f1 <= f2 {
		goto ca
	}
	dz = 0
	ap = Y
	aq = g
	ar = ay
	as = f1
	at = dz
	au = 1232
	av = dz
	aw = dz
	goto g
ao:
	bM = 0
	ap = Y
	aq = g
	ar = bM
	as = bM
	at = bM
	au = 1232
	av = bM
	aw = bM
	goto g
b9:
	fZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fZ == 0 {
		goto cb
	}
	my = m.G8
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_GivenExceptionMatches(m, fZ, mz)
	a = m.M
	if mA == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	f0 = Fn9102(m, dy)
	a = m.M
	if f0 == 0 {
		goto ao
	}
	ay = f0
	goto an
ca:
	f3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < f3 {
		goto ap
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = f4
	if f4 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ap:
	f5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < f5 {
		goto aq
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = f6
	if f6 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	if f2 == 0 {
		goto cc
	}
	f7 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[211])))
	dA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[214])))
	mC = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mB, dA, mC)
	a = m.M
	if bo == 0 {
		goto cd
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < f8 {
		Z = bo
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = f8 + 1
	Z = bo
ar:
	mG = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[210])))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(mH)+76))
	if gc == 0 {
		goto ce
	}
	mI = m.T0[gc].(func(*base.Module, int32, int32, int32) int32)(m, c, gb, Z)
	a = m.M
	gd = mI
cf:
	ge = 0
	if ge <= gd {
		goto cg
	}
	ey = g
	ez = Z
	eA = ge
	eB = 1233
as:
	a7 = 0
	cI = a7
	cJ = ey
	cK = a7
	cL = ez
	cM = eA
	cN = a7
	cO = a7
	cP = eB
	cQ = a7
	cR = a7
	goto ai
at:
	kN = 0
	q = g
	r = kN
	s = kN
	t = kM
	goto a
au:
	kM = 1233
	goto at
o:
	a6 = 0
	eM = a6
	eN = cD
	eO = cE
	eP = a6
	eQ = a6
	eR = cF
	bU = cG
	eS = a6
	eT = cH
	eU = a6
	eV = a6
	goto Q
ch:
	gC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gC {
		goto av
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = gD
	if gD != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
av:
	mU = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[215])))
	mV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mV)+76))
	if gF == 0 {
		goto ci
	}
	mW = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, c, gE, b9)
	a = m.M
	gG = mW
cj:
	gH = 0
	if gH <= gG {
		goto ck
	}
	q = g
	r = gH
	s = 0
	t = 1240
	goto a
cc:
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[216])))
	T = Fn9080(m, mN)
	a = m.M
	if T != 0 {
		goto cl
	}
	kM = 1235
	goto at
cd:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto cm
	}
	mD = m.G8
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, f9, mE)
	a = m.M
	if mF == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	ga = Fn9102(m, dA)
	a = m.M
	if ga == 0 {
		goto au
	}
	Z = ga
	goto ar
ce:
	mJ = m.Env.PyObject_SetAttr(m, c, gb, Z)
	a = m.M
	gd = mJ
	goto cf
cg:
	gf = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gf {
		goto aw
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gg
	if gg != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	gh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gh {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gh + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b9
	mK = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	gi = 0
	ca = m.Env.PyObject_VectorcallMethod(m, mL, b+112, int32(-2147483646), gi)
	a = m.M
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto ax
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gk
	if gk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ax:
	if ca != 0 {
		goto ch
	}
	q = g
	r = gi
	s = 0
	t = 1237
	goto a
cl:
	mO = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[210])))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if gm == 0 {
		goto co
	}
	mQ = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, c, gl)
	a = m.M
	az = mQ
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = az
	if az != 0 {
		goto cq
	}
	gn = 0
	cD = g
	cE = gn
	cF = 1235
	cG = T
	cH = gn
	goto o
co:
	mR = m.Env.PyObject_GetAttr(m, c, gl)
	a = m.M
	az = mR
	goto cp
cq:
	mS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mT = m.G32
	if mS == mT {
		goto cr
	}
	gt = b + 116
	dD = 0
	gu = -2147483647
	bp = T
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = az
	bq = Fn9083(m, bp, gt, gu, 0)
	a = m.M
	Fn9066(m, dD)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < gv {
		goto ay
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = gw
	if gw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ay:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gy {
		goto az
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gz
	if gz != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
az:
	cb = 1235
	if bq == 0 {
		a8 = g
		a9 = gx
		ba = cb
		goto f
	}
	aR = 0
	Fn9136(m, bq, aR, aR, aR)
	a = m.M
	gA = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gA {
		a8 = g
		a9 = aR
		ba = cb
		goto f
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = gB
	if gB != 0 {
		a8 = g
		a9 = aR
		ba = cb
		goto f
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	q = g
	r = aR
	s = 0
	t = cb
	goto a
cr:
	dB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gp = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < gp {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = gp + 1
ct:
	gq = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < gq {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = gq + 1
cu:
	gr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gr {
		goto aA
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gs
	if gs != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aA:
	gt = b + 112
	dD = dC
	gu = 2
	bp = dB
	goto cs
ci:
	mX = m.Env.PyObject_SetAttr(m, c, gE, b9)
	a = m.M
	gG = mX
	goto cj
ck:
	mY = m.G33
	if g == mY {
		goto aB
	}
	mZ = m.G34
	if g == mZ {
		goto aB
	}
	m0 = m.G5
	if g != m0 {
		goto cv
	}
aB:
	m1 = m.G33
	gK = base.B2i32(g == m1)
cw:
	if gK == 0 {
		goto cx
	}
	gL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gL {
		d = g
		goto cy
	}
	gM = gL + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = gM
	gP = g
	dF = gM
cz:
	if 1073741823 < dF {
		goto aC
	}
	gQ = dF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gQ
	if gQ != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aC:
	d = gP
cy:
	gR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gR {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gR + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	cc = 0
	cd = m.Env.PyObject_VectorcallMethod(m, m7, b+112, int32(-2147483646), cc)
	a = m.M
	gS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gS {
		goto aD
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gT
	if gT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aD:
	if cd != 0 {
		goto cB
	}
	q = d
	r = cc
	s = 0
	t = 1243
	goto a
cv:
	gI = 0
	gJ = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if gI <= gJ {
		gK = gJ
		goto cw
	}
	q = g
	r = gI
	s = 0
	t = 1242
	goto a
cx:
	m2 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[219])))
	gN = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < gN {
		gO = dE
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = gN + 1
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[219])))
	gO = m4
cC:
	m5 = *(*int32)(unsafe.Add(a, uint32(g)))
	gP = gO
	dF = m5
	goto cz
cB:
	gU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < gU {
		goto aE
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = gV
	if gV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aE:
	m8 = m.G1
	gW = 1245
	ce = m.Env.PyObject_Str(m, b9)
	a = m.M
	if ce == 0 {
		a8 = d
		a9 = cc
		ba = gW
		goto f
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[220])))
	na = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	nb = m.G15
	if na == nb {
		o = ce
		goto cD
	}
	gX = Fn9201(m, ce, m9)
	a = m.M
	if gX == 0 {
		a8 = d
		a9 = cc
		ba = gW
		goto f
	}
	o = gX
cD:
	nc = m.G1
	gY = 1245
	dG = 0
	cf = m.Env.PyObject_Str(m, d)
	a = m.M
	if cf == dG {
		ey = d
		ez = o
		eA = dG
		eB = gY
		goto as
	}
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[220])))
	ne = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	nf = m.G15
	if ne == nf {
		F = cf
		goto cE
	}
	gZ = Fn9201(m, cf, nd)
	a = m.M
	if gZ == 0 {
		ey = d
		ez = o
		eA = dG
		eB = gY
		goto as
	}
	F = gZ
cE:
	ng = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[221])))
	nh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(nh)+72))
	if g1 == 0 {
		goto cF
	}
	ni = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, c, g0)
	a = m.M
	aA = ni
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aA
	cg = 0
	dH = 1245
	if aA == cg {
		cD = d
		cE = o
		cF = dH
		cG = F
		cH = cg
		goto o
	}
	nk = m.G1
	ch = m.Env.PyObject_Str(m, aA)
	a = m.M
	if ch == 0 {
		cD = d
		cE = o
		cF = dH
		cG = F
		cH = cg
		goto o
	}
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[220])))
	nm = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	nn = m.G15
	if nm == nn {
		aa = ch
		goto cH
	}
	g2 = Fn9201(m, ch, nl)
	a = m.M
	if g2 == 0 {
		cD = d
		cE = o
		cF = dH
		cG = F
		cH = cg
		goto o
	}
	aa = g2
cH:
	g3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < g3 {
		goto aF
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = g4
	if g4 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	no = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	g6 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	g7 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aa
	np = *(*int32)(unsafe.Add(a, uint32(o)+8))
	nq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ci = 2
	dI = 25
	dJ = 31
	dK = 7
	g8 = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	f = Fn9202(m, b+112, 5, np+nq+nr+ci, g7<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g7)>>(uint(ci)%32))&dK|(g6<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g6)>>(uint(ci)%32))&dK)|(g8<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g8)>>(uint(ci)%32))&dK))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = f
	if f != 0 {
		goto cI
	}
	dL = 0
	ap = aa
	aq = d
	ar = o
	as = dL
	at = dL
	au = 1245
	av = F
	aw = dL
	goto g
cF:
	nj = m.Env.PyObject_GetAttr(m, c, g0)
	a = m.M
	aA = nj
	goto cG
cI:
	g9 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g9 {
		goto aG
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ha
	if ha != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aG:
	hb = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hb {
		goto aH
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hc
	if hc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aH:
	hd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hd {
		goto aI
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = he
	if he != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cj {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 1
	if cj == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cj + 2
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f
	ns = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	br = m.Env.PyObject_VectorcallMethod(m, nt, b+188, int32(-2147483646), int32(0))
	a = m.M
	hf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hf {
		goto aK
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hg
	if hg != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	if br == 0 {
		ck = 0
		ap = c
		aq = d
		ar = ck
		as = f
		at = ck
		au = 1247
		av = ck
		aw = ck
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = br
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	bs = m.Env.PyObject_VectorcallMethod(m, nv, b+188, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = bs
	hh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hh {
		goto aL
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hi
	if hi != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aL:
	hj = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hj {
		goto aM
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hk
	if hk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aM:
	hl = 0
	if bs == 0 {
		q = d
		r = f
		s = hl
		t = 1247
		goto a
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hm {
		goto aN
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hn
	if hn != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aN:
	nw = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[225])))
	nx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if hp == 0 {
		goto cJ
	}
	ny = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, c, ho)
	a = m.M
	p = ny
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = p
	hq = 1249
	if p == 0 {
		q = d
		r = f
		s = hl
		t = hq
		goto a
	}
	nA = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[226])))
	if p != hr {
		goto cL
	}
	bt = 1
p:
	hv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hv {
		goto aO
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hw
	if hw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aO:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ab
	if bt == ab {
		a0 = ab
		a1 = ab
		a2 = ab
		a3 = ab
		a4 = ab
		a5 = ab
		goto q
	}
	nG = m.G33
	if Q == nG {
		goto aP
	}
	nH = m.G34
	if Q == nH {
		goto aP
	}
	nI = m.G5
	if Q != nI {
		goto cM
	}
aP:
	nJ = m.G33
	hz = base.B2i32(Q == nJ)
cN:
	aS = 0
	if hz != 0 {
		ah = aS
		ai = aS
		aj = aS
		ak = aS
		al = aS
		am = aS
		goto cO
	}
	nK = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[227])))
	hA = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hA {
		ac = dM
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hA + 1
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[227])))
	ac = nM
cP:
	hB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hB {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hB + 1
cQ:
	hC = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	hD = 0
	S = m.Env.PyObject_VectorcallMethod(m, nO, b+188, int32(-2147483646), hD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = S
	hE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hE {
		goto aQ
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hF
	if hF != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aQ:
	hG = 1268
	if S == 0 {
		an = hD
		ao = hG
		goto d
	}
	nP = m.G33
	if S == nP {
		goto aR
	}
	nQ = m.G34
	if S == nQ {
		goto aR
	}
	nR = m.G5
	if S != nR {
		goto cR
	}
aR:
	nS = m.G33
	hJ = base.B2i32(S == nS)
cS:
	hK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hK {
		goto aS
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hL
	if hL != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aS:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = hM
	if hJ != 0 {
		goto cT
	}
	j = hM
	e = ac
cU:
	oj = m.G33
	if e == oj {
		goto aT
	}
	ok = m.G34
	if e == ok {
		goto aT
	}
	ol = m.G5
	if e != ol {
		goto cV
	}
aT:
	om = m.G33
	iz = base.B2i32(e == om)
cW:
	if iz == 0 {
		goto cX
	}
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9094(m, bx, b+208, b+204, b+200)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = e
	iA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iA {
		d5 = e
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iA + 1
	on = *(*int32)(unsafe.Add(a, uint32(b)+212))
	d5 = on
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d5
	iB = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[231])))
	iC = 0
	d6 = m.Env.PyObject_VectorcallMethod(m, op, b+188, int32(-2147483646), iC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d6
	Fn9066(m, d5)
	a = m.M
	if d6 == iC {
		goto cZ
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cs
	oq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn9066(m, oq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cs
	or = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9066(m, or)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cs
	os = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9066(m, os)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cs
	ae = d6
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = c
	iM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iM {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iM + 1
c1:
	d8 = 1276
	oJ = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[232])))
	af = Fn9080(m, oK)
	a = m.M
	if af == 0 {
		ew = ae
		ex = d8
		goto R
	}
	oL = *(*int32)(unsafe.Add(a, uint32(af)+4))
	oM = m.G32
	if oL == oM {
		goto c2
	}
	by = af
	iR = b + 192
	eb = 0
	iS = -2147483647
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eb
	aW = Fn9083(m, by, iR, iS, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aW
	Fn9066(m, eb)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iT {
		goto aU
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iU
	if iU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aU:
	if aW == 0 {
		ew = ae
		ex = d8
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aW
	iV = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	bz = m.Env.PyObject_VectorcallMethod(m, oO, b+188, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bz
	iW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iW {
		goto aV
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iX
	if iX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iY {
		goto aW
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iZ
	if iZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aW:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ec
	if bz == ec {
		H = j
		I = d
		J = ae
		K = f
		L = e
		N = d8
		O = ec
		goto c
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if i0 <= 1073741823 {
		goto c4
	}
	ed = 0
	aC = ae
	aD = ed
	aE = b + 216
	aF = ed
	aG = ed
h:
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
	ah = j
	ai = aC
	aj = aD
	ak = e
	al = aF
	am = aG
cO:
	p2 = m.G33
	if P == p2 {
		goto aX
	}
	p3 = m.G34
	if P == p3 {
		goto aX
	}
	p4 = m.G5
	if P != p4 {
		goto c5
	}
aX:
	p5 = m.G33
	kx = base.B2i32(P == p5)
c6:
	if kx != 0 {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		goto q
	}
	p6 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[234])))
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kz = *(*int32)(unsafe.Add(a, uint32(p7)+72))
	if kz == 0 {
		goto c7
	}
	p8 = m.T0[kz].(func(*base.Module, int32, int32) int32)(m, c, ky)
	a = m.M
	aH = p8
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = aH
	kA = 1311
	if aH == 0 {
		u = ah
		v = d
		w = ai
		x = f
		y = aj
		z = ak
		A = kA
		B = al
		C = am
		goto b
	}
	et = 0
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[235])))
	cC = Fn9137(m, aH, qb, et)
	a = m.M
	if cC == et {
		bc = ah
		bd = d
		be = ai
		bf = f
		bg = aj
		bh = ak
		bV = kA
		bi = al
		ax = et
		bj = am
		goto l
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kB {
		goto aY
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kC
	if kC != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	kD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < kD {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		goto q
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = kE
	if kE != 0 {
		a0 = ah
		a1 = ai
		a2 = aj
		a3 = ak
		a4 = al
		a5 = am
		goto q
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	a0 = ah
	a1 = ai
	a2 = aj
	a3 = ak
	a4 = al
	a5 = am
q:
	kF = m.G5
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < kG {
		bW = a0
		bX = kF
		bY = d
		bZ = a1
		b0 = f
		b1 = a2
		b2 = a3
		b3 = a4
		b4 = a5
		goto af
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = kG + 1
	bW = a0
	bX = kH
	bY = d
	bZ = a1
	b0 = f
	b1 = a2
	b2 = a3
	b3 = a4
	b4 = a5
	goto af
cJ:
	nz = m.Env.PyObject_GetAttr(m, c, ho)
	a = m.M
	p = nz
	goto cK
cL:
	hs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	nB = m.G11
	if hs != nB {
		goto c9
	}
	nC = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if nC&-6 != 8 {
		bt = 0
		goto p
	}
	nF = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bt = base.B2i32(nF == 11)
	goto p
c9:
	nD = m.G12
	if hs == nD {
		qn = *(*float64)(unsafe.Add(a, uint32(p)+8))
		bt = base.F64_eq(qn, float64(11))
		goto p
	}
	ht = 0
	nE = m.Env.PyObject_RichCompare(m, p, hr, int32(2))
	a = m.M
	hu = Fn9218(m, nE)
	a = m.M
	if hu < ht {
		q = d
		r = f
		s = ht
		t = hq
		goto a
	}
	bt = hu
	goto p
d:
	kL = 0
	H = an
	I = d
	J = kL
	K = f
	L = ac
	N = ao
	O = kL
	goto c
i:
	kJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kJ {
		goto aZ
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kK
	if kK != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aZ:
	qc = Fn9103(m)
	a = m.M
	if qc != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	qd = m.G1
	qe = m.G39
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, qd+49410, b+64)
	a = m.M
da:
	eE = cp
	eF = d
	eG = bK
	eH = f
	eI = ac
	eJ = 1269
	eK = bL
	goto al
R:
	H = j
	I = d
	J = ew
	K = f
	L = e
	N = ex
	O = 0
	goto c
a0:
	bc = j
	bd = d
	be = 0
	bf = f
	bg = U
	bh = e
	bV = 1294
	bi = h
	ax = kI
	bj = k
	goto l
S:
	u = j
	v = d
	w = eu
	x = f
	y = W
	z = e
	A = ev
	B = h
	C = k
	goto b
a1:
	eu = 0
	ev = 1300
	goto S
cM:
	hx = 0
	hy = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if hx <= hy {
		hz = hy
		goto cN
	}
	q = d
	r = f
	s = hx
	t = 1252
	goto a
cR:
	hH = 0
	hI = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if hI < hH {
		an = hH
		ao = hG
		goto d
	}
	hJ = hI
	goto cS
cT:
	aT = 1269
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[236])))
	ad = Fn9080(m, nU)
	a = m.M
	if ad == 0 {
		an = 0
		ao = aT
		goto d
	}
	nV = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	nW = m.G32
	if nV == nW {
		goto db
	}
	bu = ad
	dP = 0
	hR = b + 192
	hS = -2147483647
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dP
	i = Fn9083(m, bu, hR, hS, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	Fn9066(m, dP)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hT {
		goto a2
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hU
	if hU != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a2:
	cl = 0
	if i == cl {
		an = cl
		ao = aT
		goto d
	}
	hV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nX = m.G16
	if hV == nX {
		goto dd
	}
	nY = m.G22
	if hV != nY {
		goto de
	}
	hW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if hW != 5 {
		bv = hW
		goto a3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < hY {
		dR = hX
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = hY + 1
	nZ = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dR = nZ
df:
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hZ {
		dT = dR
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = hZ + 1
	n0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dT = n0
dg:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < h0 {
		dV = dT
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = h0 + 1
	n1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dV = n1
dh:
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < h1 {
		h2 = dV
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = h1 + 1
	n2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	h2 = n2
di:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(h2)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < h3 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = h3 + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = dX
	d1 = dQ
	d2 = dU
	d3 = dS
a4:
	ic = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ic {
		goto a5
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = id
	if id != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	cq = d1
	cr = d2
	io = d3
dk:
	ip = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ip {
		goto a6
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iq
	if iq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a6:
	ir = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < ir {
		goto a7
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = is
	if is != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
a7:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	it = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < it {
		goto a8
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iu
	if iu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(b)+212))
	iv = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iv {
		goto a9
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = iw
	if iw != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	j = oi
	e = io
	goto cU
db:
	dN = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	hN = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < hN {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = hN + 1
dl:
	hO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < hO {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = hO + 1
dm:
	hP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hP {
		goto ba
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hQ
	if hQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ba:
	bu = dN
	dP = dO
	hR = b + 188
	hS = 2
	goto dc
de:
	n = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if n == 0 {
		an = cl
		ao = aT
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ie {
		goto bb
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ig
	if ig != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bb:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ih
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(ob)+112))
	cp = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if cp != 0 {
		goto dn
	}
	ii = 0
	bI = ii
	bJ = oa + 26280
	bK = ii
	bL = ih
	goto i
do:
	cm = *(*int32)(unsafe.Add(a, uint32(i)+16))
	h7 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < h7 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = h7 + 1
dp:
	cn = *(*int32)(unsafe.Add(a, uint32(i)+20))
	h8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < h8 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = h8 + 1
dq:
	co = *(*int32)(unsafe.Add(a, uint32(i)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h9 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = h9 + 1
dr:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = dZ
	ia = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ia {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ia + 1
ds:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d0
	ib = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ib {
		d1 = cm
		d2 = co
		d3 = cn
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = ib + 1
	d1 = cm
	d2 = co
	d3 = cn
	goto a4
a3:
	if bv < 6 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	n3 = m.G1
	n4 = m.G39
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, n3+98481, b+32)
	a = m.M
	an = cl
	ao = aT
	goto d
dd:
	h4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if h4 == 5 {
		goto do
	}
	bv = h4
	goto a3
dt:
	dY = 0
	if bv < dY {
		an = dY
		ao = aT
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bv
	h5 = m.G1
	if bv == 1 {
		goto du
	}
	h6 = 26280
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h5 + h6
	n7 = m.G39
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, h5+49410, b+48)
	a = m.M
	an = dY
	ao = aT
	goto d
du:
	h6 = 99017
	goto dv
dn:
	oc = m.G1
	ij = 0
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aV == 0 {
		bI = 1
		bJ = oc + 99017
		bK = ij
		bL = 0
		goto i
	}
	od = m.G1
	bw = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bw == 0 {
		bI = 2
		bJ = od + 26280
		bK = ij
		bL = aV
		goto i
	}
	oe = m.G1
	ik = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ik == 0 {
		bI = 3
		bJ = oe + 26280
		bK = bw
		bL = aV
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ik
	of = m.G1
	il = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if il == 0 {
		bI = 4
		bJ = of + 26280
		bK = bw
		bL = aV
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = il
	og = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	oh = Fn9197(m, og, 5)
	a = m.M
	if !(0 <= oh) {
		ap = cp
		aq = d
		ar = bw
		as = f
		at = ac
		au = 1269
		av = aV
		aw = n
		goto g
	}
	im = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < im {
		goto bc
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = in
	if in != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bc:
	cq = cp
	cr = bw
	io = aV
	goto dk
cV:
	ix = 0
	iy = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ix <= iy {
		iz = iy
		goto cW
	}
	H = j
	I = d
	J = ix
	K = f
	L = e
	N = 1271
	O = 0
	goto c
T:
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
	aC = en
	aD = eo
	aE = ep
	aF = eq
	aG = es
	goto h
cX:
	oP = m.G1
	i3 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[237])))
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i4 = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if i4 == 0 {
		goto dw
	}
	oR = m.T0[i4].(func(*base.Module, int32, int32) int32)(m, c, i3)
	a = m.M
	G = oR
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = G
	i5 = 1278
	aX = 0
	if G == aX {
		ew = aX
		ex = i5
		goto R
	}
	oT = m.G33
	if G == oT {
		goto bd
	}
	oU = m.G34
	if G == oU {
		goto bd
	}
	oV = m.G5
	if G != oV {
		goto dy
	}
bd:
	oW = m.G33
	i8 = base.B2i32(G == oW)
dz:
	i9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < i9 {
		goto be
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ja
	if ja != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
be:
	oX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if i8 == 0 {
		goto dA
	}
	oY = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[237])))
	if ct == 0 {
		goto dB
	}
	oZ = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, jb)
	a = m.M
	bA = oZ
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bA
	if bA != 0 {
		goto dD
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1279
	O = 0
	goto c
cZ:
	ot = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn9066(m, ot)
	a = m.M
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d7
	ou = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn9066(m, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d7
	ov = m.G54
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = Fn9097(m, bx, ow)
	a = m.M
	if ox != 0 {
		goto dE
	}
	iJ = 1273
dF:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+208))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9098(m, bx, oA, oB, oC)
	a = m.M
	iK = 0
	H = j
	I = d
	J = iK
	K = f
	L = e
	N = iJ
	O = iK
	goto c
dG:
	oD = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn9066(m, oD)
	a = m.M
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iL
	oE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn9066(m, oE)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn9066(m, oF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iL
	oG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9098(m, bx, oG, oH, oI)
	a = m.M
	ae = iG
	goto c0
dE:
	iD = m.G1
	Fn9099(m, iD+7388, 1273, iD+1117)
	a = m.M
	Fn9200(m, bx, b+220, b+212, b+216)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iE {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iE + 1
dH:
	iF = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	iG = m.Env.PyObject_VectorcallMethod(m, oz, b+188, int32(-2147483646), int32(0))
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iH {
		goto bf
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iI
	if iI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bf:
	if iG != 0 {
		goto dG
	}
	iJ = 1275
	goto dF
c2:
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(af)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < iN {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = iN + 1
dI:
	iO = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < iO {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = iO + 1
dJ:
	iP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < iP {
		goto bg
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = iQ
	if iQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bg:
	by = d9
	iR = b + 188
	eb = ea
	iS = 2
	goto c3
c4:
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = i1
	i2 = b + 216
	aB = 0
	if i1 == aB {
		en = ae
		eo = aB
		ep = i2
		eq = aB
		er = bz
		es = aB
		goto T
	}
	aC = ae
	aD = aB
	aE = i2
	aF = aB
	aG = aB
	goto h
dw:
	oS = m.Env.PyObject_GetAttr(m, c, i3)
	a = m.M
	G = oS
	goto dx
dy:
	i6 = 0
	i7 = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if i6 <= i7 {
		i8 = i7
		goto dz
	}
	H = j
	I = d
	J = 0
	K = f
	L = e
	N = i5
	O = i6
	goto c
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	bC = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9094(m, bC, b+200, b+204, b+208)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h
	jh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jh {
		ee = h
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jh + 1
	pc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	ee = pc
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ee
	ji = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[231])))
	jj = 0
	pf = m.Env.PyObject_VectorcallMethod(m, pe, b+188, int32(-2147483646), jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pf
	Fn9066(m, ee)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if jk == jj {
		goto dL
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	pg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn9066(m, pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cw
	ph = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn9066(m, ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cw
	pi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn9066(m, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cw
	aY = jk
dM:
	js = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < js {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = js + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aY
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	jt = 0
	U = m.Env.PyObject_VectorcallMethod(m, pz, b+188, int32(-2147483646), jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = U
	ju = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ju {
		goto bi
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jv
	if jv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	if U != 0 {
		goto dO
	}
	u = j
	v = d
	w = jt
	x = f
	y = aY
	z = e
	A = 1292
	B = h
	C = k
	goto b
dA:
	o5 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[240])))
	if ct == 0 {
		goto dP
	}
	o6 = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, c, je)
	a = m.M
	bB = o6
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bB
	if bB != 0 {
		goto dR
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1282
	O = 0
	goto c
dB:
	o0 = m.Env.PyObject_GetAttr(m, c, jb)
	a = m.M
	bA = o0
	goto dC
dD:
	o1 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[241])))
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(o2)+72))
	if jd == 0 {
		goto dS
	}
	o3 = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, c, jc)
	a = m.M
	cu = o3
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cu
	if cu != 0 {
		h = bA
		k = cu
		goto bh
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1280
	O = bA
	goto c
dS:
	o4 = m.Env.PyObject_GetAttr(m, c, jc)
	a = m.M
	cu = o4
	goto dT
dP:
	o7 = m.Env.PyObject_GetAttr(m, c, je)
	a = m.M
	bB = o7
	goto dQ
dR:
	o8 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[242])))
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jg = *(*int32)(unsafe.Add(a, uint32(o9)+72))
	if jg == 0 {
		goto dU
	}
	pa = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, c, jf)
	a = m.M
	cv = pa
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cv
	if cv != 0 {
		h = bB
		k = cv
		goto bh
	}
	H = j
	I = d
	J = aX
	K = f
	L = e
	N = 1283
	O = bB
	goto c
dU:
	pb = m.Env.PyObject_GetAttr(m, c, jf)
	a = m.M
	cv = pb
	goto dV
dL:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn9066(m, pj)
	a = m.M
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ef
	pk = m.G54
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = Fn9097(m, bC, pl)
	a = m.M
	if pm != 0 {
		goto dW
	}
	jr = 1286
dX:
	pp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	pr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn9098(m, bC, pp, pq, pr)
	a = m.M
	u = j
	v = d
	w = ef
	x = f
	y = 0
	z = e
	A = jr
	B = h
	C = k
	goto b
dY:
	ps = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn9066(m, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	pt = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn9066(m, pt)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn9066(m, pu)
	a = m.M
	pv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pw = *(*int32)(unsafe.Add(a, uint32(b)+204))
	px = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn9098(m, bC, pv, pw, px)
	a = m.M
	aY = jo
	goto dM
dW:
	jl = m.G1
	Fn9099(m, jl+7388, 1286, jl+1117)
	a = m.M
	Fn9200(m, bC, b+216, b+220, b+212)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jm {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jm + 1
dZ:
	jn = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	jo = m.Env.PyObject_VectorcallMethod(m, po, b+188, int32(-2147483646), int32(0))
	a = m.M
	jp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jp {
		goto bj
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = jq
	if jq != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bj:
	if jo != 0 {
		goto dY
	}
	jr = 1288
	goto dX
dO:
	jw = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jw {
		goto bk
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jx
	if jx != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bk:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cx
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[243])))
	jy = m.Env.PySequence_Contains(m, h, pB)
	a = m.M
	if !(cx <= jy) {
		u = j
		v = d
		w = cx
		x = f
		y = U
		z = e
		A = 1293
		B = h
		C = k
		goto b
	}
	if jy == 1 {
		goto d0
	}
	l = U
U:
	pG = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[244])))
	pH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jL = *(*int32)(unsafe.Add(a, uint32(pH)+72))
	if jL == 0 {
		goto d1
	}
	pI = m.T0[jL].(func(*base.Module, int32, int32) int32)(m, c, jK)
	a = m.M
	cz = pI
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cz
	jM = 1296
	if cz == 0 {
		u = j
		v = d
		w = cx
		x = f
		y = l
		z = e
		A = jM
		B = h
		C = k
		goto b
	}
	jN = 0
	jO = Fn9212(m, k, cz)
	a = m.M
	if jO < jN {
		u = j
		v = d
		w = jN
		x = f
		y = l
		z = e
		A = jM
		B = h
		C = k
		goto b
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+212))
	jP = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < jP {
		goto bl
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = jQ
	if jQ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bl:
	if jO == 0 {
		goto d3
	}
	jR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jR {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jR + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l
	jS = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c
	jT = 0
	bF = m.Env.PyObject_VectorcallMethod(m, pL, b+188, int32(-2147483645), jT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bF
	jU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jU {
		goto bm
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = jV
	if jV != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if bF != 0 {
		goto d5
	}
	u = j
	v = d
	w = jT
	x = f
	y = l
	z = e
	A = 1297
	B = h
	C = k
	goto b
d0:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eg
	pC = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[232])))
	V = Fn9080(m, pD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = V
	if V == eg {
		kI = eg
		goto a0
	}
	pE = *(*int32)(unsafe.Add(a, uint32(V)+4))
	pF = m.G32
	if pE == pF {
		goto d6
	}
	jD = b + 192
	bD = V
	ei = 0
	jE = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ei
	jF = 0
	bE = Fn9083(m, bD, jD, jE, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bE
	Fn9066(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jG {
		goto bn
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jH
	if jH != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bn:
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ej
	if bE == ej {
		kI = ej
		goto a0
	}
	jI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < jI {
		l = bE
		goto U
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = jJ
	if jJ != 0 {
		l = bE
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	l = bE
	goto U
d6:
	cy = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jz = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jz {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = jz + 1
d8:
	jA = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jA {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = jA + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cy
	jB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < jB {
		goto bo
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = jC
	if jC != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bo:
	jD = b + 188
	bD = cy
	ei = eh
	jE = 2
	goto d7
d1:
	pJ = m.Env.PyObject_GetAttr(m, c, jK)
	a = m.M
	cz = pJ
	goto d2
d3:
	jZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jZ {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = jZ + 1
ea:
	j0 = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l
	j1 = 0
	W = m.Env.PyObject_VectorcallMethod(m, pN, b+188, int32(-2147483646), j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = W
	j2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < j2 {
		goto bp
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = j3
	if j3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	if W != 0 {
		goto eb
	}
	u = j
	v = d
	w = j1
	x = f
	y = l
	z = e
	A = 1299
	B = h
	C = k
	goto b
d5:
	jW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if !(jW <= 1073741823) {
		aC = 0
		aD = l
		aE = b + 212
		aF = h
		aG = k
		goto h
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jX
	jY = b + 212
	el = 0
	if jX == el {
		en = el
		eo = l
		ep = jY
		eq = h
		er = bF
		es = k
		goto T
	}
	aC = el
	aD = l
	aE = jY
	aF = h
	aG = k
	goto h
eb:
	j4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < j4 {
		goto bq
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = j5
	if j5 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = c
	j6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j6 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j6 + 1
ec:
	pO = m.G1
	cA = m.Env.PyObject_Str(m, W)
	a = m.M
	if cA == 0 {
		j7 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+220)) = j7
		u = j
		v = d
		w = j7
		x = f
		y = W
		z = e
		A = 1300
		B = h
		C = k
		goto b
	}
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[220])))
	pQ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	pR = m.G15
	if pQ != pR {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cA
ee:
	pS = m.G1
	j9 = 1300
	em = 0
	cB = m.Env.PyObject_Str(m, k)
	a = m.M
	if cB == em {
		eu = em
		ev = j9
		goto S
	}
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[220])))
	pU = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	pV = m.G15
	if pU == pV {
		ag = cB
		goto ef
	}
	ka = Fn9201(m, cB, pT)
	a = m.M
	if ka == 0 {
		eu = em
		ev = j9
		goto S
	}
	ag = ka
ef:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+220))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aZ
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pX
	kb = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ag
	pY = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	pZ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	kc = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	kd = 25
	ke = 31
	kf = 2
	kg = 7
	bG = Fn9202(m, b+188, 3, pY+pZ+1, kc<<(uint(kd)%32)>>(uint(ke)%32)+int32(uint32(kc)>>(uint(kf)%32))&kg|(kb<<(uint(kd)%32)>>(uint(ke)%32)+int32(uint32(kb)>>(uint(kf)%32))&kg))
	a = m.M
	if bG != 0 {
		goto eg
	}
	kh = 0
	eM = j
	eN = d
	eO = kh
	eP = f
	eQ = e
	eR = 1300
	bU = ag
	eS = h
	eT = kh
	eU = k
	eV = W
	goto Q
ed:
	j8 = Fn9201(m, cA, pP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = j8
	if j8 == 0 {
		goto a1
	}
	goto ee
eg:
	ki = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ki {
		goto br
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kj
	if kj != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = 0
	kk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < kk {
		goto bs
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = kl
	if kl != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bs:
	km = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = km
	kn = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	ko = 0
	bH = m.Env.PyObject_VectorcallMethod(m, p1, b+176, int32(-2147483645), ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bH
	Fn9066(m, km)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < kp {
		goto bt
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = kq
	if kq != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bt:
	if bH == 0 {
		goto a1
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if !(kr <= 1073741823) {
		aC = 0
		aD = W
		aE = b + 212
		aF = h
		aG = k
		goto h
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = ks
	kt = b + 212
	ku = 0
	if ks != 0 {
		aC = ku
		aD = W
		aE = kt
		aF = h
		aG = k
		goto h
	}
	en = ku
	eo = W
	ep = kt
	eq = h
	er = bH
	es = k
	goto T
c5:
	kv = 0
	kw = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if kv <= kw {
		kx = kw
		goto c6
	}
	bc = ah
	bd = d
	be = ai
	bf = f
	bg = aj
	bh = ak
	bV = 1310
	bi = al
	ax = kv
	bj = am
	goto l
c7:
	p9 = m.Env.PyObject_GetAttr(m, c, ky)
	a = m.M
	aH = p9
	goto c8
}
