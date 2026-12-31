//go:build !arm64 && !amd64

package p35

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p34"
	"unsafe"
)

func Fn269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+14230)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53462)
	a = m.M
a:
	d = 0
b:
	return d
}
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
	Fn780(m, nV+59295, aD, nV+2244)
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
	oB = m.Env.PyErr_Format(m, oA, oy+72129, b+16)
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
	o0 = m.Env.PyErr_Format(m, oZ, oX+72129, b+256)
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
	rZ = m.Env.PyErr_Format(m, rY, jT+56032, b+240)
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
	rW = m.Env.PyErr_Format(m, rV, jR+56032, b+80)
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
	pR = m.Env.PyErr_Format(m, pQ, pO+72129, b+96)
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
	pE = m.Env.PyErr_Format(m, pD, pB+107293, b+48)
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
	pH = m.Env.PyErr_Format(m, pG, gJ+56032, b+64)
	a = m.M
	e = dm
	f = aF
	goto a
ev:
	gK = 107829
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
	qn = m.Env.PyErr_Format(m, qm, qk+107293, b+208)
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
	qq = m.Env.PyErr_Format(m, qp, hE+56032, b+224)
	a = m.M
e9:
	at = 0
	au = c
	av = 1264
	aw = g
	ax = hD
	goto j
fa:
	hF = 107829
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
	rH = m.Env.PyErr_Format(m, rG, rE+107293, b+112)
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
	rK = m.Env.PyErr_Format(m, rJ, jo+56032, b+128)
	a = m.M
	e = dU
	f = aY
	goto a
fQ:
	jp = 107829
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
	rR = m.Env.PyErr_Format(m, rQ, jD+56032, b+144)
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
	jE = 107829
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
	jS = 107829
	goto d4
d0:
	jU = 107829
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
	st = m.Env.PyErr_Format(m, ss, sq+72129, b+32)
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
	Fn780(m, cI+59295, a2, cI+2244)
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
	tc = m.Env.PyErr_Format(m, tb, s9+107293, b+160)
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
	tf = m.Env.PyErr_Format(m, te, lZ+56032, b+176)
	a = m.M
	cM = ev
	goto D
gF:
	l1 = 107829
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
	ts = m.Env.PyErr_Format(m, tr, mQ+56032, b+192)
	a = m.M
	a8 = eE
	a9 = bX
	ba = 0
	bb = aA
	goto f
gH:
	mR = 107829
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
func Fn5856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32) int32 {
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
	Fn5720(m, sF+56344, D, sF+1906)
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
	jL = Fn5723(m, hv)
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
	j = Fn5718(m, eX, j3, j4)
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
	ke = Fn5723(m, hD)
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
	yd = Fn5822(m)
	a = m.M
	if yd != 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ry
	rB = m.G1
	if cO != 0 {
		goto c6
	}
	rC = 29282
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = rB + rC
	ye = m.G34
	yf = *(*int32)(unsafe.Add(a, uint32(ye)))
	yg = m.Env.PyErr_Format(m, yf, rB+56032, b+128)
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
	aC = Fn5718(m, e6, lI, lJ)
	a = m.M
	Fn5701(m, hW)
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
	Fn5701(m, q)
	a = m.M
	xh = m.G1
	xi = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[36])))
	bx = Fn5715(m, xi)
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
	k = Fn5718(m, e0, kG, kH)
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
	kB = Fn5723(m, hI)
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
	kP = Fn5723(m, hM)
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
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[41])))
	bq = Fn5715(m, u1)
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
	uR = m.G34
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_Format(m, uS, uQ+107293, b+96)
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
	lf = 29282
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = le + lf
	uU = m.G34
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = m.Env.PyErr_Format(m, uV, le+56032, b+112)
	a = m.M
	iQ = ld
	iR = hQ
	goto Z
dP:
	lf = 107829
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
	uZ = Fn5819(m, uY, 2)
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
	x8 = Fn5822(m)
	a = m.M
	if x8 != 0 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iL
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iJ
	x9 = m.G1
	ya = m.G34
	yb = *(*int32)(unsafe.Add(a, uint32(ya)))
	yc = m.Env.PyErr_Format(m, yb, x9+56032, b+32)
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
	bs = Fn5715(m, vj)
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
	vf = m.G15
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	vh = Fn5742(m, lZ, vg)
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
	aD = Fn5718(m, fb, mq, mp)
	a = m.M
	Fn5701(m, h7)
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
	Fn5701(m, S)
	a = m.M
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[36])))
	bu = Fn5715(m, wm)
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
	xc = Fn5822(m)
	a = m.M
	if xc != 0 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iu
	xd = m.G1
	xe = m.G34
	xf = *(*int32)(unsafe.Add(a, uint32(xe)))
	xg = m.Env.PyErr_Format(m, xf, xd+56032, b+80)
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
	Fn5701(m, gL)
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
	vA = Fn5742(m, mI, vz)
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
	Fn5701(m, mR)
	a = m.M
	dS = Fn5857(m, f, cP)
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
	Fn5701(m, mX)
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
	aG = Fn5715(m, wd)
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
	cQ = Fn5715(m, wf)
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
	dU = Fn5754(m, cQ, wh, dT)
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
	Fn5701(m, gK)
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
	Fn5701(m, R)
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
	bv = Fn5715(m, wr)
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
	T = Fn5718(m, ff, nz, ny)
	a = m.M
	Fn5701(m, ik)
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
	Fn5701(m, fg)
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
	Fn5701(m, t)
	a = m.M
	Fn5701(m, s)
	a = m.M
	Fn5701(m, r)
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
	iu = wG + 29282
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
	wC = m.Env.PyErr_Format(m, wB, wz+107293, b+48)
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
	nZ = 29282
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nY + nZ
	wD = m.G34
	wE = *(*int32)(unsafe.Add(a, uint32(wD)))
	wF = m.Env.PyErr_Format(m, wE, nY+56032, b+64)
	a = m.M
	goto bH
e8:
	nZ = 107829
	goto e9
e3:
	wI = m.G1
	dY = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if dY == 0 {
		iu = wI + 107829
		iv = 1
		iw = 0
		goto ah
	}
	wJ = m.G1
	fl = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	if fl == 0 {
		iu = wJ + 29282
		iv = 2
		iw = dY
		goto ah
	}
	ob = 0
	wK = m.T0[gS].(func(*base.Module, int32) int32)(m, au)
	a = m.M
	wL = Fn5819(m, wK, 3)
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
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[57])))
	gV = m.Env.PyObject_VectorcallMethod(m, xb, b+144, int32(-2147483646), oS)
	a = m.M
	Fn5701(m, f)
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
	Fn5701(m, p)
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
	by = Fn5715(m, xn)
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
	X = Fn5718(m, fm, pe, pf)
	a = m.M
	Fn5701(m, iz)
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
	Fn5701(m, gW)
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
	Fn5701(m, ai)
	a = m.M
	Fn5701(m, ah)
	a = m.M
	Fn5701(m, ag)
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
	iJ = xC + 29282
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
	xy = m.Env.PyErr_Format(m, xx, xv+107293, b)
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
	pJ = 29282
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = pI + pJ
	xz = m.G34
	xA = *(*int32)(unsafe.Add(a, uint32(xz)))
	xB = m.Env.PyErr_Format(m, xA, pI+56032, b+16)
	a = m.M
	iN = iE
	iO = pH
	goto ae
fJ:
	pJ = 107829
	goto fK
