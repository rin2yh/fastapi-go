//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p43"
	"unsafe"
)

func Fn2779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bU, k3, b, a9, k4, k5, k6, ev, k7, k8, ab, g, cN, k9, la, cO int32
	var lb, E, ba, ew, S, bb, h, cP, i, bc, ex, ey, ez, eA, eB, eC int32
	var lc, ld, le, lf, c, l, eD, lg, lh, eE, j, eF, eG, F, cQ, eH int32
	var li, cR, lj, bd, eI, eJ, lk, ll, lm, eK, T, ln, eL, lo, eM, lp int32
	var lq, U, G, eN, eO, lr, ls, bV, cS, eP, eQ, eR, eS, eT, eU, eV int32
	var be, eW, lt, bW, eX, eY, bX, eZ, e0, bf, lu, e1, e2, au, lv, e3 int32
	var e4, lw, lx, e5, k, e6, ly, e7, e8, av, cT, e9, fa, cU, lz, cV int32
	var ac, lA, bY, cW, fb, fc, fd, fe, ff, bg, fg, fh, fi, bZ, b0, fj int32
	var fk, fl, fm, fn, fo, cX, fp, fq, V, cY, b1, lB, cZ, aw, lC, fr int32
	var c0, fs, c1, ft, lD, ax, ay, b2, fu, lE, c2, lF, bh, fv, fw, lG int32
	var lH, lI, fx, W, lJ, fy, lK, fz, lL, lM, O, az, fA, fB, fC, lN int32
	var c3, lO, bi, fD, fE, lP, lQ, lR, fF, lS, lT, c4, fG, fH, aA, lU int32
	var lV, b3, c5, fI, fJ, fK, fL, bj, fM, fN, aB, fO, lW, ad, fP, fQ int32
	var fR, fS, fT, fU, fV, fW, fX, fY, fZ, aC, f0, f1, f2, lX, lY, bk int32
	var f3, f4, f5, bl, f6, f7, f8, lZ, l4, b4, f9, ga, gb, gc, H, I int32
	var aO, b5, gd, ge, ae, af, bm, gf, b6, gg, gh, gi, gj, gk, gl, gm int32
	var gn, c6, c7, c8, aP, l5, gp, l6, l7, l8, gq, l9, ma, mb, mc, K int32
	var gr, gs, gt, gu, md, me, mf, mg, mh, c9, gv, gw, mi, da, gx, b7 int32
	var gy, gz, gA, gB, bn, gC, gD, gE, d, gF, gG, mj, db, mk, bo, gH int32
	var gI, ml, mm, mn, gJ, dc, aD, mo, gK, mp, gL, mq, mr, P, dd, gM int32
	var gN, gO, gP, ms, mt, mu, mv, mw, aQ, bp, gQ, gR, de, df, gS, gT int32
	var b8, ag, b9, ca, mx, my, bq, gU, mz, cb, gV, gW, dg, gX, gY, gZ int32
	var g0, e, g1, cc, dh, mA, g2, mB, cd, g3, br, mC, mD, ah, di, mE int32
	var g4, mF, g5, mG, mH, dj, g6, g7, dk, mI, mJ, ai, mK, g8, mL, g9 int32
	var mM, mN, X, ha, hb, mO, mP, dl, dm, hc, hd, he, hf, dn, hg, bs int32
	var hh, hi, hj, hk, mQ, aR, aE, mR, mS, ce, do, hl, hm, hn, ho, cf int32
	var hp, bt, hq, mT, aF, hr, n, hs, ht, hu, hv, hw, hx, hy, hz, cg int32
	var mU, mV, aj, dp, hA, mW, hB, mX, hC, mY, mZ, aG, hD, hE, hF, hG int32
	var bu, hH, m0, m1, dq, bv, hI, hJ, dr, ds, hK, hL, ch, aH, ci, hM int32
	var hN, hO, hP, hQ, m2, Y, bw, m3, m4, Z, m5, m6, ak, hR, m7, hS int32
	var m8, hT, m9, na, al, hU, hV, hW, hX, nb, nc, am, dt, nd, ne, du int32
	var dv, hY, hZ, h0, h1, aS, h2, cj, h3, nf, aI, h4, aT, h5, h6, h7 int32
	var h8, h9, ia, ib, ic, ng, nh, ck, dw, id, ie, ig, ih, ii, dx, bx int32
	var ij, dy, ik, il, im, in, io, ip, iq, ir, ni, nj, aa, cl, nk, nl int32
	var an, nm, is, nn, it, no, np, aU, dz, iu, iv, nq, nr, aV, aW, iw int32
	var ix, dA, dB, iy, iz, cm, by, aJ, cn, dC, iA, iB, iC, iD, dD, f int32
	var ao, dE, iE, ns, nt, aX, bz, iF, iG, dF, dG, iH, iI, co, bA, aK int32
	var cp, J, iJ, iK, iL, aY, bB, nu, nv, ap, nw, iM, nx, iN, ny, nz int32
	var Q, iO, iP, aq, iQ, iR, iS, nA, iT, nB, nC, cq, dH, iU, iV, iW int32
	var iX, dI, bC, iY, iZ, ar, i0, i1, i2, i3, i4, i5, cr, nD, nE, as int32
	var nF, i6, nG, i7, nH, nI, o, i8, i9, dJ, dK, nJ, nK, at, dL, nL int32
	var ja, nM, jb, nN, nO, R, jc, jd, je, dM, bD, nP, nQ, nR, nS, aZ int32
	var nT, nU, dN, dO, jf, jg, jh, ji, a0, cs, jj, jk, nV, nW, aL, jl int32
	var nX, jm, jn, jo, jp, jq, jr, js, dP, jt, ju, jv, nY, nZ, n0, ct int32
	var dQ, jw, jx, jy, jz, jA, jB, a1, jC, n1, aM, jD, n2, n3, dR, jE int32
	var jF, jG, jH, jI, jJ, dS, jK, jL, n4, dT, dU, dV, cu, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, jM, d6, d7, d8, d9, jN, cv, bE, jO int32
	var cw, cx, cy, cz, ea, eb, ec, ed, ee, ef, eg, eh, bF, bG, cA, jP int32
	var jQ, jR, jS, jT, jU, cB, cC, cD, jV, jW, jX, jY, jZ, j0, j1, j2 int32
	var j3, j4, j5, j6, bH, cE, cF, cG, cH, j7, j8, j9, ka, kb, kc, kd int32
	var a2, ke, kf, cI, L, N, cJ, kg, kh, ki, kj, kk, kl, aN, p, q int32
	var r, s, t, u, v, w, x, y, z, A, B, C, D, a3, ei, ej int32
	var ek, a4, a5, el, a6, a7, em, en, eo, ep, eq, er, es, et, eu, cK int32
	var km, kn, cL, ko, kp, kq, kr, ks, kt, cM, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, bI, bJ, bK, a8, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2 int32
	_ = mu
	bU = 0
	k3 = m.G0
	b = k3 - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bU
	a9 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k5
	k6 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k6
	ev = 733
	k7 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[3])))
	k8 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[4])))
	ab = Fn2439(m, k7, b+16, 3, k8, 1)
	a = m.M
	if ab != 0 {
		goto bv
	}
	g = 0
	a3 = g
	ei = g
	ej = g
	ek = g
	a4 = bU
	a5 = g
	el = ev
	a6 = g
	a7 = g
	em = g
	en = g
	eo = g
	ep = g
	eq = g
	er = g
	es = g
	et = g
	eu = g
