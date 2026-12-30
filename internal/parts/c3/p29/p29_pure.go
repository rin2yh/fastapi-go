//go:build !arm64 && !amd64

package p29

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p28"
	"unsafe"
)

func Fn3710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dP, nQ, b, fo, nR, dQ, nS, bG, fp, fq, nT, nU, nV, fr, dR, fs int32
	var aF, nW, ft, nX, fu, nY, nZ, C, fv, fw, fx, n0, n1, cK, dS, fy int32
	var fz, fA, fB, a6, bH, fC, fD, n2, n3, fE, bI, fF, fG, fH, fI, D int32
	var fJ, fK, fL, fM, n4, dT, n5, bJ, fN, fO, n6, n7, n8, fP, Y, n9 int32
	var fQ, oa, fR, ob, oc, o, dU, fS, fT, fU, od, oe, E, fV, dV, fW int32
	var fX, fY, dW, of, og, oh, oi, fZ, f0, f1, f2, f3, f4, f5, f6, oj int32
	var dX, ok, bK, f7, f8, ol, om, on, f9, dY, am, oo, op, cL, cM, ga int32
	var gb, gc, gd, bL, ge, a7, gf, gg, F, gh, gi, gj, gk, gl, gm, aG int32
	var oq, or, os, ot, gn, gp, gq, gr, gs, gt, gu, ou, dZ, ov, bM, gv int32
	var gw, ow, ox, oy, gx, d0, aH, oz, gy, oA, gz, oB, oC, w, gA, gB int32
	var gC, oD, oE, G, gD, d1, gE, gF, gG, oF, oG, oH, oI, gH, gI, gJ int32
	var gK, gL, gM, oJ, d2, oK, bN, gN, gO, oL, oM, oN, gP, d3, gQ, oO int32
	var d4, oP, bO, gR, gS, oQ, oR, oS, gT, Z, oT, gU, oU, gV, oV, oW int32
	var a8, bP, gW, gX, gY, gZ, oX, d5, oY, bQ, g0, g1, oZ, o0, o1, g2 int32
	var aa, o2, o3, d6, d7, g3, g4, g5, g6, bR, a9, g7, g8, g9, bS, ha int32
	var hb, hc, hd, bT, o4, o5, he, ab, hf, hg, hh, hi, d8, hj, hk, d9 int32
	var hl, hm, hn, ho, o6, ea, o7, bU, hp, hq, o8, o9, pa, hr, ac, pb int32
	var hs, pc, ht, pd, pe, p, eb, ba, hu, hv, hw, pf, pg, H, hx, ec int32
	var hy, hz, hA, ed, ph, pi, pj, pk, hB, hC, hD, hE, hF, cN, hG, pl int32
	var pm, ad, cO, pn, ee, po, hH, pp, pq, pr, ps, bb, pt, pu, cP, cQ int32
	var hI, hJ, hK, hL, hM, bV, ef, hN, hO, bc, hP, hQ, hR, hS, eg, cR int32
	var hT, hU, h, x, bW, pv, eh, aI, pw, hV, ei, hW, ej, hX, px, aJ int32
	var I, J, hY, hZ, py, ek, pz, bX, h0, h1, pA, pB, pC, h2, y, pD int32
	var h3, pE, h4, pF, pG, K, h5, h6, pH, pI, bd, be, h7, h8, el, em int32
	var h9, ia, an, aK, cS, cT, ib, bY, ic, id, ie, ig, ih, ii, ij, ik int32
	var il, im, in, io, bZ, ip, iq, cU, ir, is, it, iu, cV, iv, iw, ao int32
	var cW, ix, iy, iz, iA, pJ, cX, aL, ap, pK, iB, pL, pM, pN, pO, pP int32
	var en, iC, eo, iD, pQ, iE, ep, iF, pR, pS, eq, cY, pT, er, pU, b0 int32
	var iG, iH, pV, pW, pX, iI, ae, pY, iJ, pZ, iK, p0, p1, z, es, iL int32
	var iM, iN, p2, p3, b1, L, iO, et, iP, iQ, iR, p4, p5, p6, p7, iS int32
	var iT, iU, iV, iW, p8, p9, e, eu, qa, iX, qb, iY, qc, qd, af, iZ int32
	var i0, qe, qf, b2, b3, i1, i2, ev, ew, i3, i4, aM, b4, cZ, c0, aN int32
	var i5, i6, c1, ex, qg, qh, aq, qi, i7, qj, i8, qk, ql, ag, i9, ja int32
	var qm, qn, b5, b6, jb, jc, ey, ez, jd, je, aO, b7, c2, c3, c4, jf int32
	var jg, c5, jh, ji, eA, qo, qp, ar, qq, jj, qr, jk, qs, qt, ah, c6 int32
	var jl, jm, qu, qv, b8, b9, jn, jo, eB, eC, jp, jq, aP, ca, c7, c8 int32
	var c9, jr, js, jt, ju, da, qw, jv, qx, jw, qy, qz, A, jx, jy, jz int32
	var qA, qB, eD, N, jA, eE, jB, jC, jD, qC, qD, qE, qF, jE, jF, jG int32
	var jH, jI, eF, qG, qH, as, qI, qJ, cb, cc, jJ, jK, eG, eH, jL, jM int32
	var aQ, cd, db, dc, O, jN, jO, bf, qK, qL, qM, qN, jP, jQ, jR, jS int32
	var jT, bg, qO, qP, P, qQ, dd, qR, qS, qT, jU, at, qU, de, qV, qW int32
	var qX, jV, au, eI, qY, qZ, q0, jW, q1, q2, jX, jY, jZ, j0, j1, ce int32
	var j2, j3, j4, j5, q3, q4, cf, cg, j6, j7, eJ, eK, j8, j9, aR, ch int32
	var df, dg, ci, ka, kb, kc, kd, bh, ke, kf, kg, eL, q5, q6, av, q7 int32
	var q8, cj, ck, kh, ki, eM, eN, kj, kk, aS, cl, dh, di, Q, kl, km int32
	var ai, q9, ra, rb, rc, kn, ko, kp, kq, kr, R, rd, re, aw, rf, ks int32
	var rg, kt, rh, ri, B, ku, kv, rj, rk, ax, rl, kw, rm, kx, rn, ro int32
	var bi, ky, kz, rp, rq, cm, cn, kA, kB, eO, eP, kC, kD, dj, aT, co int32
	var dk, S, kE, kF, kG, kH, eQ, rr, rs, rt, ru, kI, kJ, kK, rv, rw int32
	var cp, cq, kL, kM, eR, eS, kN, kO, dl, aU, cr, dm, dn, kP, kQ, eT int32
	var kR, kS, kT, eU, rx, ry, ay, rz, kU, rA, kV, rB, rC, aj, kW, kX int32
	var rD, rE, cs, ct, kY, kZ, eV, eW, k0, k1, aV, cu, do, dp, dq, k2 int32
	var k3, k4, k5, k6, k7, k8, k9, rF, rG, az, rH, la, rI, lb, rJ, rK int32
	var ak, lc, ld, rL, rM, cv, cw, le, lf, eX, eY, lg, lh, aW, cx, dr int32
	var ds, T, li, lj, eZ, rN, rO, rP, rQ, lk, ll, dt, lm, ln, lo, e0 int32
	var rR, rS, aA, rT, lp, rU, lq, rV, rW, aX, lr, ls, lt, rX, rY, lu int32
	var lv, lw, rZ, du, dv, r0, r1, r2, lx, U, r3, dw, r4, r5, r6, ly int32
	var aB, e1, r7, r8, r9, lz, cy, sa, sb, lA, lB, lC, lD, lE, cz, lF int32
	var lG, lH, lI, e2, sc, sd, cA, lJ, lK, bj, lL, lM, lN, lO, se, sf int32
	var aC, sg, sh, e3, e4, lP, lQ, lR, lS, bk, lT, dx, lU, si, sj, aY int32
	var lV, dy, lW, lX, lY, lZ, l3, l4, l5, dz, l6, l7, l8, sk, sl, aD int32
	var sm, sn, cB, cC, l9, ma, e5, e6, mb, mc, aZ, cD, dA, dB, dC, md int32
	var me, mf, mg, mh, e7, e8, a0, so, e9, sp, sq, bl, mi, mj, mk, ml int32
	var bm, bn, bo, dD, fa, mm, fb, fc, dE, fd, mn, mo, mp, dF, dG, mq int32
	var mr, ms, mt, mu, fe, mv, mw, ff, fg, fh, mx, my, mz, mA, mB, mC int32
	var mD, mE, c, d, mF, i, j, k, l, mG, mH, mI, mJ, mK, mL, bp int32
	var bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, mM, dH int32
	var mN, mO, mP, mQ, mR, mS, a1, a2, bE, a3, sr, mT, ss, mU, st, su int32
	var V, mV, mW, mX, sv, sw, dI, fi, mY, mZ, m0, m1, bF, cE, m2, m3 int32
	var m4, cF, m5, m6, m7, m8, fj, m9, na, nb, nc, nd, ne, nf, a4, ng int32
	var nh, cG, f, g, cH, ni, nj, nk, nl, nm, nn, no, np, nq, a5, n int32
	var q, r, al, W, X, s, t, u, v, dJ, nr, ns, nt, nu, dK, nv int32
	var nw, dL, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, nJ, fk int32
	var nK, nL, fl, nM, sx, dM, dN, fm, fn, dO, nN, cI, cJ, aE, nO, nP int32
	dP = 0
	nQ = m.G0
	b = nQ - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dP
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dP
	fo = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[0])))
	dQ = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[1])))
	nS = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	bG = m.Env.X_PyDict_GetItem_KnownHash(m, nR, dQ, nS)
	a = m.M
	if bG == dP {
		goto b8
	}
	fp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fp {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fp + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	aF = bG
ca:
	nW = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[2])))
	nX = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(nX)+72))
	if fu == 0 {
		goto cb
	}
	nY = m.T0[fu].(func(*base.Module, int32, int32) int32)(m, aF, ft)
	a = m.M
	C = nY
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	fv = 913
	if C != 0 {
		goto cd
	}
	np = 0
	nq = fv
ce:
	a5 = 0
	n = b
	q = a5
	r = np
	al = nq
	W = a5
	X = a5
	s = a5
	t = a5
	u = a5
	v = a5
d:
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if dJ == 0 {
		goto p
	}
	nr = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nr {
		goto p
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ns
	if ns != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	nt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < nt {
		goto q
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = nu
	if nu != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	dK = *(*int32)(unsafe.Add(a, uint32(n)+40))
	if dK == 0 {
		goto r
	}
	nv = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < nv {
		goto r
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nw
	if nw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
r:
	dL = *(*int32)(unsafe.Add(a, uint32(n)+36))
	if dL == 0 {
		goto s
	}
	nx = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nx {
		goto s
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = ny
	if ny != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
s:
	if s == 0 {
		goto t
	}
	nz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nz {
		goto t
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nA
	if nA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if v == 0 {
		goto u
	}
	nB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < nB {
		goto u
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = nC
	if nC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if u == 0 {
		goto v
	}
	nD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < nD {
		goto v
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = nE
	if nE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if t == 0 {
		goto w
	}
	nF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nF {
		goto w
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = nG
	if nG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if r == 0 {
		goto x
	}
	nH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nH {
		goto x
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nI
	if nI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	nJ = m.G1
	Fn3477(m, nJ+41243, al, nJ+1979)
	a = m.M
	fk = 0
	if W == fk {
		cI = n
		cJ = fk
		aE = X
		goto k
	}
	nK = n
	nL = fk
	fl = W
	nM = X
cf:
	sx = *(*int32)(unsafe.Add(a, uint32(fl)))
	dM = nK
	dN = nL
	fm = sx
	fn = fl
	dO = nM
cg:
	if 1073741823 < fm {
		cI = dM
		cJ = dN
		aE = dO
		goto k
	}
	nN = fm + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = nN
	if nN != 0 {
		cI = dM
		cJ = dN
		aE = dO
		goto k
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
	cI = dM
	cJ = dN
	aE = dO
k:
	if aE == 0 {
		goto y
	}
	nO = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < nO {
		goto y
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = nP
	if nP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
y:
	m.G0 = cI + 48
	return cJ
b8:
	fq = m.Env.PyErr_Occurred(m)
	a = m.M
	if fq == 0 {
		goto ak
	}
	nT = m.G15
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_GivenExceptionMatches(m, fq, nU)
	a = m.M
	if nV != 0 {
		goto ch
	}
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fr
	fs = fr
ci:
	np = fs
	nq = 913
	goto ce
ak:
	dR = Fn3501(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dR
	if dR != 0 {
		aF = dR
		goto ca
	}
	fs = 0
	goto ci
ch:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ak
cb:
	nZ = m.Env.PyObject_GetAttr(m, aF, ft)
	a = m.M
	C = nZ
	goto cc
cd:
	fw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fw {
		goto al
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fx
	if fx != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	n0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n1 = m.G28
	if n0 == n1 {
		goto cj
	}
	a6 = 0
	bH = C
	fC = b + 16 | 4
	fD = -2147483645
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	n2 = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n3
	fE = 0
	bI = Fn3502(m, bH, fC, fD, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	if a6 == fE {
		goto z
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fF {
		goto z
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fG
	if fG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
z:
	fH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < fH {
		goto am
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = fI
	if fI != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
am:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D
	if bI == D {
		n = b
		q = D
		r = D
		al = fv
		W = D
		X = D
		s = D
		t = D
		u = D
		v = D
		goto d
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fJ {
		goto an
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fK
	if fK != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	fL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < fL {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = fL + 1
cl:
	fM = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[0])))
	dT = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[4])))
	n5 = *(*int32)(unsafe.Add(a, uint32(dT)+12))
	bJ = m.Env.X_PyDict_GetItem_KnownHash(m, n4, dT, n5)
	a = m.M
	if bJ == 0 {
		goto cm
	}
	fN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fN {
		Y = bJ
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fN + 1
	Y = bJ
ao:
	n9 = m.G1
	fQ = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[5])))
	oa = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(oa)+72))
	if fR == 0 {
		goto cn
	}
	ob = m.T0[fR].(func(*base.Module, int32, int32) int32)(m, Y, fQ)
	a = m.M
	o = ob
co:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	dU = 915
	if o == 0 {
		ng = Y
		nh = dU
		goto ap
	}
	fS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fS {
		goto aq
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fT
	if fT != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	fU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fU {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fU + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	E = m.Env.PyObject_VectorcallMethod(m, oe, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	fV = *(*int32)(unsafe.Add(a, uint32(o)))
	if fV < 1073741824 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
A:
	dW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dW
	if E == dW {
		f = dW
		g = dU
		goto b
	}
	of = m.G11
	if E == of {
		goto ar
	}
	og = m.G12
	if E == og {
		goto ar
	}
	oh = m.G5
	if E != oh {
		goto cr
	}
ar:
	oi = m.G11
	f1 = base.B2i32(E == oi)
cs:
	f2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f2 {
		goto as
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f3
	if f3 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
as:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f4
	if f1 == f4 {
		h = l1
		goto at
	}
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f5
	f6 = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[0])))
	dX = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[7])))
	ok = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, oj, dX, ok)
	a = m.M
	if bK == f5 {
		goto ct
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < f7 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = f7 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK
	am = bK
cv:
	oo = *(*int32)(unsafe.Add(a, uint32(am)+4))
	op = m.G28
	if oo == op {
		goto cw
	}
	bL = am
	ge = b + 20
	a7 = 0
	gf = -2147483646
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a7
	gg = 0
	F = Fn3502(m, bL, ge, gf, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F
	if a7 == gg {
		goto B
	}
	gh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gh {
		goto B
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = gi
	if gi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
B:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < gk {
		goto au
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = gl
	if gl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
au:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gm
	aG = 916
	if F == gm {
		f = gj
		g = aG
		goto b
	}
	oq = m.G11
	if F == oq {
		goto av
	}
	or = m.G12
	if F == or {
		goto av
	}
	os = m.G5
	if F != os {
		goto cy
	}
av:
	ot = m.G11
	gq = base.B2i32(F == ot)
cz:
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gr {
		goto aw
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gs
	if gs != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aw:
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gt
	if gq == gt {
		goto ax
	}
	gu = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[0])))
	dZ = *(*int32)(unsafe.Add(a, uint32(gu)+uint32(_consts[4])))
	ov = *(*int32)(unsafe.Add(a, uint32(dZ)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, ou, dZ, ov)
	a = m.M
	if bM == 0 {
		goto cA
	}
	gv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < gv {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = gv + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bM
	aH = bM
cC:
	oz = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[5])))
	oA = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if gz == 0 {
		goto cD
	}
	oB = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, aH, gy)
	a = m.M
	w = oB
cE:
	if w == 0 {
		a4 = aG
		goto e
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gA {
		goto ay
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gB
	if gB != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	gC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gC {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = gC + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	oD = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	G = m.Env.PyObject_VectorcallMethod(m, oE, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	gD = *(*int32)(unsafe.Add(a, uint32(w)))
	if gD < 1073741824 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
C:
	if G == 0 {
		a4 = aG
		goto e
	}
	oF = m.G11
	if G == oF {
		goto az
	}
	oG = m.G12
	if G == oG {
		goto az
	}
	oH = m.G5
	if G != oH {
		goto cH
	}
az:
	oI = m.G11
	gJ = base.B2i32(G == oI)
cI:
	gK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gK {
		goto aA
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gL
	if gL != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	if gJ != 0 {
		goto ax
	}
	gM = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[0])))
	d2 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[4])))
	oK = *(*int32)(unsafe.Add(a, uint32(d2)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, oJ, d2, oK)
	a = m.M
	if bN == 0 {
		goto cJ
	}
	gN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < gN {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = gN + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bN
	a3 = bN
cL:
	sr = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[9])))
	ss = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	mU = *(*int32)(unsafe.Add(a, uint32(ss)+72))
	if mU == 0 {
		goto cM
	}
	st = m.T0[mU].(func(*base.Module, int32, int32) int32)(m, a3, mT)
	a = m.M
	V = st
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = V
	mV = 919
	if V == 0 {
		a4 = mV
		goto e
	}
	mW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < mW {
		goto aB
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = mX
	if mX != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	sv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	sw = m.G28
	if sv == sw {
		goto cO
	}
	bF = 0
	cE = V
	m2 = b + 20
	m3 = -2147483646
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bF
	m4 = 0
	cF = Fn3502(m, cE, m2, m3, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cF
	if bF == m4 {
		goto D
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < m5 {
		goto D
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = m6
	if m6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
D:
	m7 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < m7 {
		goto aC
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = m8
	if m8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aC:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fj
	if cF == fj {
		f = fj
		g = mV
		goto b
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < m9 {
		goto aD
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = na
	if na != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aD:
	nb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nb
	nc = m.G5
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < nd {
		nf = nc
		goto cQ
	}
	ne = m.G5
	*(*int32)(unsafe.Add(a, uint32(ne))) = nd + 1
	nf = ne
cQ:
	nK = b
	nL = nf
	fl = l1
	nM = nb
	goto cf
cj:
	cK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	fy = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < fy {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = fy + 1
cR:
	fz = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < fz {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = fz + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cK
	fA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fA {
		goto aE
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fB
	if fB != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aE:
	a6 = dS
	bH = cK
	fC = b + 16
	fD = 4
	goto ck
aF:
	n = b
	q = ni
	r = nj
	al = nk
	W = l1
	X = 0
	s = nl
	t = nm
	u = nn
	v = no
	goto d
b:
	cH = 0
	ni = cH
	nj = f
	nk = g
	nl = cH
	nm = cH
	nn = cH
	no = cH
	goto aF
aG:
	f = 0
	g = 915
	goto b
cm:
	fO = m.Env.PyErr_Occurred(m)
	a = m.M
	if fO == 0 {
		goto cT
	}
	n6 = m.G15
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)))
	n8 = m.Env.PyErr_GivenExceptionMatches(m, fO, n7)
	a = m.M
	if n8 == 0 {
		goto aG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cT:
	fP = Fn3501(m, dT)
	a = m.M
	if fP == 0 {
		goto aG
	}
	Y = fP
	goto ao
cn:
	oc = m.Env.PyObject_GetAttr(m, Y, fQ)
	a = m.M
	o = oc
	goto co
ap:
	cG = 0
	ni = ng
	nj = cG
	nk = nh
	nl = cG
	nm = cG
	nn = cG
	no = cG
	goto aF
cq:
	dV = fV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dV
	if dV == 0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fX = dV
cV:
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fY
	if fY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto A
cU:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fW {
		goto A
	}
	fX = fW
	goto cV
cr:
	fZ = 0
	f0 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if f0 < fZ {
		f = fZ
		g = dU
		goto b
	}
	f1 = f0
	goto cs
e:
	f = 0
	g = a4
	goto b
aH:
	f = 0
	g = 924
	goto b
f:
	bE = 0
	n = b
	q = bE
	r = a1
	al = a2
	W = ab
	X = bE
	s = bE
	t = bE
	u = bE
	v = bE
	goto d
aI:
	a1 = 0
	a2 = 926
	goto f
at:
	x = b + 20
	bW = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pv = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	eh = pv
cW:
	aI = *(*int32)(unsafe.Add(a, uint32(eh)))
	if aI == 0 {
		goto cX
	}
	pw = m.G5
	if aI != pw {
		goto cY
	}
cX:
	hV = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	if hV != 0 {
		eh = hV
		goto cW
	}
	ei = 0
	aJ = ei
	I = ei
	J = ei
cZ:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hY
	hZ = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[0])))
	ek = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[4])))
	pz = *(*int32)(unsafe.Add(a, uint32(ek)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, py, ek, pz)
	a = m.M
	if bX == hY {
		goto c0
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h0 {
		y = bX
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = h0 + 1
	y = bX
aJ:
	pD = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[9])))
	pE = *(*int32)(unsafe.Add(a, uint32(y)+4))
	h4 = *(*int32)(unsafe.Add(a, uint32(pE)+72))
	if h4 == 0 {
		goto c1
	}
	pF = m.T0[h4].(func(*base.Module, int32, int32) int32)(m, y, h3)
	a = m.M
	K = pF
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
	if K == 0 {
		goto c3
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < h5 {
		goto aK
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = h6
	if h6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aK:
	pH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	pI = m.G28
	if pH == pI {
		goto c4
	}
	an = 0
	aK = K
	cS = x
	cT = -2147483646
E:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = an
	ib = 0
	bY = Fn3502(m, aK, cS, cT, ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bY
	if an == ib {
		goto F
	}
	ic = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ic {
		goto F
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = id
	if id != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ie {
		goto aL
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ig
	if ig != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aL:
	ih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ih
	if bY == ih {
		goto c5
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ii {
		goto aM
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ij
	if ij != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aM:
	ik = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ik
	if I == ik {
		goto G
	}
	il = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < il {
		goto G
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = im
	if im != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
G:
	if aJ == 0 {
		goto H
	}
	in = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < in {
		goto H
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = io
	if io != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
H:
	bZ = 0
	if J == bZ {
		bl = bZ
		goto l
	}
	ip = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ip {
		bl = bZ
		goto l
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iq
	if iq != 0 {
		bl = bZ
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	bl = bZ
l:
	mi = *(*int32)(unsafe.Add(a, uint32(h)))
	if mi <= 1073741823 {
		goto c6
	}
	cI = b
	cJ = h
	aE = bl
	goto k
ct:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto aN
	}
	ol = m.G15
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, f8, om)
	a = m.M
	if on != 0 {
		goto c7
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f9
	f = f9
	g = 916
	goto b
aN:
	dY = Fn3501(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dY
	if dY != 0 {
		am = dY
		goto cv
	}
	f = 0
	g = 916
	goto b
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aN
cw:
	cL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(am)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ga {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ga + 1
c8:
	gb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < gb {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = gb + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cM
	gc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gc {
		goto aO
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gd
	if gd != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aO:
	bL = cM
	ge = b + 16
	a7 = cL
	gf = 3
	goto cx
cy:
	gn = 0
	gp = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if gp < gn {
		f = gn
		g = aG
		goto b
	}
	gq = gp
	goto cz
ax:
	gQ = m.G1
	oO = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[0])))
	d4 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[4])))
	oP = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, oO, d4, oP)
	a = m.M
	if bO == 0 {
		goto da
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gR {
		Z = bO
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = gR + 1
	Z = bO
aP:
	oT = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[5])))
	oU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(oU)+72))
	if gV == 0 {
		goto db
	}
	oV = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, Z, gU)
	a = m.M
	a8 = oV
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a8
	bP = 924
	if a8 == 0 {
		ng = Z
		nh = bP
		goto ap
	}
	gW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gW {
		goto aQ
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gX
	if gX != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a8
	gY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gY {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gY + 1
dd:
	gZ = m.G1
	oX = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[0])))
	d5 = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[10])))
	oY = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, oX, d5, oY)
	a = m.M
	if bQ == 0 {
		goto de
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < g0 {
		aa = bQ
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = g0 + 1
	aa = bQ
aR:
	o2 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	o3 = m.G28
	if o2 == o3 {
		goto df
	}
	bR = aa
	a9 = 0
	g7 = b + 20
	g8 = -2147483647
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a9
	g9 = 0
	bS = Fn3502(m, bR, g7, g8, g9)
	a = m.M
	if a9 == g9 {
		goto I
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ha {
		goto I
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hb
	if hb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
I:
	hc = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hc {
		goto aS
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hd
	if hd != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aS:
	if bS == 0 {
		a4 = bP
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	bT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[11])))
	he = 0
	ab = m.Env.PyObject_VectorcallMethod(m, o5, b+16, int32(-2147483645), he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	if bT == he {
		goto J
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hf {
		goto J
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hg
	if hg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	hh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hh {
		goto aT
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hi
	if hi != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aT:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	hj = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < hj {
		goto aU
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = hk
	if hk != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aU:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d9
	if ab == d9 {
		f = d9
		g = bP
		goto b
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hl {
		goto aV
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hm
	if hm != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aV:
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hn
	ho = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[0])))
	ea = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[4])))
	o7 = *(*int32)(unsafe.Add(a, uint32(ea)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, o6, ea, o7)
	a = m.M
	if bU == hn {
		goto dh
	}
	hp = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hp {
		ac = bU
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = hp + 1
	ac = bU
aW:
	pb = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[5])))
	pc = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(pc)+72))
	if ht == 0 {
		goto di
	}
	pd = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, ac, hs)
	a = m.M
	p = pd
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	eb = 926
	if p != 0 {
		goto dk
	}
	ba = 0
	n = b
	q = ac
	r = ba
	al = eb
	W = ab
	X = ba
	s = ba
	t = ba
	u = ba
	v = ba
	goto d
cA:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto aX
	}
	ow = m.G15
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_GivenExceptionMatches(m, gw, ox)
	a = m.M
	if oy != 0 {
		goto dl
	}
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gx
	f = gx
	g = aG
	goto b
aX:
	d0 = Fn3501(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d0
	if d0 == 0 {
		a4 = aG
		goto e
	}
	aH = d0
	goto cC
dl:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
cD:
	oC = m.Env.PyObject_GetAttr(m, aH, gy)
	a = m.M
	w = oC
	goto cE
cG:
	d1 = gD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d1
	if d1 == 0 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gF = d1
dn:
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gG
	if gG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto C
dm:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gE {
		goto C
	}
	gF = gE
	goto dn
cH:
	gH = 0
	gI = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if gI < gH {
		f = gH
		g = aG
		goto b
	}
	gJ = gI
	goto cI
cJ:
	gO = m.Env.PyErr_Occurred(m)
	a = m.M
	if gO == 0 {
		goto aY
	}
	oL = m.G15
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	oN = m.Env.PyErr_GivenExceptionMatches(m, gO, oM)
	a = m.M
	if oN != 0 {
		goto do
	}
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gP
	f = gP
	g = 919
	goto b
aY:
	d3 = Fn3501(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d3
	if d3 != 0 {
		a3 = d3
		goto cL
	}
	f = 0
	g = 919
	goto b
do:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
da:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dp
	}
	oQ = m.G15
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = m.Env.PyErr_GivenExceptionMatches(m, gS, oR)
	a = m.M
	if oS == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dp:
	gT = Fn3501(m, d4)
	a = m.M
	if gT == 0 {
		goto aH
	}
	Z = gT
	goto aP
db:
	oW = m.Env.PyObject_GetAttr(m, Z, gU)
	a = m.M
	a8 = oW
	goto dc
de:
	g1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g1 == 0 {
		goto dq
	}
	oZ = m.G15
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_GivenExceptionMatches(m, g1, o0)
	a = m.M
	if o1 == 0 {
		a4 = bP
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dq:
	g2 = Fn3501(m, d5)
	a = m.M
	if g2 == 0 {
		a4 = bP
		goto e
	}
	aa = g2
	goto aR
df:
	d6 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < g3 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = g3 + 1
dr:
	g4 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < g4 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = g4 + 1
ds:
	g5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < g5 {
		goto aZ
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = g6
	if g6 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aZ:
	bR = d6
	a9 = d7
	g7 = b + 16
	g8 = 2
	goto dg
dh:
	hq = m.Env.PyErr_Occurred(m)
	a = m.M
	if hq == 0 {
		goto dt
	}
	o8 = m.G15
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)))
	pa = m.Env.PyErr_GivenExceptionMatches(m, hq, o9)
	a = m.M
	if pa == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	hr = Fn3501(m, ea)
	a = m.M
	if hr == 0 {
		goto aI
	}
	ac = hr
	goto aW
di:
	pe = m.Env.PyObject_GetAttr(m, ac, hs)
	a = m.M
	p = pe
	goto dj
dk:
	hu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hu {
		goto a0
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hv
	if hv != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a0:
	hw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hw {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = hw + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	pf = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	H = m.Env.PyObject_VectorcallMethod(m, pg, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	hx = *(*int32)(unsafe.Add(a, uint32(p)))
	if hx < 1073741824 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
K:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ed
	if H == ed {
		a1 = ed
		a2 = eb
		goto f
	}
	ph = m.G11
	if H == ph {
		goto a1
	}
	pi = m.G12
	if H == pi {
		goto a1
	}
	pj = m.G5
	if H != pj {
		goto dw
	}
a1:
	pk = m.G11
	hD = base.B2i32(H == pk)
dx:
	hE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hE {
		goto a2
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hF
	if hF != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cN
	if hD == cN {
		h = ab
		goto at
	}
	hG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hG
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[13])))
	ad = Fn3481(m, pm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	cO = 927
	if ad == hG {
		a1 = cN
		a2 = cO
		goto f
	}
	pn = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[14])))
	po = m.G5
	if ee == po {
		goto dy
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(hH)+84))
	pq = m.G10
	if hH == pq {
		goto a3
	}
	if pp&268435456 == 0 {
		goto a3
	}
dy:
	pr = m.Env.PyNumber_Remainder(m, ee, ab)
	a = m.M
	bb = pr
dz:
	if bb == 0 {
		a1 = cN
		a2 = cO
		goto f
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	pu = m.G28
	if pt == pu {
		goto dA
	}
	hM = b + 20
	bV = ad
	ef = 0
	hN = -2147483647
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	hO = 0
	bc = Fn3502(m, bV, hM, hN, hO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc
	Fn3459(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hP {
		goto a4
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hQ
	if hQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a4:
	hR = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < hR {
		goto a5
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = hS
	if hS != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a5:
	eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = eg
	if bc == eg {
		a1 = eg
		a2 = cO
		goto f
	}
	cR = 0
	Fn3531(m, bc, cR, cR, cR)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hT {
		goto a6
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hU
	if hU != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	a1 = cR
	a2 = cO
	goto f
dv:
	ec = hx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ec
	if ec == 0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hz = ec
dD:
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hA
	if hA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto K
dC:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	hy = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hy {
		goto K
	}
	hz = hy
	goto dD
dw:
	hB = 0
	hC = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if hC < hB {
		a1 = hB
		a2 = eb
		goto f
	}
	hD = hC
	goto dx
a3:
	ps = m.Env.PyUnicode_Format(m, ee, ab)
	a = m.M
	bb = ps
	goto dz
dA:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hI {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hI + 1
dE:
	hJ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hJ {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hJ + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cQ
	hK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hK {
		goto a7
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hL
	if hL != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a7:
	hM = b + 16
	bV = cQ
	ef = cP
	hN = 2
	goto dB
cY:
	hW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hW {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = hW + 1
dG:
	ej = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hX {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hX + 1
dH:
	px = m.Env.PyException_GetTraceback(m, aI)
	a = m.M
	aJ = aI
	I = ej
	J = px
	goto cZ
L:
	mM = *(*int32)(unsafe.Add(a, uint32(bW)+92))
	dH = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mM))) = aJ
	if dH == 0 {
		goto M
	}
	mN = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < mN {
		goto M
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = mO
	if mO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
M:
	if I == 0 {
		goto N
	}
	mP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < mP {
		goto N
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mQ
	if mQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
N:
	if J == 0 {
		n = b
		q = bw
		r = bx
		al = by
		W = h
		X = bz
		s = bA
		t = bB
		u = bC
		v = bD
		goto d
	}
	mR = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < mR {
		n = b
		q = bw
		r = bx
		al = by
		W = h
		X = bz
		s = bA
		t = bB
		u = bC
		v = bD
		goto d
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = mS
	if mS != 0 {
		n = b
		q = bw
		r = bx
		al = by
		W = h
		X = bz
		s = bA
		t = bB
		u = bC
		v = bD
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	n = b
	q = bw
	r = bx
	al = by
	W = h
	X = bz
	s = bA
	t = bB
	u = bC
	v = bD
	goto d
h:
	bw = bp
	bx = bq
	by = br
	bz = 0
	bA = bs
	bB = bt
	bC = bu
	bD = bv
	goto L
a8:
	mL = 0
	bp = mL
	bq = mG
	br = mH
	bs = mL
	bt = mI
	bu = mJ
	bv = mK
	goto h
c:
	mG = i
	mH = j
	mI = k
	mJ = l
	mK = 0
	goto a8
a:
	mF = 0
	i = c
	j = d
	k = mF
	l = mF
	goto c
a9:
	mE = 0
	i = ao
	j = 931
	k = mE
	l = mE
	goto c
ba:
	mD = 0
	bp = mD
	bq = my
	br = mz
	bs = mA
	bt = mB
	bu = mC
	bv = mD
	goto h
O:
	mx = 0
	my = ff
	mz = fg
	mA = fh
	mB = mx
	mC = mx
	goto ba
bb:
	mw = 0
	mG = b1
	mH = mv
	mI = mw
	mJ = mw
	mK = e
	goto a8
bc:
	fe = 0
	bw = fe
	bx = mr
	by = ms
	bz = aN
	bA = fe
	bB = mt
	bC = mu
	bD = fe
	goto L
m:
	mq = 0
	mr = dF
	ms = dG
	mt = mq
	mu = mq
	goto bc
bd:
	ff = bf
	fg = 938
	fh = P
	goto O
be:
	mp = 0
	bp = mp
	bq = bf
	br = mn
	bs = P
	bt = mo
	bu = mp
	bv = at
	goto h
bf:
	mn = 938
	mo = 0
	goto be
n:
	fd = 0
	i = fd
	j = dE
	k = fd
	l = fd
	goto c
P:
	i = ai
	j = fb
	k = 0
	l = fc
	goto c
Q:
	mm = 0
	i = mm
	j = fa
	k = mm
	l = eQ
	goto c
i:
	dD = 0
	bp = bm
	bq = dD
	br = bn
	bs = dD
	bt = bo
	bu = dD
	bv = dD
	goto h
bg:
	ml = 0
	i = ml
	j = mk
	k = eZ
	l = ml
	goto c
j:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cV == 0 {
		goto R
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < iv {
		goto R
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = iw
	if iw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
R:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ao
	cW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cW == ao {
		goto S
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < ix {
		goto S
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = iy
	if iy != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
S:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iz
	iA = *(*int32)(unsafe.Add(a, uint32(bW)+88))
	pJ = m.G54
	cX = 929
	if iA == iz {
		c = ao
		d = cX
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(iA)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if aL == ap {
		goto T
	}
	pK = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(pK)+84))
	if iB&67108864 == 0 {
		goto dI
	}
	pL = Fn3499(m, aL, ap)
	a = m.M
	eq = pL
bh:
	if eq == 0 {
		c = ao
		d = cX
		goto a
	}
T:
	cY = m.G1
	Fn3477(m, cY+41243, 929, cY+1979)
	a = m.M
	Fn3478(m, bW, b+44, b+40, b+36)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[0])))
	er = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[4])))
	pU = *(*int32)(unsafe.Add(a, uint32(er)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, pT, er, pU)
	a = m.M
	if b0 == 0 {
		goto dJ
	}
	iG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iG {
		ae = b0
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iG + 1
	ae = b0
bi:
	pY = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[5])))
	pZ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(pZ)+72))
	if iK == 0 {
		goto dK
	}
	p0 = m.T0[iK].(func(*base.Module, int32, int32) int32)(m, ae, iJ)
	a = m.M
	z = p0
dL:
	es = 931
	if z == 0 {
		ff = ao
		fg = es
		fh = ae
		goto O
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < iL {
		goto bj
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = iM
	if iM != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bj:
	iN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iN {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = iN + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	p2 = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	b1 = 0
	L = m.Env.PyObject_VectorcallMethod(m, p3, b+16, int32(-2147483646), b1)
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iO {
		goto U
	}
	et = iO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = et
	if et != 0 {
		iQ = et
		goto dN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < iP {
		goto U
	}
	iQ = iP
dN:
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = iR
	if iR != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
U:
	if L == 0 {
		c = b1
		d = es
		goto a
	}
	p4 = m.G11
	if L == p4 {
		goto bk
	}
	p5 = m.G12
	if L == p5 {
		goto bk
	}
	p6 = m.G5
	if L != p6 {
		goto dO
	}
bk:
	p7 = m.G11
	iU = base.B2i32(L == p7)
dP:
	iV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iV {
		goto bl
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iW
	if iW != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bl:
	p8 = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+uint32(_consts[4])))
	e = Fn3481(m, p9)
	a = m.M
	if iU == 0 {
		goto dQ
	}
	eu = 932
	if e == 0 {
		c = b1
		d = eu
		goto a
	}
	qa = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[15])))
	qb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(qb)+72))
	if iY == 0 {
		goto dR
	}
	qc = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, e, iX)
	a = m.M
	af = qc
dS:
	if af == 0 {
		mv = eu
		goto bb
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iZ {
		goto bm
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i0
	if i0 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bm:
	qe = *(*int32)(unsafe.Add(a, uint32(af)+4))
	qf = m.G28
	if qe == qf {
		goto dT
	}
	aM = af
	b4 = 0
	cZ = -2147483647
	c0 = x
V:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b4
	aN = Fn3502(m, aM, c0, cZ, 0)
	a = m.M
	Fn3459(m, b4)
	a = m.M
	i5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < i5 {
		goto bn
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = i6
	if i6 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bn:
	c1 = 0
	if aN == c1 {
		c = c1
		d = eu
		goto a
	}
	ex = 933
	qg = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[4])))
	aq = Fn3481(m, qh)
	a = m.M
	if aq == 0 {
		dF = c1
		dG = ex
		goto m
	}
	qi = m.G1
	i7 = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[16])))
	qj = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(qj)+72))
	if i8 == 0 {
		goto dU
	}
	qk = m.T0[i8].(func(*base.Module, int32, int32) int32)(m, aq, i7)
	a = m.M
	ag = qk