fE:
	xE = m.G1
	d4 = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if d4 == 0 {
		iJ = xE + 107829
		iK = pU
		iL = 1
		goto af
	}
	xF = m.G1
	fr = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	if fr == 0 {
		iJ = xF + 29282
		iK = d4
		iL = 2
		goto af
	}
	pV = 0
	xG = m.T0[g1].(func(*base.Module, int32) int32)(m, av)
	a = m.M
	xH = Fn5819(m, xG, 3)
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
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[57])))
	g5 = m.Env.PyObject_VectorcallMethod(m, x7, b+144, int32(-2147483646), qX)
	a = m.M
	Fn5701(m, f)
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
	rC = 107829
	goto c7
}
func Fn10313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	qk = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(df)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = bm + 8244
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bm + 29282
	lW = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bw
	}
	fu = bm + 7868
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fu
	if l2 < 3 {
		goto by
	}
	fv = 5
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fv
	lX = m.G16
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_Format(m, lY, bm+107209, b)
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
	Fn10082(m, lG+8217, 1198, lG+1036)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9 + 8244
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c9 + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c9 + 29282
	qh = m.G16
	qi = *(*int32)(unsafe.Add(a, uint32(qh)))
	qj = m.Env.PyErr_Format(m, qi, c9+107209, b+80)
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
	fx = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[61])))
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
	l8 = m.G26
	if D == l8 {
		goto ab
	}
	l9 = m.G14
	if D == l9 {
		goto ab
	}
	ma = m.G5
	if D != ma {
		goto bD
	}
ab:
	mb = m.G26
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
	fF = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[61])))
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
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[65])))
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
	mi = m.G26
	if R == mi {
		goto ad
	}
	mj = m.G14
	if R == mj {
		goto ad
	}
	mk = m.G5
	if R != mk {
		goto bJ
	}
ad:
	ml = m.G26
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
	fR = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[61])))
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
	Fn10082(m, k5+8217, bV, k5+1036)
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
	lK = Fn10183(m, l3, l1+l2<<2, b+112, dm, b+144, l2, dg, lJ+8244, dm)
	a = m.M
	if lK < dm {
		goto r
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if fe != 0 {
		bk = fe
		goto bO
	}
	lL = m.G14
	ff = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < ff {
		goto bP
	}
	lM = m.G14
	*(*int32)(unsafe.Add(a, uint32(lM))) = ff + 1
bP:
	fg = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fg
	bk = fg
bO:
	fh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if fh != 0 {
		bl = fh
		goto bQ
	}
	lN = m.G14
	fi = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < fi {
		goto bR
	}
	lO = m.G14
	*(*int32)(unsafe.Add(a, uint32(lO))) = fi + 1
bR:
	fj = m.G14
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
	lS = m.G14
	fq = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < fq {
		goto b2
	}
	lT = m.G14
	*(*int32)(unsafe.Add(a, uint32(lT))) = fq + 1
b2:
	fr = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fr
	du = fr
b1:
	if dp != 0 {
		P = dp
		Q = du
		goto e
	}
	lU = m.G14
	fs = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < fs {
		goto b3
	}
	lV = m.G14
	*(*int32)(unsafe.Add(a, uint32(lV))) = fs + 1
b3:
	ft = m.G14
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
	fu = bm + 8549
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
	fV = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[62])))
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
	mw = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[63])))
	dy = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[64])))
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
	f2 = Fn10196(m, Y, ay)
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
	my = m.G20
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_GivenExceptionMatches(m, fZ, mz)
	a = m.M
	if mA == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cb:
	f0 = Fn10085(m, dy)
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
	mB = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[63])))
	dA = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[66])))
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
	gb = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[62])))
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
	gE = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[67])))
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
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[68])))
	T = Fn10063(m, mN)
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
	mD = m.G20
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, f9, mE)
	a = m.M
	if mF == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cm:
	ga = Fn10085(m, dA)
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
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[69])))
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
	gl = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[62])))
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
	bq = Fn10066(m, bp, gt, gu, 0)
	a = m.M
	Fn10049(m, dD)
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
	Fn10119(m, bq, aR, aR, aR)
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
	mY = m.G26
	if g == mY {
		goto aB
	}
	mZ = m.G14
	if g == mZ {
		goto aB
	}
	m0 = m.G5
	if g != m0 {
		goto cv
	}
aB:
	m1 = m.G26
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
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[70])))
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
	dE = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[71])))
	gN = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < gN {
		gO = dE
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = gN + 1
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[71])))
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
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[72])))
	na = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	nb = m.G33
	if na == nb {
		o = ce
		goto cD
	}
	gX = Fn10185(m, ce, m9)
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
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[72])))
	ne = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	nf = m.G33
	if ne == nf {
		F = cf
		goto cE
	}
	gZ = Fn10185(m, cf, nd)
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
	g0 = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[73])))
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
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[72])))
	nm = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	nn = m.G33
	if nm == nn {
		aa = ch
		goto cH
	}
	g2 = Fn10185(m, ch, nl)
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
	g5 = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[74])))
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
	f = Fn10186(m, b+112, 5, np+nq+nr+ci, g7<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g7)>>(uint(ci)%32))&dK|(g6<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g6)>>(uint(ci)%32))&dK)|(g8<<(uint(dI)%32)>>(uint(dJ)%32)+int32(uint32(g8)>>(uint(ci)%32))&dK))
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
	nt = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[75])))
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
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[76])))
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
	ho = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[77])))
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
	hr = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[78])))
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
	nG = m.G26
	if Q == nG {
		goto aP
	}
	nH = m.G14
	if Q == nH {
		goto aP
	}
	nI = m.G5
	if Q != nI {
		goto cM
	}
aP:
	nJ = m.G26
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
	dM = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[79])))
	hA = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < hA {
		ac = dM
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = hA + 1
	nL = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[79])))
	ac = nM
cP:
	hB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hB {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hB + 1
cQ:
	hC = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[81])))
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
	nP = m.G26
	if S == nP {
		goto aR
	}
	nQ = m.G14
	if S == nQ {
		goto aR
	}
	nR = m.G5
	if S != nR {
		goto cR
	}
aR:
	nS = m.G26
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
	oj = m.G26
	if e == oj {
		goto aT
	}
	ok = m.G14
	if e == ok {
		goto aT
	}
	ol = m.G5
	if e != ol {
		goto cV
	}
aT:
	om = m.G26
	iz = base.B2i32(e == om)
cW:
	if iz == 0 {
		goto cX
	}
	bx = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn10077(m, bx, b+208, b+204, b+200)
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
	oo = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oo
	op = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[83])))
	iC = 0
	d6 = m.Env.PyObject_VectorcallMethod(m, op, b+188, int32(-2147483646), iC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d6
	Fn10049(m, d5)
	a = m.M
	if d6 == iC {
		goto cZ
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = cs
	oq = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn10049(m, oq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cs
	or = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn10049(m, or)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cs
	os = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn10049(m, os)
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
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[84])))
	af = Fn10063(m, oK)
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
	aW = Fn10066(m, by, iR, iS, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = aW
	Fn10049(m, eb)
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
	oN = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[86])))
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
	p2 = m.G26
	if P == p2 {
		goto aX
	}
	p3 = m.G14
	if P == p3 {
		goto aX
	}
	p4 = m.G5
	if P != p4 {
		goto c5
	}