Z:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if cK == 0 {
		goto k
	}
	km = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < km {
		goto k
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kn
	if kn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
k:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cL == 0 {
		goto l
	}
	ko = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ko {
		goto l
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kp
	if kp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
l:
	if a5 == 0 {
		goto m
	}
	kq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < kq {
		goto m
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = kr
	if kr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
m:
	if a7 == 0 {
		goto n
	}
	ks = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ks {
		goto n
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kt
	if kt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
n:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if cM == 0 {
		goto o
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ku {
		goto o
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kv
	if kv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
o:
	if a3 == 0 {
		goto p
	}
	kw = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kw {
		goto p
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kx
	if kx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
p:
	if a6 == 0 {
		goto q
	}
	ky = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ky {
		goto q
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = kz
	if kz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
q:
	if a4 == 0 {
		goto r
	}
	kA = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kA {
		goto r
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kB
	if kB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
r:
	kC = m.G1
	Fn2460(m, kC+66574, el, kC+2690)
	a = m.M
	bI = ei
	bJ = ej
	bK = ek
	a8 = 0
	bL = em
	bM = en
	bN = eo
	bO = ep
	bP = eq
	bQ = er
	bR = es
	bS = et
	bT = eu
bw:
	if bT == 0 {
		goto s
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kD {
		goto s
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kE
	if kE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
s:
	if bS == 0 {
		goto t
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kF {
		goto t
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kG
	if kG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
t:
	if bR == 0 {
		goto u
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kH {
		goto u
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kI
	if kI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
u:
	if bQ == 0 {
		goto v
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kJ {
		goto v
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kK
	if kK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
v:
	if bJ == 0 {
		goto w
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kL {
		goto w
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kM
	if kM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
w:
	if bP == 0 {
		goto x
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kN {
		goto x
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kO
	if kO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
x:
	if bO == 0 {
		goto y
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kP {
		goto y
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kQ
	if kQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
y:
	if a8 == 0 {
		goto z
	}
	kR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kR {
		goto z
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kS
	if kS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
z:
	if bN == 0 {
		goto A
	}
	kT = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kT {
		goto A
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kU
	if kU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
A:
	if bM == 0 {
		goto B
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kV {
		goto B
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kW
	if kW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
B:
	if bI == 0 {
		goto C
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < kX {
		goto C
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = kY
	if kY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
C:
	if bK == 0 {
		goto D
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < kZ {
		goto D
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = k0
	if k0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
D:
	if bL == 0 {
		goto E
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < k1 {
		goto E
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = k2
	if k2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
E:
	m.G0 = b + 48
	return a8
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	cN = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[2])))
	la = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[1])))
	cO = 0
	lb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[0])))
	E = Fn2440(m, ab, lb)
	a = m.M
	if E == cO {
		cP = cO
		goto aa
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba + 1
	if ba == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	ew = 0
	S = Fn2440(m, ab, la)
	a = m.M
	if S == ew {
		cP = ew
		goto aa
	}
	bb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bb {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bb + 1
	if bb == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bb
	if bb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
G:
	h = Fn2440(m, ab, k9)
	a = m.M
	if h != 0 {
		goto bx
	}
	cP = S
aa:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	a3 = i
	ei = i
	ej = i
	ek = i
	a4 = cO
	a5 = i
	el = ev
	a6 = i
	a7 = i
	em = i
	en = i
	eo = i
	ep = i
	eq = i
	er = i
	es = i
	et = cP
	eu = E
	goto Z
bx:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bc + 1
	if bc == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ex = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741824 <= ex {
		goto ab
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ey
	if ey != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ab:
	ez = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+52))
	eB = *(*int32)(unsafe.Add(a, uint32(ez)+56))
	if eB == 0 {
		goto ac
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	if eC == 0 {
		goto ac
	}
	lc = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, E, l1)
	a = m.M
	c = lc
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	if c != 0 {
		goto by
	}
	l = 0
	p = l
	q = l
	r = l
	s = l
	t = l
	u = l
	v = 735
	w = l
	x = l
	y = l
	z = l
	A = l
	B = l
	C = l
	D = l
a:
	a3 = p
	ei = q
	ej = r
	ek = s
	a4 = t
	a5 = u
	el = v
	a6 = w
	a7 = x
	em = y
	en = z
	eo = A
	ep = B
	eq = C
	er = D
	es = h
	et = S
	eu = E
	goto Z
ac:
	if eA == 0 {
		goto bz
	}
	ld = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	if ld != 0 {
		le = Fn2464(m, E, l1)
		a = m.M
		c = le
		goto ad
	}
bz:
	lf = Fn2465(m, E, l1)
	a = m.M
	c = lf
	goto ad
by:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	eD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eD {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eD + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	eE = 0
	j = m.Env.PyObject_VectorcallMethod(m, lh, b+16, int32(-2147483646), eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	eF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eF {
		goto ae
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = eG
	if eG != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	if j == 0 {
		F = 0
		p = F
		q = F
		r = F
		s = F
		t = eE
		u = F
		v = 736
		w = F
		x = F
		y = F
		z = F
		A = F
		B = F
		C = F
		D = c
		goto a
	}
	cQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cQ
	eH = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[6])))
	cR = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[7])))
	lj = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, li, cR, lj)
	a = m.M
	if bd == cQ {
		goto bB
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < eI {
		T = bd
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = eI + 1
	T = bd
af:
	ln = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[8])))
	lo = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if eM == 0 {
		goto bC
	}
	lp = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, T, eL)
	a = m.M
	U = lp
bD:
	G = 737
	if U == 0 {
		ke = T
		kf = G
		goto ag
	}
	eN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < eN {
		goto ah
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = eO
	if eO != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ah:
	lr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ls = m.G22
	if lr == ls {
		goto bE
	}
	eT = b + 20
	eU = 0
	eV = -2147483648
	be = U
bF:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = eU
	lt = Fn2447(m, be, eT, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lt
	bW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bW == eW {
		goto I
	}
	eX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eX {
		goto I
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = eY
	if eY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
I:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bX
	eZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < eZ {
		goto ai
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = e0
	if e0 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ai:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if bf == 0 {
		L = bX
		N = G
		goto b
	}
	lu = m.G1
	e1 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	e2 = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[9])))
	au = m.Env.X_PyType_Lookup(m, e1, e2)
	a = m.M
	if au == 0 {
		goto bG
	}
	lv = *(*int32)(unsafe.Add(a, uint32(au)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lv)+136))
	if e3 != 0 {
		goto bH
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e4 {
		k = au
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = e4 + 1
	k = au
aj:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e6
	ly = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[10])))
	av = m.Env.X_PyType_Lookup(m, e7, e8)
	a = m.M
	if av == e6 {
		goto bI
	}
	cT = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(cT)+136))
	if e9 != 0 {
		goto bJ
	}
	fa = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fa {
		cV = cT
		ac = av
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fa + 1
	cV = cT
	ac = av
ak:
	lA = m.G22
	if cV == lA {
		goto bK
	}
	ff = 0
	bg = ac
	fg = -2147483648
	fh = b + 20
bL:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ff
	bZ = Fn2447(m, bg, fh, fg)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b0 == fi {
		goto J
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fj {
		goto J
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = fk
	if fk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	fl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < fl {
		goto al
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = fm
	if fm != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
al:
	if bZ == 0 {
		goto K
	}
	fn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fn {
		goto am
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fo
	if fo != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
am:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+44))
	fp = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fp {
		goto an
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = fq
	if fq != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
an:
	V = b + 20
	cY = b + 16 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b1 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, uint32(b1)+92))
	cZ = lB
bM:
	aw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if aw == 0 {
		goto bN
	}
	lC = m.G5
	if aw != lC {
		goto bO
	}
bN:
	fr = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	if fr != 0 {
		cZ = fr
		goto bM
	}
	c0 = 0
	ax = c0
	ay = c0
	b2 = c0
bP:
	fu = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[6])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[7])))
	lF = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	bh = m.Env.X_PyDict_GetItem_KnownHash(m, lE, c2, lF)
	a = m.M
	if bh == 0 {
		goto bQ
	}
	fv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < fv {
		W = bh
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = fv + 1
	W = bh
ao:
	lJ = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[11])))
	lK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(lK)+72))
	if fz == 0 {
		goto bR
	}
	lL = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, W, fy)
	a = m.M
	O = lL
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = O
	az = 744
	if O == 0 {
		H = W
		I = az
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fA {
		goto ap
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fB
	if fB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ap:
	fC = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[6])))
	c3 = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[12])))
	lO = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, lN, c3, lO)
	a = m.M
	if bi == 0 {
		goto bT
	}
	fD = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < fD {
		aA = bi
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = fD + 1
	aA = bi
aq:
	lU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	lV = m.G22
	if lU == lV {
		goto bU
	}
	bj = O
	fM = V
	fN = -2147483647
	aB = 0
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aA
	fO = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lW
	ad = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ad
	if ad != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	ae = aA
	af = aB
	bm = 744
e:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gf
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b6 == gf {
		goto L
	}
	gg = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gg {
		goto L
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gh
	if gh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
L:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gi
	if ae == gi {
		goto M
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gj {
		goto M
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gk
	if gk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	if af == 0 {
		goto N
	}
	gl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gl {
		goto N
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gm
	if gm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
N:
	gn = m.G1
	Fn2460(m, gn+66574, bm, gn+2690)
	a = m.M
	Fn2770(m, b1, b+44, b+40, b+36)
	a = m.M
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c8
	aP = m.Env.PyTuple_FromArray(m, b+16, int32(3))
	a = m.M
	if aP == 0 {
		goto O
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(l5)+64))
	if gp != 0 {
		goto bX
	}
	l6 = m.Env.PyObject_Call(m, k, aP, int32(0))
	a = m.M
	K = l6
ar:
	gr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gr {
		goto as
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gs
	if gs != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
as:
	gt = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gt {
		goto at
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gu
	if gu != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
at:
	if K == 0 {
		goto O
	}
	md = m.G12
	if K == md {
		goto au
	}
	me = m.G11
	if K == me {
		goto au
	}
	mf = m.G5
	if K != mf {
		goto bY
	}
au:
	mg = m.G12
	c9 = base.B2i32(K == mg)
bZ:
	gv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gv {
		goto av
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gw
	if gw != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
av:
	if c9 < 0 {
		goto O
	}
	if c9 != 0 {
		goto b0
	}
	mi = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2485(m, mi, c6, c7, c8)
	a = m.M
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = da
O:
	gx = *(*int32)(unsafe.Add(a, uint32(b1)+92))
	b7 = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = b2
	if b7 == 0 {
		goto P
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gy {
		goto P
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gz
	if gz != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
P:
	if ay == 0 {
		goto Q
	}
	gA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gA {
		goto Q
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gB
	if gB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
Q:
	bn = 0
	if ax == bn {
		L = bn
		N = G
		goto b
	}
	gC = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gC {
		L = bn
		N = G
		goto b
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gD
	if gD != 0 {
		L = bn
		N = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	L = bn
	N = G
b:
	cJ = 0
	kg = cJ
	kh = L
	ki = cJ
	kj = N
	kk = cJ
	kl = cJ
b1:
	aN = 0
	p = kg
	q = aN
	r = j
	s = aN
	t = kh
	u = ki
	v = kj
	w = kk
	x = kl
	y = aN
	z = aN
	A = aN
	B = aN
	C = aN
	D = c
	goto a
aw:
	L = 0
	N = 737
	goto b
bB:
	eJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if eJ == 0 {
		goto b2
	}
	lk = m.G17
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, eJ, ll)
	a = m.M
	if lm == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	eK = Fn2463(m, cR)
	a = m.M
	if eK == 0 {
		goto aw
	}
	T = eK
	goto af
bC:
	lq = m.Env.PyObject_GetAttr(m, T, eL)
	a = m.M
	U = lq
	goto bD
ag:
	cI = 0
	kg = cI
	kh = cI
	ki = ke
	kj = kf
	kk = cI
	kl = cI
	goto b1
bE:
	bV = *(*int32)(unsafe.Add(a, uint32(U)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bV
	cS = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < eP {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = eP + 1
b3:
	eQ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eQ {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eQ + 1
b4:
	eR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eR {
		goto ax
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = eS
	if eS != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	eT = b + 16
	eU = bV
	eV = 1
	be = cS
	goto bF
bH:
	e5 = m.T0[e3].(func(*base.Module, int32, int32, int32) int32)(m, au, bf, e1)
	a = m.M
	if e5 == 0 {
		L = bX
		N = G
		goto b
	}
	k = e5
	goto aj
bG:
	lw = m.G4
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	m.Env.PyErr_SetObject(m, lx, e2)
	a = m.M
	L = bX
	N = G
	goto b
ay:
	a2 = 0
	p = j7
	q = a2
	r = j
	s = a2
	t = j8
	u = j9
	v = ka
	w = kb
	x = kc
	y = a2
	z = a2
	A = a2
	B = a2
	C = kd
	D = c
	goto a
f:
	cH = 0
	j7 = cH
	j8 = cE
	j9 = cH
	ka = cF
	kb = cH
	kc = cH
	kd = cG
	goto ay
g:
	gF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = gF
	gG = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[6])))
	db = *(*int32)(unsafe.Add(a, uint32(gG)+uint32(_consts[15])))
	mk = *(*int32)(unsafe.Add(a, uint32(db)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, mj, db, mk)
	a = m.M
	if bo == gF {
		goto b5
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gH {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gH + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bo
	aD = bo
b7:
	mo = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[16])))
	mp = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(mp)+72))
	if gL == 0 {
		goto b8
	}
	mq = m.T0[gL].(func(*base.Module, int32, int32) int32)(m, aD, gK)
	a = m.M
	P = mq
b9:
	dd = 746
	if P != 0 {
		goto ca
	}
	cE = 0
	cF = dd
	cG = d
	goto f
c:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aO
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b5 == aO {
		ae = H
		af = aO
		bm = I
		goto e
	}
	gd = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gd {
		ae = H
		af = aO
		bm = I
		goto e
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ge
	if ge != 0 {
		ae = H
		af = aO
		bm = I
		goto e
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	ae = H
	af = aO
	bm = I
	goto e
az:
	H = 0
	I = 744
	goto c
K:
	c4 = 0
	fG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fG {
		L = c4
		N = G
		goto b
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fH
	if fH != 0 {
		L = c4
		N = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	L = c4
	N = G
	goto b
bI:
	lS = m.G4
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	m.Env.PyErr_SetObject(m, lT, e8)
	a = m.M
	goto K
bJ:
	cU = m.T0[e9].(func(*base.Module, int32, int32, int32) int32)(m, av, bf, e7)
	a = m.M
	if cU == 0 {
		goto K
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	cV = lz
	ac = cU
	goto ak
bK:
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	cW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	fb = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < fb {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = fb + 1
cb:
	fc = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fc {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = fc + 1
cc:
	fd = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fd {
		goto aA
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fe
	if fe != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aA:
	ff = bY
	bg = cW
	fg = 1
	fh = b + 16
	goto bL
bO:
	fs = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fs {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = fs + 1
cd:
	c1 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ft {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = ft + 1
ce:
	lD = m.Env.PyException_GetTraceback(m, aw)
	a = m.M
	ax = lD
	ay = c1
	b2 = aw
	goto bP
bQ:
	fw = m.Env.PyErr_Occurred(m)
	a = m.M
	if fw == 0 {
		goto cf
	}
	lG = m.G17
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_GivenExceptionMatches(m, fw, lH)
	a = m.M
	if lI == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	fx = Fn2463(m, c2)
	a = m.M
	if fx == 0 {
		goto az
	}
	W = fx
	goto ao
bR:
	lM = m.Env.PyObject_GetAttr(m, W, fy)
	a = m.M
	O = lM
	goto bS
bT:
	fE = m.Env.PyErr_Occurred(m)
	a = m.M
	if fE == 0 {
		goto aB
	}
	lP = m.G17
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	lR = m.Env.PyErr_GivenExceptionMatches(m, fE, lQ)
	a = m.M
	if lR != 0 {
		goto cg
	}
	H = 0
	I = az
	goto c
aB:
	fF = Fn2463(m, c3)
	a = m.M
	if fF != 0 {
		aA = fF
		goto aq
	}
	H = 0
	I = az
	goto c
cg:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bU:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < fI {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = fI + 1
ch:
	fJ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fJ {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fJ + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b3
	fK = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fK {
		goto aC
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fL
	if fL != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aC:
	bj = b3
	fM = b + 16
	fN = 2
	aB = c5
	goto bV
bW:
	fP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fP {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = fP + 1
cj:
	fQ = m.Env.PyObject_Vectorcall(m, bj, fM, fN, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = fQ
	if aB == 0 {
		goto R
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fR {
		goto R
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = fS
	if fS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	fT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fT {
		goto aD
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fU
	if fU != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aD:
	fV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fV {
		goto aE
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fW
	if fW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	fX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < fX {
		goto aF
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = fY
	if fY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aF:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fZ
	aC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if fQ == fZ {
		goto ck
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f0 {
		goto aG
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f1
	if f1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = l0
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f2 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f2 + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	bk = m.Env.PyObject_VectorcallMethod(m, lY, b+16, int32(-2147483646), int32(0))
	a = m.M
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f3 {
		goto aH
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f4
	if f4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aH:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f5
	if bk == 0 {
		H = f5
		I = 745
		goto c
	}
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f8
	Fn2410(m, ay)
	a = m.M
	Fn2410(m, b2)
	a = m.M
	Fn2410(m, ax)
	a = m.M
	lZ = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[17])))
	b4 = Fn2496(m, k, l4)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < f9 {
		goto aI
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ga
	if ga != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aI:
	if b4 == 0 {
		cE = f8
		cF = G
		cG = bk
		goto f
	}
	gb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gb {
		d = bk
		goto g
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = gc
	if gc != 0 {
		d = bk
		goto g
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	d = bk
	goto g
ck:
	bl = 0
	if aC == bl {
		H = bl
		I = az
		goto c
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < f6 {
		H = bl
		I = az
		goto c
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = f7
	if f7 != 0 {
		H = bl
		I = az
		goto c
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	H = bl
	I = az
	goto c
b0:
	Fn2410(m, c6)
	a = m.M
	Fn2410(m, c7)
	a = m.M
	Fn2410(m, c8)
	a = m.M
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = gE
	Fn2774(m, b1, ay, b2, ax)
	a = m.M
	d = gE
	goto g
bX:
	l7 = m.G1
	l8 = m.Env.Py_EnterRecursiveCall(m, l7+8445)
	a = m.M
	if l8 != 0 {
		goto aJ
	}
	gq = m.T0[gp].(func(*base.Module, int32, int32, int32) int32)(m, k, aP, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if gq != 0 {
		K = gq
		goto ar
	}
	l9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if l9 != 0 {
		goto aJ
	}
	ma = m.G1
	mb = m.G18
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	m.Env.PyErr_SetString(m, mc, ma+40250)
	a = m.M
aJ:
	K = 0
	goto ar
bY:
	mh = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	c9 = mh
	goto bZ
b5:
	gI = m.Env.PyErr_Occurred(m)
	a = m.M
	if gI == 0 {
		goto aK
	}
	ml = m.G17
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, gI, mm)
	a = m.M
	if mn != 0 {
		goto cm
	}
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gJ
	cE = gJ
	cF = 746
	cG = d
	goto f
aK:
	dc = Fn2463(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dc
	if dc != 0 {
		aD = dc
		goto b7
	}
	cE = 0
	cF = 746
	cG = d
	goto f
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aK
b8:
	mr = m.Env.PyObject_GetAttr(m, aD, gK)
	a = m.M
	P = mr
	goto b9
ca:
	gM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gM {
		goto aL
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gN
	if gN != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aL:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = gO
	if d == 0 {
		gP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = gP + 62507
		ms = m.G35
		mt = *(*int32)(unsafe.Add(a, uint32(ms)))
		mu = m.Env.PyErr_Format(m, mt, gP+5851, b)
		a = m.M
		ke = P
		kf = dd
		goto ag
	}
	mv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	mw = m.G22
	if mv == mw {
		goto cn
	}
	b8 = gO
	ag = P
	b9 = -2147483646
	ca = cY
S:
	mx = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = mx
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b8
	my = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	if bq != 0 {
		goto co
	}
	g1 = ag
cp:
	cc = 0
	j7 = cc
	j8 = cc
	j9 = g1
	ka = dd
	kb = cc
	kc = cc
	kd = d
	goto ay
cn:
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ
	bp = *(*int32)(unsafe.Add(a, uint32(P)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gQ {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gQ + 1
cq:
	gR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gR {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = gR + 1
cr:
	de = 3
	df = b + 16
	gS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gS {
		b8 = aQ
		ag = bp
		b9 = de
		ca = df
		goto S
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gT
	if gT != 0 {
		b8 = aQ
		ag = bp
		b9 = de
		ca = df
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b8 = aQ
	ag = bp
	b9 = de
	ca = df
	goto S
cs:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dh
	mA = m.G10
	if c != mA {
		goto ct
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(e)))
	mB = m.G10
	if g2 <= 1073741823 {
		goto cu
	}
	cd = 0
	dZ = 0
	d0 = cd
	d1 = e
	d2 = cd
	d3 = cd
	d4 = cd
	d5 = mB
aM:
	bI = dZ
	bJ = j
	bK = d0
	a8 = d1
	bL = d2
	bM = d3
	bN = d4
	bO = e
	bP = d
	bQ = d5
	bR = h
	bS = S
	bT = E
	goto bw
co:
	gU = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gU {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gU + 1
cv:
	mz = m.Env.PyObject_Vectorcall(m, ag, ca, b9, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mz
	cb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cb == 0 {
		goto T
	}
	gV = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gV {
		goto T
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = gW
	if gW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(b)+44))
	gX = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gX {
		goto aN
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = gY
	if gY != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	gZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gZ {
		goto aO
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = g0
	if g0 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aO:
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if e != 0 {
		goto cs
	}
	g1 = 0
	goto cp
aP:
	bH = 0
	p = j1
	q = bH
	r = j
	s = bH
	t = j2
	u = j3
	v = j4
	w = j5
	x = j6
	y = bH
	z = bH
	A = bH
	B = e
	C = d
	D = c
	goto a
aQ:
	j0 = 0
	j1 = jW
	j2 = jX
	j3 = j0
	j4 = jY
	j5 = jZ
	j6 = j0
	goto aP
h:
	jV = 0
	jW = jV
	jX = cC
	jY = cD
	jZ = jV
	goto aQ
aR:
	cB = 0
	p = jP
	q = cB
	r = j
	s = cB
	t = jQ
	u = jR
	v = jS
	w = jT
	x = jU
	y = cB
	z = cB
	A = n
	B = e
	C = d
	D = c
	goto a
d:
	cA = 0
	jP = cA
	jQ = bF
	jR = cA
	jS = bG
	jT = cA
	jU = cA
	goto aR
U:
	eh = 0
	p = ea
	q = eh
	r = j
	s = eh
	t = eb
	u = ec
	v = ed
	w = ee
	x = ef
	y = eh
	z = eg
	A = n
	B = e
	C = d
	D = c
	goto a
i:
	cz = 0
	ea = cz
	eb = cw
	ec = cz
	ed = cx
	ee = cz
	ef = cz
	eg = cy
	goto U
aS:
	cw = jO
	cx = 758
	cy = Y
	goto i
j:
	bE = 0
	p = bE
	q = f
	r = j
	s = J
	t = cv
	u = bE
	v = 766
	w = bE
	x = bE
	y = bE
	z = ao
	A = n
	B = e
	C = d
	D = c
	goto a
V:
	jN = 0
	p = d6
	q = f
	r = j
	s = J
	t = d7
	u = jN
	v = d8
	w = d9
	x = jN
	y = ar
	z = ao
	A = n
	B = e
	C = d
	D = c
	goto a
aT:
	jM = 0
	d6 = jM
	d7 = cr
	d8 = 768
	d9 = jM
	goto V
aU:
	if 1073741823 < dV {
		dZ = dT
		d0 = dU
		d1 = cu
		d2 = dW
		d3 = dX
		d4 = dY
		d5 = c
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dV + 1
	dZ = dT
	d0 = dU
	d1 = cu
	d2 = dW
	d3 = dX
	d4 = dY
	d5 = c
	goto aM
ct:
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[15])))
	ah = Fn2441(m, mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah
	di = 751
	if ah == 0 {
		cC = dh
		cD = di
		goto h
	}
	mE = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[19])))
	mF = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mF)+72))
	if g5 == 0 {
		goto cw
	}
	mG = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, ah, g4)
	a = m.M
	dj = mG
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dj
	if dj == 0 {
		cC = dh
		cD = di
		goto h
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < g6 {
		goto aV
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = g7
	if g7 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aV:
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dk
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[15])))
	ai = Fn2441(m, mJ)
	a = m.M
	if ai != 0 {
		goto cy
	}
	cC = dk
	cD = 753
	goto h
cu:
	g3 = g2 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = g3
	br = 0
	dT = br
	dU = br
	dV = g3
	cu = e
	dW = br
	dX = br
	dY = br
	goto aU
cw:
	mH = m.Env.PyObject_GetAttr(m, ah, g4)
	a = m.M
	dj = mH
	goto cx
cy:
	mK = m.G1
	g8 = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[20])))
	mL = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(mL)+72))
	if g9 == 0 {
		goto cz
	}
	mM = m.T0[g9].(func(*base.Module, int32, int32) int32)(m, ai, g8)
	a = m.M
	X = mM
cA:
	if X != 0 {
		goto cB
	}
	jW = ai
	jX = dk
	jY = 753
	jZ = 0
	goto aQ
cz:
	mN = m.Env.PyObject_GetAttr(m, ai, g8)
	a = m.M
	X = mN
	goto cA
cB:
	ha = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ha {
		goto aW
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hb
	if hb != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aW:
	mO = *(*int32)(unsafe.Add(a, uint32(X)+4))
	mP = m.G22
	if mO == mP {
		goto cC
	}
	dn = 0
	hg = -2147483647
	bs = X
	hh = V
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dn
	hi = Fn2447(m, bs, hh, hg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hi
	Fn2410(m, dn)
	a = m.M
	hj = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hj {
		aR = hi
		goto cE
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hk
	if hk != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cF:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = mQ
cE:
	if aR != 0 {
		goto cG
	}
	cC = 0
	cD = 753
	goto h
cC:
	dl = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(X)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hc {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hc + 1
cH:
	hd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hd {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hd + 1
cI:
	he = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < he {
		goto aX
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hf
	if hf != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aX:
	dn = dm
	hg = 2
	bs = dl
	hh = b + 16
	goto cD
cG:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mR = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	mS = m.G22
	if mR == mS {
		goto cJ
	}
	cf = 0
	hp = -2147483648
	bt = aE
	hq = V
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cf
	mT = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[21])))
	if aF == 0 {
		hz = cf
		goto cL
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hr {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hr + 1
cM:
	n = m.Env.PyObject_Vectorcall(m, bt, hq, hp, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	Fn2410(m, cf)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hs {
		goto aY
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ht
	if ht != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hu {
		goto aZ
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hv
	if hv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aZ:
	hw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hw {
		goto a0
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = hx
	if hx != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a0:
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hy
	if n != 0 {
		goto cN
	}
	hz = hy
cL:
	cg = 0
	j1 = cg
	j2 = cg
	j3 = hz
	j4 = di
	j5 = cg
	j6 = cg
	goto aP
cJ:
	ce = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	do = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < hl {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = hl + 1
cO:
	hm = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < hm {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = hm + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ce
	hn = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hn {
		goto a1
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ho
	if ho != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a1:
	cf = do
	hp = 1
	bt = ce
	hq = b + 16
	goto cK
cN:
	mU = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[22])))
	aj = Fn2441(m, mV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	dp = 0
	hA = 756
	if aj == dp {
		bF = dp
		bG = hA
		goto d
	}
	mW = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[23])))
	mX = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hC == 0 {
		goto cQ
	}
	mY = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, aj, hB)
	a = m.M
	aG = mY
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aG
	if aG == 0 {
		bF = dp
		bG = hA
		goto d
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hD {
		goto a2
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hE
	if hE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a2:
	hF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < hF {
		goto a3
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = hG
	if hG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a3:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bu
	if l1 != aG {
		goto cS
	}
	hH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hH {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hH + 1
cT:
	m0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m1 = m.G22
	if m0 != m1 {
		ch = -2147483647
		aH = h
		ci = V
		goto W
	}
	dq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dq
	bv = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < hI {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = hI + 1
cU:
	hJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hJ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hJ + 1
cV:
	dr = 2
	ds = b + 16
	hK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hK {
		ch = dr
		aH = bv
		ci = ds
		goto W
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hL
	if hL != 0 {
		ch = dr
		aH = bv
		ci = ds
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ch = dr
	aH = bv
	ci = ds
W:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	hM = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hM
	hN = Fn2447(m, aH, ci, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hN
	Fn2410(m, hM)
	a = m.M
	hO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hP {
		Y = hN
		goto cW
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hQ
	if hQ != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cX:
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y = m2
cW:
	if Y != 0 {
		goto cY
	}
	bF = hO
	bG = 757
	goto d
cQ:
	mZ = m.Env.PyObject_GetAttr(m, aj, hB)
	a = m.M
	aG = mZ
	goto cR
a4:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dE
	iE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iE {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = iE + 1
cZ:
	ns = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nt = m.G22
	if ns != nt {
		co = -2147483647
		bA = dE
		aK = f
		cp = V
		goto X
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aX
	bz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	iF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < iF {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = iF + 1
c0:
	iG = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < iG {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = iG + 1
c1:
	dF = 2
	dG = b + 16
	iH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iH {
		co = dF
		bA = aX
		aK = bz
		cp = dG
		goto X
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iI
	if iI != 0 {
		co = dF
		bA = aX
		aK = bz
		cp = dG
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	co = dF
	bA = aX
	aK = bz
	cp = dG
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bA
	J = Fn2447(m, aK, cp, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
	Fn2410(m, bA)
	a = m.M
	iJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iK {
		goto a5
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iL
	if iL != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
a5:
	if J != 0 {
		goto c2
	}
	aY = 0
	p = aY
	q = f
	r = j
	s = aY
	t = iJ
	u = aY
	v = 765
	w = aY
	x = aY
	y = aY
	z = ao
	A = n
	B = e
	C = d
	D = c
	goto a
cS:
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[24])))
	aa = Fn2441(m, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa
	cl = 763
	if aa == 0 {
		bF = bu
		bG = cl
		goto d
	}
	nk = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[15])))
	an = Fn2441(m, nl)
	a = m.M
	if an == 0 {
		bF = bu
		bG = cl
		goto d
	}
	nm = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[25])))
	nn = *(*int32)(unsafe.Add(a, uint32(an)+4))
	it = *(*int32)(unsafe.Add(a, uint32(nn)+72))
	if it == 0 {
		goto c3
	}
	no = m.T0[it].(func(*base.Module, int32, int32) int32)(m, an, is)
	a = m.M
	aU = no
c4:
	if aU != 0 {
		goto c5
	}
	dz = 0
	jP = dz
	jQ = bu
	jR = an
	jS = cl
	jT = dz
	jU = dz
	goto aR
cY:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bw
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[24])))
	Z = Fn2441(m, m4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	if Z == bw {
		jO = bw
		goto aS
	}
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[15])))
	ak = Fn2441(m, m6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	hR = 759
	if ak == 0 {
		cw = bw
		cx = hR
		cy = Y
		goto i
	}
	m7 = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[26])))
	m8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(m8)+72))
	if hT == 0 {
		goto c6
	}
	m9 = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, ak, hS)
	a = m.M
	al = m9
c7:
	if al == 0 {
		cw = bw
		cx = hR
		cy = Y
		goto i
	}
	hU = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hU {
		goto a6
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hV
	if hV != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a6:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hW
	hX = 760
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[24])))
	am = Fn2441(m, nc)
	a = m.M
	if am != 0 {
		goto c8
	}
	dt = 0
	ea = dt
	eb = hW
	ec = al
	ed = hX
	ee = dt
	ef = dt
	eg = Y
	goto U
c6:
	na = m.Env.PyObject_GetAttr(m, ak, hS)
	a = m.M
	al = na
	goto c7
c8:
	nd = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ne = m.G22
	if nd == ne {
		goto c9
	}
	aS = am
	h2 = -2147483647
	cj = 0
	h3 = V
da:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cj
	nf = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[27])))
	if aI == 0 {
		ia = aS
		ib = cj
		goto db
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h4 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = h4 + 1
dc:
	aT = m.Env.PyObject_Vectorcall(m, aS, h3, h2, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aT
	Fn2410(m, cj)
	a = m.M
	h5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < h5 {
		goto a7
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = h6
	if h6 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
a7:
	h7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < h7 {
		goto a8
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h8
	if h8 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a8:
	if aT != 0 {
		goto dd
	}
	h9 = 0
	ia = h9
	ib = h9
db:
	ic = 0
	ea = ia
	eb = ic
	ec = al
	ed = hX
	ee = ic
	ef = ib
	eg = Y
	goto U
c9:
	du = *(*int32)(unsafe.Add(a, uint32(am)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(am)+12))
	hY = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hY {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hY + 1
de:
	hZ = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hZ {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hZ + 1
df:
	h0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < h0 {
		goto a9
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = h1
	if h1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a9:
	aS = du
	h2 = 2
	cj = dv
	h3 = b + 16
	goto da
dd:
	ng = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	nh = m.G22
	if ng == nh {
		goto dg
	}
	ii = -2147483646
	dx = 0
	bx = Z
	ij = V
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dx
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al
	dy = Fn2447(m, bx, ij, ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dy
	Fn2410(m, dx)
	a = m.M
	ik = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ik {
		goto ba
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = il
	if il != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ba:
	im = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < im {
		goto bb
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = in
	if in != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bb:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ip {
		goto bc
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iq
	if iq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bc:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ir
	if dy == ir {
		jO = io
		goto aS
	}
	f = dy
	ao = Y
	goto a4
dg:
	ck = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	id = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < id {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = id + 1
di:
	ie = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ie {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ie + 1
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ck
	ig = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ig {
		goto bd
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ih
	if ih != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bd:
	ii = 3
	dx = dw
	bx = ck
	ij = b + 16
	goto dh
c3:
	np = m.Env.PyObject_GetAttr(m, an, is)
	a = m.M
	aU = np
	goto c4
c5:
	iu = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iu {
		goto be
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iv
	if iv != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
be:
	nq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	nr = m.G22
	if nq == nr {
		goto dk
	}
	cm = -2147483646
	by = 0
	aJ = aa
	cn = V
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aU
	dC = Fn2447(m, aJ, cn, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dC
	Fn2410(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	iA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iA {
		goto bf
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iB
	if iB != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bf:
	iC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iC {
		goto bg
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iD
	if iD != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bg:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dD
	if dC != 0 {
		f = dC
		ao = dD
		goto a4
	}
	cw = 0
	cx = cl
	cy = dD
	goto i
dk:
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	iw = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iw {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = iw + 1
dl:
	ix = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ix {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ix + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aW
	dA = 3
	dB = b + 16
	iy = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iy {
		cm = dA
		by = aV
		aJ = aW
		cn = dB
		goto Y
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iz
	if iz != 0 {
		cm = dA
		by = aV
		aJ = aW
		cn = dB
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	cm = dA
	by = aV
	aJ = aW
	cn = dB
	goto Y
c2:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bB
	nu = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[15])))
	ap = Fn2441(m, nv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap
	if ap == bB {
		cv = bB
		goto j
	}
	nw = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[28])))
	nx = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	iN = *(*int32)(unsafe.Add(a, uint32(nx)+72))
	if iN == 0 {
		goto dn
	}
	ny = m.T0[iN].(func(*base.Module, int32, int32) int32)(m, ap, iM)
	a = m.M
	Q = ny
do:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	if Q == 0 {
		cv = bB
		goto j
	}
	iO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iO {
		goto bh
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iP
	if iP != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bh:
	aq = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aq
	if aq == 0 {
		cv = bB
		goto j
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < iQ {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = iQ + 1
dp:
	iR = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	*(*int32)(unsafe.Add(a, uint32(iR))) = n
	iS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iS {
		iT = iR
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = iS + 1
	nA = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	iT = nA
dq:
	*(*int32)(unsafe.Add(a, uint32(iT)+4)) = J
	nB = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nC = m.G22
	if nB == nC {
		goto dr
	}
	dI = 0
	bC = Q
	iY = -2147483647
	iZ = V
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aq
	ar = Fn2447(m, bC, iZ, iY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	Fn2410(m, dI)
	a = m.M
	i0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < i0 {
		goto bi
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = i1
	if i1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bi:
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < i3 {
		goto bj
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = i4
	if i4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bj:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i5
	if ar == i5 {
		cv = i2
		goto j
	}
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cr
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[15])))
	as = Fn2441(m, nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = as
	if as == cr {
		goto aT
	}
	nF = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[29])))
	nG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if i7 == 0 {
		goto dt
	}
	nH = m.T0[i7].(func(*base.Module, int32, int32) int32)(m, as, i6)
	a = m.M
	o = nH
du:
	if o == 0 {
		goto aT
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < i8 {
		goto bk
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = i9
	if i9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bk:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dJ
	dK = 771
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[15])))
	at = Fn2441(m, nK)
	a = m.M
	if at != 0 {
		goto dv
	}
	dL = 0
	p = dL
	q = f
	r = j
	s = J
	t = dL
	u = dL
	v = dK
	w = o
	x = dJ
	y = ar
	z = ao
	A = n
	B = e
	C = d
	D = c
	goto a
dn:
	nz = m.Env.PyObject_GetAttr(m, ap, iM)
	a = m.M
	Q = nz
	goto do
dr:
	cq = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	iU = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < iU {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = iU + 1
dw:
	iV = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iV {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = iV + 1
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cq
	iW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iW {
		goto bl
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iX
	if iX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bl:
	dI = dH
	bC = cq
	iY = 2
	iZ = b + 16
	goto ds
dt:
	nI = m.Env.PyObject_GetAttr(m, as, i6)
	a = m.M
	o = nI
	goto du
dv:
	nL = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[30])))
	nM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	jb = *(*int32)(unsafe.Add(a, uint32(nM)+72))
	if jb == 0 {
		goto dy
	}
	nN = m.T0[jb].(func(*base.Module, int32, int32) int32)(m, at, ja)
	a = m.M
	R = nN
dz:
	if R != 0 {
		goto dA
	}
	jc = 0
	p = at
	q = f
	r = j
	s = J
	t = jc
	u = jc
	v = dK
	w = o
	x = dJ
	y = ar
	z = ao
	A = n
	B = e
	C = d
	D = c
	goto a
dy:
	nO = m.Env.PyObject_GetAttr(m, at, ja)
	a = m.M
	R = nO
	goto dz
dA:
	jd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jd {
		goto bm
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = je
	if je != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bm:
	dM = 0
	bD = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[31])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[32])))
	nR = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[6])))
	nS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[33])))
	aZ = Fn2448(m, bD+682404, dM, nP, dM, nQ, nR, nS)
	a = m.M
	if aZ == 0 {
		d6 = dM
		d7 = R
		d8 = 772
		d9 = o
		goto V
	}
	nT = *(*int32)(unsafe.Add(a, uint32(R)+4))
	nU = m.G22
	if nT == nU {
		goto dB
	}
	a0 = R
	cs = 0
	jj = -2147483647
	jk = cY
dC:
	nV = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nV
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cs
	nW = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[34])))
	if aL != 0 {
		goto dD
	}
	jt = aZ
	ju = a0
	jv = cs
dE:
	p = jt
	q = f
	r = j
	s = J
	t = ju
	u = jv
	v = dK
	w = o
	x = 0
	y = ar
	z = ao
	A = n
	B = e
	C = d
	D = c
	goto a
dB:
	dN = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(R)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < jf {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jf + 1
dF:
	jg = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < jg {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = jg + 1
dG:
	jh = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jh {
		goto bn
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ji
	if ji != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bn:
	a0 = dN
	cs = dO
	jj = 2
	jk = b + 16
	goto dC
dH:
	nY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	nZ = m.G22
	if nY == nZ {
		goto dI
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	jA = -2147483648
	jB = n0
	a1 = o
	jC = cY
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = js
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jB
	n1 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[35])))
	if aM == 0 {
		jK = a1
		goto dK
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jD {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = jD + 1
dL:
	n2 = m.Env.PyObject_Vectorcall(m, a1, jC, jA, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn2410(m, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jE = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < jE {
		goto bo
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = jF
	if jF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	jG = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jG {
		goto bp
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jH
	if jH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bp:
	jI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jI {
		goto bq
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jJ
	if jJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bq:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dS != 0 {
		goto dM
	}
	jK = 0
dK:
	jL = 0
	d6 = jL
	d7 = jL
	d8 = 768
	d9 = jK
	goto V
dD:
	jl = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jl {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = jl + 1
dN:
	nX = m.Env.PyObject_Vectorcall(m, a0, jk, jj, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = nX
	Fn2410(m, cs)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jm {
		goto br
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jn
	if jn != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
br:
	jo = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < jo {
		goto bs
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = jp
	if jp != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bs:
	jq = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jq {
		goto bt
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jr
	if jr != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bt:
	js = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if js != 0 {
		goto dH
	}
	dP = 0
	jt = dP
	ju = dP
	jv = dP
	goto dE
dI:
	ct = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ct
	dQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jw {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = jw + 1
dO:
	jx = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < jx {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = jx + 1
dP:
	jy = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jy {
		goto bu
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jz
	if jz != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
bu:
	jA = 1
	jB = ct
	a1 = dQ
	jC = b + 16
	goto dJ
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	n4 = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = f
	dU = J
	dV = n4
	cu = dS
	dW = ar
	dX = ao
	dY = n
	goto aU
}
func Fn2913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var an, jI, b, dE, jJ, dF, jK, dG, jL, jM, C, bM, ao, jN, cw, ap int32
	var jO, dH, cx, dI, cy, dJ, jP, aA, N, O, dK, dL, jQ, cz, jR, aU int32
	var dM, dN, jS, jT, jU, dO, cA, dP, ac, jV, jW, bN, bO, dQ, dR, dS int32
	var dT, aB, dU, dV, aC, jX, ad, dW, dX, dY, dZ, d0, d1, d2, d3, aD int32
	var e, d4, d5, d6, d7, d8, d9, g, F, ea, eb, G, ec, bP, ed, ee int32
	var ef, eg, eh, bQ, ei, ej, ae, cB, ek, aE, el, aF, em, i, P, en int32
	var jY, cC, jZ, aV, eo, ep, j0, j1, j2, cD, eq, er, es, j3, j4, et int32
	var j5, j6, j7, q, bR, bS, j8, eu, j9, ka, kb, cE, kc, kd, ev, ew int32
	var ke, cF, af, ex, kf, ey, ez, eA, eB, kg, kh, cG, cH, eC, eD, ki int32
	var ag, aG, bT, cI, eE, eF, bU, aq, aW, ar, eG, kj, kk, cJ, eH, eI int32
	var eJ, bV, eK, eL, kl, eM, eN, km, cK, kn, aX, eO, eP, ko, kp, kq int32
	var eQ, Q, kr, ks, bW, cL, eR, eS, eT, eU, aY, eV, eW, eX, kt, bX int32
	var eY, eZ, e0, e1, cM, H, ku, aZ, kv, kw, cN, kx, ky, kz, R, kA int32
	var kB, kC, kD, kE, cO, e2, e3, kF, a0, e4, e5, e6, kG, kH, kI, kJ int32
	var e7, e8, e9, l, fa, kK, kL, fb, kM, kN, kO, ah, cP, fc, kP, fd int32
	var kQ, kR, kS, cQ, kT, kU, bY, fe, ff, I, a1, h, n, o, p, cR int32
	var kV, kW, kX, aH, fg, fh, fi, c, fj, fk, kY, fl, fm, kZ, cS, k0 int32
	var a2, fn, fo, k1, k2, k3, fp, S, k4, k5, bZ, cT, fq, fr, fs, ft int32
	var a3, fu, fv, fw, k6, b0, fx, fy, fz, fA, a4, d, fB, fC, fD, k7 int32
	var a5, k8, T, k9, cU, la, lb, lc, U, ld, le, lf, lg, lh, cV, fE int32
	var fF, fG, li, a6, fH, fI, fJ, lj, a7, lk, ll, cW, lm, ln, lo, lp int32
	var fK, fL, fM, lq, lr, fN, ls, lt, lu, D, fO, fP, lv, lw, fQ, fR int32
	var cX, lx, fS, cY, fT, fU, b1, fV, fW, E, J, ai, aj, ly, lz, fX int32
	var b2, lA, cZ, fY, c0, fZ, f0, c1, b3, lB, c2, f1, lC, lD, lE, f2 int32
	var f3, c3, lF, f4, lG, lH, ak, aI, lI, f5, lJ, f6, lK, lL, K, f7 int32
	var f8, c4, aJ, aK, f9, ga, lM, lN, b4, b5, gb, gc, gd, ge, c5, a8 int32
	var gf, gg, lO, as, gh, gi, gj, gk, gl, gm, gn, gp, c6, lP, gq, gr int32
	var a9, gs, f, gt, lQ, lR, gu, lS, lT, lU, V, b6, lV, gv, lW, gw int32
	var lX, lY, at, gx, gy, lZ, l2, au, gz, gA, l3, l4, l5, al, l6, gB int32
	var l7, gC, l8, l9, W, gD, gE, gF, b7, ma, mb, aL, mc, md, me, aM int32
	var ba, gG, gH, c7, c8, gI, gJ, av, b8, bb, b9, bc, gK, gL, gM, gN int32
	var c9, gO, ca, mf, mg, bd, gP, gQ, gR, da, mh, mi, be, gS, gT, gU int32
	var gV, cb, gW, gX, gY, db, X, mj, mk, ml, mm, mn, dc, gZ, g0, g1 int32
	var g2, mo, bf, mp, mq, dd, mr, ms, mt, mu, Y, mv, mw, mx, my, mz int32
	var de, g3, g4, g5, g6, g7, g8, g9, mA, df, mB, bg, ha, cc, mC, mD int32
	var bh, hb, hc, hd, he, cd, mE, mF, bi, mG, mH, hf, bj, hg, hh, hi int32
	var hj, dg, mI, mJ, mK, dh, di, dj, hk, hl, mL, mM, bk, hm, hn, ho int32
	var hp, hq, hr, mN, mO, aN, hs, ht, hu, mP, mQ, bl, hv, hw, hx, hy int32
	var hz, hA, hB, hC, hD, hE, aO, hF, mR, mS, aP, hG, hH, hI, hJ, hK int32
	var mT, hL, hM, hN, hO, dk, dl, dm, dn, mU, aw, ax, ay, ce, cf, cg int32
	var ch, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, do, az, bm int32
	var bn, bo, bp, h1, h2, bq, h3, h4, Z, aa, am, k, mV, mW, mX, mY int32
	var h5, mZ, h6, dp, h7, dq, dr, h8, h9, ds, ia, m0, br, ib, dt, du int32
	var ic, m1, id, dv, aQ, m2, m3, m4, ci, dw, ie, dx, ig, m5, ih, dy int32
	var ii, m6, ij, bs, dz, m7, cj, ik, il, im, m8, m9, ck, in, io, ip int32
	var iq, ir, is, dA, it, aR, iu, iv, na, dB, nb, bt, iw, ix, nc, nd int32
	var ne, iy, bu, iz, iA, iB, bv, iC, ab, cl, nf, iD, iE, dC, iF, bw int32
	var iG, dD, iH, bx, by, iI, iJ, iK, iL, cm, iM, iN, iO, iP, iQ, iR int32
	var aS, cn, co, ng, nh, cp, iS, iT, iU, iV, iW, iX, iY, iZ, i0, aT int32
	var i1, cq, i2, i3, i4, i5, bz, i6, i7, bA, bB, L, j, r, s, t int32
	var u, v, w, x, y, z, A, B, cr, i8, i9, cs, ja, jb, ct, jc int32
	var jd, cu, je, jf, jg, jh, ji, cv, jj, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw int32
	var jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH int32
	_, _, _, _ = kb, kS, m9, nh
	an = 0
	jI = m.G0
	b = jI - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	dE = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < dE {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = dE + 1
bN:
	jJ = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[36])))
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(jK)+72))
	if dG == 0 {
		goto bO
	}
	jL = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, l0, dF)
	a = m.M
	C = jL
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	if C != 0 {
		goto bQ
	}
	bA = 0
	bB = 2926
i:
	L = 0
	j = bA
	r = bB
	s = L
	t = L
	u = L
	v = L
	w = L
	x = L
	y = L
	z = L
	A = L
	B = L
a:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cr == 0 {
		goto u
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i8 {
		goto u
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = i9
	if i9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
u:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cs == 0 {
		goto v
	}
	ja = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ja {
		goto v
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jb
	if jb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
v:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ct == 0 {
		goto w
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jc {
		goto w
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jd
	if jd != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
w:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cu == 0 {
		goto x
	}
	je = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < je {
		goto x
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jf
	if jf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
x:
	if j == 0 {
		goto y
	}
	jg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < jg {
		goto y
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = jh
	if jh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	ji = m.G1
	Fn2460(m, ji+67306, r, ji+2690)
	a = m.M
	cv = l1
	jj = 0
	bC = s
	bD = t
	bE = u
	bF = v
	bG = w
	bH = x
	bI = y
	bJ = z
	bK = A
	bL = B
bR:
	if C == 0 {
		goto z
	}
	jk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jk {
		goto z
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jl
	if jl != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	if bC == 0 {
		goto A
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jm {
		goto A
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = jn
	if jn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
A:
	if bE == 0 {
		goto B
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jo {
		goto B
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jp
	if jp != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
B:
	if bL == 0 {
		goto C
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < jq {
		goto C
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = jr
	if jr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
C:
	if bK == 0 {
		goto D
	}
	js = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < js {
		goto D
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = jt
	if jt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
D:
	if bJ == 0 {
		goto E
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ju {
		goto E
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jv
	if jv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
E:
	if bI == 0 {
		goto F
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jw {
		goto F
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jx
	if jx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
F:
	if bF == 0 {
		goto G
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jy {
		goto G
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jz
	if jz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
G:
	if bG == 0 {
		goto H
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jA {
		goto H
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jB
	if jB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
H:
	if bD == 0 {
		goto I
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jC {
		goto I
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jD
	if jD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
I:
	if bH == 0 {
		goto J
	}
	jE = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jE {
		goto J
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jF
	if jF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
J:
	jG = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jG {
		goto ax
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jH
	if jH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ax:
	m.G0 = b + 96
	return jj
bO:
	jM = m.Env.PyObject_GetAttr(m, l0, dF)
	a = m.M
	C = jM
	goto bP
bQ:
	bM = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ao = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jN = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	cw = jN
bS:
	ap = *(*int32)(unsafe.Add(a, uint32(cw)))
	if ap == 0 {
		goto bT
	}
	jO = m.G5
	if ap != jO {
		goto bU
	}
bT:
	dH = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if dH != 0 {
		cw = dH
		goto bS
	}
	cx = 0
	aA = cx
	N = cx
	O = cx
bV:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dK
	dL = m.G1
	jQ = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[6])))
	cz = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[37])))
	jR = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	aU = m.Env.X_PyDict_GetItem_KnownHash(m, jQ, cz, jR)
	a = m.M
	if aU == dK {
		goto bW
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dM {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = dM + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	ac = aU
bY:
	jV = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	jW = m.G22
	if jV == jW {
		goto bZ
	}
	aB = ac
	dU = bM
	dV = -2147483647
	aC = 0
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	jX = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	if ad != 0 {
		goto b1
	}
	G = aB
d:
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ec
	bP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bP == ec {
		goto K
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ed {
		goto K
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = ee
	if ee != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
K:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ef
	if G == ef {
		goto L
	}
	eg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eg {
		goto L
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eh
	if eh != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bQ == 0 {
		goto M
	}
	ei = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ei {
		goto M
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ej
	if ej != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
M:
	ae = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	if ae != 0 {
		goto b2
	}
	ek = 0
	i = ek
	P = ek
N:
	en = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[6])))
	cC = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[39])))
	jZ = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, jY, cC, jZ)
	a = m.M
	if aV == 0 {
		goto b3
	}
	eo = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < eo {
		k = aV
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = eo + 1
	k = aV
ay:
	if i == k {
		cj = 1
		goto O
	}
	mV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(mV)+84))
	if -1 < mW {
		goto P
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if mX&64 == 0 {
		goto P
	}
	mY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(mY)+84))
	if -1 < h5 {
		goto az
	}
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if mZ&64 == 0 {
		goto az
	}
	h6 = 1
	if i == k {
		br = h6
		goto f
	}
	dp = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if dp == 0 {
		goto b4
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(dp)+8))
	if 1 <= h7 {
		goto b5
	}
	ib = 0
b6:
	cj = ib
O:
	ik = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ik {
		goto aA
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = il
	if il != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aA:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = im
	if ae == im {
		goto aB
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	if m8 == P {
		goto aB
	}
	m9 = m.Env.PyException_SetTraceback(m, ae, P)
	a = m.M
aB:
	ck = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	*(*int32)(unsafe.Add(a, uint32(ao)+88)) = ae
	if ck == 0 {
		goto Q
	}
	in = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < in {
		goto Q
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = io
	if io != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
Q:
	if i == 0 {
		goto R
	}
	ip = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ip {
		goto R
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iq
	if iq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	if P == 0 {
		goto S
	}
	ir = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ir {
		goto S
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = is
	if is != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
S:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	if cj != 0 {
		goto b7
	}
	aT = 2928
aC:
	i1 = *(*int32)(unsafe.Add(a, uint32(ao)+92))
	cq = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = aA
	if cq == 0 {
		goto T
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i2 {
		goto T
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = i3
	if i3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
T:
	if N == 0 {
		goto U
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < i4 {
		goto U
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = i5
	if i5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
U:
	bz = 0
	if O == bz {
		bA = bz
		bB = aT
		goto i
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < i6 {
		bA = bz
		bB = aT
		goto i
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = i7
	if i7 != 0 {
		bA = bz
		bB = aT
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	bA = bz
	bB = aT
	goto i
bU:
	dI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dI {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = dI + 1
b8:
	cy = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dJ {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dJ + 1
b9:
	jP = m.Env.PyException_GetTraceback(m, ap)
	a = m.M
	aA = ap
	N = cy
	O = jP
	goto bV
aD:
	*(*int32)(unsafe.Add(a, uint32(iZ))) = 0
	aT = i0
	goto aC
ca:
	eq = 0
	er = m.Env.PySet_New(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = er
	if er != 0 {
		goto cb
	}
	Z = eq
	aa = 2940
b:
	am = 0
	j = Z
	r = aa
	s = e
	t = am
	u = g
	v = am
	w = am
	x = am
	y = am
	z = am
	A = am
	B = am
	goto a
bW:
	dN = m.Env.PyErr_Occurred(m)
	a = m.M
	if dN == 0 {
		goto aE
	}
	jS = m.G17
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_GivenExceptionMatches(m, dN, jT)
	a = m.M
	if jU != 0 {
		goto cc
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dO
	G = dO
	goto d
aE:
	cA = Fn2463(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cA
	dP = 0
	if cA == dP {
		G = dP
		goto d
	}
	ac = cA
	goto bY
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aE
bZ:
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < dQ {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = dQ + 1
cd:
	dR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < dR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = dR + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	dS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dS {
		goto aF
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dT
	if dT != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aF:
	aB = bO
	dU = b + 32
	dV = 2
	aC = bN
	goto b0
b1:
	dW = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dW {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = dW + 1
cf:
	dX = m.Env.PyObject_Vectorcall(m, aB, dU, dV, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dX
	if aC == 0 {
		goto V
	}
	dY = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dY {
		goto V
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dZ
	if dZ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	d0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d0 {
		goto aG
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = d1
	if d1 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d2 {
		goto aH
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = d3
	if d3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aH:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if dX == aD {
		goto cg
	}
	if N == 0 {
		goto W
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < d4 {
		goto W
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = d5
	if d5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	if aA == 0 {
		goto X
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d6 {
		goto X
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = d7
	if d7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
X:
	if O == 0 {
		goto Y
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < d8 {
		goto Y
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = d9
	if d9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
Y:
	g = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	if g != 0 {
		goto ca
	}
	F = 0
	j = F
	r = 2935
	s = e
	t = F
	u = F
	v = F
	w = F
	x = F
	y = F
	z = F
	A = F
	B = F
	goto a
cg:
	if e == 0 {
		G = aD
		goto d
	}
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ea {
		G = aD
		goto d
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eb
	if eb != 0 {
		G = aD
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	G = aD
	goto d
b2:
	aE = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < el {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = el + 1
ch:
	aF = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aF
	if aF == 0 {
		i = aE
		P = 0
		goto N
	}
	em = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < em {
		i = aE
		P = aF
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = em + 1
	i = aE
	P = aF
	goto N
b3:
	ep = m.Env.PyErr_Occurred(m)
	a = m.M
	if ep == 0 {
		goto aI
	}
	j0 = m.G17
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	j2 = m.Env.PyErr_GivenExceptionMatches(m, ep, j1)
	a = m.M
	if j2 != 0 {
		goto ci
	}
	iZ = b + 88
	i0 = 2932
	goto aD
aI:
	cD = Fn2463(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	if cD != 0 {
		k = cD
		goto ay
	}
	aT = 2932
	goto aC
ci:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aI
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	es = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j3 = m.G10
	j4 = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[40])))
	if es == j3 {
		goto cj
	}
	j5 = m.G38
	if es != j5 {
		goto ck
	}
cj:
	j6 = Fn2446(m, e, et)
	a = m.M
	q = j6
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	bR = 0
	bS = 2942
	if q == bR {
		Z = bR
		aa = bS
		goto b
	}
	j8 = m.G5
	if q != j8 {
		goto cm
	}
	eu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = eu + 14935
	j9 = m.G4
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	kb = m.Env.PyErr_Format(m, ka, eu+104551, b)
	a = m.M
	Z = bR
	aa = bS
	goto b
ck:
	j7 = m.Env.PyObject_GetItem(m, e, et)
	a = m.M
	q = j7
	goto cl
cm:
	cE = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kc = m.G10
	kd = m.G1
	if cE == kc {
		goto cn
	}
	ev = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[41])))
	ew = m.G38
	ke = base.B2i32(cE == ew)
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ke
	if cE == ew {
		goto aJ
	}
	cF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cF
	if ev == cF {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	af = m.Env.PyObject_VectorcallMethod(m, ev, b+32, int32(-2147483647), int32(0))
	a = m.M
	if af != 0 {
		goto cp
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ex
	Z = ex
	aa = bS
	goto b
Z:
	eE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eE {
		goto aK
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eF
	if eF != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	aq = bU
	aW = bT
	ar = bU
	eG = cI
cq:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kk = Fn2677(m, aW, kj, b+60, b+88, b+80, eG)
	a = m.M
	switch kk + 1 {
	case 0:
		bn = aq
		bo = 2942
		bp = ar
		goto cr
	case 1:
		goto cs
	default:
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar == 0 {
		goto aa
	}
	eH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eH {
		goto aa
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eI
	if eI != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aa:
	eJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eJ
	bV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == eJ {
		goto ab
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eK {
		goto ab
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eL
	if eL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	kl = m.G5
	if bV == kl {
		goto ct
	}
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eM
	eN = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[6])))
	cK = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[42])))
	kn = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	aX = m.Env.X_PyDict_GetItem_KnownHash(m, km, cK, kn)
	a = m.M
	if aX == eM {
		goto cu
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < eO {
		Q = aX
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = eO + 1
	Q = aX
aL:
	kr = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ks = m.G22
	if kr == ks {
		goto cv
	}
	aY = Q
	eV = 0
	eW = bM
	eX = -2147483647
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eV
	kt = Fn2447(m, aY, eW, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kt
	bX = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bX == 0 {
		goto ac
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	e0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < e0 {
		goto aM
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = e1
	if e1 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aM:
	cM = 2943
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		bm = cM
		goto j
	}
	ku = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[43])))
	kv = m.G5
	if aZ != kv {
		goto cx
	}
	kw = m.G5
	if H != kw {
		goto k
	}
	a0 = 1
l:
	e4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < e4 {
		goto aN
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = e5
	if e5 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aN:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e6
	if a0 == e6 {
		goto aO
	}
ct:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	kH = m.Env.PySet_Add(m, kG, cJ)
	a = m.M
	if kH == 0 {
		goto aO
	}
	bm = 2941
j:
	bn = bV
	bo = bm
	bp = cJ
cr:
	if bn == 0 {
		goto ad
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < h1 {
		goto ad
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = h2
	if h2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ad:
	bq = 0
	if bp == bq {
		Z = bq
		aa = bo
		goto b
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < h3 {
		Z = bq
		aa = bo
		goto b
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = h4
	if h4 != 0 {
		Z = bq
		aa = bo
		goto b
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	Z = bq
	aa = bo
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	if ag == 0 {
		Z = bR
		aa = bS
		goto b
	}
	bT = ag
	cI = aG
	goto Z
co:
	ki = m.Env.PyObject_GetIter(m, q)
	a = m.M
	ag = ki
	aG = cF
	goto e
cp:
	eA = 0
	eB = *(*int32)(unsafe.Add(a, uint32(af)+4))
	kg = m.G32
	if eB != kg {
		goto cy
	}
	bT = af
	cI = eA
	goto Z
aJ:
	kf = m.Env.PyDict_Size(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = kf
	ey = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ey {
		ag = q
		aG = 1
		goto e
	}
	ez = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = ey + ez
	ag = q
	aG = ez
	goto e
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1
	goto aJ
cy:
	kh = m.G37
	if eB == kh {
		bT = af
		cI = eA
		goto Z
	}
	cG = m.Env.PyObject_GetIter(m, af)
	a = m.M
	cH = 0
	eC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eC {
		ag = cG
		aG = cH
		goto e
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eD
	if eD != 0 {
		ag = cG
		aG = cH
		goto e
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	ag = cG
	aG = cH
	goto e
aP:
	bm = 2943
	goto j
cs:
	e7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < e7 {
		goto aQ
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = e8
	if e8 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aQ:
	Fn2410(m, aq)
	a = m.M
	Fn2410(m, ar)
	a = m.M
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e9
	l = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	kK = m.G10
	kL = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[40])))
	if fa == kK {
		goto cz
	}
	kM = m.G38
	if fa != kM {
		goto cA
	}
cz:
	kN = Fn2446(m, e, fb)
	a = m.M
	ah = kN
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	cP = 0
	fc = 2948
	if ah == cP {
		do = cP
		goto aR
	}
	kP = m.G5
	if ah != kP {
		goto cC
	}
	fd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fd + 14935
	kQ = m.G4
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = m.Env.PyErr_Format(m, kR, fd+104551, b+16)
	a = m.M
	do = cP
aR:
	az = 0
	j = do
	r = fc
	s = e
	t = az
	u = g
	v = az
	w = az
	x = az
	y = az
	z = az
	A = az
	B = l
	goto a
aO:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aq = bV
	aW = kJ
	ar = cJ
	eG = kI
	goto cq
cu:
	eP = m.Env.PyErr_Occurred(m)
	a = m.M
	if eP == 0 {
		goto cD
	}
	ko = m.G17
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	kq = m.Env.PyErr_GivenExceptionMatches(m, eP, kp)
	a = m.M
	if kq == 0 {
		goto aP
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	eQ = Fn2463(m, cK)
	a = m.M
	if eQ == 0 {
		goto aP
	}
	Q = eQ
	goto aL
cv:
	bW = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bW
	cL = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eR {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eR + 1
cE:
	eS = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eS {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eS + 1
cF:
	eT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eT {
		goto aS
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = eU
	if eU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aS:
	aY = cL
	eV = bW
	eW = b + 32
	eX = 2
	goto cw
cG:
	kF = m.Env.PyUnicode_Equal(m, H, aZ)
	a = m.M
	a0 = base.B2i32(kF != 0)
	goto l
k:
	R = m.Env.PyObject_RichCompare(m, H, aZ, int32(2))
	a = m.M
	if R == 0 {
		bm = cM
		goto j
	}
	kA = m.G12
	if R == kA {
		goto aT
	}
	kB = m.G11
	if R == kB {
		goto aT
	}
	kC = m.G5
	if R != kC {
		goto cH
	}
aT:
	kD = m.G12
	cO = base.B2i32(R == kD)
cI:
	e2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < e2 {
		goto aU
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = e3
	if e3 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aU:
	if cO < 0 {
		bm = cM
		goto j
	}
	a0 = cO
	goto l
cx:
	cN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kx = m.G23
	if cN == kx {
		goto k
	}
	ky = m.G24
	if cN != ky {
		goto cJ
	}
	if H != aZ {
		goto k
	}
	a0 = 1
	goto l
cJ:
	kz = m.G25
	if cN != kz {
		goto k
	}
	if H != aZ {
		goto cG
	}
	a0 = 1
	goto l
cH:
	kE = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	cO = kE
	goto cI
cA:
	kO = m.Env.PyObject_GetItem(m, e, fb)
	a = m.M
	ah = kO
	goto cB
cC:
	cQ = 0
	kT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[41])))
	bY = Fn2676(m, ah, cQ, kU, b+60, b+76)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	if bY == cQ {
		do = cQ
		goto aR
	}
	fe = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fe {
		goto aV
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ff
	if ff != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
aV:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	Fn2410(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bY
	a1 = bY
	h = I
	n = I
	o = I
	p = I
cK:
	cR = 0
	kV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	kW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	kX = Fn2677(m, a1, kV, b+56, b+80, b+84, kW)
	a = m.M
	switch kX + 1 {
	case 0:
		j = I
		r = fc
		s = e
		t = cR
		u = g
		v = cR
		w = cR
		x = h
		y = n
		z = o
		A = p
		B = l
		goto a
	case 1:
		goto cL
	default:
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto ae
	}
	fg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fg {
		goto ae
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fh
	if fh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ae:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fi
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if o == fi {
		goto af
	}
	fj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fj {
		goto af
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fk
	if fk != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	kY = m.G5
	if c != kY {
		goto cM
	}
	aO = h
cN:
	hF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hF {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hF + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	aP = m.Env.PyObject_VectorcallMethod(m, mS, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aP
	hG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hG {
		goto aW
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = hH
	if hH != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
aW:
	if aP != 0 {
		goto cP
	}
	hI = 2969
	hJ = aO
cQ:
	ce = I
	cf = hI
	cg = 0
	ch = hJ
ag:
	hP = ce
	hQ = cf
	hR = cg
	hS = 0
	hT = ch
cR:
	hU = hP
	hV = hQ
	hW = hR
	hX = 0
	hY = hS
	hZ = hT
	h0 = n
cS:
	j = hU
	r = hV
	s = e
	t = hW
	u = g
	v = hX
	w = hY
	x = hZ
	y = h0
	z = c
	A = aH
	B = l
	goto a
c:
	ce = 0
	cf = ax
	cg = ay
	ch = aw
	goto ag
ah:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a1 = mU
	h = dm
	n = dn
	o = c
	p = aH
	goto cK
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	dm = dl
	dn = n
	goto ah
aj:
	dl = dk
	goto ai
aX:
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
	dk = hN
	goto aj
cP:
	hK = 0
	mT = m.Env.PyDict_SetItem(m, g, aH, aP)
	a = m.M
	if hK <= mT {
		goto cT
	}
	aw = aO
	ax = 2969
	ay = hK
	goto c
aY:
	hI = 2949
	hJ = h
	goto cQ
aZ:
	hE = 0
	hP = hE
	hQ = hC
	hR = hE
	hS = hD
	hT = d
	goto cR
m:
	hk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hk {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hk + 1
cU:
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hl
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bk = m.Env.PyObject_VectorcallMethod(m, mM, b+32, int32(-2147483647), hl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bk
	hm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hm {
		goto a0
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hn
	if hn != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	if bk != 0 {
		goto cV
	}
	aw = d
	ax = 2955
	ay = a4
	goto c
a1:
	if g2 != 0 {
		goto m
	}
	mo = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[46])))
	mp = m.G5
	if bf != mp {
		goto cW
	}
	mq = m.G5
	if d != mq {
		goto n
	}
ak:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g8 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g8 + 1
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	g9 = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mA
	df = 0
	mB = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[48])))
	bg = m.Env.PyObject_VectorcallMethod(m, mB, b+32, int32(-2147483646), df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	Fn2410(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = df
	if bg != 0 {
		goto cY
	}
	aw = d
	ax = 2961
	ay = df
	goto c
o:
	X = m.Env.PyObject_RichCompare(m, d, a7, int32(2))
	a = m.M
	if X != 0 {
		goto cZ
	}
	aw = d
	ax = 2950
	ay = a4
	goto c
cL:
	fK = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fK {
		goto a2
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fL
	if fL != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
a2:
	fM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lq = m.G10
	lr = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[49])))
	if fM == lq {
		goto c0
	}
	ls = m.G38
	if fM != ls {
		goto c1
	}
c0:
	lt = Fn2446(m, e, fN)
	a = m.M
	D = lt
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	fO = 2971
	if D == 0 {
		goto al
	}
	fP = *(*int32)(unsafe.Add(a, uint32(D)+4))
	lv = m.G37
	if fP == lv {
		goto c3
	}
	lw = m.G32
	if fP != lw {
		goto c4
	}
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	fQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fQ {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fQ + 1
c5:
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fR
	cY = fR
c6:
	fT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fT {
		goto a3
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fU
	if fU != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a3:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b1
	fV = b1
	fW = b1
	E = b1
c7:
	J = fV
	ai = fW
c8:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if cY != 0 {
		goto c9
	}
	ly = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	lz = m.G37
	fX = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ly != lz {
		goto da
	}
	if fX <= b2 {
		goto p
	}
	lA = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(lA+b2<<2)))
	fY = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if fY < 1073741824 {
		f0 = fY
		c1 = cZ
		goto a4
	}
	b3 = cZ
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b3
	lB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = lB + 1
	f = b3
db:
	Fn2410(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lQ = m.G10
	lR = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[47])))
	if gt == lQ {
		goto dc
	}
	lS = m.G38
	if gt != lS {
		goto dd
	}
dc:
	lT = Fn2446(m, f, gu)
	a = m.M
	V = lT
de:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V
	b6 = 0
	if V == b6 {
		goto a6
	}
	lV = m.G1
	gv = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[48])))
	lW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if gw == 0 {
		goto df
	}
	lX = m.T0[gw].(func(*base.Module, int32, int32) int32)(m, V, gv)
	a = m.M
	at = lX
dg:
	if at == 0 {
		goto a6
	}
	gx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gx {
		goto a7
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gy
	if gy != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a7:
	lZ = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[50])))
	au = Fn2496(m, at, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = au
	if au != 0 {
		goto dh
	}
	j = at
	r = 2972
	s = e
	t = E
	u = g
	v = f
	w = J
	x = h
	y = n
	z = o
	A = p
	B = l
	goto a
cM:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fl
	fm = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[6])))
	cS = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[42])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cS, k0)
	a = m.M
	if a2 == fl {
		goto di
	}
	fn = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fn {
		S = a2
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fn + 1
	S = a2
a8:
	k4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k5 = m.G22
	if k4 == k5 {
		goto dj
	}
	a3 = S
	fu = 0
	fv = bM
	fw = -2147483647
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fu
	k6 = Fn2447(m, a3, fv, fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k6
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if b0 == 0 {
		goto am
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < fx {
		goto am
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = fy
	if fy != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	fz = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fz {
		goto a9
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fA
	if fA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a9:
	a4 = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if d != 0 {
		goto dl
	}
	ce = 0
	cf = 2949
	cg = a4
	ch = h
	goto ag
di:
	fo = m.Env.PyErr_Occurred(m)
	a = m.M
	if fo == 0 {
		goto dm
	}
	k1 = m.G17
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, fo, k2)
	a = m.M
	if k3 == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dm:
	fp = Fn2463(m, cS)
	a = m.M
	if fp == 0 {
		goto aY
	}
	S = fp
	goto a8
dj:
	bZ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bZ
	cT = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < fq {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = fq + 1
dn:
	fr = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fr {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fr + 1
do:
	fs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fs {
		goto ba
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ft
	if ft != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ba:
	a3 = cT
	fu = bZ
	fv = b + 32
	fw = 2
	goto dk
dl:
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fB {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fB + 1
dp:
	if h == 0 {
		goto an
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fC {
		goto an
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fD
	if fD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
an:
	k7 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[43])))
	k8 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a5 != k8 {
		goto dq
	}
	k9 = m.G5
	if T != k9 {
		goto q
	}
	a6 = 0
r:
	fH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fH {
		goto bb
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fI
	if fI != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bb:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fJ
	if a6 == fJ {
		aO = d
		goto cN
	}
	lj = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[51])))
	lk = m.G5
	if a7 != lk {
		goto dr
	}
	ll = m.G5
	if d != ll {
		goto o
	}
	goto m
ds:
	li = m.Env.PyUnicode_Equal(m, T, a5)
	a = m.M
	a6 = base.B2i32(li == 0)
	goto r
q:
	U = m.Env.PyObject_RichCompare(m, T, a5, int32(3))
	a = m.M
	if U != 0 {
		goto dt
	}
	aw = d
	ax = 2949
	ay = a4
	goto c
dq:
	cU = *(*int32)(unsafe.Add(a, uint32(T)+4))
	la = m.G23
	if cU == la {
		goto q
	}
	lb = m.G24
	if cU != lb {
		goto du
	}
	if T != a5 {
		goto q
	}
	a6 = 0
	goto r
du:
	lc = m.G25
	if cU != lc {
		goto q
	}
	if T != a5 {
		goto ds
	}
	a6 = 0
	goto r
dt:
	ld = m.G12
	if U == ld {
		goto bc
	}
	le = m.G11
	if U == le {
		goto bc
	}
	lf = m.G5
	if U != lf {
		goto dv
	}
bc:
	lg = m.G12
	cV = base.B2i32(U == lg)
dw:
	fE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fE {
		goto bd
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fF
	if fF != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bd:
	fG = 0
	if fG <= cV {
		a6 = cV
		goto r
	}
	hC = 2949
	hD = fG
	goto aZ
dv:
	lh = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	cV = lh
	goto dw
dr:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lm = m.G23
	if cW == lm {
		goto o
	}
	ln = m.G24
	if cW != ln {
		goto dx
	}
	if d == a7 {
		goto m
	}
	goto o
dx:
	lo = m.G25
	if cW != lo {
		goto o
	}
	if d == a7 {
		goto m
	}
	lp = m.Env.PyUnicode_Equal(m, d, a7)
	a = m.M
	g2 = base.B2i32(lp != 0)
	goto a1
c1:
	lu = m.Env.PyObject_GetItem(m, e, fN)
	a = m.M
	D = lu
	goto c2
al:
	db = 0
	j = I
	r = fO
	s = e
	t = db
	u = g
	v = db
	w = db
	x = h
	y = n
	z = o
	A = p
	B = l
	goto a
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	cX = m.Env.PyObject_GetIter(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cX
	if cX == 0 {
		goto al
	}
	lx = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	fS = *(*int32)(unsafe.Add(a, uint32(lx)+112))
	if fS == 0 {
		goto al
	}
	cY = fS
	goto c6
a6:
	j = b6
	r = 2972
	s = e
	t = E
	u = g
	v = f
	w = J
	x = h
	y = n
	z = o
	A = p
	B = l
	goto a
be:
	j = gW
	r = gX
	s = e
	t = gY
	u = g
	v = f
	w = au
	x = h
	y = n
	z = o
	A = p
	B = l
	goto a
s:
	gW = cb
	gX = 2978
	gY = E
	goto be
dy:
	gW = gU
	gX = gV
	gY = bc
	goto be
dz:
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[52])))
	al = Fn2441(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	if al == 0 {
		cb = b6
		goto s
	}
	l6 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[53])))
	l7 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(l7)+72))
	if gC == 0 {
		goto dA
	}
	l8 = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, al, gB)
	a = m.M
	W = l8
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	if W == 0 {
		cb = b6
		goto s
	}
	gD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gD {
		goto bf
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gE
	if gE != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gF {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gF + 1
dC:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	ma = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[54])))
	aL = m.Env.PyObject_VectorcallMethod(m, mb, b+32, int32(-2147483647), b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	Fn2410(m, f)
	a = m.M
	if aL == b7 {
		cb = b7
		goto s
	}
	mc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	md = m.G22
	if mc == md {
		goto dD
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+88))
	av = me
	b8 = b + 32 | 4
	bb = 0
	b9 = -2147483645
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aL
	bc = Fn2447(m, av, b8, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	Fn2410(m, bb)
	a = m.M
	gK = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gK {
		goto bg
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gL
	if gL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gM {
		goto bh
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gN
	if gN != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bh:
	c9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c9
	if bc == c9 {
		cb = c9
		goto s
	}
	Fn2410(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gO {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gO + 1
dE:
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[45])))
	bd = m.Env.PyObject_VectorcallMethod(m, mg, b+32, int32(-2147483647), ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bd
	Fn2410(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	if bd != 0 {
		goto dF
	}
	gU = ca
	gV = 2980
dG:
	goto dy
bi:
	gs = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < gs {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = gs + 1
dH:
	cv = a9
	jj = a9
	bC = e
	bD = E
	bE = g
	bF = ai
	bG = J
	bH = h
	bI = n
	bJ = o
	bK = p
	bL = l
	goto bR
dI:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	gq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gq {
		goto bj
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = gr
	if gr != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	a9 = lP
	goto bi
ap:
	j = 0
	r = c6
	s = e
	t = E
	u = g
	v = ai
	w = J
	x = h
	y = n
	z = o
	A = p
	B = l
	goto a
p:
	f2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < f2 {
		goto bk
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = f3
	if f3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bk:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c3
	lF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if lF != 0 {
		goto dJ
	}
	a9 = l1
	goto bi
c9:
	c2 = m.T0[cY].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c2
	if c2 != 0 {
		f = c2
		goto db
	}
	f1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f1 == 0 {
		goto p
	}
	lC = m.G27
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = Fn2484(m, f1, lD)
	a = m.M
	if lE == 0 {
		c6 = fO
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
a4:
	*(*int32)(unsafe.Add(a, uint32(c1))) = f0 + 1
	b3 = c1
	goto a5
da:
	if fX <= b2 {
		goto p
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aj+b2<<2+16)))
	fZ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fZ {
		b3 = c0
		goto a5
	}
	f0 = fZ
	c1 = c0
	goto a4
dJ:
	f4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f4
	lG = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[15])))
	ak = Fn2441(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	aI = 2984
	if ak == f4 {
		j = c3
		r = aI
		s = e
		t = E
		u = g
		v = ai
		w = J
		x = h
		y = n
		z = o
		A = p
		B = l
		goto a
	}
	lI = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[55])))
	lJ = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	f6 = *(*int32)(unsafe.Add(a, uint32(lJ)+72))
	if f6 == 0 {
		goto dK
	}
	lK = m.T0[f6].(func(*base.Module, int32, int32) int32)(m, ak, f5)
	a = m.M
	K = lK
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	if K == 0 {
		j = c3
		r = aI
		s = e
		t = E
		u = g
		v = ai
		w = J
		x = h
		y = n
		z = o
		A = p
		B = l
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < f7 {
		goto bl
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = f8
	if f8 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bl:
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c4
	aJ = Fn2914(m, g)
	a = m.M
	if aJ == c4 {
		j = c4
		r = aI
		s = e
		t = E
		u = g
		v = ai
		w = J
		x = h
		y = n
		z = o
		A = p
		B = l
		goto a
	}
	aK = m.Env.PySequence_List(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aK
	if aK != 0 {
		goto dM
	}
	j = aJ
	r = aI
	s = e
	t = E
	u = g
	v = ai
	w = J
	x = h
	y = n
	z = o
	A = p
	B = l
	goto a
dK:
	lL = m.Env.PyObject_GetAttr(m, ak, f5)
	a = m.M
	K = lL
	goto dL
dM:
	f9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < f9 {
		goto bm
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ga
	if ga != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bm:
	lM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	lN = m.G22
	if lM == lN {
		goto dN
	}
	c5 = 0
	a8 = K
	gf = bM
	gg = -2147483648
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c5
	lO = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[56])))
	if as == 0 {
		c6 = aI
		goto ap
	}
	gh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gh {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = gh + 1
dP:
	gi = m.Env.PyObject_Vectorcall(m, a8, gf, gg, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gi
	Fn2410(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	gj = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gj {
		goto bn
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gk
	if gk != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gl {
		goto bo
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gm
	if gm != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bo:
	gn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gn {
		goto bp
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gp
	if gp != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	if gi != 0 {
		goto dI
	}
	c6 = aI
	goto ap
dN:
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < gb {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = gb + 1
dQ:
	gc = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < gc {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = gc + 1
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b5
	gd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gd {
		goto bq
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ge
	if ge != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bq:
	c5 = b4
	a8 = b5
	gf = b + 32
	gg = 1
	goto dO
dd:
	lU = m.Env.PyObject_GetItem(m, f, gu)
	a = m.M
	V = lU
	goto de
df:
	lY = m.Env.PyObject_GetAttr(m, V, gv)
	a = m.M
	at = lY
	goto dg
dh:
	gz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gz {
		goto br
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gA
	if gA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
br:
	Fn2410(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	l3 = m.G5
	if au == l3 {
		J = au
		ai = f
		goto c8
	}
	goto dz
dA:
	l9 = m.Env.PyObject_GetAttr(m, al, gB)
	a = m.M
	W = l9
	goto dB
dD:
	aM = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(W)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gG {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = gG + 1
dS:
	gH = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gH {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gH + 1
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aM
	c7 = 4
	c8 = b + 32
	gI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gI {
		av = aM
		b8 = c8
		bb = ba
		b9 = c7
		goto ao
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gJ
	if gJ != 0 {
		av = aM
		b8 = c8
		bb = ba
		b9 = c7
		goto ao
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	av = aM
	b8 = c8
	bb = ba
	b9 = c7
	goto ao
dF:
	gP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gP {
		goto bs
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = gQ
	if gQ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	gR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gR {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = gR + 1
dU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	da = 0
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[57])))
	be = m.Env.PyObject_VectorcallMethod(m, mi, b+32, int32(-2147483646), da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	Fn2410(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = da
	if be == 0 {
		gU = da
		gV = 2981
		goto dG
	}
	gS = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gS {
		goto bt
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gT
	if gT != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	fV = au
	fW = f
	E = bc
	goto c7
cZ:
	mj = m.G12
	if X == mj {
		goto bu
	}
	mk = m.G11
	if X == mk {
		goto bu
	}
	ml = m.G5
	if X != ml {
		goto dV
	}
bu:
	mm = m.G12
	dc = base.B2i32(X == mm)
dW:
	gZ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gZ {
		goto bv
	}
	g0 = gZ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = g0
	if g0 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bv:
	g1 = 0
	if g1 <= dc {
		g2 = dc
		goto a1
	}
	hC = 2950
	hD = g1
	goto aZ
dV:
	mn = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	dc = mn
	goto dW
bw:
	aw = d
	ax = 2957
	ay = g7
	goto c
bx:
	if g6 != 0 {
		goto ak
	}
	dm = d
	dn = n
	goto ah
n:
	Y = m.Env.PyObject_RichCompare(m, d, bf, int32(2))
	a = m.M
	if Y == 0 {
		g7 = a4
		goto bw
	}
	mv = m.G12
	if Y == mv {
		goto by
	}
	mw = m.G11
	if Y == mw {
		goto by
	}
	mx = m.G5
	if Y != mx {
		goto dX
	}
by:
	my = m.G12
	de = base.B2i32(Y == my)
dY:
	g3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g3 {
		goto bz
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g4
	if g4 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bz:
	g5 = 0
	if de < g5 {
		g7 = g5
		goto bw
	}
	g6 = de
	goto bx
cW:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mr = m.G23
	if dd == mr {
		goto n
	}
	ms = m.G24
	if dd != ms {
		goto dZ
	}
	if d == bf {
		goto ak
	}
	goto n
dZ:
	mt = m.G25
	if dd != mt {
		goto n
	}
	if d == bf {
		goto ak
	}
	mu = m.Env.PyUnicode_Equal(m, d, bf)
	a = m.M
	g6 = base.B2i32(mu != 0)
	goto bx
dX:
	mz = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	de = mz
	goto dY
cY:
	Fn2410(m, n)
	a = m.M
	ha = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ha {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ha + 1
d0:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[45])))
	bh = m.Env.PyObject_VectorcallMethod(m, mD, b+32, int32(-2147483647), cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	Fn2410(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	if bh != 0 {
		goto d1
	}
	dh = 2962
	di = cc
bA:
	dj = 0
	hU = dj
	hV = dh
	hW = di
	hX = dj
	hY = dj
	hZ = d
	h0 = bg
	goto cS
d1:
	hb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hb {
		goto bB
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hc
	if hc != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	hd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hd {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hd + 1
d2:
	he = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < he {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = he + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	cd = 0
	mE = m.G1
	mF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[44])))
	bi = m.Env.PyObject_VectorcallMethod(m, mF, b+32, int32(-2147483644), cd)
	a = m.M
	Fn2410(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cd
	if bi == cd {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	mG = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	hf = 0
	bj = m.Env.PyObject_VectorcallMethod(m, mH, b+32, int32(-2147483646), hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	Fn2410(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hg {
		goto bD
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hh
	if hh != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bD:
	if bj == 0 {
		goto bC
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hi {
		goto bE
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = hj
	if hj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bE:
	dg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dg
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[47])))
	mK = m.Env.PyObject_SetItem(m, c, mJ, bg)
	a = m.M
	if mK < dg {
		goto d4
	}
	dm = d
	dn = bg
	goto ah
bC:
	dh = 2963
	di = cd
	goto bA
d4:
	dh = 2964
	di = dg
	goto bA
cV:
	ho = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ho {
		goto bF
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hp
	if hp != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	hq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hq {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hq + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l0
	hr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hr {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hr + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aH
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	aN = m.Env.PyObject_VectorcallMethod(m, mO, b+32, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	hs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hs {
		goto bG
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ht
	if ht != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
bG:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = hu
	if aN == 0 {
		ce = c
		cf = 2956
		cg = hu
		ch = d
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aN
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bl = m.Env.PyObject_VectorcallMethod(m, mQ, b+32, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bl
	hv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hv {
		goto bH
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hw
	if hw != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bH:
	hx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hx {
		goto bI
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hy
	if hy != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bI:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = hz
	if bl == 0 {
		aw = d
		ax = 2956
		ay = hz
		goto c
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hA {
		dk = d
		goto aj
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hB
	if hB == 0 {
		hN = d
		hO = bl
		goto aX
	}
	dl = d
	goto ai
cT:
	hL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hL {
		dk = aO
		goto aj
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hM
	if hM != 0 {
		dl = aO
		goto ai
	}
	hN = aO
	hO = aP
	goto aX
P:
	m7 = m.Env.PyErr_GivenExceptionMatches(m, i, k)
	a = m.M
	cj = m7
	goto O
az:
	if h5&67108864 == 0 {
		goto P
	}
	dt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if 1 <= dt {
		goto d7
	}
	dz = 0
bJ:
	cj = dz
	goto O
f:
	ib = br
	goto b6
b4:
	ds = i
d8:
	if ds == 0 {
		goto d9
	}
	ia = *(*int32)(unsafe.Add(a, uint32(ds)+128))
	if ia != k {
		ds = ia
		goto d8
	}
	br = h6
	goto f
b5:
	dq = dp + 16
	dr = h7 + -1
ea:
	h8 = *(*int32)(unsafe.Add(a, uint32(dq)))
	h9 = base.B2i32(h8 == k)
	if h8 == k {
		br = h9
		goto f
	}
	if dr != 0 {
		dq = dq + 4
		dr = dr + -1
		goto ea
	}
	br = h9
	goto f
d9:
	m0 = m.G19
	br = base.B2i32(k == m0)
	goto f
d7:
	du = k + 16
	ic = dt
eb:
	m1 = *(*int32)(unsafe.Add(a, uint32(du)))
	if i == m1 {
		goto ec
	}
	id = ic + -1
	if id != 0 {
		du = du + 4
		ic = id
		goto eb
	}
	dv = 0
ed:
	aQ = *(*int32)(unsafe.Add(a, uint32(k+16+dv<<2)))
	m2 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	m3 = *(*int32)(unsafe.Add(a, uint32(m2)+84))
	if -1 < m3 {
		goto g
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+87)))
	if m4&64 == 0 {
		goto g
	}
	ci = 1
	if i == aQ {
		bs = ci
		goto h
	}
	dw = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if dw == 0 {
		goto ee
	}
	ie = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	if ie < 1 {
		goto g
	}
	dx = dw + 16
	ig = ie
ef:
	m5 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if m5 == aQ {
		bs = ci
		goto h
	}
	ih = ig + -1
	if ih == 0 {
		goto g
	}
	dx = dx + 4
	ig = ih
	goto ef
ec:
	dz = 1
	goto bJ
h:
	dz = bs
	goto bJ
eg:
	bs = 0
	goto h
g:
	ij = dv + 1
	if ij != dt {
		dv = ij
		goto ed
	}
	goto eg
ee:
	dy = i
eh:
	if dy == 0 {
		goto ei
	}
	ii = *(*int32)(unsafe.Add(a, uint32(dy)+128))
	if ii != aQ {
		dy = ii
		goto eh
	}
	bs = ci
	goto h
ei:
	m6 = m.G19
	if aQ == m6 {
		bs = ci
		goto h
	}
	goto g
b7:
	it = m.G1
	Fn2460(m, it+67306, 2928, it+2690)
	a = m.M
	Fn2770(m, ao, b+80, b+84, b+92)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(b)+84))
	iu = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iu {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = iu + 1
ej:
	iv = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[6])))
	dB = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[58])))
	nb = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, na, dB, nb)
	a = m.M
	if bt == 0 {
		goto ek
	}
	iw = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < iw {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = iw + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	bu = bt
em:
	iz = 0
	Fn2495(m, bu, iz, iz, aR)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < iA {
		goto t
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = iB
	if iB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
t:
	bv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iC = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(iC)))
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(iC))) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	if ab == cl {
		goto en
	}
	nf = m.G5
	if ab != nf {
		goto eo
	}
en:
	if ab == 0 {
		goto aq
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iD {
		goto aq
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iE
	if iE != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aq:
	iH = 0
	bx = iH
	by = iH
	iI = cl
ep:
	Fn2770(m, bv, b+72, b+68, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	iJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iJ {
		goto bK
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iK
	if iK != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bK:
	iL = *(*int32)(unsafe.Add(a, uint32(bv)+92))
	cm = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iI
	if cm == 0 {
		goto ar
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iM {
		goto ar
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = iN
	if iN != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ar:
	if by == 0 {
		goto as
	}
	iO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < iO {
		goto as
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iP
	if iP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
as:
	if bx == 0 {
		goto at
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iQ {
		goto at
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = iR
	if iR != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
at:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	co = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if co == 0 {
		goto bL
	}
	ng = *(*int32)(unsafe.Add(a, uint32(co)+20))
	if ng == aS {
		goto bL
	}
	nh = m.Env.PyException_SetTraceback(m, co, aS)
	a = m.M
bL:
	cp = *(*int32)(unsafe.Add(a, uint32(bv)+88))
	*(*int32)(unsafe.Add(a, uint32(bv)+88)) = co
	if cp == 0 {
		goto au
	}
	iS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iS {
		goto au
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iT
	if iT != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
au:
	if cn == 0 {
		goto av
	}
	iU = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iU {
		goto av
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iV
	if iV != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
av:
	if aS == 0 {
		goto aw
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iW {
		goto aw
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = iX
	if iX != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aw:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iY
	iZ = b + 64
	i0 = 2933
	goto aD
ek:
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto eq
	}
	nc = m.G17
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, ix, nd)
	a = m.M
	if ne == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eq:
	iy = Fn2463(m, dB)
	a = m.M
	if iy == 0 {
		goto t
	}
	bu = iy
	goto em
eo:
	dC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iF {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = iF + 1
er:
	bw = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if bw != 0 {
		goto es
	}
	dD = 0
bM:
	bx = dD
	by = dC
	iI = ab
	goto ep
es:
	iG = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iG {
		dD = bw
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = iG + 1
	dD = bw
	goto bM
}
func Fn5024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, aO, b, aP, J, K, ac, aQ, aR, k, v, aS, aT, aU, w, ad int32
	var g, aV, ae, aW, af, aX, x, aY, aZ, a0, ag, ah, a1, s, y, ai int32
	var aj, a2, a3, z, a4, A, a5, a6, L, a7, a8, c, l, N, O, P int32
	var a9, ak, al, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, B, Q int32
	var bl, C, R, am, d, an, bm, S, bn, t, ao, ap, bo, bp, bq, aq int32
	var e, T, br, ar, as, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var D, at, bD, E, U, au, h, bE, av, bF, aw, bG, bH, f, V, bI int32
	var ax, ay, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, F, bU, W int32
	var G, az, i, bV, bW, aA, aB, bX, bY, bZ, X, Y, Z, aa, aC, H int32
	var aD, aE, aF, aG, aH, aI, aJ, n, o, p, q, r, aK, j, I, aL int32
	var aM, aN, u int32
	var b0 int64
	_, _ = aU, a0
	ab = 0
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aP = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == ab {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 81238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 104795
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, x+104387, b)
	a = m.M
a:
	aN = m.G1
	Fn4974(m, aN+80903, 94, aN+960)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
k:
	y = 0
	if s != 0 {
		goto z
	}
	N = 95
l:
	O = 0
	n = O
	o = O
	p = O
	q = y
	r = N
b:
	Fn4954(m, q)
	a = m.M
	Fn4954(m, n)
	a = m.M
	Fn4954(m, o)
	a = m.M
	Fn4954(m, p)
	a = m.M
	aK = m.G1
	Fn4974(m, aK+80903, r, aK+960)
	a = m.M
	j = 0
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		u = j
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		u = j
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aM
	if aM != 0 {
		u = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = j
	goto c
A:
	a1 = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	s = a1
	goto k
B:
	if k == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
e:
	aV = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[60])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if af == 0 {
		goto A
	}
	aX = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	s = aX
	goto k
i:
	if l2 != 1 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ad + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	g = w
	goto e
j:
	aQ = m.G1
	aR = Fn5019(m, l3, l1+l2<<2, b+64, b+60, l2, J, aQ+81238)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR < 0 {
		goto B
	}
	if l2 != 0 {
		g = k
		goto e
	}
	if k != 0 {
		g = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 81238
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 104795
	aS = m.G13
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+104387, b+32)
	a = m.M
	goto a
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto j
E:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G25
	if P != a9 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak <= 1073741823 {
		goto G
	}
	d = c
f:
	an = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[63])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[64])))
	bn = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bm, S, bn)
	a = m.M
	if t == 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		e = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	e = t
m:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G25
	if T != br {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar <= 1073741823 {
		goto J
	}
	h = e
g:
	bE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[60])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aw == 0 {
		goto K
	}
	bG = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, g, av)
	a = m.M
	f = bG
L:
	if f != 0 {
		goto M
	}
	n = d
	o = h
	p = 0
	q = y
	r = l
	goto b
z:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a2 = m.G5
	a3 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[61])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if s != a2 {
		goto N
	}
	if A == 0 {
		goto O
	}
	a5 = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	L = a5
P:
	if L != 0 {
		j = L
		goto d
	}
	N = 96
	goto l
N:
	if A == 0 {
		goto Q
	}
	a7 = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	c = a7
R:
	l = 98
	if c != 0 {
		goto E
	}
	N = l
	goto l
O:
	a6 = m.Env.PyObject_GetAttr(m, g, z)
	a = m.M
	L = a6
	goto P
Q:
	a8 = m.Env.PyObject_GetAttr(m, g, z)
	a = m.M
	c = a8
	goto R
o:
	if 1073741823 < R {
		d = C
		goto f
	}
	am = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		d = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = C
	goto f
F:
	ba = m.G24
	if P != ba {
		goto S
	}
	bb = m.G24
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = bd
p:
	if B != 0 {
		goto T
	}
	Q = 0
	n = Q
	o = Q
	p = Q
	q = c
	r = l
	goto b
G:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	C = c
	R = al
	goto o
S:
	be = m.G23
	if P == be {
		bf = m.G23
		bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
		bh = m.T0[bg].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		B = bh
		goto p
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[62])))
	bk = m.Env.PyObject_Format(m, c, bj)
	a = m.M
	B = bk
	goto p
T:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	C = B
	R = bl
	goto o
q:
	aJ = 0
	n = d
	o = aJ
	p = aJ
	q = y
	r = l
	goto b
H:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto U
	}
	bo = m.G17
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ap, bp)
	a = m.M
	if bq == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aq = Fn4976(m, S)
	a = m.M
	if aq == 0 {
		goto q
	}
	e = aq
	goto m
r:
	if 1073741823 < U {
		h = E
		goto g
	}
	au = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		h = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = E
	goto g
I:
	bs = m.G24
	if T != bs {
		goto V
	}
	bt = m.G24
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = bv
s:
	if D != 0 {
		goto W
	}
	at = 0
	n = d
	o = at
	p = at
	q = e
	r = l
	goto b
J:
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	E = e
	U = as
	goto r
V:
	bw = m.G23
	if T == bw {
		bx = m.G23
		by = *(*int32)(unsafe.Add(a, uint32(bx)+44))
		bz = m.T0[by].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		D = bz
		goto s
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[62])))
	bC = m.Env.PyObject_Format(m, e, bB)
	a = m.M
	D = bC
	goto s
W:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	E = D
	U = bD
	goto r
K:
	bH = m.Env.PyObject_GetAttr(m, g, av)
	a = m.M
	f = bH
	goto L
M:
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = m.G25
	if V != bI {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if ax <= 1073741823 {
		goto Y
	}
	i = f
h:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	aB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = 25
	Y = 31
	Z = 2
	aa = 7
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	H = Fn4965(m, b+64, 4, bX+bY+bZ+32, aB<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aB)>>(uint(Z)%32))&aa|(aA<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aA)>>(uint(Z)%32))&aa)|(aC<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aC)>>(uint(Z)%32))&aa))
	a = m.M
	if H == 0 {
		n = d
		o = h
		p = i
		q = y
		r = l
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		j = H
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		j = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = H
	goto d
v:
	if 1073741823 < W {
		i = G
		goto h
	}
	az = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		i = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = G
	goto h
X:
	bJ = m.G24
	if V != bJ {
		goto Z
	}
	bK = m.G24
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+44))
	bM = m.T0[bL].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	F = bM
w:
	if F != 0 {
		goto aa
	}
	n = d
	o = h
	p = 0
	q = f
	r = l
	goto b
Y:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	W = ay
	G = f
	goto v
Z:
	bN = m.G23
	if V == bN {
		bO = m.G23
		bP = *(*int32)(unsafe.Add(a, uint32(bO)+44))
		bQ = m.T0[bP].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		F = bQ
		goto w
	}
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[62])))
	bT = m.Env.PyObject_Format(m, f, bS)
	a = m.M
	F = bT
	goto w
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	W = bU
	G = F
	goto v
}
func Fn5697(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var m3, b, gk, dM, gl, m4, gm, gn, cy, m5, eA, m6, gp, gq, gr, gs int32
	var gt, f, gu, gv, m7, m8, gw, eB, gx, m9, eC, na, cK, gy, gz, nb int32
	var nc, nd, gA, J, gB, ne, nf, gC, ng, nh, ni, cz, eD, nj, nk, eE int32
	var eF, gD, gE, gF, gG, cL, gH, gI, cA, p, gJ, gK, gL, gM, gN, gO int32
	var gP, nl, gQ, eG, nm, gR, nn, no, dN, bb, k, A, gS, np, gT, eH int32
	var nq, gU, nr, ns, bP, gV, gW, gX, gY, nt, gZ, eI, nu, g0, nv, nw int32
	var K, g1, g2, g3, g4, nx, ny, nz, nA, ag, g5, g6, nB, g7, eJ, nC int32
	var g8, nD, nE, bQ, g9, ha, hb, hc, hd, he, hf, hg, cB, nF, hh, eK int32
	var nG, hi, nH, nI, L, hj, hk, hl, hm, nJ, nK, nL, nM, bc, hn, ho int32
	var hp, nN, nO, nP, cC, hq, hr, d, e, t, hs, dO, ht, nQ, nR, nS int32
	var hu, hv, nT, nU, nV, hw, hx, nW, nX, nY, eL, cM, nZ, n0, n1, n2 int32
	var eM, cN, ah, hy, hz, n3, n4, n5, hA, hB, n6, n7, n8, eN, cO, n9 int32
	var oa, ob, oc, g, cP, hC, od, eO, oe, cQ, hD, hE, of, og, oh, hF int32
	var ai, oi, hG, oj, hH, ok, ol, aj, ak, hI, hJ, om, on, eP, eQ, hK int32
	var hL, hM, hN, cR, cD, hO, hP, oo, o, hQ, hR, hS, hT, dP, hU, op int32
	var eR, oq, cS, hV, hW, or, os, ot, hX, B, hY, ou, eS, ov, cT, hZ int32
	var h0, ow, ox, oy, h1, al, oz, h2, oA, h3, oB, oC, bd, bR, h4, h5 int32
	var h6, h7, cU, h8, oD, oE, cV, h9, ia, ib, ic, oF, oG, eT, eU, id int32
	var ie, ig, ih, cE, ii, cW, ij, c, ik, il, im, in, io, ip, iq, ir int32
	var is, it, oH, iu, oI, u, iv, oJ, oK, oL, oM, iw, ix, cX, iy, iz int32
	var iA, C, iB, iC, iD, oN, oO, oP, iE, iF, oQ, oR, oS, iG, iH, oT int32
	var oU, oV, eV, cY, oW, oX, oY, oZ, N, iI, o0, o1, eW, eX, iJ, o2 int32
	var iK, o3, cZ, o4, o5, be, o6, iL, o7, iM, o8, o9, am, cF, iN, iO int32
	var pa, pb, eY, eZ, iP, iQ, iR, iS, c0, e0, iT, iU, pc, iV, iW, iX int32
	var iY, iZ, v, i, i0, i1, pd, i2, pe, w, i3, pf, pg, ph, pi, i4 int32
	var i5, dQ, i6, i7, i8, O, i9, ja, pj, pk, pl, jb, jc, pm, pn, po int32
	var jd, je, pp, pq, pr, e1, c1, ps, pt, pu, pv, P, jf, pw, px, e2 int32
	var jg, py, jh, pz, c2, pA, pB, bf, pC, ji, pD, jj, pE, pF, an, jk int32
	var jl, pG, pH, e3, e4, jm, jn, jo, jp, e5, c3, jq, jr, pI, js, jt int32
	var ju, jv, jw, c4, j, pJ, jx, pK, jy, pL, pM, bS, jz, pN, pO, D int32
	var dR, jA, jB, jC, pP, pQ, jD, jE, jF, dS, pR, jG, jH, jI, e6, pS int32
	var e7, dT, dU, dV, jJ, q, dW, c5, dX, jK, E, l, ao, ap, pT, pU int32
	var jL, pV, e8, jM, e9, jN, jO, fa, fb, jP, jQ, pW, pX, pY, jR, jS int32
	var jT, pZ, jU, p0, jV, p1, p2, bT, jW, p3, p4, F, jX, jY, jZ, p5 int32
	var p6, j0, j1, j2, dY, j3, p7, j4, j5, j6, p8, fc, dZ, d0, d1, j7 int32
	var d2, n, c6, r, G, aq, h, p9, qa, j8, qb, fd, j9, fe, ka, kb int32
	var ff, fg, kc, kd, qc, qd, qe, ke, kf, kg, qf, qg, c7, c8, kh, ki int32
	var fh, fi, kj, kk, bU, d3, c9, d4, Q, kl, km, qh, qi, bg, qj, kn int32
	var qk, ko, ql, qm, ar, kp, kq, kr, qn, qo, fj, fk, ks, kt, ku, kv int32
	var fl, da, kw, kx, R, ky, kz, qp, qq, qr, qs, kA, kB, kC, kD, qt int32
	var d5, kE, kF, bV, kG, d6, x, z, kH, qu, qv, qw, kI, qx, qy, qz int32
	var kJ, qA, qB, qC, kK, qD, qE, qF, db, fm, qG, qH, qI, qJ, s, qK int32
	var qL, fn, d7, d8, d9, ea, eb, ec, kL, kM, kN, qM, fo, kO, qN, kP int32
	var qO, dc, qP, qQ, bh, kQ, qR, kR, qS, kS, qT, qU, as, kT, kU, kV int32
	var qV, qW, fp, fq, kW, kX, kY, kZ, dd, fr, k0, k1, qX, ed, k2, k3 int32
	var k4, k5, k6, k7, k8, k9, la, lb, ee, H, I, lc, ld, qY, qZ, q0 int32
	var le, lf, q1, q2, q3, lg, lh, q4, q5, q6, li, lj, q7, q8, q9, fs int32
	var de, ra, rb, rc, rd, y, lk, re, rf, ft, ll, rg, fu, lm, rh, ln int32
	var ri, df, rj, rk, bi, rl, lo, rm, lp, rn, ro, at, lq, lr, rp, rq int32
	var fv, fw, ls, lt, lu, lv, fx, dg, lw, lx, rr, ef, ly, lz, lA, lB int32
	var lC, lD, lE, lF, lG, lH, lI, dh, lJ, lK, lL, lM, lN, lO, lP, lQ int32
	var eg, lR, lS, lT, lU, fy, lV, lW, fz, eh, ei, lX, lY, ej, lZ, fA int32
	var fB, fC, cG, fD, di, l2, cH, fE, au, bj, bk, bl, bm, bn, ek, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, fN, fO, bW, fP, fQ, fR, fS, fT, fU int32
	var fV, fW, fX, fY, fZ, f0, l3, l4, l5, l6, l7, l8, l9, ma, mb, bX int32
	var f1, f2, f3, f4, mc, md, me, mf, mg, cI, S, T, U, V, W, X int32
	var Y, Z, aa, ab, ac, ad, ae, af, mh, mi, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu int32
	var mv, mw, mx, my, mz, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, f5, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, mA, mB, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, mC int32
	var mD, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, mE int32
	var mF, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, dJ, dK int32
	var dL, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, mG int32
	var f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, el, em, en int32
	var eo, ep, eq, er, es, et, eu, ev, ew, ex, mH, mI, ey, ez, cJ, cp int32
	var cq, cr, cs, ct, cu, cv, cw, cx, mJ, mK, mL, mM, mN, mO, mP, mQ int32
	var mR, mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2 int32
	var gj int64
	_ = m5
	m3 = m.G0
	b = m3 - 16
	m.G0 = b
	gk = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[66])))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[67])))
	if gl < 1 {
		goto W
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(dM)+16))
	if m4 != 24 {
		goto W
	}
	gm = m.G1
	gn = gl + -1
	*(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[67]))) = gn
	cy = *(*int32)(unsafe.Add(a, uint32(gm+838996+gn<<2)+uint32(_consts[68])))
	gj = 0
	*(*int64)(unsafe.Add(a, uint32(cy)+16)) = gj
	*(*int64)(unsafe.Add(a, uint32(cy)+8)) = gj
	*(*int64)(unsafe.Add(a, uint32(cy))) = gj
	m5 = m.Env.PyObject_Init(m, cy, dM)
	a = m.M
	m.Env.PyObject_GC_Track(m, cy)
	a = m.M
	f = cy
bp:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l0
	gu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < gu {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = gu + 1
bq:
	gv = 0
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[69])))
	gw = m.Env.PySequence_Contains(m, l1, m8)
	a = m.M
	if gv <= gw {
		goto br
	}
	dJ = f
	dK = gv
	dL = 468
k:
	aX = 0
	aY = b
	aZ = dJ
	a0 = aX
	a1 = aX
	a2 = dK
	a3 = dL
	a4 = aX
	a5 = aX
	a6 = aX
	a7 = aX
	a8 = aX
	a9 = aX
	ba = aX
a:
	mG = m.G1
	Fn5516(m, mG+33708, a3, mG+2659)
	a = m.M
	f6 = 0
	f7 = aY
	f8 = aZ
	f9 = a0
	ga = a1
	gb = a2
	gc = a4
	gd = a5
	ge = a6
	gf = a7
	gg = a8
	gh = a9
	gi = ba
bs:
	if f9 == 0 {
		ey = f6
		ez = f7
		cJ = f8
		cp = ga
		cq = gb
		cr = gc
		cs = gd
		ct = ge
		cu = gf
		cv = gg
		cw = gh
		cx = gi
		goto q
	}
	el = f6
	em = f7
	en = f8
	eo = f9
	ep = ga
	eq = gb
	er = gc
	es = gd
	et = ge
	eu = gf
	ev = gg
	ew = gh
	ex = gi
bt:
	mH = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < mH {
		ey = el
		ez = em
		cJ = en
		cp = ep
		cq = eq
		cr = er
		cs = es
		ct = et
		cu = eu
		cv = ev
		cw = ew
		cx = ex
		goto q
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = mI
	if mI != 0 {
		ey = el
		ez = em
		cJ = en
		cp = ep
		cq = eq
		cr = er
		cs = es
		ct = et
		cu = eu
		cv = ev
		cw = ew
		cx = ex
		goto q
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
	ey = el
	ez = em
	cJ = en
	cp = ep
	cq = eq
	cr = er
	cs = es
	ct = et
	cu = eu
	cv = ev
	cw = ew
	cx = ex
q:
	if cp == 0 {
		goto r
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < mJ {
		goto r
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = mK
	if mK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
r:
	if cs == 0 {
		goto s
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mL {
		goto s
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = mM
	if mM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
s:
	if ct == 0 {
		goto t
	}
	mN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < mN {
		goto t
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = mO
	if mO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
t:
	if cx == 0 {
		goto u
	}
	mP = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < mP {
		goto u
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = mQ
	if mQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
u:
	if cw == 0 {
		goto v
	}
	mR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < mR {
		goto v
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = mS
	if mS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
v:
	if cv == 0 {
		goto w
	}
	mT = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < mT {
		goto w
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = mU
	if mU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
w:
	if cu == 0 {
		goto x
	}
	mV = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < mV {
		goto x
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = mW
	if mW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
x:
	if cr == 0 {
		goto y
	}
	mX = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mX {
		goto y
	}
	mY = mX + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mY
	if mY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
y:
	if cq == 0 {
		goto z
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mZ {
		goto z
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = m0
	if m0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
z:
	m1 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < m1 {
		goto X
	}
	m2 = m1 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = m2
	if m2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
X:
	m.G0 = ez + 16
	return ey
W:
	eA = 0
	m6 = *(*int32)(unsafe.Add(a, uint32(dM)+152))
	gp = m.T0[m6].(func(*base.Module, int32, int32) int32)(m, dM, eA)
	a = m.M
	if gp != 0 {
		f = gp
		goto bp
	}
	gq = 452
	gr = m.G5
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < gs {
		dJ = gr
		dK = eA
		dL = gq
		goto k
	}
	gt = m.G5
	*(*int32)(unsafe.Add(a, uint32(gt))) = gs + 1
	dJ = gt
	dK = eA
	dL = gq
	goto k
br:
	eB = 0
	if gw != 1 {
		d = eB
		e = eB
		goto A
	}
	gx = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[70])))
	eC = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[71])))
	na = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, m9, eC, na)
	a = m.M
	if cK == 0 {
		goto bu
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < gy {
		J = cK
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = gy + 1
	J = cK
Y:
	gB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ne = m.G10
	nf = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[69])))
	if gB == ne {
		goto bv
	}
	ng = m.G38
	if gB != ng {
		goto bw
	}
bv:
	nh = Fn5674(m, l1, gC)
	a = m.M
	cz = nh
bx:
	if cz != 0 {
		goto by
	}
	eD = 0
	bj = J
	bk = eD
	bl = eD
	bm = 469
	bn = eD
d:
	ek = 0
	fF = bj
	fG = bk
	fH = bl
	fI = bm
	fJ = bn
	fK = ek
	fL = ek
	fM = ek
	fN = ek
Z:
	fO = 0
	fP = fF
	fQ = fG
	fR = fH
	fS = fI
	fT = fO
	fU = fJ
	fV = fO
	fW = fK
	fX = fO
	fY = fL
	fZ = fM
	f0 = fN
aa:
	dw = fP
	dx = fQ
	dy = fR
	dz = fS
	dA = fT
	dB = fU
	dC = fV
	dD = fW
	dE = fX
	dF = fY
	dG = fZ
	dH = 0
	dI = f0
ab:
	mj = *(*int32)(unsafe.Add(a, uint32(dw)))
	if mj <= 1073741823 {
		goto bz
	}
	bo = dx
	bp = dy
	bq = 0
	br = dz
	bs = dA
	bt = dB
	bu = dC
	bv = dD
	bw = dE
	bx = dF
	by = dG
	bz = dH
	bA = dI
e:
	f5 = 0
	if bu == f5 {
		bY = f5
		bZ = bo
		b0 = bp
		b1 = bq
		b2 = br
		b3 = bs
		b4 = bt
		b5 = bv
		b6 = bw
		b7 = bx
		b8 = by
		b9 = bz
		ca = bA
		goto g
	}
	bB = f5
	bC = bo
	bD = bp
	bE = bq
	bF = br
	bG = bs
	bH = bt
	bI = bu
	bJ = bv
	bK = bw
	bL = bx
	bM = by
	bN = bz
	bO = bA
h:
	mA = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < mA {
		bY = bB
		bZ = bC
		b0 = bD
		b1 = bE
		b2 = bF
		b3 = bG
		b4 = bH
		b5 = bJ
		b6 = bK
		b7 = bL
		b8 = bM
		b9 = bN
		ca = bO
		goto g
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = mB
	if mB != 0 {
		bY = bB
		bZ = bC
		b0 = bD
		b1 = bE
		b2 = bF
		b3 = bG
		b4 = bH
		b5 = bJ
		b6 = bK
		b7 = bL
		b8 = bM
		b9 = bN
		ca = bO
		goto g
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
	bY = bB
	bZ = bC
	b0 = bD
	b1 = bE
	b2 = bF
	b3 = bG
	b4 = bH
	b5 = bJ
	b6 = bK
	b7 = bL
	b8 = bM
	b9 = bN
	ca = bO
g:
	if b9 == 0 {
		cb = bY
		cc = b
		cd = f
		ce = bZ
		cf = b0
		cg = b1
		ch = b2
		ci = b3
		cj = b4
		ck = b5
		cl = b6
		cm = b7
		cn = b8
		co = ca
		goto B
	}
	av = bY
	aw = b
	ax = f
	ay = bZ
	az = b0
	aA = b1
	aB = b2
	aC = b3
	aD = b4
	aE = b5
	aF = b6
	aG = b7
	aH = b8
	aI = b9
	aJ = ca
f:
	mC = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mC {
		cb = av
		cc = aw
		cd = ax
		ce = ay
		cf = az
		cg = aA
		ch = aB
		ci = aC
		cj = aD
		ck = aE
		cl = aF
		cm = aG
		cn = aH
		co = aJ
		goto B
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mD
	if mD != 0 {
		cb = av
		cc = aw
		cd = ax
		ce = ay
		cf = az
		cg = aA
		ch = aB
		ci = aC
		cj = aD
		ck = aE
		cl = aF
		cm = aG
		cn = aH
		co = aJ
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	cb = av
	cc = aw
	cd = ax
	ce = ay
	cf = az
	cg = aA
	ch = aB
	ci = aC
	cj = aD
	ck = aE
	cl = aF
	cm = aG
	cn = aH
	co = aJ
B:
	if cb == 0 {
		aK = cc
		aL = cd
		aM = ce
		aN = cf
		aO = cg
		aP = ch
		aQ = ci
		aR = cj
		aS = ck
		aT = cl
		aU = cm
		aV = cn
		aW = co
		goto b
	}
	mE = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < mE {
		aK = cc
		aL = cd
		aM = ce
		aN = cf
		aO = cg
		aP = ch
		aQ = ci
		aR = cj
		aS = ck
		aT = cl
		aU = cm
		aV = cn
		aW = co
		goto b
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = mF
	if mF != 0 {
		aK = cc
		aL = cd
		aM = ce
		aN = cf
		aO = cg
		aP = ch
		aQ = ci
		aR = cj
		aS = ck
		aT = cl
		aU = cm
		aV = cn
		aW = co
		goto b
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	aK = cc
	aL = cd
	aM = ce
	aN = cf
	aO = cg
	aP = ch
	aQ = ci
	aR = cj
	aS = ck
	aT = cl
	aU = cm
	aV = cn
	aW = co
b:
	aY = aK
	aZ = aL
	a0 = aM
	a1 = aN
	a2 = aO
	a3 = aP
	a4 = aQ
	a5 = aR
	a6 = aS
	a7 = aT
	a8 = aU
	a9 = aW
	ba = aV
	goto a
ac:
	dJ = f
	dK = 0
	dL = 469
	goto k
ad:
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
	bo = mn
	bp = mo
	bq = mp
	br = mq
	bs = mr
	bt = ms
	bu = mt
	bv = mu
	bw = mv
	bx = mw
	by = mx
	bz = my
	bA = mz
	goto e
bz:
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = mk
	ml = 0
	if mk != 0 {
		bo = dx
		bp = dy
		bq = ml
		br = dz
		bs = dA
		bt = dB
		bu = dC
		bv = dD
		bw = dE
		bx = dF
		by = dG
		bz = dH
		bA = dI
		goto e
	}
	mm = dw
	mn = dx
	mo = dy
	mp = ml
	mq = dz
	mr = dA
	ms = dB
	mt = dC
	mu = dD
	mv = dE
	mw = dF
	mx = dG
	my = dH
	mz = dI
	goto ad
bA:
	bo = dk
	bp = dl
	bq = 0
	br = dm
	bs = du
	bt = dn
	bu = do
	bv = dp
	bw = dv
	bx = dq
	by = ds
	bz = dt
	bA = dr
	goto e
l:
	if dj == 0 {
		goto bA
	}
	dw = dj
	dx = dk
	dy = dl
	dz = dm
	dA = du
	dB = dn
	dC = do
	dD = dp
	dE = dv
	dF = dq
	dG = ds
	dH = dt
	dI = dr
	goto ab
c:
	mh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < mh {
		dj = S
		dk = T
		dl = U
		dm = V
		dn = W
		do = X
		dp = Y
		dq = aa
		dr = ab
		ds = ac
		dt = ad
		du = ae
		dv = af
		goto l
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = mi
	if mi != 0 {
		dj = S
		dk = T
		dl = U
		dm = V
		dn = W
		do = X
		dp = Y
		dq = aa
		dr = ab
		ds = ac
		dt = ad
		du = ae
		dv = af
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	dj = S
	dk = T
	dl = U
	dm = V
	dn = W
	do = X
	dp = Y
	dq = aa
	dr = ab
	ds = ac
	dt = ad
	du = ae
	dv = af
	goto l
ae:
	cI = 0
	aY = b
	aZ = f
	a0 = mc
	a1 = md
	a2 = me
	a3 = mf
	a4 = mg
	a5 = cI
	a6 = cI
	a7 = cI
	a8 = cI
	a9 = cI
	ba = cI
	goto a
C:
	mc = f1
	md = f2
	me = f3
	mf = f4
	mg = 0
	goto ae
af:
	f1 = p
	f2 = k
	f3 = 0
	f4 = 471
	goto C
ag:
	bX = 0
	S = l7
	T = p
	U = k
	V = l8
	W = bX
	X = l9
	Y = bX
	Z = ma
	aa = bX
	ab = bX
	ac = bX
	ad = mb
	ae = bX
	af = bX
	goto c
ah:
	l7 = l3
	l8 = l4
	l9 = 0
	ma = l5
	mb = l6
	goto ag
D:
	bW = 0
	el = cB
	em = b
	en = f
	eo = p
	ep = k
	eq = bW
	er = bW
	es = 0
	et = bW
	eu = bW
	ev = bW
	ew = bW
	ex = bW
	goto bt
A:
	t = m.Env.PyDict_New(m)
	a = m.M
	if t != 0 {
		goto bB
	}
	mc = d
	md = e
	me = 0
	mf = 474
	mg = eB
	goto ae
bu:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto bC
	}
	nb = m.G17
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_GivenExceptionMatches(m, gz, nc)
	a = m.M
	if nd == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bC:
	gA = Fn5519(m, eC)
	a = m.M
	if gA == 0 {
		goto ac
	}
	J = gA
	goto Y
bw:
	ni = m.Env.PyObject_GetItem(m, l1, gC)
	a = m.M
	cz = ni
	goto bx
by:
	nj = *(*int32)(unsafe.Add(a, uint32(J)+4))
	nk = m.G22
	if nj == nk {
		goto bD
	}
	cL = J
	gH = b + 8
	gI = -2147483647
	cA = 0
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cA
	p = Fn5509(m, cL, gH, gI)
	a = m.M
	if cA == 0 {
		goto E
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gJ {
		goto E
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gK
	if gK != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
E:
	gL = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < gL {
		goto ai
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = gM
	if gM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
ai:
	gN = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < gN {
		goto aj
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = gO
	if gO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aj:
	gP = 0
	if p != 0 {
		goto bF
	}
	dJ = f
	dK = gP
	dL = 469
	goto k
bD:
	eE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gD = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < gD {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = gD + 1
bG:
	gE = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < gE {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = gE + 1
bH:
	gF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gF {
		goto ak
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gG
	if gG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	cL = eE
	gH = b + 4
	gI = 2
	cA = eF
	goto bE
bF:
	nl = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[72])))
	eG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	nm = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(nm)+72))
	if gR == 0 {
		goto bI
	}
	nn = m.T0[gR].(func(*base.Module, int32, int32) int32)(m, eG, gQ)
	a = m.M
	dN = nn
bJ:
	if dN != 0 {
		goto bK
	}
	bb = 0
	aY = b
	aZ = f
	a0 = p
	a1 = bb
	a2 = gP
	a3 = 470
	a4 = bb
	a5 = bb
	a6 = bb
	a7 = bb
	a8 = bb
	a9 = bb
	ba = bb
	goto a
bI:
	no = m.Env.PyObject_GetAttr(m, eG, gQ)
	a = m.M
	dN = no
	goto bJ
bK:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if k == 0 {
		A = 0
		S = A
		T = p
		U = A
		V = 470
		W = A
		X = A
		Y = A
		Z = dN
		aa = A
		ab = A
		ac = A
		ad = A
		ae = A
		af = A
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gS {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = gS + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = dN
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = p
	np = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[73])))
	eH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	nq = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if gU == 0 {
		goto bM
	}
	nr = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, eH, gT)
	a = m.M
	bP = nr
bN:
	if bP == 0 {
		goto af
	}
	gV = 0
	gW = m.Env.PySequence_Contains(m, bP, k)
	a = m.M
	if gV <= gW {
		goto bO
	}
	bj = bP
	bk = p
	bl = k
	bm = 471
	bn = gV
	goto d
bM:
	ns = m.Env.PyObject_GetAttr(m, eH, gT)
	a = m.M
	bP = ns
	goto bN
bO:
	gX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < gX {
		goto al
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = gY
	if gY != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
al:
	if gW != 1 {
		d = p
		e = k
		goto A
	}
	nt = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[73])))
	eI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	nu = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	g0 = *(*int32)(unsafe.Add(a, uint32(nu)+72))
	if g0 == 0 {
		goto bP
	}
	nv = m.T0[g0].(func(*base.Module, int32, int32) int32)(m, eI, gZ)
	a = m.M
	K = nv
bQ:
	if K == 0 {
		goto af
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)+52))
	g3 = *(*int32)(unsafe.Add(a, uint32(g1)+56))
	if g3 == 0 {
		goto am
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	if g4 == 0 {
		goto am
	}
	nx = m.T0[g4].(func(*base.Module, int32, int32) int32)(m, K, k)
	a = m.M
	ag = nx
an:
	if ag != 0 {
		goto bR
	}
	bj = K
	bk = p
	bl = k
	bm = 471
	bn = 0
	goto d
bP:
	nw = m.Env.PyObject_GetAttr(m, eI, gZ)
	a = m.M
	K = nw
	goto bQ
am:
	if g2 == 0 {
		goto bS
	}
	ny = *(*int32)(unsafe.Add(a, uint32(g2)+12))
	if ny != 0 {
		nz = Fn5520(m, K, k)
		a = m.M
		ag = nz
		goto an
	}
bS:
	nA = Fn5521(m, K, k)
	a = m.M
	ag = nA
	goto an
bR:
	g5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < g5 {
		goto ao
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = g6
	if g6 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ao:
	nB = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[74])))
	eJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	nC = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	g8 = *(*int32)(unsafe.Add(a, uint32(nC)+72))
	if g8 == 0 {
		goto bT
	}
	nD = m.T0[g8].(func(*base.Module, int32, int32) int32)(m, eJ, g7)
	a = m.M
	bQ = nD
bU:
	g9 = 471
	ha = 0
	if bQ != 0 {
		goto bV
	}
	hb = 0
	l7 = hb
	l8 = g9
	l9 = hb
	ma = ag
	mb = ha
	goto ag
bT:
	nE = m.Env.PyObject_GetAttr(m, eJ, g7)
	a = m.M
	bQ = nE
	goto bU
bV:
	hc = m.Env.PySequence_Contains(m, bQ, ag)
	a = m.M
	if hc < 0 {
		l3 = bQ
		l4 = g9
		l5 = ag
		l6 = ha
		goto ah
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hd {
		goto ap
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = he
	if he != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ap:
	hf = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hf {
		goto aq
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hg
	if hg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aq:
	if hc != 1 {
		d = p
		e = k
		goto A
	}
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		f1 = p
		f2 = k
		f3 = 0
		f4 = 472
		goto C
	}
	nF = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[75])))
	eK = *(*int32)(unsafe.Add(a, uint32(f)+20))
	nG = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if hi == 0 {
		goto bW
	}
	nH = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, eK, hh)
	a = m.M
	L = nH
bX:
	if L != 0 {
		goto bY
	}
	bj = cB
	bk = p
	bl = k
	bm = 472
	bn = 0
	goto d
bW:
	nI = m.Env.PyObject_GetAttr(m, eK, hh)
	a = m.M
	L = nI
	goto bX
bY:
	hj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(hj)+52))
	hl = *(*int32)(unsafe.Add(a, uint32(hj)+56))
	if hl == 0 {
		goto ar
	}
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+4))
	if hm == 0 {
		goto ar
	}
	nJ = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, L, k)
	a = m.M
	bc = nJ
as:
	if bc != 0 {
		goto bZ
	}
	l3 = cB
	l4 = 472
	l5 = L
	l6 = 0
	goto ah
ar:
	if hk == 0 {
		goto b0
	}
	nK = *(*int32)(unsafe.Add(a, uint32(hk)+12))
	if nK != 0 {
		nL = Fn5520(m, L, k)
		a = m.M
		bc = nL
		goto as
	}
b0:
	nM = Fn5521(m, L, k)
	a = m.M
	bc = nM
	goto as
bZ:
	hn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hn {
		goto at
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
at:
	hp = 0
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[76])))
	nP = m.Env.PyDict_SetItem(m, cB, nO, bc)
	a = m.M
	if !(hp <= nP) {
		cC = 0
		fP = cB
		fQ = p
		fR = k
		fS = 472
		fT = cC
		fU = hp
		fV = bc
		fW = cC
		fX = cC
		fY = cC
		fZ = cC
		f0 = cC
		goto aa
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hq {
		goto D
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hr
	if hr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto D
bB:
	hs = 0
	dO = 474
	ht = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[77])))
	nR = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[78])))
	nS = m.Env.PyDict_SetItem(m, t, nQ, nR)
	a = m.M
	if nS < hs {
		bj = t
		bk = d
		bl = e
		bm = dO
		bn = hs
		goto d
	}
	hu = 0
	hv = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[79])))
	nU = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[80])))
	nV = m.Env.PyDict_SetItem(m, t, nT, nU)
	a = m.M
	if nV < hu {
		bj = t
		bk = d
		bl = e
		bm = dO
		bn = hu
		goto d
	}
	hw = 0
	hx = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[81])))
	nX = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[80])))
	nY = m.Env.PyDict_SetItem(m, t, nW, nX)
	a = m.M
	if nY < hw {
		bj = t
		bk = d
		bl = e
		bm = dO
		bn = hw
		goto d
	}
	eL = 0
	cM = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[82])))
	n0 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[83])))
	n1 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[70])))
	n2 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[84])))
	eM = Fn5510(m, cM+727248, eL, nZ, f, n0, n1, n2)
	a = m.M
	if eM == eL {
		bj = t
		bk = d
		bl = e
		bm = dO
		bn = eL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(eM)+76)) = t
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cN + 1
	if cN == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eM
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		f1 = d
		f2 = e
		f3 = 0
		f4 = 488
		goto C
	}
	hy = 0
	hz = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[85])))
	n4 = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[86])))
	n5 = m.Env.PyDict_SetItem(m, ah, n3, n4)
	a = m.M
	if n5 < hy {
		fE = hy
		goto G
	}
	hA = 0
	hB = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[81])))
	n7 = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[80])))
	n8 = m.Env.PyDict_SetItem(m, ah, n6, n7)
	a = m.M
	if n8 < hA {
		fE = hA
		goto G
	}
	eN = 0
	cO = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[87])))
	oa = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[83])))
	ob = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[70])))
	oc = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[88])))
	g = Fn5510(m, cO+727264, eN, n9, f, oa, ob, oc)
	a = m.M
	if g == eN {
		fE = eN
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = ah
	cP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cP {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP + 1
	if cP == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP
	if cP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	hC = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[70])))
	eO = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[89])))
	oe = *(*int32)(unsafe.Add(a, uint32(eO)+12))
	cQ = m.Env.X_PyDict_GetItem_KnownHash(m, od, eO, oe)
	a = m.M
	if cQ == 0 {
		goto b1
	}
	hD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < hD {
		ai = cQ
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = hD + 1
	ai = cQ
au:
	oi = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[90])))
	oj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(oj)+72))
	if hH == 0 {
		goto b2
	}
	ok = m.T0[hH].(func(*base.Module, int32, int32) int32)(m, ai, hG)
	a = m.M
	aj = ok
b3:
	if aj != 0 {
		goto b4
	}
	ak = 0
	S = ak
	T = d
	U = e
	V = 526
	W = g
	X = ak
	Y = ak
	Z = ai
	aa = ak
	ab = ak
	ac = ak
	ad = ak
	ae = ak
	af = ak
	goto c
G:
	au = 0
	bB = au
	bC = d
	bD = e
	bE = au
	bF = 488
	bG = au
	bH = au
	bI = ah
	bJ = au
	bK = au
	bL = au
	bM = au
	bN = fE
	bO = au
	goto h
av:
	cH = 0
	aY = b
	aZ = f
	a0 = d
	a1 = e
	a2 = l2
	a3 = 526
	a4 = cH
	a5 = g
	a6 = cH
	a7 = cH
	a8 = cH
	a9 = cH
	ba = cH
	goto a
aw:
	l2 = 0
	goto av
b1:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto b5
	}
	of = m.G17
	og = *(*int32)(unsafe.Add(a, uint32(of)))
	oh = m.Env.PyErr_GivenExceptionMatches(m, hE, og)
	a = m.M
	if oh == 0 {
		goto aw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	hF = Fn5519(m, eO)
	a = m.M
	if hF == 0 {
		goto aw
	}
	ai = hF
	goto au
b2:
	ol = m.Env.PyObject_GetAttr(m, ai, hG)
	a = m.M
	aj = ol
	goto b3
b4:
	hI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hI {
		goto ax
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hJ
	if hJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ax:
	om = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	on = m.G22
	if om == on {
		goto b6
	}
	cR = aj
	cD = 0
	hO = b + 8
	hP = -2147483646
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	oo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oo
	o = Fn5509(m, cR, hO, hP)
	a = m.M
	if cD == 0 {
		goto I
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < hQ {
		goto I
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = hR
	if hR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
I:
	hS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hS {
		goto ay
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = hT
	if hT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ay:
	dP = 0
	if o == dP {
		l2 = dP
		goto av
	}
	hU = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[70])))
	eR = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[91])))
	oq = *(*int32)(unsafe.Add(a, uint32(eR)+12))
	cS = m.Env.X_PyDict_GetItem_KnownHash(m, op, eR, oq)
	a = m.M
	if cS == 0 {
		goto b8
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hV {
		B = cS
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hV + 1
	B = cS
az:
	hY = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[70])))
	eS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[92])))
	ov = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	cT = m.Env.X_PyDict_GetItem_KnownHash(m, ou, eS, ov)
	a = m.M
	if cT == 0 {
		goto b9
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < hZ {
		al = cT
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = hZ + 1
	al = cT
aA:
	oz = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[93])))
	oA = *(*int32)(unsafe.Add(a, uint32(al)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(oA)+72))
	if h3 == 0 {
		goto ca
	}
	oB = m.T0[h3].(func(*base.Module, int32, int32) int32)(m, al, h2)
	a = m.M
	bd = oB
cb:
	if bd != 0 {
		goto cc
	}
	bR = 0
	S = bR
	T = d
	U = e
	V = 528
	W = g
	X = B
	Y = o
	Z = al
	aa = bR
	ab = bR
	ac = bR
	ad = bR
	ae = bR
	af = bR
	goto c
b6:
	eP = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	hK = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < hK {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = hK + 1
cd:
	hL = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < hL {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = hL + 1
ce:
	hM = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hM {
		goto aB
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hN
	if hN != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aB:
	cR = eP
	cD = eQ
	hO = b + 4
	hP = 3
	goto b7
J:
	di = 0
	aY = b
	aZ = f
	a0 = d
	a1 = e
	a2 = fD
	a3 = 528
	a4 = di
	a5 = g
	a6 = o
	a7 = di
	a8 = di
	a9 = di
	ba = di
	goto a
b8:
	hW = m.Env.PyErr_Occurred(m)
	a = m.M
	if hW == 0 {
		goto cf
	}
	or = m.G17
	os = *(*int32)(unsafe.Add(a, uint32(or)))
	ot = m.Env.PyErr_GivenExceptionMatches(m, hW, os)
	a = m.M
	if ot == 0 {
		fD = dP
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cf:
	hX = Fn5519(m, eR)
	a = m.M
	if hX == 0 {
		fD = dP
		goto J
	}
	B = hX
	goto az
K:
	cG = 0
	bB = fA
	bC = d
	bD = e
	bE = cG
	bF = fB
	bG = cG
	bH = g
	bI = B
	bJ = o
	bK = cG
	bL = cG
	bM = cG
	bN = fC
	bO = cG
	goto h
aC:
	lZ = 0
	fA = lZ
	fB = 528
	fC = lZ
	goto K
b9:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 == 0 {
		goto cg
	}
	ow = m.G17
	ox = *(*int32)(unsafe.Add(a, uint32(ow)))
	oy = m.Env.PyErr_GivenExceptionMatches(m, h0, ox)
	a = m.M
	if oy == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cg:
	h1 = Fn5519(m, eS)
	a = m.M
	if h1 == 0 {
		goto aC
	}
	al = h1
	goto aA
ca:
	oC = m.Env.PyObject_GetAttr(m, al, h2)
	a = m.M
	bd = oC
	goto cb
cc:
	h4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h4 {
		goto aD
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = h5
	if h5 != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aD:
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h6 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h6 + 1
ch:
	h7 = 528
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		fA = l1
		fB = h7
		fC = bd
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	h8 = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oD
	oE = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	cV = m.Env.PyObject_VectorcallMethod(m, oE, b+4, int32(-2147483645), int32(0))
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h9 {
		goto aE
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = ia
	if ia != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aE:
	ib = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ib {
		goto aF
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = ic
	if ic != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aF:
	if cV == 0 {
		fA = 0
		fB = h7
		fC = bd
		goto K
	}
	oF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	oG = m.G22
	if oF == oG {
		goto ci
	}
	cE = 0
	ii = b + 8
	cW = B
	ij = -2147483646
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cE
	c = Fn5509(m, cW, ii, ij)
	a = m.M
	if cE == 0 {
		goto L
	}
	ik = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ik {
		goto L
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = il
	if il != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
L:
	im = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < im {
		goto aG
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = in
	if in != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aG:
	io = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < io {
		goto aH
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ip
	if ip != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aH:
	iq = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < iq {
		goto aI
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = ir
	if ir != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aI:
	if c != 0 {
		goto ck
	}
	fD = 0
	goto J
ci:
	eT = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(B)+12))
	id = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < id {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = id + 1
cl:
	ie = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < ie {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = ie + 1
cm:
	ig = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ig {
		goto aJ
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ih
	if ih != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aJ:
	cE = eU
	ii = b + 4
	cW = eT
	ij = 3
	goto cj
ck:
	is = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < is {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = is + 1
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	it = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = oH
	iu = 0
	oI = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[95])))
	u = m.Env.PyObject_VectorcallMethod(m, oI, b+4, int32(-2147483646), iu)
	a = m.M
	Fn5484(m, c)
	a = m.M
	if u != 0 {
		goto co
	}
	lX = iu
	lY = 532
cp:
	ej = 0
	aY = b
	aZ = f
	a0 = d
	a1 = e
	a2 = lX
	a3 = lY
	a4 = ej
	a5 = g
	a6 = o
	a7 = ej
	a8 = ej
	a9 = ej
	ba = c
	goto a
co:
	iv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iv {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = iv + 1
cq:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = u
	oJ = m.G12
	if u == oJ {
		goto aK
	}
	oK = m.G11
	if u == oK {
		goto aK
	}
	oL = m.G5
	if u != oL {
		goto cr
	}
aK:
	oM = m.G12
	iy = base.B2i32(u == oM)
cs:
	iz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iz {
		goto aL
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iA
	if iA != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aL:
	if iy != 0 {
		goto ct
	}
	v = o
	i = 0
cu:
	i0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i0 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	i1 = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pd
	i2 = 0
	pe = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[95])))
	w = m.Env.PyObject_VectorcallMethod(m, pe, b+4, int32(-2147483646), i2)
	a = m.M
	Fn5484(m, c)
	a = m.M
	if w != 0 {
		goto cw
	}
	lV = i2
	lW = 543
cx:
	fz = 0
	aK = b
	aL = f
	aM = d
	aN = e
	aO = lV
	aP = lW
	aQ = fz
	aR = g
	aS = v
	aT = fz
	aU = fz
	aV = c
	aW = i
	goto b
cr:
	iw = 0
	ix = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	if iw <= ix {
		iy = ix
		goto cs
	}
	cX = 0
	dj = u
	dk = d
	dl = e
	dm = 532
	dn = g
	do = cX
	dp = o
	dq = cX
	dr = cX
	ds = c
	dt = iw
	du = cX
	dv = cX
	goto l
m:
	fF = C
	fG = d
	fH = e
	fI = iC
	fJ = g
	fK = o
	fL = 0
	fM = c
	fN = ei
	goto Z
aM:
	eh = 0
	aY = b
	aZ = f
	a0 = d
	a1 = e
	a2 = eh
	a3 = 541
	a4 = eh
	a5 = g
	a6 = o
	a7 = eh
	a8 = eh
	a9 = N
	ba = c
	goto a
ct:
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		lX = 0
		lY = 534
		goto cp
	}
	iB = 0
	iC = 534
	iD = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[85])))
	oO = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[86])))
	oP = m.Env.PyDict_SetItem(m, C, oN, oO)
	a = m.M
	if oP < iB {
		ei = iB
		goto m
	}
	iE = 0
	iF = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[98])))
	oR = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[99])))
	oS = m.Env.PyDict_SetItem(m, C, oQ, oR)
	a = m.M
	if oS < iE {
		ei = iE
		goto m
	}
	iG = 0
	iH = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[81])))
	oU = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[80])))
	oV = m.Env.PyDict_SetItem(m, C, oT, oU)
	a = m.M
	if oV < iG {
		ei = iG
		goto m
	}
	eV = 0
	cY = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[100])))
	oX = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[83])))
	oY = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[70])))
	oZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[101])))
	N = Fn5510(m, cY+727280, eV, oW, f, oX, oY, oZ)
	a = m.M
	if N == eV {
		ei = eV
		goto m
	}
	iI = 0
	o0 = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[102])))
	eW = m.Env.PyObject_CallObject(m, o1, iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+56)) = eW
	if eW == 0 {
		eX = 0
		fP = C
		fQ = d
		fR = e
		fS = iC
		fT = eX
		fU = g
		fV = N
		fW = o
		fX = eX
		fY = eX
		fZ = c
		f0 = iI
		goto aa
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iJ {
		iK = eW
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = iJ + 1
	o2 = *(*int32)(unsafe.Add(a, uint32(N)+56))
	iK = o2
cy:
	*(*int32)(unsafe.Add(a, uint32(N)+76)) = C
	*(*int32)(unsafe.Add(a, uint32(iK)+8)) = o
	o3 = m.G2
	*(*int32)(unsafe.Add(a, uint32(N)+72)) = o3 + 2972
	cZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cZ {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cZ + 1
	if cZ == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cZ
	if cZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[89])))
	be = Fn5503(m, o5)
	a = m.M
	if be == 0 {
		goto aM
	}
	o6 = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[90])))
	o7 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(o7)+72))
	if iM == 0 {
		goto cz
	}
	o8 = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, be, iL)
	a = m.M
	am = o8
cA:
	if am != 0 {
		goto cB
	}
	cF = 0
	S = cF
	T = d
	U = e
	V = 541
	W = g
	X = cF
	Y = o
	Z = be
	aa = cF
	ab = N
	ac = c
	ad = cF
	ae = cF
	af = cF
	goto c
cz:
	o9 = m.Env.PyObject_GetAttr(m, be, iL)
	a = m.M
	am = o9
	goto cA
cB:
	iN = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < iN {
		goto aN
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iO
	if iO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aN:
	pa = *(*int32)(unsafe.Add(a, uint32(am)+4))
	pb = m.G22
	if pa == pb {
		goto cC
	}
	c0 = am
	e0 = 0
	iT = b + 8
	iU = -2147483646
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = N
	pc = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pc
	iV = Fn5509(m, c0, iT, iU)
	a = m.M
	Fn5484(m, e0)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < iW {
		goto aO
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = iX
	if iX != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aO:
	if iV == 0 {
		goto aM
	}
	iY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iY {
		goto aP
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iZ
	if iZ != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aP:
	v = iV
	i = N
	goto cu
cC:
	eY = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < iP {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = iP + 1
cE:
	iQ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < iQ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = iQ + 1
cF:
	iR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iR {
		goto aQ
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iS
	if iS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	c0 = eY
	e0 = eZ
	iT = b + 4
	iU = 3
	goto cD
cw:
	i3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = i3 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	pf = m.G12
	if w == pf {
		goto aR
	}
	pg = m.G11
	if w == pg {
		goto aR
	}
	ph = m.G5
	if w != ph {
		goto cH
	}
aR:
	pi = m.G12
	i6 = base.B2i32(w == pi)
cI:
	i7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i7 {
		goto aS
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = i8
	if i8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aS:
	if i6 != 0 {
		goto cJ
	}
	c4 = v
	j = 0
cK:
	pJ = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[95])))
	pK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(pK)+72))
	if jy == 0 {
		goto cL
	}
	pL = m.T0[jy].(func(*base.Module, int32, int32) int32)(m, c, jx)
	a = m.M
	bS = pL
cM:
	if bS != 0 {
		goto cN
	}
	lM = 0
	lN = 559
	lO = c4
	lP = j
cO:
	lQ = 0
	aK = b
	aL = f
	aM = d
	aN = e
	aO = lM
	aP = lN
	aQ = lQ
	aR = g
	aS = lO
	aT = lQ
	aU = lP
	aV = c
	aW = i
	goto b
cH:
	i4 = 0
	i5 = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if i4 <= i5 {
		i6 = i5
		goto cI
	}
	dQ = 0
	bo = d
	bp = e
	bq = dQ
	br = 543
	bs = dQ
	bt = g
	bu = w
	bv = v
	bw = dQ
	bx = i4
	by = c
	bz = dQ
	bA = i
	goto e
aT:
	fy = 0
	bB = lS
	bC = d
	bD = e
	bE = lT
	bF = 545
	bG = fy
	bH = g
	bI = O
	bJ = v
	bK = fy
	bL = fy
	bM = c
	bN = lU
	bO = i
	goto h
n:
	lR = 0
	lS = lR
	lT = lR
	lU = eg
	goto aT
aU:
	lM = 0
	lN = 557
	lO = v
	lP = P
	goto cO
cJ:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		lV = 0
		lW = 545
		goto cx
	}
	i9 = 0
	ja = m.G1
	pj = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[85])))
	pk = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[86])))
	pl = m.Env.PyDict_SetItem(m, O, pj, pk)
	a = m.M
	if pl < i9 {
		eg = i9
		goto n
	}
	jb = 0
	jc = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[98])))
	pn = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[99])))
	po = m.Env.PyDict_SetItem(m, O, pm, pn)
	a = m.M
	if po < jb {
		eg = jb
		goto n
	}
	jd = 0
	je = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[81])))
	pq = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[80])))
	pr = m.Env.PyDict_SetItem(m, O, pp, pq)
	a = m.M
	if pr < jd {
		eg = jd
		goto n
	}
	e1 = 0
	c1 = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[103])))
	pt = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[83])))
	pu = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[70])))
	pv = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[104])))
	P = Fn5510(m, c1+727296, e1, ps, f, pt, pu, pv)
	a = m.M
	if P == e1 {
		eg = e1
		goto n
	}
	jf = 0
	pw = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[102])))
	e2 = m.Env.PyObject_CallObject(m, px, jf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+56)) = e2
	if e2 == 0 {
		lS = 0
		lT = jf
		lU = P
		goto aT
	}
	jg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jg {
		jh = e2
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = jg + 1
	py = *(*int32)(unsafe.Add(a, uint32(P)+56))
	jh = py
cP:
	*(*int32)(unsafe.Add(a, uint32(P)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(jh)+8)) = v
	pz = m.G2
	*(*int32)(unsafe.Add(a, uint32(P)+72)) = pz + 2973
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < c2 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = c2 + 1
	if c2 == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = c2
	if c2 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
N:
	pA = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[89])))
	bf = Fn5503(m, pB)
	a = m.M
	if bf == 0 {
		goto aU
	}
	pC = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[90])))
	pD = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if jj == 0 {
		goto cQ
	}
	pE = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, bf, ji)
	a = m.M
	an = pE