dV:
	if ag != 0 {
		goto dW
	}
	mr = c1
	ms = ex
	mt = 0
	mu = aq
	goto bc
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	it = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < it {
		goto j
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = iu
	if iu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto j
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto j
c0:
	h1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h1 == 0 {
		goto dX
	}
	pA = m.G15
	pB = *(*int32)(unsafe.Add(a, uint32(pA)))
	pC = m.Env.PyErr_GivenExceptionMatches(m, h1, pB)
	a = m.M
	if pC == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	h2 = Fn3501(m, ek)
	a = m.M
	if h2 == 0 {
		goto bo
	}
	y = h2
	goto aJ
c1:
	pG = m.Env.PyObject_GetAttr(m, y, h3)
	a = m.M
	K = pG
	goto c2
c4:
	bd = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(K)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < h7 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = h7 + 1
dY:
	h8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < h8 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = h8 + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = be
	el = 3
	em = b + 16
	h9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < h9 {
		an = bd
		aK = be
		cS = em
		cT = el
		goto E
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ia
	if ia != 0 {
		an = bd
		aK = be
		cS = em
		cT = el
		goto E
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	an = bd
	aK = be
	cS = em
	cT = el
	goto E
c5:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cU == 0 {
		goto W
	}
	ir = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ir {
		goto W
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = is
	if is != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto j
dI:
	pM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+84))
	if -1 < pN {
		goto o
	}
	if -1 < iB {
		goto o
	}
	pO = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if pO&1073741824 == 0 {
		goto o
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if pP&64 == 0 {
		goto o
	}
	en = *(*int32)(unsafe.Add(a, uint32(aL)+172))
	if en == 0 {
		goto d0
	}
	iC = *(*int32)(unsafe.Add(a, uint32(en)+8))
	if iC < 1 {
		c = ao
		d = cX
		goto a
	}
	eo = en + 16
	iD = iC
d1:
	pQ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if pQ == ap {
		goto T
	}
	iE = iD + -1
	if iE == 0 {
		c = ao
		d = cX
		goto a
	}
	eo = eo + 4
	iD = iE
	goto d1
o:
	pS = m.Env.PyErr_GivenExceptionMatches(m, aL, ap)
	a = m.M
	eq = pS
	goto bh
d0:
	ep = aL
d2:
	if ep == 0 {
		goto d3
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ep)+128))
	if iF != ap {
		ep = iF
		goto d2
	}
	goto T
d3:
	pR = m.G18
	eq = base.B2i32(ap == pR)
	goto bh
dJ:
	iH = m.Env.PyErr_Occurred(m)
	a = m.M
	if iH == 0 {
		goto d4
	}
	pV = m.G15
	pW = *(*int32)(unsafe.Add(a, uint32(pV)))
	pX = m.Env.PyErr_GivenExceptionMatches(m, iH, pW)
	a = m.M
	if pX == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	iI = Fn3501(m, er)
	a = m.M
	if iI == 0 {
		goto a9
	}
	ae = iI
	goto bi
dK:
	p1 = m.Env.PyObject_GetAttr(m, ae, iJ)
	a = m.M
	z = p1
	goto dL
dO:
	iS = 0
	iT = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if iT < iS {
		bm = L
		bn = es
		bo = iS
		goto i
	}
	iU = iT
	goto dP
g:
	so = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn3459(m, so)
	a = m.M
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e9
	sp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3459(m, sp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e9
	sq = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn3459(m, sq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e9
	Fn3479(m, bW, I, aJ, J)
	a = m.M
	bl = a0
	goto l
X:
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
	a0 = e8
	goto g
dQ:
	da = 935
	if e == 0 {
		c = b1
		d = da
		goto a
	}
	qw = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[5])))
	qx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(qx)+72))
	if jw == 0 {
		goto d5
	}
	qy = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, e, jv)
	a = m.M
	A = qy
d6:
	if A == 0 {
		mv = da
		goto bb
	}
	jx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jx {
		goto bp
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jy
	if jy != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bp:
	jz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jz {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = jz + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	qA = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	eD = 0
	N = m.Env.PyObject_VectorcallMethod(m, qB, b+16, int32(-2147483646), eD)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jA {
		goto Y
	}
	eE = jA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eE
	if eE != 0 {
		jC = eE
		goto d8
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jB {
		goto Y
	}
	jC = jB
d8:
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jD
	if jD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Y:
	if N == 0 {
		c = eD
		d = da
		goto a
	}
	qC = m.G11
	if N == qC {
		goto bq
	}
	qD = m.G12
	if N == qD {
		goto bq
	}
	qE = m.G5
	if N != qE {
		goto d9
	}
bq:
	qF = m.G11
	jG = base.B2i32(N == qF)
ea:
	jH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jH {
		goto br
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jI
	if jI != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
br:
	if jG == 0 {
		goto eb
	}
	eF = 936
	qG = m.G1
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[17])))
	as = Fn3481(m, qH)
	a = m.M
	if as == 0 {
		c = eD
		d = eF
		goto a
	}
	qI = *(*int32)(unsafe.Add(a, uint32(as)+4))
	qJ = m.G28
	if qI == qJ {
		goto ec
	}
	aQ = as
	cd = 0
	db = -2147483646
	dc = x
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cd
	O = Fn3502(m, aQ, dc, db, 0)
	a = m.M
	Fn3459(m, cd)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < jN {
		goto bs
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = jO
	if jO != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bs:
	bf = 0
	if O == bf {
		c = bf
		d = eF
		goto a
	}
	qK = m.G11
	if O == qK {
		goto bt
	}
	qL = m.G12
	if O == qL {
		goto bt
	}
	qM = m.G5
	if O != qM {
		goto ed
	}
bt:
	qN = m.G11
	jR = base.B2i32(O == qN)
ee:
	jS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jS {
		goto bu
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jT
	if jT != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bu:
	if jR == 0 {
		goto ef
	}
	bg = 937
	qO = m.G1
	qP = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[13])))
	P = Fn3481(m, qP)
	a = m.M
	if P == 0 {
		c = bf
		d = bg
		goto a
	}
	qQ = m.G1
	dd = m.Env.PyObject_Str(m, l0)
	a = m.M
	if dd == 0 {
		goto bd
	}
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[18])))
	qS = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	qT = m.G10
	if qS == qT {
		at = dd
		goto eg
	}
	jU = Fn3711(m, dd, qR)
	a = m.M
	if jU == 0 {
		goto bd
	}
	at = jU
eg:
	qU = m.G1
	de = m.Env.PyObject_Str(m, l1)
	a = m.M
	if de == 0 {
		goto bf
	}
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[18])))
	qW = *(*int32)(unsafe.Add(a, uint32(de)+4))
	qX = m.G10
	if qW == qX {
		au = de
		goto eh
	}
	jV = Fn3711(m, de, qV)
	a = m.M
	if jV == 0 {
		goto bf
	}
	au = jV