aX:
	p5 = m.G26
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
	ky = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[86])))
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
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[87])))
	cC = Fn10120(m, aH, qb, et)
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
	nB = m.G27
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
	nD = m.G25
	if hs == nD {
		qn = *(*float64)(unsafe.Add(a, uint32(p)+8))
		bt = base.F64_eq(qn, float64(11))
		goto p
	}
	ht = 0
	nE = m.Env.PyObject_RichCompare(m, p, hr, int32(2))
	a = m.M
	hu = Fn10202(m, nE)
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
	qc = Fn10086(m)
	a = m.M
	if qc != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	qd = m.G1
	qe = m.G34
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = m.Env.PyErr_Format(m, qf, qd+56032, b+64)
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
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[88])))
	ad = Fn10063(m, nU)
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
	i = Fn10066(m, bu, hR, hS, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = i
	Fn10049(m, dP)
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
	nX = m.G13
	if hV == nX {
		goto dd
	}
	nY = m.G11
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
	bJ = oa + 29282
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
	n4 = m.G34
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)))
	n6 = m.Env.PyErr_Format(m, n5, n3+107293, b+32)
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
	h6 = 29282
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h5 + h6
	n7 = m.G34
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, h5+56032, b+48)
	a = m.M
	an = dY
	ao = aT
	goto d
du:
	h6 = 107829
	goto dv
dn:
	oc = m.G1
	ij = 0
	aV = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if aV == 0 {
		bI = 1
		bJ = oc + 107829
		bK = ij
		bL = 0
		goto i
	}
	od = m.G1
	bw = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if bw == 0 {
		bI = 2
		bJ = od + 29282
		bK = ij
		bL = aV
		goto i
	}
	oe = m.G1
	ik = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if ik == 0 {
		bI = 3
		bJ = oe + 29282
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
		bJ = of + 29282
		bK = bw
		bL = aV
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = il
	og = m.T0[aU].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	oh = Fn10181(m, og, 5)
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
	i3 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[89])))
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
	oT = m.G26
	if G == oT {
		goto bd
	}
	oU = m.G14
	if G == oU {
		goto bd
	}
	oV = m.G5
	if G != oV {
		goto dy
	}
bd:
	oW = m.G26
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
	jb = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[89])))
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
	Fn10049(m, ot)
	a = m.M
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = d7
	ou = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn10049(m, ou)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = d7
	ov = m.G51
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	ox = Fn10080(m, bx, ow)
	a = m.M
	if ox != 0 {
		goto dE
	}
	iJ = 1273
dF:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+208))
	oB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn10081(m, bx, oA, oB, oC)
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
	Fn10049(m, oD)
	a = m.M
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = iL
	oE = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn10049(m, oE)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn10049(m, oF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = iL
	oG = *(*int32)(unsafe.Add(a, uint32(b)+208))
	oH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn10081(m, bx, oG, oH, oI)
	a = m.M
	ae = iG
	goto c0
dE:
	iD = m.G1
	Fn10082(m, iD+8217, 1273, iD+1036)
	a = m.M
	Fn10184(m, bx, b+220, b+212, b+216)
	a = m.M
	iE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iE {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iE + 1
dH:
	iF = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[83])))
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
	Fn10077(m, bC, b+200, b+204, b+208)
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
	pd = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[83])))
	jj = 0
	pf = m.Env.PyObject_VectorcallMethod(m, pe, b+188, int32(-2147483646), jj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = pf
	Fn10049(m, ee)
	a = m.M
	jk = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if jk == jj {
		goto dL
	}
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cw
	pg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn10049(m, pg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cw
	ph = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn10049(m, ph)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cw
	pi = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn10049(m, pi)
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
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[91])))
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
	je = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[92])))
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
	jc = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[93])))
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
	jf = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[94])))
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
	Fn10049(m, pj)
	a = m.M
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ef
	pk = m.G51
	pl = *(*int32)(unsafe.Add(a, uint32(pk)))
	pm = Fn10080(m, bC, pl)
	a = m.M
	if pm != 0 {
		goto dW
	}
	jr = 1286