cR:
	if an != 0 {
		goto cS
	}
	fF = bf
	fG = d
	fH = e
	fI = 557
	fJ = g
	fK = v
	fL = P
	fM = c
	fN = i
	goto Z
cQ:
	pF = m.Env.PyObject_GetAttr(m, bf, ji)
	a = m.M
	an = pF
	goto cR
cS:
	jk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jk {
		goto aV
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = jl
	if jl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aV:
	pG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	pH = m.G22
	if pG == pH {
		goto cT
	}
	e5 = 0
	c3 = an
	jq = b + 8
	jr = -2147483646
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	pI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = pI
	js = Fn5509(m, c3, jq, jr)
	a = m.M
	Fn5484(m, e5)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jt {
		goto aW
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = ju
	if ju != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
aW:
	if js == 0 {
		goto aU
	}
	jv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jv {
		goto aX
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jw
	if jw != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aX:
	c4 = js
	j = P
	goto cK
cT:
	e3 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(an)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < jm {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = jm + 1
cV:
	jn = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < jn {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = jn + 1
cW:
	jo = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jo {
		goto aY
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jp
	if jp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aY:
	e5 = e4
	c3 = e3
	jq = b + 4
	jr = 3
	goto cU
cL:
	pM = m.Env.PyObject_GetAttr(m, c, jx)
	a = m.M
	bS = pM
	goto cM
cN:
	jz = 559
	pN = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[105])))
	D = Fn5552(m, bS, pO)
	a = m.M
	if D == 0 {
		dR = 0
		av = dR
		aw = b
		ax = f
		ay = d
		az = e
		aA = dR
		aB = jz
		aC = dR
		aD = g
		aE = c4
		aF = dR
		aG = j
		aH = c
		aI = bS
		aJ = i
		goto f
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < jA {
		goto aZ
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = jB
	if jB != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
aZ:
	jC = *(*int32)(unsafe.Add(a, uint32(D)+4))
	pP = m.G37
	if jC == pP {
		goto cX
	}
	pQ = m.G32
	if jC != pQ {
		goto cY
	}
cX:
	jD = *(*int32)(unsafe.Add(a, uint32(D)))
	if jD <= 1073741823 {
		goto cZ
	}
	q = D
	dW = 0
	c5 = 0
O:
	dX = b + 8
	jK = 0
	E = jK
	l = c4
	ao = jK
	ap = dW
P:
	if c5 != 0 {
		goto c0
	}
	pT = *(*int32)(unsafe.Add(a, uint32(q)+4))
	pU = m.G37
	jL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if pT != pU {
		goto c1
	}
	if jL <= ap {
		goto o
	}
	pV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	e8 = *(*int32)(unsafe.Add(a, uint32(pV+ap<<2)))
	jM = *(*int32)(unsafe.Add(a, uint32(e8)))
	if jM < 1073741824 {
		jO = jM
		fa = e8
		goto a0
	}
	fb = e8
a1:
	ee = ap + 1
	H = fb
c2:
	Fn5484(m, ao)
	a = m.M
	I = m.Env.PyDict_New(m)
	a = m.M
	if I != 0 {
		goto c3
	}
	lC = 0
	lD = 561
	lE = E
	lF = l
	lG = q
	lH = H
c4:
	av = 0
	aw = b
	ax = f
	ay = d
	az = e
	aA = lC
	aB = lD
	aC = lE
	aD = g
	aE = lF
	aF = lH
	aG = j
	aH = c
	aI = lG
	aJ = i
	goto f
a2:
	if 1073741823 < e7 {
		q = dT
		dW = dU
		c5 = dV
		goto O
	}
	jJ = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jJ
	if jJ != 0 {
		q = dT
		dW = dU
		c5 = dV
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = dT
	dW = dU
	c5 = dV
	goto O
cY:
	dS = m.Env.PyObject_GetIter(m, D)
	a = m.M
	if dS != 0 {
		goto c5
	}
	jH = 559
	jI = 0
c6:
	e6 = 0
	S = e6
	T = d
	U = e
	V = jH
	W = g
	X = 0
	Y = c4
	Z = D
	aa = j
	ab = i
	ac = c
	ad = jI
	ae = e6
	af = e6
	goto c
cZ:
	jE = jD + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = jE
	jF = 0
	e7 = jE
	dT = D
	dU = jF
	dV = jF
	goto a2
c7:
	pS = *(*int32)(unsafe.Add(a, uint32(D)))
	e7 = pS
	dT = dS
	dU = -1
	dV = jG
	goto a2
c5:
	pR = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	jG = *(*int32)(unsafe.Add(a, uint32(pR)+112))
	if jG != 0 {
		goto c7
	}
	jH = 559
	jI = dS
	goto c6
a3:
	S = lJ
	T = d
	U = e
	V = lK
	W = g
	X = lL
	Y = l
	Z = I
	aa = j
	ab = i
	ac = c
	ad = q
	ae = E
	af = H
	goto c
i:
	lJ = 0
	lK = 561
	lL = dh
	goto a3
a4:
	lI = 0
	av = lI
	aw = b
	ax = f
	ay = d
	az = e
	aA = lI
	aB = 575
	aC = y
	aD = g
	aE = l
	aF = H
	aG = j
	aH = c
	aI = q
	aJ = i
	goto f
o:
	jS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jS {
		goto a5
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jT
	if jT != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
a5:
	pZ = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[95])))
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(p0)+72))
	if jV == 0 {
		goto c8
	}
	p1 = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, c, jU)
	a = m.M
	bT = p1
c9:
	if bT != 0 {
		goto da
	}
	aY = b
	aZ = f
	a0 = d
	a1 = e
	a2 = 0
	a3 = 577
	a4 = E
	a5 = g
	a6 = l
	a7 = ao
	a8 = j
	a9 = i
	ba = c
	goto a
c0:
	jP = m.T0[c5].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	if jP != 0 {
		ee = ap
		H = jP
		goto c2
	}
	jQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if jQ == 0 {
		goto o
	}
	pW = m.G27
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	pY = Fn5540(m, jQ, pX)
	a = m.M
	if pY != 0 {
		goto db
	}
	jR = 0
	av = jR
	aw = b
	ax = f
	ay = d
	az = e
	aA = jR
	aB = jz
	aC = E
	aD = g
	aE = l
	aF = ao
	aG = j
	aH = c
	aI = q
	aJ = i
	goto f
a0:
	*(*int32)(unsafe.Add(a, uint32(fa))) = jO + 1
	fb = fa
	goto a1
c1:
	if jL <= ap {
		goto o
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(q+16+ap<<2)))
	jN = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < jN {
		fb = e9
		goto a1
	}
	jO = jN
	fa = e9
	goto a0
db:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
c8:
	p2 = m.Env.PyObject_GetAttr(m, c, jU)
	a = m.M
	bT = p2
	goto c9
da:
	jW = 0
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[106])))
	F = Fn5552(m, bT, p4)
	a = m.M
	if F != 0 {
		goto dc
	}
	k8 = E
	k9 = l
	la = ao
	lb = bT
dd:
	av = 0
	aw = b
	ax = f
	ay = d
	az = e
	aA = jW
	aB = 577
	aC = k8
	aD = g
	aE = k9
	aF = la
	aG = j
	aH = c
	aI = lb
	aJ = i
	goto f
dc:
	jX = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jX {
		goto a6
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = jY
	if jY != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
a6:
	jZ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	p5 = m.G37
	if jZ == p5 {
		goto de
	}
	p6 = m.G32
	if jZ != p6 {
		goto df
	}
de:
	j0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if j0 <= 1073741823 {
		goto dg
	}
	d2 = 0
	n = F
	c6 = 0
Q:
	r = E
	G = ao
	aq = d2
	h = l
R:
	if c6 != 0 {
		goto dh
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	qa = m.G37
	j8 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if p9 != qa {
		goto di
	}
	if j8 <= aq {
		goto p
	}
	qb = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(qb+aq<<2)))
	j9 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if j9 < 1073741824 {
		kb = j9
		ff = fd
		goto a7
	}
	fg = fd