eh:
	eI = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qY
	qZ = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qZ
	q0 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at
	jW = *(*int32)(unsafe.Add(a, uint32(at)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	q1 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	q2 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(au)+16))
	jY = 25
	jZ = 31
	j0 = 2
	j1 = 7
	ce = Fn3712(m, b+16, 5, q1+q2+42, jX<<(uint(jY)%32)>>(uint(jZ)%32)+int32(uint32(jX)>>(uint(j0)%32))&j1|(jW<<(uint(jY)%32)>>(uint(jZ)%32)+int32(uint32(jW)>>(uint(j0)%32))&j1))
	a = m.M
	if ce == 0 {
		mn = bg
		mo = au
		goto be
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < j2 {
		goto bv
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = j3
	if j3 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bv:
	j4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < j4 {
		goto bw
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = j5
	if j5 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bw:
	q3 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	q4 = m.G28
	if q3 == q4 {
		goto ei
	}
	aR = P
	ch = 0
	df = -2147483647
	dg = b + 12
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	ci = Fn3502(m, aR, dg, df, 0)
	a = m.M
	Fn3459(m, ch)
	a = m.M
	ka = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ka {
		goto bx
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kb
	if kb != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bx:
	kc = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kc {
		goto by
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kd
	if kd != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
by:
	if ci == 0 {
		dE = bg
		goto n
	}
	bh = 0
	Fn3531(m, ci, bh, bh, bh)
	a = m.M
	ke = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < ke {
		c = bh
		d = bg
		goto a
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kf
	if kf != 0 {
		c = bh
		d = bg
		goto a
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
	kg = 0
	i = bh
	j = bg
	k = kg
	l = kg
	goto c
dR:
	qd = m.Env.PyObject_GetAttr(m, e, iX)
	a = m.M
	af = qd
	goto dS
dT:
	b2 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	i1 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < i1 {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = i1 + 1
ej:
	i2 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < i2 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = i2 + 1
ek:
	ev = 2
	ew = b + 16
	i3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < i3 {
		aM = b2
		b4 = b3
		cZ = ev
		c0 = ew
		goto V
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = i4
	if i4 != 0 {
		aM = b2
		b4 = b3
		cZ = ev
		c0 = ew
		goto V
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	aM = b2
	b4 = b3
	cZ = ev
	c0 = ew
	goto V
dU:
	ql = m.Env.PyObject_GetAttr(m, aq, i7)
	a = m.M
	ag = ql
	goto dV
dW:
	i9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < i9 {
		goto bz
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ja
	if ja != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bz:
	qm = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	qn = m.G28
	if qm == qn {
		goto el
	}
	aO = ag
	b7 = 0
	c2 = -2147483646
	c3 = x
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b7
	c4 = Fn3502(m, aO, c3, c2, 0)
	a = m.M
	Fn3459(m, b7)
	a = m.M
	jf = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < jf {
		goto bA
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = jg
	if jg != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bA:
	c5 = 0
	if c4 == c5 {
		dF = c5
		dG = ex
		goto m
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jh {
		goto bB
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = ji
	if ji != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bB:
	eA = 934
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[4])))
	ar = Fn3481(m, qp)
	a = m.M
	if ar == 0 {
		dF = c5
		dG = eA
		goto m
	}
	qq = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(qq)+uint32(_consts[22])))
	qr = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(qr)+72))
	if jk == 0 {
		goto em
	}
	qs = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, ar, jj)
	a = m.M
	ah = qs
en:
	if ah != 0 {
		goto eo
	}
	c6 = 0
	bw = c6
	bx = c5
	by = eA
	bz = aN
	bA = ar
	bB = c6
	bC = c6
	bD = c6
	goto L
el:
	b5 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jb {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = jb + 1
ep:
	jc = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jc {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = jc + 1
eq:
	ey = 3
	ez = b + 16
	jd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < jd {
		aO = b5
		b7 = b6
		c2 = ey
		c3 = ez
		goto ab
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = je
	if je != 0 {
		aO = b5
		b7 = b6
		c2 = ey
		c3 = ez
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	aO = b5
	b7 = b6
	c2 = ey
	c3 = ez
	goto ab
em:
	qt = m.Env.PyObject_GetAttr(m, ar, jj)
	a = m.M
	ah = qt
	goto en
eo:
	jl = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jl {
		goto bC
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jm
	if jm != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bC:
	qu = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	qv = m.G28
	if qu == qv {
		goto er
	}
	aP = ah
	ca = 0
	c7 = -2147483647
	c8 = x
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ca
	c9 = Fn3502(m, aP, c8, c7, 0)
	a = m.M
	Fn3459(m, ca)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jr {
		goto bD
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = js
	if js != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bD:
	if c9 != 0 {
		goto es
	}
	dF = 0
	dG = eA
	goto m
er:
	b8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	jn = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jn {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = jn + 1
et:
	jo = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jo {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = jo + 1
eu:
	eB = 2
	eC = b + 16
	jp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jp {
		aP = b8
		ca = b9
		c7 = eB
		c8 = eC
		goto ac
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jq
	if jq != 0 {
		aP = b8
		ca = b9
		c7 = eB
		c8 = eC
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	aP = b8
	ca = b9
	c7 = eB
	c8 = eC
	goto ac
es:
	jt = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < jt {
		a0 = aN
		goto g
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ju
	if ju == 0 {
		e7 = c9
		e8 = aN
		goto X
	}
	a0 = aN
	goto g
d5:
	qz = m.Env.PyObject_GetAttr(m, e, jv)
	a = m.M
	A = qz
	goto d6
d9:
	jE = 0
	jF = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if jF < jE {
		bm = N
		bn = da
		bo = jE
		goto i
	}
	jG = jF
	goto ea
ad:
	lO = 945
	se = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[23])))
	aC = Fn3481(m, sf)
	a = m.M
	if aC == 0 {
		fa = lO
		goto Q
	}
	sg = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	sh = m.G28
	if sg == sh {
		goto ev
	}
	bk = aC
	lT = -2147483646
	dx = 0
	lU = b + 16 | 4
ew:
	si = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = si
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dx
	sj = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(sj)+uint32(_consts[24])))
	if aY == 0 {
		l4 = bk
		l5 = dx
		goto ex
	}
	lV = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lV {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = lV + 1
ey:
	dy = m.Env.PyObject_Vectorcall(m, bk, lU, lT, aY)
	a = m.M
	Fn3459(m, dx)
	a = m.M
	lW = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lW {
		goto bE
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lX
	if lX != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bE:
	lY = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < lY {
		goto bF
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lZ
	if lZ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bF:
	if dy != 0 {
		goto ez
	}
	l3 = 0
	l4 = l3
	l5 = l3
ex:
	dz = 0
	bp = l4
	bq = dz
	br = lO
	bs = l5
	bt = dz
	bu = dz
	bv = dz
	goto h
bG:
	rZ = m.G1
	du = 944
	dv = m.Env.PyObject_Str(m, l0)
	a = m.M
	if dv == 0 {
		c = ai
		d = du
		goto a
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[18])))
	r1 = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	r2 = m.G10
	if r1 == r2 {
		U = dv
		goto eA
	}
	lx = Fn3711(m, dv, r0)
	a = m.M
	if lx == 0 {
		c = ai
		d = du
		goto a
	}
	U = lx
eA:
	r3 = m.G1
	dw = m.Env.PyObject_Str(m, l0)
	a = m.M
	if dw == 0 {
		fb = du
		fc = U
		goto P
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[18])))
	r5 = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	r6 = m.G10
	if r5 == r6 {
		aB = dw
		goto eB
	}
	ly = Fn3711(m, dw, r4)
	a = m.M
	if ly == 0 {
		fb = du
		fc = U
		goto P
	}
	aB = ly
eB:
	e1 = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r9
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = U
	lz = *(*int32)(unsafe.Add(a, uint32(U)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aB
	cy = 942
	sa = *(*int32)(unsafe.Add(a, uint32(U)+8))
	sb = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	lA = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	lB = 25
	lC = 31
	lD = 2
	lE = 7
	cz = Fn3712(m, b+16, 5, sa+sb+71, lA<<(uint(lB)%32)>>(uint(lC)%32)+int32(uint32(lA)>>(uint(lD)%32))&lE|(lz<<(uint(lB)%32)>>(uint(lC)%32)+int32(uint32(lz)>>(uint(lD)%32))&lE))
	a = m.M
	if cz == 0 {
		i = ai
		j = cy
		k = aB
		l = U
		goto c
	}
	lF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < lF {
		goto bH
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = lG
	if lG != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bH:
	lH = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lH {
		goto bI
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = lI
	if lI != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bI:
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cz
	sc = m.G66
	sd = *(*int32)(unsafe.Add(a, uint32(sc)))
	cA = Fn3502(m, sd, b+12, -2147483647, e2)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < lJ {
		goto bJ
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = lK
	if lK != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
bJ:
	if cA == 0 {
		c = e2
		d = cy
		goto a
	}
	bj = 0
	Fn3531(m, cA, bj, bj, bj)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < lL {
		c = bj
		d = cy
		goto a
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = lM
	if lM != 0 {
		c = bj
		d = cy
		goto a
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	lN = 0
	i = bj
	j = cy
	k = lN
	l = lN
	goto c
bK:
	k8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < k8 {
		goto bL
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = k9
	if k9 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
bL:
	if k7 != 0 {
		goto ad
	}
	rF = m.G1
	rG = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[4])))
	az = Fn3481(m, rG)
	a = m.M
	if az == 0 {
		fa = R
		goto Q
	}
	rH = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[27])))
	rI = *(*int32)(unsafe.Add(a, uint32(az)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(rI)+72))
	if lb == 0 {
		goto eC
	}
	rJ = m.T0[lb].(func(*base.Module, int32, int32) int32)(m, az, la)
	a = m.M
	ak = rJ
eD:
	if ak != 0 {
		goto eE
	}
	i = 0
	j = R
	k = az
	l = eQ
	goto c
eb:
	kK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kK {
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kK + 1
eF:
	rv = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	rw = m.G28
	if rv == rw {
		goto eG
	}
	dl = -2147483646
	aU = l2
	cr = 0
	dm = x
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cr
	dn = Fn3502(m, aU, dm, dl, 0)
	a = m.M
	Fn3459(m, cr)
	a = m.M
	kP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kP {
		goto bM
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kQ
	if kQ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bM:
	eT = 0
	if dn != 0 {
		goto eH
	}
	kR = 0
	i = eT
	j = 949
	k = kR
	l = kR
	goto c
ec:
	cb = *(*int32)(unsafe.Add(a, uint32(as)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(as)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jJ {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = jJ + 1
eI:
	jK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jK {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = jK + 1
eJ:
	eG = 3
	eH = b + 16
	jL = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jL {
		aQ = cb
		cd = cc
		db = eG
		dc = eH
		goto Z
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jM
	if jM != 0 {
		aQ = cb
		cd = cc
		db = eG
		dc = eH
		goto Z
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	aQ = cb
	cd = cc
	db = eG
	dc = eH
	goto Z
ed:
	jP = 0
	jQ = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if jQ < jP {
		bm = O
		bn = eF
		bo = jP
		goto i
	}
	jR = jQ
	goto ee
ef:
	eL = 939
	q5 = m.G1
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+uint32(_consts[28])))
	av = Fn3481(m, q6)
	a = m.M
	if av == 0 {
		c = bf
		d = eL
		goto a
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(av)+4))
	q8 = m.G28
	if q7 == q8 {
		goto eK
	}
	aS = av
	cl = 0
	dh = -2147483647
	di = x
af:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cl
	Q = Fn3502(m, aS, di, dh, 0)
	a = m.M
	Fn3459(m, cl)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kl {
		goto bN
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = km
	if km != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bN:
	ai = 0
	if Q == ai {
		c = ai
		d = eL
		goto a
	}
	q9 = m.G11
	if Q == q9 {
		goto bO
	}
	ra = m.G12
	if Q == ra {
		goto bO
	}
	rb = m.G5
	if Q != rb {
		goto eL
	}
bO:
	rc = m.G11
	kp = base.B2i32(Q == rc)
eM:
	kq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kq {
		goto bP
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kr
	if kr != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bP:
	if kp != 0 {
		goto bG
	}
	R = 940
	rd = m.G1
	re = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[4])))
	aw = Fn3481(m, re)
	a = m.M
	if aw == 0 {
		c = ai
		d = R
		goto a
	}
	rf = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[29])))
	rg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	kt = *(*int32)(unsafe.Add(a, uint32(rg)+72))
	if kt == 0 {
		goto eN
	}
	rh = m.T0[kt].(func(*base.Module, int32, int32) int32)(m, aw, ks)
	a = m.M
	B = rh
eO:
	if B == 0 {
		ff = ai
		fg = R
		fh = aw
		goto O
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ku {
		goto bQ
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kv
	if kv != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bQ:
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[4])))
	ax = Fn3481(m, rk)
	a = m.M
	if ax == 0 {
		fb = R
		fc = B
		goto P
	}
	rl = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[30])))
	rm = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(rm)+72))
	if kx == 0 {
		goto eP
	}
	rn = m.T0[kx].(func(*base.Module, int32, int32) int32)(m, ax, kw)
	a = m.M
	bi = rn
eQ:
	if bi != 0 {
		goto eR
	}
	my = ai
	mz = R
	mA = ax
	mB = 0
	mC = B
	goto ba
ei:
	cf = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < j6 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = j6 + 1
eS:
	j7 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < j7 {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = j7 + 1
eT:
	eJ = 2
	eK = b + 8
	j8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < j8 {
		aR = cf
		ch = cg
		df = eJ
		dg = eK
		goto aa
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = j9
	if j9 != 0 {
		aR = cf
		ch = cg
		df = eJ
		dg = eK
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	aR = cf
	ch = cg
	df = eJ
	dg = eK
	goto aa
eK:
	cj = *(*int32)(unsafe.Add(a, uint32(av)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(av)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kh {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kh + 1
eU:
	ki = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ki {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ki + 1
eV:
	eM = 2
	eN = b + 16
	kj = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kj {
		aS = cj
		cl = ck
		dh = eM
		di = eN
		goto af
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kk
	if kk != 0 {
		aS = cj
		cl = ck
		dh = eM
		di = eN
		goto af
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	aS = cj
	cl = ck
	dh = eM
	di = eN
	goto af
eL:
	kn = 0
	ko = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if ko < kn {
		bm = Q
		bn = eL
		bo = kn
		goto i
	}
	kp = ko
	goto eM
eN:
	ri = m.Env.PyObject_GetAttr(m, aw, ks)
	a = m.M
	B = ri
	goto eO
eP:
	ro = m.Env.PyObject_GetAttr(m, ax, kw)
	a = m.M
	bi = ro
	goto eQ
eR:
	ky = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ky {
		goto bR
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = kz
	if kz != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bR:
	rp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	rq = m.G28
	if rp == rq {
		goto eW
	}
	dj = -2147483646
	aT = B
	co = 0
	dk = x
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bi
	S = Fn3502(m, aT, dk, dj, 0)
	a = m.M
	Fn3459(m, co)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < kE {
		goto bS
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = kF
	if kF != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bS:
	kG = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kG {
		goto bT
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kH
	if kH != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bT:
	eQ = 0
	if S == eQ {
		fa = R
		goto Q
	}
	rr = m.G11
	if S == rr {
		goto bU
	}
	rs = m.G12
	if S == rs {
		goto bU
	}
	rt = m.G5
	if S != rt {
		goto eX
	}
bU:
	ru = m.G11
	k7 = base.B2i32(S == ru)
	goto bK
eW:
	cm = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(B)+12))
	kA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < kA {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = kA + 1
eY:
	kB = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kB {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = kB + 1
eZ:
	eO = 3
	eP = b + 16
	kC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < kC {
		dj = eO
		aT = cm
		co = cn
		dk = eP
		goto ag
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = kD
	if kD != 0 {
		dj = eO
		aT = cm
		co = cn
		dk = eP
		goto ag
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	dj = eO
	aT = cm
	co = cn
	dk = eP
	goto ag
eX:
	kI = 0
	kJ = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if kI <= kJ {
		k7 = kJ
		goto bK
	}
	bm = S
	bn = R
	bo = kI
	goto i
eG:
	cp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	kL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < kL {
		goto e0
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = kL + 1
e0:
	kM = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < kM {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = kM + 1
e1:
	eR = 3
	eS = b + 16
	kN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kN {
		dl = eR
		aU = cp
		cr = cq
		dm = eS
		goto ae
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = kO
	if kO != 0 {
		dl = eR
		aU = cp
		cr = cq
		dm = eS
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	dl = eR
	aU = cp
	cr = cq
	dm = eS
	goto ae
eH:
	kS = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < kS {
		goto bV
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = kT
	if kT != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
bV:
	eU = 950
	rx = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(rx)+uint32(_consts[4])))
	ay = Fn3481(m, ry)
	a = m.M
	if ay == 0 {
		c = eT
		d = eU
		goto a
	}
	rz = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[22])))
	rA = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(rA)+72))
	if kV == 0 {
		goto e2
	}
	rB = m.T0[kV].(func(*base.Module, int32, int32) int32)(m, ay, kU)
	a = m.M
	aj = rB
e3:
	if aj != 0 {
		goto e4
	}
	i = eT
	j = eU
	k = ay
	l = 0
	goto c
e2:
	rC = m.Env.PyObject_GetAttr(m, ay, kU)
	a = m.M
	aj = rC
	goto e3
e4:
	kW = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < kW {
		goto bW
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = kX
	if kX != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bW:
	rD = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	rE = m.G28
	if rD == rE {
		goto e5
	}
	aV = aj
	cu = 0
	do = -2147483647
	dp = x
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cu
	dq = Fn3502(m, aV, dp, do, 0)
	a = m.M
	Fn3459(m, cu)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < k2 {
		goto bX
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = k3
	if k3 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bX:
	if dq == 0 {
		dE = eU
		goto n
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if k4 <= 1073741823 {
		goto e6
	}
	a0 = 0
	goto g
e5:
	cs = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	kY = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < kY {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = kY + 1
e7:
	kZ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < kZ {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = kZ + 1
e8:
	eV = 2
	eW = b + 16
	k0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < k0 {
		aV = cs
		cu = ct
		do = eV
		dp = eW
		goto ah
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = k1
	if k1 != 0 {
		aV = cs
		cu = ct
		do = eV
		dp = eW
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	aV = cs
	cu = ct
	do = eV
	dp = eW
	goto ah
e6:
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = k5
	k6 = 0
	if k5 != 0 {
		a0 = k6
		goto g
	}
	e7 = dq
	e8 = k6
	goto X
eC:
	rK = m.Env.PyObject_GetAttr(m, az, la)
	a = m.M
	ak = rK
	goto eD
eE:
	lc = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < lc {
		goto bY
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ld
	if ld != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bY:
	rL = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	rM = m.G28
	if rL == rM {
		goto e9
	}
	aW = ak
	cx = 0
	dr = -2147483647
	ds = x
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cx
	T = Fn3502(m, aW, ds, dr, 0)
	a = m.M
	Fn3459(m, cx)
	a = m.M
	li = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < li {
		goto bZ
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = lj
	if lj != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bZ:
	eZ = 0
	if T == eZ {
		mk = R
		goto bg
	}
	rN = m.G11
	if T == rN {
		goto b0
	}
	rO = m.G12
	if T == rO {
		goto b0
	}
	rP = m.G5
	if T != rP {
		goto fa
	}
b0:
	rQ = m.G11
	lm = base.B2i32(T == rQ)
fb:
	ln = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ln {
		goto b1
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = lo
	if lo != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
b1:
	if lm == 0 {
		goto ad
	}
	e0 = 941
	rR = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[1])))
	aA = Fn3481(m, rS)
	a = m.M
	if aA == 0 {
		mk = e0
		goto bg
	}
	rT = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[31])))
	rU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(rU)+72))
	if lq == 0 {
		goto fc
	}
	rV = m.T0[lq].(func(*base.Module, int32, int32) int32)(m, aA, lp)
	a = m.M
	aX = rV
fd:
	if aX == 0 {
		bm = aA
		bn = e0
		bo = eZ
		goto i
	}
	lr = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lr {
		goto b2
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ls
	if ls != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b2:
	lt = 0
	rX = m.G1
	rY = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[32])))
	lu = Fn3483(m, aX, rY)
	a = m.M
	if lt <= lu {
		goto fe
	}
	i = aX
	j = e0
	k = lt
	l = 0
	goto c
e9:
	cv = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	le = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < le {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = le + 1
ff:
	lf = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lf {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = lf + 1
fg:
	eX = 2
	eY = b + 16
	lg = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lg {
		aW = cv
		cx = cw
		dr = eX
		ds = eY
		goto ai
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lh
	if lh != 0 {
		aW = cv
		cx = cw
		dr = eX
		ds = eY
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aW = cv
	cx = cw
	dr = eX
	ds = eY
	goto ai
fa:
	lk = 0
	ll = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if lk <= ll {
		lm = ll
		goto fb
	}
	dt = 0
	bp = T
	bq = dt
	br = R
	bs = dt
	bt = dt
	bu = dt
	bv = lk
	goto h
fc:
	rW = m.Env.PyObject_GetAttr(m, aA, lp)
	a = m.M
	aX = rW
	goto fd
fe:
	lv = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < lv {
		goto b3
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = lw
	if lw != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
b3:
	if lu == 0 {
		goto ad
	}
	goto bG
ev:
	e3 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < lP {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = lP + 1
fh:
	lQ = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < lQ {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = lQ + 1
fi:
	lR = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lR {
		goto b4
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lS
	if lS != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
b4:
	bk = e3
	lT = 3
	dx = e4
	lU = b + 16
	goto ew
ez:
	l6 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < l6 {
		goto b5
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = l7
	if l7 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
b5:
	l8 = 947
	sk = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[33])))
	aD = Fn3481(m, sl)
	a = m.M
	if aD == 0 {
		dE = l8
		goto n
	}
	sm = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	sn = m.G28
	if sm == sn {
		goto fj
	}
	aZ = aD
	cD = 0
	dA = -2147483647
	dB = x
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cD
	dC = Fn3502(m, aZ, dB, dA, 0)
	a = m.M
	Fn3459(m, cD)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < md {
		goto b6
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = me
	if me != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
b6:
	if dC == 0 {
		dE = l8
		goto n
	}
	mf = *(*int32)(unsafe.Add(a, uint32(dC)))
	if mf <= 1073741823 {
		goto fk
	}
	a0 = 0
	goto g
fj:
	cB = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < l9 {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = l9 + 1
fl:
	ma = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ma {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = ma + 1
fm:
	e5 = 2
	e6 = b + 16
	mb = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < mb {
		aZ = cB
		cD = cC
		dA = e5
		dB = e6
		goto aj
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = mc
	if mc != 0 {
		aZ = cB
		cD = cC
		dA = e5
		dB = e6
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	aZ = cB
	cD = cC
	dA = e5
	dB = e6
	goto aj
fk:
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = mg
	mh = 0
	if mg != 0 {
		a0 = mh
		goto g
	}
	e7 = dC
	e8 = mh
	goto X
c6:
	mj = mi + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = mj
	dM = b
	dN = h
	fm = mj
	fn = h
	dO = bl
	goto cg
cM:
	su = m.Env.PyObject_GetAttr(m, a3, mT)
	a = m.M
	V = su
	goto cN
cO:
	dI = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(V)+12))
	mY = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < mY {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = mY + 1
fn:
	mZ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < mZ {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = mZ + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dI
	m0 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < m0 {
		goto b7
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = m1
	if m1 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b7:
	bF = fi
	cE = dI
	m2 = b + 16
	m3 = 3
	goto cP
}
func Fn5160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, lP, b, c, lQ, lR, cP, ez, lS, lT, lU, eA, eB, lV, cQ, lW int32
	var aZ, eC, eD, lX, lY, lZ, eE, cR, l3, bC, l4, l5, aw, a0, eF, a1 int32
	var l6, eG, l7, l8, l9, ma, eH, mb, eI, mc, cS, md, eJ, me, mf, mg int32
	var mh, mi, cT, mj, eK, mk, ml, mm, mn, P, mo, eL, cU, mp, eM, mq int32
	var mr, I, D, eN, ms, mt, a2, mu, mv, mw, mx, a3, my, mz, eO, eP int32
	var mA, mB, mC, mD, mE, Q, eQ, eR, mF, mG, bD, bE, eS, eT, eU, eV int32
	var ax, eW, eX, eY, n, eZ, e0, e1, e2, cV, e3, e4, a4, e5, mH, mI int32
	var e6, e7, bF, e8, mJ, e9, bG, fa, fb, a5, mK, mL, mM, mN, cW, fc int32
	var fd, mO, mP, mQ, a6, fe, a7, ff, a8, a9, fg, t, fh, fi, cX, mR int32
	var cY, ay, ba, fj, fk, fl, cZ, mS, fm, fn, mT, mU, mV, fo, mW, mX int32
	var fp, fq, fr, fs, ft, fu, fv, fw, fx, bb, bc, az, fy, c0, mY, c1 int32
	var aa, mZ, fz, c2, fA, c3, fB, m0, m1, ab, bd, m2, c4, fC, fD, fE int32
	var fF, m3, m4, m5, m6, bH, ac, m7, m8, m9, na, nb, fG, bI, fH, fI int32
	var fJ, bJ, fK, fL, bK, fM, fN, fO, x, E, nc, fP, c5, nd, fQ, ne int32
	var c6, c7, nf, R, ng, nh, c8, c9, fR, fS, fT, fU, be, fV, da, fW int32
	var ni, nj, aA, fX, fY, db, fZ, f0, bL, nk, nl, nm, ad, dc, nn, no int32
	var np, f1, f2, nq, f3, dd, nr, f4, ns, nt, ae, de, nu, nv, nw, f5 int32
	var f6, nx, f7, df, ny, f8, nz, nA, af, dg, nB, nC, nD, f9, ga, nE int32
	var gb, dh, nF, gc, nG, nH, ag, di, nI, nJ, nK, gd, ge, nL, gf, dj int32
	var nM, gg, nN, nO, ah, dk, nP, nQ, nR, gh, gi, nS, gj, dl, nT, gk int32
	var nU, nV, ai, dm, nW, nX, nY, gl, gm, nZ, gn, dn, n0, gp, n1, n2 int32
	var aj, do, n3, n4, n5, gq, gr, n6, gs, dp, n7, gt, n8, n9, ak, gu int32
	var oa, ob, oc, gv, gw, gx, od, oe, S, of, gy, og, gz, oh, oi, F int32
	var gA, gB, gC, oj, ok, aB, aC, gD, gE, dq, dr, gF, gG, al, bf, bM int32
	var bN, gH, gI, gJ, ol, ds, bg, om, gK, dt, on, gL, oo, op, am, gM int32
	var du, gN, gO, gP, bO, bP, bQ, bR, bS, bT, bU, bV, gQ, bh, aD, p int32
	var q, an, ao, ap, aq, gR, gS, gT, oq, or, os, ot, ou, dv, aE, aF int32
	var gU, gV, gW, ov, ow, ox, oy, bW, gX, gY, oz, ar, gZ, oA, oB, oC int32
	var bi, bj, g0, g1, aG, g2, bk, oD, g3, oE, oF, oG, oH, oI, g4, g5 int32
	var oJ, g6, dw, oK, g7, oL, oM, r, dx, g8, oN, oO, g9, ha, hb, hc int32
	var bX, hd, oP, he, oQ, dy, bY, bZ, b0, hf, hg, oR, oS, hh, oT, dz int32
	var hi, dA, hj, dB, hk, b1, dC, u, bl, hl, oU, oV, hm, hn, dD, ho int32
	var oW, hp, dE, hq, hr, oX, oY, oZ, hs, bm, o0, o1, o2, o3, dF, ht int32
	var hu, hv, o4, o5, o6, dG, hw, dH, hx, hy, dI, dJ, hz, hA, o7, b2 int32
	var v, dK, hB, hC, dL, o8, dM, aH, bn, hD, hE, hF, hG, o9, hH, hI int32
	var pa, pb, pc, pd, pe, hJ, hK, b3, b4, b5, hL, hM, b6, hN, hO, hP int32
	var pf, b7, pg, ph, hQ, pi, hR, pj, pk, y, dN, pl, pm, pn, po, hS int32
	var hT, hU, hV, hW, dO, pp, b8, pq, hX, pr, hY, ps, pt, z, hZ, pu int32
	var pv, pw, aI, h0, dP, h1, h2, h3, h4, h5, h6, h7, h8, px, py, pz int32
	var pA, b9, h9, ia, dQ, ib, ic, id, ie, ig, ih, ii, ij, aJ, aK, aL int32
	var aM, ik, il, pB, im, dR, pC, in, pD, pE, s, ca, dS, io, pF, pG int32
	var ip, iq, ir, cb, is, pH, it, pI, dT, cc, cd, ce, iu, iv, pJ, pK int32
	var iw, pL, dU, ix, dV, iy, iz, dW, dX, dY, iA, bo, cf, iB, iC, iD int32
	var pM, cg, pN, pO, iE, pP, iF, pQ, iG, pR, pS, pT, iH, pU, A, dZ int32
	var pV, pW, pX, pY, iI, iJ, iK, iL, iM, d0, pZ, ch, p0, iN, p1, iO int32
	var p2, p3, B, d1, iP, iQ, p4, p5, aN, iR, d2, iS, iT, iU, iV, iW int32
	var iX, iY, d3, iZ, i0, i1, i2, i3, i4, i5, i6, aO, aP, aQ, aR, p6 int32
	var p7, p8, p9, ci, i7, i8, i9, ja, jb, qa, jc, d4, qb, jd, qc, qd int32
	var C, je, jf, jg, qe, qf, bp, jh, d5, ji, jj, jk, jl, jm, jn, qg int32
	var jo, d6, qh, jp, qi, qj, w, jq, jr, d7, qk, ql, bq, js, d8, jt int32
	var ju, jv, d9, jw, jx, qm, qn, qo, cj, qp, qq, ck, jy, k, l, jz int32
	var aS, jA, jB, cl, jC, cm, qr, qs, br, jD, jE, qt, aT, qu, qv, qw int32
	var qx, J, qy, jF, ea, qz, jG, qA, qB, as, qC, qD, cn, co, jH, jI int32
	var jJ, jK, eb, bs, jL, jM, ec, jN, jO, jP, jQ, jR, jS, qE, G, jT int32
	var h, i, j, cp, jU, jV, jW, jX, jY, jZ, j0, H, K, cq, j1, j2 int32
	var j3, cr, j4, j5, j6, j7, j8, cs, j9, ka, kb, kc, qF, at, T, qG int32
	var kd, qH, qI, qJ, qK, qL, ed, ke, ee, kf, qM, kg, ef, kh, qN, qO int32
	var eg, ki, eh, kj, qP, kk, ei, qQ, kl, qR, qS, o, km, kn, qT, qU int32
	var ko, kp, kq, ct, qV, kr, qW, cu, ej, cv, cw, ks, cx, U, bt, L int32
	var qX, qY, kt, qZ, ek, ku, el, kv, kw, em, en, kx, ky, q0, q1, q2 int32
	var eo, kz, kA, q3, q4, aU, kB, q5, kC, kD, kE, ep, kF, q6, q7, V int32
	var q8, q9, eq, er, kG, kH, kI, kJ, kK, bu, es, kL, ra, rb, aV, kM int32
	var kN, et, rc, kO, kP, kQ, rd, re, rf, rg, cy, cz, kR, cA, kS, kT int32
	var aW, kU, kV, rh, ri, cB, kW, kX, kY, kZ, W, X, rj, au, cC, av int32
	var aX, cD, k0, k1, k2, k3, k4, k5, N, eu, rk, k6, k7, ev, k8, bv int32
	var k9, ew, la, bw, bx, lb, ex, lc, ld, le, lf, cE, lg, lh, li, lj int32
	var lk, ll, aY, cF, cG, rl, rm, cH, lm, ln, lo, lp, lq, lr, ey, O int32
	var Y, ls, cI, rn, cJ, cK, lt, lu, lv, lw, by, lx, ly, d, e, f int32
	var cL, lz, lA, bz, Z, bA, cM, lB, lC, cN, lD, lE, lF, lG, cO, lH int32
	var lI, ro, lJ, bB, rp, lK, lL int32
	var lM, lN, lO, rq int64
	_, _, _, _, _, _, _, _ = mN, mQ, mV, ou, o3, o6, pc, rm
	g = 0
	lP = m.G0
	b = lP - 176
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	lQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch lQ {
	case 0:
		goto bz
	case 1:
		goto bA
	case 2:
		goto bB
	case 3:
		goto bC
	default:
		lK = b
		lL = g
	}
bD:
	m.G0 = lK + 176
	return lL
k:
	rp = *(*int32)(unsafe.Add(a, uint32(bB)+172))
	lK = bB
	lL = rp
	goto bD
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5031(m, l0)
	a = m.M
	bB = b
	goto k
h:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cM == 0 {
		goto v
	}
	lB = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lB {
		goto v
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lC
	if lC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
v:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cN == 0 {
		goto w
	}
	lD = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < lD {
		goto w
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = lE
	if lE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
w:
	if Z == 0 {
		goto x
	}
	lF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < lF {
		goto x
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = lG
	if lG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
x:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cO == 0 {
		goto y
	}
	lH = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < lH {
		goto y
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = lI
	if lI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
y:
	ro = *(*int32)(unsafe.Add(a, uint32(bz)+88))
	if ro == 0 {
		goto u
	}
	lJ = m.G1
	Fn5140(m)
	a = m.M
	Fn5010(m, lJ+44978, bA, lJ+1176)
	a = m.M
	goto u
a:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cL == 0 {
		bz = d
		Z = e
		bA = f
		goto h
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lz {
		bz = d
		Z = e
		bA = f
		goto h
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lA
	if lA != 0 {
		bz = d
		Z = e
		bA = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	bz = d
	Z = e
	bA = f
	goto h
f:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cq == 0 {
		goto z
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < j1 {
		goto z
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = j2
	if j2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
z:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j3
	cr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cr == j3 {
		goto A
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < j4 {
		goto A
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = j5
	if j5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
A:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = j6
	if K == j6 {
		goto B
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < j7 {
		goto B
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = j8
	if j8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cs == 0 {
		goto C
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < j9 {
		goto C
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ka
	if ka != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
C:
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = kb
	kc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	qF = m.G65
	if kc == kb {
		O = l1
		Y = H
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	T = *(*int32)(unsafe.Add(a, uint32(qF)))
	if at == T {
		goto D
	}
	qG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(qG)+84))
	if kd&67108864 == 0 {
		goto bE
	}
	qH = Fn5022(m, at, T)
	a = m.M
	eg = qH
al:
	if eg == 0 {
		O = l1
		Y = H
		goto l
	}
D:
	ki = m.G1
	Fn5010(m, ki+44883, H, ki+1176)
	a = m.M
	Fn5011(m, l1, b+164, b+160, b+156)
	a = m.M
	eh = *(*int32)(unsafe.Add(a, uint32(b)+160))
	kj = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < kj {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = kj + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eh
	qP = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[34])))
	ei = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qQ = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(qQ)+72))
	if kl == 0 {
		goto bG
	}
	qR = m.T0[kl].(func(*base.Module, int32, int32) int32)(m, ei, kk)
	a = m.M
	o = qR
bH:
	km = 274
	if o != 0 {
		goto bI
	}
	W = 0
	X = km
e:
	rj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	au = W
	cC = X
	av = rj
E:
	aX = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	if av == cD {
		goto F
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < k0 {
		goto F
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = k1
	if k1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
F:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k2
	if au == k2 {
		goto G
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < k3 {
		goto G
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = k4
	if k4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
G:
	k5 = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	N = *(*int32)(unsafe.Add(a, uint32(k5)))
	eu = 0
	*(*int32)(unsafe.Add(a, uint32(k5))) = eu
	if N == eu {
		goto bJ
	}
	rk = m.G5
	if N != rk {
		goto bK
	}
bJ:
	if N == 0 {
		goto H
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < k6 {
		goto H
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = k7
	if k7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
H:
	la = 0
	bw = la
	bx = la
	lb = eu
bL:
	Fn5011(m, aX, b+140, b+136, b+132)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lc = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < lc {
		goto am
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = ld
	if ld != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
am:
	le = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(aX)+92))
	cE = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lb
	if cE == le {
		goto I
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < lg {
		goto I
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = lh
	if lh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
I:
	if bx == 0 {
		goto J
	}
	li = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < li {
		goto J
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = lj
	if lj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
J:
	if bw == 0 {
		goto K
	}
	lk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < lk {
		goto K
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = ll
	if ll != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
K:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cG == 0 {
		goto an
	}
	rl = *(*int32)(unsafe.Add(a, uint32(cG)+20))
	if rl == aY {
		goto an
	}
	rm = m.Env.PyException_SetTraceback(m, cG, aY)
	a = m.M
an:
	cH = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	*(*int32)(unsafe.Add(a, uint32(aX)+88)) = cG
	if cH == 0 {
		goto L
	}
	lm = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < lm {
		goto L
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ln
	if ln != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
L:
	if cF == 0 {
		goto M
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lo {
		goto M
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = lp
	if lp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
M:
	if aY == 0 {
		goto N
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < lq {
		goto N
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = lr
	if lr != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
N:
	ey = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ey
	O = aX
	Y = cC
l:
	ls = *(*int32)(unsafe.Add(a, uint32(O)+92))
	cI = *(*int32)(unsafe.Add(a, uint32(ls)))
	rn = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(ls))) = rn
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cI == 0 {
		goto O
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lt {
		goto O
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lu
	if lu != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
O:
	if cK == 0 {
		goto P
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lv {
		goto P
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lw
	if lw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
P:
	by = 0
	if cJ == by {
		d = O
		e = by
		f = Y
		goto a
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lx {
		d = O
		e = by
		f = Y
		goto a
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ly
	if ly != 0 {
		d = O
		e = by
		f = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	d = O
	e = by
	f = Y
	goto a
ao:
	j0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j0
	H = jZ
	K = j0
	goto f
b:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cp == 0 {
		goto Q
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jU {
		goto Q
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jV
	if jV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
Q:
	jW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jW
	if i == jW {
		H = h
		K = j
		goto f
	}
	jX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jX {
		H = h
		K = j
		goto f
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jY
	if jY != 0 {
		H = h
		K = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	H = h
	K = j
	goto f
d:
	jT = 0
	h = G
	i = jT
	j = jT
	goto b
m:
	m.Env.PyErr_Clear(m)
	a = m.M
	jA = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jA {
		goto ap
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jB
	if jB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ap:
	cl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	jC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < jC {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = jC + 1
bM:
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cl
	qr = m.G1
	qs = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[35])))
	br = m.Env.PyObject_VectorcallMethod(m, qs, b+120, int32(-2147483647), cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = br
	Fn4996(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cm
	if br != 0 {
		goto bN
	}
	h = 271
	i = cm
	j = 0
	goto b
aq:
	jz = 0
	h = 263
	i = jz
	j = jz
	goto b
c:
	h = k
	i = l
	j = 0
	goto b
ar:
	h = 265
	i = jy
	j = 0
	goto b
n:
	gQ = l2
	bh = bO
	aD = bP
	p = bQ
	q = bR
	an = bS
	ao = bT
	ap = bU
	aq = bV
o:
	switch bh {
	case 0:
		goto bO
	case 1:
		goto bP
	case 2:
		goto bQ
	default:
	}
	if aq != 0 {
		goto bR
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pK = m.G20
	iw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if pJ != pK {
		goto bS
	}
	if iw <= ap {
		goto p
	}
	pL = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dU = *(*int32)(unsafe.Add(a, uint32(pL+ap<<2)))
	ix = *(*int32)(unsafe.Add(a, uint32(dU)))
	if ix < 1073741824 {
		iz = ix
		dW = dU
		goto as
	}
	dX = dU
at:
	iA = dX
	bo = ap + 1
bT:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = iA
	if cf == 0 {
		goto R
	}
	iB = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < iB {
		goto R
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iC
	if iC != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
R:
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iD
	pM = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[36])))
	if pN == iD {
		ch = cg
		goto bU
	}
	pO = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(pO)+uint32(_consts[37])))
	pP = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(pP)+72))
	if iF == 0 {
		goto bV
	}
	pQ = m.T0[iF].(func(*base.Module, int32, int32) int32)(m, cg, iE)
	a = m.M
	A = pQ
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
	dZ = 267
	if A == 0 {
		G = dZ
		goto d
	}
	pV = m.G11
	if A == pV {
		goto au
	}
	pW = m.G12
	if A == pW {
		goto au
	}
	pX = m.G5
	if A != pX {
		goto bX
	}
au:
	pY = m.G11
	iK = base.B2i32(A == pY)
bY:
	iL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iL {
		goto av
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iM
	if iM != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
av:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	if iK == d0 {
		goto bZ
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ch = pZ
bU:
	p0 = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[37])))
	p1 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(p1)+72))
	if iO == 0 {
		goto b0
	}
	p2 = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, ch, iN)
	a = m.M
	B = p2
b1:
	d1 = 268
	if B == 0 {
		G = d1
		goto d
	}
	iP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iP {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = iP + 1
b2:
	iQ = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = p4
	p5 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = B
	aN = m.Env.PyObject_VectorcallMethod(m, p5, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	iR = *(*int32)(unsafe.Add(a, uint32(B)))
	if iR < 1073741824 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
S:
	if aN == 0 {
		G = d1
		goto d
	}
	iV = Fn5139(m, l0, aN, b+172)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iW {
		goto aw
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iX
	if iX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aw:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iY
	if iV == 1 {
		goto b4
	}
	if iV != 0 {
		h = d1
		i = iY
		j = 0
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	iZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < iZ {
		aO = b + 172
		aP = q
		aQ = bo
		aR = aq
		goto i
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = i0
	i1 = b + 172
	if i0 != 0 {
		aO = i1
		aP = q
		aQ = bo
		aR = aq
		goto i
	}
	i2 = d3
	i3 = i1
	i4 = q
	i5 = bo
	i6 = aq
b5:
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
	aO = i3
	aP = i4
	aQ = i5
	aR = i6
i:
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	bh = 3
	q = aP
	ap = aQ
	aq = aR
	goto o
ax:
	mo = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[40])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	mp = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if eM == 0 {
		goto b6
	}
	mq = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, cU, eL)
	a = m.M
	I = mq
b7:
	D = 235
	if I != 0 {
		goto b8
	}
	d = l1
	e = 0
	f = D
	goto a
b9:
	bO = 3
	bP = g
	bQ = g
	bR = eK
	bS = g
	bT = g
	bU = mn
	bV = mm
	goto n
ca:
	bO = 2
	bP = g
	bQ = eJ
	bR = g
	bS = mh
	bT = mg
	bU = g
	bV = g
	goto n
bC:
	mi = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cT
	mj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lO = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = lO
	mk = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ml = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mi
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = mj
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ml
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = mk
	if l2 == cT {
		goto cb
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mn = *(*int32)(unsafe.Add(a, uint32(c)+72))
	goto b9
bB:
	mc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cS
	md = *(*int32)(unsafe.Add(a, uint32(c)+60))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	lN = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = lN
	me = *(*int32)(unsafe.Add(a, uint32(c)+68))
	mf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = mc
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eJ
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = md
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mf
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = me
	if l2 == cS {
		jy = cS
		goto ar
	}
	mg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	goto ca
bA:
	l3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+52))
	lM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = lM
	l4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	l5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l4
	if l2 != 0 {
		goto cc
	}
	aw = 0
	a0 = 256
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eF == aw {
		k = a0
		l = aw
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	if a1 == 0 {
		k = a0
		l = aw
		goto c
	}
	l6 = m.G76
	eG = *(*int32)(unsafe.Add(a, uint32(l6)))
	if a1 == eG {
		aS = bC
		goto m
	}
	l7 = m.G37
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	l9 = m.G39
	if a1 == l8 {
		k = a0
		l = aw
		goto c
	}
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	if a1 == ma {
		k = a0
		l = aw
		goto c
	}
	eH = 0
	mb = Fn5052(m, a1, eG)
	a = m.M
	if mb == eH {
		h = a0
		i = aw
		j = eH
		goto b
	}
	aS = bC
	goto m
bz:
	lR = m.G5
	if l2 == lR {
		goto cd
	}
	cP = 0
	ez = 233
	if l2 == cP {
		d = l1
		e = cP
		f = ez
		goto a
	}
	lS = m.G1
	lT = m.G13
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	m.Env.PyErr_SetString(m, lU, lS+48817)
	a = m.M
	d = l1
	e = cP
	f = ez
	goto a
cd:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eA
	eB = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[41])))
	cQ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[42])))
	lW = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, lV, cQ, lW)
	a = m.M
	if aZ == eA {
		goto ce
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eC {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eC + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aZ
	P = aZ
	goto ax
ce:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto ay
	}
	lX = m.G15
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	lZ = m.Env.PyErr_GivenExceptionMatches(m, eD, lY)
	a = m.M
	if lZ != 0 {
		goto cg
	}
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eE
	d = l1
	e = eE
	f = 235
	goto a
ay:
	cR = Fn5021(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cR
	if cR != 0 {
		P = cR
		goto ax
	}
	d = l1
	e = 0
	f = 235
	goto a
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
cc:
	eI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eI {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eI + 1
ch:
	bO = 1
	bP = bC
	bQ = g
	bR = g
	bS = g
	bT = g
	bU = g
	bV = g
	goto n
cb:
	h = 268
	i = cT
	j = 0
	goto b
b6:
	mr = m.Env.PyObject_GetAttr(m, cU, eL)
	a = m.M
	I = mr
	goto b7
b8:
	eN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ms = m.G9
	mt = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[43])))
	if eN == ms {
		goto ci
	}
	mu = m.G22
	if eN != mu {
		goto cj
	}
ci:
	mv = m.Env.PyDict_GetItemRef(m, I, a2, b+120)
	a = m.M
	if mv != 0 {
		goto j
	}
	mw = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(mw)+87)))
	if mx&4 == 0 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	a3 = m.Env.PyTuple_Pack(m, int32(1), b+112)
	a = m.M
	if a3 == 0 {
		goto j
	}
	my = m.G46
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	m.Env.PyErr_SetObject(m, mz, a3)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eO {
		goto j
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eP
	if eP != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Q = mA
az:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Q
	if Q == 0 {
		d = l1
		e = I
		f = D
		goto a
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eQ {
		goto aA
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eR
	if eR != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aA:
	mF = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mG = m.G28
	if mF == mG {
		goto cl
	}
	ax = 0
	eW = P
	eX = -2147483647
	eY = b + 124
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	n = Fn5017(m, eW, eY, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n
	if ax == 0 {
		goto T
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eZ {
		goto T
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = e0
	if e0 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < e1 {
		goto aB
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = e2
	if e2 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e3 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < e3 {
		goto aC
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = e4
	if e4 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aC:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a4
	if n == a4 {
		d = l1
		e = a4
		f = D
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mH = m.G21
	if e5 == mH {
		goto cn
	}
	mI = m.G20
	if e5 != mI {
		goto co
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e6 != 2 {
		a5 = e6
		goto aD
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(e7)))
	e8 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < e8 {
		e9 = e7
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = e8 + 1
	mJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e9 = mJ
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e9)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < fa {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = fa + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bG
	a8 = bF
	a9 = bG
aE:
	fg = *(*int32)(unsafe.Add(a, uint32(n)))
	if fg <= 1073741823 {
		goto cr
	}
	bb = b + 168
	bc = a8
	az = a9
q:
	fy = b + 124
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(bb))) = c0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c0
	mY = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c1 = mY
cs:
	aa = *(*int32)(unsafe.Add(a, uint32(c1)))
	if aa == 0 {
		goto ct
	}
	mZ = m.G5
	if aa != mZ {
		goto cu
	}
ct:
	fz = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	if fz != 0 {
		c1 = fz
		goto cs
	}
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2
	ab = c2
	bd = az
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	m2 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[44])))
	fC = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+52))
	fE = *(*int32)(unsafe.Add(a, uint32(fC)+56))
	if fE == 0 {
		goto aF
	}
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	if fF == 0 {
		goto aF
	}
	m3 = m.T0[fF].(func(*base.Module, int32, int32) int32)(m, bd, c4)
	a = m.M
	bH = m3
aG:
	if bH != 0 {
		goto cw
	}
	ac = 0
	Fn4996(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ac
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn4996(m, m7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ac
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn4996(m, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ac
	Fn4996(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ac
	m9 = m.G46
	na = *(*int32)(unsafe.Add(a, uint32(m9)))
	nb = Fn5009(m, l1, na)
	a = m.M
	if nb != 0 {
		goto cx
	}
	bL = 237
U:
	nk = *(*int32)(unsafe.Add(a, uint32(b)+152))
	nl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn5012(m, l1, nk, nl, ab)
	a = m.M
	d = l1
	e = ac
	f = bL
	goto a
cj:
	mE = m.Env.PyObject_GetItem(m, I, a2)
	a = m.M
	Q = mE
	goto az
j:
	mD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Q = mD
	goto az
ck:
	mB = m.G46
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	m.Env.PyErr_SetObject(m, mC, a2)
	a = m.M
	goto j
cl:
	bD = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < eS {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = eS + 1
cy:
	eT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eT {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = eT + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bE
	eU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eU {
		goto aH
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = eV
	if eV != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aH:
	ax = bD
	eW = bE
	eX = 2
	eY = b + 120
	goto cm
aI:
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	bb = fu
	bc = fw
	az = fx
	goto q
cr:
	fs = fg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fs
	ft = b + 168
	if fs != 0 {
		bb = ft
		bc = a8
		az = a9
		goto q
	}
	fu = ft
	fv = n
	fw = a8
	fx = a9
	goto aI
co:
	t = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = t
	if t == 0 {
		d = l1
		e = a4
		f = D
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fh {
		goto aJ
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fi
	if fi != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aJ:
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	mR = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(mR)+112))
	ay = m.T0[cY].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ay
	if ay == cX {
		fj = cX
		goto cA
	}
	ba = m.T0[cY].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ba
	if ba != 0 {
		goto cB
	}
	fj = 1
cA:
	fk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fk {
		goto aK
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fl
	if fl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aK:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cZ
	mS = Fn5151(m)
	a = m.M
	if mS != 0 {
		d = l1
		e = cZ
		f = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fj
	fm = m.G1
	if ay != 0 {
		goto cC
	}
	fn = 18628
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fm + fn
	mT = m.G38
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = m.Env.PyErr_Format(m, mU, fm+37992, b+96)
	a = m.M
	d = l1
	e = cZ
	f = D
	goto a
cE:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a6
	fe = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < fe {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = fe + 1
cF:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a7
	ff = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ff {
		a8 = a6
		a9 = a7
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = ff + 1
	a8 = a6
	a9 = a7
	goto aE
aD:
	if a5 < 3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	mK = m.G1
	mL = m.G38
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_Format(m, mM, mK+88972, b+64)
	a = m.M
	d = l1
	e = a4
	f = D
	goto a
cn:
	fb = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fb == 2 {
		goto cE
	}
	a5 = fb
	goto aD
cG:
	cW = 0
	if a5 < cW {
		d = l1
		e = cW
		f = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	fc = m.G1
	if a5 != 0 {
		goto cH
	}
	fd = 18628
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fc + fd
	mO = m.G38
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = m.Env.PyErr_Format(m, mP, fc+37992, b+80)
	a = m.M
	d = l1
	e = cW
	f = D
	goto a
cH:
	fd = 89434
	goto cI
cB:
	fo = 0
	mW = m.T0[cY].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	mX = Fn5152(m, mW)
	a = m.M
	if mX < fo {
		d = l1
		e = fo
		f = D
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(t)))
	if fp <= 1073741823 {
		goto cJ
	}
	bb = b + 164
	bc = ay
	az = ba
	goto q
cC:
	fn = 89434
	goto cD
cJ:
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fq
	fr = b + 164
	if fq == 0 {
		fu = fr
		fv = t
		fw = ay
		fx = ba
		goto aI
	}
	bb = fr
	bc = ay
	az = ba
	goto q
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aa
	fA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fA {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fA + 1
cK:
	c3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c3
	fB = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fB {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = fB + 1
cL:
	m0 = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ab = m0
	bd = m1
	goto cv
aF:
	if fD == 0 {
		goto cM
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(fD)+12))
	if m4 != 0 {
		m5 = Fn5153(m, bd, c4)
		a = m.M
		bH = m5
		goto aG
	}
cM:
	m6 = Fn5154(m, bd, c4)
	a = m.M
	bH = m6
	goto aG
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ad
	if ad == 0 {
		d = l1
		e = bK
		f = E
		goto a
	}
	dc = 0
	nn = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[45])))
	np = m.Env.PyDict_SetItem(m, x, no, ad)
	a = m.M
	if np < dc {
		d = l1
		e = dc
		f = E
		goto a
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < f1 {
		goto aM
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = f2
	if f2 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aM:
	nq = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[46])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nr = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if f4 == 0 {
		goto cN
	}
	ns = m.T0[f4].(func(*base.Module, int32, int32) int32)(m, dd, f3)
	a = m.M
	ae = ns
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ae
	if ae != 0 {
		goto cP
	}
	d = l1
	e = dc
	f = 244
	goto a
cQ:
	nm = m.Env.PyObject_GetAttr(m, c5, fP)
	a = m.M
	ad = nm
	goto aL
cx:
	c6 = m.G1
	Fn5010(m, c6+44883, 237, c6+1176)
	a = m.M
	Fn5011(m, l1, b+168, b+156, b+160)
	a = m.M
	c7 = 239
	nf = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[47])))
	R = Fn5006(m, nf)
	a = m.M
	if R == 0 {
		bL = c7
		goto U
	}
	ng = *(*int32)(unsafe.Add(a, uint32(R)+4))
	nh = m.G28
	if ng == nh {
		goto cR
	}
	be = R
	fV = -2147483647
	da = 0
	fW = fy
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = da
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = nj
	aA = Fn5017(m, be, fW, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aA
	Fn4996(m, da)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fX {
		goto aN
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = fY
	if fY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aN:
	if aA == 0 {
		bL = c7
		goto U
	}
	db = 0
	Fn5051(m, aA, db, db, db)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fZ {
		goto aO
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = f0
	if f0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	bL = c7
	goto U
cw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bH
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fG
	bI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bI == fG {
		goto V
	}
	fH = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < fH {
		goto V
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = fI
	if fI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
V:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fJ
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bJ == fJ {
		goto W
	}
	fK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < fK {
		goto W
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = fL
	if fL != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
W:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bK
	if ab == bK {
		goto X
	}
	fM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fM {
		goto X
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fN
	if fN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
X:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fO
	x = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	E = 243
	if x == fO {
		d = l1
		e = bK
		f = E
		goto a
	}
	nc = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[45])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nd = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(nd)+72))
	if fQ == 0 {
		goto cQ
	}
	ne = m.T0[fQ].(func(*base.Module, int32, int32) int32)(m, c5, fP)
	a = m.M
	ad = ne
	goto aL
cR:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fR {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = fR + 1
cT:
	fS = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < fS {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = fS + 1
cU:
	fT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fT {
		goto aP
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fU
	if fU != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aP:
	be = c8
	fV = 2
	da = c9
	fW = b + 120
	goto cS
cN:
	nt = m.Env.PyObject_GetAttr(m, dd, f3)
	a = m.M
	ae = nt
	goto cO
cP:
	de = 0
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[46])))
	nw = m.Env.PyDict_SetItem(m, x, nv, ae)
	a = m.M
	if nw < de {
		d = l1
		e = de
		f = E
		goto a
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f5 {
		goto aQ
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f6
	if f6 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aQ:
	nx = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[49])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ny = *(*int32)(unsafe.Add(a, uint32(df)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(ny)+72))
	if f8 == 0 {
		goto cV
	}
	nz = m.T0[f8].(func(*base.Module, int32, int32) int32)(m, df, f7)
	a = m.M
	af = nz
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	if af != 0 {
		goto cX
	}
	d = l1
	e = de
	f = 245
	goto a
cV:
	nA = m.Env.PyObject_GetAttr(m, df, f7)
	a = m.M
	af = nA
	goto cW
cX:
	dg = 0
	nB = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[49])))
	nD = m.Env.PyDict_SetItem(m, x, nC, af)
	a = m.M
	if nD < dg {
		d = l1
		e = dg
		f = E
		goto a
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f9 {
		goto aR
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ga
	if ga != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aR:
	nE = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[50])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nF = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(nF)+72))
	if gc == 0 {
		goto cY
	}
	nG = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, dh, gb)
	a = m.M
	ag = nG
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	if ag != 0 {
		goto c0
	}
	d = l1
	e = dg
	f = 246
	goto a
cY:
	nH = m.Env.PyObject_GetAttr(m, dh, gb)
	a = m.M
	ag = nH
	goto cZ
c0:
	di = 0
	nI = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[50])))
	nK = m.Env.PyDict_SetItem(m, x, nJ, ag)
	a = m.M
	if nK < di {
		d = l1
		e = di
		f = E
		goto a
	}
	gd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gd {
		goto aS
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ge
	if ge != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aS:
	nL = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[51])))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nM = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if gg == 0 {
		goto c1
	}
	nN = m.T0[gg].(func(*base.Module, int32, int32) int32)(m, dj, gf)
	a = m.M
	ah = nN
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ah
	if ah != 0 {
		goto c3
	}
	d = l1
	e = di
	f = 247
	goto a
c1:
	nO = m.Env.PyObject_GetAttr(m, dj, gf)
	a = m.M
	ah = nO
	goto c2
c3:
	dk = 0
	nP = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[51])))
	nR = m.Env.PyDict_SetItem(m, x, nQ, ah)
	a = m.M
	if nR < dk {
		d = l1
		e = dk
		f = E
		goto a
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gh {
		goto aT
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gi
	if gi != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aT:
	nS = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[52])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+48))
	nT = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if gk == 0 {
		goto c4
	}
	nU = m.T0[gk].(func(*base.Module, int32, int32) int32)(m, dl, gj)
	a = m.M
	ai = nU
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	if ai != 0 {
		goto c6
	}
	d = l1
	e = dk
	f = 248
	goto a
c4:
	nV = m.Env.PyObject_GetAttr(m, dl, gj)
	a = m.M
	ai = nV
	goto c5
c6:
	dm = 0
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[52])))
	nY = m.Env.PyDict_SetItem(m, x, nX, ai)
	a = m.M
	if nY < dm {
		d = l1
		e = dm
		f = E
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gl {
		goto aU
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gm
	if gm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aU:
	nZ = m.G1
	gn = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[53])))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	n0 = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(n0)+72))
	if gp == 0 {
		goto c7
	}
	n1 = m.T0[gp].(func(*base.Module, int32, int32) int32)(m, dn, gn)
	a = m.M
	aj = n1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	if aj != 0 {
		goto c9
	}
	d = l1
	e = dm
	f = 249
	goto a
c7:
	n2 = m.Env.PyObject_GetAttr(m, dn, gn)
	a = m.M
	aj = n2
	goto c8
c9:
	do = 0
	n3 = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[53])))
	n5 = m.Env.PyDict_SetItem(m, x, n4, aj)
	a = m.M
	if n5 < do {
		d = l1
		e = do
		f = E
		goto a
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gq {
		goto aV
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gr
	if gr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aV:
	n6 = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[54])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	n7 = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gt == 0 {
		goto da
	}
	n8 = m.T0[gt].(func(*base.Module, int32, int32) int32)(m, dp, gs)
	a = m.M
	ak = n8
db:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ak
	if ak != 0 {
		goto dc
	}
	d = l1
	e = do
	f = 250
	goto a
da:
	n9 = m.Env.PyObject_GetAttr(m, dp, gs)
	a = m.M
	ak = n9
	goto db
dc:
	gu = 0
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[54])))
	oc = m.Env.PyDict_SetItem(m, x, ob, ak)
	a = m.M
	if oc < gu {
		d = l1
		e = gu
		f = E
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < gv {
		goto aW
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gw
	if gw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = x
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gx
	Fn5008(m, l1, b+144, b+148, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gx
	od = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[55])))
	S = Fn5006(m, oe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = S
	if S == 0 {
		jZ = 254
		goto ao
	}
	of = m.G1
	gy = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[56])))
	og = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if gz == 0 {
		goto dd
	}
	oh = m.T0[gz].(func(*base.Module, int32, int32) int32)(m, S, gy)
	a = m.M
	F = oh
de:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = F
	gA = 254
	if F == 0 {
		G = gA
		goto d
	}
	gB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gB {
		goto aX
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gC
	if gC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	oj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ok = m.G28
	if oj == ok {
		goto df
	}
	al = F
	bf = 0
	bM = -2147483646
	bN = fy
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bf
	rq = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+124)) = rq
	gH = Fn5017(m, al, bN, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gH
	Fn4996(m, bf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gI {
		ds = gH
		goto dg
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gJ
	if gJ != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
dh:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ds = ol
dg:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bg
	if ds == bg {
		k = gA
		l = bg
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ds
	om = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[57])))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	on = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if gL == 0 {
		goto di
	}
	oo = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, dt, gK)
	a = m.M
	am = oo
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	gM = 256
	if am == 0 {
		k = gM
		l = bg
		goto c
	}
	du = Fn5141(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = du
	gN = 0
	if du == gN {
		h = gM
		i = bg
		j = gN
		goto b
	}
	gO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gO {
		goto aY
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = gP
	if gP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aY:
	bO = 0
	bP = du
	bQ = g
	bR = g
	bS = g
	bT = g
	bU = g
	bV = g
	goto n
dd:
	oi = m.Env.PyObject_GetAttr(m, S, gy)
	a = m.M
	F = oi
	goto de
df:
	aB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gD {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = gD + 1
dk:
	gE = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gE {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gE + 1
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aC
	dq = 3
	dr = b + 120
	gF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gF {
		al = aC
		bf = aB
		bM = dq
		bN = dr
		goto Y
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gG
	if gG != 0 {
		al = aC
		bf = aB
		bM = dq
		bN = dr
		goto Y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	al = aC
	bf = aB
	bM = dq
	bN = dr
	goto Y
di:
	op = m.Env.PyObject_GetAttr(m, dt, gK)
	a = m.M
	am = op
	goto dj
dm:
	gQ = ov
	bh = 1
	goto o
dn:
	bh = 0
	aD = qm
	goto o
bZ:
	qp = m.G50
	qq = *(*int32)(unsafe.Add(a, uint32(qp)))
	ck = 0
	Fn5051(m, qq, ck, ck, ck)
	a = m.M
	h = dZ
	i = d0
	j = ck
	goto b
do:
	qn = m.G50
	qo = *(*int32)(unsafe.Add(a, uint32(qn)))
	cj = 0
	Fn5051(m, qo, cj, cj, cj)
	a = m.M
	h = dN
	i = dO
	j = cj
	goto b
p:
	i9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < i9 {
		goto aZ
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ja
	if ja != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aZ:
	jb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jb
	qa = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[58])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qb = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	jd = *(*int32)(unsafe.Add(a, uint32(qb)+72))
	if jd == jb {
		goto dp
	}
	qc = m.T0[jd].(func(*base.Module, int32, int32) int32)(m, d4, jc)
	a = m.M
	C = qc
dq:
	je = 269
	if C == 0 {
		G = je
		goto d
	}
	jf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jf {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = jf + 1
dr:
	jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jg
	qe = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = C
	bp = m.Env.PyObject_VectorcallMethod(m, qf, b+120, int32(-2147483647), jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bp
	jh = *(*int32)(unsafe.Add(a, uint32(C)))
	if jh < 1073741824 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
Z:
	if bp == 0 {
		G = je
		goto d
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jl {
		goto a0
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jm
	if jm != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a0:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jn
	qg = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(qg)+uint32(_consts[60])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qh = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(qh)+72))
	if jp == jn {
		goto dt
	}
	qi = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, d6, jo)
	a = m.M
	w = qi
du:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = w
	jq = 270
	if w == 0 {
		G = jq
		goto d
	}
	jr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jr {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = jr + 1
dv:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d7
	qk = m.G1
	ql = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	bq = m.Env.PyObject_VectorcallMethod(m, ql, b+120, int32(-2147483647), d7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bq
	js = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < js {
		goto aa
	}
	d8 = js + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = d8
	if d8 != 0 {
		ju = d8
		goto dw
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jt {
		goto aa
	}
	ju = jt
dw:
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jv
	if jv != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d9
	if bq == d9 {
		h = jq
		i = d7
		j = d9
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jw {
		goto a1
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jx
	if jx != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
a1:
	qm = *(*int32)(unsafe.Add(a, uint32(b)+164))
	goto dn
dx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = q
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = p6
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = p7
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = p9
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bo
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ci == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < i7 {
		goto ab
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = i8
	if i8 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	bB = b
	goto k
r:
	ik = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ik {
		goto a2
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = il
	if il != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a2:
	pB = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[60])))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pC = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	in = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if in == 0 {
		goto dy
	}
	pD = m.T0[in].(func(*base.Module, int32, int32) int32)(m, dR, im)
	a = m.M
	s = pD
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = s
	ca = 0
	dS = 266
	if s == ca {
		k = dS
		l = ca
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(s)+4))
	pF = m.G20
	if io == pF {
		goto dA
	}
	pG = m.G21
	if io != pG {
		goto dB
	}
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = s
	ip = *(*int32)(unsafe.Add(a, uint32(s)))
	if ip <= 1073741823 {
		goto dC
	}
	aO = b + 156
	aP = s
	aQ = 0
	aR = 0
	goto i
dD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
g:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	bh = 2
	p = aK
	an = aL
	ao = aM
	goto o
a3:
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
	aJ = ig
	aK = ih
	aL = ii
	aM = ij
	goto g
bQ:
	if ao != 0 {
		goto dE
	}
	oR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	oS = m.G20
	hh = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if oR != oS {
		goto dF
	}
	if hh <= an {
		goto r
	}
	oT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(oT+an<<2)))
	hi = *(*int32)(unsafe.Add(a, uint32(dz)))
	if hi < 1073741824 {
		dB = dz
		hk = hi
		goto a4
	}
	b1 = dz
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b1
	u = b1
	bl = an + 1
dG:
	hl = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oU = m.G21
	if hl == oU {
		goto dH
	}
	oV = m.G20
	if hl != oV {
		goto dI
	}
	hm = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hm != 2 {
		bm = hm
		goto a6
	}
	hn = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < ho {
		hp = hn
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = ho + 1
	oW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	hp = oW
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(hp)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(dE)))
	if hq <= 1073741823 {
		hy = hq
		dI = dE
		goto a7
	}
	dJ = dE
a8:
	hz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < hz {
		goto a9
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = hA
	if hA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	b3 = dJ
	b4 = o7
ac:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b4
	if b5 == 0 {
		goto ad
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < hL {
		goto ad
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = hM
	if hM != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b3
	hN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hN
	if b6 == hN {
		goto ae
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hO {
		goto ae
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = hP
	if hP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ae:
	pf = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	pg = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[36])))
	if pg == 0 {
		b8 = b7
		goto dK
	}
	ph = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[37])))
	pi = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if hR == 0 {
		goto dL
	}
	pj = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, b7, hQ)
	a = m.M
	y = pj
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = y
	dN = 264
	if y == 0 {
		G = dN
		goto d
	}
	pl = m.G11
	if y == pl {
		goto ba
	}
	pm = m.G12
	if y == pm {
		goto ba
	}
	pn = m.G5
	if y != pn {
		goto dN
	}
ba:
	po = m.G11
	hU = base.B2i32(y == po)
dO:
	hV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hV {
		goto bb
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hW
	if hW != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bb:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dO
	if hU == dO {
		goto do
	}
	pp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	b8 = pp
dK:
	pq = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[37])))
	pr = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(pr)+72))
	if hY == 0 {
		goto dP
	}
	ps = m.T0[hY].(func(*base.Module, int32, int32) int32)(m, b8, hX)
	a = m.M
	z = ps
dQ:
	if z != 0 {
		goto dR
	}
	jZ = 265
	goto ao
dS:
	g4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g4 {
		goto bc
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = g5
	if g5 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bc:
	oJ = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[58])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+48))
	oK = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(oK)+72))
	if g7 == 0 {
		goto dT
	}
	oL = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, dw, g6)
	a = m.M
	r = oL
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	dx = 263
	if r == 0 {
		k = dx
		l = bi
		goto c
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	oN = m.G20
	if g8 == oN {
		goto dV
	}
	oO = m.G21
	if g8 != oO {
		goto dW
	}
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = r
	g9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if g9 <= 1073741823 {
		goto dX
	}
	ha = 0
	aJ = b + 160
	aK = r
	aL = ha
	aM = ha
	goto g
dY:
	aG = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if g2 == aG {
		k = aF
		l = aG
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g2)+4))
	if bk == 0 {
		k = aF
		l = aG
		goto c
	}
	oD = m.G76
	g3 = *(*int32)(unsafe.Add(a, uint32(oD)))
	if bk == g3 {
		aS = aD
		goto m
	}
	oE = m.G37
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.G39
	if bk == oF {
		k = aF
		l = aG
		goto c
	}
	oH = *(*int32)(unsafe.Add(a, uint32(oG)))
	if bk == oH {
		k = aF
		l = aG
		goto c
	}
	oI = Fn5052(m, bk, g3)
	a = m.M
	if oI != 0 {
		aS = aD
		goto m
	}
	h = aF
	i = aG
	j = 0
	goto b
bP:
	oz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gQ
	Fn4996(m, oz)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ar
	gZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gZ {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = gZ + 1
dZ:
	oA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = oA
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ar
	bi = 0
	bj = m.Env.PyObject_VectorcallMethod(m, oC, b+120, int32(-2147483646), bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bj
	g0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < g0 {
		goto bd
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = g1
	if g1 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bj != 0 {
		goto dS
	}
	h = 257
	i = bi
	j = 0
	goto b
bO:
	gR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+40))
	if gS == 0 {
		goto d0
	}
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	if gT != 0 {
		goto d1
	}
d0:
	oq = *(*int32)(unsafe.Add(a, uint32(gR)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = oq
	or = m.G1
	os = m.G13
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = m.Env.PyErr_Format(m, ot, or+18426, b)
	a = m.M
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dv
	h = 256
	i = dv
	j = dv
	goto b
d1:
	aE = m.T0[gT].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aE
	aF = 256
	if aE == 0 {
		G = aF
		goto d
	}
	gU = Fn5139(m, l0, aE, b+172)
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gV {
		goto be
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gW
	if gW != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
be:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	if gU == 1 {
		goto d2
	}
	if gU != 0 {
		goto dY
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto dm
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aD
	ow = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ow
	ox = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ox
	oy = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = oy
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bW == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	gX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gX {
		goto af
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = gY
	if gY != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	bB = b
	goto k
dT:
	oM = m.Env.PyObject_GetAttr(m, dw, g6)
	a = m.M
	r = oM
	goto dU
bf:
	if dy <= 1073741823 {
		goto d3
	}
	aJ = b + 160
	aK = bY
	aL = bZ
	aM = b0
	goto g
dW:
	bX = m.Env.PyObject_GetIter(m, r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	if bX == 0 {
		k = dx
		l = bi
		goto c
	}
	hd = 0
	oP = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	he = *(*int32)(unsafe.Add(a, uint32(oP)+112))
	if he == hd {
		h = dx
		i = bi
		j = hd
		goto b
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(r)))
	dy = oQ
	bY = bX
	bZ = -1
	b0 = he
	goto bf
dX:
	hb = g9 + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = hb
	hc = 0
	dy = hb
	bY = r
	bZ = hc
	b0 = hc
	goto bf
d3:
	hf = dy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hf
	hg = b + 160
	if hf != 0 {
		aJ = hg
		aK = bY
		aL = bZ
		aM = b0
		goto g
	}
	ie = r
	ig = hg
	ih = bY
	ii = bZ
	ij = b0
	goto a3
dI:
	b2 = 263
	v = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if v == 0 {
		G = b2
		goto d
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hB = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < hB {
		goto bg
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = hC
	if hC != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bg:
	dL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dL
	o8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(o8)+112))
	aH = m.T0[dM].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aH
	if aH == dL {
		hD = dL
		goto d4
	}
	bn = m.T0[dM].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if bn != 0 {
		goto d5
	}
	hD = 1
d4:
	hE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hE {
		goto bh
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hF
	if hF != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bh:
	hG = 0
	o9 = Fn5151(m)
	a = m.M
	if o9 != 0 {
		k = b2
		l = hG
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hD
	hH = m.G1
	if aH != 0 {
		goto d6
	}
	hI = 18628
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hH + hI
	pa = m.G38
	pb = *(*int32)(unsafe.Add(a, uint32(pa)))
	pc = m.Env.PyErr_Format(m, pb, hH+37992, b+48)
	a = m.M
	h = b2
	i = hG
	j = 0
	goto b
a7:
	*(*int32)(unsafe.Add(a, uint32(dI))) = hy + 1
	dJ = dI
	goto a8
d8:
	dG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dG
	hw = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < hw {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = hw + 1
d9:
	dH = *(*int32)(unsafe.Add(a, uint32(u)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741824 <= hx {
		dJ = dH
		goto a8
	}
	hy = hx
	dI = dH
	goto a7
a6:
	if bm < 3 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	o0 = m.G1
	o1 = m.G38
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)))
	o3 = m.Env.PyErr_Format(m, o2, o0+88972, b+16)
	a = m.M
	goto aq
dH:
	hs = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if hs == 2 {
		goto d8
	}
	bm = hs
	goto a6
eb:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto r
	}
	oX = m.G37
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = Fn5052(m, hr, oY)
	a = m.M
	if oZ != 0 {
		goto dD
	}
	goto aq
dE:
	dC = m.T0[ao].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dC
	if dC == 0 {
		goto eb
	}
	u = dC
	bl = an
	goto dG
a4:
	*(*int32)(unsafe.Add(a, uint32(dB))) = hk + 1
	b1 = dB
	goto a5
dF:
	if hh <= an {
		goto r
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p+an<<2+16)))
	hj = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < hj {
		b1 = dA
		goto a5
	}
	dB = dA
	hk = hj
	goto a4
ea:
	dF = 0
	ht = 263
	if bm < dF {
		k = ht
		l = dF
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	hu = m.G1
	if bm != 0 {
		goto ec
	}
	hv = 18628
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hu + hv
	o4 = m.G38
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)))
	o6 = m.Env.PyErr_Format(m, o5, hu+37992, b+32)
	a = m.M
	k = ht
	l = dF
	goto c
ec:
	hv = 89434
	goto ed
d5:
	pd = m.T0[dM].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	pe = Fn5152(m, pd)
	a = m.M
	if pe < 0 {
		h = b2
		i = bn
		j = v
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < hJ {
		b3 = bn
		b4 = aH
		goto ac
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = hK
	if hK != 0 {
		b3 = bn
		b4 = aH
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b3 = bn
	b4 = aH
	goto ac
d6:
	hI = 89434
	goto d7
dL:
	pk = m.Env.PyObject_GetAttr(m, b7, hQ)
	a = m.M
	y = pk
	goto dM
dN:
	hS = 0
	hT = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if hT < hS {
		k = dN
		l = hS
		goto c
	}
	hU = hT
	goto dO
dP:
	pt = m.Env.PyObject_GetAttr(m, b8, hX)
	a = m.M
	z = pt
	goto dQ
dR:
	hZ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hZ {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hZ + 1
ee:
	pu = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = pu
	pv = m.G1
	pw = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	aI = m.Env.PyObject_VectorcallMethod(m, pw, b+120, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aI
	h0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h0 {
		goto ag
	}
	dP = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dP
	if dP != 0 {
		h2 = dP
		goto ef
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h1 {
		goto ag
	}
	h2 = h1
ef:
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h3
	if h3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if aI == 0 {
		h4 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+168)) = h4
		H = 265
		K = h4
		goto f
	}
	h5 = Fn5139(m, l0, aI, b+172)
	a = m.M
	h6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h6 {
		goto bi
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h7
	if h7 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bi:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = h8
	if h5 == 1 {
		goto eg
	}
	if h5 != 0 {
		jy = h8
		goto ar
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ib = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < ib {
		aJ = b + 172
		aK = p
		aL = bl
		aM = ao
		goto g
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = ic
	id = b + 172
	if ic != 0 {
		aJ = id
		aK = p
		aL = bl
		aM = ao
		goto g
	}
	ie = dQ
	ig = id
	ih = p
	ii = bl
	ij = ao
	goto a3
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = p
	px = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = px
	py = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = py
	pz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = pz
	pA = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = pA
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bl
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b9 == 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < h9 {
		goto ah
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ia
	if ia != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bB = b
	goto k
dy:
	pE = m.Env.PyObject_GetAttr(m, dR, im)
	a = m.M
	s = pE
	goto dz
bj:
	if 1073741823 < dT {
		aO = b + 156
		aP = cc
		aQ = cd
		aR = ce
		goto i
	}
	iu = dT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iu
	iv = b + 156
	if iu != 0 {
		aO = iv
		aP = cc
		aQ = cd
		aR = ce
		goto i
	}
	i2 = s
	i3 = iv
	i4 = cc
	i5 = cd
	i6 = ce
	goto b5
dB:
	cb = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cb
	if cb == 0 {
		k = dS
		l = ca
		goto c
	}
	is = 0
	pH = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	it = *(*int32)(unsafe.Add(a, uint32(pH)+112))
	if it == is {
		h = dS
		i = ca
		j = is
		goto b
	}
	pI = *(*int32)(unsafe.Add(a, uint32(s)))
	dT = pI
	cc = cb
	cd = -1
	ce = it
	goto bj
dC:
	iq = ip + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = iq
	ir = 0
	dT = iq
	cc = s
	cd = ir
	ce = ir
	goto bj
bV:
	pU = m.Env.PyObject_GetAttr(m, cg, iE)
	a = m.M
	A = pU
	goto bW
eh:
	iG = m.Env.PyErr_Occurred(m)
	a = m.M
	if iG == 0 {
		goto p
	}
	pR = m.G37
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = Fn5052(m, iG, pS)
	a = m.M
	if pT != 0 {
		goto dx
	}
	iH = 0
	h = 266
	i = iH
	j = iH
	goto b
bR:
	dY = m.T0[aq].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dY
	if dY == 0 {
		goto eh
	}
	iA = dY
	bo = ap
	goto bT
as:
	*(*int32)(unsafe.Add(a, uint32(dW))) = iz + 1
	dX = dW
	goto at
bS:
	if iw <= ap {
		goto p
	}
	dV = *(*int32)(unsafe.Add(a, uint32(q+ap<<2+16)))
	iy = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < iy {
		dX = dV
		goto at
	}
	iz = iy
	dW = dV
	goto as
bX:
	iI = 0
	iJ = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if iJ < iI {
		k = dZ
		l = iI
		goto c
	}
	iK = iJ
	goto bY
b0:
	p3 = m.Env.PyObject_GetAttr(m, ch, iN)
	a = m.M
	B = p3
	goto b1
b3:
	d2 = iR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d2
	if d2 == 0 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	iT = d2
ej:
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iU
	if iU != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto S
ei:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	iS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iS {
		goto S
	}
	iT = iS
	goto ej
dp:
	qd = m.Env.PyObject_GetAttr(m, d4, jc)
	a = m.M
	C = qd
	goto dq
ds:
	d5 = jh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = d5
	if d5 == 0 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	jj = d5
el:
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jk
	if jk != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto Z
ek:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ji {
		goto Z
	}
	jj = ji
	goto el
dt:
	qj = m.Env.PyObject_GetAttr(m, d6, jo)
	a = m.M
	w = qj
	goto du
bN:
	jD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jD {
		goto bk
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jE
	if jE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bk:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn4996(m, qt)
	a = m.M
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aT
	qu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4996(m, qu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aT
	qv = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn4996(m, qv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aT
	qw = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[62])))
	J = Fn5006(m, qx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = J
	if J == aT {
		jS = aT
		goto bl
	}
	qy = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[63])))
	ea = *(*int32)(unsafe.Add(a, uint32(c)+48))
	qz = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	if jG == 0 {
		goto em
	}
	qA = m.T0[jG].(func(*base.Module, int32, int32) int32)(m, ea, jF)
	a = m.M
	as = qA
en:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = as
	if as != 0 {
		goto eo
	}
	bz = l1
	Z = 0
	bA = 280
	goto h
ep:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ec
	Fn4996(m, qE)
	a = m.M
	goto u
bl:
	d = l1
	e = jS
	f = 280
	goto a
em:
	qB = m.Env.PyObject_GetAttr(m, ea, jF)
	a = m.M
	as = qB
	goto en
eo:
	qC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qD = m.G28
	if qC == qD {
		goto eq
	}
	eb = 0
	bs = J
	jL = b + 124
	jM = -2147483647
er:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	ec = Fn5017(m, bs, jL, jM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ec
	Fn4996(m, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	jN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jN {
		goto bm
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jO
	if jO != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bm:
	jP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jQ {
		goto bn
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jR
	if jR != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if ec != 0 {
		goto ep
	}
	jS = jP
	goto bl
eq:
	cn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(J)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jH {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = jH + 1
es:
	jI = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jI {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = jI + 1
et:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	jJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jJ {
		goto bo
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jK
	if jK != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bo:
	eb = cn
	bs = co
	jL = b + 120
	jM = 2
	goto er
bE:
	qI = *(*int32)(unsafe.Add(a, uint32(at)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+84))
	if -1 < qJ {
		goto s
	}
	if -1 < kd {
		goto s
	}
	qK = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if qK&1073741824 == 0 {
		goto s
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if qL&64 == 0 {
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(at)+172))
	if ed == 0 {
		goto eu
	}
	ke = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	if ke < 1 {
		O = l1
		Y = H
		goto l
	}
	ee = ed + 16
	kf = ke
ev:
	qM = *(*int32)(unsafe.Add(a, uint32(ee)))
	if qM == T {
		goto D
	}
	kg = kf + -1
	if kg == 0 {
		O = l1
		Y = H
		goto l
	}
	ee = ee + 4
	kf = kg
	goto ev
s:
	qO = m.Env.PyErr_GivenExceptionMatches(m, at, T)
	a = m.M
	eg = qO
	goto al
eu:
	ef = at
ew:
	if ef == 0 {
		goto ex
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ef)+128))
	if kh != T {
		ef = kh
		goto ew
	}
	goto D
ex:
	qN = m.G18
	eg = base.B2i32(T == qN)
	goto al
bG:
	qS = m.Env.PyObject_GetAttr(m, ei, kk)
	a = m.M
	o = qS
	goto bH
bI:
	kn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	qT = m.G20
	if kn == qT {
		goto ey
	}
	qU = m.G21
	if kn != qU {
		goto ez
	}
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	ko = *(*int32)(unsafe.Add(a, uint32(o)))
	if ko <= 1073741823 {
		goto eA
	}
	cx = 0
	U = o
	bt = 0
ai:
	L = cx
aj:
	if bt != 0 {
		goto eB
	}
	qX = *(*int32)(unsafe.Add(a, uint32(U)+4))
	qY = m.G20
	kt = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if qX != qY {
		goto eC
	}
	if kt <= L {
		goto t
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(U)+12))
	ek = *(*int32)(unsafe.Add(a, uint32(qZ+L<<2)))
	ku = *(*int32)(unsafe.Add(a, uint32(ek)))
	if ku < 1073741824 {
		kw = ku
		em = ek
		goto bp
	}
	en = ek
bq:
	cz = L + 1
	kR = en
eD:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = kR
	if cA == 0 {
		goto ak
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kS {
		goto ak
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = kT
	if kT != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ak:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kU = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kU {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = kU + 1
eE:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kV
	rh = m.G1
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aW
	cB = m.Env.PyObject_VectorcallMethod(m, ri, b+120, int32(-2147483647), kV)
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kW {
		goto br
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kX
	if kX != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
br:
	if cB != 0 {
		goto eF
	}
	W = 0
	X = 275
	goto e
bs:
	if 1073741823 < ej {
		cx = cu
		U = cv
		bt = cw
		goto ai
	}
	ks = ej + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ks
	if ks != 0 {
		cx = cu
		U = cv
		bt = cw
		goto ai
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	cx = cu
	U = cv
	bt = cw
	goto ai
ez:
	ct = m.Env.PyObject_GetIter(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ct
	if ct != 0 {
		goto eG
	}
	au = o
	cC = 274
	av = 0
	goto E
eA:
	kp = ko + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = kp
	kq = 0
	cu = kq
	ej = kp
	cv = o
	cw = kq
	goto bs
eG:
	qV = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	kr = *(*int32)(unsafe.Add(a, uint32(qV)+112))
	if kr == 0 {
		W = o
		X = 274
		goto e
	}
	qW = *(*int32)(unsafe.Add(a, uint32(o)))
	cu = -1
	ej = qW
	cv = ct
	cw = kr
	goto bs
t:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+168))
	kz = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < kz {
		goto bt
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = kA
	if kA != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bt:
	q3 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[65])))
	aU = Fn5006(m, q4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aU
	if aU != 0 {
		goto eH
	}
	kB = 0
	au = kB
	cC = 276
	av = kB
	goto E
eB:
	kx = m.T0[bt].(func(*base.Module, int32) int32)(m, U)
	a = m.M
	if kx != 0 {
		cz = L
		kR = kx
		goto eD
	}
	ky = m.Env.PyErr_Occurred(m)
	a = m.M
	if ky == 0 {
		goto t
	}
	q0 = m.G37
	q1 = *(*int32)(unsafe.Add(a, uint32(q0)))
	q2 = Fn5052(m, ky, q1)
	a = m.M
	if q2 != 0 {
		goto eI
	}
	W = 0
	X = km
	goto e
bp:
	*(*int32)(unsafe.Add(a, uint32(em))) = kw + 1
	en = em
	goto bq
eC:
	if kt <= L {
		goto t
	}
	el = *(*int32)(unsafe.Add(a, uint32(U+16+L<<2)))
	kv = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < kv {
		en = el
		goto bq
	}
	kw = kv
	em = el
	goto bp
eI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
eH:
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kC = m.Env.PyObject_IsInstance(m, q5, aU)
	a = m.M
	if kC == -1 {
		W = 0
		X = 276
		goto e
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < kD {
		goto bu
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kE
	if kE != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bu:
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ep
	if kC == ep {
		goto eJ
	}
	kF = 277
	q6 = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[47])))
	V = Fn5006(m, q7)
	a = m.M
	if V == 0 {
		W = ep
		X = kF
		goto e
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	q9 = m.G28
	if q8 == q9 {
		goto eK
	}
	kK = -2147483647
	bu = V
	es = 0
	kL = b + 124
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = es
	ra = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = rb
	aV = Fn5017(m, bu, kL, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aV
	Fn4996(m, es)
	a = m.M
	kM = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < kM {
		goto bv
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = kN
	if kN != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bv:
	if aV != 0 {
		goto eM
	}
	W = 0
	X = kF
	goto e
eJ:
	rd = m.Env.PyThreadState_Get(m)
	a = m.M
	re = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rf = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn5047(m, rd, re, rf, rg)
	a = m.M
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cy
	W = cy
	X = 278
	goto e
eK:
	eq = *(*int32)(unsafe.Add(a, uint32(V)+8))
	er = *(*int32)(unsafe.Add(a, uint32(V)+12))
	kG = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < kG {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = kG + 1
eN:
	kH = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < kH {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = kH + 1
eO:
	kI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < kI {
		goto bw
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = kJ
	if kJ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bw:
	kK = 2
	bu = eq
	es = er
	kL = b + 120
	goto eL
eM:
	et = 0
	rc = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Fn5051(m, aV, et, et, rc)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < kO {
		goto bx
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kP
	if kP != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bx:
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kQ
	au = kQ
	cC = 277
	av = et
	goto E
eF:
	kY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < kY {
		L = cz
		goto aj
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = kZ
	if kZ != 0 {
		L = cz
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
	L = cz
	goto aj
bK:
	ev = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k8 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < k8 {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = k8 + 1
eP:
	bv = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if bv != 0 {
		goto eQ
	}
	ew = 0
by:
	bw = ew
	bx = ev
	lb = N
	goto bL
eQ:
	k9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < k9 {
		ew = bv
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = k9 + 1
	ew = bv
	goto by
}
func Fn6544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, aK, b, e, aL, aM, H, aN, aO, aP, I, aQ, u, aR, l, J int32
	var K, aS, aT, aU, L, g, aV, aW, v, w, N, O, P, Q, h, f int32
	var R, S, aX, aY, aZ, a0, k, T, U, V, W, X, Y, Z, aa, s int32
	var d, ab, a1, a2, a3, ac, a4, a5, a6, ad, a7, a8, a9, ae, ba, bb int32
	var bc, n, bd, be, bf, bg, x, o, t, bh, bi, i, bj, bk, y, z int32
	var af, ag, ah, ai, aj, p, A, ak, bl, bm, j, al, am, bn, bo, B int32
	var C, an, ao, ap, aq, q, D, ar, as, bp, bq, br, r, at, au, av int32
	var aw, ax, E, ay, az, aA, aB, bs, aC, aD, aE, aF, F, aG, aH, c int32
	var bt, aI, bu, aJ int32
	G = 0
	aK = m.G0
	b = aK - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch aL {
	case 0:
		goto s
	case 1:
		goto t
	default:
		aJ = G
	}
u:
	m.G0 = b + 32
	return aJ
i:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aJ = bu
	goto u
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6341(m, l0)
	a = m.M
	goto i
a:
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bt == 0 {
		goto c
	}
	aI = m.G1
	Fn6537(m)
	a = m.M
	Fn6328(m, aI+29574, c, aI+2057)
	a = m.M
	goto c
v:
	if f == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	F = 79
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		c = F
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		c = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = F
	goto a
b:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		c = s
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = s
	goto a
w:
	Fn6351(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto i
d:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		goto c
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = aB + 1
	goto c
f:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aW = m.G28
	if aV == aW {
		goto x
	}
	h = g
	f = 0
	R = b | 4
	S = -2147483647
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aZ
	a0 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[69])))
	if k == 0 {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < T {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = T + 1
z:
	U = m.Env.PyObject_Vectorcall(m, h, R, S, k)
	a = m.M
	if f == 0 {
		goto g
	}
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Z {
		goto k
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aa
	if aa != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if U != 0 {
		goto A
	}
	c = 79
	goto a
t:
	if l2 != 0 {
		goto d
	}
	c = 84
	goto a
s:
	aM = m.G5
	if l2 == aM {
		goto B
	}
	H = 78
	if l2 == 0 {
		c = H
		goto a
	}
	aN = m.G1
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.Env.PyErr_SetString(m, aP, aN+48817)
	a = m.M
	c = H
	goto a
B:
	I = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	u = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[68])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, aQ, u, aR)
	a = m.M
	if l == 0 {
		goto C
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		g = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = J + 1
	g = l
	goto f
C:
	K = m.Env.PyErr_Occurred(m)
	a = m.M
	if K == 0 {
		goto l
	}
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_GivenExceptionMatches(m, K, aT)
	a = m.M
	if aU != 0 {
		goto D
	}
	c = 79
	goto a
l:
	L = Fn6335(m, u)
	a = m.M
	if L != 0 {
		g = L
		goto f
	}
	c = 79
	goto a
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
x:
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < N {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = N + 1
E:
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < O {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = O + 1
F:
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto m
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	h = v
	f = w
	R = b
	S = 2
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = U
	s = 81
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		c = s
		goto a
	}
	ab = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[70])))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[71])))
	a3 = m.Env.PyDict_SetItem(m, d, a1, a2)
	a = m.M
	if a3 < 0 {
		goto b
	}
	ac = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[72])))
	a5 = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[73])))
	a6 = m.Env.PyDict_SetItem(m, d, a4, a5)
	a = m.M
	if a6 < 0 {
		goto b
	}
	ad = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[74])))
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[75])))
	a9 = m.Env.PyDict_SetItem(m, d, a7, a8)
	a = m.M
	if a9 < 0 {
		goto b
	}
	ae = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[76])))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[77])))
	bc = m.Env.PyDict_SetItem(m, d, ba, bb)
	a = m.M
	if bc < 0 {
		goto b
	}
	n = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	be = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[67])))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80])))
	x = Fn6322(m, n+694632, 8, bd, e, be, bf, bg)
	a = m.M
	if x == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x)+76)) = d
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 1
	if o == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	t = 84
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[81])))
	i = Fn6325(m, bi)
	a = m.M
	if i == 0 {
		c = t
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bk = m.G28
	if bj == bk {
		goto G
	}
	aj = b + 4
	p = i
	A = 0
	ak = -2147483646
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bm
	j = Fn6326(m, p, aj, ak, 0)
	a = m.M
	Fn6289(m, A)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto n
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if j == 0 {
		c = t
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bo = m.G28
	if bn == bo {
		goto I
	}
	q = j
	D = 0
	ar = b | 4
	as = -2147483645
J:
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	bp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = br
	r = Fn6326(m, q, ar, as, 0)
	a = m.M
	Fn6289(m, D)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		c = t
		goto a
	}
	av = Fn6536(m, l0, r, b+28)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto p
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if av == 1 {
		goto w
	}
	if av != 0 {
		c = t
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
G:
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	af = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
L:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	aj = b
	p = y
	A = z
	ak = 3
	goto H
I:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	an = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = an + 1
M:
	ao = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ao + 1
N:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	q = B
	D = C
	ar = b
	as = 4
	goto J
}
func Fn7643(m *base.Module, l0 int32) int32 {
	a := m.M
	var S, oo, b, e4, e5, op, dv, oq, bo, e6, e7, or, os, ot, e8, dw int32
	var ag, ou, ov, cc, dx, e9, fa, fb, fc, bp, a4, fd, fe, ff, j, fg int32
	var fh, fi, fj, dy, dz, ah, ow, fk, fl, ox, dA, oy, bq, fm, fn, oz int32
	var oA, oB, oC, oD, fo, T, oE, oF, cd, dB, fp, fq, fr, fs, br, ft int32
	var fu, fv, fw, fx, ce, fy, fz, fA, fB, fC, oG, oH, fD, oI, fE, oJ int32
	var c, fF, oK, oL, fG, fH, fI, cf, oM, fJ, a5, cg, dC, d, fK, a6 int32
	var bs, t, u, v, D, E, w, oN, oO, fL, oP, dD, fM, dE, fN, fO int32
	var dF, dG, fP, fQ, oQ, oR, oS, fR, fS, oT, oU, ai, ch, a7, oV, fT int32
	var oW, fU, oX, oY, aF, fV, fW, oZ, dH, o0, fX, o1, o2, o3, o4, aG int32
	var o5, o6, bt, fY, fZ, f0, f1, dI, bu, f2, f3, aH, aI, f4, A, a8 int32
	var f5, f6, f7, o7, dJ, o8, bv, f8, f9, o9, pa, pb, ga, U, pc, gb int32
	var pd, gc, pe, pf, ci, gd, ge, gf, gg, aJ, gh, dK, gi, gj, gk, pg int32
	var dL, ph, bw, gl, gm, pi, pj, pk, gn, V, pl, gp, pm, gq, pn, po int32
	var B, gr, gs, gt, gu, pp, pq, dM, gv, dN, gw, gx, gy, dO, gz, gA int32
	var g, gB, gC, pr, dP, ps, bx, gD, gE, pt, pu, pv, gF, a9, gG, pw int32
	var ba, gH, gI, n, px, gJ, gK, gL, i, p, r, e, k, gM, py, pz int32
	var pA, gN, gO, gP, gQ, gR, gS, l, gT, gU, gV, gW, pB, dQ, pC, by int32
	var gX, gY, pD, pE, pF, gZ, W, pG, g0, pH, g1, pI, pJ, C, g2, g3 int32
	var g4, g5, pK, pL, o, g6, dR, g7, g8, g9, ha, hb, hc, s, pM, dS int32
	var aK, pN, hd, dT, he, dU, hf, pO, bb, f, h, hg, hh, pP, dV, pQ int32
	var bz, hi, hj, pR, pS, pT, dW, pU, pV, pW, pX, pY, aL, pZ, hk, p0 int32
	var hl, p1, p2, F, hm, hn, ho, hp, p3, dX, p4, bA, hq, hr, p5, p6 int32
	var p7, dY, hs, p8, p9, cj, dZ, ht, hu, hv, hw, bB, hx, hy, hz, qa int32
	var qb, qc, ck, hA, hB, d0, hC, hD, hE, hF, H, hG, hH, hI, hJ, qd int32
	var d1, qe, bC, hK, hL, qf, qg, qh, d2, aM, qi, hM, qj, hN, qk, ql int32
	var I, hO, hP, hQ, qm, qn, bc, bD, hR, hS, d3, d4, hT, hU, aj, aN int32
	var cl, cm, qo, qp, bE, hV, hW, hX, hY, hZ, h0, h1, d5, h2, qq, d6 int32
	var qr, bF, h3, h4, qs, qt, qu, h5, X, qv, h6, qw, h7, qx, qy, J int32
	var h8, h9, ia, qz, qA, cn, co, ib, ic, id, ie, bd, ig, bG, ih, bH int32
	var ii, ij, ik, il, d7, im, in, io, ip, qB, d8, qC, bI, iq, ir, qD int32
	var qE, qF, d9, aO, qG, is, qH, it, qI, qJ, K, iu, iv, iw, ix, qK int32
	var qL, be, bJ, iy, iz, ea, eb, iA, iB, ak, aP, cp, cq, bK, iC, iD int32
	var iE, iF, ec, iG, iH, iI, iJ, iK, iL, iM, iN, cr, iO, iP, iQ, iR int32
	var iS, iT, bf, aQ, cs, iU, iV, iW, ct, iX, iY, iZ, cu, i0, i1, i2 int32
	var Y, i3, qM, i4, i5, i6, ed, i7, bL, i8, ee, i9, bM, bN, bO, ja int32
	var jb, qN, ef, qO, bP, jc, jd, qP, qQ, qR, eg, aR, qS, je, qT, jf int32
	var qU, qV, Z, jg, jh, ji, qW, qX, bg, bQ, jj, jk, eh, ei, jl, jm int32
	var aS, cv, cw, cx, qY, cy, jn, jo, jp, jq, cz, qZ, q0, q1, jr, js int32
	var jt, cA, q2, ju, cB, cC, jv, jw, jx, jy, jz, jA, bh, cD, cE, q3 int32
	var q4, cF, jB, jC, jD, jE, cG, jF, jG, jH, jI, aT, aU, cH, jJ, cI int32
	var jK, jL, jM, jN, jO, jP, cJ, jQ, jR, jS, cK, jT, jU, cL, jV, cM int32
	var jW, jX, jY, jZ, j0, x, L, bi, aV, cN, j1, j2, j3, cO, j4, j5 int32
	var j6, j7, j8, cP, j9, ka, kb, aa, q5, kc, q6, kd, ke, kf, ej, kg int32
	var bR, kh, ek, ki, N, O, cQ, kj, kk, q7, el, q8, bS, kl, km, q9 int32
	var ra, rb, kn, ab, rc, ko, rd, kp, re, rf, P, kq, kr, rg, rh, cR int32
	var cS, ks, kt, ku, kv, bj, bT, kw, kx, bU, ky, kz, kA, kB, em, kC int32
	var kD, kE, cT, kF, kG, kH, kI, kJ, kK, kL, bk, cU, cV, ri, rj, cW int32
	var kM, kN, kO, kP, kQ, kR, en, bl, kS, cX, kT, kU, kV, kW, kX, kY int32
	var cY, kZ, k0, k1, cZ, k2, k3, k4, c0, c1, k5, k6, bV, bW, eo, c2 int32
	var c3, c4, c5, al, am, an, c6, k7, k8, ac, q, y, k9, c7, la, lb int32
	var lc, ld, le, c8, lf, lg, c9, ep, rk, aW, ao, rl, lh, rm, rn, ro int32
	var rp, rq, eq, li, er, lj, rr, lk, es, ll, rs, rt, et, lm, ru, eu int32
	var rv, aX, ap, rw, ln, rx, ry, rz, rA, rB, ev, lo, ew, lp, rC, lq int32
	var ex, lr, rD, rE, ey, da, rF, ez, rG, bX, ls, lt, rH, rI, rJ, lu int32
	var ad, rK, lv, rL, lw, rM, rN, z, aq, lx, ly, lz, rO, bY, rP, rQ int32
	var eA, rR, rS, rT, ae, rU, rV, rW, rX, rY, eB, lA, lB, lC, rZ, bZ int32
	var lD, lE, lF, r0, eC, r1, b0, lG, lH, r2, r3, r4, lI, af, r5, lJ int32
	var r6, lK, r7, r8, G, lL, lM, lN, r9, sa, Q, lO, eD, lP, lQ, lR int32
	var sb, sc, sd, se, lS, lT, sf, lU, aY, ar, sg, lV, sh, si, sj, sk int32
	var sl, eE, lW, eF, lX, sm, lY, eG, lZ, sn, so, eH, l1, eI, l2, l3 int32
	var eJ, l4, l5, l6, l7, db, l8, l9, ma, mb, mc, md, eK, me, mf, eL int32
	var mg, mh, mi, dc, mj, mk, ml, dd, mm, mn, mo, mp, mq, mr, ms, eM int32
	var mt, mu, eN, mv, mw, mx, my, de, mz, mA, mB, mC, mD, aZ, mE, mF int32
	var df, mG, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, sp, eO, mS int32
	var dg, mT, mU, mV, dh, mW, mX, mY, mZ, m0, m1, R, m2, m3, b1, b2 int32
	var b3, b4, m4, di, m5, m6, m7, m8, m9, na, eP, nb, nc, nd, ne, nf int32
	var ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, eQ, eR, nr, ns, nt int32
	var nu, nv, nw, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, eS, eT, eU, eV int32
	var eW, eX, eY, eZ, e0, e1, b5, e2, e3, bm, nJ, nK, nL, nM, nN, nO int32
	var nP, nQ, nR, nS, nT, nU, bn, dj, a0, dk, a1, dl, a2, dm, dn, do int32
	var a3, dp, dq, dr, nV, nW, nX, nY, ds, nZ, n0, dt, n1, n2, n3, n4 int32
	var n5, n6, n7, du, n8, b6, b7, b8, b9, ca, cb, n9, oa, ob, oc, od int32
	var oe, of, og, oh, oi, oj, ok, ol, om, on int32
	_, _, _ = pY, q4, rj
	S = 0
	oo = m.G0
	b = oo - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e4 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e4 + 1
cP:
	e5 = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[82])))
	dv = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[83])))
	oq = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, op, dv, oq)
	a = m.M
	if bo == 0 {
		goto cQ
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < e6 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = e6 + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	ag = bo
cS:
	ou = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ov = m.G28
	if ou == ov {
		goto cT
	}
	bp = ag
	a4 = 0
	fd = b + 20
	fe = -2147483648
cU:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4
	j = Fn7493(m, bp, fd, fe)
	a = m.M
	if a4 == ff {
		goto u
	}
	fg = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fg {
		goto u
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fh
	if fh != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
u:
	fi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fi {
		goto a2
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fj
	if fj != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a2:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dy
	if j != 0 {
		goto cV
	}
	dz = dy
a3:
	ah = 0
	dj = l0
	a0 = b
	dk = ah
	a1 = dz
	dl = ah
	a2 = ah
	dm = ah
	dn = ah
	do = 194
	a3 = ah
	dp = ah
	dq = ah
v:
	dr = *(*int32)(unsafe.Add(a, uint32(a0)+76))
	if dr == 0 {
		goto w
	}
	nV = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < nV {
		goto w
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = nW
	if nW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
w:
	if a2 == 0 {
		goto x
	}
	nX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < nX {
		goto x
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = nY
	if nY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
x:
	ds = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if ds == 0 {
		goto y
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < nZ {
		goto y
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = n0
	if n0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
y:
	dt = *(*int32)(unsafe.Add(a, uint32(a0)+68))
	if dt == 0 {
		goto z
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < n1 {
		goto z
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = n2
	if n2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
z:
	if a3 == 0 {
		goto A
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < n3 {
		goto A
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = n4
	if n4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
A:
	if a1 == 0 {
		goto B
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < n5 {
		goto B
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = n6
	if n6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
B:
	n7 = m.G1
	Fn7499(m, n7+26116, do, n7+2191)
	a = m.M
	du = dj
	n8 = a0
	b6 = dk
	b7 = dl
	b8 = dm
	b9 = dn
	ca = dp
	cb = dq
	n9 = 0
cW:
	if b9 == 0 {
		goto C
	}
	oa = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < oa {
		goto C
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ob
	if ob != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
C:
	if b6 == 0 {
		goto D
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < oc {
		goto D
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = od
	if od != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
D:
	if cb == 0 {
		goto E
	}
	oe = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < oe {
		goto E
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = of
	if of != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
E:
	if ca == 0 {
		goto F
	}
	og = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < og {
		goto F
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = oh
	if oh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
F:
	if b8 == 0 {
		goto G
	}
	oi = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < oi {
		goto G
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = oj
	if oj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
G:
	if b7 == 0 {
		goto H
	}
	ok = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ok {
		goto H
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = ol
	if ol != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
H:
	om = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < om {
		goto a4
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = on
	if on != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
a4:
	m.G0 = n8 + 80
	return n9
cV:
	ow = m.G5
	if l0 != ow {
		c = l0
		goto a5
	}
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fk
	fl = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[82])))
	dA = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[84])))
	oy = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, ox, dA, oy)
	a = m.M
	if bq == fk {
		goto cX
	}
	fm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fm {
		T = bq
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fm + 1
	T = bq
a6:
	oE = *(*int32)(unsafe.Add(a, uint32(T)+4))
	oF = m.G28
	if oE == oF {
		goto cY
	}
	br = T
	ft = 0
	fu = b + 20
	fv = -2147483648
cZ:
	fw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fw
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ft
	fx = Fn7493(m, br, fu, fv)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ce == fw {
		goto I
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fy {
		goto I
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fz
	if fz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
I:
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < fB {
		goto a7
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = fC
	if fC != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a7:
	oG = m.G5
	if fx != 0 {
		goto c0
	}
	nR = oG
	nS = 0
	nT = 196
	nU = fA
c1:
	bn = 0
	dj = nR
	a0 = b
	dk = bn
	a1 = nS
	dl = bn
	a2 = bn
	dm = bn
	dn = j
	do = nT
	a3 = nU
	dp = bn
	dq = bn
	goto v
cQ:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto a8
	}
	or = m.G15
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.Env.PyErr_GivenExceptionMatches(m, e7, os)
	a = m.M
	if ot != 0 {
		goto c2
	}
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e8
	dz = e8
	goto a3
a8:
	dw = Fn7512(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dw
	if dw != 0 {
		ag = dw
		goto cS
	}
	dz = 0
	goto a3
c2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a8
cT:
	cc = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	e9 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < e9 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = e9 + 1
c3:
	fa = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fa {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fa + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cc
	fb = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fb {
		goto a9
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fc
	if fc != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a9:
	bp = cc
	a4 = dx
	fd = b + 16
	fe = 1
	goto cU
ba:
	nR = nO
	nS = nP
	nT = nQ
	nU = 0
	goto c1
bb:
	nO = nN
	nP = 0
	nQ = 196
	goto ba
a5:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oK = m.G20
	if fF == oK {
		goto c5
	}
	oL = m.G21
	if fF != oL {
		goto c6
	}
c5:
	fG = 0
	fH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fH {
		cg = fG
		dC = fG
		d = c
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fH + 1
	fI = 0
	cg = fI
	dC = fI
	d = c
bc:
	fK = 16
	a6 = b + 20
	bs = 0
	t = bs
	u = bs
	v = bs
	D = dC
	E = bs
	w = bs
h:
	if cg != 0 {
		goto c7
	}
	oN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	oO = m.G20
	fL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if oN != oO {
		goto c8
	}
	if fL <= D {
		goto k
	}
	oP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(oP+D<<2)))
	fM = *(*int32)(unsafe.Add(a, uint32(dD)))
	if fM < 1073741824 {
		fO = fM
		dF = dD
		goto bd
	}
	dG = dD
be:
	A = dG
	a8 = D + 1
c9:
	if E == 0 {
		goto J
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f5 {
		goto J
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f6
	if f6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	f7 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[82])))
	dJ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[85])))
	o8 = *(*int32)(unsafe.Add(a, uint32(dJ)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, o7, dJ, o8)
	a = m.M
	if bv == 0 {
		goto da
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f8 {
		U = bv
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = f8 + 1
	U = bv
bf:
	pc = m.G1
	gb = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[86])))
	pd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(pd)+72))
	if gc == 0 {
		goto db
	}
	pe = m.T0[gc].(func(*base.Module, int32, int32) int32)(m, U, gb)
	a = m.M
	ci = pe
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	gd = 199
	if ci != 0 {
		goto dd
	}
	ge = 0
	as = c
	at = b
	au = u
	av = t
	aw = ge
	ax = j
	ay = gd
	az = ge
	aA = v
	aB = d
	aC = A
	aD = w
	aE = U
c:
	eS = as
	eT = at
	eU = au
	eV = av
	eW = 0
	eX = aw
	eY = ax
	eZ = ay
	e0 = az
	e1 = aA
	b5 = aB
	e2 = aC
	e3 = aD
	bm = aE
bg:
	nJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nJ {
		goto bh
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = nK
	if nK != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bh:
	if bm == 0 {
		goto K
	}
	nL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nL {
		goto K
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nM
	if nM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
K:
	dj = eS
	a0 = eT
	dk = e2
	a1 = eW
	dl = e3
	a2 = eX
	dm = eV
	dn = eY
	do = eZ
	a3 = e0
	dp = eU
	dq = e1
	goto v
cX:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto de
	}
	oz = m.G15
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.G5
	oC = m.Env.PyErr_GivenExceptionMatches(m, fn, oA)
	a = m.M
	if oC == 0 {
		nN = oB
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
de:
	oD = m.G5
	fo = Fn7512(m, dA)
	a = m.M
	if fo == 0 {
		nN = oD
		goto bb
	}
	T = fo
	goto a6
cY:
	cd = *(*int32)(unsafe.Add(a, uint32(T)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cd
	dB = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fp {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = fp + 1
df:
	fq = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fq {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = fq + 1
dg:
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fr {
		goto bi
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fs
	if fs != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bi:
	br = dB
	ft = cd
	fu = b + 16
	fv = 1
	goto cZ
c0:
	oH = m.G5
	fD = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < fD {
		goto bj
	}
	oI = m.G5
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(oI))) = fE
	if fE != 0 {
		goto bj
	}
	oJ = m.G5
	m.Env.X_Py_Dealloc(m, oJ)
	a = m.M
bj:
	c = fx
	goto a5
bk:
	nI = 0
	as = nx
	at = ny
	au = nz
	av = nA
	aw = nI
	ax = nB
	ay = nC
	az = nI
	aA = nD
	aB = nE
	aC = nF
	aD = nG
	aE = nH
	goto c
c6:
	cf = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if cf == 0 {
		nO = c
		nP = dy
		nQ = 198
		goto ba
	}
	oM = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(oM)+112))
	if fJ != 0 {
		cg = fJ
		dC = -1
		d = cf
		goto bc
	}
	a5 = 0
	nx = c
	ny = b
	nz = a5
	nA = a5
	nB = j
	nC = 198
	nD = a5
	nE = cf
	nF = a5
	nG = a5
	nH = a5
	goto bk
bl:
	nx = c
	ny = b
	nz = u
	nA = t
	nB = j
	nC = nu
	nD = v
	nE = d
	nF = nv
	nG = w
	nH = nw
	goto bk
bm:
	nu = ns
	nv = A
	nw = nt
	goto bl
bn:
	ns = 199
	nt = 0
	goto bm
L:
	nr = 0
	as = c
	at = b
	au = u
	av = t
	aw = nr
	ax = j
	ay = eQ
	az = aJ
	aA = v
	aB = d
	aC = eR
	aD = w
	aE = nr
	goto c
bo:
	eQ = 200
	eR = A
	goto L
bp:
	eQ = 201
	eR = g
	goto L
bq:
	nq = 0
	eS = nf
	eT = ng
	eU = nh
	eV = ni
	eW = nq
	eX = nq
	eY = nj
	eZ = 201
	e0 = nk
	e1 = nl
	b5 = nm
	e2 = nn
	e3 = no
	bm = np
	goto bg
br:
	nf = c
	ng = b
	nh = u
	ni = t
	nj = j
	nk = aJ
	nl = v
	nm = d
	nn = g
	no = w
	np = 0
	goto bq
bs:
	nf = c
	ng = b
	nh = nc
	ni = nb
	nj = j
	nk = aJ
	nl = nd
	nm = d
	nn = g
	no = ne
	np = n
	goto bq
bt:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eP
	as = c
	at = b
	au = p
	av = i
	aw = eP
	ax = j
	ay = 202
	az = eP
	aA = k
	aB = d
	aC = g
	aD = e
	aE = n
	goto c
bu:
	as = c
	at = b
	au = l
	av = i
	aw = 0
	ax = j
	ay = 203
	az = aJ
	aA = k
	aB = d
	aC = g
	aD = e
	aE = n
	goto c
i:
	m4 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	di = *(*int32)(unsafe.Add(a, uint32(m4)))
	*(*int32)(unsafe.Add(a, uint32(m4))) = bb
	if di == 0 {
		goto M
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < m5 {
		goto M
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = m6
	if m6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
M:
	if f == 0 {
		goto N
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < m7 {
		goto N
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = m8
	if m8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if h == 0 {
		goto O
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < m9 {
		goto O
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = na
	if na != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	eS = c
	eT = b
	eU = l
	eV = o
	eW = b1
	eX = b2
	eY = j
	eZ = b3
	e0 = b4
	e1 = k
	b5 = d
	e2 = g
	e3 = q
	bm = n
	goto bg
bv:
	b1 = m2
	b2 = c9
	b3 = m3
	b4 = 0
	goto i
dh:
	m2 = 0
	m3 = R
	goto bv
k:
	fR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fR {
		goto bw
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fS
	if fS != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bw:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[87])))
	ai = Fn7491(m, oU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	ch = 0
	a7 = 223
	if ai == ch {
		aH = ch
		aI = a7
		goto f
	}
	oV = m.G1
	fT = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[88])))
	oW = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(oW)+72))
	if fU == 0 {
		goto di
	}
	oX = m.T0[fU].(func(*base.Module, int32, int32) int32)(m, ai, fT)
	a = m.M
	aF = oX
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	if aF == 0 {
		aH = ch
		aI = a7
		goto f
	}
	fV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fV {
		goto bx
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fW
	if fW != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bx:
	oZ = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[89])))
	o0 = m.G5
	if dH == o0 {
		goto dk
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o1 = *(*int32)(unsafe.Add(a, uint32(fX)+84))
	o2 = m.G10
	if fX == o2 {
		goto by
	}
	if o1&268435456 == 0 {
		goto by
	}
dk:
	o3 = m.Env.PyNumber_Remainder(m, dH, c)
	a = m.M
	aG = o3
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aG
	if aG != 0 {
		goto dm
	}
	aH = ch
	aI = 224
f:
	f4 = 0
	dj = c
	a0 = b
	dk = E
	a1 = aH
	dl = w
	a2 = f4
	dm = t
	dn = j
	do = aI
	a3 = f4
	dp = u
	dq = v
	goto v
c7:
	fP = m.T0[cg].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if fP != 0 {
		A = fP
		a8 = D
		goto c9
	}
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto k
	}
	oQ = m.G37
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = Fn7533(m, fQ, oR)
	a = m.M
	if oS != 0 {
		goto dn
	}
	nu = 198
	nv = E
	nw = 0
	goto bl
bd:
	*(*int32)(unsafe.Add(a, uint32(dF))) = fO + 1
	dG = dF
	goto be
c8:
	if fL <= D {
		goto k
	}
	dE = *(*int32)(unsafe.Add(a, uint32(d+fK+D<<2)))
	fN = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < fN {
		dG = dE
		goto be
	}
	fO = fN
	dF = dE
	goto bd
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
di:
	oY = m.Env.PyObject_GetAttr(m, ai, fT)
	a = m.M
	aF = oY
	goto dj
by:
	o4 = m.Env.PyUnicode_Format(m, dH, c)
	a = m.M
	aG = o4
	goto dl
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aF
	o5 = m.G62
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	bt = Fn7493(m, o6, b+20, -2147483646)
	a = m.M
	fY = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fY {
		goto bz
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fZ
	if fZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f0 {
		goto bA
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f1
	if f1 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bA:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dI
	if bt == dI {
		aH = dI
		aI = a7
		goto f
	}
	bu = 0
	Fn7543(m, bt, bu, bu)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < f2 {
		aH = bu
		aI = a7
		goto f
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f3
	if f3 != 0 {
		aH = bu
		aI = a7
		goto f
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aH = bu
	aI = a7
	goto f
da:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto do
	}
	o9 = m.G15
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_GivenExceptionMatches(m, f9, pa)
	a = m.M
	if pb == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	ga = Fn7512(m, dJ)
	a = m.M
	if ga == 0 {
		goto bn
	}
	U = ga
	goto bf
db:
	pf = m.Env.PyObject_GetAttr(m, U, gb)
	a = m.M
	ci = pf
	goto dc
dd:
	gf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gf {
		goto bB
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gg
	if gg != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bB:
	aJ = 0
	gh = Fn7633(m, A, ci)
	a = m.M
	if !(aJ <= gh) {
		eQ = gd
		eR = A
		goto L
	}
	dK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	gi = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < gi {
		goto bC
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = gj
	if gj != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if gh != 0 {
		goto dp
	}
	g = A
dq:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gB
	gC = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[82])))
	dP = *(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[90])))
	ps = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	bx = m.Env.X_PyDict_GetItem_KnownHash(m, pr, dP, ps)
	a = m.M
	if bx == gB {
		goto dr
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < gD {
		a9 = bx
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = gD + 1
	a9 = bx
bD:
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	pw = m.G45
	ba = Fn7493(m, pw, a6, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	gH = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gH {
		goto bE
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = gI
	if gI != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bE:
	if ba == 0 {
		goto br
	}
	n = m.Env.PyObject_GetIter(m, ba)
	a = m.M
	if n == 0 {
		goto br
	}
	px = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gJ = *(*int32)(unsafe.Add(a, uint32(px)+112))
	if gJ == 0 {
		nb = t
		nc = u
		nd = v
		ne = w
		goto bs
	}
	gK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gK {
		goto bF
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gL
	if gL != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bF:
	i = t
	p = u
	r = v
	e = w
d:
	k = m.T0[gJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	if k != 0 {
		goto ds
	}
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto dt
	}
	py = m.G37
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	pA = Fn7533(m, gM, pz)
	a = m.M
	if pA == 0 {
		nb = i
		nc = p
		nd = r
		ne = e
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dt:
	gN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gN {
		t = i
		u = p
		v = r
		D = a8
		E = g
		w = e
		goto h
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gO
	if gO != 0 {
		t = i
		u = p
		v = r
		D = a8
		E = g
		w = e
		goto h
	}
	mO = i
	mP = p
	mQ = r
	mR = e
du:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	t = mO
	u = mP
	v = mQ
	D = a8
	E = g
	w = mR
	goto h
dp:
	gk = m.G1
	pg = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[82])))
	dL = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[85])))
	ph = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	bw = m.Env.X_PyDict_GetItem_KnownHash(m, pg, dL, ph)
	a = m.M
	if bw == 0 {
		goto dv
	}
	gl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gl {
		V = bw
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = gl + 1
	V = bw
bG:
	pl = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[91])))
	pm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(pm)+72))
	if gq == 0 {
		goto dw
	}
	pn = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, V, gp)
	a = m.M
	B = pn
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	gr = 200
	if B != 0 {
		goto dy
	}
	as = c
	at = b
	au = u
	av = t
	aw = V
	ax = j
	ay = gr
	az = aJ
	aA = v
	aB = d
	aC = A
	aD = w
	aE = 0
	goto c
dv:
	gm = m.Env.PyErr_Occurred(m)
	a = m.M
	if gm == 0 {
		goto dz
	}
	pi = m.G15
	pj = *(*int32)(unsafe.Add(a, uint32(pi)))
	pk = m.Env.PyErr_GivenExceptionMatches(m, gm, pj)
	a = m.M
	if pk == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dz:
	gn = Fn7512(m, dL)
	a = m.M
	if gn == 0 {
		goto bo
	}
	V = gn
	goto bG
dw:
	po = m.Env.PyObject_GetAttr(m, V, gp)
	a = m.M
	B = po
	goto dx
dy:
	gs = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gs {
		goto bH
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gt
	if gt != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bH:
	gu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gu {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = gu + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	pp = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(pp)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	dM = m.Env.PyObject_VectorcallMethod(m, pq, b+16, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dM
	gv = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gv {
		goto P
	}
	dN = gv + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dN
	if dN != 0 {
		gx = dN
		goto dB
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < gw {
		goto P
	}
	gx = gw
dB:
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = gy
	if gy != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
P:
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dO
	if dM == dO {
		ns = gr
		nt = dO
		goto bm
	}
	gz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gz {
		goto bI
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gA
	if gA != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	g = dM
	goto dq
dr:
	gE = m.Env.PyErr_Occurred(m)
	a = m.M
	if gE == 0 {
		goto dC
	}
	pt = m.G15
	pu = *(*int32)(unsafe.Add(a, uint32(pt)))
	pv = m.Env.PyErr_GivenExceptionMatches(m, gE, pu)
	a = m.M
	if pv == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dC:
	gF = Fn7512(m, dP)
	a = m.M
	if gF == 0 {
		goto bp
	}
	a9 = gF
	goto bD
a:
	goto dh
bJ:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = o
	p = l
	r = k
	e = q
	goto d
l:
	mV = *(*int32)(unsafe.Add(a, uint32(s)+92))
	dh = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mV))) = bb
	if dh == 0 {
		goto Q
	}
	mW = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < mW {
		goto Q
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = mX
	if mX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
Q:
	if f == 0 {
		goto R
	}
	mY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mY {
		goto R
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mZ
	if mZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if h == 0 {
		i = o
		p = l
		r = k
		e = q
		goto d
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < m0 {
		i = o
		p = l
		r = k
		e = q
		goto d
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = m1
	if m1 != 0 {
		i = o
		p = l
		r = k
		e = q
		goto d
	}
	goto bJ
bK:
	mT = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mT {
		goto l
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = mU
	if mU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	goto l
bL:
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = mS
	if eO == mS {
		goto l
	}
	dg = eO
	goto bK
bM:
	sp = *(*int32)(unsafe.Add(a, uint32(s)+88))
	eO = sp
	goto bL
bN:
	R = 218
	goto a
ds:
	if r == 0 {
		goto S
	}
	gP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gP {
		goto S
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gQ
	if gQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
S:
	gR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)+112))
	if gS == 0 {
		goto dD
	}
	l = m.T0[gS].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if l != 0 {
		goto dE
	}
	Fn7644(m)
	a = m.M
	goto bt
g:
	k9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k9
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c7 == k9 {
		goto T
	}
	la = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < la {
		goto T
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = lb
	if lb != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
T:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = lc
	if ac == lc {
		goto U
	}
	ld = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ld {
		goto U
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = le
	if le != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
U:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if c8 == 0 {
		goto V
	}
	lf = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < lf {
		goto V
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = lg
	if lg != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
V:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c9
	ep = *(*int32)(unsafe.Add(a, uint32(s)+88))
	rk = m.G77
	if ep == c9 {
		R = y
		goto a
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(rk)))
	if aW != ao {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = 0
	dg = ep
	goto bK
j:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c6 == 0 {
		ac = al
		q = am
		y = an
		goto g
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < k7 {
		ac = al
		q = am
		y = an
		goto g
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = k8
	if k8 != 0 {
		ac = al
		q = am
		y = an
		goto g
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
	ac = al
	q = am
	y = an
	goto g
bO:
	al = 0
	am = e
	an = hm
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	al = c2
	am = c3
	an = c5
	goto j
bP:
	pZ = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[93])))
	p0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(p0)+72))
	if hl == 0 {
		goto dG
	}
	p1 = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, aL, hk)
	a = m.M
	F = p1
dH:
	hm = 205
	if F == 0 {
		goto bO
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hn {
		goto bQ
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ho
	if ho != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bQ:
	hp = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[82])))
	dX = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[94])))
	p4 = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, p3, dX, p4)
	a = m.M
	if bA == 0 {
		goto dI
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hq {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = hq + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	hs = bA
dK:
	p8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p9 = m.G28
	if p8 == p9 {
		goto dL
	}
	bB = F
	hx = -2147483645
	hy = 0
	hz = b + fK | 4
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hs
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hy
	qa = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = qb
	qc = Fn7493(m, bB, hz, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qc
	ck = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ck == 0 {
		goto W
	}
	hA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hA {
		goto W
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hB
	if hB != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	hC = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < hC {
		goto bR
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = hD
	if hD != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < hE {
		goto bS
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = hF
	if hF != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bS:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		goto bO
	}
	if e == 0 {
		goto X
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hG {
		goto X
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hH
	if hH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = hI
	hJ = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[82])))
	d1 = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[85])))
	qe = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, qd, d1, qe)
	a = m.M
	if bC == hI {
		goto dN
	}
	hK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hK {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = hK + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	aM = bC
dP:
	qi = m.G1
	hM = *(*int32)(unsafe.Add(a, uint32(qi)+uint32(_consts[96])))
	qj = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(qj)+72))
	if hN == 0 {
		goto dQ
	}
	qk = m.T0[hN].(func(*base.Module, int32, int32) int32)(m, aM, hM)
	a = m.M
	I = qk
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	if I == 0 {
		goto n
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hO {
		goto bT
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hP
	if hP != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bT:
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = hQ
	qm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	qn = m.G28
	if qm == qn {
		goto dS
	}
	aj = hQ
	aN = I
	cl = -2147483646
	cm = a6
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj
	qo = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = qp
	bE = Fn7493(m, aN, cm, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bE
	if aj == 0 {
		goto Z
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hV {
		goto Z
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hW
	if hW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
Z:
	hX = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hX {
		goto bU
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hY
	if hY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bU:
	hZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hZ
	if bE == hZ {
		goto n
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < h0 {
		goto bV
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = h1
	if h1 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bV:
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d5
	h2 = m.G1
	qq = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[82])))
	d6 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[85])))
	qr = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bF = m.Env.X_PyDict_GetItem_KnownHash(m, qq, d6, qr)
	a = m.M
	if bF == d5 {
		goto dT
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h3 {
		X = bF
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = h3 + 1
	X = bF
bW:
	qv = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[98])))
	qw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(qw)+72))
	if h7 == 0 {
		goto dU
	}
	qx = m.T0[h7].(func(*base.Module, int32, int32) int32)(m, X, h6)
	a = m.M
	J = qx
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	h8 = 210
	if J == 0 {
		x = X
		L = h8
		goto b
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < h9 {
		goto bX
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ia
	if ia != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bX:
	qz = *(*int32)(unsafe.Add(a, uint32(J)+4))
	qA = m.G28
	if qz == qA {
		goto dW
	}
	bd = 0
	ig = -2147483647
	bG = J
	ih = a6
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bd
	bH = Fn7493(m, bG, ih, ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	if bd == 0 {
		goto aa
	}
	ii = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ii {
		goto aa
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ij
	if ij != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ik = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ik {
		goto bY
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = il
	if il != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bY:
	d7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d7
	if bH == d7 {
		x = d7
		L = h8
		goto b
	}
	im = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < im {
		goto bZ
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = in
	if in != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bZ:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = io
	ip = m.G1
	qB = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[82])))
	d8 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[85])))
	qC = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	bI = m.Env.X_PyDict_GetItem_KnownHash(m, qB, d8, qC)
	a = m.M
	if bI == io {
		goto dY
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < iq {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = iq + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	aO = bI
d0:
	qG = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[99])))
	qH = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	it = *(*int32)(unsafe.Add(a, uint32(qH)+72))
	if it == 0 {
		goto d1
	}
	qI = m.T0[it].(func(*base.Module, int32, int32) int32)(m, aO, is)
	a = m.M
	K = qI
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	iu = 212
	if K != 0 {
		goto d3
	}
	ac = 0
	q = H
	y = iu
	goto g
dD:
	pU = *(*int32)(unsafe.Add(a, uint32(gR)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = pU
	pV = m.G1
	pW = m.G13
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = m.Env.PyErr_Format(m, pX, pV+22310, b)
	a = m.M
	goto bt
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	if p == 0 {
		goto ab
	}
	gT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gT {
		goto ab
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gU
	if gU != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gV
	gW = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[82])))
	dQ = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[85])))
	pC = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, pB, dQ, pC)
	a = m.M
	if by == gV {
		goto d4
	}
	gX = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < gX {
		W = by
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = gX + 1
	W = by
b0:
	pG = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[91])))
	pH = *(*int32)(unsafe.Add(a, uint32(W)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(pH)+72))
	if g1 == 0 {
		goto d5
	}
	pI = m.T0[g1].(func(*base.Module, int32, int32) int32)(m, W, g0)
	a = m.M
	C = pI
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	g2 = 203
	if C != 0 {
		goto d7
	}
	as = c
	at = b
	au = l
	av = i
	aw = W
	ax = j
	ay = g2
	az = aJ
	aA = k
	aB = d
	aC = g
	aD = e
	aE = n
	goto c
d4:
	gY = m.Env.PyErr_Occurred(m)
	a = m.M
	if gY == 0 {
		goto d8
	}
	pD = m.G15
	pE = *(*int32)(unsafe.Add(a, uint32(pD)))
	pF = m.Env.PyErr_GivenExceptionMatches(m, gY, pE)
	a = m.M
	if pF == 0 {
		goto bu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d8:
	gZ = Fn7512(m, dQ)
	a = m.M
	if gZ == 0 {
		goto bu
	}
	W = gZ
	goto b0
d5:
	pJ = m.Env.PyObject_GetAttr(m, W, g0)
	a = m.M
	C = pJ
	goto d6
d7:
	g3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < g3 {
		goto b1
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = g4
	if g4 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
b1:
	g5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g5 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = g5 + 1
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	pK = m.G1
	pL = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	o = m.Env.PyObject_VectorcallMethod(m, pL, b+16, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	g6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if g6 < 1073741824 {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
ac:
	ha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ha
	if o != 0 {
		goto eb
	}
	as = c
	at = b
	au = l
	av = i
	aw = ha
	ax = j
	ay = g2
	az = 0
	aA = k
	aB = d
	aC = g
	aD = e
	aE = n
	goto c
ea:
	dR = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dR
	if dR == 0 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	g8 = dR
ed:
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = g9
	if g9 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto ac
ec:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	g7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < g7 {
		goto ac
	}
	g8 = g7
	goto ed
eb:
	if i == 0 {
		goto ad
	}
	hb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hb {
		goto ad
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hc
	if hc != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	s = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pM = *(*int32)(unsafe.Add(a, uint32(s)+92))
	dS = pM
ee:
	aK = *(*int32)(unsafe.Add(a, uint32(dS)))
	if aK == 0 {
		goto ef
	}
	pN = m.G5
	if aK != pN {
		goto eg
	}
ef:
	hd = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	if hd != 0 {
		dS = hd
		goto ee
	}
	dT = 0
	bb = dT
	f = dT
	h = dT
eh:
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hg
	hh = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[82])))
	dV = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[85])))
	pQ = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, pP, dV, pQ)
	a = m.M
	if bz == hg {
		goto ei
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hi {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = hi + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	aL = bz
	goto bP
eg:
	he = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < he {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = he + 1
ek:
	dU = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < hf {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = hf + 1
el:
	pO = m.Env.PyException_GetTraceback(m, aK)
	a = m.M
	bb = aK
	f = dU
	h = pO
	goto eh
ei:
	hj = m.Env.PyErr_Occurred(m)
	a = m.M
	if hj == 0 {
		goto b2
	}
	pR = m.G15
	pS = *(*int32)(unsafe.Add(a, uint32(pR)))
	pT = m.Env.PyErr_GivenExceptionMatches(m, hj, pS)
	a = m.M
	if pT != 0 {
		goto em
	}
	c2 = 0
	c3 = e
	c4 = b + 72
	c5 = 205
	goto m
b2:
	dW = Fn7512(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dW
	if dW != 0 {
		aL = dW
		goto bP
	}
	al = 0
	am = e
	an = 205
	goto j
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b2
dG:
	p2 = m.Env.PyObject_GetAttr(m, aL, hk)
	a = m.M
	F = p2
	goto dH
dI:
	hr = m.Env.PyErr_Occurred(m)
	a = m.M
	if hr == 0 {
		goto b3
	}
	p5 = m.G15
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	p7 = m.Env.PyErr_GivenExceptionMatches(m, hr, p6)
	a = m.M
	if p7 != 0 {
		goto en
	}
	c2 = F
	c3 = e
	c4 = b + 72
	c5 = 205
	goto m
b3:
	dY = Fn7512(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dY
	if dY != 0 {
		hs = dY
		goto dK
	}
	al = F
	am = e
	an = hm
	goto j
en:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b3
dL:
	cj = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	dZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ht = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ht {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ht + 1
eo:
	hu = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < hu {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = hu + 1
ep:
	hv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hv {
		goto b4
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hw
	if hw != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
b4:
	bB = dZ
	hx = 4
	hy = cj
	hz = b + 16
	goto dM
b:
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	cN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cN == aV {
		goto ae
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j1 {
		goto ae
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j2
	if j2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
ae:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j3
	cO = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cO == j3 {
		goto af
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < j4 {
		goto af
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = j5
	if j5 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
af:
	j6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j6
	if x == j6 {
		goto ag
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < j7 {
		goto ag
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = j8
	if j8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ag:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cP == 0 {
		goto ah
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < j9 {
		goto ah
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = ka
	if ka != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
ah:
	kb = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(kb)))
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(kb))) = q5
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kc
	if aa == kc {
		goto eq
	}
	q6 = m.G5
	if aa != q6 {
		goto er
	}
eq:
	kd = 0
	if aa == kd {
		goto ai
	}
	ke = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ke {
		goto ai
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kf
	if kf != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ai:
	ki = 0
	N = ki
	O = ki
	cQ = kd
es:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	Fn7500(m, bi, b+44, b+48, b+52)
	a = m.M
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kj
	kk = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[82])))
	el = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[85])))
	q8 = *(*int32)(unsafe.Add(a, uint32(el)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, q7, el, q8)
	a = m.M
	if bS == kj {
		goto et
	}
	kl = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kl {
		ab = bS
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = kl + 1
	ab = bS
b5:
	rc = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[99])))
	rd = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	kp = *(*int32)(unsafe.Add(a, uint32(rd)+72))
	if kp == 0 {
		goto eu
	}
	re = m.T0[kp].(func(*base.Module, int32, int32) int32)(m, ab, ko)
	a = m.M
	P = re
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	if P == 0 {
		bl = ab
		goto aj
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kq {
		goto b6
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kr
	if kr != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b6:
	rg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	rh = m.G28
	if rg == rh {
		goto ew
	}
	bj = 0
	bT = P
	kw = -2147483647
	kx = a6
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	bU = Fn7493(m, bT, kx, kw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bU
	if bj == 0 {
		goto ak
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ky {
		goto ak
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = kz
	if kz != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	kA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kA {
		goto b7
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kB
	if kB != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b7:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	if bU == em {
		bl = em
		goto aj
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kC {
		goto b8
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = kD
	if kD != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
b8:
	kE = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	cT = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = cQ
	kF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kF
	if cT == kF {
		goto al
	}
	kG = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < kG {
		goto al
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = kH
	if kH != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
al:
	if O == 0 {
		goto am
	}
	kI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kI {
		goto am
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kJ
	if kJ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
am:
	if N == 0 {
		goto an
	}
	kK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kK {
		goto an
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kL
	if kL != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
an:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cV == 0 {
		goto b9
	}
	ri = *(*int32)(unsafe.Add(a, uint32(cV)+20))
	if ri == bk {
		goto b9
	}
	rj = m.Env.PyException_SetTraceback(m, cV, bk)
	a = m.M
b9:
	cW = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	*(*int32)(unsafe.Add(a, uint32(bi)+88)) = cV
	if cW == 0 {
		goto ao
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kM {
		goto ao
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kN
	if kN != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ao:
	if cU == 0 {
		goto ap
	}
	kO = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < kO {
		goto ap
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = kP
	if kP != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ap:
	if bk == 0 {
		goto aq
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kQ {
		goto aq
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kR
	if kR != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aq:
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = en
	bV = en
	bW = L
o:
	eo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eo
	c2 = bV
	c3 = H
	c4 = b + 64
	c5 = bW
	goto m
n:
	bf = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	cs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cs == aQ {
		goto ar
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iU {
		goto ar
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = iV
	if iV != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ar:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iW
	ct = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ct == iW {
		goto as
	}
	iX = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iX {
		goto as
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = iY
	if iY != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
as:
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iZ
	cu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cu == iZ {
		goto at
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < i0 {
		goto at
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = i1
	if i1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
at:
	i2 = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(i2)))
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(i2))) = i3
	if Y == i3 {
		goto ey
	}
	qM = m.G5
	if Y != qM {
		goto ez
	}
ey:
	i4 = 0
	if Y == i4 {
		goto au
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < i5 {
		goto au
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = i6
	if i6 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
au:
	i9 = 0
	bM = i9
	bN = i9
	bO = i4
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
	Fn7500(m, bf, b+64, b+60, b+56)
	a = m.M
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ja
	jb = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[82])))
	ef = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[85])))
	qO = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, qN, ef, qO)
	a = m.M
	if bP == ja {
		goto eB
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < jc {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = jc + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	aR = bP
eD:
	qS = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[98])))
	qT = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	jf = *(*int32)(unsafe.Add(a, uint32(qT)+72))
	if jf == 0 {
		goto eE
	}
	qU = m.T0[jf].(func(*base.Module, int32, int32) int32)(m, aR, je)
	a = m.M
	Z = qU
eF:
	if Z == 0 {
		aT = bM
		aU = bN
		cH = bO
		goto av
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jg {
		goto ca
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jh
	if jh != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ca:
	ji = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ji
	qW = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	qX = m.G28
	if qW == qX {
		goto eG
	}
	aS = Z
	cv = ji
	cw = -2147483647
	cx = a6
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cv
	qY = Fn7493(m, aS, cx, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = qY
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cy == 0 {
		goto ax
	}
	jn = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jn {
		goto ax
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jo
	if jo != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	jp = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jp {
		goto cb
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jq
	if jq != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cb:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cz != 0 {
		goto eH
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aT = qZ
	aU = q1
	cH = q0
av:
	jJ = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	cI = *(*int32)(unsafe.Add(a, uint32(jJ)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = cH
	if cI == 0 {
		goto ay
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jK {
		goto ay
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jL
	if jL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ay:
	if aU == 0 {
		goto az
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < jM {
		goto az
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = jN
	if jN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
az:
	if aT == 0 {
		goto aA
	}
	jO = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jO {
		goto aA
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jP
	if jP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aA:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cJ == 0 {
		goto aB
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jQ {
		goto aB
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jR
	if jR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aB:
	jS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jS
	cK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cK == jS {
		goto aC
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jT {
		goto aC
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jU
	if jU != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aC:
	cL = 0
	jV = 210
	cM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cM == cL {
		x = cL
		L = jV
		goto b
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jW {
		x = cL
		L = jV
		goto b
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jX
	jY = 210
	if jX != 0 {
		x = cL
		L = jY
		goto b
	}
	jZ = cM
	j0 = jY
eI:
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
	x = 0
	L = j0
	goto b
dN:
	hL = m.Env.PyErr_Occurred(m)
	a = m.M
	if hL == 0 {
		goto cc
	}
	qf = m.G15
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_GivenExceptionMatches(m, hL, qg)
	a = m.M
	if qh != 0 {
		goto eJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	goto n
cc:
	d2 = Fn7512(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d2
	if d2 == 0 {
		goto n
	}
	aM = d2
	goto dP
eJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cc
dQ:
	ql = m.Env.PyObject_GetAttr(m, aM, hM)
	a = m.M
	I = ql
	goto dR
dS:
	bc = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hR {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = hR + 1
eK:
	hS = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hS {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = hS + 1
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc
	d3 = 3
	d4 = b + 16
	hT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < hT {
		aj = bD
		aN = bc
		cl = d3
		cm = d4
		goto Y
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = hU
	if hU != 0 {
		aj = bD
		aN = bc
		cl = d3
		cm = d4
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	aj = bD
	aN = bc
	cl = d3
	cm = d4
	goto Y
cd:
	x = 0
	L = 210
	goto b
dT:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto eM
	}
	qs = m.G15
	qt = *(*int32)(unsafe.Add(a, uint32(qs)))
	qu = m.Env.PyErr_GivenExceptionMatches(m, h4, qt)
	a = m.M
	if qu == 0 {
		goto cd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eM:
	h5 = Fn7512(m, d6)
	a = m.M
	if h5 == 0 {
		goto cd
	}
	X = h5
	goto bW
dU:
	qy = m.Env.PyObject_GetAttr(m, X, h6)
	a = m.M
	J = qy
	goto dV
dW:
	cn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ib {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = ib + 1
eN:
	ic = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ic {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = ic + 1
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = co
	id = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < id {
		goto ce
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ie
	if ie != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ce:
	bd = cn
	ig = 2
	bG = co
	ih = b + 16
	goto dX
dY:
	ir = m.Env.PyErr_Occurred(m)
	a = m.M
	if ir == 0 {
		goto cf
	}
	qD = m.G15
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	qF = m.Env.PyErr_GivenExceptionMatches(m, ir, qE)
	a = m.M
	if qF != 0 {
		goto eP
	}
	c2 = 0
	c3 = H
	c4 = b + 72
	c5 = 212
	goto m
cf:
	d9 = Fn7512(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d9
	if d9 != 0 {
		aO = d9
		goto d0
	}
	al = 0
	am = H
	an = 212
	goto j
eP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cf
d1:
	qJ = m.Env.PyObject_GetAttr(m, aO, is)
	a = m.M
	K = qJ
	goto d2
d3:
	iv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iv {
		goto cg
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = iw
	if iw != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cg:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ix
	qK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	qL = m.G28
	if qK == qL {
		goto eQ
	}
	ak = ix
	aP = K
	cp = -2147483647
	cq = a6
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	bK = Fn7493(m, aP, cq, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bK
	if ak == 0 {
		goto aE
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iC {
		goto aE
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iD
	if iD != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aE:
	iE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < iE {
		goto ch
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = iF
	if iF != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ch:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ec
	if bK == ec {
		ac = ec
		q = H
		y = iu
		goto g
	}
	iG = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iG {
		goto ci
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iH
	if iH != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iI {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iI + 1
eR:
	iJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iJ {
		goto cj
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iK
	if iK != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cj:
	iL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iL {
		goto ck
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iM
	if iM != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ck:
	iN = *(*int32)(unsafe.Add(a, uint32(s)+92))
	cr = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = bb
	if cr == 0 {
		goto aF
	}
	iO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iO {
		goto aF
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iP
	if iP != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aF:
	if f == 0 {
		goto aG
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iQ {
		goto aG
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iR
	if iR != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aG:
	if h == 0 {
		goto aH
	}
	iS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iS {
		goto aH
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iT
	if iT != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aH:
	du = c
	n8 = b
	b6 = g
	b7 = H
	b8 = o
	b9 = j
	ca = l
	cb = k
	n9 = g
	goto cW
eQ:
	be = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iy {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iy + 1
eS:
	iz = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iz {
		goto eT
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = iz + 1
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = be
	ea = 2
	eb = b + 16
	iA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iA {
		ak = bJ
		aP = be
		cp = ea
		cq = eb
		goto aD
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iB
	if iB != 0 {
		ak = bJ
		aP = be
		cp = ea
		cq = eb
		goto aD
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	ak = bJ
	aP = be
	cp = ea
	cq = eb
	goto aD
ez:
	ed = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < i7 {
		goto eU
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = i7 + 1
eU:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if bL != 0 {
		goto eV
	}
	ee = 0
cl:
	bM = ee
	bN = ed
	bO = Y
	goto eA
eV:
	i8 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < i8 {
		ee = bL
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = i8 + 1
	ee = bL
	goto cl
eB:
	jd = m.Env.PyErr_Occurred(m)
	a = m.M
	if jd == 0 {
		goto cm
	}
	qP = m.G15
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	qR = m.Env.PyErr_GivenExceptionMatches(m, jd, qQ)
	a = m.M
	if qR != 0 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	aT = bM
	aU = bN
	cH = bO
	goto av
cm:
	eg = Fn7512(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	if eg == 0 {
		aT = bM
		aU = bN
		cH = bO
		goto av
	}
	aR = eg
	goto eD
eW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cm
eE:
	qV = m.Env.PyObject_GetAttr(m, aR, je)
	a = m.M
	Z = qV
	goto eF
eG:
	bg = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jj {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = jj + 1
eX:
	jk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < jk {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = jk + 1
eY:
	eh = 2
	ei = b + 16
	jl = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jl {
		aS = bQ
		cv = bg
		cw = eh
		cx = ei
		goto aw
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jm
	if jm != 0 {
		aS = bQ
		cv = bg
		cw = eh
		cx = ei
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	aS = bQ
	cv = bg
	cw = eh
	cx = ei
	goto aw
eH:
	jr = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jr {
		goto cn
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = js
	if js != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cn:
	jt = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	cA = *(*int32)(unsafe.Add(a, uint32(jt)))
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(jt))) = q2
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ju
	cB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cA == ju {
		goto aI
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jv {
		goto aI
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = jw
	if jw != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aI:
	if cC == 0 {
		goto aJ
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jx {
		goto aJ
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jy
	if jy != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aJ:
	if cB == 0 {
		goto aK
	}
	jz = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jz {
		goto aK
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jA
	if jA != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aK:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cE == 0 {
		goto co
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(cE)+20))
	if q3 == bh {
		goto co
	}
	q4 = m.Env.PyException_SetTraceback(m, cE, bh)
	a = m.M
co:
	cF = *(*int32)(unsafe.Add(a, uint32(bf)+88))
	*(*int32)(unsafe.Add(a, uint32(bf)+88)) = cE
	if cF == 0 {
		goto aL
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < jB {
		goto aL
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = jC
	if jC != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aL:
	if cD == 0 {
		goto aM
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jD {
		goto aM
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = jE
	if jE != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aM:
	cG = 0
	jF = 208
	if bh == cG {
		x = cG
		L = jF
		goto b
	}
	jG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < jG {
		x = cG
		L = jF
		goto b
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = jH
	jI = 208
	if jH != 0 {
		x = cG
		L = jI
		goto b
	}
	jZ = bh
	j0 = jI
	goto eI
er:
	ej = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	kg = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < kg {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = kg + 1
eZ:
	bR = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if bR != 0 {
		goto e0
	}
	ek = 0
cp:
	N = ek
	O = ej
	cQ = aa
	goto es
e0:
	kh = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kh {
		ek = bR
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = kh + 1
	ek = bR
	goto cp
aj:
	kS = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	cX = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kS))) = cQ
	if cX == 0 {
		goto aN
	}
	kT = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kT {
		goto aN
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kU
	if kU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aN:
	if O == 0 {
		goto aO
	}
	kV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kV {
		goto aO
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kW
	if kW != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aO:
	if N == 0 {
		goto aP
	}
	kX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < kX {
		goto aP
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = kY
	if kY != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aP:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cY == 0 {
		goto aQ
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kZ {
		goto aQ
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = k0
	if k0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
aQ:
	k1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k1
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cZ == k1 {
		goto aR
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < k2 {
		goto aR
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = k3
	if k3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aR:
	k4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k4
	c0 = 212
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if c1 == k4 {
		bV = bl
		bW = c0
		goto o
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < k5 {
		bV = bl
		bW = c0
		goto o
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = k6
	if k6 != 0 {
		bV = bl
		bW = c0
		goto o
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	bV = bl
	bW = c0
	goto o
cq:
	bl = 0
	goto aj
et:
	km = m.Env.PyErr_Occurred(m)
	a = m.M
	if km == 0 {
		goto e1
	}
	q9 = m.G15
	ra = *(*int32)(unsafe.Add(a, uint32(q9)))
	rb = m.Env.PyErr_GivenExceptionMatches(m, km, ra)
	a = m.M
	if rb == 0 {
		goto cq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
e1:
	kn = Fn7512(m, el)
	a = m.M
	if kn == 0 {
		goto cq
	}
	ab = kn
	goto b5
eu:
	rf = m.Env.PyObject_GetAttr(m, ab, ko)
	a = m.M
	P = rf
	goto ev
ew:
	cR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ks = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ks {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ks + 1
e2:
	kt = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < kt {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = kt + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	ku = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ku {
		goto cr
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = kv
	if kv != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
cr:
	bj = cR
	bT = cS
	kw = 2
	kx = b + 16
	goto ex
dF:
	rl = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(rl)+84))
	if lh&67108864 == 0 {
		goto e4
	}
	rm = Fn7517(m, aW, ao)
	a = m.M
	et = rm
cs:
	lm = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if et == 0 {
		eu = lm
		goto ct
	}
	eO = lm
	goto bL
ct:
	rv = m.G66
	if eu == 0 {
		R = y
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(rv)))
	if aX == ap {
		goto aS
	}
	rw = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(rw)+84))
	if ln&67108864 == 0 {
		goto e5
	}
	rx = Fn7517(m, aX, ap)
	a = m.M
	ey = rx
cu:
	if ey == 0 {
		goto aT
	}
aS:
	da = m.G1
	Fn7499(m, da+26116, y, da+2191)
	a = m.M
	Fn7500(m, s, b+76, b+72, b+68)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[82])))
	ez = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[85])))
	rG = *(*int32)(unsafe.Add(a, uint32(ez)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, rF, ez, rG)
	a = m.M
	if bX == 0 {
		goto e6
	}
	ls = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ls {
		ad = bX
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ls + 1
	ad = bX
cv:
	rK = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[101])))
	rL = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(rL)+72))
	if lw == 0 {
		goto e7
	}
	rM = m.T0[lw].(func(*base.Module, int32, int32) int32)(m, ad, lv)
	a = m.M
	z = rM
e8:
	aq = 218
	if z != 0 {
		goto e9
	}
	lx = 0
	b1 = lx
	b2 = ad
	b3 = aq
	b4 = lx
	goto i
cw:
	ru = *(*int32)(unsafe.Add(a, uint32(s)+88))
	eu = ru
	goto ct
e4:
	rn = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(rn)+84))
	if -1 < ro {
		goto p
	}
	if -1 < lh {
		goto p
	}
	rp = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if rp&1073741824 == 0 {
		goto p
	}
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+87)))
	if rq&64 == 0 {
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	if eq == 0 {
		goto fa
	}
	li = *(*int32)(unsafe.Add(a, uint32(eq)+8))
	if li < 1 {
		goto cw
	}
	er = eq + 16
	lj = li
fb:
	rr = *(*int32)(unsafe.Add(a, uint32(er)))
	if rr == ao {
		goto bM
	}
	lk = lj + -1
	if lk == 0 {
		goto cw
	}
	er = er + 4
	lj = lk
	goto fb
fc:
	rt = m.G18
	et = base.B2i32(ao == rt)
	goto cs
p:
	rs = m.Env.PyErr_GivenExceptionMatches(m, aW, ao)
	a = m.M
	et = rs
	goto cs
fa:
	es = aW
fd:
	if es == 0 {
		goto fc
	}
	ll = *(*int32)(unsafe.Add(a, uint32(es)+128))
	if ll == ao {
		goto bM
	}
	es = ll
	goto fd
e:
	mE = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(s)+92))
	df = *(*int32)(unsafe.Add(a, uint32(mF)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = bb
	if df == mE {
		goto aU
	}
	mG = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < mG {
		goto aU
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = mH
	if mH != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
aU:
	if f == 0 {
		goto aV
	}
	mI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mI {
		goto aV
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mJ
	if mJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aV:
	if h == 0 {
		goto aW
	}
	mK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mK {
		goto aW
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = mL
	if mL != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aW:
	mM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < mM {
		t = o
		u = l
		v = k
		D = a8
		E = g
		w = q
		goto h
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = mN
	if mN != 0 {
		t = o
		u = l
		v = k
		D = a8
		E = g
		w = q
		goto h
	}
	mO = o
	mP = l
	mQ = k
	mR = q
	goto du
cx:
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
	aZ = mC
	goto e
cy:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mt = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < mt {
		goto cz
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = mu
	if mu != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mv = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < mv {
		goto cA
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = mw
	if mw != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
cA:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mx
	my = b + 68
	de = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if de == mx {
		aZ = my
		goto e
	}
	mz = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < mz {
		aZ = my
		goto e
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = mA
	mB = b + 68
	if mA != 0 {
		aZ = mB
		goto e
	}
	mC = mB
	mD = de
	goto cx
cB:
	mc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mc {
		goto cC
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = md
	if md != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cC:
	if mb == 0 {
		goto cy
	}
	eK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	me = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < me {
		goto cD
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = mf
	if mf != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	mg = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < mg {
		goto cE
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = mh
	if mh != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
cE:
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mi
	dc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dc == mi {
		goto aX
	}
	mj = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < mj {
		goto aX
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = mk
	if mk != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aX:
	ml = *(*int32)(unsafe.Add(a, uint32(s)+92))
	dd = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = bb
	mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mm
	if dd == mm {
		goto aY
	}
	mn = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mn {
		goto aY
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mo
	if mo != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aY:
	if f == 0 {
		goto aZ
	}
	mp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mp {
		goto aZ
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mq
	if mq != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aZ:
	if h == 0 {
		i = o
		p = l
		r = k
		e = q
		goto d
	}
	mr = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < mr {
		i = o
		p = l
		r = k
		e = q
		goto d
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ms
	if ms != 0 {
		i = o
		p = l
		r = k
		e = q
		goto d
	}
	goto bJ
aT:
	sf = m.G54
	lU = *(*int32)(unsafe.Add(a, uint32(s)+88))
	if lU == 0 {
		R = y
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(sf)))
	if aY == ar {
		goto a0
	}
	sg = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(sg)+84))
	if lV&67108864 == 0 {
		goto fe
	}
	sh = Fn7517(m, aY, ar)
	a = m.M
	eH = sh
cF:
	if eH == 0 {
		R = y
		goto a
	}
a0:
	l1 = m.G1
	Fn7499(m, l1+26116, y, l1+2191)
	a = m.M
	Fn7500(m, s, b+68, b+72, b+76)
	a = m.M
	eI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l2 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < l2 {
		goto cG
	}
	l3 = l2 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = l3
	if l3 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	l4 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < l4 {
		goto cH
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = l5
	if l5 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
cH:
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l6
	l7 = b + 76
	db = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if db == l6 {
		aZ = l7
		goto e
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < l8 {
		aZ = l7
		goto e
	}
	l9 = l8 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = l9
	ma = b + 76
	if l9 != 0 {
		aZ = ma
		goto e
	}
	mC = ma
	mD = db
	goto cx
e5:
	ry = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+84))
	if -1 < rz {
		goto q
	}
	if -1 < ln {
		goto q
	}
	rA = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if rA&1073741824 == 0 {
		goto q
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if rB&64 == 0 {
		goto q
	}
	ev = *(*int32)(unsafe.Add(a, uint32(aX)+172))
	if ev == 0 {
		goto ff
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	if lo < 1 {
		goto aT
	}
	ew = ev + 16
	lp = lo
fg:
	rC = *(*int32)(unsafe.Add(a, uint32(ew)))
	if rC == ap {
		goto aS
	}
	lq = lp + -1
	if lq == 0 {
		goto aT
	}
	ew = ew + 4
	lp = lq
	goto fg
q:
	rE = m.Env.PyErr_GivenExceptionMatches(m, aX, ap)
	a = m.M
	ey = rE
	goto cu
ff:
	ex = aX
fh:
	if ex == 0 {
		goto fi
	}
	lr = *(*int32)(unsafe.Add(a, uint32(ex)+128))
	if lr != ap {
		ex = lr
		goto fh
	}
	goto aS
fi:
	rD = m.G18
	ey = base.B2i32(ap == rD)
	goto cu
e6:
	lt = m.Env.PyErr_Occurred(m)
	a = m.M
	if lt == 0 {
		goto fj
	}
	rH = m.G15
	rI = *(*int32)(unsafe.Add(a, uint32(rH)))
	rJ = m.Env.PyErr_GivenExceptionMatches(m, lt, rI)
	a = m.M
	if rJ == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fj:
	lu = Fn7512(m, ez)
	a = m.M
	if lu == 0 {
		goto bN
	}
	ad = lu
	goto cv
e7:
	rN = m.Env.PyObject_GetAttr(m, ad, lv)
	a = m.M
	z = rN
	goto e8
e9:
	ly = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ly {
		goto cI
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = lz
	if lz != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cI:
	rO = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[102])))
	rP = m.G5
	if bY != rP {
		goto fk
	}
	rQ = m.G5
	if z != rQ {
		goto r
	}
	bZ = 1
s:
	lD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < lD {
		goto cJ
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = lE
	if lE != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cJ:
	if bZ == 0 {
		goto cy
	}
	lF = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[82])))
	eC = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[85])))
	r1 = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	b0 = m.Env.X_PyDict_GetItem_KnownHash(m, r0, eC, r1)
	a = m.M
	if b0 == 0 {
		goto fl
	}
	lG = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lG {
		af = b0
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = lG + 1
	af = b0
cK:
	r5 = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[91])))
	r6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(r6)+72))
	if lK == 0 {
		goto fm
	}
	r7 = m.T0[lK].(func(*base.Module, int32, int32) int32)(m, af, lJ)
	a = m.M
	G = r7
fn:
	if G == 0 {
		m2 = af
		m3 = aq
		goto bv
	}
	lL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < lL {
		goto cL
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = lM
	if lM != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cL:
	lN = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lN {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = lN + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	r9 = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	Q = m.Env.PyObject_VectorcallMethod(m, sa, b+16, int32(-2147483646), int32(0))
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lO {
		goto a1
	}
	eD = lO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eD
	if eD != 0 {
		lQ = eD
		goto fp
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	lP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < lP {
		goto a1
	}
	lQ = lP
fp:
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = lR
	if lR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a1:
	if Q == 0 {
		R = aq
		goto a
	}
	sb = m.G11
	if Q == sb {
		goto cM
	}
	sc = m.G12
	if Q == sc {
		goto cM
	}
	sd = m.G5
	if Q != sd {
		goto fq
	}
cM:
	se = m.G11
	mb = base.B2i32(Q == se)
	goto cB
fr:
	rZ = m.Env.PyUnicode_Equal(m, z, bY)
	a = m.M
	bZ = base.B2i32(rZ != 0)
	goto s
r:
	ae = m.Env.PyObject_RichCompare(m, z, bY, int32(2))
	a = m.M
	if ae != 0 {
		goto fs
	}
	b1 = 0
	b2 = c9
	b3 = aq
	b4 = z
	goto i
fk:
	eA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	rR = m.G27
	if eA == rR {
		goto r
	}
	rS = m.G26
	if eA != rS {
		goto ft
	}
	if z != bY {
		goto r
	}
	bZ = 1
	goto s
ft:
	rT = m.G10
	if eA != rT {
		goto r
	}
	if z != bY {
		goto fr
	}
	bZ = 1
	goto s
fs:
	rU = m.G11
	if ae == rU {
		goto cN
	}
	rV = m.G12
	if ae == rV {
		goto cN
	}
	rW = m.G5
	if ae != rW {
		goto fu
	}
cN:
	rX = m.G11
	eB = base.B2i32(ae == rX)
fv:
	lA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < lA {
		goto cO
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = lB
	if lB != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cO:
	lC = 0
	if lC <= eB {
		bZ = eB
		goto s
	}
	b1 = lC
	b2 = 0
	b3 = aq
	b4 = z
	goto i
fu:
	rY = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	eB = rY
	goto fv
fl:
	lH = m.Env.PyErr_Occurred(m)
	a = m.M
	if lH == 0 {
		goto fw
	}
	r2 = m.G15
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = m.Env.PyErr_GivenExceptionMatches(m, lH, r3)
	a = m.M
	if r4 == 0 {
		R = aq
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fw:
	lI = Fn7512(m, eC)
	a = m.M
	if lI == 0 {
		R = aq
		goto a
	}
	af = lI
	goto cK
fm:
	r8 = m.Env.PyObject_GetAttr(m, af, lJ)
	a = m.M
	G = r8
	goto fn
fq:
	lS = 0
	lT = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if lS <= lT {
		mb = lT
		goto cB
	}
	b1 = lS
	b2 = 0
	b3 = aq
	b4 = Q
	goto i
fe:
	si = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(si)+84))
	if -1 < sj {
		goto t
	}
	if -1 < lV {
		goto t
	}
	sk = *(*int32)(unsafe.Add(a, uint32(aY)+84))
	if sk&1073741824 == 0 {
		goto t
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+87)))
	if sl&64 == 0 {
		goto t
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aY)+172))
	if eE == 0 {
		goto fx
	}
	lW = *(*int32)(unsafe.Add(a, uint32(eE)+8))
	if lW < 1 {
		R = y
		goto a
	}
	eF = eE + 16
	lX = lW
fy:
	sm = *(*int32)(unsafe.Add(a, uint32(eF)))
	if sm == ar {
		goto a0
	}
	lY = lX + -1
	if lY == 0 {
		R = y
		goto a
	}
	eF = eF + 4
	lX = lY
	goto fy
t:
	so = m.Env.PyErr_GivenExceptionMatches(m, aY, ar)
	a = m.M
	eH = so
	goto cF
fx:
	eG = aY
fz:
	if eG == 0 {
		goto fA
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(eG)+128))
	if lZ != ar {
		eG = lZ
		goto fz
	}
	goto a0
fA:
	sn = m.G18
	eH = base.B2i32(ar == sn)
	goto cF
}
func Fn9672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t3, b, kK, kL, t4, i4, t5, cD, kM, kN, t6, t7, t8, kO, a1, k int32
	var kP, kQ, kR, kS, t9, ua, kT, kU, kV, ub, uc, gF, kW, kX, kY, kZ int32
	var k0, k1, ud, i5, ue, cE, k2, k3, uf, ug, uh, k4, bV, ui, uj, l int32
	var k5, k6, k7, k8, k9, J, la, uk, i6, ul, cF, lb, lc, um, un, uo int32
	var ld, H, up, uq, le, ur, gG, i7, lf, lg, lh, li, lj, cG, lk, ll int32
	var i8, i9, ja, us, ut, jb, lm, uu, uv, uw, ux, jc, ln, af, uy, uz int32
	var jd, a2, lo, lp, lq, lr, gH, uA, uB, uC, uD, cH, ls, gI, lt, lu int32
	var i, lv, lw, uE, je, uF, cI, lx, ly, uG, uH, uI, lz, aD, uJ, lA int32
	var uK, lB, uL, uM, au, lC, lD, lE, lF, bW, lG, lH, lI, uN, jf, uO int32
	var cJ, lJ, lK, uP, uQ, uR, lL, bX, uS, uT, jg, jh, lM, lN, lO, lP int32
	var lQ, cK, bY, lR, s, lS, lT, lU, lV, lW, lX, lY, lZ, uU, uV, l3 int32
	var l4, gJ, l5, uW, ji, gK, l6, uX, jj, gL, l7, uY, l8, jk, l9, ma int32
	var cL, uZ, u0, u1, u2, jl, mb, mc, md, u3, u4, u5, gM, me, gN, mf int32
	var gO, mg, jm, mh, mi, mj, mk, ml, jn, cM, cN, cO, cP, mm, mn, I int32
	var mo, mp, u6, u7, cQ, bZ, jo, u8, mq, a3, u9, b0, va, cR, mr, vb int32
	var vc, ak, ms, mt, mu, mv, mw, mx, my, f, d, c, e, mz, vd, jp int32
	var ve, cS, mA, mB, vf, vg, vh, mC, a4, mD, mE, mF, mG, mH, mI, mJ int32
	var vi, vj, mK, jq, vk, vl, mL, jr, vm, vn, aK, vo, vp, js, jt, mM int32
	var mN, mO, mP, mQ, cT, mR, ju, vq, vr, cU, mS, mT, jv, jw, mU, mV int32
	var q, mW, vs, vt, b1, g, mX, mY, mZ, m0, jx, m1, jy, vu, vv, aL int32
	var vw, vx, jz, jA, m2, m3, m4, m5, m6, cV, m7, jB, vy, vz, cW, m8 int32
	var m9, jC, jD, na, nb, r, nc, nd, ne, vA, vB, gP, nf, ng, nh, ag int32
	var ni, vC, vD, cX, vE, vF, gQ, A, nj, nk, nl, nm, nn, no, b2, vG int32
	var vH, b3, np, nq, nr, ns, nt, a5, nu, nv, nw, nx, gR, vI, vJ, vK int32
	var vL, cY, ny, gS, nz, nA, u, nB, nC, vM, vN, cZ, aE, vO, vP, nD int32
	var av, nE, nF, nG, vQ, vR, vS, vT, nH, nI, B, nJ, nK, nL, nM, nN int32
	var nO, nP, vU, vV, gT, nQ, nR, vW, jE, nS, vX, vY, aF, nT, nU, nV int32
	var vZ, v0, c0, v1, v2, gU, aM, nW, nX, aN, nY, nZ, n0, n1, a6, v3 int32
	var v4, b4, n2, n3, C, n4, n5, n6, n7, gV, v5, v6, v7, v8, c1, n8 int32
	var gW, n9, oa, v, ob, gX, gY, aO, j, n, oc, v9, wa, c2, y, wb int32
	var wc, gZ, aw, od, oe, wd, we, wf, wg, of, og, aP, oh, oi, oj, ok int32
	var ol, om, on, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy, oz, oA int32
	var oB, jF, wh, wi, aQ, wj, wk, jG, jH, oC, oD, oE, oF, oG, c3, oH int32
	var jI, wl, wm, c4, oI, oJ, jJ, jK, oK, oL, w, oM, wn, wo, aR, wp int32
	var oN, wq, oO, wr, ws, ax, F, oP, oQ, wt, wu, c5, wv, ww, jL, jM int32
	var oR, oS, oT, oU, jN, c6, oV, oW, h, oX, oY, oZ, o0, o1, wx, wy int32
	var o2, o3, g0, o4, wz, jO, g1, o5, wA, jP, g2, o6, wB, jQ, g3, o7 int32
	var wC, jR, g4, o8, wD, jS, g5, o9, wE, jT, g6, pa, wF, jU, g7, pb int32
	var wG, jV, g8, pc, wH, pd, jW, pe, pf, c7, wI, wJ, wK, wL, jX, pg int32
	var ph, pi, wM, wN, wO, g9, pj, ha, pk, hb, pl, hc, pm, hd, pn, he int32
	var po, hf, pp, hg, pq, hh, pr, jY, ps, pt, pu, jZ, pv, pw, px, py int32
	var pz, pA, pB, pC, c8, c9, da, db, dc, dd, de, df, dg, dh, pD, pE int32
	var t, pF, pG, wP, wQ, al, b5, aG, wR, j0, K, wS, ah, pH, pI, pJ int32
	var wT, am, wU, ay, wV, aH, wW, aS, wX, a7, wY, b6, wZ, di, pK, w0 int32
	var w1, pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, an, ai int32
	var aj, ao, ap, aq, ar, az, aA, as, pY, pZ, p0, b7, p1, p2, p3, p4 int32
	var w2, w3, aT, j1, w4, w5, b8, p5, p6, p7, a8, p8, b9, a9, p9, qa int32
	var qb, qc, ca, qd, qe, qf, qg, qh, qi, qj, qk, ql, qm, qn, qo, qp int32
	var qq, qr, qs, qt, qu, qv, qw, qx, qy, qz, qA, qB, j2, w6, w7, aU int32
	var w8, w9, j3, j4, qC, qD, qE, qF, qG, dj, j5, qH, xa, xb, dk, qI int32
	var qJ, j6, qK, qL, qM, xc, xd, cb, qN, xe, qO, qP, xf, xg, cc, qQ int32
	var xh, qR, qS, xi, xj, cd, qT, xk, qU, qV, xl, xm, ce, qW, xn, qX int32
	var qY, xo, xp, cf, qZ, xq, q0, q1, xr, xs, cg, q2, xt, q3, q4, xu int32
	var xv, ch, q5, xw, q6, q7, q8, ba, q9, xx, xy, ci, aV, aW, aX, ra int32
	var xz, rb, rc, rd, re, rf, rg, rh, ri, rj, L, rk, rl, rm, rn, ro int32
	var rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE int32
	var rF, rG, dl, dm, dn, do, dp, dq, dr, ds, dt, du, rH, rI, xA, xB int32
	var xC, xD, xE, j7, j8, z, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS int32
	var rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, bb, bc, bd int32
	var be, aY, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, aB, bf, bg int32
	var aZ, sh, si, sj, sk, sl, sm, sn, so, sp, sq, sr, ss, st, su, sv int32
	var G, cj, ck, aI, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk int32
	var kl, km, sw, aJ, sx, sy, sz, hi, hj, hk, a0, hl, hm, hn, ho, sA int32
	var sB, xF, xG, xH, xI, xJ, at, kn, ko, kp, kq, kr, ks, kt, ku, kv int32
	var kw, kx, ky, kz, kA, kB, kC, kD, kE, dv, kF, kG, hp, sC, sD, sE int32
	var sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR, sS, D, p int32
	var sT, sU, sV, sW, sX, sY, sZ, s0, s1, s2, aC, bh, bi, bj, bk, bl int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, o, dw, dx int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, s3, E, dy, dz, bz, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, s4, s5, hq, hr, hs, ht, hu, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, x, dR, dS int32
	var dT, dU, dV, dW, dX, dY, bA, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, s6, s7, hJ, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1, h2 int32
	var h3, h4, h5, h6, h7, h8, h9, ia, ei, ej, ek, el, em, en, eo, ep int32
	var eq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF int32
	var eG, eH, eI, eJ, s8, s9, eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT int32
	var eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var fa, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq int32
	var ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, ta, tb, fb, fc int32
	var fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, tc, td, bB, f1, f2, f3, f4, bC, f5, f6, f7, f8, f9, ga int32
	var gb, gc, gd, bD, bE, ge, gf, gg, gh, gi, gj, gk, gl, te, tf, tg int32
	var th, ti, tj, tk, tl, iD, iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, tm, tn, gm, gn, iY, gp int32
	var gq, gr, gs, gt, gu, gv, bF, bG, gw, gx, gy, gz, gA, gB, gC, gD int32
	var to, tp, tq, tr, ts, kH, cl, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, tt, tu, iZ, i0, i1, bH, bI, bJ int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, tv, tw, tx, ty, tz int32
	var tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP int32
	var tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, i2, i3, t0, gE, kI, kJ int32
	var t1, t2 int32
	_, _, _, _, _, _ = u2, u5, wL, wO, xE, xJ
	t3 = m.G0
	b = t3 - 112
	m.G0 = b
	kK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kK {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = kK + 1
bX:
	kL = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[104])))
	i4 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[105])))
	t5 = *(*int32)(unsafe.Add(a, uint32(i4)+12))
	cD = m.Env.X_PyDict_GetItem_KnownHash(m, t4, i4, t5)
	a = m.M
	if cD == 0 {
		goto bY
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < kM {
		a1 = cD
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = kM + 1
	a1 = cD
Y:
	k = Fn9665(m, l1, a1, 1)
	a = m.M
	if k != 0 {
		goto bZ
	}
	lC = a1
	lD = l1
	lE = 289
	lF = 0
b0:
	bW = 0
	sT = lC
	sU = lD
	sV = lE
	sW = lF
	sX = bW
	sY = bW
	sZ = bW
	s0 = bW
	s1 = bW
	s2 = bW
b1:
	aC = 0
	dy = aC
	dz = aC
	bz = sT
	dA = sU
	dB = sV
	dC = sW
	dD = aC
	dE = aC
	dF = aC
	dG = aC
	dH = sX
	dI = sY
	dJ = sZ
	dK = s0
	dL = s1
	dM = s2
	dN = aC
	dO = aC
	dP = aC
	dQ = aC
k:
	s4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < s4 {
		goto Z
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = s5
	if s5 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
Z:
	hq = dy
	hr = dz
	hs = dA
	ht = dB
	hu = dC
	hv = dD
	hw = dE
	hx = dF
	hy = dH
	hz = dI
	hA = dJ
	hB = dK
	hC = dL
	hD = dM
	hE = dG
	hF = dN
	hG = dO
	hH = dP
	hI = dQ
aa:
	x = 0
	if hx == x {
		hJ = hq
		hK = hr
		hL = b
		hM = hs
		hN = ht
		hO = hu
		hP = hv
		hQ = hw
		hR = x
		hS = hy
		hT = hz
		hU = hA
		hV = hB
		hW = hC
		hX = hD
		hY = hE
		hZ = hF
		h0 = hG
		h1 = hH
		h2 = x
		h3 = x
		h4 = x
		h5 = x
		h6 = x
		h7 = x
		h8 = x
		h9 = x
		ia = hI
		goto ab
	}
	dR = x
	dS = hq
	dT = hr
	dU = hs
	dV = ht
	dW = hu
	dX = hv
	dY = hw
	bA = hx
	dZ = x
	d0 = hy
	d1 = hz
	d2 = hA
	d3 = hB
	d4 = hC
	d5 = hD
	d6 = hE
	d7 = hF
	d8 = hG
	d9 = hH
	ea = hI
	eb = x
	ec = x
	ed = x
	ee = x
	ef = x
	eg = x
	eh = x
l:
	s6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < s6 {
		goto ac
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = s7
	if s7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ac:
	hJ = dS
	hK = dT
	hL = b
	hM = dU
	hN = dV
	hO = dW
	hP = dX
	hQ = dY
	hR = dZ
	hS = d0
	hT = d1
	hU = d2
	hV = d3
	hW = d4
	hX = d5
	hY = d6
	hZ = d7
	h0 = d8
	h1 = d9
	h2 = dR
	h3 = eb
	h4 = ec
	h5 = ed
	h6 = ee
	h7 = ef
	h8 = eg
	h9 = eh
	ia = ea
ab:
	if hJ == 0 {
		eK = hK
		eL = hL
		eM = hM
		eN = hN
		eO = hO
		eP = hP
		eQ = hQ
		eR = hR
		eS = hS
		eT = hT
		eU = hU
		eV = hV
		eW = hW
		eX = hX
		eY = hY
		eZ = hZ
		e0 = h0
		e1 = h1
		e2 = h2
		e3 = h3
		e4 = h4
		e5 = h5
		e6 = h6
		e7 = h7
		e8 = h8
		e9 = h9
		fa = ia
		goto s
	}
	ei = hJ
	ej = hK
	ek = hL
	el = hM
	em = hN
	en = hO
	eo = hP
	ep = hQ
	eq = hR
	er = hS
	es = hT
	et = hU
	eu = hV
	ev = hW
	ew = hX
	ex = hY
	ey = hZ
	ez = h0
	eA = h1
	eB = h2
	eC = h3
	eD = h4
	eE = h5
	eF = h6
	eG = h7
	eH = h8
	eI = h9
	eJ = ia
ad:
	s8 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < s8 {
		eK = ej
		eL = ek
		eM = el
		eN = em
		eO = en
		eP = eo
		eQ = ep
		eR = eq
		eS = er
		eT = es
		eU = et
		eV = eu
		eW = ev
		eX = ew
		eY = ex
		eZ = ey
		e0 = ez
		e1 = eA
		e2 = eB
		e3 = eC
		e4 = eD
		e5 = eE
		e6 = eF
		e7 = eG
		e8 = eH
		e9 = eI
		fa = eJ
		goto s
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = s9
	if s9 != 0 {
		eK = ej
		eL = ek
		eM = el
		eN = em
		eO = en
		eP = eo
		eQ = ep
		eR = eq
		eS = er
		eT = es
		eU = et
		eV = eu
		eW = ev
		eX = ew
		eY = ex
		eZ = ey
		e0 = ez
		e1 = eA
		e2 = eB
		e3 = eC
		e4 = eD
		e5 = eE
		e6 = eF
		e7 = eG
		e8 = eH
		e9 = eI
		fa = eJ
		goto s
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	eK = ej
	eL = ek
	eM = el
	eN = em
	eO = en
	eP = eo
	eQ = ep
	eR = eq
	eS = er
	eT = es
	eU = et
	eV = eu
	eW = ev
	eX = ew
	eY = ex
	eZ = ey
	e0 = ez
	e1 = eA
	e2 = eB
	e3 = eC
	e4 = eD
	e5 = eE
	e6 = eF
	e7 = eG
	e8 = eH
	e9 = eI
	fa = eJ
s:
	if eP == 0 {
		fb = eK
		fc = eL
		fd = eM
		fe = eN
		ff = eO
		fg = eQ
		fh = eR
		fi = eS
		fj = eT
		fk = eU
		fl = eV
		fm = eW
		fn = eX
		fo = eY
		fp = eZ
		fq = e0
		fr = e1
		fs = e2
		ft = e3
		fu = e4
		fv = e5
		fw = e6
		fx = e7
		fy = e8
		fz = e9
		fA = fa
		goto t
	}
	ib = eK
	ic = eL
	id = eM
	ie = eN
	ig = eO
	ih = eP
	ii = eQ
	ij = eR
	ik = eS
	il = eT
	im = eU
	in = eV
	io = eW
	ip = eX
	iq = eY
	ir = eZ
	is = e0
	it = e1
	iu = e2
	iv = e3
	iw = e4
	ix = e5
	iy = e6
	iz = e7
	iA = e8
	iB = e9
	iC = fa
b2:
	ta = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < ta {
		fb = ib
		fc = ic
		fd = id
		fe = ie
		ff = ig
		fg = ii
		fh = ij
		fi = ik
		fj = il
		fk = im
		fl = in
		fm = io
		fn = ip
		fo = iq
		fp = ir
		fq = is
		fr = it
		fs = iu
		ft = iv
		fu = iw
		fv = ix
		fw = iy
		fx = iz
		fy = iA
		fz = iB
		fA = iC
		goto t
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = tb
	if tb != 0 {
		fb = ib
		fc = ic
		fd = id
		fe = ie
		ff = ig
		fg = ii
		fh = ij
		fi = ik
		fj = il
		fk = im
		fl = in
		fm = io
		fn = ip
		fo = iq
		fp = ir
		fq = is
		fr = it
		fs = iu
		ft = iv
		fu = iw
		fv = ix
		fw = iy
		fx = iz
		fy = iA
		fz = iB
		fA = iC
		goto t
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
	fb = ib
	fc = ic
	fd = id
	fe = ie
	ff = ig
	fg = ii
	fh = ij
	fi = ik
	fj = il
	fk = im
	fl = in
	fm = io
	fn = ip
	fo = iq
	fp = ir
	fq = is
	fr = it
	fs = iu
	ft = iv
	fu = iw
	fv = ix
	fw = iy
	fx = iz
	fy = iA
	fz = iB
	fA = iC
t:
	if fA == 0 {
		bB = fb
		f1 = fc
		f2 = fd
		f3 = fe
		f4 = ff
		bC = fg
		f5 = fh
		f6 = fi
		f7 = fj
		f8 = fk
		f9 = fl
		ga = fm
		gb = fn
		gc = fo
		gd = fp
		bD = fq
		bE = fr
		ge = fs
		gf = ft
		gg = fu
		gh = fv
		gi = fw
		gj = fx
		gk = fy
		gl = fz
		goto u
	}
	fB = fb
	fC = fc
	fD = fd
	fE = fe
	fF = ff
	fG = fg
	fH = fh
	fI = fi
	fJ = fj
	fK = fk
	fL = fl
	fM = fm
	fN = fn
	fO = fo
	fP = fp
	fQ = fq
	fR = fr
	fS = fs
	fT = ft
	fU = fu
	fV = fv
	fW = fw
	fX = fx
	fY = fy
	fZ = fz
	f0 = fA
ae:
	tc = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < tc {
		bB = fB
		f1 = fC
		f2 = fD
		f3 = fE
		f4 = fF
		bC = fG
		f5 = fH
		f6 = fI
		f7 = fJ
		f8 = fK
		f9 = fL
		ga = fM
		gb = fN
		gc = fO
		gd = fP
		bD = fQ
		bE = fR
		ge = fS
		gf = fT
		gg = fU
		gh = fV
		gi = fW
		gj = fX
		gk = fY
		gl = fZ
		goto u
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = td
	if td != 0 {
		bB = fB
		f1 = fC
		f2 = fD
		f3 = fE
		f4 = fF
		bC = fG
		f5 = fH
		f6 = fI
		f7 = fJ
		f8 = fK
		f9 = fL
		ga = fM
		gb = fN
		gc = fO
		gd = fP
		bD = fQ
		bE = fR
		ge = fS
		gf = fT
		gg = fU
		gh = fV
		gi = fW
		gj = fX
		gk = fY
		gl = fZ
		goto u
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
	bB = fB
	f1 = fC
	f2 = fD
	f3 = fE
	f4 = fF
	bC = fG
	f5 = fH
	f6 = fI
	f7 = fJ
	f8 = fK
	f9 = fL
	ga = fM
	gb = fN
	gc = fO
	gd = fP
	bD = fQ
	bE = fR
	ge = fS
	gf = fT
	gg = fU
	gh = fV
	gi = fW
	gj = fX
	gk = fY
	gl = fZ
u:
	if bE == 0 {
		goto v
	}
	te = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < te {
		goto v
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = tf
	if tf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
v:
	if bD == 0 {
		goto w
	}
	tg = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < tg {
		goto w
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = th
	if th != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
w:
	if bC == 0 {
		goto x
	}
	ti = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ti {
		goto x
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = tj
	if tj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
x:
	if bB == 0 {
		goto y
	}
	tk = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < tk {
		goto y
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = tl
	if tl != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
y:
	if gd == 0 {
		gm = f1
		gn = f2
		iY = f3
		gp = f4
		gq = f5
		gr = f6
		gs = f7
		gt = f8
		gu = f9
		gv = ga
		bF = gb
		bG = gc
		gw = ge
		gx = gf
		gy = gg
		gz = gh
		gA = gi
		gB = gj
		gC = gk
		gD = gl
		goto z
	}
	iD = f1
	iE = f2
	iF = f3
	iG = f4
	iH = f5
	iI = f6
	iJ = f7
	iK = f8
	iL = f9
	iM = ga
	iN = gb
	iO = gc
	iP = gd
	iQ = ge
	iR = gf
	iS = gg
	iT = gh
	iU = gi
	iV = gj
	iW = gk
	iX = gl
b3:
	tm = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < tm {
		gm = iD
		gn = iE
		iY = iF
		gp = iG
		gq = iH
		gr = iI
		gs = iJ
		gt = iK
		gu = iL
		gv = iM
		bF = iN
		bG = iO
		gw = iQ
		gx = iR
		gy = iS
		gz = iT
		gA = iU
		gB = iV
		gC = iW
		gD = iX
		goto z
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = tn
	if tn != 0 {
		gm = iD
		gn = iE
		iY = iF
		gp = iG
		gq = iH
		gr = iI
		gs = iJ
		gt = iK
		gu = iL
		gv = iM
		bF = iN
		bG = iO
		gw = iQ
		gx = iR
		gy = iS
		gz = iT
		gA = iU
		gB = iV
		gC = iW
		gD = iX
		goto z
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
	gm = iD
	gn = iE
	iY = iF
	gp = iG
	gq = iH
	gr = iI
	gs = iJ
	gt = iK
	gu = iL
	gv = iM
	bF = iN
	bG = iO
	gw = iQ
	gx = iR
	gy = iS
	gz = iT
	gA = iU
	gB = iV
	gC = iW
	gD = iX
z:
	if bG == 0 {
		goto A
	}
	to = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < to {
		goto A
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = tp
	if tp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
A:
	if bF == 0 {
		goto B
	}
	tq = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < tq {
		goto B
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = tr
	if tr != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
B:
	ts = m.G1
	Fn9467(m, ts+82045, iY, ts+2593)
	a = m.M
	kH = 0
	if gp == kH {
		iZ = gm
		i0 = gn
		i1 = kH
		bH = gq
		bI = gr
		bJ = gs
		bK = gt
		bL = gu
		bM = gv
		bN = gw
		bO = gx
		bP = gy
		bQ = gz
		bR = gA
		bS = gB
		bT = gC
		bU = gD
		goto C
	}
	cl = gm
	cm = gn
	cn = gp
	co = kH
	cp = gq
	cq = gr
	cr = gs
	cs = gt
	ct = gu
	cu = gv
	cv = gw
	cw = gx
	cx = gy
	cy = gz
	cz = gA
	cA = gB
	cB = gC
	cC = gD
D:
	tt = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < tt {
		iZ = cl
		i0 = cm
		i1 = co
		bH = cp
		bI = cq
		bJ = cr
		bK = cs
		bL = ct
		bM = cu
		bN = cv
		bO = cw
		bP = cx
		bQ = cy
		bR = cz
		bS = cA
		bT = cB
		bU = cC
		goto C
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = tu
	if tu != 0 {
		iZ = cl
		i0 = cm
		i1 = co
		bH = cp
		bI = cq
		bJ = cr
		bK = cs
		bL = ct
		bM = cu
		bN = cv
		bO = cw
		bP = cx
		bQ = cy
		bR = cz
		bS = cA
		bT = cB
		bU = cC
		goto C
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	iZ = cl
	i0 = cm
	i1 = co
	bH = cp
	bI = cq
	bJ = cr
	bK = cs
	bL = ct
	bM = cu
	bN = cv
	bO = cw
	bP = cx
	bQ = cy
	bR = cz
	bS = cA
	bT = cB
	bU = cC
C:
	if bJ == 0 {
		goto E
	}
	tv = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < tv {
		goto E
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = tw
	if tw != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
E:
	if bK == 0 {
		goto F
	}
	tx = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < tx {
		goto F
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = ty
	if ty != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
F:
	if bL == 0 {
		goto G
	}
	tz = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < tz {
		goto G
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = tA
	if tA != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
G:
	if bM == 0 {
		goto H
	}
	tB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < tB {
		goto H
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = tC
	if tC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
H:
	if bI == 0 {
		goto I
	}
	tD = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < tD {
		goto I
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = tE
	if tE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
I:
	if bU == 0 {
		goto J
	}
	tF = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < tF {
		goto J
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = tG
	if tG != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
J:
	if bT == 0 {
		goto K
	}
	tH = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tH {
		goto K
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tI
	if tI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
K:
	if bS == 0 {
		goto L
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tJ {
		goto L
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tK
	if tK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
L:
	if bR == 0 {
		goto M
	}
	tL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < tL {
		goto M
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tM
	if tM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
M:
	if bQ == 0 {
		goto N
	}
	tN = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < tN {
		goto N
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = tO
	if tO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
N:
	if bP == 0 {
		goto O
	}
	tP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < tP {
		goto O
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = tQ
	if tQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
O:
	if bO == 0 {
		goto P
	}
	tR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < tR {
		goto P
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = tS
	if tS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
P:
	if bN == 0 {
		goto Q
	}
	tT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < tT {
		goto Q
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = tU
	if tU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
Q:
	if bH == 0 {
		goto R
	}
	tV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < tV {
		goto R
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = tW
	if tW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
R:
	tX = i1
	tY = iZ
	tZ = i0
b4:
	gE = tZ
	kI = tX
	kJ = tY
af:
	t1 = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < t1 {
		goto ag
	}
	t2 = t1 + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = t2
	if t2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
ag:
	m.G0 = kJ + 112
	return kI
m:
	t0 = m.G1
	Fn9467(m, t0+82045, i3, t0+2593)
	a = m.M
	gE = i2
	kI = 0
	kJ = b
	goto af
bY:
	kN = m.Env.PyErr_Occurred(m)
	a = m.M
	if kN == 0 {
		goto b5
	}
	t6 = m.G15
	t7 = *(*int32)(unsafe.Add(a, uint32(t6)))
	t8 = m.Env.PyErr_GivenExceptionMatches(m, kN, t7)
	a = m.M
	if t8 == 0 {
		goto b6
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	kO = Fn9486(m, i4)
	a = m.M
	if kO != 0 {
		a1 = kO
		goto Y
	}
b6:
	i2 = l1
	i3 = 289
	goto m
ah:
	E = 0
	dy = E
	dz = E
	bz = l0
	dA = k
	dB = 295
	dC = E
	dD = E
	dE = E
	dF = E
	dG = E
	dH = E
	dI = E
	dJ = E
	dK = E
	dL = E
	dM = E
	dN = E
	dO = E
	dP = E
	dQ = E
	goto k
a:
	s3 = m.G1
	Fn9467(m, s3+82045, Q, s3+2593)
	a = m.M
	cl = b
	cm = O
	cn = P
	co = 0
	cp = R
	cq = S
	cr = T
	cs = U
	ct = V
	cu = W
	cv = X
	cw = Y
	cx = Z
	cy = aa
	cz = ab
	cA = ac
	cB = ad
	cC = ae
	goto D
i:
	N = 0
	O = k
	P = l
	Q = dw
	R = dx
	S = N
	T = N
	U = N
	V = N
	W = N
	X = N
	Y = N
	Z = N
	aa = N
	ab = N
	ac = N
	ad = N
	ae = N
	goto a
ai:
	dw = 296
	dx = 0
	goto i
aj:
	o = 0
	dR = o
	dS = o
	dT = o
	dU = k
	dV = 296
	dW = l
	dX = o
	dY = o
	bA = J
	dZ = o
	d0 = o
	d1 = o
	d2 = o
	d3 = o
	d4 = o
	d5 = o
	d6 = o
	d7 = o
	d8 = o
	d9 = o
	ea = o
	eb = o
	ec = o
	ed = o
	ee = o
	ef = o
	eg = o
	eh = o
	goto l
c:
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	O = bi
	P = bj
	Q = bk
	R = bl
	S = bm
	T = bn
	U = bo
	V = bp
	W = bq
	X = br
	Y = bs
	Z = bt
	aa = bu
	ab = bv
	ac = bw
	ad = bx
	ae = by
	goto a
ak:
	dw = 298
	dx = 0
	goto i
al:
	p = 0
	ib = p
	ic = b
	id = k
	ie = 298
	ig = l
	ih = au
	ii = p
	ij = p
	ik = p
	il = p
	im = p
	in = p
	io = p
	ip = p
	iq = p
	ir = p
	is = p
	it = p
	iu = p
	iv = p
	iw = p
	ix = p
	iy = p
	iz = p
	iA = p
	iB = p
	iC = p
	goto b2
am:
	D = 0
	ei = sJ
	ej = D
	ek = b
	el = sK
	em = sL
	en = sM
	eo = D
	ep = D
	eq = D
	er = sN
	es = sO
	et = sP
	eu = sQ
	ev = sR
	ew = D
	ex = D
	ey = D
	ez = D
	eA = D
	eB = D
	eC = D
	eD = D
	eE = D
	eF = D
	eG = D
	eH = D
	eI = sS
	eJ = D
	goto ad
an:
	sJ = sC
	sK = k
	sL = sD
	sM = l
	sN = sE
	sO = sF
	sP = sG
	sQ = sH
	sR = sI
	sS = 0
	goto am
S:
	hp = 0
	sC = s
	sD = kF
	sE = hp
	sF = kG
	sG = hp
	sH = hp
	sI = hp
	goto an
ao:
	dv = 0
	if kp == dv {
		hq = kn
		hr = ko
		hs = kq
		ht = kr
		hu = ks
		hv = kt
		hw = ku
		hx = kv
		hy = kw
		hz = kx
		hA = ky
		hB = kz
		hC = kA
		hD = dv
		hE = dv
		hF = kB
		hG = kC
		hH = kD
		hI = kE
		goto aa
	}
	dy = kn
	dz = ko
	bz = kp
	dA = kq
	dB = kr
	dC = ks
	dD = kt
	dE = ku
	dF = kv
	dG = dv
	dH = kw
	dI = kx
	dJ = ky
	dK = kz
	dL = kA
	dM = dv
	dN = kB
	dO = kC
	dP = kD
	dQ = kE
	goto k
n:
	sA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < sA {
		goto ap
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = sB
	if sB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	xF = Fn9628(m)
	a = m.M
	if xF != 0 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hm
	xG = m.G1
	xH = m.G38
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	xJ = m.Env.PyErr_Format(m, xI, xG+37992, b+80)
	a = m.M
b7:
	at = 0
	kn = at
	ko = at
	kp = ho
	kq = k
	kr = 298
	ks = l
	kt = bZ
	ku = at
	kv = hn
	kw = at
	kx = at
	ky = at
	kz = at
	kA = at
	kB = at
	kC = at
	kD = at
	kE = 0
	goto ao
o:
	a0 = 0
	O = k
	P = l
	Q = hi
	R = hj
	S = a0
	T = f
	U = d
	V = c
	W = e
	X = hk
	Y = a0
	Z = a0
	aa = a0
	ab = a0
	ac = a0
	ad = a0
	ae = a0
	goto a
aq:
	hi = 299
	hj = lY
	hk = 0
	goto o
ar:
	sC = sx
	sD = sy
	sE = sz
	sF = f
	sG = d
	sH = c
	sI = e
	goto an
as:
	aJ = 0
	cl = b
	cm = k
	cn = l
	co = l2
	cp = aJ
	cq = 0
	cr = f
	cs = d
	ct = c
	cu = e
	cv = aJ
	cw = aJ
	cx = aJ
	cy = aJ
	cz = aJ
	cA = aJ
	cB = aJ
	cC = aJ
	goto D
at:
	hi = sw
	hj = 0
	hk = mI
	goto o
T:
	hi = kl
	hj = km
	hk = 0
	goto o
U:
	O = g
	P = j9
	Q = ka
	R = kb
	S = kc
	T = f
	U = d
	V = c
	W = e
	X = kd
	Y = ke
	Z = kf
	aa = kg
	ab = kh
	ac = ki
	ad = kj
	ae = kk
	goto a
g:
	aI = 0
	j9 = l
	ka = cj
	kb = ck
	kc = aI
	kd = aI
	ke = aI
	kf = aI
	kg = aI
	kh = aI
	ki = aI
	kj = aI
	kk = aI
	goto U
au:
	G = 0
	fB = G
	fC = b
	fD = g
	fE = ss
	fF = st
	fG = G
	fH = G
	fI = su
	fJ = f
	fK = d
	fL = c
	fM = e
	fN = G
	fO = G
	fP = G
	fQ = G
	fR = G
	fS = G
	fT = G
	fU = G
	fV = G
	fW = G
	fX = G
	fY = G
	fZ = sv
	f0 = l0
	goto ae
av:
	O = g
	P = A
	Q = sh
	R = si
	S = sj
	T = f
	U = d
	V = c
	W = e
	X = sk
	Y = sl
	Z = sm
	aa = sn
	ab = so
	ac = sp
	ad = sq
	ae = sr
	goto a
d:
	aZ = 0
	sh = bf
	si = bg
	sj = ag
	sk = aZ
	sl = aZ
	sm = aZ
	sn = aZ
	so = aZ
	sp = aZ
	sq = aZ
	sr = aZ
	goto av
aw:
	aB = 0
	dR = aB
	dS = r6
	dT = r7
	dU = g
	dV = r8
	dW = A
	dX = r9
	dY = sa
	bA = sb
	dZ = aB
	d0 = ag
	d1 = f
	d2 = d
	d3 = c
	d4 = e
	d5 = aB
	d6 = sc
	d7 = sd
	d8 = se
	d9 = sf
	ea = sg
	eb = aB
	ec = aB
	ed = aB
	ee = aB
	ef = aB
	eg = aB
	eh = aB
	goto l
e:
	aY = 0
	j9 = bb
	ka = bc
	kb = bd
	kc = be
	kd = aY
	ke = aY
	kf = aY
	kg = aY
	kh = aY
	ki = aY
	kj = aY
	kk = aY
	goto U
ax:
	dR = rJ
	dS = rK
	dT = rL
	dU = g
	dV = rM
	dW = rN
	dX = rO
	dY = rP
	bA = rQ
	dZ = rR
	d0 = rS
	d1 = f
	d2 = d
	d3 = c
	d4 = e
	d5 = rT
	d6 = rU
	d7 = rV
	d8 = rW
	d9 = rX
	ea = rY
	eb = rZ
	ec = r0
	ed = r1
	ee = r2
	ef = r3
	eg = r4
	eh = r5
	goto l
ay:
	oA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < oA {
		goto az
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = oB
	if oB != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
az:
	if oz != 0 {
		goto b8
	}
	jF = 324
	wh = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[106])))
	aQ = Fn9465(m, wi)
	a = m.M
	if aQ == 0 {
		bb = j
		bc = jF
		bd = gZ
		be = n
		goto e
	}
	wj = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	wk = m.G28
	if wj == wk {
		goto b9
	}
	oG = b + 104
	c3 = aQ
	oH = -2147483647
	jI = 0
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jI
	wl = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = wm
	c4 = Fn9476(m, c3, oG, oH)
	a = m.M
	Fn9445(m, jI)
	a = m.M
	oI = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < oI {
		goto aA
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = oJ
	if oJ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aA:
	jJ = 0
	if c4 == jJ {
		bb = j
		bc = jF
		bd = jJ
		be = n
		goto e
	}
	jK = 0
	Fn9517(m, c4, jK, jK, jK)
	a = m.M
	oK = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < oK {
		bb = j
		bc = jF
		bd = jJ
		be = n
		goto e
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = oL
	w = 0
	oM = 324
	if oL == w {
		bh = c4
		bi = g
		bj = j
		bk = oM
		bl = w
		bm = n
		bn = f
		bo = d
		bp = c
		bq = e
		br = w
		bs = w
		bt = w
		bu = w
		bv = w
		bw = w
		bx = w
		by = w
		goto c
	}
	O = g
	P = j
	Q = oM
	R = w
	S = n
	T = f
	U = d
	V = c
	W = e
	X = w
	Y = w
	Z = w
	aa = w
	ab = w
	ac = w
	ad = w
	ae = w
	goto a
aB:
	hq = oh
	hr = oi
	hs = oj
	ht = ok
	hu = ol
	hv = om
	hw = on
	hx = oo
	hy = op
	hz = oq
	hA = or
	hB = os
	hC = ot
	hD = ou
	hE = ov
	hF = ow
	hG = ox
	hH = oy
	hI = 0
	goto aa
cb:
	lG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lG {
		goto aC
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lH
	if lH != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aC:
	lI = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[104])))
	jf = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[108])))
	uO = *(*int32)(unsafe.Add(a, uint32(jf)+12))
	cJ = m.Env.X_PyDict_GetItem_KnownHash(m, uN, jf, uO)
	a = m.M
	if cJ == 0 {
		goto cc
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lJ {
		bX = cJ
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lJ + 1
	bX = cJ
aD:
	uS = *(*int32)(unsafe.Add(a, uint32(au)+4))
	uT = m.G28
	if uS == uT {
		goto cd
	}
	lQ = b + 104
	cK = au
	bY = 0
	lR = -2147483646
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bY
	s = Fn9476(m, cK, lQ, lR)
	a = m.M
	if bY == 0 {
		goto V
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lS {
		goto V
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lT
	if lT != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
V:
	lU = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < lU {
		goto aE
	}
	lV = lU + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = lV
	if lV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aE:
	lW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lW {
		goto aF
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lX
	if lX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aF:
	lY = 0
	if s != 0 {
		goto cf
	}
	dw = 298
	dx = lY
	goto i
bZ:
	kP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kP {
		goto aG
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = kQ
	if kQ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aG:
	kR = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < kR {
		goto aH
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = kS
	if kS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aH:
	t9 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[109])))
	kT = Fn9673(m, k, ua)
	a = m.M
	if !(0 <= kT) {
		i2 = k
		i3 = 290
		goto m
	}
	if kT == 0 {
		goto cg
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kU {
		tX = l2
		tY = b
		tZ = k
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kU + 1
	gE = k
	kI = l2
	kJ = b
	goto af
cg:
	kV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kV {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = kV + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	ub = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	gF = m.Env.PyObject_VectorcallMethod(m, uc, b+100, int32(-2147483646), int32(0))
	a = m.M
	kW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < kW {
		goto aI
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = kX
	if kX != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aI:
	if gF == 0 {
		i2 = k
		i3 = 294
		goto m
	}
	kY = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < kY {
		goto aJ
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = kZ
	if kZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
aJ:
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k0 + 1
ci:
	k1 = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[104])))
	i5 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[105])))
	ue = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, ud, i5, ue)
	a = m.M
	if cE == 0 {
		goto cj
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < k2 {
		bV = cE
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = k2 + 1
	bV = cE
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bV
	ui = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	l = m.Env.PyObject_VectorcallMethod(m, uj, b+100, int32(-2147483646), int32(0))
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k5 {
		goto aL
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = k6
	if k6 != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aL:
	k7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < k7 {
		goto aM
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = k8
	if k8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aM:
	if l != 0 {
		goto ck
	}
	i2 = k
	i3 = 295
	goto m
cj:
	k3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k3 == 0 {
		goto cl
	}
	uf = m.G15
	ug = *(*int32)(unsafe.Add(a, uint32(uf)))
	uh = m.Env.PyErr_GivenExceptionMatches(m, k3, ug)
	a = m.M
	if uh == 0 {
		goto ah
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cl:
	k4 = Fn9486(m, i5)
	a = m.M
	if k4 == 0 {
		goto ah
	}
	bV = k4
	goto aK
ck:
	k9 = m.Env.PyObject_Size(m, l)
	a = m.M
	if k9 == -1 {
		goto ai
	}
	J = m.Env.PyLong_FromSsize_t(m, k9)
	a = m.M
	if J == 0 {
		goto ai
	}
	la = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[104])))
	i6 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[105])))
	ul = *(*int32)(unsafe.Add(a, uint32(i6)+12))
	cF = m.Env.X_PyDict_GetItem_KnownHash(m, uk, i6, ul)
	a = m.M
	if cF == 0 {
		goto cm
	}
	lb = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < lb {
		H = cF
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = lb + 1
	H = cF
aN:
	up = m.G5
	if J != up {
		goto cn
	}
	uq = m.G5
	if H != uq {
		goto aO
	}
	a2 = 0
h:
	lo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lo {
		goto aP
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lp
	if lp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aP:
	lq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lq {
		goto aQ
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = lr
	if lr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aQ:
	if a2 == 0 {
		goto co
	}
	gH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gH
	uA = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = uB
	uC = m.G54
	uD = *(*int32)(unsafe.Add(a, uint32(uC)))
	cH = Fn9476(m, uD, b+104, -2147483647)
	a = m.M
	Fn9445(m, gH)
	a = m.M
	ls = 297
	if cH == gH {
		dw = ls
		dx = gH
		goto i
	}
	gI = 0
	Fn9517(m, cH, gI, gI, gI)
	a = m.M
	lt = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < lt {
		dw = ls
		dx = gI
		goto i
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = lu
	i = 0
	lv = 297
	if lu != 0 {
		O = k
		P = l
		Q = lv
		R = i
		S = i
		T = i
		U = i
		V = i
		W = i
		X = i
		Y = i
		Z = i
		aa = i
		ab = i
		ac = i
		ad = i
		ae = i
		goto a
	}
	bh = cH
	bi = k
	bj = l
	bk = lv
	bl = i
	bm = i
	bn = i
	bo = i
	bp = i
	bq = i
	br = i
	bs = i
	bt = i
	bu = i
	bv = i
	bw = i
	bx = i
	by = i
	goto c
cm:
	lc = m.Env.PyErr_Occurred(m)
	a = m.M
	if lc == 0 {
		goto cp
	}
	um = m.G15
	un = *(*int32)(unsafe.Add(a, uint32(um)))
	uo = m.Env.PyErr_GivenExceptionMatches(m, lc, un)
	a = m.M
	if uo == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cp:
	ld = Fn9486(m, i6)
	a = m.M
	if ld == 0 {
		goto aj
	}
	H = ld
	goto aN
W:
	a2 = base.B2i32(jd != 0)
	goto h
cq:
	uy = *(*int32)(unsafe.Add(a, uint32(J)+12))
	uz = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jd = uy - uz
	goto W
aR:
	ln = 0
	if ln <= jc {
		a2 = jc
		goto h
	}
	af = 0
	oh = H
	oi = af
	oj = k
	ok = 296
	ol = l
	om = af
	on = af
	oo = J
	op = af
	oq = ln
	or = af
	os = af
	ot = af
	ou = af
	ov = af
	ow = af
	ox = af
	oy = af
	goto aB
aO:
	uw = m.Env.PyObject_RichCompare(m, J, H, int32(3))
	a = m.M
	ux = Fn9640(m, uw)
	a = m.M
	jc = ux
	goto aR
cn:
	if J == H {
		a2 = 0
		goto h
	}
	le = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ur = m.G26
	if le != ur {
		goto cr
	}
	gG = *(*int32)(unsafe.Add(a, uint32(J)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if gG != i7 {
		goto cs
	}
	cG = int32(uint32(gG) >> 3)
ct:
	lk = 0
	if cG == lk {
		a2 = lk
		goto h
	}
	if cG == 1 {
		goto cq
	}
	ll = cG<<2 + 8
	i8 = cG
	i9 = J + ll
	ja = H + ll
cu:
	us = *(*int32)(unsafe.Add(a, uint32(i9)))
	ut = *(*int32)(unsafe.Add(a, uint32(ja)))
	jb = us - ut
	if uint32(i8) < 2 {
		jd = jb
		goto W
	}
	lm = -4
	if jb == 0 {
		i8 = i8 + -1
		i9 = i9 + lm
		ja = ja + lm
		goto cu
	}
	jd = jb
	goto W
cr:
	uu = m.G27
	if le != uu {
		goto aO
	}
	uv = Fn9674(m, J, H)
	a = m.M
	jc = uv
	goto aR
cs:
	lf = 3
	lg = gG & lf
	if lg != i7&lf {
		a2 = 1
		goto h
	}
	lh = 1
	li = 3
	lj = int32(uint32(gG) >> (uint(li) % 32))
	if base.B2i32(lj-int32(uint32(i7)>>(uint(li)%32)) != 0)&base.B2i32(lg != lh) != 0 {
		a2 = lh
		goto h
	}
	cG = lj
	goto ct
co:
	lw = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[104])))
	je = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[113])))
	uF = *(*int32)(unsafe.Add(a, uint32(je)+12))
	cI = m.Env.X_PyDict_GetItem_KnownHash(m, uE, je, uF)
	a = m.M
	if cI == 0 {
		goto cv
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lx {
		aD = cI
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = lx + 1
	aD = cI
aS:
	uJ = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[114])))
	uK = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	lB = *(*int32)(unsafe.Add(a, uint32(uK)+72))
	if lB == 0 {
		goto cw
	}
	uL = m.T0[lB].(func(*base.Module, int32, int32) int32)(m, aD, lA)
	a = m.M
	au = uL
cx:
	if au != 0 {
		goto cb
	}
	lC = aD
	lD = k
	lE = 298
	lF = l
	goto b0
cv:
	ly = m.Env.PyErr_Occurred(m)
	a = m.M
	if ly == 0 {
		goto cy
	}
	uG = m.G15
	uH = *(*int32)(unsafe.Add(a, uint32(uG)))
	uI = m.Env.PyErr_GivenExceptionMatches(m, ly, uH)
	a = m.M
	if uI == 0 {
		goto ak
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cy:
	lz = Fn9486(m, je)
	a = m.M
	if lz == 0 {
		goto ak
	}
	aD = lz
	goto aS
cw:
	uM = m.Env.PyObject_GetAttr(m, aD, lA)
	a = m.M
	au = uM
	goto cx
cc:
	lK = m.Env.PyErr_Occurred(m)
	a = m.M
	if lK == 0 {
		goto cz
	}
	uP = m.G15
	uQ = *(*int32)(unsafe.Add(a, uint32(uP)))
	uR = m.Env.PyErr_GivenExceptionMatches(m, lK, uQ)
	a = m.M
	if uR == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	lL = Fn9486(m, jf)
	a = m.M
	if lL == 0 {
		goto al
	}
	bX = lL
	goto aD
cd:
	jg = *(*int32)(unsafe.Add(a, uint32(au)+8))
	jh = *(*int32)(unsafe.Add(a, uint32(au)+12))
	lM = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < lM {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = lM + 1
cA:
	lN = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < lN {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = lN + 1
cB:
	lO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lO {
		goto aT
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = lP
	if lP != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aT:
	lQ = b + 100
	cK = jg
	bY = jh
	lR = 3
	goto ce
cf:
	lZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	uU = m.G21
	if lZ == uU {
		goto cC
	}
	uV = m.G20
	if lZ != uV {
		goto cD
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if l3 != 4 {
		cL = l3
		goto aU
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	l5 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < l5 {
		ji = l4
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = l5 + 1
	uW = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ji = uW
cE:
	gK = *(*int32)(unsafe.Add(a, uint32(ji)+4))
	l6 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < l6 {
		jj = ji
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = l6 + 1
	uX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	jj = uX
cF:
	gL = *(*int32)(unsafe.Add(a, uint32(jj)+8))
	l7 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < l7 {
		l8 = jj
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = l7 + 1
	uY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	l8 = uY
cG:
	jk = *(*int32)(unsafe.Add(a, uint32(l8)+12))
	l9 = *(*int32)(unsafe.Add(a, uint32(jk)))
	if l9 <= 1073741823 {
		mi = l9
		mj = gJ
		mk = gK
		ml = gL
		jn = jk
		goto aV
	}
	cM = gJ
	cN = gK
	cO = gL
	cP = jk
aW:
	mm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mm {
		f = cM
		d = cN
		c = cO
		e = cP
		goto p
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mn
	if mn == 0 {
		mu = s
		mv = cM
		mw = cN
		mx = cO
		my = cP
		goto aX
	}
	f = cM
	d = cN
	c = cO
	e = cP
p:
	mz = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[104])))
	jp = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[115])))
	ve = *(*int32)(unsafe.Add(a, uint32(jp)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, vd, jp, ve)
	a = m.M
	if cS == 0 {
		goto cH
	}
	mA = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < mA {
		a4 = cS
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = mA + 1
	a4 = cS
aY:
	mD = 0
	mE = Fn9675(m, f, a4)
	a = m.M
	if mD <= mE {
		goto cI
	}
	sx = a4
	sy = 299
	sz = mD
	goto ar
aX:
	m.Env.X_Py_Dealloc(m, mu)
	a = m.M
	f = mv
	d = mw
	c = mx
	e = my
	goto p
cJ:
	mo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < mo {
		goto aZ
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = mp
	if mp != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aZ:
	u6 = m.G1
	u7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(u7)+112))
	bZ = m.T0[cQ].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if bZ != 0 {
		goto cK
	}
	jo = 0
	hl = jo
	hm = u6 + 18628
	hn = jo
	ho = jo
	goto n
a0:
	kF = 298
	kG = 0
	goto S
cD:
	I = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if I != 0 {
		goto cJ
	}
	goto a0
aV:
	*(*int32)(unsafe.Add(a, uint32(jn))) = mi + 1
	cM = mj
	cN = mk
	cO = ml
	cP = jn
	goto aW
cL:
	gM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	me = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < me {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = me + 1
cM:
	gN = *(*int32)(unsafe.Add(a, uint32(s)+20))
	mf = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < mf {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = mf + 1
cN:
	gO = *(*int32)(unsafe.Add(a, uint32(s)+24))
	mg = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < mg {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = mg + 1
cO:
	jm = *(*int32)(unsafe.Add(a, uint32(s)+28))
	mh = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741824 <= mh {
		cM = gM
		cN = gN
		cO = gO
		cP = jm
		goto aW
	}
	mi = mh
	mj = gM
	mk = gN
	ml = gO
	jn = jm
	goto aV
aU:
	if cL < 5 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 4
	uZ = m.G1
	u0 = m.G38
	u1 = *(*int32)(unsafe.Add(a, uint32(u0)))
	u2 = m.Env.PyErr_Format(m, u1, uZ+88972, b+48)
	a = m.M
	goto a0
cC:
	ma = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ma == 4 {
		goto cL
	}
	cL = ma
	goto aU
cP:
	jl = 0
	mb = 298
	if cL < jl {
		kF = mb
		kG = jl
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cL
	mc = m.G1
	if cL == 1 {
		goto cQ
	}
	md = 18628
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mc + md
	u3 = m.G38
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)))
	u5 = m.Env.PyErr_Format(m, u4, mc+37992, b+64)
	a = m.M
	kF = mb
	kG = jl
	goto S
cQ:
	md = 89434
	goto cR
cK:
	u8 = m.G1
	mq = 0
	a3 = m.T0[cQ].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if a3 == 0 {
		hl = 1
		hm = u8 + 89434
		hn = mq
		ho = 0
		goto n
	}
	u9 = m.G1
	b0 = m.T0[cQ].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if b0 == 0 {
		hl = 2
		hm = u9 + 18628
		hn = mq
		ho = a3
		goto n
	}
	va = m.G1
	cR = m.T0[cQ].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	if cR == 0 {
		hl = 3
		hm = va + 18628
		hn = b0
		ho = a3
		goto n
	}
	mr = 0
	vb = m.T0[cQ].(func(*base.Module, int32) int32)(m, I)
	a = m.M
	vc = Fn9627(m, vb, 4)
	a = m.M
	if !(mr <= vc) {
		ak = 0
		dy = ak
		dz = ak
		bz = a3
		dA = k
		dB = 298
		dC = l
		dD = bZ
		dE = ak
		dF = b0
		dG = ak
		dH = ak
		dI = mr
		dJ = ak
		dK = ak
		dL = ak
		dM = ak
		dN = ak
		dO = ak
		dP = I
		dQ = cR
		goto k
	}
	ms = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ms {
		f = bZ
		d = a3
		c = b0
		e = cR
		goto p
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = mt
	if mt != 0 {
		f = bZ
		d = a3
		c = b0
		e = cR
		goto p
	}
	mu = I
	mv = bZ
	mw = a3
	mx = b0
	my = cR
	goto aX
cH:
	mB = m.Env.PyErr_Occurred(m)
	a = m.M
	if mB == 0 {
		goto cS
	}
	vf = m.G15
	vg = *(*int32)(unsafe.Add(a, uint32(vf)))
	vh = m.Env.PyErr_GivenExceptionMatches(m, mB, vg)
	a = m.M
	if vh == 0 {
		goto aq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cS:
	mC = Fn9486(m, jp)
	a = m.M
	if mC == 0 {
		goto aq
	}
	a4 = mC
	goto aY
cI:
	mF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < mF {
		goto a1
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = mG
	if mG != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a1:
	if mE == 0 {
		goto cT
	}
	mH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = mH + 1
	goto as
cT:
	mI = 0
	mJ = 302
	vi = m.G1
	vj = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[109])))
	mK = Fn9676(m, d, vj)
	a = m.M
	if mK < mI {
		sw = mJ
		goto at
	}
	if mK != 0 {
		goto cU
	}
	jq = 0
	vk = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[116])))
	mL = Fn9666(m, e, vl)
	a = m.M
	if mL < jq {
		kl = mJ
		km = jq
		goto T
	}
	if mL == 0 {
		goto cV
	}
cU:
	jr = 303
	vm = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[106])))
	aK = Fn9465(m, vn)
	a = m.M
	if aK == 0 {
		sw = jr
		goto at
	}
	vo = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	vp = m.G28
	if vo == vp {
		goto cW
	}
	mQ = b + 104
	cT = aK
	mR = -2147483647
	ju = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ju
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = vr
	cU = Fn9476(m, cT, mQ, mR)
	a = m.M
	Fn9445(m, ju)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mS {
		goto a2
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mT
	if mT != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
a2:
	jv = 0
	if cU == jv {
		kl = jr
		km = jv
		goto T
	}
	jw = 0
	Fn9517(m, cU, jw, jw, jw)
	a = m.M
	mU = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mU {
		kl = jr
		km = jv
		goto T
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mV
	q = 0
	mW = 303
	if mV == q {
		bh = cU
		bi = k
		bj = l
		bk = mW
		bl = q
		bm = q
		bn = f
		bo = d
		bp = c
		bq = e
		br = q
		bs = q
		bt = q
		bu = q
		bv = q
		bw = q
		bx = q
		by = q
		goto c
	}
	O = k
	P = l
	Q = mW
	R = q
	S = q
	T = f
	U = d
	V = c
	W = e
	X = q
	Y = q
	Z = q
	aa = q
	ab = q
	ac = q
	ad = q
	ae = q
	goto a
cV:
	vs = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[118])))
	b1 = Fn9465(m, vt)
	a = m.M
	if b1 != 0 {
		goto cY
	}
	hi = 305
	hj = jq
	hk = 0
	goto o
cW:
	js = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	jt = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	mM = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < mM {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(jt))) = mM + 1
cZ:
	mN = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < mN {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(js))) = mN + 1
c0:
	mO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mO {
		goto a3
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = mP
	if mP != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a3:
	mQ = b + 100
	cT = js
	mR = 2
	ju = jt
	goto cX
cY:
	g = Fn9665(m, k, b1, 1)
	a = m.M
	if g == 0 {
		sx = b1
		sy = 305
		sz = 0
		goto ar
	}
	mX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < mX {
		goto a4
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = mY
	if mY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
a4:
	mZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < mZ {
		goto a5
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = m0
	if m0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a5:
	jx = 0
	m1 = Fn9677(m, c, g)
	a = m.M
	if !(jx <= m1) {
		cj = 306
		ck = jx
		goto g
	}
	if m1 == 0 {
		goto c1
	}
	jy = 307
	vu = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[106])))
	aL = Fn9465(m, vv)
	a = m.M
	if aL == 0 {
		cj = jy
		ck = jx
		goto g
	}
	vw = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	vx = m.G28
	if vw == vx {
		goto c2
	}
	m6 = b + 104
	cV = aL
	m7 = -2147483647
	jB = 0
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jB
	vy = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = vz
	cW = Fn9476(m, cV, m6, m7)
	a = m.M
	Fn9445(m, jB)
	a = m.M
	m8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < m8 {
		goto a6
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = m9
	if m9 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
a6:
	jC = 0
	if cW == jC {
		cj = jy
		ck = jC
		goto g
	}
	jD = 0
	Fn9517(m, cW, jD, jD, jD)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < na {
		cj = jy
		ck = jC
		goto g
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = nb
	r = 0
	nc = 307
	if nb == r {
		bh = cW
		bi = g
		bj = l
		bk = nc
		bl = r
		bm = r
		bn = f
		bo = d
		bp = c
		bq = e
		br = r
		bs = r
		bt = r
		bu = r
		bv = r
		bw = r
		bx = r
		by = r
		goto c
	}
	O = g
	P = l
	Q = nc
	R = r
	S = r
	T = f
	U = d
	V = c
	W = e
	X = r
	Y = r
	Z = r
	aa = r
	ab = r
	ac = r
	ad = r
	ae = r
	goto a
c1:
	nd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nd {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nd + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	ne = 0
	vA = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[110])))
	gP = m.Env.PyObject_VectorcallMethod(m, vB, b+100, int32(-2147483646), ne)
	a = m.M
	Fn9445(m, l0)
	a = m.M
	if gP != 0 {
		goto c5
	}
	cj = 309
	ck = ne
	goto g
c2:
	jz = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	jA = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	m2 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < m2 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(jA))) = m2 + 1
c6:
	m3 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < m3 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(jz))) = m3 + 1
c7:
	m4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < m4 {
		goto a7
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = m5
	if m5 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a7:
	m6 = b + 100
	cV = jz
	m7 = 2
	jB = jA
	goto c3
c5:
	nf = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < nf {
		goto a8
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = ng
	if ng != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
a8:
	nh = 0
	ag = Fn9665(m, g, c, nh)
	a = m.M
	if ag == 0 {
		cj = 310
		ck = nh
		goto g
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ni {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ni + 1
c8:
	vC = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[118])))
	cX = Fn9465(m, vD)
	a = m.M
	if cX == 0 {
		ss = 311
		st = l
		su = ag
		sv = 0
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	vE = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cX
	gQ = 0
	A = m.Env.PyObject_VectorcallMethod(m, vF, b+100, int32(-2147483646), gQ)
	a = m.M
	Fn9445(m, l0)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < nj {
		goto a9
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = nk
	if nk != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
a9:
	if A == 0 {
		bb = l
		bc = 311
		bd = gQ
		be = ag
		goto e
	}
	nl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < nl {
		goto ba
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = nm
	if nm != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ba:
	nn = 312
	no = m.Env.PyObject_Size(m, A)
	a = m.M
	if no == -1 {
		bf = nn
		bg = gQ
		goto d
	}
	b2 = m.Env.PyLong_FromSsize_t(m, no)
	a = m.M
	if b2 == 0 {
		bf = nn
		bg = gQ
		goto d
	}
	vG = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[118])))
	b3 = Fn9465(m, vH)
	a = m.M
	if b3 != 0 {
		goto c9
	}
	np = 0
	ns = np
	nt = np
da:
	a5 = 0
	r6 = ns
	r7 = a5
	r8 = 312
	r9 = a5
	sa = a5
	sb = b2
	sc = a5
	sd = a5
	se = a5
	sf = a5
	sg = nt
	goto aw
db:
	nu = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < nu {
		goto bb
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = nv
	if nv != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bb:
	nw = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < nw {
		goto bc
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = nx
	if nx != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bc:
	if nr == 0 {
		goto dc
	}
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gR
	vI = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = vJ
	vK = m.G54
	vL = *(*int32)(unsafe.Add(a, uint32(vK)))
	cY = Fn9476(m, vL, b+104, -2147483647)
	a = m.M
	Fn9445(m, gR)
	a = m.M
	ny = 313
	if cY == gR {
		bf = ny
		bg = gR
		goto d
	}
	gS = 0
	Fn9517(m, cY, gS, gS, gS)
	a = m.M
	nz = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < nz {
		bf = ny
		bg = gS
		goto d
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = nA
	u = 0
	nB = 313
	if nA == u {
		bh = cY
		bi = g
		bj = A
		bk = nB
		bl = u
		bm = ag
		bn = f
		bo = d
		bp = c
		bq = e
		br = u
		bs = u
		bt = u
		bu = u
		bv = u
		bw = u
		bx = u
		by = u
		goto c
	}
	O = g
	P = A
	Q = nB
	R = u
	S = ag
	T = f
	U = d
	V = c
	W = e
	X = u
	Y = u
	Z = u
	aa = u
	ab = u
	ac = u
	ad = u
	ae = u
	goto a
c9:
	nq = 0
	nr = Fn9678(m, b2, b3)
	a = m.M
	if nq <= nr {
		goto db
	}
	ns = b3
	nt = nq
	goto da
dc:
	nC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nC {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = nC + 1
dd:
	vM = m.G1
	vN = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[120])))
	cZ = Fn9465(m, vN)
	a = m.M
	if cZ == 0 {
		aE = 0
		r6 = aE
		r7 = aE
		r8 = 314
		r9 = aE
		sa = aE
		sb = A
		sc = aE
		sd = aE
		se = aE
		sf = aE
		sg = aE
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	vO = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cZ
	nD = 0
	av = m.Env.PyObject_VectorcallMethod(m, vP, b+100, int32(-2147483646), nD)
	a = m.M
	Fn9445(m, A)
	a = m.M
	nE = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < nE {
		goto bd
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = nF
	if nF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bd:
	nG = 314
	if av == 0 {
		bf = nG
		bg = nD
		goto d
	}
	vQ = m.G11
	if av == vQ {
		goto be
	}
	vR = m.G12
	if av == vR {
		goto be
	}
	vS = m.G5
	if av != vS {
		goto de
	}
be:
	vT = m.G11
	nJ = base.B2i32(av == vT)
df:
	nK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < nK {
		goto bf
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = nL
	if nL != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bf:
	if nJ != 0 {
		goto bg
	}
	nM = 0
	nN = Fn9675(m, c, g)
	a = m.M
	if nN < nM {
		bf = nG
		bg = nM
		goto d
	}
	if nN == 0 {
		goto bg
	}
	nO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nO {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nO + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	nP = 0
	vU = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[110])))
	gT = m.Env.PyObject_VectorcallMethod(m, vV, b+100, int32(-2147483646), nP)
	a = m.M
	Fn9445(m, l0)
	a = m.M
	if gT != 0 {
		goto dh
	}
	bf = 318
	bg = nP
	goto d
de:
	nH = 0
	nI = m.Env.PyObject_IsTrue(m, av)
	a = m.M
	if nH <= nI {
		nJ = nI
		goto df
	}
	B = 0
	hJ = av
	hK = B
	hL = b
	hM = g
	hN = 314
	hO = A
	hP = B
	hQ = B
	hR = B
	hS = ag
	hT = f
	hU = d
	hV = c
	hW = e
	hX = B
	hY = B
	hZ = B
	h0 = B
	h1 = B
	h2 = B
	h3 = B
	h4 = B
	h5 = B
	h6 = B
	h7 = B
	h8 = B
	h9 = B
	ia = nH
	goto ab
bh:
	oc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < oc {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = oc + 1
di:
	v9 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[120])))
	c2 = Fn9465(m, wa)
	a = m.M
	if c2 != 0 {
		goto dj
	}
	y = 0
	ei = j
	ej = y
	ek = b
	el = g
	em = 323
	en = j
	eo = y
	ep = y
	eq = y
	er = n
	es = f
	et = d
	eu = c
	ev = e
	ew = y
	ex = y
	ey = y
	ez = y
	eA = y
	eB = y
	eC = y
	eD = y
	eE = y
	eF = y
	eG = y
	eH = y
	eI = y
	eJ = y
	goto ad
bg:
	j = A
	n = ag
	goto bh
dh:
	nQ = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < nQ {
		goto bi
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = nR
	if nR != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
bi:
	vW = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[109])))
	nS = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < nS {
		aF = jE
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(jE))) = nS + 1
	vX = m.G1
	vY = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[109])))
	aF = vY
dk:
	nT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < nT {
		goto bj
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = nU
	if nU != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bj:
	nV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < nV {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = nV + 1
dl:
	vZ = m.G1
	v0 = *(*int32)(unsafe.Add(a, uint32(vZ)+uint32(_consts[118])))
	c0 = Fn9465(m, v0)
	a = m.M
	if c0 == 0 {
		ss = 320
		st = A
		su = aF
		sv = 0
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	v1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	gU = 0
	aM = m.Env.PyObject_VectorcallMethod(m, v2, b+100, int32(-2147483646), gU)
	a = m.M
	Fn9445(m, l0)
	a = m.M
	nW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < nW {
		goto bk
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = nX
	if nX != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bk:
	if aM == 0 {
		aN = 0
		sh = 320
		si = gU
		sj = aF
		sk = aN
		sl = aN
		sm = aN
		sn = aN
		so = aN
		sp = aN
		sq = aN
		sr = aN
		goto av
	}
	nY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nY {
		goto bl
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nZ
	if nZ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bl:
	n0 = 321
	n1 = m.Env.PyObject_Size(m, aM)
	a = m.M
	if n1 == -1 {
		gX = n0
		gY = gU
		goto q
	}
	a6 = m.Env.PyLong_FromSsize_t(m, n1)
	a = m.M
	if a6 == 0 {
		gX = n0
		gY = gU
		goto q
	}
	v3 = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[118])))
	b4 = Fn9465(m, v4)
	a = m.M
	if b4 != 0 {
		goto dm
	}
	sJ = a6
	sK = g
	sL = 321
	sM = aM
	sN = aF
	sO = f
	sP = d
	sQ = c
	sR = e
	sS = 0
	goto am
q:
	aO = 0
	j9 = aM
	ka = gX
	kb = gY
	kc = aF
	kd = aO
	ke = aO
	kf = aO
	kg = aO
	kh = aO
	ki = aO
	kj = aO
	kk = aO
	goto U
dm:
	n2 = 0
	n3 = Fn9678(m, a6, b4)
	a = m.M
	if !(n2 <= n3) {
		C = 0
		rJ = C
		rK = a6
		rL = C
		rM = 321
		rN = aM
		rO = C
		rP = C
		rQ = b4
		rR = C
		rS = aF
		rT = C
		rU = C
		rV = C
		rW = C
		rX = C
		rY = n2
		rZ = C
		r0 = C
		r1 = C
		r2 = C
		r3 = C
		r4 = C
		r5 = C
		goto ax
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < n4 {
		goto bm
	}
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = n5
	if n5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bm:
	n6 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < n6 {
		goto bn
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = n7
	if n7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bn:
	if n3 == 0 {
		j = aM
		n = aF
		goto bh
	}
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gV
	v5 = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v6
	v7 = m.G54
	v8 = *(*int32)(unsafe.Add(a, uint32(v7)))
	c1 = Fn9476(m, v8, b+104, -2147483647)
	a = m.M
	Fn9445(m, gV)
	a = m.M
	n8 = 322
	if c1 == gV {
		gX = n8
		gY = gV
		goto q
	}
	gW = 0
	Fn9517(m, c1, gW, gW, gW)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < n9 {
		gX = n8
		gY = gW
		goto q
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = oa
	v = 0
	ob = 322
	if oa == v {
		bh = c1
		bi = g
		bj = aM
		bk = ob
		bl = v
		bm = aF
		bn = f
		bo = d
		bp = c
		bq = e
		br = v
		bs = v
		bt = v
		bu = v
		bv = v
		bw = v
		bx = v
		by = v
		goto c
	}
	O = g
	P = aM
	Q = ob
	R = v
	S = aF
	T = f
	U = d
	V = c
	W = e
	X = v
	Y = v
	Z = v
	aa = v
	ab = v
	ac = v
	ad = v
	ae = v
	goto a
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	wb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c2
	gZ = 0
	aw = m.Env.PyObject_VectorcallMethod(m, wc, b+100, int32(-2147483646), gZ)
	a = m.M
	Fn9445(m, j)
	a = m.M
	od = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < od {
		goto bo
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = oe
	if oe != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bo:
	if aw == 0 {
		bb = j
		bc = 323
		bd = gZ
		be = n
		goto e
	}
	wd = m.G11
	if aw == wd {
		goto bp
	}
	we = m.G12
	if aw == we {
		goto bp
	}
	wf = m.G5
	if aw != wf {
		goto dn
	}
bp:
	wg = m.G11
	oz = base.B2i32(aw == wg)
	goto ay
dn:
	of = 0
	og = m.Env.PyObject_IsTrue(m, aw)
	a = m.M
	if of <= og {
		oz = og
		goto ay
	}
	aP = 0
	oh = aP
	oi = aP
	oj = g
	ok = 323
	ol = j
	om = aP
	on = aP
	oo = aw
	op = n
	oq = f
	or = d
	os = c
	ot = e
	ou = of
	ov = aP
	ow = aP
	ox = aP
	oy = aP
	goto aB
b8:
	wn = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[113])))
	aR = Fn9465(m, wo)
	a = m.M
	if aR != 0 {
		goto do
	}
	bb = j
	bc = 328
	bd = gZ
	be = n
	goto e
b9:
	jG = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	jH = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	oC = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < oC {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(jH))) = oC + 1
dp:
	oD = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < oD {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = oD + 1
dq:
	oE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < oE {
		goto bq
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oF
	if oF != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bq:
	oG = b + 100
	c3 = jG
	oH = 2
	jI = jH
	goto ca
do:
	wp = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[114])))
	wq = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(wq)+72))
	if oO == 0 {
		goto dr
	}
	wr = m.T0[oO].(func(*base.Module, int32, int32) int32)(m, aR, oN)
	a = m.M
	ax = wr
ds:
	if ax != 0 {
		goto dt
	}
	F = 0
	fB = F
	fC = b
	fD = g
	fE = 328
	fF = j
	fG = F
	fH = F
	fI = n
	fJ = f
	fK = d
	fL = c
	fM = e
	fN = F
	fO = F
	fP = F
	fQ = F
	fR = F
	fS = F
	fT = F
	fU = F
	fV = F
	fW = F
	fX = F
	fY = F
	fZ = F
	f0 = aR
	goto ae
dr:
	ws = m.Env.PyObject_GetAttr(m, aR, oN)
	a = m.M
	ax = ws
	goto ds
dt:
	oP = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < oP {
		goto br
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = oQ
	if oQ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
br:
	wt = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[122])))
	c5 = Fn9465(m, wu)
	a = m.M
	if c5 == 0 {
		sT = ax
		sU = g
		sV = 328
		sW = j
		sX = n
		sY = f
		sZ = d
		s0 = c
		s1 = e
		s2 = 0
		goto b1
	}
	wv = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	ww = m.G28
	if wv == ww {
		goto du
	}
	jN = 0
	c6 = ax
	oV = b + 104
	oW = -2147483646
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c5
	h = Fn9476(m, c6, oV, oW)
	a = m.M
	Fn9445(m, jN)
	a = m.M
	oX = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < oX {
		goto bs
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = oY
	if oY != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bs:
	oZ = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < oZ {
		goto bt
	}
	o0 = oZ + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = o0
	if o0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bt:
	if h != 0 {
		goto dw
	}
	bb = j
	bc = 328
	bd = 0
	be = n
	goto e
du:
	jL = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	jM = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	oR = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < oR {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(jM))) = oR + 1
dx:
	oS = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < oS {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = oS + 1
dy:
	oT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < oT {
		goto bu
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = oU
	if oU != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bu:
	jN = jM
	c6 = jL
	oV = b + 100
	oW = 3
	goto dv
dw:
	o1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	wx = m.G21
	if o1 == wx {
		goto dz
	}
	wy = m.G20
	if o1 != wy {
		goto dA
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o2 != 10 {
		c7 = o2
		goto bv
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(o3)))
	o4 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < o4 {
		jO = o3
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(g0))) = o4 + 1
	wz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jO = wz
dB:
	g1 = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	o5 = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < o5 {
		jP = jO
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = o5 + 1
	wA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jP = wA
dC:
	g2 = *(*int32)(unsafe.Add(a, uint32(jP)+8))
	o6 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < o6 {
		jQ = jP
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = o6 + 1
	wB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jQ = wB
dD:
	g3 = *(*int32)(unsafe.Add(a, uint32(jQ)+12))
	o7 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < o7 {
		jR = jQ
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(g3))) = o7 + 1
	wC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jR = wC
dE:
	g4 = *(*int32)(unsafe.Add(a, uint32(jR)+16))
	o8 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < o8 {
		jS = jR
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(g4))) = o8 + 1
	wD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jS = wD
dF:
	g5 = *(*int32)(unsafe.Add(a, uint32(jS)+20))
	o9 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < o9 {
		jT = jS
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = o9 + 1
	wE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jT = wE
dG:
	g6 = *(*int32)(unsafe.Add(a, uint32(jT)+24))
	pa = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < pa {
		jU = jT
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(g6))) = pa + 1
	wF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jU = wF
dH:
	g7 = *(*int32)(unsafe.Add(a, uint32(jU)+28))
	pb = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < pb {
		jV = jU
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(g7))) = pb + 1
	wG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	jV = wG
dI:
	g8 = *(*int32)(unsafe.Add(a, uint32(jV)+32))
	pc = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < pc {
		pd = jV
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = pc + 1
	wH = *(*int32)(unsafe.Add(a, uint32(h)+12))
	pd = wH
dJ:
	jW = *(*int32)(unsafe.Add(a, uint32(pd)+36))
	pe = *(*int32)(unsafe.Add(a, uint32(jW)))
	if pe <= 1073741823 {
		pt = pe
		pu = g0
		jZ = jW
		pv = g8
		pw = g7
		px = g6
		py = g5
		pz = g4
		pA = g3
		pB = g2
		pC = g1
		goto bw
	}
	c8 = g0
	c9 = jW
	da = g8
	db = g7
	dc = g6
	dd = g5
	de = g4
	df = g3
	dg = g2
	dh = g1
bx:
	pD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pD {
		an = c8
		ai = c9
		aj = da
		ao = db
		ap = dc
		aq = dd
		ar = de
		az = df
		aA = dg
		as = dh
		goto r
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = pE
	if pE == 0 {
		pN = c8
		pO = h
		pP = c9
		pQ = da
		pR = db
		pS = dc
		pT = dd
		pU = de
		pV = df
		pW = dg
		pX = dh
		goto by
	}
	an = c8
	ai = c9
	aj = da
	ao = db
	ap = dc
	aq = dd
	ar = de
	az = df
	aA = dg
	as = dh
r:
	pY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < pY {
		goto bz
	}
	pZ = pY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = pZ
	if pZ != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bz:
	p0 = 0
	b7 = Fn9667(m, ai, aj, p0)
	a = m.M
	if b7 != 0 {
		goto dK
	}
	L = 329
b:
	O = g
	P = j
	Q = L
	R = ai
	S = n
	T = an
	U = d
	V = c
	W = e
	X = aj
	Y = ao
	Z = ap
	aa = aq
	ab = ar
	ac = az
	ad = aA
	ae = as
	goto a
X:
	z = 0
	rJ = z
	rK = z
	rL = z
	rM = j7
	rN = j
	rO = z
	rP = z
	rQ = h
	rR = z
	rS = n
	rT = z
	rU = z
	rV = z
	rW = z
	rX = z
	rY = j8
	rZ = z
	r0 = z
	r1 = z
	r2 = z
	r3 = z
	r4 = z
	r5 = z
	goto ax
j:
	rH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rH {
		goto bA
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = rI
	if rI != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bA:
	xA = Fn9628(m)
	a = m.M
	if xA != 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dm
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dl
	xB = m.G1
	xC = m.G38
	xD = *(*int32)(unsafe.Add(a, uint32(xC)))
	xE = m.Env.PyErr_Format(m, xD, xB+37992, b+32)
	a = m.M
dL:
	kn = dt
	ko = do
	kp = b5
	kq = g
	kr = 326
	ks = j
	kt = ds
	ku = dp
	kv = 0
	kw = n
	kx = f
	ky = d
	kz = c
	kA = e
	kB = dn
	kC = dq
	kD = dr
	kE = du
	goto ao
bB:
	rG = 0
	dl = rz
	dm = rA
	dn = j0
	do = rG
	dp = rG
	dq = rB
	dr = rC
	ds = rD
	dt = rE
	du = rF
	goto j
bC:
	rz = rt
	rA = ru
	rB = 0
	rC = rv
	rD = rw
	rE = rx
	rF = ry
	goto bB
bD:
	rt = ro
	ru = rp
	rv = 0
	rw = rq
	rx = rr
	ry = rs
	goto bC
bE:
	ro = rk
	rp = rl
	rq = 0
	rr = rm
	rs = rn
	goto bD
by:
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
	an = pN
	ai = pP
	aj = pQ
	ao = pR
	ap = pS
	aq = pT
	ar = pU
	az = pV
	aA = pW
	as = pX
	goto r
dM:
	pF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < pF {
		goto bF
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = pG
	if pG != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bF:
	wP = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	al = *(*int32)(unsafe.Add(a, uint32(wQ)+112))
	b5 = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if b5 != 0 {
		goto dN
	}
	aG = 0
	dl = wP + 18628
	dm = aG
	dn = aG
	do = aG
	dp = aG
	dq = aG
	dr = aG
	ds = aG
	dt = aG
	du = aG
	goto j
bG:
	j7 = 326
	j8 = 0
	goto X
dA:
	t = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if t != 0 {
		goto dM
	}
	goto bG
bw:
	*(*int32)(unsafe.Add(a, uint32(jZ))) = pt + 1
	c8 = pu
	c9 = jZ
	da = pv
	db = pw
	dc = px
	dd = py
	de = pz
	df = pA
	dg = pB
	dh = pC
	goto bx
dO:
	g9 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	pj = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < pj {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = pj + 1
dP:
	ha = *(*int32)(unsafe.Add(a, uint32(h)+20))
	pk = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < pk {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = pk + 1
dQ:
	hb = *(*int32)(unsafe.Add(a, uint32(h)+24))
	pl = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < pl {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = pl + 1
dR:
	hc = *(*int32)(unsafe.Add(a, uint32(h)+28))
	pm = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < pm {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = pm + 1
dS:
	hd = *(*int32)(unsafe.Add(a, uint32(h)+32))
	pn = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < pn {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = pn + 1
dT:
	he = *(*int32)(unsafe.Add(a, uint32(h)+36))
	po = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < po {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(he))) = po + 1
dU:
	hf = *(*int32)(unsafe.Add(a, uint32(h)+40))
	pp = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < pp {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = pp + 1
dV:
	hg = *(*int32)(unsafe.Add(a, uint32(h)+44))
	pq = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < pq {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = pq + 1
dW:
	hh = *(*int32)(unsafe.Add(a, uint32(h)+48))
	pr = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < pr {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = pr + 1
dX:
	jY = *(*int32)(unsafe.Add(a, uint32(h)+52))
	ps = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741824 <= ps {
		c8 = g9
		c9 = jY
		da = hh
		db = hg
		dc = hf
		dd = he
		de = hd
		df = hc
		dg = hb
		dh = ha
		goto bx
	}
	pt = ps
	pu = g9
	jZ = jY
	pv = hh
	pw = hg
	px = hf
	py = he
	pz = hd
	pA = hc
	pB = hb
	pC = ha
	goto bw
bv:
	if c7 < 11 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 10
	wI = m.G1
	wJ = m.G38
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)))
	wL = m.Env.PyErr_Format(m, wK, wI+88972, b)
	a = m.M
	goto bG
dz:
	pf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if pf == 10 {
		goto dO
	}
	c7 = pf
	goto bv
dY:
	jX = 0
	pg = 326
	if c7 < jX {
		j7 = pg
		j8 = jX
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c7
	ph = m.G1
	if c7 == 1 {
		goto dZ
	}
	pi = 18628
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ph + pi
	wM = m.G38
	wN = *(*int32)(unsafe.Add(a, uint32(wM)))
	wO = m.Env.PyErr_Format(m, wN, ph+37992, b+16)
	a = m.M
	j7 = pg
	j8 = jX
	goto X
dZ:
	pi = 89434
	goto d0
dN:
	wR = m.G1
	j0 = 0
	K = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if K != 0 {
		goto d1
	}
	pH = wR + 89434
	pI = 1
	pJ = 0
d2:
	rk = pH
	rl = pI
	rm = 0
	rn = pJ
	goto bE
d3:
	wT = m.G1
	am = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if am != 0 {
		goto d4
	}
	rk = wT + 18628
	rl = 3
	rm = ah
	rn = K
	goto bE
d1:
	wS = m.G1
	ah = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if ah != 0 {
		goto d3
	}
	pH = wS + 18628
	pI = 2
	pJ = K
	goto d2
d4:
	wU = m.G1
	ay = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if ay == 0 {
		ro = wU + 18628
		rp = 4
		rq = am
		rr = ah
		rs = K
		goto bD
	}
	wV = m.G1
	aH = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aH == 0 {
		rt = wV + 18628
		ru = 5
		rv = ay
		rw = am
		rx = ah
		ry = K
		goto bC
	}
	wW = m.G1
	aS = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aS == 0 {
		rz = wW + 18628
		rA = 6
		rB = aH
		rC = ay
		rD = am
		rE = ah
		rF = K
		goto bB
	}
	wX = m.G1
	a7 = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if a7 == 0 {
		dl = wX + 18628
		dm = 7
		dn = j0
		do = 0
		dp = aS
		dq = aH
		dr = ay
		ds = am
		dt = ah
		du = K
		goto j
	}
	wY = m.G1
	b6 = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if b6 == 0 {
		dl = wY + 18628
		dm = 8
		dn = j0
		do = a7
		dp = aS
		dq = aH
		dr = ay
		ds = am
		dt = ah
		du = K
		goto j
	}
	wZ = m.G1
	di = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if di == 0 {
		dl = wZ + 18628
		dm = 9
		dn = b6
		do = a7
		dp = aS
		dq = aH
		dr = ay
		ds = am
		dt = ah
		du = K
		goto j
	}
	pK = 0
	w0 = m.T0[al].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	w1 = Fn9627(m, w0, 10)
	a = m.M
	if !(pK <= w1) {
		dy = ah
		dz = a7
		bz = b5
		dA = g
		dB = 326
		dC = j
		dD = am
		dE = aS
		dF = pK
		dG = di
		dH = n
		dI = f
		dJ = d
		dK = c
		dL = e
		dM = t
		dN = b6
		dO = aH
		dP = ay
		dQ = K
		goto k
	}
	pL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pL {
		an = b5
		ai = di
		aj = b6
		ao = a7
		ap = aS
		aq = aH
		ar = ay
		az = am
		aA = ah
		as = K
		goto r
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = pM
	if pM != 0 {
		an = b5
		ai = di
		aj = b6
		ao = a7
		ap = aS
		aq = aH
		ar = ay
		az = am
		aA = ah
		as = K
		goto r
	}
	pN = b5
	pO = t
	pP = di
	pQ = b6
	pR = a7
	pS = aS
	pT = aH
	pU = ay
	pV = am
	pW = ah
	pX = K
	goto by
dK:
	p1 = Fn9675(m, b7, c)
	a = m.M
	if 0 <= p1 {
		goto d5
	}
	p5 = 329
	p6 = b7
	p7 = p0
d6:
	a8 = 0
	qd = a8
	qe = a8
	qf = p5
	qg = a8
	qh = a8
	qi = p6
	qj = a8
	qk = a8
	ql = a8
	qm = p7
d7:
	qn = qd
	qo = qe
	qp = qf
	qq = qg
	qr = qh
	qs = qi
	qt = 0
	qu = qj
	qv = qk
	qw = ql
	qx = qm
d8:
	dR = aj
	dS = qn
	dT = qo
	dU = g
	dV = qp
	dW = j
	dX = qq
	dY = qr
	bA = qs
	dZ = ai
	d0 = n
	d1 = an
	d2 = d
	d3 = c
	d4 = e
	d5 = 0
	d6 = qt
	d7 = qu
	d8 = qv
	d9 = qw
	ea = qx
	eb = ao
	ec = ap
	ed = aq
	ee = ar
	ef = az
	eg = aA
	eh = as
	goto l
d9:
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[123])))
	cb = Fn9465(m, xd)
	a = m.M
	if cb != 0 {
		goto ea
	}
	L = 334
	goto b
bH:
	j2 = 331
	w6 = m.G1
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+uint32(_consts[106])))
	aU = Fn9465(m, w7)
	a = m.M
	if aU == 0 {
		L = j2
		goto b
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	w9 = m.G28
	if w8 == w9 {
		goto eb
	}
	qG = b + 104
	dj = aU
	j5 = 0
	qH = -2147483647
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j5
	xa = m.G1
	xb = *(*int32)(unsafe.Add(a, uint32(xa)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = xb
	dk = Fn9476(m, dj, qG, qH)
	a = m.M
	Fn9445(m, j5)
	a = m.M
	qI = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < qI {
		goto bI
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = qJ
	if qJ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bI:
	if dk == 0 {
		L = j2
		goto b
	}
	j6 = 0
	Fn9517(m, dk, j6, j6, j6)
	a = m.M
	qK = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qK {
		L = j2
		goto b
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = qL
	qM = 331
	if qL == 0 {
		bh = dk
		bi = g
		bj = j
		bk = qM
		bl = ai
		bm = n
		bn = an
		bo = d
		bp = c
		bq = e
		br = aj
		bs = ao
		bt = ap
		bu = aq
		bv = ar
		bw = az
		bx = aA
		by = as
		goto c
	}
	O = g
	P = j
	Q = qM
	R = ai
	S = n
	T = an
	U = d
	V = c
	W = e
	X = aj
	Y = ao
	Z = ap
	aa = aq
	ab = ar
	ac = az
	ad = aA
	ae = as
	goto a
ed:
	qy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < qy {
		goto bJ
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = qz
	if qz != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bJ:
	qA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < qA {
		goto bK
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = qB
	if qB != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bK:
	if qc == 0 {
		goto d9
	}
	goto bH
ee:
	p8 = 0
	b9 = Fn9667(m, b8, n, p8)
	a = m.M
	if b9 != 0 {
		goto ef
	}
	a9 = 0
	qn = a9
	qo = a9
	qp = j1
	qq = a9
	qr = a9
	qs = aT
	qt = b8
	qu = a9
	qv = a9
	qw = a9
	qx = p8
	goto d8
d5:
	p2 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < p2 {
		goto bL
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = p3
	if p3 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bL:
	if p1 != 0 {
		goto bH
	}
	p4 = 0
	w2 = m.G1
	w3 = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[125])))
	aT = Fn9679(m, as, w3, 12, p4)
	a = m.M
	if aT == 0 {
		L = 330
		goto b
	}
	j1 = 330
	w4 = m.G1
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+uint32(_consts[118])))
	b8 = Fn9465(m, w5)
	a = m.M
	if b8 != 0 {
		goto ee
	}
	p5 = j1
	p6 = aT
	p7 = p4
	goto d6
ef:
	p9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < p9 {
		goto bM
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = qa
	if qa != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bM:
	qb = 0
	qc = Fn9675(m, aT, b9)
	a = m.M
	if qb <= qc {
		goto ed
	}
	ca = 0
	qd = ca
	qe = ca
	qf = j1
	qg = ca
	qh = ca
	qi = aT
	qj = b9
	qk = ca
	ql = ca
	qm = qb
	goto d7
eb:
	j3 = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	j4 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	qC = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < qC {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(j4))) = qC + 1
eg:
	qD = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < qD {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(j3))) = qD + 1
eh:
	qE = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qE {
		goto bN
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qF
	if qF != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bN:
	qG = b + 100
	dj = j3
	j5 = j4
	qH = 2
	goto ec
ea:
	qN = 0
	xe = m.Env.PyObject_SetItem(m, l2, cb, an)
	a = m.M
	if qN <= xe {
		goto ei
	}
	aV = 334
	aW = qN
	aX = cb
f:
	rg = aV
	rh = 0
	ri = aW
	rj = aX
ej:
	iD = b
	iE = g
	iF = rg
	iG = j
	iH = ai
	iI = n
	iJ = an
	iK = d
	iL = c
	iM = e
	iN = rh
	iO = ri
	iP = rj
	iQ = aj
	iR = ao
	iS = ap
	iT = aq
	iU = ar
	iV = az
	iW = aA
	iX = as
	goto b3
ek:
	ra = 0
	xz = m.Env.PyObject_SetItem(m, l2, ci, ba)
	a = m.M
	if ra <= xz {
		goto el
	}
	rg = q9
	rh = ra
	ri = ci
	rj = ba
	goto ej
ei:
	qO = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < qO {
		goto bO
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = qP
	if qP != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bO:
	xf = m.G1
	xg = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[126])))
	cc = Fn9465(m, xg)
	a = m.M
	if cc == 0 {
		L = 335
		goto b
	}
	qQ = 0
	xh = m.Env.PyObject_SetItem(m, l2, cc, ar)
	a = m.M
	if !(qQ <= xh) {
		aV = 335
		aW = qQ
		aX = cc
		goto f
	}
	qR = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < qR {
		goto bP
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = qS
	if qS != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bP:
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[127])))
	cd = Fn9465(m, xj)
	a = m.M
	if cd == 0 {
		L = 336
		goto b
	}
	qT = 0
	xk = m.Env.PyObject_SetItem(m, l2, cd, aq)
	a = m.M
	if !(qT <= xk) {
		aV = 336
		aW = qT
		aX = cd
		goto f
	}
	qU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < qU {
		goto bQ
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = qV
	if qV != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bQ:
	xl = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[128])))
	ce = Fn9465(m, xm)
	a = m.M
	if ce == 0 {
		L = 337
		goto b
	}
	qW = 0
	xn = m.Env.PyObject_SetItem(m, l2, ce, ap)
	a = m.M
	if !(qW <= xn) {
		aV = 337
		aW = qW
		aX = ce
		goto f
	}
	qX = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < qX {
		goto bR
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = qY
	if qY != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bR:
	xo = m.G1
	xp = *(*int32)(unsafe.Add(a, uint32(xo)+uint32(_consts[129])))
	cf = Fn9465(m, xp)
	a = m.M
	if cf == 0 {
		L = 338
		goto b
	}
	qZ = 0
	xq = m.Env.PyObject_SetItem(m, l2, cf, ao)
	a = m.M
	if !(qZ <= xq) {
		aV = 338
		aW = qZ
		aX = cf
		goto f
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < q0 {
		goto bS
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = q1
	if q1 != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bS:
	xr = m.G1
	xs = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[130])))
	cg = Fn9465(m, xs)
	a = m.M
	if cg == 0 {
		L = 339
		goto b
	}
	q2 = 0
	xt = m.Env.PyObject_SetItem(m, l2, cg, aj)
	a = m.M
	if !(q2 <= xt) {
		aV = 339
		aW = q2
		aX = cg
		goto f
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < q3 {
		goto bT
	}
	q4 = q3 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = q4
	if q4 != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bT:
	xu = m.G1
	xv = *(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[131])))
	ch = Fn9465(m, xv)
	a = m.M
	if ch == 0 {
		L = 340
		goto b
	}
	q5 = 0
	xw = m.Env.PyObject_SetItem(m, l2, ch, ai)
	a = m.M
	if !(q5 <= xw) {
		aV = 340
		aW = q5
		aX = ch
		goto f
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < q6 {
		goto bU
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = q7
	if q7 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bU:
	q8 = 0
	ba = Fn9665(m, g, n, q8)
	a = m.M
	if ba == 0 {
		L = 341
		goto b
	}
	q9 = 341
	xx = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[132])))
	ci = Fn9465(m, xy)
	a = m.M
	if ci != 0 {
		goto ek
	}
	aV = q9
	aW = q8
	aX = ba
	goto f
el:
	rb = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < rb {
		goto bV
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = rc
	if rc != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bV:
	rd = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < rd {
		goto bW
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = re
	if re != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bW:
	rf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < rf {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = rf + 1
em:
	cl = b
	cm = g
	cn = j
	co = l2
	cp = ai
	cq = n
	cr = an
	cs = d
	ct = c
	cu = e
	cv = aj
	cw = ao
	cx = ap
	cy = aq
	cz = ar
	cA = az
	cB = aA
	cC = as
	goto D
}