dX:
	pp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	pr = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn10081(m, bC, pp, pq, pr)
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
	Fn10049(m, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 0
	pt = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn10049(m, pt)
	a = m.M
	pu = *(*int32)(unsafe.Add(a, uint32(b)+212))
	Fn10049(m, pu)
	a = m.M
	pv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pw = *(*int32)(unsafe.Add(a, uint32(b)+204))
	px = *(*int32)(unsafe.Add(a, uint32(b)+208))
	Fn10081(m, bC, pv, pw, px)
	a = m.M
	aY = jo
	goto dM
dW:
	jl = m.G1
	Fn10082(m, jl+8217, 1286, jl+1036)
	a = m.M
	Fn10184(m, bC, b+216, b+220, b+212)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < jm {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = jm + 1
dZ:
	jn = m.G1
	pn = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pn
	po = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[83])))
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
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[95])))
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
	jK = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[96])))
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
	jO = Fn10196(m, k, cz)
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
	pK = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pK
	pL = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[86])))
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
	pD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[84])))
	V = Fn10063(m, pD)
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
	bE = Fn10066(m, bD, jD, jE, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bE
	Fn10049(m, ei)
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
	pM = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[97])))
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
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[72])))
	pQ = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	pR = m.G33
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
	pT = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[72])))
	pU = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	pV = m.G33
	if pU == pV {
		ag = cB
		goto ef
	}
	ka = Fn10185(m, cB, pT)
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
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[95])))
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
	bG = Fn10186(m, b+188, 3, pY+pZ+1, kc<<(uint(kd)%32)>>(uint(ke)%32)+int32(uint32(kc)>>(uint(kf)%32))&kg|(kb<<(uint(kd)%32)>>(uint(ke)%32)+int32(uint32(kb)>>(uint(kf)%32))&kg))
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
	j8 = Fn10185(m, cA, pP)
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
	p0 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = p0
	p1 = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	ko = 0
	bH = m.Env.PyObject_VectorcallMethod(m, p1, b+176, int32(-2147483645), ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bH
	Fn10049(m, km)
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
func Fn11815(m *base.Module) int32 {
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
	ex = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+604)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[104])))
	eE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[105])))
	eF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	bX = Fn11852(m, b+604, b+608, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[107]))) = bX
	if bX == 0 {
		goto a
	}
	i = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = eL
	tB = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+632)) = tB
	eM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	eN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	eO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	eP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+600)) = eP
	bY = Fn11852(m, b+600, b+608, eM, eN, eO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114]))) = bY
	if bY == 0 {
		goto a
	}
	j = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+596)) = e0
	bZ = Fn11852(m, b+596, b+608, eX, eY, eZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122]))) = bZ
	if bZ == 0 {
		goto a
	}
	t = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104])))
	e7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[128])))
	e8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[129])))
	b0 = Fn11852(m, b+592, b+608, e6, e7, e8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[130]))) = b0
	if b0 == 0 {
		goto a
	}
	u = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+588)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[104])))
	ff = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[132])))
	fg = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[129])))
	b1 = Fn11852(m, b+588, b+608, fe, ff, fg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133]))) = b1
	if b1 == 0 {
		goto a
	}
	F = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = fi
	tC = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = tC
	fj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[104])))
	fl = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[137])))
	fm = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	b2 = Fn11852(m, b+584, b+608, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[138]))) = b2
	if b2 == 0 {
		goto a
	}
	g = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = fo
	tD = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = tD
	fp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	fv = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	fw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	fx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = fx
	b3 = Fn11852(m, b+580, b+608, fw, fv, fu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148]))) = b3
	if b3 == 0 {
		goto a
	}
	aB = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[104])))
	fB = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[151])))
	fC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[152])))
	b4 = Fn11852(m, b+576, b+608, fA, fB, fC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[153]))) = b4
	if b4 == 0 {
		goto a
	}
	aC = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[104])))
	fG = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[151])))
	fH = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[152])))
	b5 = Fn11852(m, b+572, b+608, fF, fG, fH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[155]))) = b5
	if b5 == 0 {
		goto a
	}
	aD = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[104])))
	fL = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[151])))
	fM = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[157])))
	b6 = Fn11852(m, b+568, b+608, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[158]))) = b6
	if b6 == 0 {
		goto a
	}
	aE = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[104])))
	fQ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[151])))
	fR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[160])))
	b7 = Fn11852(m, b+564, b+608, fP, fQ, fR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[161]))) = b7
	if b7 == 0 {
		goto a
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = b8
	bP = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+560)) = fS
	fT = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[104])))
	fU = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[163])))
	fV = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[164])))
	b9 = Fn11852(m, b+560, b+608, fT, fU, fV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[165]))) = b9
	if b9 == b8 {
		goto a
	}
	aF = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[104])))
	fZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[151])))
	f0 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[167])))
	ca = Fn11852(m, b+556, b+608, fY, fZ, f0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[168]))) = ca
	if ca == 0 {
		goto a
	}
	aG = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[104])))
	f4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[151])))
	f5 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[157])))
	cb = Fn11852(m, b+552, b+608, f3, f4, f5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[170]))) = cb
	if cb == 0 {
		goto a
	}
	aH = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[104])))
	f9 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[151])))
	ga = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[160])))
	cc = Fn11852(m, b+548, b+608, f8, f9, ga, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[172]))) = cc
	if cc == 0 {
		goto a
	}
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = cd
	bQ = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[104])))
	gd = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[163])))
	ge = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[164])))
	ce = Fn11852(m, b+544, b+608, gc, gd, ge, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[174]))) = ce
	if ce == cd {
		goto a
	}
	v = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	gl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128])))
	gm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	cf = Fn11852(m, b+540, b+608, gk, gl, gm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[176]))) = cf
	if cf == 0 {
		goto a
	}
	aI = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gn
	gp = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[104])))
	gr = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[179])))
	gs = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[180])))
	cg = Fn11852(m, b+536, b+608, gq, gr, gs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[181]))) = cg
	if cg == 0 {
		goto a
	}
	W = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[104])))
	gx = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[184])))
	gy = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[185])))
	ch = Fn11852(m, b+532, b+608, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[186]))) = ch
	if ch == 0 {
		goto a
	}
	aJ = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[104])))
	gC = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[188])))
	gD = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[189])))
	ci = Fn11852(m, b+528, b+608, gB, gC, gD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[190]))) = ci
	if ci == 0 {
		goto a
	}
	aK = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gF
	gG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[104])))
	gH = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[192])))
	gI = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[193])))
	cj = Fn11852(m, b+524, b+608, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[194]))) = cj
	if cj == 0 {
		goto a
	}
	aL = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[104])))
	gM = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[196])))
	gN = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[197])))
	ck = Fn11852(m, b+520, b+608, gL, gM, gN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[198]))) = ck
	if ck == 0 {
		goto a
	}
	X = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[104])))
	gS = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[201])))
	gT = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[202])))
	cl = Fn11852(m, b+516, b+608, gR, gS, gT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[203]))) = cl
	if cl == 0 {
		goto a
	}
	Y = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = gU
	gV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[104])))
	gY = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[207])))
	gZ = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[208])))
	cm = Fn11852(m, b+512, b+608, gX, gY, gZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[209]))) = cm
	if cm == 0 {
		goto a
	}
	k = m.G1
	tE = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+608)) = tE
	g0 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
	g7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	g8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
	cn = Fn11852(m, b+508, b+608, g6, g7, g8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215]))) = cn
	if cn == 0 {
		goto a
	}
	aM = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[104])))
	hc = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[218])))
	hd = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[219])))
	co = Fn11852(m, b+504, b+608, hb, hc, hd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[220]))) = co
	if co == 0 {
		goto a
	}
	aN = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[104])))
	hh = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[222])))
	hi = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[223])))
	cp = Fn11852(m, b+500, b+608, hg, hh, hi, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[224]))) = cp
	if cp == 0 {
		goto a
	}
	aO = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[104])))
	hm = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[226])))
	hn = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[227])))
	cq = Fn11852(m, b+496, b+608, hl, hm, hn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[228]))) = cq
	if cq == 0 {
		goto a
	}
	aP = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[104])))
	hr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[230])))
	hs = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[231])))
	cr = Fn11852(m, b+492, b+608, hq, hr, hs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[232]))) = cr
	if cr == 0 {
		goto a
	}
	G = m.G1
	ht = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ht
	hu = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[104])))
	hy = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[235])))
	hz = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[236])))
	cs = Fn11852(m, b+488, b+608, hx, hy, hz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[237]))) = cs
	if cs == 0 {
		goto a
	}
	r = m.G1
	hA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = hE
	hF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hF
	hG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	hH = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[241])))
	hI = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[242])))
	ct = Fn11852(m, b+484, b+608, hG, hH, hI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[243]))) = ct
	if ct == 0 {
		goto a
	}
	Z = m.G1
	hJ = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = hJ
	hK = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = hK
	hL = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[104])))
	hN = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[247])))
	hO = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[248])))
	cu = Fn11852(m, b+480, b+608, hM, hN, hO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[249]))) = cu
	if cu == 0 {
		goto a
	}
	e = m.G1
	hP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	h0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
	h1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	cv = Fn11852(m, b+476, b+608, hZ, h0, h1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259]))) = cv
	if cv == 0 {
		goto a
	}
	H = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = h4
	h5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[104])))
	h7 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[262])))
	h8 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[263])))
	cw = Fn11852(m, b+472, b+608, h6, h7, h8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[264]))) = cw
	if cw == 0 {
		goto a
	}
	I = m.G1
	h9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[104])))
	ie = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[267])))
	ig = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[268])))
	cx = Fn11852(m, b+468, b+608, id, ie, ig, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[269]))) = cx
	if cx == 0 {
		goto a
	}
	J = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104])))
	im = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[272])))
	in = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[273])))
	cy = Fn11852(m, b+464, b+608, il, im, in, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[274]))) = cy
	if cy == 0 {
		goto a
	}
	aa = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[104])))
	is = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[276])))
	it = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[277])))
	cz = Fn11852(m, b+460, b+608, ir, is, it, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[278]))) = cz
	if cz == 0 {
		goto a
	}
	aQ = m.G1
	iu = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[104])))
	ix = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[280])))
	iy = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[281])))
	cA = Fn11852(m, b+456, b+608, iw, ix, iy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[282]))) = cA
	if cA == 0 {
		goto a
	}
	aR = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[104])))
	iC = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[284])))
	iD = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[285])))
	cB = Fn11852(m, b+452, b+608, iB, iC, iD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[286]))) = cB
	if cB == 0 {
		goto a
	}
	ab = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[104])))
	iI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[288])))
	iJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[289])))
	cC = Fn11852(m, b+448, b+608, iH, iI, iJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[290]))) = cC
	if cC == 0 {
		goto a
	}
	ac = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[104])))
	iO = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[292])))
	iP = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[293])))
	cD = Fn11852(m, b+444, b+608, iN, iO, iP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[294]))) = cD
	if cD == 0 {
		goto a
	}
	ad = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[104])))
	iU = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[296])))
	iV = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[297])))
	cE = Fn11852(m, b+440, b+608, iT, iU, iV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[298]))) = cE
	if cE == 0 {
		goto a
	}
	ae = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[104])))
	i0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[300])))
	i1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[297])))
	cF = Fn11852(m, b+436, b+608, iZ, i0, i1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[301]))) = cF
	if cF == 0 {
		goto a
	}
	aS = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[104])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[303])))
	i6 = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[304])))
	cG = Fn11852(m, b+432, b+608, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[305]))) = cG
	if cG == 0 {
		goto a
	}
	aT = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[104])))
	ja = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[307])))
	jb = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[308])))
	cH = Fn11852(m, b+428, b+608, i9, ja, jb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[309]))) = cH
	if cH == 0 {
		goto a
	}
	aU = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[104])))
	jf = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[311])))
	jg = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[312])))
	cI = Fn11852(m, b+424, b+608, je, jf, jg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[313]))) = cI
	if cI == 0 {
		goto a
	}
	aV = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[104])))
	jk = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[315])))
	jl = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[316])))
	cJ = Fn11852(m, b+420, b+608, jj, jk, jl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[317]))) = cJ
	if cJ == 0 {
		goto a
	}
	aW = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jm
	jn = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jn
	jo = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[104])))
	jp = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[280])))
	jq = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[319])))
	cK = Fn11852(m, b+416, b+608, jo, jp, jq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[320]))) = cK
	if cK == 0 {
		goto a
	}
	h = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = js
	jt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = ju
	jv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[104])))
	jA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[328])))
	jB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[329])))
	jC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = jC
	cL = Fn11852(m, b+412, b+608, jz, jA, jB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[331]))) = cL
	if cL == 0 {
		goto a
	}
	aX = m.G1
	jD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jD
	jE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[104])))
	jG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[303])))
	jH = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[304])))
	cM = Fn11852(m, b+408, b+608, jF, jG, jH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[333]))) = cM
	if cM == 0 {
		goto a
	}
	aY = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[104])))
	jL = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[307])))
	jM = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[335])))
	cN = Fn11852(m, b+404, b+608, jK, jL, jM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[336]))) = cN
	if cN == 0 {
		goto a
	}
	w = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[104])))
	jT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[339])))
	jU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[340])))
	cO = Fn11852(m, b+400, b+608, jS, jT, jU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[341]))) = cO
	if cO == 0 {
		goto a
	}
	af = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[104])))
	jZ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[292])))
	j0 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[343])))
	cP = Fn11852(m, b+396, b+608, jY, jZ, j0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[344]))) = cP
	if cP == 0 {
		goto a
	}
	ag = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[104])))
	j5 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[288])))
	j6 = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[346])))
	cQ = Fn11852(m, b+392, b+608, j4, j5, j6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[347]))) = cQ
	if cQ == 0 {
		goto a
	}
	aZ = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = j7
	j8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[104])))
	ka = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[311])))
	kb = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[349])))
	cR = Fn11852(m, b+388, b+608, j9, ka, kb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[350]))) = cR
	if cR == 0 {
		goto a
	}
	ah = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kc
	kd = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[104])))
	kg = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[352])))
	kh = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[353])))
	cS = Fn11852(m, b+384, b+608, kf, kg, kh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[354]))) = cS
	if cS == 0 {
		goto a
	}
	ai = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ki
	kj = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kj
	kk = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[104])))
	km = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[356])))
	kn = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[357])))
	cT = Fn11852(m, b+380, b+608, kl, km, kn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[358]))) = cT
	if cT == 0 {
		goto a
	}
	a0 = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ko
	kp = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = kp
	kq = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[104])))
	kr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[360])))
	ks = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[361])))
	cU = Fn11852(m, b+376, b+608, kq, kr, ks, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[362]))) = cU
	if cU == 0 {
		goto a
	}
	a1 = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kt
	ku = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = ku
	kv = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[104])))
	kw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[364])))
	kx = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[365])))
	cV = Fn11852(m, b+372, b+608, kv, kw, kx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[366]))) = cV
	if cV == 0 {
		goto a
	}
	a2 = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[104])))
	kB = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[368])))
	kC = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[369])))
	cW = Fn11852(m, b+368, b+608, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[370]))) = cW
	if cW == 0 {
		goto a
	}
	a3 = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[104])))
	kG = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[372])))
	kH = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[369])))
	cX = Fn11852(m, b+364, b+608, kF, kG, kH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[373]))) = cX
	if cX == 0 {
		goto a
	}
	a4 = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[104])))
	kL = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[375])))
	kM = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[369])))
	cY = Fn11852(m, b+360, b+608, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[376]))) = cY
	if cY == 0 {
		goto a
	}
	a5 = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[104])))
	kQ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[378])))
	kR = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[379])))
	cZ = Fn11852(m, b+356, b+608, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[380]))) = cZ
	if cZ == 0 {
		goto a
	}
	aj = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[104])))
	kW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[382])))
	kX = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[383])))
	c0 = Fn11852(m, b+352, b+608, kV, kW, kX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[384]))) = c0
	if c0 == 0 {
		goto a
	}
	a6 = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[104])))
	k1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[245])))
	k2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[386])))
	c1 = Fn11852(m, b+348, b+608, k0, k1, k2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[387]))) = c1
	if c1 == 0 {
		goto a
	}
	ak = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = k3
	k4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[104])))
	k7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[389])))
	k8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[390])))
	c2 = Fn11852(m, b+344, b+608, k6, k7, k8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[391]))) = c2
	if c2 == 0 {
		goto a
	}
	a7 = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[104])))
	lc = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[393])))
	ld = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[394])))
	c3 = Fn11852(m, b+340, b+608, lb, lc, ld, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[395]))) = c3
	if c3 == 0 {
		goto a
	}
	K = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = lf
	tF = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+616)) = tF
	lg = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[104])))
	li = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
	lj = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[397])))
	c4 = Fn11852(m, b+336, b+608, lh, li, lj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[398]))) = c4
	if c4 == 0 {
		goto a
	}
	a8 = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[104])))
	ln = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[400])))
	lo = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[401])))
	c5 = Fn11852(m, b+332, b+608, lm, ln, lo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[402]))) = c5
	if c5 == 0 {
		goto a
	}
	al = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[403])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[104])))
	lt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[406])))
	lu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[407])))
	c6 = Fn11852(m, b+328, b+608, ls, lt, lu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[408]))) = c6
	if c6 == 0 {
		goto a
	}
	am = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lv
	lw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104])))
	lz = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[410])))
	lA = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[411])))
	c7 = Fn11852(m, b+324, b+608, ly, lz, lA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[412]))) = c7
	if c7 == 0 {
		goto a
	}
	an = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lB
	lC = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[104])))
	lF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[414])))
	lG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[415])))
	c8 = Fn11852(m, b+320, b+608, lE, lF, lG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[416]))) = c8
	if c8 == 0 {
		goto a
	}
	a9 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lH
	lI = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[417])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[104])))
	lK = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[418])))
	lL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[419])))
	c9 = Fn11852(m, b+316, b+608, lJ, lK, lL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[420]))) = c9
	if c9 == 0 {
		goto a
	}
	ba = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lM
	lN = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[421])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[104])))
	lP = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[422])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[423])))
	da = Fn11852(m, b+312, b+608, lO, lP, lQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[424]))) = da
	if da == 0 {
		goto a
	}
	ao = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lR
	bR = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = bR
	lS = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = lS
	lT = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[104])))
	lU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[426])))
	lV = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[427])))
	db = Fn11852(m, b+308, b+608, lT, lU, lV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[428]))) = db
	if db == 0 {
		goto a
	}
	bb = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = lX
	lY = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[104])))
	lZ = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[430])))
	l0 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[431])))
	dc = Fn11852(m, b+304, b+608, lY, lZ, l0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[432]))) = dc
	if dc == 0 {
		goto a
	}
	bc = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[433])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = l2
	l3 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[104])))
	l4 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[434])))
	l5 = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[435])))
	dd = Fn11852(m, b+300, b+608, l3, l4, l5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[436]))) = dd
	if dd == 0 {
		goto a
	}
	bd = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = l7
	l8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[104])))
	l9 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[438])))
	ma = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[419])))
	de = Fn11852(m, b+296, b+608, l8, l9, ma, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[439]))) = de
	if de == 0 {
		goto a
	}
	be = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[440])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[104])))
	me = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[441])))
	mf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[442])))
	df = Fn11852(m, b+292, b+608, md, me, mf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[443]))) = df
	if df == 0 {
		goto a
	}
	x = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = mh
	mi = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[446])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[104])))
	mm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[447])))
	mn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[448])))
	dg = Fn11852(m, b+288, b+608, ml, mm, mn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[449]))) = dg
	if dg == 0 {
		goto a
	}
	y = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ms
	mt = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[104])))
	mu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[453])))
	mv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[454])))
	dh = Fn11852(m, b+284, b+608, mt, mu, mv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[455]))) = dh
	if dh == 0 {
		goto a
	}
	z = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = my
	mz = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[104])))
	mC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[459])))
	mD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[460])))
	di = Fn11852(m, b+280, b+608, mB, mC, mD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[461]))) = di
	if di == 0 {
		goto a
	}
	ap = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[104])))
	mI = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[463])))
	mJ = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[464])))
	dj = Fn11852(m, b+276, b+608, mH, mI, mJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[465]))) = dj
	if dj == 0 {
		goto a
	}
	aq = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[104])))
	mO = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[468])))
	mP = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[469])))
	dk = Fn11852(m, b+272, b+608, mN, mO, mP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[470]))) = dk
	if dk == 0 {
		goto a
	}
	ar = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = mR
	tG = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = base.I64_rotl(tG, int64(32))
	mS = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[104])))
	mT = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[473])))
	mU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[474])))
	dl = Fn11852(m, b+268, b+608, mS, mT, mU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[475]))) = dl
	if dl == 0 {
		goto a
	}
	bf = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = mW
	mX = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[104])))
	mY = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[477])))
	mZ = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[478])))
	dm = Fn11852(m, b+264, b+608, mX, mY, mZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[479]))) = dm
	if dm == 0 {
		goto a
	}
	bg = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[104])))
	m3 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[418])))
	m4 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[481])))
	dn = Fn11852(m, b+260, b+608, m2, m3, m4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[482]))) = dn
	if dn == 0 {
		goto a
	}
	as = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = m5
	bS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = bS
	m6 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[104])))
	m8 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[426])))
	m9 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[484])))
	do = Fn11852(m, b+256, b+608, m7, m8, m9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[485]))) = do
	if do == 0 {
		goto a
	}
	bh = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = na
	nb = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[104])))
	nd = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[430])))
	ne = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[487])))
	dp = Fn11852(m, b+252, b+608, nc, nd, ne, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[488]))) = dp
	if dp == 0 {
		goto a
	}
	bi = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nf
	ng = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[489])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ng
	nh = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[104])))
	ni = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[400])))
	nj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[481])))
	dq = Fn11852(m, b+248, b+608, nh, ni, nj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[490]))) = dq
	if dq == 0 {
		goto a
	}
	bj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[491])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[104])))
	nn = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[434])))
	no = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[481])))
	dr = Fn11852(m, b+244, b+608, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[492]))) = dr
	if dr == 0 {
		goto a
	}
	bk = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[493])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[104])))
	ns = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[438])))
	nt = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[494])))
	ds = Fn11852(m, b+240, b+608, nr, ns, nt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[495]))) = ds
	if ds == 0 {
		goto a
	}
	bl = m.G1
	nu = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nu
	nv = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[104])))
	nx = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[422])))
	ny = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[494])))
	dt = Fn11852(m, b+236, b+608, nw, nx, ny, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[497]))) = dt
	if dt == 0 {
		goto a
	}
	bm = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nz
	nA = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[104])))
	nC = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[499])))
	nD = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[500])))
	du = Fn11852(m, b+232, b+608, nB, nC, nD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[501]))) = du
	if du == 0 {
		goto a
	}
	A = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = nF
	nG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = nG
	nH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[503])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[104])))
	nK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[473])))
	nL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[504])))
	dv = Fn11852(m, b+228, b+608, nJ, nK, nL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[505]))) = dv
	if dv == 0 {
		goto a
	}
	bn = m.G1
	nM = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nM
	nN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[104])))
	nP = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[364])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[507])))
	dw = Fn11852(m, b+224, b+608, nO, nP, nQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[508]))) = dw
	if dw == 0 {
		goto a
	}
	bo = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nR
	nS = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[509])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = nS
	nT = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[104])))
	nU = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[307])))
	nV = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[510])))
	dx = Fn11852(m, b+220, b+608, nT, nU, nV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[511]))) = dx
	if dx == 0 {
		goto a
	}
	L = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = nW
	nX = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = nY
	nZ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = nZ
	n0 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[104])))
	n1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[288])))
	n2 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[514])))
	dy = Fn11852(m, b+216, b+608, n0, n1, n2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[515]))) = dy
	if dy == 0 {
		goto a
	}
	N = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = n4
	n5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = n5
	n6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[517])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = n6
	n7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[104])))
	n8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[292])))
	n9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[518])))
	dz = Fn11852(m, b+212, b+608, n7, n8, n9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[519]))) = dz
	if dz == 0 {
		goto a
	}
	bp = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = oa
	ob = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[520])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ob
	oc = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[104])))
	od = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[311])))
	oe = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[521])))
	dA = Fn11852(m, b+208, b+608, oc, od, oe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[522]))) = dA
	if dA == 0 {
		goto a
	}
	bq = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = of
	og = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[523])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = og
	oh = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[104])))
	oi = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[102])))
	oj = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[524])))
	dB = Fn11852(m, b+204, b+608, oh, oi, oj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[525]))) = dB
	if dB == 0 {
		goto a
	}
	br = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ok
	ol = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[526])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ol
	om = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[104])))
	on = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[368])))
	oo = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[527])))
	dC = Fn11852(m, b+200, b+608, om, on, oo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[528]))) = dC
	if dC == 0 {
		goto a
	}
	bs = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = op
	oq = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[529])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[104])))
	os = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[372])))
	ot = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[527])))
	dD = Fn11852(m, b+196, b+608, or, os, ot, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[530]))) = dD
	if dD == 0 {
		goto a
	}
	bt = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ou
	ov = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[531])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ov
	ow = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[104])))
	ox = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[375])))
	oy = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[527])))
	dE = Fn11852(m, b+192, b+608, ow, ox, oy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[532]))) = dE
	if dE == 0 {
		goto a
	}
	bu = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = oz
	oA = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[533])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[104])))
	oC = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[434])))
	oD = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[534])))
	dF = Fn11852(m, b+188, b+608, oB, oC, oD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[535]))) = dF
	if dF == 0 {
		goto a
	}
	l = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = oE
	oF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = oF
	oG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = oG
	oH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = oH
	oI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = oJ
	oK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[536])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oK
	oL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	oM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[473])))
	oN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[537])))
	dG = Fn11852(m, b+184, b+608, oL, oM, oN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[538]))) = dG
	if dG == 0 {
		goto a
	}
	bv = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = oO
	oP = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[539])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = oP
	oQ = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[104])))
	oR = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[430])))
	oS = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[540])))
	dH = Fn11852(m, b+180, b+608, oQ, oR, oS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[541]))) = dH
	if dH == 0 {
		goto a
	}
	B = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = oT
	oU = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = oV
	oW = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[445])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = oW
	oX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[542])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = oX
	oY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[104])))
	oZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[447])))
	o0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[543])))
	dI = Fn11852(m, b+176, b+608, oY, oZ, o0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[544]))) = dI
	if dI == 0 {
		goto a
	}
	d = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = o1
	o2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = o2
	o3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = o3
	o4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[546])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = o4
	o5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[547])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = o5
	o6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[548])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = o6
	o7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = o7
	o8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[550])))
	*(*int32)(unsafe.Add(a, uint32(b)+644)) = pa
	pb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[551])))
	*(*int32)(unsafe.Add(a, uint32(b)+648)) = pb
	pc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[552])))
	*(*int32)(unsafe.Add(a, uint32(b)+652)) = pc
	tH = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[553])))
	*(*int64)(unsafe.Add(a, uint32(b)+656)) = tH
	pd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+664)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[554])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104])))
	pg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[453])))
	ph = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[555])))
	dJ = Fn11852(m, b+172, b+608, pf, pg, ph, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[556]))) = dJ
	if dJ == 0 {
		goto a
	}
	O = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = pi
	pj = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[557])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = pj
	pk = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = pk
	pl = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[558])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pl
	pm = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[104])))
	pn = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[559])))
	po = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[560])))
	dK = Fn11852(m, b+168, b+608, pm, pn, po, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[561]))) = dK
	if dK == 0 {
		goto a
	}
	f = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = pp
	pq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = pq
	pr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[563])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = pr
	ps = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[564])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = ps
	pt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = pt
	pu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[566])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = pu
	pv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+632)) = pv
	pw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+636)) = pw
	px = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[569])))
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = px
	py = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[570])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	pA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[571])))
	pB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[572])))
	dL = Fn11852(m, b+164, b+608, pz, pA, pB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[573]))) = dL
	if dL == 0 {
		goto a
	}
	s = m.G1
	pC = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = pC
	pD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = pD
	pE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = pE
	pF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[562])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = pF
	pG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = pG
	pH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[575])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = pH
	pI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[104])))
	pJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[463])))
	pK = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[576])))
	dM = Fn11852(m, b+160, b+608, pI, pJ, pK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[577]))) = dM
	if dM == 0 {
		goto a
	}
	n = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = pL
	pM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = pM
	pN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = pN
	pO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[574])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = pO
	pP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = pP
	pQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = pQ
	pR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[578])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = pR
	pS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	pT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[441])))
	pU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[579])))
	dN = Fn11852(m, b+156, b+608, pS, pT, pU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[580]))) = dN
	if dN == 0 {
		goto a
	}
	at = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[582])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = pX
	pY = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[104])))
	pZ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[468])))
	p0 = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[583])))
	dO = Fn11852(m, b+152, b+608, pY, pZ, p0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[584]))) = dO
	if dO == 0 {
		goto a
	}
	C = m.G1
	p1 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = p1
	p2 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = p2
	p3 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[585])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = p3
	p4 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[586])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = p4
	p5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[587])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[104])))
	p7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[588])))
	p8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[589])))
	dP = Fn11852(m, b+148, b+608, p6, p7, p8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[590]))) = dP
	if dP == 0 {
		goto a
	}
	au = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = p9
	qa = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[591])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = qa
	tI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[472])))
	*(*int64)(unsafe.Add(a, uint32(b)+612)) = base.I64_rotl(tI, int64(32))
	qb = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[104])))
	qc = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[473])))
	qd = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[592])))
	dQ = Fn11852(m, b+144, b+608, qb, qc, qd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[593]))) = dQ
	if dQ == 0 {
		goto a
	}
	D = m.G1
	qe = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qe
	qf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = qf
	qg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = qg
	qh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[597])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = qi
	qj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[104])))
	qk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[441])))
	ql = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[598])))
	dR = Fn11852(m, b+140, b+608, qj, qk, ql, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[599]))) = dR
	if dR == 0 {
		goto a
	}
	o = m.G1
	qm = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qm
	qn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = qn
	qo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[595])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = qo
	qp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[596])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = qp
	qq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = qq
	qr = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[581])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = qr
	qs = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[600])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = qs
	qt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	qu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[468])))
	qv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[601])))
	dS = Fn11852(m, b+136, b+608, qt, qu, qv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[602]))) = dS
	if dS == 0 {
		goto a
	}
	P = m.G1
	qw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qw
	qx = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = qx
	qy = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[603])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = qy
	qz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[604])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qz
	qA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[104])))
	qB = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[605])))
	qC = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[606])))
	dT = Fn11852(m, b+132, b+608, qA, qB, qC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[607]))) = dT
	if dT == 0 {
		goto a
	}
	Q = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qD
	qE = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = qE
	qF = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[608])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[104])))
	qI = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[307])))
	qJ = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[609])))
	dU = Fn11852(m, b+128, b+608, qH, qI, qJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[610]))) = dU
	if dU == 0 {
		goto a
	}
	bw = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qK
	qL = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[611])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = qL
	qM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[104])))
	qN = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[311])))
	qO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[612])))
	dV = Fn11852(m, b+124, b+608, qM, qN, qO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[613]))) = dV
	if dV == 0 {
		goto a
	}
	R = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qP
	qQ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = qQ
	qR = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = qR
	qS = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[614])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = qS
	qT = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[104])))
	qU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[288])))
	qV = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[615])))
	dW = Fn11852(m, b+120, b+608, qT, qU, qV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[616]))) = dW
	if dW == 0 {
		goto a
	}
	bx = m.G1
	qW = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = qW
	qX = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[617])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qX
	qY = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[104])))
	qZ = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[280])))
	q0 = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[618])))
	dX = Fn11852(m, b+116, b+608, qY, qZ, q0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[619]))) = dX
	if dX == 0 {
		goto a
	}
	by = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = q1
	q2 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[620])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q2
	q3 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[104])))
	q4 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[586])))
	q5 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[621])))
	dY = Fn11852(m, b+112, b+608, q3, q4, q5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[622]))) = dY
	if dY == 0 {
		goto a
	}
	bz = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = q6
	q7 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[623])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q7
	q8 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[104])))
	q9 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[477])))
	ra = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[478])))
	dZ = Fn11852(m, b+108, b+608, q8, q9, ra, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[624]))) = dZ
	if dZ == 0 {
		goto a
	}
	av = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rb
	rc = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rc
	rd = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[625])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = rd
	re = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[104])))
	rf = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[400])))
	rg = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[626])))
	d0 = Fn11852(m, b+104, b+608, re, rf, rg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[627]))) = d0
	if d0 == 0 {
		goto a
	}
	S = m.G1
	rh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rh
	ri = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ri
	d1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = d1
	rj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[628])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rj
	rk = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[104])))
	rl = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[418])))
	rm = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[629])))
	d2 = Fn11852(m, b+100, b+608, rk, rl, rm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[630]))) = d2
	if d2 == 0 {
		goto a
	}
	aw = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rn
	ro = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[631])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = rp
	rq = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[104])))
	rr = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[422])))
	rs = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[632])))
	d3 = Fn11852(m, b+96, b+608, rq, rr, rs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[633]))) = d3
	if d3 == 0 {
		goto a
	}
	bA = m.G1
	rt = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rt
	ru = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[634])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ru
	rv = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[104])))
	rw = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[635])))
	rx = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[636])))
	d4 = Fn11852(m, b+92, b+608, rv, rw, rx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[637]))) = d4
	if d4 == 0 {
		goto a
	}
	T = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = ry
	rz = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rz
	bT = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = bT
	rA = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[638])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = rA
	rB = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[104])))
	rC = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[426])))
	rD = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[639])))
	d5 = Fn11852(m, b+88, b+608, rB, rC, rD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[640]))) = d5
	if d5 == 0 {
		goto a
	}
	ax = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rE
	rF = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rF
	rG = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[641])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = rG
	rH = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[104])))
	rI = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[430])))
	rJ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[642])))
	d6 = Fn11852(m, b+84, b+608, rH, rI, rJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[643]))) = d6
	if d6 == 0 {
		goto a
	}
	ay = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rK
	rL = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rL
	rM = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[644])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = rM
	rN = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[104])))
	rO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[434])))
	rP = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[645])))
	d7 = Fn11852(m, b+80, b+608, rN, rO, rP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[646]))) = d7
	if d7 == 0 {
		goto a
	}
	az = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rQ
	rR = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[594])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = rR
	rS = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[647])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = rS
	rT = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[104])))
	rU = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[438])))
	rV = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[645])))
	d8 = Fn11852(m, b+76, b+608, rT, rU, rV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[648]))) = d8
	if d8 == 0 {
		goto a
	}
	bB = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = rW
	rX = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[649])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rX
	rY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[104])))
	rZ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[594])))
	r0 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[650])))
	d9 = Fn11852(m, b+72, b+608, rY, rZ, r0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[651]))) = d9
	if d9 == 0 {
		goto a
	}
	bC = m.G1
	r1 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = r1
	r2 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[652])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[104])))
	r4 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[653])))
	r5 = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[654])))
	ea = Fn11852(m, b+68, b+608, r3, r4, r5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[655]))) = ea
	if ea == 0 {
		goto a
	}
	bD = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = r6
	r7 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[656])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[104])))
	r9 = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[657])))
	sa = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[658])))
	eb = Fn11852(m, b+64, b+608, r8, r9, sa, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[659]))) = eb
	if eb == 0 {
		goto a
	}
	E = m.G1
	sb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sb
	sc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = sc
	sd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = sd
	se = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = se
	sf = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[660])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = sf
	sg = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
	sh = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[473])))
	si = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[504])))
	ec = Fn11852(m, b+60, b+608, sg, sh, si, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[661]))) = ec
	if ec == 0 {
		goto a
	}
	bE = m.G1
	sj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sj
	sk = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[662])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sk
	sl = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[104])))
	sm = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[364])))
	sn = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[507])))
	ed = Fn11852(m, b+56, b+608, sl, sm, sn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[663]))) = ed
	if ed == 0 {
		goto a
	}
	bF = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = so
	sp = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[664])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[104])))
	sr = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[307])))
	ss = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[665])))
	ee = Fn11852(m, b+52, b+608, sq, sr, ss, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[666]))) = ee
	if ee == 0 {
		goto a
	}
	U = m.G1
	st = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = st
	su = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = su
	sv = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[512])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = sv
	sw = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[667])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[104])))
	sy = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[288])))
	sz = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[514])))
	ef = Fn11852(m, b+48, b+608, sx, sy, sz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[668]))) = ef
	if ef == 0 {
		goto a
	}
	V = m.G1
	sA = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sA
	sB = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = sB
	sC = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[516])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = sC
	sD = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[669])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = sD
	sE = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[104])))
	sF = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[292])))
	sG = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[518])))
	eg = Fn11852(m, b+44, b+608, sE, sF, sG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[670]))) = eg
	if eg == 0 {
		goto a
	}
	bG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sH
	sI = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[671])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sI
	sJ = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[104])))
	sK = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[311])))
	sL = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[521])))
	eh = Fn11852(m, b+40, b+608, sJ, sK, sL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[672]))) = eh
	if eh == 0 {
		goto a
	}
	bH = m.G1
	sM = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sM
	sN = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[673])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = sN
	sO = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[104])))
	sP = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[102])))
	sQ = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[524])))
	ei = Fn11852(m, b+36, b+608, sO, sP, sQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[674]))) = ei
	if ei == 0 {
		goto a
	}
	bI = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sR
	sS = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[675])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = sS
	sT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[104])))
	sU = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[368])))
	sV = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[527])))
	ej = Fn11852(m, b+32, b+608, sT, sU, sV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[676]))) = ej
	if ej == 0 {
		goto a
	}
	bJ = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = sW
	sX = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[677])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = sX
	sY = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[104])))
	sZ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[372])))
	s0 = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[527])))
	ek = Fn11852(m, b+28, b+608, sY, sZ, s0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[678]))) = ek
	if ek == 0 {
		goto a
	}
	bK = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = s1
	s2 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[679])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s2
	s3 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[104])))
	s4 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[375])))
	s5 = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[527])))
	el = Fn11852(m, b+24, b+608, s3, s4, s5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[680]))) = el
	if el == 0 {
		goto a
	}
	bL = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = s6
	s7 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[681])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s7
	s8 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[104])))
	s9 = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[434])))
	ta = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[534])))
	em = Fn11852(m, b+20, b+608, s8, s9, ta, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[682]))) = em
	if em == 0 {
		goto a
	}
	bM = m.G1
	tb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = tb
	tc = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[683])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = tc
	td = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[104])))
	te = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[438])))
	tf = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[684])))
	en = Fn11852(m, b+16, b+608, td, te, tf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[685]))) = en
	if en == 0 {
		goto a
	}
	p = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = tg
	th = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = th
	ti = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+616)) = ti
	tj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+620)) = tj
	tk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[502])))
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = tk
	tl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+628)) = tl
	tm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[686])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = tm
	tn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	to = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[473])))
	tp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[687])))
	eo = Fn11852(m, b+12, b+608, tn, to, tp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[688]))) = eo
	if eo == 0 {
		goto a
	}
	bN = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[689])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = tr
	ts = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[104])))
	tt = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[635])))
	tu = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[690])))
	ep = Fn11852(m, b+8, b+608, ts, tt, tu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[691]))) = ep
	if ep == 0 {
		goto a
	}
	aA = m.G1
	tv = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[692])))
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = tv
	tw = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[693])))
	*(*int32)(unsafe.Add(a, uint32(b)+612)) = tw
	tx = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[694])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tx
	ty = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[104])))
	tz = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[695])))
	tA = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[696])))
	eq = Fn11852(m, b+4, b+608, ty, tz, tA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[697]))) = eq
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