a8:
	d6 = aq + 1
	x = fg
dj:
	Fn5484(m, G)
	a = m.M
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto dk
	}
	lC = jW
	lD = 579
	lE = r
	lF = h
	lG = n
	lH = x
	goto c4
a9:
	if 1073741823 < fc {
		d2 = dZ
		n = d0
		c6 = d1
		goto Q
	}
	j7 = fc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = j7
	if j7 != 0 {
		d2 = dZ
		n = d0
		c6 = d1
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	d2 = dZ
	n = d0
	c6 = d1
	goto Q
df:
	dY = m.Env.PyObject_GetIter(m, F)
	a = m.M
	if dY != 0 {
		goto dl
	}
	j3 = 0
	j5 = j3
	j6 = j3
dm:
	bB = j5
	bC = d
	bD = e
	bE = 0
	bF = 577
	bG = E
	bH = g
	bI = F
	bJ = l
	bK = ao
	bL = j
	bM = c
	bN = j6
	bO = i
	goto h
dg:
	j1 = j0 + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = j1
	j2 = 0
	fc = j1
	dZ = j2
	d0 = F
	d1 = j2
	goto a9
dn:
	p8 = *(*int32)(unsafe.Add(a, uint32(F)))
	fc = p8
	dZ = -1
	d0 = dY
	d1 = j4
	goto a9
dl:
	p7 = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	j4 = *(*int32)(unsafe.Add(a, uint32(p7)+112))
	if j4 != 0 {
		goto dn
	}
	j5 = 0
	j6 = dY
	goto dm
j:
	k7 = 0
	bB = k7
	bC = d
	bD = e
	bE = k7
	bF = 579
	bG = r
	bH = g
	bI = z
	bJ = h
	bK = x
	bL = j
	bM = c
	bN = n
	bO = i
	goto h
do:
	kN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kN {
		fo = fn
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = kN + 1
	qM = *(*int32)(unsafe.Add(a, uint32(s)+56))
	fo = qM
dp:
	*(*int32)(unsafe.Add(a, uint32(fo)+8)) = h
	kO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kO {
		kP = fo
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = kO + 1
	qN = *(*int32)(unsafe.Add(a, uint32(s)+56))
	kP = qN
dq:
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(kP)+12)) = x
	qO = m.G2
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = qO + 2974
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dc {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dc + 1
	if dc == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = dc
	if dc != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	Fn5484(m, r)
	a = m.M
	qP = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[89])))
	bh = Fn5503(m, qQ)
	a = m.M
	if bh != 0 {
		goto dr
	}
	kQ = 0
	av = kQ
	aw = b
	ax = f
	ay = d
	az = e
	aA = kQ
	aB = 586
	aC = s
	aD = g
	aE = h
	aF = x
	aG = j
	aH = c
	aI = n
	aJ = i
	goto f
ba:
	kL = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < kL {
		bo = d
		bp = e
		bq = d8
		br = d9
		bs = r
		bt = g
		bu = ea
		bv = h
		bw = eb
		bx = j
		by = c
		bz = ec
		bA = i
		goto e
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = kM
	if kM == 0 {
		mm = d7
		mn = d
		mo = e
		mp = d8
		mq = d9
		mr = r
		ms = g
		mt = ea
		mu = h
		mv = eb
		mw = j
		mx = c
		my = ec
		mz = i
		goto ad
	}
	bo = d
	bp = e
	bq = d8
	br = d9
	bs = r
	bt = g
	bu = ea
	bv = h
	bw = eb
	bx = j
	by = c
	bz = ec
	bA = i
	goto e
p:
	ke = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ke {
		goto bb
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kf
	if kf != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bb:
	kg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kg {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = kg + 1
ds:
	qf = *(*int32)(unsafe.Add(a, uint32(h)+4))
	qg = m.G22
	if qf == qg {
		goto dt
	}
	bU = h
	d3 = -2147483647
	c9 = 0
	d4 = dX
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c9
	Q = Fn5509(m, bU, d4, d3)
	a = m.M
	Fn5484(m, c9)
	a = m.M
	kl = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kl {
		goto bc
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = km
	if km != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bc:
	if Q != 0 {
		goto du
	}
	aK = b
	aL = f
	aM = d
	aN = e
	aO = 0
	aP = 588
	aQ = r
	aR = g
	aS = h
	aT = G
	aU = j
	aV = c
	aW = i
	goto b
dh:
	kc = m.T0[c6].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if kc != 0 {
		d6 = aq
		x = kc
		goto dj
	}
	kd = m.Env.PyErr_Occurred(m)
	a = m.M
	if kd == 0 {
		goto p
	}
	qc = m.G27
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = Fn5540(m, kd, qd)
	a = m.M
	if qe == 0 {
		k8 = r
		k9 = h
		la = G
		lb = n
		goto dd
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
a7:
	*(*int32)(unsafe.Add(a, uint32(ff))) = kb + 1
	fg = ff
	goto a8
di:
	if j8 <= aq {
		goto p
	}
	fe = *(*int32)(unsafe.Add(a, uint32(n+16+aq<<2)))
	ka = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < ka {
		fg = fe
		goto a8
	}
	kb = ka
	ff = fe
	goto a7
dt:
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	kh = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kh {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = kh + 1
dv:
	ki = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < ki {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = ki + 1
dw:
	fh = 2
	fi = b + 4
	kj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kj {
		bU = c7
		d3 = fh
		c9 = c8
		d4 = fi
		goto T
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kk
	if kk != 0 {
		bU = c7
		d3 = fh
		c9 = c8
		d4 = fi
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bU = c7
	d3 = fh
	c9 = c8
	d4 = fi
	goto T
du:
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[107])))
	bg = Fn5503(m, qi)
	a = m.M
	if bg == 0 {
		goto bd
	}
	qj = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[108])))
	qk = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ko = *(*int32)(unsafe.Add(a, uint32(qk)+72))
	if ko == 0 {
		goto dx
	}
	ql = m.T0[ko].(func(*base.Module, int32, int32) int32)(m, bg, kn)
	a = m.M
	ar = ql
dy:
	if ar != 0 {
		goto dz
	}
	kp = 0
	d7 = bg
	d8 = Q
	d9 = 589
	ea = kp
	eb = G
	ec = kp
	goto ba
bd:
	aK = b
	aL = f
	aM = d
	aN = e
	aO = Q
	aP = 589
	aQ = r
	aR = g
	aS = h
	aT = G
	aU = j
	aV = c
	aW = i
	goto b
dx:
	qm = m.Env.PyObject_GetAttr(m, bg, kn)
	a = m.M
	ar = qm
	goto dy
dz:
	kq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < kq {
		goto be
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = kr
	if kr != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
be:
	qn = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	qo = m.G22
	if qn == qo {
		goto dA
	}
	fl = 0
	da = ar
	kw = -2147483647
	kx = dX
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fl
	R = Fn5509(m, da, kx, kw)
	a = m.M
	Fn5484(m, fl)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < ky {
		goto bf
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kz
	if kz != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bf:
	if R == 0 {
		goto bd
	}
	qp = m.G12
	if R == qp {
		goto bg
	}
	qq = m.G11
	if R == qq {
		goto bg
	}
	qr = m.G5
	if R != qr {
		goto dC
	}
bg:
	qs = m.G12
	kB = base.B2i32(R == qs)
dD:
	kC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < kC {
		goto bh
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kD
	if kD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bh:
	if kB != 0 {
		goto dE
	}
	bV = Q
U:
	kG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kG {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = kG + 1
dF:
	f6 = bV
	f7 = b
	f8 = f
	f9 = d
	ga = e
	gb = bV
	gc = r
	gd = g
	ge = h
	gf = G
	gg = j
	gh = i
	gi = c
	goto bs
dA:
	fj = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	ks = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < ks {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = ks + 1
dG:
	kt = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < kt {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = kt + 1
dH:
	ku = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ku {
		goto bi
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = kv
	if kv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bi:
	fl = fk
	da = fj
	kw = 2
	kx = b + 4
	goto dB
dC:
	kA = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if 0 <= kA {
		kB = kA
		goto dD
	}
	bY = 0
	bZ = d
	b0 = e
	b1 = Q
	b2 = 589
	b3 = r
	b4 = g
	b5 = h
	b6 = G
	b7 = j
	b8 = c
	b9 = R
	ca = i
	goto g
dE:
	qt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	d5 = Fn5700(m, qt, l1, Q)
	a = m.M
	if d5 == 0 {
		aK = b
		aL = f
		aM = d
		aN = e
		aO = Q
		aP = 590
		aQ = r
		aR = g
		aS = h
		aT = G
		aU = j
		aV = c
		aW = i
		goto b
	}
	kE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < kE {
		bV = d5
		goto U
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kF
	if kF != 0 {
		bV = d5
		goto U
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	bV = d5
	goto U
dk:
	kH = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[85])))
	qv = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[86])))
	qw = m.Env.PyDict_SetItem(m, z, qu, qv)
	a = m.M
	if qw < 0 {
		goto j
	}
	kI = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[98])))
	qy = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[99])))
	qz = m.Env.PyDict_SetItem(m, z, qx, qy)
	a = m.M
	if qz < 0 {
		goto j
	}
	kJ = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[109])))
	qB = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[110])))
	qC = m.Env.PyDict_SetItem(m, z, qA, qB)
	a = m.M
	if qC < 0 {
		goto j
	}
	kK = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[81])))
	qE = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[80])))
	qF = m.Env.PyDict_SetItem(m, z, qD, qE)
	a = m.M
	if qF < 0 {
		goto j
	}
	db = m.G1
	fm = 0
	qG = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[111])))
	qH = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[83])))
	qI = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[70])))
	qJ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[112])))
	s = Fn5510(m, db+727328, fm, qG, fm, qH, qI, qJ)
	a = m.M
	if s == fm {
		goto j
	}
	qK = m.G1
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[113])))
	fn = m.Env.PyObject_CallObject(m, qL, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = fn
	if fn != 0 {
		goto do
	}
	d7 = s
	d8 = 0
	d9 = 579
	ea = z
	eb = x
	ec = n
	goto ba
dr:
	qR = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[90])))
	qS = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(qS)+72))
	if kS == 0 {
		goto dI
	}
	qT = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, bh, kR)
	a = m.M
	as = qT
dJ:
	if as != 0 {
		goto dK
	}
	kT = 0
	S = kT
	T = d
	U = e
	V = 586
	W = g
	X = kT
	Y = h
	Z = bh
	aa = j
	ab = i
	ac = c
	ad = n
	ae = s
	af = x
	goto c
dI:
	qU = m.Env.PyObject_GetAttr(m, bh, kR)
	a = m.M
	as = qU
	goto dJ
dK:
	kU = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < kU {
		goto bj
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = kV
	if kV != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bj:
	qV = *(*int32)(unsafe.Add(a, uint32(as)+4))
	qW = m.G22
	if qV == qW {
		goto dL
	}
	dd = as
	fr = 0
	k0 = -2147483646
	k1 = dX
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	qX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qX
	ed = Fn5509(m, dd, k1, k0)
	a = m.M
	Fn5484(m, fr)
	a = m.M
	k2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < k2 {
		goto bk
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = k3
	if k3 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bk:
	if ed != 0 {
		goto dN
	}
	k4 = 0
	bY = k4
	bZ = d
	b0 = e
	b1 = k4
	b2 = 586
	b3 = s
	b4 = g
	b5 = h
	b6 = x
	b7 = j
	b8 = c
	b9 = n
	ca = i
	goto g
dL:
	fp = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(as)+12))
	kW = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < kW {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = kW + 1
dO:
	kX = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < kX {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = kX + 1
dP:
	kY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < kY {
		goto bl
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = kZ
	if kZ != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bl:
	dd = fp
	fr = fq
	k0 = 3
	k1 = b + 4
	goto dM
dN:
	k5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k5 {
		r = s
		G = x
		aq = d6
		h = ed
		goto R
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = k6
	if k6 != 0 {
		r = s
		G = x
		aq = d6
		h = ed
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = s
	G = x
	aq = d6
	h = ed
	goto R
c3:
	lc = 0
	ld = m.G1
	qY = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[85])))
	qZ = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[86])))
	q0 = m.Env.PyDict_SetItem(m, I, qY, qZ)
	a = m.M
	if q0 < lc {
		dh = lc
		goto i
	}
	le = 0
	lf = m.G1
	q1 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[98])))
	q2 = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[99])))
	q3 = m.Env.PyDict_SetItem(m, I, q1, q2)
	a = m.M
	if q3 < le {
		dh = le
		goto i
	}
	lg = 0
	lh = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[109])))
	q5 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[110])))
	q6 = m.Env.PyDict_SetItem(m, I, q4, q5)
	a = m.M
	if q6 < lg {
		dh = lg
		goto i
	}
	li = 0
	lj = m.G1
	q7 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[81])))
	q8 = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[80])))
	q9 = m.Env.PyDict_SetItem(m, I, q7, q8)
	a = m.M
	if q9 < li {
		dh = li
		goto i
	}
	fs = 0
	de = m.G1
	ra = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[111])))
	rb = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[83])))
	rc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[70])))
	rd = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[114])))
	y = Fn5510(m, de+727312, fs, ra, f, rb, rc, rd)
	a = m.M
	if y == fs {
		dh = fs
		goto i
	}
	lk = 0
	re = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[113])))
	ft = m.Env.PyObject_CallObject(m, rf, lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+56)) = ft
	if ft == 0 {
		lJ = lk
		lK = 561
		lL = y
		goto a3
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ll {
		fu = ft
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ll + 1
	rg = *(*int32)(unsafe.Add(a, uint32(y)+56))
	fu = rg
dQ:
	*(*int32)(unsafe.Add(a, uint32(fu)+8)) = l
	lm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < lm {
		ln = fu
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = lm + 1
	rh = *(*int32)(unsafe.Add(a, uint32(y)+56))
	ln = rh
dR:
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = I
	*(*int32)(unsafe.Add(a, uint32(ln)+12)) = H
	ri = m.G2
	*(*int32)(unsafe.Add(a, uint32(y)+72)) = ri + 2975
	df = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < df {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = df + 1
	if df == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = df
	if df != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
V:
	Fn5484(m, E)
	a = m.M
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[89])))
	bi = Fn5503(m, rk)
	a = m.M
	if bi == 0 {
		goto a4
	}
	rl = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[90])))
	rm = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(rm)+72))
	if lp == 0 {
		goto dS
	}
	rn = m.T0[lp].(func(*base.Module, int32, int32) int32)(m, bi, lo)
	a = m.M
	at = rn
dT:
	if at != 0 {
		goto dU
	}
	dw = bi
	dx = d
	dy = e
	dz = 575
	dA = y
	dB = g
	dC = 0
	dD = l
	dE = H
	dF = j
	dG = c
	dH = q
	dI = i
	goto ab
dS:
	ro = m.Env.PyObject_GetAttr(m, bi, lo)
	a = m.M
	at = ro
	goto dT
dU:
	lq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < lq {
		goto bm
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = lr
	if lr != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bm:
	rp = *(*int32)(unsafe.Add(a, uint32(at)+4))
	rq = m.G22
	if rp == rq {
		goto dV
	}
	fx = 0
	dg = at
	lw = -2147483646
	lx = dX
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	rr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = rr
	ef = Fn5509(m, dg, lx, lw)
	a = m.M
	Fn5484(m, fx)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ly {
		goto bn
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lz
	if lz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bn:
	if ef == 0 {
		goto a4
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < lA {
		E = y
		l = ef
		ao = H
		ap = ee
		goto P
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lB
	if lB != 0 {
		E = y
		l = ef
		ao = H
		ap = ee
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	E = y
	l = ef
	ao = H
	ap = ee
	goto P
dV:
	fv = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(at)+12))
	ls = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < ls {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = ls + 1
dX:
	lt = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < lt {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = lt + 1
dY:
	lu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < lu {
		goto bo
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = lv
	if lv != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bo:
	fx = fw
	dg = fv
	lw = 3
	lx = b + 4
	goto dW
}
func Fn7747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eF, lT, b, eG, cm, eH, du, eI, dv, eJ, dw, eK, dx, lU, lV, dy int32
	var eL, dz, eM, dA, eN, cn, lW, lX, lY, dB, lZ, l4, eO, eP, dC, dD int32
	var l5, dE, dF, bn, bo, l6, l7, l8, l9, eQ, aa, bp, j, co, l, ma int32
	var mb, mc, md, eR, eS, eT, bq, cp, me, mf, k, dG, w, x, r, ab int32
	var mg, dH, aJ, mh, eU, dI, eV, dJ, eW, mi, y, aK, z, eX, eY, n int32
	var eZ, mj, mk, e0, e1, cq, e2, ml, e3, dK, e4, e5, bJ, mm, mn, mo int32
	var mp, e6, e7, mq, mr, ms, bK, e8, dL, e9, bL, fa, fb, E, fc, fd int32
	var mt, dM, aj, dN, mu, mv, fe, ff, A, fg, fh, fi, B, fj, fk, fl int32
	var fm, fn, fo, fp, fq, fr, mw, fs, mx, ft, my, mz, mA, mB, mC, mD int32
	var mE, I, fu, cr, fv, mF, mG, br, fw, dO, fx, fy, fz, fA, fB, mH int32
	var fC, mI, dP, fD, mJ, fE, mK, dQ, mL, q, fF, mM, mN, fG, fH, cs int32
	var fI, dR, mO, mP, fJ, mQ, fK, dS, fL, ac, J, K, mR, mS, fM, bs int32
	var mT, dT, fN, dU, fO, dV, fP, mU, ct, dW, dX, fQ, mV, mW, mX, fR int32
	var fS, fT, fU, fV, fW, fX, cu, bt, mY, fY, fZ, f0, f1, mZ, f2, m0 int32
	var f3, m1, m2, aL, m3, f4, m4, m5, f5, f6, f7, m6, f8, f9, ga, s int32
	var gb, m7, m8, gc, gd, cv, ge, m9, gf, dY, gg, gh, bM, na, nb, nc int32
	var nd, gi, dZ, gj, gk, ne, nf, ng, cw, gl, d0, gm, d1, gn, gp, d2 int32
	var d3, gq, gr, F, gs, gt, d4, nh, d5, ak, bN, gu, gv, gw, gx, ni int32
	var gy, gz, nj, nk, nl, nm, nn, gA, gB, ad, bO, gC, gD, gE, gF, no int32
	var d6, gG, np, nq, d7, nr, gH, bu, bv, d8, d9, ea, cx, cy, cz, cA int32
	var cB, gI, gJ, bw, aM, bx, by, gK, ns, gL, nt, gM, gN, aN, gO, gP int32
	var eb, cC, cD, cE, cF, ec, bP, bQ, bR, gQ, gR, gS, gT, nu, gU, gV int32
	var nv, nw, nx, gW, bS, bT, gX, gY, gZ, g0, g1, ed, g2, g3, bz, al int32
	var g4, cG, g5, g6, g7, g8, ny, aO, am, nz, g9, nA, nB, nC, nD, nE int32
	var ee, ha, ef, hb, nF, hc, eg, hd, nG, nH, eh, he, Z, hf, hg, nI int32
	var cH, G, hh, H, hi, hj, hk, hl, bU, hm, hn, ho, hp, ae, an, af int32
	var hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, cI, hA, hB, hC, hD, hE int32
	var hF, hG, hH, cJ, hI, hJ, hK, hL, cK, bV, hM, hN, hO, hP, hQ, hR int32
	var e, f, g, h, i, hS, hT, c, hU, d, hV, hW, aP, hX, nJ, hY int32
	var nK, hZ, nL, nM, ag, cL, h0, nN, h1, nO, h2, nP, nQ, t, h3, h4 int32
	var h5, nR, h6, nS, nT, nU, h7, nV, nW, h8, nX, nY, h9, ia, ei, aQ int32
	var ej, ib, nZ, n0, ek, el, ic, id, n1, ao, bA, ap, ie, ig, ih, cM int32
	var L, N, n2, n3, u, ii, ij, aR, ik, il, im, n4, in, n5, io, n6 int32
	var n7, aS, ip, iq, ir, is, n8, it, n9, iu, oa, ob, aT, iv, iw, ix int32
	var iy, iz, iA, oc, iB, od, iC, oe, of, aq, og, em, oh, oi, iD, iE int32
	var iF, iG, iH, iI, iJ, iK, iL, iM, oj, iN, o, ok, iO, ol, om, ah int32
	var iP, en, on, iQ, oo, iR, op, oq, aU, iS, iT, bB, iU, iV, or, iW int32
	var os, iX, ot, ou, ai, ov, iY, ow, iZ, ox, oy, aV, eo, ep, i0, ar int32
	var i1, oz, i2, i3, i4, oA, i5, i6, v, i7, i8, i9, ja, eq, oB, jb int32
	var oC, oD, oE, jc, oF, oG, jd, oH, oI, je, jf, er, aW, cN, jg, oJ int32
	var oK, es, et, jh, ji, oL, as, bC, bD, jj, cO, C, D, jk, oM, oN int32
	var p, jl, jm, jn, bE, jo, jp, cP, jq, jr, js, jt, ju, oO, jv, oP int32
	var jw, oQ, oR, aX, jx, eu, jy, jz, jA, jB, cQ, jC, oS, oT, jD, oU int32
	var jE, jF, jG, oV, oW, jH, oX, jI, oY, oZ, aY, jJ, jK, o0, jL, jM int32
	var o1, o2, o3, bF, jN, jO, o4, jP, jQ, o5, o6, o7, bG, jR, jS, o8 int32
	var jT, jU, jV, jW, ev, ew, jX, jY, cR, jZ, o9, pa, j0, pb, at, au int32
	var ex, cS, cT, cU, j1, ey, ez, eA, cV, cW, cX, j2, j3, bH, aZ, j4 int32
	var j5, j6, av, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj int32
	var kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz int32
	var kA, kB, kC, kD, kE, kF, bW, a0, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, kG, kH, kI, kJ, kK, kL, kM, kN, eB, a1, a2, a3, a4 int32
	var a5, a6, kO, cY, cZ, c0, c1, c2, c3, c4, c5, kP, O, P, Q, R int32
	var S, T, U, V, W, X, eC, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, bi, bj, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1 int32
	var k2, k3, k4, k5, b8, b9, bk, aw, ca, cb, cc, cd, ce, bI, c6, cf int32
	var cg, ch, bl, ci, bm, c7, k6, k7, c8, k8, k9, c9, la, lb, lc, ld int32
	var le, lf, lg, lh, li, pc, da, db, dc, dd, de, df, dg, dh, di, eD int32
	var dj, eE, dk, dl, dm, lj, ax, ay, az, Y, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu, lv, lw int32
	var lx, ly, lz, lA, lB, lC, lD, lE, lF, dn, lG, lH, do, lI, lJ, dp int32
	var lK, lL, cj, dq, pd, pe, pf, dr, lM, lN, ds, lO, lP, dt, lQ, lR int32
	var lS, ck, cl int32
	var pg, ph int64
	_, _, _, _, _, _, _, _, _, _, _ = lY, mp, ms, mD, nd, ng, nl, nx, nU, oE, pf
	eF = 0
	lT = m.G0
	b = lT - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = eF
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	eG = m.G1
	pg = *(*int64)(unsafe.Add(a, uint32(eG)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = pg
	ph = *(*int64)(unsafe.Add(a, uint32(eG)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ph
	if l3 == eF {
		goto aD
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cm < 0 {
		goto o
	}
	if cm == 0 {
		goto aD
	}
	eH = l1 + l2<<2
	switch l2 {
	case 0:
		goto bO
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto bP
	default:
	}
bQ:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 3
	cn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cn + 17711
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cn + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cn + 21106
	lW = m.G13
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, cn+104387, b+144)
	a = m.M
p:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ds == 0 {
		goto B
	}
	lO = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lO {
		goto B
	}
	lP = lO + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lP
	if lP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
B:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dt == 0 {
		goto C
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lQ {
		goto C
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = lR
	if lR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
C:
	lS = m.G1
	Fn7649(m, lS+17671, 136, lS+1729)
	a = m.M
	ck = 0
	cl = b
q:
	m.G0 = cl + 256
	return ck
o:
	dr = *(*int32)(unsafe.Add(a, uint32(b)+224))
	if dr == 0 {
		goto p
	}
	lM = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lM {
		goto p
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = lN
	if lN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 3
	dq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dq + 17711
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dq + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dq + 21106
	pd = m.G13
	pe = *(*int32)(unsafe.Add(a, uint32(pd)))
	pf = m.Env.PyErr_Format(m, pe, dq+104387, b+176)
	a = m.M
	goto o
bR:
	cj = bo + 2
	goto g
bS:
	cj = bo + 3
	goto g
bT:
	cj = l2 + dD
	goto g
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+232))
	bp = *(*int32)(unsafe.Add(a, uint32(b)+228))
	j = *(*int32)(unsafe.Add(a, uint32(b)+224))
	co = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto bU
	}
	kJ = co
	kK = 137
bV:
	kL = 0
	kM = kJ
	kN = kK
bW:
	eB = 0
	a1 = kL
	a2 = eB
	a3 = eB
	a4 = kM
	a5 = kN
	a6 = eB
c:
	kO = 0
	cY = a1
	cZ = a2
	c0 = a3
	c1 = a4
	c2 = a5
	c3 = kO
	c4 = a6
	c5 = kO
D:
	kP = 0
	O = kP
	P = cY
	Q = cZ
	R = c0
	S = c1
	T = c2
	U = c3
	V = kP
	W = c4
	X = c5
a:
	eC = 0
	a7 = O
	a8 = eC
	a9 = eC
	ba = P
	bb = Q
	bc = R
	bd = S
	be = T
	bf = U
	bg = V
	bh = W
	bi = X
	bj = eC
d:
	kQ = a7
	kR = a8
	kS = 0
	kT = b
	kU = a9
	kV = ba
	kW = bb
	kX = bc
	kY = bd
	kZ = l
	k0 = be
	k1 = bf
	k2 = bg
	k3 = bh
	k4 = bi
	k5 = bj
bX:
	b8 = kQ
	b9 = kR
	bk = kS
	aw = kT
	ca = kU
	cb = kV
	cc = kW
	cd = kX
	ce = kY
	bI = kZ
	c6 = k0
	cf = k1
	cg = k2
	ch = k3
	bl = 0
	ci = k4
	bm = k5
E:
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)+252))
	if c7 == 0 {
		goto F
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < k6 {
		goto F
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = k7
	if k7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
F:
	c8 = *(*int32)(unsafe.Add(a, uint32(aw)+248))
	if c8 == 0 {
		goto G
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < k8 {
		goto G
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = k9
	if k9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
G:
	c9 = *(*int32)(unsafe.Add(a, uint32(aw)+244))
	if c9 == 0 {
		goto H
	}
	la = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < la {
		goto H
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = lb
	if lb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
H:
	if bl == 0 {
		goto I
	}
	lc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < lc {
		goto I
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ld
	if ld != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
I:
	if bk == 0 {
		goto J
	}
	le = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < le {
		goto J
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = lf
	if lf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
J:
	if bm == 0 {
		goto K
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < lg {
		goto K
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = lh
	if lh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
K:
	li = m.G1
	Fn7649(m, li+17671, c6, li+1729)
	a = m.M
	if bI != 0 {
		goto bY
	}
	ax = b8
	ay = b9
	az = 0
	Y = aw
	aA = ca
	aB = cb
	aC = cc
	aD = cd
	aE = ce
	aF = cf
	aG = cg
	aH = ch
	aI = ci
s:
	if aE == 0 {
		goto L
	}
	lk = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < lk {
		goto L
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ll
	if ll != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
L:
	if aB == 0 {
		goto M
	}
	lm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < lm {
		goto M
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ln
	if ln != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
M:
	if aC == 0 {
		goto N
	}
	lo = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < lo {
		goto N
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = lp
	if lp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
N:
	if aD == 0 {
		goto O
	}
	lq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < lq {
		goto O
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = lr
	if lr != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
O:
	if aH == 0 {
		goto P
	}
	ls = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ls {
		goto P
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = lt
	if lt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
P:
	if aF == 0 {
		goto Q
	}
	lu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < lu {
		goto Q
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = lv
	if lv != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Q:
	if aI == 0 {
		goto R
	}
	lw = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < lw {
		goto R
	}
	lx = lw + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = lx
	if lx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
R:
	if ax == 0 {
		goto S
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ly {
		goto S
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lz
	if lz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
S:
	if aG == 0 {
		goto T
	}
	lA = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < lA {
		goto T
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = lB
	if lB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
T:
	if ay == 0 {
		goto U
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < lC {
		goto U
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = lD
	if lD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
U:
	if aA == 0 {
		goto V
	}
	lE = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lE {
		goto V
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lF
	if lF != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
V:
	dn = *(*int32)(unsafe.Add(a, uint32(Y)+224))
	if dn == 0 {
		goto W
	}
	lG = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lG {
		goto W
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lH
	if lH != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
W:
	do = *(*int32)(unsafe.Add(a, uint32(Y)+228))
	if do == 0 {
		goto X
	}
	lI = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lI {
		goto X
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = lJ
	if lJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
X:
	dp = *(*int32)(unsafe.Add(a, uint32(Y)+232))
	if dp == 0 {
		ck = az
		cl = Y
		goto q
	}
	lK = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lK {
		ck = az
		cl = Y
		goto q
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lL
	if lL != 0 {
		ck = az
		cl = Y
		goto q
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	ck = az
	cl = Y
	goto q
aG:
	eO = 3
	eP = l2 & eO
	if eP == eO {
		dF = l2
		goto bZ
	}
	dC = b + 224 + l2<<2
	dD = 0
b0:
	l5 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if l5 == 0 {
		goto bT
	}
	dE = dD + 1
	if eP^dE != 3 {
		dC = dC + 4
		dD = dE
		goto b0
	}
	dF = l2 + dE
bZ:
	if uint32(l2) < 3 {
		goto r
	}
	bn = b + 224 + dF<<2
	bo = dF
b1:
	l6 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if l6 == 0 {
		cj = bo
		goto g
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bn+4)))
	if l7 != 0 {
		goto b2
	}
	cj = bo + 1
	goto g
bO:
	dB = 0
	lZ = m.G1
	l4 = Fn7715(m, l3, eH, b+208, dB, b+224, l2, cm, lZ+17711, dB)
	a = m.M
	if l4 < dB {
		goto o
	}
	goto aG
aD:
	if l2 != 3 {
		goto bQ
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l1)))
	eL = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < eL {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = eL + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < eM {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = eM + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eN = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < eN {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = eN + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = dA
	goto r
aE:
	dw = *(*int32)(unsafe.Add(a, uint32(l1)))
	eK = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < eK {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = eK + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = dw
	dx = 0
	lU = m.G1
	lV = Fn7715(m, l3, eH, b+208, dx, b+224, l2, cm, lU+17711, dx)
	a = m.M
	if lV < dx {
		goto o
	}
	if 2 < uint32(l2) {
		goto r
	}
	goto aG
aF:
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < eJ {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = eJ + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dv
	goto aE
bP:
	du = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eI = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < eI {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = eI + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = du
	goto aF
b2:
	l8 = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	if l8 == 0 {
		goto bR
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	if l9 == 0 {
		goto bS
	}
	eQ = bo + 4
	if eQ != 3 {
		bn = bn + 16
		bo = eQ
		goto b1
	}
	goto r
aH:
	if 1073741823 < eE {
		ax = da
		ay = db
		az = dc
		Y = dd
		aA = de
		aB = df
		aC = dg
		aD = dh
		aE = di
		aF = dj
		aG = dk
		aH = dl
		aI = dm
		goto s
	}
	lj = eE + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = lj
	if lj != 0 {
		ax = da
		ay = db
		az = dc
		Y = dd
		aA = de
		aB = df
		aC = dg
		aD = dh
		aE = di
		aF = dj
		aG = dk
		aH = dl
		aI = dm
		goto s
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
	ax = da
	ay = db
	az = dc
	Y = dd
	aA = de
	aB = df
	aC = dg
	aD = dh
	aE = di
	aF = dj
	aG = dk
	aH = dl
	aI = dm
	goto s
bU:
	ma = m.G12
	if bp == ma {
		goto aI
	}
	mb = m.G11
	if bp == mb {
		goto aI
	}
	mc = m.G5
	if bp != mc {
		goto b9
	}
aI:
	md = m.G12
	eT = base.B2i32(bp == md)
ca:
	bq = 0
	if eT == bq {
		e = bq
		f = bq
		g = bq
		h = bq
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bp
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cp
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[117])))
	k = Fn7646(m, mf, b+212, -2147483647, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cp
	if k != 0 {
		goto cb
	}
	kL = cp
	kM = 0
	kN = 139
	goto bW
b9:
	eR = 0
	eS = m.Env.PyObject_IsTrue(m, bp)
	a = m.M
	if eR <= eS {
		eT = eS
		goto ca
	}
	kJ = eR
	kK = 138
	goto bV
h:
	kG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kG {
		goto aJ
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kH
	if kH != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aJ:
	kI = 0
	b8 = bW
	b9 = kI
	bk = bX
	aw = b
	ca = kI
	cb = bY
	cc = b4
	cd = bZ
	ce = b2
	bI = l
	c6 = b3
	cf = b1
	cg = 0
	ch = b5
	bl = b6
	ci = b0
	bm = b7
	goto E
aK:
	kF = 0
	bW = ku
	a0 = kv
	bX = kF
	bY = kw
	bZ = kx
	b0 = ky
	b1 = kz
	b2 = kA
	b3 = kB
	b4 = kC
	b5 = kD
	b6 = kF
	b7 = kE
	goto h
aL:
	ku = kk
	kv = kl
	kw = km
	kx = kn
	ky = ko
	kz = kp
	kA = kq
	kB = kr
	kC = ks
	kD = kt
	kE = 0
	goto aK
aM:
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
	bW = 0
	a0 = j7
	bX = j8
	bY = j9
	bZ = ka
	b0 = ki
	b1 = kd
	b2 = kb
	b3 = kc
	b4 = ke
	b5 = kg
	b6 = kh
	b7 = kj
	goto h
e:
	i = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = i
	if i != 0 {
		goto cc
	}
	hS = 0
	cY = e
	cZ = f
	c0 = g
	c1 = h
	c2 = 152
	c3 = bq
	c4 = hS
	c5 = hS
	goto D
cb:
	dG = 0
	w = dG
	x = dG
	r = dG
cd:
	ab = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(ab)+92))
	dH = mg
ce:
	aJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	if aJ == 0 {
		goto cf
	}
	mh = m.G5
	if aJ != mh {
		goto cg
	}
cf:
	eU = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if eU != 0 {
		dH = eU
		goto ce
	}
	dI = 0
	y = dI
	aK = dI
	z = dI
ch:
	eX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+112))
	if eY == 0 {
		goto ci
	}
	n = m.T0[eY].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if n != 0 {
		goto cj
	}
	Fn7748(m)
	a = m.M
	bz = ab + 92
i:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	al = bz
t:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = g4
	cG = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if cG == g4 {
		goto Y
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < g5 {
		goto Y
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = g6
	if g6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
Y:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	ny = m.G27
	if g8 == g7 {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g8)+4))
	am = *(*int32)(unsafe.Add(a, uint32(ny)))
	if aO == am {
		goto Z
	}
	nz = *(*int32)(unsafe.Add(a, uint32(am)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(nz)+84))
	if g9&67108864 == 0 {
		goto ck
	}
	nA = Fn7749(m, aO, am)
	a = m.M
	eh = nA
aN:
	if eh == 0 {
		goto u
	}
Z:
	he = m.G1
	Fn7649(m, he+17671, 142, he+1729)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(ab)+88))
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(ab)+88)) = hf
	if Z != 0 {
		goto cl
	}
	hg = *(*int32)(unsafe.Add(a, uint32(al)))
	nI = *(*int32)(unsafe.Add(a, uint32(hg)))
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(hg))) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cH
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cH
	ae = hf
	an = cH
	af = nI
j:
	if af == 0 {
		goto aa
	}
	hq = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < hq {
		goto aa
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = hr
	if hr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aa:
	hs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hs {
		goto aO
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ht
	if ht != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aO:
	hu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hu {
		goto aP
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hv
	if hv != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aP:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hw
	if ae == hw {
		goto ab
	}
	hx = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hx {
		goto ab
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hy
	if hy != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ab:
	hz = *(*int32)(unsafe.Add(a, uint32(al)))
	cI = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = aK
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hA
	if cI == hA {
		goto ac
	}
	hB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < hB {
		goto ac
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = hC
	if hC != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ac:
	if y == 0 {
		goto ad
	}
	hD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hD {
		goto ad
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hE
	if hE != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ad:
	if z == 0 {
		e = w
		f = x
		g = r
		h = k
		goto e
	}
	hF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hF {
		e = w
		f = x
		g = r
		h = k
		goto e
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hG
	if hG == 0 {
		hO = w
		hP = x
		hQ = r
		hR = z
		goto aQ
	}
	e = w
	f = x
	g = r
	h = k
	goto e
aQ:
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
	e = hO
	f = hP
	g = hQ
	h = k
	goto e
v:
	ed = ab + 92
	g2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g2 {
		bz = ed
		goto i
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = g3
	if g3 != 0 {
		bz = ed
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bz = ed
	goto i
aR:
	gX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gX {
		goto aS
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gY
	if gY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aS:
	gZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = gZ
	if bS == gZ {
		al = bT
		goto t
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < g0 {
		al = bT
		goto t
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = g1
	if g1 != 0 {
		al = bT
		goto t
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	al = bT
	goto t
aT:
	gR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gR {
		goto aU
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gS
	if gS != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aU:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = gT
	nu = Fn7734(m)
	a = m.M
	if nu != 0 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gQ
	gU = m.G1
	if aj != 0 {
		goto cn
	}
	gV = 21106
co:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gU + gV
	nv = m.G26
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, gU+41674, b+128)
	a = m.M
cm:
	gW = ab + 92
	if aj == 0 {
		bz = gW
		goto i
	}
	bS = gT
	bT = gW
	goto aR
k:
	a1 = A
	a2 = B
	a3 = bP
	a4 = k
	a5 = bQ
	a6 = bR
	goto c
cp:
	dP = m.Env.PyList_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = dP
	fD = 149
	mJ = m.G5
	if dP == 0 {
		bP = mJ
		bQ = fD
		bR = cr
		goto k
	}
	fE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fE {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = fE + 1
cq:
	mK = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	*(*int32)(unsafe.Add(a, uint32(mK))) = B
	dQ = 0
	mL = m.G5
	q = m.Env.PyList_New(m, dQ)
	a = m.M
	if q == dQ {
		bP = mL
		bQ = fD
		bR = dQ
		goto k
	}
	fF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mM = m.G37
	if fF == mM {
		goto cr
	}
	mN = m.G32
	if fF != mN {
		goto cs
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = k
	fG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fG {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = fG + 1
ct:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = fH
	fK = k
	dS = fH
cu:
	fL = 0
	ac = fK
	J = fL
	K = fL
cv:
	if dS != 0 {
		goto cw
	}
	mR = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mS = m.G37
	fM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if mR != mS {
		goto cx
	}
	if fM <= bs {
		goto w
	}
	mT = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	dT = *(*int32)(unsafe.Add(a, uint32(mT+bs<<2)))
	fN = *(*int32)(unsafe.Add(a, uint32(dT)))
	if fN < 1073741824 {
		dV = dT
		fP = fN
		goto aV
	}
	ct = dT
	dW = bs
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ct
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = dW + 1
	s = ct
cy:
	gb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	m7 = m.G32
	if gb == m7 {
		goto cz
	}
	m8 = m.G37
	if gb != m8 {
		goto cA
	}
	gc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gc != 2 {
		bM = gc
		goto aX
	}
	gd = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < ge {
		gf = gd
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = ge + 1
	m9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gf = m9
cB:
	dY = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(dY)))
	if gg <= 1073741823 {
		d1 = dY
		gn = gg
		gp = cv
		goto aY
	}
	d2 = dY
	d3 = cv
aZ:
	gq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gq {
		goto a0
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gr
	if gr != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	ad = d2
	bO = d3
ae:
	if J == 0 {
		goto af
	}
	gC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gC {
		goto af
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gD
	if gD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
af:
	if K == 0 {
		goto ag
	}
	gE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gE {
		goto ag
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gF
	if gF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	no = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if no <= d6 {
		goto cC
	}
	gG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gG {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = gG + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d6 + 1
	np = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(np+d6<<2))) = ad
cE:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ac = nr
	J = bO
	K = ad
	goto cv
cF:
	a1 = A
	a2 = B
	a3 = br
	a4 = k
	a5 = 147
	a6 = fC
	goto c
cg:
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eV {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eV + 1
cG:
	dJ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < eW {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = eW + 1
cH:
	mi = m.Env.PyException_GetTraceback(m, aJ)
	a = m.M
	y = dJ
	aK = aJ
	z = mi
	goto ch
a1:
	fu = 145
	cr = 0
	if I == cr {
		bP = r
		bQ = fu
		bR = cr
		goto k
	}
	fv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fv {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = fv + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = A
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = I
	br = m.Env.PyObject_VectorcallMethod(m, mG, b+208, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = br
	fw = *(*int32)(unsafe.Add(a, uint32(I)))
	if fw < 1073741824 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
ah:
	if br == 0 {
		bP = r
		bQ = fu
		bR = cr
		goto k
	}
	if r == 0 {
		goto ai
	}
	fA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fA {
		goto ai
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fB
	if fB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	mH = m.G5
	if br == mH {
		goto cp
	}
	fC = 0
	mI = m.Env.PyDict_SetItem(m, l, br, B)
	a = m.M
	if fC <= mI {
		w = A
		x = B
		r = br
		goto cd
	}
	goto cF
cK:
	mE = m.Env.PyObject_GetAttr(m, j, fs)
	a = m.M
	I = mE
	goto a1
ci:
	mz = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mz
	mA = m.G1
	mB = m.G13
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = m.Env.PyErr_Format(m, mC, mA+29486, b+32)
	a = m.M
	bz = ab + 92
	goto i
cj:
	eZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	mj = m.G32
	if eZ == mj {
		goto cL
	}
	mk = m.G37
	if eZ != mk {
		goto cM
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e0 != 2 {
		bJ = e0
		goto a2
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < e2 {
		e3 = e1
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = e2 + 1
	ml = *(*int32)(unsafe.Add(a, uint32(n)+12))
	e3 = ml
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cq
	dK = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < e4 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = e4 + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dK
	bL = cq
a3:
	fa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fa {
		A = bL
		goto aj
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fb
	if fb != 0 {
		A = bL
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	A = bL
aj:
	if w == 0 {
		goto ak
	}
	fg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < fg {
		goto ak
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fh
	if fh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ak:
	fi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = fi
	B = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if x == fi {
		goto al
	}
	fj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fj {
		goto al
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fk
	if fk != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
al:
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fl
	if y == fl {
		goto am
	}
	fm = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fm {
		goto am
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fn
	if fn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
am:
	if aK == 0 {
		goto an
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fo {
		goto an
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fp
	if fp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
an:
	if z == 0 {
		goto ao
	}
	fq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < fq {
		goto ao
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fr
	if fr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ao:
	mw = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[119])))
	mx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mx)+72))
	if ft == 0 {
		goto cK
	}
	my = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, j, fs)
	a = m.M
	I = my
	goto a1
cP:
	bS = dN
	bT = ab + 92
	goto aR
cM:
	E = m.Env.PyObject_GetIter(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = E
	if E == 0 {
		goto v
	}
	fc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fc {
		goto a4
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fd
	if fd != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
a4:
	mt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(mt)+112))
	aj = m.T0[dM].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aj
	if aj != 0 {
		goto cQ
	}
	gQ = 0
	goto aT
cR:
	bK = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = bK
	e8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < e8 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = e8 + 1
cS:
	dL = *(*int32)(unsafe.Add(a, uint32(n)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dL
	e9 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < e9 {
		bL = bK
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = e9 + 1
	bL = bK
	goto a3
a2:
	if bJ < 3 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	mm = m.G1
	mn = m.G26
	mo = *(*int32)(unsafe.Add(a, uint32(mn)))
	mp = m.Env.PyErr_Format(m, mo, mm+104471, b+96)
	a = m.M
	goto v
cL:
	e5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if e5 == 2 {
		goto cR
	}
	bJ = e5
	goto a2
cT:
	if bJ < 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bJ
	e6 = m.G1
	if bJ == 1 {
		goto cU
	}
	e7 = 21106
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e6 + e7
	mq = m.G26
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_Format(m, mr, e6+41674, b+112)
	a = m.M
	goto v
cU:
	e7 = 104795
	goto cV
cQ:
	dN = m.T0[dM].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = dN
	if dN == 0 {
		gQ = 1
		goto aT
	}
	mu = m.T0[dM].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	mv = Fn7744(m, mu)
	a = m.M
	if mv < 0 {
		goto cP
	}
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fe {
		goto a5
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ff
	if ff != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	A = aj
	goto aj
cJ:
	dO = fw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dO
	if dO == 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	fy = dO
cX:
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fz
	if fz != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto ah
cW:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	fx = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fx {
		goto ah
	}
	fy = fx
	goto cX
x:
	ec = 0
	kk = ec
	kl = cC
	km = A
	kn = cD
	ko = ec
	kp = ec
	kq = k
	kr = cE
	ks = B
	kt = cF
	goto aL
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = -1
	cs = m.Env.PyObject_GetIter(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cs
	fI = 149
	dR = 0
	mO = m.G5
	if cs == dR {
		cC = q
		cD = mO
		cE = fI
		cF = dR
		goto x
	}
	mP = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(mP)+112))
	mQ = m.G5
	if fJ == 0 {
		cC = q
		cD = mQ
		cE = fI
		cF = dR
		goto x
	}
	fK = cs
	dS = fJ
	goto cu
y:
	gK = 0
	ns = m.G5
	if aM == gK {
		gP = ns
		goto a6
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aM)))
	nt = m.G5
	if 1073741823 < gL {
		gP = nt
		goto a6
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gM
	gN = 149
	aN = 0
	gO = m.G5
	if gM != 0 {
		bW = aN
		a0 = q
		bX = bw
		bY = A
		bZ = gO
		b0 = aN
		b1 = aN
		b2 = k
		b3 = gN
		b4 = B
		b5 = aN
		b6 = bx
		b7 = by
		goto h
	}
	j7 = q
	j8 = bw
	j9 = A
	ka = gO
	kb = k
	kc = gN
	kd = aN
	ke = B
	kf = aM
	kg = aN
	kh = bx
	ki = aN
	kj = by
	goto aM
a7:
	gI = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < gI {
		bw = cx
		aM = cz
		bx = cA
		by = cB
		goto y
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = gJ
	if gJ != 0 {
		bw = cx
		aM = cz
		bx = cA
		by = cB
		goto y
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	bw = cx
	aM = cz
	bx = cA
	by = cB
	goto y
a8:
	if J == 0 {
		bw = d8
		aM = K
		bx = d9
		by = ea
		goto y
	}
	cx = d8
	cy = J
	cz = K
	cA = d9
	cB = ea
	goto a7
f:
	d8 = bu
	d9 = bv
	ea = 0
	goto a8
a9:
	gH = 0
	bu = gH
	bv = gH
	goto f
w:
	fR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fR {
		goto ba
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fS
	if fS != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ba:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fT
	if J == fT {
		goto ap
	}
	fU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fU {
		goto ap
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fV
	if fV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ap:
	if K == 0 {
		goto aq
	}
	fW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fW {
		goto aq
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fX
	if fX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+252))
	bt = m.Env.PyNumber_Add(m, cu, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bt
	mY = m.G5
	if bt != 0 {
		goto cY
	}
	cC = q
	cD = mY
	cE = 149
	cF = 0
	goto x
cw:
	dX = m.T0[dS].(func(*base.Module, int32) int32)(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = dX
	if dX != 0 {
		s = dX
		goto cy
	}
	fQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if fQ == 0 {
		goto w
	}
	mV = m.G27
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	mX = Fn7741(m, fQ, mW)
	a = m.M
	if mX == 0 {
		goto a9
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
aV:
	*(*int32)(unsafe.Add(a, uint32(dV))) = fP + 1
	mU = *(*int32)(unsafe.Add(a, uint32(b)+240))
	ct = dV
	dW = mU
	goto aW
cx:
	if fM <= bs {
		goto w
	}
	dU = *(*int32)(unsafe.Add(a, uint32(ac+bs<<2+16)))
	fO = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < fO {
		ct = dU
		dW = bs
		goto aW
	}
	dV = dU
	fP = fO
	goto aV
cY:
	fY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fY {
		goto bb
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = fZ
	if fZ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	f0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < f0 {
		goto bc
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = f1
	if f1 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bc:
	mZ = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[120])))
	m0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(m0)+72))
	if f3 == 0 {
		goto cZ
	}
	m1 = m.T0[f3].(func(*base.Module, int32, int32) int32)(m, j, f2)
	a = m.M
	aL = m1
c0:
	m3 = m.G5
	if aL != 0 {
		goto c1
	}
	bP = m3
	bQ = 149
	bR = 0
	goto k
cZ:
	m2 = m.Env.PyObject_GetAttr(m, j, f2)
	a = m.M
	aL = m2
	goto c0
c1:
	f4 = 0
	m4 = m.Env.PyDict_SetItem(m, l, aL, bt)
	a = m.M
	m5 = m.G5
	if !(f4 <= m4) {
		cC = aL
		cD = m5
		cE = 149
		cF = f4
		goto x
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < f5 {
		goto bd
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = f6
	if f6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bd:
	f7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	m6 = m.G5
	if 1073741823 < f7 {
		ga = m6
		goto c2
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = f8
	f9 = m.G5
	if f8 == 0 {
		hO = A
		hP = B
		hQ = f9
		hR = bt
		goto aQ
	}
	ga = f9
c2:
	e = A
	f = B
	g = ga
	h = k
	goto e
cA:
	F = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if F == 0 {
		goto a9
	}
	gs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < gs {
		goto be
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gt
	if gt != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
be:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = d4
	nh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(nh)+112))
	ak = m.T0[d5].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if ak == d4 {
		gu = d4
		goto c3
	}
	bN = m.T0[d5].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	if bN != 0 {
		goto c4
	}
	gu = 1
c3:
	gv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gv {
		goto bf
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gw
	if gw != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bf:
	gx = 0
	ni = Fn7734(m)
	a = m.M
	if ni != 0 {
		bu = gx
		bv = ak
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gu
	gy = m.G1
	if ak != 0 {
		goto c5
	}
	gz = 21106
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gy + gz
	nj = m.G26
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = m.Env.PyErr_Format(m, nk, gy+41674, b+80)
	a = m.M
	bu = gx
	bv = ak
	goto f
aY:
	*(*int32)(unsafe.Add(a, uint32(d1))) = gn + 1
	d2 = d1
	d3 = gp
	goto aZ
c7:
	cw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	gl = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < gl {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = gl + 1
c8:
	d0 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	gm = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741824 <= gm {
		d2 = d0
		d3 = cw
		goto aZ
	}
	d1 = d0
	gn = gm
	gp = cw
	goto aY
aX:
	if bM < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	na = m.G1
	nb = m.G26
	nc = *(*int32)(unsafe.Add(a, uint32(nb)))
	nd = m.Env.PyErr_Format(m, nc, na+104471, b+48)
	a = m.M
	gi = 0
	bu = gi
	bv = gi
	goto f
cz:
	gh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gh == 2 {
		goto c7
	}
	bM = gh
	goto aX
c9:
	dZ = 0
	if !(dZ <= bM) {
		bu = 0
		bv = dZ
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bM
	gj = m.G1
	if bM == 1 {
		goto da
	}
	gk = 21106
db:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gj + gk
	ne = m.G26
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	ng = m.Env.PyErr_Format(m, nf, gj+41674, b+64)
	a = m.M
	bu = 0
	bv = dZ
	goto f
da:
	gk = 104795
	goto db
c4:
	nm = m.T0[d5].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	nn = Fn7744(m, nm)
	a = m.M
	if nn < 0 {
		d8 = bN
		d9 = ak
		ea = F
		goto a8
	}
	gA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gA {
		ad = bN
		bO = ak
		goto ae
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gB
	if gB != 0 {
		ad = bN
		bO = ak
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ad = bN
	bO = ak
	goto ae
c5:
	gz = 104795
	goto c6
cC:
	nq = m.Env.PyList_Append(m, q, ad)
	a = m.M
	if nq == 0 {
		goto cE
	}
	d7 = 0
	cx = d7
	cy = bO
	cz = ad
	cA = d7
	cB = d7
	goto a7
a6:
	eb = 0
	bW = eb
	a0 = q
	bX = bw
	bY = A
	bZ = gP
	b0 = eb
	b1 = eb
	b2 = k
	b3 = 149
	b4 = B
	b5 = gK
	b6 = bx
	b7 = by
	goto h
cn:
	gV = 104795
	goto co
u:
	hH = *(*int32)(unsafe.Add(a, uint32(al)))
	cJ = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = aK
	if cJ == 0 {
		goto ar
	}
	hI = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < hI {
		goto ar
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = hJ
	if hJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ar:
	if y == 0 {
		goto as
	}
	hK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hK {
		goto as
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hL
	if hL != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
as:
	cK = 142
	bV = 0
	if z == bV {
		a1 = w
		a2 = x
		a3 = r
		a4 = k
		a5 = cK
		a6 = bV
		goto c
	}
	hM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hM {
		a1 = w
		a2 = x
		a3 = r
		a4 = k
		a5 = cK
		a6 = bV
		goto c
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hN
	if hN != 0 {
		a1 = w
		a2 = x
		a3 = r
		a4 = k
		a5 = cK
		a6 = bV
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	a1 = w
	a2 = x
	a3 = r
	a4 = k
	a5 = cK
	a6 = bV
	goto c
ck:
	nB = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(nB)+84))
	if -1 < nC {
		goto z
	}
	if -1 < g9 {
		goto z
	}
	nD = *(*int32)(unsafe.Add(a, uint32(aO)+84))
	if nD&1073741824 == 0 {
		goto z
	}
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(am)+87)))
	if nE&64 == 0 {
		goto z
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aO)+172))
	if ee == 0 {
		goto dc
	}
	ha = *(*int32)(unsafe.Add(a, uint32(ee)+8))
	if ha < 1 {
		goto u
	}
	ef = ee + 16
	hb = ha
dd:
	nF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if nF == am {
		goto Z
	}
	hc = hb + -1
	if hc == 0 {
		goto u
	}
	ef = ef + 4
	hb = hc
	goto dd
z:
	nH = m.Env.PyErr_GivenExceptionMatches(m, aO, am)
	a = m.M
	eh = nH
	goto aN
dc:
	eg = aO
de:
	if eg == 0 {
		goto df
	}
	hd = *(*int32)(unsafe.Add(a, uint32(eg)+128))
	if hd != am {
		eg = hd
		goto de
	}
	goto Z
df:
	nG = m.G19
	eh = base.B2i32(am == nG)
	goto aN
cl:
	G = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hh {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hh + 1
dg:
	H = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	if H == 0 {
		goto bg
	}
	hi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < hi {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = hi + 1
bg:
	hj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hj {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = hj + 1
dh:
	hk = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hk {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = hk + 1
di:
	hl = *(*int32)(unsafe.Add(a, uint32(al)))
	bU = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = Z
	hm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hm {
		goto bh
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hn
	if hn != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	if H == 0 {
		ae = 0
		an = G
		af = bU
		goto j
	}
dj:
	ho = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ho {
		ae = H
		an = G
		af = bU
		goto j
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = hp
	if hp != 0 {
		ae = H
		an = G
		af = bU
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	ae = H
	an = G
	af = bU
	goto j
bh:
	if H != 0 {
		goto dj
	}
	ae = 0
	an = G
	af = bU
	goto j
cc:
	hT = 0
	c = m.Env.PyList_New(m, hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = c
	if c == 0 {
		cY = e
		cZ = f
		c0 = g
		c1 = h
		c2 = 153
		c3 = 0
		c4 = i
		c5 = hT
		goto D
	}
	hU = 0
	d = m.Env.PyList_New(m, hU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = d
	if d == 0 {
		hV = 0
		O = hU
		P = e
		Q = f
		R = g
		S = h
		T = 154
		U = c
		V = hV
		W = i
		X = hV
		goto a
	}
	hW = 0
	aP = m.Env.PyList_New(m, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aP
	if aP == 0 {
		O = hW
		P = e
		Q = f
		R = g
		S = h
		T = 155
		U = c
		V = 0
		W = i
		X = d
		goto a
	}
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hX
	nJ = m.G1
	hY = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[121])))
	nK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	hZ = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if hZ == hX {
		goto dk
	}
	nL = m.T0[hZ].(func(*base.Module, int32, int32) int32)(m, j, hY)
	a = m.M
	ag = nL
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ag
	cL = 157
	h0 = 0
	if ag == h0 {
		goto bi
	}
	nN = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[122])))
	nO = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(nO)+72))
	if h2 == 0 {
		goto dm
	}
	nP = m.T0[h2].(func(*base.Module, int32, int32) int32)(m, ag, h1)
	a = m.M
	t = nP
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = t
	if t == 0 {
		goto bi
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < h3 {
		goto bj
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h4
	if h4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bj:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = h5
	nR = m.G5
	if t != nR {
		goto do
	}
	h6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h6 + 14935
	nS = m.G4
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_Format(m, nT, h6+104551, b)
	a = m.M
	O = h5
	P = e
	Q = f
	R = g
	S = h
	T = cL
	U = c
	V = 0
	W = i
	X = d
	goto a
dk:
	nM = m.Env.PyObject_GetAttr(m, j, hY)
	a = m.M
	ag = nM
	goto dl
bi:
	O = h0
	P = e
	Q = f
	R = g
	S = h
	T = cL
	U = c
	V = 0
	W = i
	X = d
	goto a
dm:
	nQ = m.Env.PyObject_GetAttr(m, ag, h1)
	a = m.M
	t = nQ
	goto dn
do:
	h7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	nV = m.G10
	nW = m.G1
	if h7 == nV {
		goto dp
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[123])))
	nX = m.G38
	if h7 != nX {
		goto dq
	}
dp:
	nY = m.Env.PyDict_Size(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = nY
	h9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < h9 {
		ao = t
		bA = 1
		goto l
	}
	ia = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = h9 + ia
	ao = t
	bA = ia
l:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ao
	if ao != 0 {
		ap = ao
		ie = bA
		goto bk
	}
	cY = e
	cZ = f
	c0 = g
	c1 = h
	c2 = cL
	c3 = c
	c4 = i
	c5 = d
	goto D
bk:
	ig = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ig {
		goto bl
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ih
	if ih != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bl:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cM
	L = cM
	N = cM
bm:
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+236))
	n3 = Fn7732(m, ap, n2, b+240, b+252, b+244, ie)
	a = m.M
	switch n3 + 1 {
	case 0:
		ey = L
		ez = 157
		eA = N
		goto bn
	case 1:
		goto dr
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if N == 0 {
		goto at
	}
	ii = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ii {
		goto at
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ij
	if ij != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
at:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+244))
	if L == 0 {
		goto au
	}
	ik = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ik {
		goto au
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = il
	if il != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	im = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < im {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = im + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = u
	n4 = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[120])))
	n5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	io = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if io == 0 {
		goto dt
	}
	n6 = m.T0[io].(func(*base.Module, int32, int32) int32)(m, j, in)
	a = m.M
	aS = n6
du:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aS
	if aS == 0 {
		goto A
	}
	ip = Fn7750(m, u, aS)
	a = m.M
	if ip < 0 {
		goto A
	}
	iq = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < iq {
		goto bo
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = ir
	if ir != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bo:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = is
	if ip == is {
		goto dv
	}
	n8 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[124])))
	n9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iu = *(*int32)(unsafe.Add(a, uint32(n9)+72))
	if iu == 0 {
		goto dw
	}
	oa = m.T0[iu].(func(*base.Module, int32, int32) int32)(m, j, it)
	a = m.M
	aT = oa
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = aT
	if aT == 0 {
		goto A
	}
	iv = Fn7750(m, u, aT)
	a = m.M
	if iv < 0 {
		goto A
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iw {
		goto bp
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = ix
	if ix != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = 0
	iy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iy {
		goto bq
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iz
	if iz != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bq:
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = iA
	if iv == iA {
		L = aR
		N = u
		goto bm
	}
	oc = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[125])))
	od = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(od)+72))
	if iC == 0 {
		goto dy
	}
	oe = m.T0[iC].(func(*base.Module, int32, int32) int32)(m, aR, iB)
	a = m.M
	aq = oe
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aq
	if aq != 0 {
		goto dA
	}
	j1 = 156
dB:
	cV = aR
	cW = j1
	cX = u
dC:
	j2 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < j2 {
		bH = cW
		aZ = cX
		goto av
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = j3
	if j3 != 0 {
		bH = cW
		aZ = cX
		goto av
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	bH = cW
	aZ = cX
av:
	j4 = 0
	if aZ == j4 {
		goto br
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < j5 {
		goto br
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = j6
	av = 0
	if j6 == av {
		j7 = ap
		j8 = av
		j9 = e
		ka = g
		kb = h
		kc = bH
		kd = c
		ke = f
		kf = aZ
		kg = i
		kh = av
		ki = d
		kj = av
		goto aM
	}
	bW = av
	a0 = ap
	bX = av
	bY = e
	bZ = g
	b0 = d
	b1 = c
	b2 = h
	b3 = bH
	b4 = f
	b5 = i
	b6 = av
	b7 = av
	goto h
bs:
	ap = aQ
	ie = 0
	goto bk
dq:
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ei
	if h8 == ei {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = t
	aQ = m.Env.PyObject_VectorcallMethod(m, h8, b+208, int32(-2147483647), int32(0))
	a = m.M
	if aQ != 0 {
		goto dE
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ej
	O = ej
	P = e
	Q = f
	R = g
	S = h
	T = cL
	U = c
	V = ej
	W = i
	X = d
	goto a
dD:
	n1 = m.Env.PyObject_GetIter(m, t)
	a = m.M
	ao = n1
	bA = ei
	goto l
dE:
	ib = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	nZ = m.G32
	if ib == nZ {
		goto bs
	}
	n0 = m.G37
	if ib == n0 {
		goto bs
	}
	ek = m.Env.PyObject_GetIter(m, aQ)
	a = m.M
	el = 0
	ic = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ic {
		ao = ek
		bA = el
		goto l
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = id
	if id != 0 {
		ao = ek
		bA = el
		goto l
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ao = ek
	bA = el
	goto l
bn:
	if ey == 0 {
		bH = ez
		aZ = eA
		goto av
	}
	cV = ey
	cW = ez
	cX = eA
	goto dC
A:
	ey = aR
	ez = 158
	eA = u
	goto bn
dr:
	iH = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < iH {
		goto bt
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = iI
	if iI != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bt:
	if L == 0 {
		goto aw
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < iJ {
		goto aw
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = iK
	if iK != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aw:
	if N == 0 {
		goto ax
	}
	iL = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < iL {
		goto ax
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = iM
	if iM != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ax:
	oj = m.G1
	iN = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[121])))
	o = *(*int32)(unsafe.Add(a, uint32(b)+248))
	ok = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(ok)+72))
	if iO == 0 {
		goto dF
	}
	ol = m.T0[iO].(func(*base.Module, int32, int32) int32)(m, j, iN)
	a = m.M
	ah = ol
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ah
	iP = 160
	en = 0
	if ah == en {
		O = o
		P = e
		Q = f
		R = g
		S = h
		T = iP
		U = c
		V = en
		W = i
		X = d
		goto a
	}
	on = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(on)+uint32(_consts[122])))
	oo = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oo)+72))
	if iR == 0 {
		goto dH
	}
	op = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, ah, iQ)
	a = m.M
	aU = op
dI:
	if aU == 0 {
		O = o
		P = e
		Q = f
		R = g
		S = h
		T = iP
		U = c
		V = en
		W = i
		X = d
		goto a
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iS {
		goto bu
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iT
	if iT != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bu:
	bB = m.Env.PySet_New(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bB
	if bB != 0 {
		goto dJ
	}
	cS = aU
	cT = 160
	cU = 0
ay:
	ku = o
	kv = cS
	kw = e
	kx = g
	ky = d
	kz = c
	kA = h
	kB = cT
	kC = f
	kD = i
	kE = cU
	goto aK
dt:
	n7 = m.Env.PyObject_GetAttr(m, j, in)
	a = m.M
	aS = n7
	goto du
m:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
	L = aR
	N = u
	goto bm
dv:
	iF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iF {
		goto m
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iG
	if iG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto m
dw:
	ob = m.Env.PyObject_GetAttr(m, j, it)
	a = m.M
	aT = ob
	goto dx
dy:
	of = m.Env.PyObject_GetAttr(m, aR, iB)
	a = m.M
	aq = of
	goto dz
dA:
	og = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	em = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if !(og <= em) {
		*(*int32)(unsafe.Add(a, uint32(aP)+8)) = em + 1
		oh = *(*int32)(unsafe.Add(a, uint32(aP)+12))
		*(*int32)(unsafe.Add(a, uint32(oh+em<<2))) = aq
		goto m
	}
	oi = m.Env.PyList_Append(m, aP, aq)
	a = m.M
	iD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iD {
		goto bv
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iE
	if iE != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bv:
	if oi == 0 {
		goto m
	}
	j1 = 155
	goto dB
dF:
	om = m.Env.PyObject_GetAttr(m, j, iN)
	a = m.M
	ah = om
	goto dG
dH:
	oq = m.Env.PyObject_GetAttr(m, ah, iQ)
	a = m.M
	aU = oq
	goto dI
dJ:
	iU = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iU {
		goto bw
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iV
	if iV != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bw:
	or = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[120])))
	os = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(os)+72))
	if iX == 0 {
		goto dK
	}
	ot = m.T0[iX].(func(*base.Module, int32, int32) int32)(m, j, iW)
	a = m.M
	ai = ot
dL:
	if ai != 0 {
		goto dM
	}
	O = o
	P = e
	Q = f
	R = g
	S = h
	T = 160
	U = c
	V = 0
	W = i
	X = d
	goto a
dK:
	ou = m.Env.PyObject_GetAttr(m, j, iW)
	a = m.M
	ai = ou
	goto dL
dM:
	ov = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[124])))
	ow = *(*int32)(unsafe.Add(a, uint32(j)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(ow)+72))
	if iZ == 0 {
		goto dN
	}
	ox = m.T0[iZ].(func(*base.Module, int32, int32) int32)(m, j, iY)
	a = m.M
	aV = ox
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aV
	eo = 160
	ep = 0
	if aV == ep {
		cS = ai
		cT = eo
		cU = ep
		goto ay
	}
	i0 = 0
	ar = m.Env.PySet_New(m, i0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ar
	if ar == i0 {
		cS = ai
		cT = eo
		cU = ep
		goto ay
	}
	i1 = 0
	oz = m.Env.PySet_Add(m, ar, ai)
	a = m.M
	if oz < i1 {
		cS = ai
		cT = eo
		cU = i1
		goto ay
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i2 {
		goto bx
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = i3
	if i3 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bx:
	i4 = 0
	oA = m.Env.PySet_Add(m, ar, aV)
	a = m.M
	if oA < i4 {
		goto by
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i5 {
		goto bz
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = i6
	if i6 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bz:
	v = m.Env.PyNumber_Subtract(m, bB, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = v
	if v == 0 {
		goto by
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < i7 {
		goto bA
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = i8
	if i8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < i9 {
		goto bB
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ja
	if ja != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bB:
	eq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = eq
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = eq
	oB = m.G5
	if aa != oB {
		goto dP
	}
	jb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = jb + 14935
	oC = m.G4
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, jb+104551, b+16)
	a = m.M
	O = o
	P = e
	Q = f
	R = g
	S = h
	T = 161
	U = c
	V = v
	W = i
	X = d
	goto a
dN:
	oy = m.Env.PyObject_GetAttr(m, j, iY)
	a = m.M
	aV = oy
	goto dO
by:
	ex = 0
	a7 = o
	a8 = i4
	a9 = ex
	ba = e
	bb = f
	bc = g
	bd = h
	be = 160
	bf = c
	bg = ex
	bh = i
	bi = d
	bj = ex
	goto d
dP:
	jc = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	oF = m.G10
	oG = m.G1
	if jc == oF {
		goto dQ
	}
	jd = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[123])))
	oH = m.G38
	if jc != oH {
		goto dR
	}
dQ:
	oI = m.Env.PyDict_Size(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = oI
	je = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < je {
		as = aa
		bC = 1
		goto n
	}
	jf = 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = je + jf
	as = aa
	bC = jf
n:
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = as
	if as != 0 {
		bD = as
		jj = bC
		goto bC
	}
	O = o
	P = e
	Q = f
	R = g
	S = h
	T = 161
	U = c
	V = v
	W = i
	X = d
	goto a
bC:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bD
	C = cO
	D = cO
bD:
	jk = 0
	oM = *(*int32)(unsafe.Add(a, uint32(b)+240))
	oN = Fn7732(m, bD, oM, b+236, b+252, b+248, jj)
	a = m.M
	switch oN + 1 {
	case 0:
		b8 = o
		b9 = C
		bk = jk
		aw = b
		ca = D
		cb = e
		cc = f
		cd = g
		ce = h
		bI = l
		c6 = 161
		cf = c
		cg = v
		ch = i
		bl = jk
		ci = d
		bm = cO
		goto E
	case 1:
		goto dS
	default:
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if C == 0 {
		goto az
	}
	jl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < jl {
		goto az
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jm
	if jm != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
az:
	jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jn
	bE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if D == jn {
		goto aA
	}
	jo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < jo {
		goto aA
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = jp
	if jp != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aA:
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = cP
	jq = 162
	jr = m.Env.PySequence_Contains(m, v, p)
	a = m.M
	if jr < cP {
		at = cP
		au = jq
		goto b
	}
	if jr == 1 {
		goto bE
	}
	js = 0
	jt = m.Env.PySequence_Contains(m, o, p)
	a = m.M
	if js <= jt {
		goto dT
	}
	ju = 0
	b8 = o
	b9 = p
	bk = ju
	aw = b
	ca = bE
	cb = e
	cc = f
	cd = g
	ce = h
	bI = l
	c6 = jq
	cf = c
	cg = v
	ch = i
	bl = js
	ci = d
	bm = ju
	goto E
bF:
	bD = aW
	jj = 0
	goto bC
dR:
	er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = er
	if jd == er {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aa
	aW = m.Env.PyObject_VectorcallMethod(m, jd, b+208, int32(-2147483647), int32(0))
	a = m.M
	if aW != 0 {
		goto dV
	}
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = cN
	a7 = o
	a8 = cN
	a9 = cN
	ba = e
	bb = f
	bc = g
	bd = h
	be = 161
	bf = c
	bg = v
	bh = i
	bi = d
	bj = cN
	goto d
dU:
	oL = m.Env.PyObject_GetIter(m, aa)
	a = m.M
	as = oL
	bC = er
	goto n
dV:
	jg = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	oJ = m.G32
	if jg == oJ {
		goto bF
	}
	oK = m.G37
	if jg == oK {
		goto bF
	}
	es = m.Env.PyObject_GetIter(m, aW)
	a = m.M
	et = 0
	jh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jh {
		as = es
		bC = et
		goto n
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ji
	if ji != 0 {
		as = es
		bC = et
		goto n
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	as = es
	bC = et
	goto n
b:
	kQ = o
	kR = p
	kS = at
	kT = b
	kU = bE
	kV = e
	kW = f
	kX = g
	kY = h
	kZ = l
	k0 = au
	k1 = c
	k2 = v
	k3 = i
	k4 = d
	k5 = 0
	goto bX
dW:
	at = j0
	au = 167
	goto b
aB:
	ew = 0
	jX = m.Env.PyDict_Contains(m, l, p)
	a = m.M
	if ew <= jX {
		goto dX
	}
	at = ew
	au = 165
	goto b
dS:
	jE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jE {
		goto bG
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = jF
	if jF != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
bG:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = jG
	oV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if oV == jG {
		goto dY
	}
	oW = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[124])))
	oX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if jI == 0 {
		goto dZ
	}
	oY = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, j, jH)
	a = m.M
	aY = oY
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = aY
	jJ = 172
	if aY == 0 {
		ev = jJ
		goto aC
	}
	jK = 0
	o0 = m.Env.PyDict_SetItem(m, l, aY, i)
	a = m.M
	if o0 < jK {
		a7 = o
		a8 = C
		a9 = D
		ba = e
		bb = f
		bc = g
		bd = h
		be = jJ
		bf = c
		bg = v
		bh = i
		bi = d
		bj = jK
		goto d
	}
	jL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jL {
		goto bH
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = jM
	if jM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
dY:
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o1 == 0 {
		goto d1
	}
	o2 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[126])))
	bF = Fn7643(m, o3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bF
	jN = 174
	if bF == 0 {
		ev = jN
		goto aC
	}
	jO = 0
	o4 = m.Env.PyDict_SetItem(m, l, bF, c)
	a = m.M
	if o4 < jO {
		a7 = o
		a8 = C
		a9 = D
		ba = e
		bb = f
		bc = g
		bd = h
		be = jN
		bf = c
		bg = v
		bh = i
		bi = d
		bj = jO
		goto d
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jP {
		goto bI
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jQ
	if jQ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
d1:
	o5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if o5 == 0 {
		goto d2
	}
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[127])))
	bG = Fn7643(m, o7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = bG
	jR = 176
	if bG == 0 {
		ev = jR
		goto aC
	}
	jS = 0
	o8 = m.Env.PyDict_SetItem(m, l, bG, d)
	a = m.M
	if o8 < jS {
		a7 = o
		a8 = C
		a9 = D
		ba = e
		bb = f
		bc = g
		bd = h
		be = jR
		bf = c
		bg = v
		bh = i
		bi = d
		bj = jS
		goto d
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < jT {
		goto bJ
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = jU
	if jU != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = 0
d2:
	jV = *(*int32)(unsafe.Add(a, uint32(l)))
	if jV <= 1073741823 {
		goto d3
	}
	ax = o
	ay = C
	az = l
	Y = b
	aA = D
	aB = e
	aC = f
	aD = g
	aE = h
	aF = c
	aG = v
	aH = i
	aI = d
	goto s
d4:
	jD = 0
	oU = m.Env.PyDict_SetItem(m, i, p, bE)
	a = m.M
	if jD <= oU {
		C = p
		D = bE
		goto bD
	}
	at = jD
	au = 169
	goto b
bE:
	oO = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[128])))
	oP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(oP)+72))
	if jw == 0 {
		goto d5
	}
	oQ = m.T0[jw].(func(*base.Module, int32, int32) int32)(m, j, jv)
	a = m.M
	aX = oQ
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = aX
	jx = 163
	if aX == 0 {
		at = cP
		au = jx
		goto b
	}
	eu = 0
	jy = m.Env.PySequence_Contains(m, aX, p)
	a = m.M
	if jy < eu {
		at = eu
		au = jx
		goto b
	}
	jz = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jz {
		goto bK
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jA
	if jA != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = 0
	if jy != 1 {
		goto aB
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jB <= cQ {
		goto bL
	}
	if cQ <= jB>>1 {
		goto bL
	}
	jC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jC {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jC + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cQ + 1
	oS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(oS+cQ<<2))) = p
	goto aB
dT:
	if jt != 1 {
		goto d4
	}
	goto bE
d5:
	oR = m.Env.PyObject_GetAttr(m, j, jv)
	a = m.M
	aX = oR
	goto d6
bL:
	oT = m.Env.PyList_Append(m, c, p)
	a = m.M
	if oT != -1 {
		goto aB
	}
	at = eu
	au = 164
	goto b
aC:
	a7 = o
	a8 = C
	a9 = D
	ba = e
	bb = f
	bc = g
	bd = h
	be = ev
	bf = c
	bg = v
	bh = i
	bi = d
	bj = 0
	goto d
dZ:
	oZ = m.Env.PyObject_GetAttr(m, j, jH)
	a = m.M
	aY = oZ
	goto d0
d3:
	jW = jV + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = jW
	da = o
	db = C
	dc = l
	dd = b
	de = D
	df = e
	dg = f
	dh = g
	di = h
	eD = l
	dj = c
	eE = jW
	dk = v
	dl = i
	dm = d
	goto aH
dX:
	if jX != 1 {
		goto bM
	}
	jY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if jY <= cR {
		goto bN
	}
	if cR <= jY>>1 {
		goto bN
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jZ {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = jZ + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cR + 1
	o9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(o9+cR<<2))) = p
bM:
	j0 = 0
	pb = m.Env.PyDict_SetItem(m, l, p, bE)
	a = m.M
	if j0 <= pb {
		C = p
		D = bE
		goto bD
	}
	goto dW
bN:
	pa = m.Env.PyList_Append(m, d, p)
	a = m.M
	if pa != -1 {
		goto bM
	}
	at = ew
	au = 166
	goto b
br:
	kk = j4
	kl = ap
	km = e
	kn = g
	ko = d
	kp = c
	kq = h
	kr = bH
	ks = f
	kt = i
	goto aL
bY:
	pc = *(*int32)(unsafe.Add(a, uint32(bI)))
	da = b8
	db = b9
	dc = 0
	dd = aw
	de = ca
	df = cb
	dg = cc
	dh = cd
	di = ce
	eD = bI
	dj = cf
	eE = pc
	dk = cg
	dl = ch
	dm = ci
	goto aH
}
func Fn9090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	pM = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = pM
	s2 = *(*int64)(unsafe.Add(a, uint32(gl)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s2
	s3 = *(*int64)(unsafe.Add(a, uint32(gl)+uint32(_consts[131])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dh + 40138
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dh + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dh + 21106
	pP = m.G13
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)))
	pR = m.Env.PyErr_Format(m, pQ, dh+104387, b+48)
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
	Fn8910(m, pJ+40065, 438, pJ+1306)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gg + 40138
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gg + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gg + 21106
	sZ = m.G13
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)))
	s1 = m.Env.PyErr_Format(m, s0, gg+104387, b+80)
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
	Fn8910(m, iJ+40065, 440, iJ+1306)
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
	pT = Fn9038(m, l3, is, b+128, gw, b+112, l2, dg, pS+40138, gw)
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
	pO = Fn9038(m, l3, is, b+128, gr, b+112, l2, dg, pN+40138, gr)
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
	pZ = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[132])))
	gA = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[133])))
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
	p5 = m.G22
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
	n = Fn8906(m, cA, iS, iT, gD)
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
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[134])))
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
	p8 = m.G10
	p9 = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[135])))
	if i1 == p8 {
		goto bP
	}
	qa = m.G38
	if i1 != qa {
		goto bQ
	}
bP:
	qb = Fn9076(m, af, i2)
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
	Fn8910(m, oY+40065, fZ, oY+1306)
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
	Fn8910(m, o0+40065, f4, o0+1306)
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
	iN = Fn8913(m, gA)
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
	sU = Fn9056(m)
	a = m.M
	if sU != 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dC
	sV = m.G1
	sW = m.G26
	sX = *(*int32)(unsafe.Add(a, uint32(sW)))
	sY = m.Env.PyErr_Format(m, sX, sV+41674, b+32)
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
	qd = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qd
	qe = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[137])))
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
	qf = m.G37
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
	qk = m.G37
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
	sb = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[138])))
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
	sd = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[134])))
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
	sf = *(*int32)(unsafe.Add(a, uint32(se)+uint32(_consts[139])))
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
	qo = Fn8934(m, jq, qn)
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
	qr = m.G10
	qs = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[140])))
	if jB == qr {
		goto cs
	}
	qt = m.G38
	if jB != qt {
		goto ct
	}
cs:
	qu = Fn9076(m, aL, jC)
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
	Fn8880(m, me)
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
	rC = m.G10
	rD = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[141])))
	if lj == rC {
		goto cz
	}
	rE = m.G38
	if lj != rE {
		goto cA
	}
cz:
	rF = Fn9076(m, d, lk)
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
	qF = m.G10
	qG = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[140])))
	if jO == qF {
		goto cF
	}
	qH = m.G38
	if jO != qH {
		goto cG
	}
cF:
	qI = Fn9076(m, j, jP)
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
	Fn8880(m, a4)
	a = m.M
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gP
	qy = m.G1
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	I = Fn8906(m, qz, b+132, -2147483647, gP)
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
	qA = m.G12
	if I == qA {
		goto aN
	}
	qB = m.G11
	if I == qB {
		goto aN
	}
	qC = m.G5
	if I != qC {
		goto cL
	}
aN:
	qD = m.G12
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
	jM = Fn9030(m, f, 0)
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
	qK = m.G12
	if G == qK {
		goto aO
	}
	qL = m.G11
	if G == qL {
		goto aO
	}
	qM = m.G5
	if G != qM {
		goto cM
	}
aO:
	qN = m.G12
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
	qO = m.G10
	qP = m.G1
	jZ = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[141])))
	if jY == qO {
		goto cP
	}
	qQ = m.G38
	if jY != qQ {
		goto cQ
	}
cP:
	qR = Fn9076(m, d, jZ)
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
	qT = m.G10
	qU = m.G1
	j1 = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[143])))
	if j0 == qT {
		goto cT
	}
	qV = m.G38
	if j0 != qV {
		goto cU
	}
cT:
	qW = Fn9076(m, d, j1)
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
	qY = m.G10
	qZ = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[144])))
	if j2 == qY {
		goto cX
	}
	q0 = m.G38
	if j2 != q0 {
		goto cY
	}
cX:
	q1 = Fn9076(m, d, j3)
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
	q3 = m.G10
	q4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(q4)+uint32(_consts[145])))
	if j4 == q3 {
		goto c1
	}
	q5 = m.G38
	if j4 != q5 {
		goto c2
	}
c1:
	q6 = Fn9076(m, j, j5)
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
	rd = m.G10
	re = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[146])))
	if ke == rd {
		goto c7
	}
	rf = m.G38
	if ke != rf {
		goto c8
	}
c7:
	rg = Fn9076(m, j, kf)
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
	q8 = m.G10
	q9 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[147])))
	if j7 == q8 {
		goto db
	}
	ra = m.G38
	if j7 != ra {
		goto dc
	}
db:
	rb = Fn9076(m, j, j8)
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
	ri = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[149])))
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
	rk = m.G10
	rl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[150])))
	if kl == rk {
		goto df
	}
	rm = m.G38
	if kl != rm {
		goto dg
	}
df:
	rn = Fn9076(m, d, km)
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
	rp = m.G10
	rq = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[151])))
	if kn == rp {
		goto dj
	}
	rr = m.G38
	if kn != rr {
		goto dk
	}
dj:
	rs = Fn9076(m, d, ko)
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
	ru = m.G10
	rv = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[152])))
	if kp == ru {
		goto dn
	}
	rw = m.G38
	if kp != rw {
		goto do
	}
dn:
	rx = Fn9076(m, d, kq)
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
	rA = m.G22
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
	aN = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[153])))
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
	Fn8880(m, dq)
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
	rH = m.G10
	rI = m.G1
	lm = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[143])))
	if ll == rH {
		goto dy
	}
	rJ = m.G38
	if ll != rJ {
		goto dz
	}
dy:
	rK = Fn9076(m, d, lm)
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
	rR = m.G10
	rS = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[150])))
	if lt == rR {
		goto dE
	}
	rT = m.G38
	if lt != rT {
		goto dF
	}
dE:
	rU = Fn9076(m, d, lu)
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
	rM = m.G10
	rN = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[144])))
	if lo == rM {
		goto dI
	}
	rO = m.G38
	if lo != rO {
		goto dJ
	}
dI:
	rP = Fn9076(m, d, lp)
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
	r7 = m.G22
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
	aQ = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[154])))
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
	rW = m.G10
	rX = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[151])))
	if lv == rW {
		goto dQ
	}
	rY = m.G38
	if lv != rY {
		goto dR
	}
dQ:
	rZ = Fn9076(m, d, lw)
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
	r1 = m.G10
	r2 = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[152])))
	if lx == r1 {
		goto dU
	}
	r3 = m.G38
	if lx != r3 {
		goto dV
	}
dU:
	r4 = Fn9076(m, d, ly)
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
	Fn8880(m, ds)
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
	sh = m.G37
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
	sz = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sz
	sA = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[149])))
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
	dC = ss + 21106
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
	so = m.Env.PyErr_Format(m, sn, sl+104471, b)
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
	mN = 21106
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mM + mN
	sp = m.G26
	sq = *(*int32)(unsafe.Add(a, uint32(sp)))
	sr = m.Env.PyErr_Format(m, sq, mM+41674, b+16)
	a = m.M
	hG = hz
	hH = mL
	goto S
ef:
	mN = 104795
	goto eg
d9:
	su = m.G1
	m0 = 0
	aR = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if aR == 0 {
		dC = su + 104795
		dD = 1
		dE = m0
		dF = 0
		goto p
	}
	sv = m.G1
	a9 = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if a9 == 0 {
		dC = sv + 21106
		dD = 2
		dE = m0
		dF = aR
		goto p
	}
	sw = m.G1
	cM = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if cM == 0 {
		dC = sw + 21106
		dD = 3
		dE = a9
		dF = aR
		goto p
	}
	m1 = 0
	sx = m.T0[cL].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	sy = Fn9059(m, sx, 4)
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
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[155])))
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
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[145])))
	sF = m.Env.PyDict_SetItem(m, w, sE, O)
	a = m.M
	if sF < ns {
		ba = ns
		bb = cN
		goto a
	}
	nt = 0
	sG = m.G1
	sH = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[146])))
	sI = m.Env.PyDict_SetItem(m, w, sH, Q)
	a = m.M
	if sI < nt {
		ba = nt
		bb = cN
		goto a
	}
	nu = 0
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[147])))
	sL = m.Env.PyDict_SetItem(m, w, sK, P)
	a = m.M
	if sL < nu {
		ba = nu
		bb = cN
		goto a
	}
	nv = 0
	sM = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(sM)+uint32(_consts[140])))
	sO = m.Env.PyDict_SetItem(m, w, sN, R)
	a = m.M
	if sO < nv {
		ba = nv
		bb = cN
		goto a
	}
	hD = 0
	sP = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[148])))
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
