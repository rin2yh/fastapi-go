//go:build !arm64 && !amd64

package p42

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p41"
	"unsafe"
)

func Fn508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var as, kV, b, ed, ee, kW, ef, eg, kX, c1, kY, aY, eh, ei, kZ, k0 int32
	var k1, ej, c2, at, k2, ek, k3, el, k4, k5, G, em, en, eo, k6, k7 int32
	var bW, c3, ep, eq, er, es, et, aZ, eu, ev, k8, k9, la, lb, ew, lc int32
	var bX, ex, ey, ez, eA, eB, bY, eC, eD, ld, le, lf, lg, H, c4, lh int32
	var li, bZ, c5, eE, eF, eG, eH, a0, c6, eI, eJ, lj, lk, aI, eK, eL int32
	var c7, b0, eM, eN, ll, lm, b1, eO, eP, eQ, eR, eS, ln, c8, lo, a1 int32
	var eT, eU, lp, lq, lr, ls, lt, eV, j, eW, lu, c9, lv, a2, eX, eY int32
	var lw, lx, ly, eZ, lz, da, lA, e0, e1, au, e2, lB, lC, e3, lD, lE int32
	var lF, ai, lG, e4, a3, e5, e6, e7, lH, db, lI, a4, e8, e9, lJ, lK int32
	var lL, fa, lM, dc, lN, fb, lO, lP, b2, dd, fc, fd, fe, ff, fg, a5 int32
	var fh, fi, fj, lQ, b3, fk, fl, fm, fn, de, fo, fp, df, fq, fr, fs int32
	var lR, lS, a6, o, lT, ft, lU, fu, lV, d, lW, lX, lY, lZ, fv, fw int32
	var fx, fy, fz, av, a7, l8, fA, dg, fB, y, fC, z, D, A, l9, fD int32
	var a8, fE, a9, e, B, C, f, aw, fF, ma, k, fG, fH, h, fI, fJ int32
	var dh, fK, mb, di, mc, ba, fL, fM, md, me, mf, fN, I, mg, mh, b4 int32
	var dj, fO, fP, fQ, fR, fS, bb, fT, fU, fV, mi, b5, fW, fX, fY, fZ int32
	var aJ, f0, J, mj, mk, ml, mm, f1, f2, f3, f4, l, f5, f6, mn, mo int32
	var mp, f7, mq, mr, ms, mt, mu, mv, mw, f8, f9, ga, mx, b6, gb, gc int32
	var gd, my, b7, ge, gf, gg, mz, mA, mB, mC, gh, gi, gj, b8, mD, mE int32
	var K, b9, mF, mG, aK, mH, mI, aL, aM, gk, gl, dk, dl, gm, gn, bc int32
	var ca, ax, cb, gp, aN, gq, gr, gs, gt, gu, gv, gw, mJ, mK, mL, gx int32
	var gy, dm, mM, mN, L, gz, mO, mP, aO, bd, gA, gB, dn, do, gC, gD int32
	var ay, be, cc, cd, gE, az, gF, gG, dp, dq, mQ, mR, N, mS, mT, ce int32
	var cf, gH, gI, gJ, gK, gL, bf, dr, gM, mU, aj, gN, c, gO, gP, gQ int32
	var gR, gS, gT, mV, mW, gU, gV, cg, gW, mX, ds, ch, gX, mY, gY, ci int32
	var gZ, g0, bg, mZ, m0, m1, m2, dt, g1, g2, m3, m4, m5, bh, g3, bi int32
	var g4, bj, g5, bk, bl, bm, g6, g7, n, g8, g9, m6, cj, bn, m7, bo int32
	var m8, bp, m9, ha, na, nb, hb, hc, hd, he, hf, hg, i, ak, g, bq int32
	var nc, nd, ne, nf, ck, hh, hi, hj, ng, nh, ni, nj, nk, nl, nm, hk int32
	var cl, nn, hl, no, np, du, dv, hm, hn, dw, dx, ho, hp, cm, cn, hq int32
	var co, cp, hr, hs, ht, hu, hv, hw, cq, cr, dy, dz, dA, dB, dC, hx int32
	var hy, hz, nq, nr, ns, nt, nu, hA, al, am, dD, aP, aQ, br, bs, bt int32
	var cs, hB, hC, hD, bu, hE, hF, hG, hH, nv, dE, nw, bv, hI, hJ, nx int32
	var ny, nz, hK, dF, aA, nA, hL, nB, hM, nC, nD, O, ct, hN, hO, dG int32
	var nE, hP, nF, nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, bw, aB, hQ int32
	var nQ, nR, nS, hR, aR, hS, hT, nT, nU, nV, aS, bx, hU, hV, dH, dI int32
	var hW, hX, an, aC, cu, cv, nW, nX, hY, by, hZ, h0, h1, h2, h3, h4 int32
	var dJ, h5, h6, nY, nZ, aD, n0, dK, aE, n1, h7, dL, h8, dM, h9, n2 int32
	var P, aT, Q, ia, n3, n4, ib, ic, cw, id, n5, ie, dN, ig, ih, bz int32
	var dO, n6, n7, n8, n9, dP, ii, ij, oa, ob, oc, bA, ik, dQ, il, p int32
	var od, dR, aF, im, oe, of, in, io, E, ip, iq, ir, is, it, iu, iv int32
	var iw, ix, iy, iz, iA, iB, iC, dS, og, oh, iD, iE, cx, iF, iG, oi int32
	var iH, iI, iJ, iK, oj, iL, iM, iN, ok, iO, cy, cz, iP, ol, iQ, om int32
	var bB, iR, iS, bC, iT, iU, iV, iW, on, iX, iY, oo, op, oq, ao, ap int32
	var cA, iZ, i0, R, aU, i1, cB, i2, i3, i4, cC, i5, i6, i7, i8, i9 int32
	var ja, jb, or, cD, aG, aq, os, jc, ot, ou, ov, ow, ox, dT, jd, dU int32
	var je, oy, jf, dV, jg, oz, oA, dW, jh, aV, ji, jj, jk, oB, dX, oC int32
	var bD, jl, jm, oD, oE, oF, jn, S, oG, oH, aW, bE, jo, jp, dY, dZ int32
	var jq, jr, aH, cE, cF, cG, oI, oJ, js, bF, cH, jt, ju, jv, jw, jx int32
	var jy, jz, bG, jA, cI, jB, jC, jD, T, d0, oK, jE, jF, jG, d1, jH int32
	var bH, jI, d2, jJ, jK, bI, bJ, jL, jM, jN, cJ, jO, jP, jQ, jR, jS int32
	var jT, aX, cK, cL, oL, oM, cM, jU, jV, jW, jX, jY, jZ, d3, ar, j0 int32
	var cN, j1, j2, j3, j4, bK, j5, j6, q, r, j7, j8, j9, cO, d4, d5 int32
	var d6, d7, d8, d9, ea, eb, ec, ka, kb, s, t, u, v, kc, kd, ke int32
	var kf, kg, cP, cQ, cR, cS, cT, cU, F, U, V, w, x, W, X, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, cV, kh, ki, cW, kj, kk, cX int32
	var kl, km, kn, ko, kp, kq, cY, kr, ks, kt, cZ, c0, ku, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, bV, kv, kw, kx, ky, kz, kA, kB, kC int32
	var kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ, kR, kS int32
	var kT, kU int32
	_, _, _, _, _, _, _ = m2, m5, nu, n9, oc, oq, oM
	as = 0
	kV = m.G0
	b = kV - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	ed = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ed {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ed + 1
bC:
	ee = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ee {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ee + 1
bD:
	kW = m.G5
	if l6 == kW {
		goto bE
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ef
	eg = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[0])))
	c1 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	kY = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kX, c1, kY)
	a = m.M
	if aY == ef {
		goto bF
	}
	eh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < eh {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = eh + 1
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aY
	at = aY
bH:
	k2 = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[2])))
	k3 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	el = *(*int32)(unsafe.Add(a, uint32(k3)+72))
	if el == 0 {
		goto bI
	}
	k4 = m.T0[el].(func(*base.Module, int32, int32) int32)(m, at, ek)
	a = m.M
	G = k4
bJ:
	em = 1002
	if G == 0 {
		kb = em
		goto at
	}
	en = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < en {
		goto au
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = eo
	if eo != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	k6 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	k7 = m.G21
	if k6 == k7 {
		goto bK
	}
	et = 0
	aZ = G
	eu = b + 100
	ev = -2147483646
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = et
	k8 = m.G26
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k9
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lb
	ew = 0
	lc = Fn255(m, aZ, eu, ev, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lc
	bX = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bX == ew {
		goto o
	}
	ex = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ex {
		goto o
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ey
	if ey != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
o:
	ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ez
	eA = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eA {
		goto av
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eB
	if eB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
av:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bY == 0 {
		s = l2
		t = l5
		u = ez
		v = em
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < eC {
		goto aw
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = eD
	if eD != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
bE:
	ld = m.G5
	if l2 == ld {
		goto bM
	}
	le = m.G5
	if l1 == le {
		goto bN
	}
	lf = m.G1
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[4])))
	H = Fn254(m, lg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = H
	c4 = 1006
	if H == 0 {
		kb = c4
		goto at
	}
	lh = *(*int32)(unsafe.Add(a, uint32(H)+4))
	li = m.G21
	if lh == li {
		goto bO
	}
	a0 = H
	c6 = 0
	eI = b + 100
	eJ = -2147483647
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lk
	aI = Fn255(m, a0, eI, eJ, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aI
	Fn235(m, c6)
	a = m.M
	eK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eK {
		goto ax
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eL
	if eL != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
ax:
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c7
	if aI == c7 {
		s = l2
		t = l5
		u = c7
		v = c4
		goto b
	}
	b0 = 0
	Fn304(m, aI, b0, b0, b0)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eM {
		goto ay
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eN
	if eN != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	s = l2
	t = l5
	u = b0
	v = c4
b:
	kc = s
	kd = t
	ke = u
	kf = 0
	kg = v
bQ:
	cP = kc
	cQ = kd
	cR = ke
	cS = kf
	cT = kg
	cU = 0
p:
	F = 0
	U = cP
	V = cQ
	w = cR
	x = cS
	W = F
	X = cT
	Y = F
	Z = F
	aa = F
	ab = F
	ac = cU
	ad = F
	ae = F
	af = F
	ag = F
	ah = F
c:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cV == 0 {
		goto q
	}
	kh = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kh {
		goto q
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = ki
	if ki != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
q:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cW == 0 {
		goto r
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kj {
		goto r
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kk
	if kk != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
r:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cX == 0 {
		goto s
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < kl {
		goto s
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = km
	if km != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
s:
	if x == 0 {
		goto t
	}
	kn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < kn {
		goto t
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ko
	if ko != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if w == 0 {
		goto u
	}
	kp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kp {
		goto u
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kq
	if kq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cY == 0 {
		goto v
	}
	kr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kr {
		goto v
	}
	ks = kr + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = ks
	if ks != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
v:
	kt = m.G1
	Fn269(m, kt+43948, X, kt+2151)
	a = m.M
	cZ = U
	c0 = V
	ku = 0
	bL = W
	bM = Y
	bN = Z
	bO = aa
	bP = ab
	bQ = ac
	bR = ad
	bS = ae
	bT = af
	bU = ag
	bV = ah
bR:
	if bV == 0 {
		goto w
	}
	kv = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < kv {
		goto w
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = kw
	if kw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
w:
	if bU == 0 {
		goto x
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < kx {
		goto x
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ky
	if ky != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
x:
	if bO == 0 {
		goto y
	}
	kz = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kz {
		goto y
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kA
	if kA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
y:
	if bN == 0 {
		goto z
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kB {
		goto z
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kC
	if kC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
z:
	if bM == 0 {
		goto A
	}
	kD = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kD {
		goto A
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kE
	if kE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
A:
	if bP == 0 {
		goto B
	}
	kF = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kF {
		goto B
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kG
	if kG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
B:
	if bL == 0 {
		goto C
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kH {
		goto C
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = kI
	if kI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
C:
	if bT == 0 {
		goto D
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kJ {
		goto D
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kK
	if kK != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
D:
	if bS == 0 {
		goto E
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < kL {
		goto E
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kM
	if kM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
E:
	if bR == 0 {
		goto F
	}
	kN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < kN {
		goto F
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kO
	if kO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
F:
	if bQ == 0 {
		goto G
	}
	kP = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kP {
		goto G
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kQ
	if kQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
G:
	kR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kR {
		goto az
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kS
	if kS != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
az:
	kT = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < kT {
		goto aA
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = kU
	if kU != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
aA:
	m.G0 = b + 160
	return ku
at:
	s = l2
	t = l5
	u = 0
	v = kb
	goto b
bF:
	ei = m.Env.PyErr_Occurred(m)
	a = m.M
	if ei == 0 {
		goto aB
	}
	kZ = m.G16
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_GivenExceptionMatches(m, ei, k0)
	a = m.M
	if k1 != 0 {
		goto bS
	}
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ej
	s = l2
	t = l5
	u = ej
	v = 1002
	goto b
aB:
	c2 = Fn272(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2
	if c2 != 0 {
		at = c2
		goto bH
	}
	s = l2
	t = l5
	u = 0
	v = 1002
	goto b
bS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bI:
	k5 = m.Env.PyObject_GetAttr(m, at, ek)
	a = m.M
	G = k5
	goto bJ
bK:
	bW = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	c3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ep = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ep {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = ep + 1
bT:
	eq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < eq {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = eq + 1
bU:
	er = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < er {
		goto aC
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = es
	if es != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aC:
	et = bW
	aZ = c3
	eu = b + 96
	ev = 3
	goto bL
aD:
	s = ka
	t = l5
	u = 0
	v = 1010
	goto b
g:
	lW = m.G9
	if l5 == lW {
		goto aE
	}
	lX = m.G10
	if l5 == lX {
		goto aE
	}
	lY = m.G5
	if l5 != lY {
		goto bV
	}
aE:
	lZ = m.G9
	fx = base.B2i32(l5 == lZ)
bW:
	if fx == 0 {
		goto bX
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fy {
		y = l5
		goto bY
	}
	fz = fy + 1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fz
	fA = l5
	dg = fz
bZ:
	if 1073741823 < dg {
		goto aF
	}
	fB = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fB
	if fB != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
aF:
	y = fA
bY:
	fC = 0
	z = m.Env.PyDict_New(m)
	a = m.M
	if z != 0 {
		goto b0
	}
	s = d
	t = y
	u = fC
	v = 1014
	goto b
bM:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eR
	eS = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[0])))
	c8 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[6])))
	lo = *(*int32)(unsafe.Add(a, uint32(c8)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, ln, c8, lo)
	a = m.M
	if a1 == eR {
		goto b1
	}
	eT = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eT {
		j = a1
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = eT + 1
	j = a1
aG:
	eW = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[0])))
	c9 = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[7])))
	lv = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lu, c9, lv)
	a = m.M
	if a2 == 0 {
		goto b2
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eX {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = eX + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a2
	au = a2
b4:
	e2 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	lB = m.G11
	lC = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[8])))
	if e2 == lB {
		goto b5
	}
	lD = m.G33
	if e2 != lD {
		goto b6
	}
b5:
	lE = Fn415(m, au, e3)
	a = m.M
	ai = lE
b7:
	lG = m.G5
	e4 = 0
	a3 = 1010
	if ai != 0 {
		goto b8
	}
	cP = lG
	cQ = l5
	cR = 0
	cS = j
	cT = a3
	cU = e4
	goto p
bN:
	ll = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(ll)+87)))
	if lm&4 != 0 {
		d = l2
		goto g
	}
	b1 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b1
	if b1 != 0 {
		goto b9
	}
	s = l2
	t = l5
	u = 0
	v = 1008
	goto b
bO:
	bZ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < eE {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = eE + 1
ca:
	eF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < eF {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = eF + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bZ
	eG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eG {
		goto aH
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eH
	if eH != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aH:
	a0 = bZ
	c6 = c5
	eI = b + 96
	eJ = 2
	goto bP
b9:
	eO = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eO {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eO + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b1)+16)) = l2
	eP = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eP {
		goto aI
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = eQ
	if eQ != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	d = b1
	goto g
b1:
	eU = m.Env.PyErr_Occurred(m)
	a = m.M
	if eU == 0 {
		goto cd
	}
	lp = m.G16
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	lr = m.G5
	ls = m.Env.PyErr_GivenExceptionMatches(m, eU, lq)
	a = m.M
	if ls == 0 {
		ka = lr
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	lt = m.G5
	eV = Fn272(m, c8)
	a = m.M
	if eV == 0 {
		ka = lt
		goto aD
	}
	j = eV
	goto aG
b2:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY == 0 {
		goto aJ
	}
	lw = m.G16
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	ly = m.Env.PyErr_GivenExceptionMatches(m, eY, lx)
	a = m.M
	if ly != 0 {
		goto ce
	}
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eZ
	lz = m.G5
	e0 = lz
	e1 = eZ
cf:
	kc = e0
	kd = l5
	ke = e1
	kf = j
	kg = 1010
	goto bQ
aJ:
	da = Fn272(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = da
	lA = m.G5
	if da != 0 {
		au = da
		goto b4
	}
	e0 = lA
	e1 = 0
	goto cf
ce:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aJ
b6:
	lF = m.Env.PyObject_GetItem(m, au, e3)
	a = m.M
	ai = lF
	goto b7
b8:
	e5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < e5 {
		goto aK
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = e6
	if e6 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aK:
	e7 = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[0])))
	db = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[9])))
	lI = *(*int32)(unsafe.Add(a, uint32(db)+12))
	a4 = m.Env.X_PyDict_GetItem_KnownHash(m, lH, db, lI)
	a = m.M
	if a4 == 0 {
		goto cg
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < e8 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = e8 + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	fb = a4
ci:
	lO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lP = m.G21
	if lO == lP {
		goto cj
	}
	fg = 0
	a5 = j
	fh = b + 100
	fi = -2147483646
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fg
	fj = 0
	lQ = Fn255(m, a5, fh, fi, fj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = lQ
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if b3 == fj {
		goto H
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fk {
		goto H
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = fl
	if fl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	fm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fm {
		goto aL
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fn
	if fn != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aL:
	de = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fo = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < fo {
		goto aM
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = fp
	if fp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
aM:
	df = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = df
	fq = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < fq {
		goto aN
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = fr
	if fr != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aN:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lR = m.G5
	if fs == 0 {
		s = lR
		t = l5
		u = df
		v = a3
		goto b
	}
	lS = m.G5
	a6 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if a6 != 0 {
		goto cl
	}
	o = 0
	U = lS
	V = l5
	w = df
	x = o
	W = o
	X = a3
	Y = o
	Z = o
	aa = o
	ab = o
	ac = o
	ad = o
	ae = o
	af = o
	ag = o
	ah = o
	goto c
cg:
	e9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e9 == 0 {
		goto aO
	}
	lJ = m.G16
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_GivenExceptionMatches(m, e9, lK)
	a = m.M
	if lL != 0 {
		goto cm
	}
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fa
	lM = m.G5
	cP = lM
	cQ = l5
	cR = ai
	cS = j
	cT = a3
	cU = fa
	goto p
aO:
	dc = Fn272(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dc
	lN = m.G5
	if dc != 0 {
		fb = dc
		goto ci
	}
	cP = lN
	cQ = l5
	cR = ai
	cS = j
	cT = a3
	cU = e4
	goto p
cm:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aO
cj:
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b2
	dd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fc {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fc + 1
cn:
	fd = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < fd {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = fd + 1
co:
	fe = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fe {
		goto aP
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ff
	if ff != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aP:
	fg = b2
	a5 = dd
	fh = b + 96
	fi = 3
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(a6)+16)) = fs
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	lT = m.G5
	ft = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < ft {
		d = a6
		goto g
	}
	lU = m.G5
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = fu
	if fu != 0 {
		d = a6
		goto g
	}
	lV = m.G5
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
	d = a6
	goto g
bV:
	fv = 0
	fw = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if fv <= fw {
		fx = fw
		goto bW
	}
	s = d
	t = l5
	u = fv
	v = 1012
	goto b
bX:
	av = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	if av == 0 {
		s = d
		t = l5
		u = 0
		v = 1012
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a7 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7 + 1
	if a7 == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	l8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	fA = av
	dg = l8
	goto bZ
b0:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		A = 0
		U = d
		V = y
		w = fC
		x = A
		W = A
		X = 1015
		Y = A
		Z = A
		aa = A
		ab = A
		ac = A
		ad = A
		ae = A
		af = A
		ag = A
		ah = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	l9 = m.Env.PyDict_Size(m, l7)
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < fD {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(l7))) = fD + 1
cp:
	a8 = b + 100
	fE = b + 96 | 4
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a9
	e = a9
	B = a9
	C = a9
	f = a9
cq:
	aw = 0
	fF = 1
	ma = Fn413(m, l7, l9, b+144, b+156, b+148, fF)
	a = m.M
	switch ma + fF {
	case 0:
		U = d
		V = y
		w = aw
		x = l7
		W = aw
		X = 1017
		Y = e
		Z = B
		aa = C
		ab = f
		ac = aw
		ad = aw
		ae = aw
		af = aw
		ag = D
		ah = z
		goto c
	case 1:
		goto cr
	default:
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if C == 0 {
		goto J
	}
	fG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < fG {
		goto J
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = fH
	if fH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
J:
	h = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if B == 0 {
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < fI {
		goto K
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = fJ
	if fJ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
K:
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dh
	fK = m.G1
	mb = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[0])))
	di = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[10])))
	mc = *(*int32)(unsafe.Add(a, uint32(di)+12))
	ba = m.Env.X_PyDict_GetItem_KnownHash(m, mb, di, mc)
	a = m.M
	if ba == dh {
		goto cs
	}
	fL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < fL {
		I = ba
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = fL + 1
	I = ba
aQ:
	mg = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mh = m.G21
	if mg == mh {
		goto ct
	}
	fS = 0
	bb = I
	fT = -2147483647
	fU = a8
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = fS
	fV = 0
	mi = Fn255(m, bb, fU, fT, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mi
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if b5 == fV {
		goto L
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fW {
		goto L
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = fX
	if fX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < fY {
		goto aR
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = fZ
	if fZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aR:
	aJ = 0
	f0 = 1018
	J = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if J == aJ {
		q = aJ
		r = f0
		goto a
	}
	mj = m.G9
	if J == mj {
		goto aS
	}
	mk = m.G10
	if J == mk {
		goto aS
	}
	ml = m.G5
	if J != ml {
		goto cv
	}
aS:
	mm = m.G9
	hE = base.B2i32(J == mm)
cw:
	hF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < hF {
		goto aT
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = hG
	if hG != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if hE != 0 {
		goto cx
	}
	hH = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[0])))
	dE = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[1])))
	nw = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bv = m.Env.X_PyDict_GetItem_KnownHash(m, nv, dE, nw)
	a = m.M
	if bv == 0 {
		goto cy
	}
	hI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hI {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = hI + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bv
	aA = bv
cA:
	nA = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[2])))
	nB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(nB)+72))
	if hM == 0 {
		goto cB
	}
	nC = m.T0[hM].(func(*base.Module, int32, int32) int32)(m, aA, hL)
	a = m.M
	O = nC
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	ct = 1019
	if O == 0 {
		q = aJ
		r = ct
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hN {
		goto aU
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hO
	if hO != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aU:
	dG = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nE = m.G27
	if dG != nE {
		goto cD
	}
	hP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hP {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hP + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	aB = k
cF:
	hQ = m.G1
	nQ = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aB
	nS = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	aR = Fn423(m, b+132, 3, nS+52, hR<<25>>31+int32(uint32(hR)>>2)&7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aR
	if aR == 0 {
		q = aJ
		r = ct
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hS {
		goto aV
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hT
	if hT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	nT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	nU = m.G21
	if nT == nU {
		goto cG
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b)+152))
	an = 0
	aC = nV
	cu = -2147483646
	cv = a8
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	nW = m.G26
	nX = *(*int32)(unsafe.Add(a, uint32(nW)))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nX
	hY = 0
	by = Fn255(m, aC, cv, cu, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = by
	if an == hY {
		goto N
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < hZ {
		goto N
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = h0
	if h0 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
N:
	h1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < h1 {
		goto aW
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = h2
	if h2 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < h3 {
		goto aX
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = h4
	if h4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aX:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dJ
	if by == dJ {
		q = dJ
		r = ct
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < h5 {
		goto aY
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = h6
	if h6 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
cx:
	nY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(nY)+87)))
	if nZ&4 == 0 {
		goto cH
	}
	aD = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(aD)+92))
	dK = n0
cI:
	aE = *(*int32)(unsafe.Add(a, uint32(dK)))
	if aE == 0 {
		goto cJ
	}
	n1 = m.G5
	if aE != n1 {
		goto cK
	}
cJ:
	h7 = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	if h7 != 0 {
		dK = h7
		goto cI
	}
	dL = 0
	P = dL
	aT = dL
	Q = dL
cL:
	ia = *(*int32)(unsafe.Add(a, uint32(h)+4))
	n3 = m.G31
	if ia == n3 {
		goto cM
	}
	n4 = m.G32
	if ia != n4 {
		goto cN
	}
	ib = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ib != 2 {
		bz = ib
		goto aZ
	}
	ic = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(ic)))
	id = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < id {
		ie = ic
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = id + 1
	n5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ie = n5
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cw
	dN = *(*int32)(unsafe.Add(a, uint32(ie)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < ig {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = ig + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dN
	E = cw
O:
	if e == 0 {
		goto P
	}
	ip = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ip {
		goto P
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iq
	if iq != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if f == ir {
		goto Q
	}
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < it {
		goto Q
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iu
	if iu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	iv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = iv
	if P == iv {
		goto R
	}
	iw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iw {
		goto R
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ix
	if ix != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
R:
	if aT == 0 {
		goto S
	}
	iy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iy {
		goto S
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iz
	if iz != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
S:
	if Q == 0 {
		goto T
	}
	iA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iA {
		goto T
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iB
	if iB != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
T:
	iC = m.G9
	dS = base.B2i32(E == iC)
	if E == iC {
		cx = dS
		goto U
	}
	og = m.G10
	if E == og {
		cx = dS
		goto U
	}
	oh = m.G5
	if E == oh {
		cx = dS
		goto U
	}
	iD = 0
	iE = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if iE < iD {
		goto cQ
	}
	cx = iE
U:
	iO = cx
	cy = E
	cz = is
cR:
	if iO == 0 {
		goto a0
	}
	iP = 0
	ol = m.Env.PyDict_SetItem(m, D, k, cy)
	a = m.M
	if iP <= ol {
		goto a0
	}
	iR = iP
	iS = 1033
cS:
	bC = 0
	d4 = iR
	d5 = bC
	d6 = iS
	d7 = cy
	d8 = cz
	d9 = bC
	ea = bC
	eb = bC
	ec = bC
a1:
	U = d
	V = y
	w = d4
	x = l7
	W = d5
	X = d6
	Y = d7
	Z = h
	aa = k
	ab = d8
	ac = d9
	ad = ea
	ae = eb
	af = ec
	ag = D
	ah = z
	goto c
a2:
	cO = 0
	d4 = j7
	d5 = cO
	d6 = j8
	d7 = e
	d8 = f
	d9 = j9
	ea = cO
	eb = cO
	ec = cO
	goto a1
a:
	j7 = q
	j8 = r
	j9 = 0
	goto a2
a3:
	q = aw
	r = 1018
	goto a
e:
	i1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = i1
	cB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cB == i1 {
		goto V
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < i2 {
		goto V
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = i3
	if i3 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
V:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = i4
	cC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cC == i4 {
		goto W
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < i5 {
		goto W
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = i6
	if i6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
W:
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i7
	if R == i7 {
		goto X
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < i8 {
		goto X
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = i9
	if i9 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
X:
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(aD)+88))
	or = m.G22
	cD = 1022
	if jb == ja {
		ar = cD
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(or)))
	if aG == aq {
		goto Y
	}
	os = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	jc = *(*int32)(unsafe.Add(a, uint32(os)+84))
	if jc&67108864 == 0 {
		goto cT
	}
	ot = Fn452(m, aG, aq)
	a = m.M
	dW = ot
a4:
	if dW == 0 {
		ar = cD
		goto j
	}
Y:
	jh = m.G1
	Fn269(m, jh+43948, 1022, jh+2151)
	a = m.M
	Fn442(m, aD, b+152, b+148, b+128)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ji = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ji {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ji + 1
cU:
	jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = jj
	jk = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[0])))
	dX = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[4])))
	oC = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, oB, dX, oC)
	a = m.M
	if bD == jj {
		goto cV
	}
	jl = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jl {
		S = bD
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jl + 1
	S = bD
a5:
	oG = *(*int32)(unsafe.Add(a, uint32(S)+4))
	oH = m.G21
	if oG == oH {
		goto cW
	}
	aH = S
	cE = -2147483647
	cF = 0
	cG = a8
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	oI = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = oJ
	js = 0
	bF = Fn255(m, aH, cG, cE, js)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cH == js {
		goto aa
	}
	jt = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < jt {
		goto aa
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = ju
	if ju != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jv {
		goto a6
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jw
	if jw != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a6:
	if bF == 0 {
		goto h
	}
	jx = 0
	Fn304(m, bF, jx, jx, aV)
	a = m.M
	jy = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jy {
		goto h
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jz
	if jz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
h:
	bG = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = jA
	cI = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cI == jA {
		goto ab
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jB {
		goto ab
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = jC
	if jC != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ab:
	jD = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	T = *(*int32)(unsafe.Add(a, uint32(jD)))
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(jD))) = d0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d0
	if T == d0 {
		goto cX
	}
	oK = m.G5
	if T != oK {
		goto cY
	}
cX:
	jE = 0
	if T == jE {
		goto ac
	}
	jF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jF {
		goto ac
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jG
	if jG != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ac:
	jJ = 0
	jK = jE
	bI = jJ
	bJ = jJ
cZ:
	Fn442(m, bG, b+124, b+120, b+116)
	a = m.M
	jL = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < jL {
		goto a7
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = jM
	if jM != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
a7:
	jN = *(*int32)(unsafe.Add(a, uint32(bG)+92))
	cJ = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jN))) = jK
	if cJ == 0 {
		goto ad
	}
	jO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jO {
		goto ad
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jP
	if jP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ad:
	if bI == 0 {
		goto ae
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jQ {
		goto ae
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jR
	if jR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ae:
	if bJ == 0 {
		goto af
	}
	jS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jS {
		goto af
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jT
	if jT != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
af:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+116))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cL == 0 {
		goto a8
	}
	oL = *(*int32)(unsafe.Add(a, uint32(cL)+20))
	if oL == aX {
		goto a8
	}
	oM = m.Env.PyException_SetTraceback(m, cL, aX)
	a = m.M
a8:
	cM = *(*int32)(unsafe.Add(a, uint32(bG)+88))
	*(*int32)(unsafe.Add(a, uint32(bG)+88)) = cL
	if cM == 0 {
		goto ag
	}
	jU = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jU {
		goto ag
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jV
	if jV != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
ag:
	if cK == 0 {
		goto ah
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jW {
		goto ah
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jX
	if jX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ah:
	if aX == 0 {
		goto ai
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < jY {
		goto ai
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = jZ
	if jZ != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ai:
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d3
	ar = 1024
j:
	j0 = *(*int32)(unsafe.Add(a, uint32(aU)))
	cN = *(*int32)(unsafe.Add(a, uint32(j0)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = aT
	if cN == 0 {
		goto aj
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j1 {
		goto aj
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = j2
	if j2 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aj:
	if P == 0 {
		goto ak
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < j3 {
		goto ak
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = j4
	if j4 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ak:
	bK = 0
	if Q == bK {
		q = bK
		r = ar
		goto a
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < j5 {
		q = bK
		r = ar
		goto a
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = j6
	if j6 != 0 {
		q = bK
		r = ar
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	q = bK
	r = ar
	goto a
i:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cA == 0 {
		R = ao
		aU = ap
		goto e
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < iZ {
		R = ao
		aU = ap
		goto e
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = i0
	if i0 != 0 {
		R = ao
		aU = ap
		goto e
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
	R = ao
	aU = ap
	goto e
a9:
	iU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iU {
		goto ba
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iV
	if iV != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ba:
	iW = aD + 92
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	on = Fn424(m)
	a = m.M
	if on != 0 {
		R = aF
		aU = iW
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iT
	iX = m.G1
	if aF != 0 {
		goto c0
	}
	iY = 21920
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iX + iY
	oo = m.G22
	op = *(*int32)(unsafe.Add(a, uint32(oo)))
	oq = m.Env.PyErr_Format(m, op, iX+45284, b+32)
	a = m.M
	ao = aF
	ap = iW
	goto i
cQ:
	bB = 0
	d4 = iD
	d5 = bB
	d6 = 1032
	d7 = E
	d8 = is
	d9 = bB
	ea = bB
	eb = bB
	ec = bB
	goto a1
c2:
	iR = iQ
	iS = 1034
	goto cS
cr:
	f3 = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < f3 {
		goto bb
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = f4
	if f4 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
bb:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto c3
	}
	f5 = 0
	hC = f5
	hD = f5
c4:
	bu = 0
	U = d
	V = y
	w = hC
	x = hD
	W = bu
	X = 1036
	Y = e
	Z = B
	aa = C
	ab = f
	ac = bu
	ad = bu
	ae = bu
	af = bu
	ag = D
	ah = z
	goto c
cs:
	fM = m.Env.PyErr_Occurred(m)
	a = m.M
	if fM == 0 {
		goto c5
	}
	md = m.G16
	me = *(*int32)(unsafe.Add(a, uint32(md)))
	mf = m.Env.PyErr_GivenExceptionMatches(m, fM, me)
	a = m.M
	if mf == 0 {
		goto a3
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	fN = Fn272(m, di)
	a = m.M
	if fN == 0 {
		goto a3
	}
	I = fN
	goto aQ
ct:
	b4 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b4
	dj = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fO {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fO + 1
c6:
	fP = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < fP {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = fP + 1
c7:
	fQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < fQ {
		goto bc
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fR
	if fR != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bc:
	fS = b4
	bb = dj
	fT = 2
	fU = b + 96
	goto cu
cv:
	f1 = 0
	f2 = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if f1 <= f2 {
		hE = f2
		goto cw
	}
	j7 = 0
	j8 = f0
	j9 = f1
	goto a2
c3:
	f6 = 0
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[14])))
	mp = m.Env.PyDict_SetItem(m, l, mo, D)
	a = m.M
	if mp < f6 {
		hB = f6
		goto bd
	}
	f7 = 0
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[15])))
	ms = m.Env.PyDict_SetItem(m, l, mr, l3)
	a = m.M
	if ms < f7 {
		hB = f7
		goto bd
	}
	mt = m.G9
	if l4 == mt {
		goto be
	}
	mu = m.G10
	if l4 == mu {
		goto be
	}
	mv = m.G5
	if l4 != mv {
		goto c8
	}
be:
	mw = m.G9
	ga = base.B2i32(l4 == mw)
c9:
	if ga == 0 {
		goto k
	}
	mx = m.G1
	b6 = Fn428(m, mx+872524, l, l4)
	a = m.M
	if b6 != 0 {
		goto da
	}
	gb = 0
	br = gb
	bs = gb
	bt = 1038
l:
	cs = 0
	U = d
	V = y
	w = br
	x = bs
	W = l
	X = bt
	Y = e
	Z = B
	aa = C
	ab = f
	ac = cs
	ad = cs
	ae = cs
	af = cs
	ag = D
	ah = z
	goto c
bd:
	hC = hB
	hD = l
	goto c4
c8:
	f8 = 0
	f9 = m.Env.PyObject_IsTrue(m, l4)
	a = m.M
	if f8 <= f9 {
		ga = f9
		goto c9
	}
	br = f8
	bs = 0
	bt = 1037
	goto l
k:
	my = m.G1
	b7 = Fn428(m, my+872524, l, z)
	a = m.M
	if b7 != 0 {
		goto db
	}
	ge = 0
	br = ge
	bs = ge
	bt = 1039
	goto l
da:
	gc = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < gc {
		goto k
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = gd
	if gd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	goto k
db:
	gf = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < gf {
		goto bf
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = gg
	if gg != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
bf:
	mz = m.G9
	if l1 == mz {
		goto bg
	}
	mA = m.G10
	if l1 == mA {
		goto bg
	}
	mB = m.G5
	if l1 != mB {
		goto dc
	}
bg:
	mC = m.G9
	gj = base.B2i32(l1 == mC)
dd:
	if gj == 0 {
		goto al
	}
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[16])))
	K = Fn254(m, mE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = K
	b9 = 1041
	if K == b8 {
		aP = b8
		aQ = b9
		goto f
	}
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[17])))
	aK = Fn254(m, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	if aK == 0 {
		aP = b8
		aQ = b9
		goto f
	}
	mH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mI = m.G21
	if mH == mI {
		goto de
	}
	bc = 0
	ca = -2147483646
	ax = K
	cb = a8
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	gp = 0
	aN = Fn255(m, ax, cb, ca, gp)
	a = m.M
	Fn235(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gq {
		goto bh
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gr
	if gr != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bh:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gt {
		goto bi
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gu
	if gu != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bi:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gv
	if aN == gv {
		aP = gs
		aQ = b9
		goto f
	}
	gw = 0
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[18])))
	mL = m.Env.PyDict_SetItem(m, l, mK, aN)
	a = m.M
	if mL < gw {
		br = gw
		bs = aN
		bt = b9
		goto l
	}
	gx = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gx {
		goto al
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gy
	if gy != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dm
	mM = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[19])))
	L = Fn254(m, mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = L
	gz = 1042
	if L == dm {
		aP = dm
		aQ = gz
		goto f
	}
	mO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	mP = m.G21
	if mO == mP {
		goto df
	}
	ay = L
	be = 0
	cc = -2147483647
	cd = a8
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	gE = 0
	az = Fn255(m, ay, cd, cc, gE)
	a = m.M
	Fn235(m, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gF {
		goto bj
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gG
	if gG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bj:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dp
	if az == dp {
		aP = dp
		aQ = gz
		goto f
	}
	dq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dq
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[20])))
	N = Fn254(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	if N == dq {
		hA = dq
		goto bk
	}
	mS = *(*int32)(unsafe.Add(a, uint32(N)+4))
	mT = m.G21
	if mS == mT {
		goto dg
	}
	gL = -2147483646
	bf = N
	dr = 0
	gM = fE
dh:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dr
	mU = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aj
	if aj == 0 {
		goto di
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gN {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = gN + 1
dj:
	c = m.Env.PyObject_Vectorcall(m, bf, gM, gL, aj)
	a = m.M
	Fn235(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gO {
		goto bl
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gP
	if gP != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gQ {
		goto bm
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gR
	if gR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	if c != 0 {
		goto dk
	}
di:
	gS = 0
	al = gS
	am = gS
d:
	dD = 0
	U = d
	V = y
	w = al
	x = am
	W = l
	X = 1043
	Y = e
	Z = B
	aa = C
	ab = f
	ac = dD
	ad = dD
	ae = dD
	af = az
	ag = D
	ah = z
	goto c
f:
	br = aP
	bs = 0
	bt = aQ
	goto l
dc:
	gh = 0
	gi = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if gh <= gi {
		gj = gi
		goto dd
	}
	aP = gh
	aQ = 1040
	goto f
de:
	aL = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(K)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gk {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = gk + 1
dl:
	gl = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gl {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gl + 1
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	dk = 3
	dl = b + 96
	gm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gm {
		bc = aL
		ca = dk
		ax = aM
		cb = dl
		goto am
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gn
	if gn != 0 {
		bc = aL
		ca = dk
		ax = aM
		cb = dl
		goto am
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	bc = aL
	ca = dk
	ax = aM
	cb = dl
	goto am
df:
	aO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gA {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gA + 1
dn:
	gB = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gB {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = gB + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	dn = 2
	do = b + 96
	gC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gC {
		ay = aO
		be = bd
		cc = dn
		cd = do
		goto an
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gD
	if gD != 0 {
		ay = aO
		be = bd
		cc = dn
		cd = do
		goto an
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	ay = aO
	be = bd
	cc = dn
	cd = do
	goto an
bk:
	al = hA
	am = 0
	goto d
dg:
	ce = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < gH {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = gH + 1
dp:
	gI = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gI {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gI + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cf
	gJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gJ {
		goto bn
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gK
	if gK != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bn:
	gL = 3
	bf = cf
	dr = ce
	gM = b + 96
	goto dh
dk:
	gT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mV = m.G31
	if gT == mV {
		goto dr
	}
	mW = m.G32
	if gT != mW {
		goto ds
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gU != 3 {
		bg = gU
		goto bo
	}
	gV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gW {
		ds = gV
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gW + 1
	mX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ds = mX
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(ds)+4))
	gX = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gX {
		gY = ds
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gX + 1
	mY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gY = mY
du:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < gZ {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = gZ + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ci
	bk = ci
	bl = ch
	bm = cg
bp:
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g6 {
		i = bk
		ak = bl
		g = bm
		goto m
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g7
	if g7 == 0 {
		hd = c
		he = bk
		hf = bl
		hg = bm
		goto bq
	}
	i = bk
	ak = bl
	g = bm
m:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bq
	if az == d {
		goto br
	}
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[22])))
	ne = m.Env.PyObject_SetItem(m, ak, nd, d)
	a = m.M
	if 0 <= ne {
		goto br
	}
	dy = bq
	dz = 1045
	dA = i
bs:
	U = d
	V = y
	w = dy
	x = 0
	W = l
	X = dz
	Y = e
	Z = B
	aa = C
	ab = f
	ac = dA
	ad = ak
	ae = g
	af = az
	ag = D
	ah = z
	goto c
ao:
	hx = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hx {
		goto bt
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hy
	if hy != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bt:
	hz = 0
	nq = Fn424(m)
	a = m.M
	if nq != 0 {
		hA = hz
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dB
	nr = m.G1
	ns = m.G22
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	nu = m.Env.PyErr_Format(m, nt, nr+45284, b+80)
	a = m.M
	al = hz
	am = 0
	goto d
bq:
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	i = he
	ak = hf
	g = hg
	goto m
ds:
	n = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if n != 0 {
		goto dw
	}
	al = 0
	am = c
	goto d
dx:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bh
	g3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < g3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = g3 + 1
dy:
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bi
	g4 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < g4 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = g4 + 1
dz:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bj
	g5 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < g5 {
		bk = bj
		bl = bi
		bm = bh
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = g5 + 1
	bk = bj
	bl = bi
	bm = bh
	goto bp
bo:
	if bg < 4 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	mZ = m.G1
	m0 = m.G22
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_Format(m, m1, mZ+104371, b+48)
	a = m.M
	al = 0
	am = c
	goto d
dr:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g0 == 3 {
		goto dx
	}
	bg = g0
	goto bo
dA:
	dt = 0
	if bg < dt {
		al = dt
		am = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	g1 = m.G1
	if bg == 1 {
		goto dB
	}
	g2 = 21920
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g1 + g2
	m3 = m.G22
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)))
	m5 = m.Env.PyErr_Format(m, m4, g1+45284, b+64)
	a = m.M
	al = dt
	am = c
	goto d
dB:
	g2 = 104833
	goto dC
dw:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g8 {
		goto bu
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g9
	if g9 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bu:
	m6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(m6)+112))
	bn = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	m7 = m.G1
	if bn == 0 {
		dB = m7 + 21920
		dC = 0
		goto ao
	}
	bo = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bo
	m8 = m.G1
	if bo == 0 {
		dB = m8 + 104833
		dC = 1
		goto ao
	}
	bp = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bp
	m9 = m.G1
	if bp == 0 {
		dB = m9 + 21920
		dC = 2
		goto ao
	}
	ha = 0
	na = m.T0[cj].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	nb = Fn425(m, na, 3)
	a = m.M
	if nb < ha {
		al = n
		am = ha
		goto d
	}
	hb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hb {
		i = bp
		ak = bo
		g = bn
		goto m
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hc
	if hc != 0 {
		i = bp
		ak = bo
		g = bn
		goto m
	}
	hd = n
	he = bp
	hf = bo
	hg = bn
	goto bq
br:
	nf = m.G1
	ck = Fn428(m, nf+872524, l, ak)
	a = m.M
	if ck == 0 {
		dy = bq
		dz = 1046
		dA = i
		goto bs
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hh {
		goto bv
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hi
	if hi != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hj {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = hj + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	ng = m.G5
	if i != ng {
		goto dE
	}
	nh = m.G1
	ni = m.G12
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	m.Env.PyErr_SetString(m, nj, nh+56954)
	a = m.M
	nk = m.G5
	cq = 0
	cr = nk
ap:
	dy = cq
	dz = 1047
	dA = cr
	goto bs
dE:
	nl = *(*int32)(unsafe.Add(a, uint32(i)+4))
	nm = m.G11
	if nl != nm {
		goto dF
	}
	hk = m.Env.PyDict_Copy(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hk
	if hk == 0 {
		cq = 0
		cr = i
		goto ap
	}
dG:
	no = *(*int32)(unsafe.Add(a, uint32(g)+4))
	np = m.G21
	if no != np {
		cm = -2147483645
		cn = fE
		goto aq
	}
	du = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hm {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hm + 1
dH:
	hn = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < hn {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = hn + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dv
	dw = 4
	dx = b + 96
	ho = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ho {
		cm = dw
		cn = dx
		goto aq
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hp
	if hp != 0 {
		cm = dw
		cn = dx
		goto aq
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	cm = dw
	cn = dx
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0
	hq = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hq
	co = *(*int32)(unsafe.Add(a, uint32(b)+148))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+128))
	hr = Fn255(m, co, cn, cm, cp)
	a = m.M
	Fn235(m, hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hs {
		goto bw
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = ht
	if ht != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < hu {
		goto bx
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = hv
	if hv != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bx:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hw
	if hr != 0 {
		cZ = d
		c0 = y
		ku = hr
		bL = l
		bM = e
		bN = B
		bO = C
		bP = f
		bQ = i
		bR = ak
		bS = g
		bT = az
		bU = D
		bV = z
		goto bR
	}
	cq = hw
	cr = i
	goto ap
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cl
	nn = m.G11
	hl = Fn255(m, nn, b+100, -2147483647, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hl
	if hl == cl {
		cq = cl
		cr = i
		goto ap
	}
	goto dG
cy:
	hJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hJ == 0 {
		goto by
	}
	nx = m.G16
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_GivenExceptionMatches(m, hJ, ny)
	a = m.M
	if nz != 0 {
		goto dJ
	}
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hK
	q = hK
	r = 1019
	goto a
by:
	dF = Fn272(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dF
	if dF != 0 {
		aA = dF
		goto cA
	}
	q = aJ
	r = 1019
	goto a
dJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto by
cB:
	nD = m.Env.PyObject_GetAttr(m, aA, hL)
	a = m.M
	O = nD
	goto cC
cD:
	nF = m.G28
	if dG != nF {
		goto dK
	}
	nG = m.G28
	nH = *(*int32)(unsafe.Add(a, uint32(nG)+44))
	nI = m.T0[nH].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	bw = nI
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bw
	if bw == 0 {
		q = aJ
		r = ct
		goto a
	}
	aB = bw
	goto cF
dK:
	nJ = m.G29
	if dG == nJ {
		nK = m.G29
		nL = *(*int32)(unsafe.Add(a, uint32(nK)+44))
		nM = m.T0[nL].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		bw = nM
		goto bz
	}
	nN = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[23])))
	nP = m.Env.PyObject_Format(m, k, nO)
	a = m.M
	bw = nP
	goto bz
cG:
	aS = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	hU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < hU {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = hU + 1
dL:
	hV = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hV {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hV + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	dH = 3
	dI = b + 96
	hW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hW {
		an = bx
		aC = aS
		cu = dH
		cv = dI
		goto M
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hX
	if hX != 0 {
		an = bx
		aC = aS
		cu = dH
		cv = dI
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	an = bx
	aC = aS
	cu = dH
	cv = dI
	goto M
cH:
	iF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < iG {
		goto dN
	}
	oi = m.G5
	*(*int32)(unsafe.Add(a, uint32(oi))) = iG + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	iH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iH {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iH + 1
dO:
	if e == 0 {
		goto ar
	}
	iI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iI {
		goto ar
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iJ
	if iJ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ar:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iK
	oj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if f == iK {
		goto as
	}
	iL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iL {
		goto as
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iM
	if iM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
as:
	iN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = iN
	ok = m.G5
	iO = iN
	cy = ok
	cz = oj
	goto cR
cK:
	h8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < h8 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = h8 + 1
dP:
	dM = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < h9 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = h9 + 1
dQ:
	n2 = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	P = dM
	aT = aE
	Q = n2
	goto cL
dR:
	R = 0
	aU = aD + 92
	goto e
dS:
	ao = aF
	ap = aD + 92
	goto i
cN:
	p = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = p
	if p == 0 {
		goto dR
	}
	od = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(od)+112))
	aF = m.T0[dR].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aF
	if aF != 0 {
		goto dT
	}
	iT = 0
	goto a9
dU:
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bA
	ik = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ik {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ik + 1
dV:
	dQ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dQ
	il = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < il {
		E = bA
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = il + 1
	E = bA
	goto O
aZ:
	dO = aD + 92
	if bz < 3 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	n6 = m.G1
	n7 = m.G22
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, n6+104371, b)
	a = m.M
	ao = 0
	ap = dO
	goto i
cM:
	ih = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ih == 2 {
		goto dU
	}
	bz = ih
	goto aZ
dW:
	dP = 0
	if bz < dP {
		ao = dP
		ap = dO
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bz
	ii = m.G1
	if bz == 1 {
		goto dX
	}
	ij = 21920
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ii + ij
	oa = m.G22
	ob = *(*int32)(unsafe.Add(a, uint32(oa)))
	oc = m.Env.PyErr_Format(m, ob, ii+45284, b+16)
	a = m.M
	ao = dP
	ap = dO
	goto i
dX:
	ij = 104833
	goto dY
dT:
	im = m.T0[dR].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = im
	if im == 0 {
		iT = 1
		goto a9
	}
	oe = m.T0[dR].(func(*base.Module, int32) int32)(m, p)
	a = m.M
	of = Fn425(m, oe, 2)
	a = m.M
	if of < 0 {
		goto dS
	}
	in = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < in {
		goto bA
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = io
	if io != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	E = aF
	goto O
a0:
	iQ = 0
	om = m.Env.PyDict_SetItem(m, z, k, cz)
	a = m.M
	if iQ <= om {
		e = cy
		B = h
		C = k
		f = cz
		goto cq
	}
	goto c2
c0:
	iY = 104833
	goto c1
cT:
	ou = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+84))
	if -1 < ov {
		goto n
	}
	if -1 < jc {
		goto n
	}
	ow = *(*int32)(unsafe.Add(a, uint32(aG)+84))
	if ow&1073741824 == 0 {
		goto n
	}
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+87)))
	if ox&64 == 0 {
		goto n
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if dT == 0 {
		goto dZ
	}
	jd = *(*int32)(unsafe.Add(a, uint32(dT)+8))
	if jd < 1 {
		ar = cD
		goto j
	}
	dU = dT + 16
	je = jd
d0:
	oy = *(*int32)(unsafe.Add(a, uint32(dU)))
	if oy == aq {
		goto Y
	}
	jf = je + -1
	if jf == 0 {
		ar = cD
		goto j
	}
	dU = dU + 4
	je = jf
	goto d0
n:
	oA = m.Env.PyErr_GivenExceptionMatches(m, aG, aq)
	a = m.M
	dW = oA
	goto a4
dZ:
	dV = aG
d1:
	if dV == 0 {
		goto d2
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dV)+128))
	if jg != aq {
		dV = jg
		goto d1
	}
	goto Y
d2:
	oz = m.G18
	dW = base.B2i32(aq == oz)
	goto a4
cV:
	jm = m.Env.PyErr_Occurred(m)
	a = m.M
	if jm == 0 {
		goto d3
	}
	oD = m.G16
	oE = *(*int32)(unsafe.Add(a, uint32(oD)))
	oF = m.Env.PyErr_GivenExceptionMatches(m, jm, oE)
	a = m.M
	if oF == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d3:
	jn = Fn272(m, dX)
	a = m.M
	if jn == 0 {
		goto h
	}
	S = jn
	goto a5
cW:
	aW = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	bE = *(*int32)(unsafe.Add(a, uint32(S)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jo {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = jo + 1
d4:
	jp = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jp {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = jp + 1
d5:
	dY = 2
	dZ = b + 96
	jq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jq {
		aH = bE
		cE = dY
		cF = aW
		cG = dZ
		goto Z
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jr
	if jr != 0 {
		aH = bE
		cE = dY
		cF = aW
		cG = dZ
		goto Z
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	aH = bE
	cE = dY
	cF = aW
	cG = dZ
	goto Z
cY:
	d1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	jH = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jH {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = jH + 1
d6:
	bH = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bH != 0 {
		goto d7
	}
	d2 = 0
bB:
	jK = T
	bI = d1
	bJ = d2
	goto cZ
d7:
	jI = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jI {
		d2 = bH
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jI + 1
	d2 = bH
	goto bB
}
func Fn1991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var eI, mi, b, eJ, b2, eK, c6, eL, c7, eM, c8, eN, c9, mj, mk, da int32
	var eO, db, eP, dc, eQ, b3, ml, mm, mn, dd, mo, mp, eR, eS, de, df int32
	var mq, dg, dh, aU, aV, mr, ms, mt, mu, eT, aW, b4, mv, di, b5, mw int32
	var mx, my, eU, mz, aX, r, bh, bi, dj, mA, mB, mC, eV, aC, aD, aE int32
	var mD, Z, bj, mE, dk, dl, dm, eW, dn, eX, eY, eZ, e0, mF, b6, b7 int32
	var b8, b9, e1, f, e, c, e2, e3, e4, e5, mG, e6, mH, aY, e7, e8 int32
	var e9, fa, fb, fc, mI, mJ, aF, do, mK, fd, dp, ca, fe, h, ff, fg int32
	var fh, fi, mL, mM, dq, bk, fj, fk, dr, ds, fl, fm, au, cb, cc, cd int32
	var fn, av, fo, fp, fq, fr, ce, mN, fs, mO, ft, mP, mQ, P, dt, fu int32
	var fv, fw, cf, mR, mS, g, fx, du, fy, fz, fA, fB, i, N, mT, fC int32
	var mU, fD, fE, mV, dv, mW, bl, fF, fG, mX, mY, mZ, m0, m1, fH, ap int32
	var m2, m3, aZ, bm, fI, fJ, dw, dx, fK, fL, cg, aG, ch, ci, m4, m5 int32
	var m6, fM, m7, cj, fN, fO, ck, fP, fQ, aq, m8, cl, fR, m9, na, fS int32
	var fT, nb, cm, nc, fU, nd, cn, aa, dy, fV, fW, fX, ne, d, co, t int32
	var nf, ng, fY, a0, nh, dz, fZ, dA, f0, dB, f1, ni, cp, dC, dD, f2 int32
	var nj, nk, nl, bn, f3, f4, nm, nn, no, f5, np, f6, f7, f8, a1, nq int32
	var f9, nr, ga, ns, nt, Q, gb, nu, gc, nv, nw, nx, ny, nz, aw, gd int32
	var ge, ab, a2, nA, nB, nC, gf, gg, R, gh, gi, gj, dE, a3, dF, dG int32
	var ac, ai, aj, ax, nD, nE, nF, O, gk, gl, gm, K, gn, gp, nG, gq int32
	var nH, gr, nI, nJ, s, a4, gs, gt, dH, gu, cq, gv, gw, gx, gy, nK int32
	var dI, nL, bo, gz, gA, nM, nN, nO, gB, ar, nP, nQ, cr, dJ, gC, gD int32
	var gE, gF, bp, gG, gH, gI, gJ, nR, cs, gK, gL, gM, gN, ct, as, nS int32
	var nT, nU, nV, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, nW, dK, nX int32
	var bq, gY, gZ, nY, nZ, n0, g0, dL, g1, g2, ay, n1, n2, cu, dM, g3 int32
	var g4, g5, g6, br, g7, a5, g8, g9, ak, ha, hb, hc, hd, dN, n3, n4 int32
	var n5, n6, he, hf, hg, hh, hi, hj, hk, dO, hl, hm, ad, a6, n7, hn int32
	var n8, ho, n9, oa, ae, ob, oc, od, oe, hp, hq, hr, hs, ht, af, of int32
	var hu, og, hv, oh, oi, aH, hw, oj, ok, ol, dP, hx, hy, hz, hA, hB int32
	var hC, hD, om, hE, on, hF, oo, op, al, dQ, ag, hG, oq, hH, or, hI int32
	var os, ot, aI, hJ, ou, ov, ow, hK, hL, hM, hN, ox, oy, oz, oA, oB int32
	var hO, dR, oC, oD, oE, oF, oG, oH, hP, hQ, oI, oJ, dS, bs, hR, hS int32
	var dT, dU, hT, hU, aJ, cv, cw, oK, oL, cx, hV, hW, hX, hY, hZ, h0 int32
	var h1, h2, h3, h4, oM, h5, cy, dV, h6, h7, S, T, U, V, W, cz int32
	var oN, h8, oO, h9, oP, oQ, aK, ia, dW, oR, ib, oS, ic, oT, oU, aL int32
	var id, ie, ig, ih, dX, oV, ii, ij, ik, il, oW, im, oX, in, oY, oZ int32
	var cA, io, dY, aM, o0, dZ, ip, o1, o2, iq, ir, o3, is, o4, it, o5 int32
	var o6, cB, iu, cC, bt, o7, d0, iv, o8, o9, iw, am, d1, ix, az, iy int32
	var iz, pa, pb, iA, iB, a7, cD, bu, pc, iC, d2, X, aN, pd, pe, iD int32
	var bv, pf, d3, iE, d4, iF, d5, iG, d6, iH, iI, pg, ph, pi, d7, iJ int32
	var iK, iL, cE, pj, iM, iN, iO, iP, pk, d8, iQ, pl, pm, pn, iR, po int32
	var iS, pp, pq, cF, bw, cG, iT, an, iU, pr, ps, bx, iV, iW, d9, iX int32
	var iY, pt, aO, iZ, pu, pv, pw, i0, i1, i2, i3, i4, i5, cH, i6, px int32
	var ea, i7, i8, i9, ja, by, jb, jc, jd, cI, je, jf, a8, ao, jg, jh int32
	var py, ji, pz, jj, pA, pB, cJ, jk, pC, jl, pD, jm, pE, pF, cK, at int32
	var jn, bz, pG, eb, pH, ec, jo, jp, cL, jq, jr, bA, bB, js, jt, a9 int32
	var ju, ba, jv, jw, jx, jy, jz, pI, pJ, bC, bD, jA, jB, ed, ee, jC int32
	var jD, bb, cM, aA, cN, pK, pL, aP, jE, pM, jF, jG, jH, jI, jJ, jK int32
	var jL, ef, jM, jN, jO, eg, bc, bd, be, bf, bg, jP, eh, ei, ej, cO int32
	var cP, cQ, bE, ek, el, em, en, eo, ep, eq, jQ, cR, cS, cT, cU, cV int32
	var jR, jS, jT, jU, jV, jW, jX, er, es, et, eu, ev, bF, bG, bH, jY int32
	var jZ, j0, j1, j2, j3, j4, ew, ex, ey, ez, eA, eB, eC, eD, j5, j6 int32
	var j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km int32
	var kn, ko, kp, kq, kr, bI, ks, kt, ku, kv, kw, kx, ky, aQ, j, kz int32
	var kA, kB, pN, kC, pO, kD, pP, pQ, aR, eE, pR, kE, pS, kF, pT, pU int32
	var aS, kG, kH, kI, kJ, kK, kL, kM, pV, kN, pW, kO, pX, pY, aT, kP int32
	var pZ, kQ, kR, kS, kT, kU, ah, kV, eF, eG, eH, bJ, kW, kX, kY, kZ int32
	var k0, k1, k2, k3, aB, k4, cW, k5, k6, k7, k8, k9, Y, la, lb, lc int32
	var ld, le, lf, L, u, k, l, n, v, w, x, o, p, q, y, z int32
	var A, B, C, D, E, F, G, H, I, J, cX, lg, lh, li, lj, lk int32
	var ll, lm, ln, cY, lo, lp, lq, lr, ls, lt, lu, lv, lw, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, lx, ly, lz int32
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l4, cZ, l5, l6, c0, l7 int32
	var l8, c1, l9, ma, b0, c2, p0, p1, p2, c3, mb, mc, c4, md, me, c5 int32
	var mf, mg, mh, b1 int32
	var p3, p4 int64
	_, _, _ = mn, nx, p2
	eI = 0
	mi = m.G0
	b = mi - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	eJ = m.G1
	p3 = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(eJ)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p4
	if l3 == eI {
		goto as
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 < 0 {
		goto e
	}
	if b2 == 0 {
		goto as
	}
	eK = l1 + l2<<2
	switch l2 {
	case 0:
		goto bz
	case 1:
		goto at
	case 2:
		goto au
	case 3:
		goto bA
	default:
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	b3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3 + 55740
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b3 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b3 + 21920
	ml = m.G12
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_Format(m, mm, b3+104287, b+16)
	a = m.M
f:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c4 == 0 {
		goto p
	}
	md = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < md {
		goto p
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = me
	if me != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
p:
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c5 == 0 {
		goto q
	}
	mf = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mf {
		goto q
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = mg
	if mg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
q:
	mh = m.G1
	Fn1817(m, mh+55722, 236, mh+1609)
	a = m.M
	b1 = 0
g:
	m.G0 = b + 144
	return b1
e:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c3 == 0 {
		goto f
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < mb {
		goto f
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = mc
	if mc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c2 + 55740
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c2 + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c2 + 21920
	p0 = m.G12
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	p2 = m.Env.PyErr_Format(m, p1, c2+104287, b+48)
	a = m.M
	goto e
bC:
	b0 = aV + 2
	goto c
bD:
	b0 = aV + 3
	goto c
bE:
	b0 = l2 + df
	goto c
h:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+88))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	mv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = di
	b5 = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mx
	my = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = my
	eU = 242
	mz = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[29])))
	aX = Fn1805(m, mz, b+96, 3)
	a = m.M
	if aX != 0 {
		goto bF
	}
	r = 0
	u = r
	k = r
	l = r
	n = di
	v = r
	w = r
	x = eU
	o = r
	p = r
	q = r
	y = r
	z = r
	A = r
	B = r
	C = r
	D = r
	E = r
	F = r
	G = r
	H = r
	I = r
	J = r
a:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cX == 0 {
		goto r
	}
	lg = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lg {
		goto r
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lh
	if lh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
r:
	if l == 0 {
		goto s
	}
	li = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < li {
		goto s
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = lj
	if lj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if q == 0 {
		goto t
	}
	lk = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lk {
		goto t
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ll
	if ll != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if k == 0 {
		goto u
	}
	lm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < lm {
		goto u
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ln
	if ln != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cY == 0 {
		goto v
	}
	lo = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lo {
		goto v
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = lp
	if lp != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
v:
	if p == 0 {
		goto w
	}
	lq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < lq {
		goto w
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lr
	if lr != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if o == 0 {
		goto x
	}
	ls = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ls {
		goto x
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = lt
	if lt != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if n == 0 {
		goto y
	}
	lu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < lu {
		goto y
	}
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = lv
	if lv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
y:
	lw = m.G1
	Fn1817(m, lw+55722, x, lw+1609)
	a = m.M
	bK = 0
	bL = u
	bM = v
	bN = w
	bO = y
	bP = z
	bQ = A
	bR = B
	bS = C
	bT = D
	bU = E
	bV = F
	bW = G
	bX = H
	bY = I
	bZ = J
bG:
	if bZ == 0 {
		goto z
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < lx {
		goto z
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ly
	if ly != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
z:
	if bN == 0 {
		goto A
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < lz {
		goto A
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = lA
	if lA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
A:
	if bM == 0 {
		goto B
	}
	lB = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lB {
		goto B
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = lC
	if lC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
B:
	if bY == 0 {
		goto C
	}
	lD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lD {
		goto C
	}
	lE = lD + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = lE
	if lE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
C:
	if bX == 0 {
		goto D
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < lF {
		goto D
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = lG
	if lG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
D:
	if bW == 0 {
		goto E
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < lH {
		goto E
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = lI
	if lI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
E:
	if bV == 0 {
		goto F
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lJ {
		goto F
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = lK
	if lK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
F:
	if bL == 0 {
		goto G
	}
	lL = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lL {
		goto G
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lM
	if lM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
G:
	if bU == 0 {
		goto H
	}
	lN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < lN {
		goto H
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = lO
	if lO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
H:
	if bT == 0 {
		goto I
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < lP {
		goto I
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = lQ
	if lQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
I:
	if bS == 0 {
		goto J
	}
	lR = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < lR {
		goto J
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = lS
	if lS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
J:
	if bR == 0 {
		goto K
	}
	lT = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < lT {
		goto K
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = lU
	if lU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
K:
	if bQ == 0 {
		goto L
	}
	lV = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lV {
		goto L
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lW
	if lW != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
L:
	if bP == 0 {
		goto M
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < lX {
		goto M
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = lY
	if lY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
M:
	if bO == 0 {
		goto N
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < lZ {
		goto N
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = l4
	if l4 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
N:
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if cZ == 0 {
		goto O
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < l5 {
		goto O
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = l6
	if l6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
O:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if c0 == 0 {
		goto P
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < l7 {
		goto P
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = l8
	if l8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
P:
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if c1 == 0 {
		b1 = bK
		goto g
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < l9 {
		b1 = bK
		goto g
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ma
	if ma != 0 {
		b1 = bK
		goto g
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
	b1 = bK
	goto g
av:
	eR = 3
	eS = l2 & eR
	if eS == eR {
		dh = l2
		goto bH
	}
	de = b + 80 + l2<<2
	df = 0
bI:
	mq = *(*int32)(unsafe.Add(a, uint32(de)))
	if mq == 0 {
		goto bE
	}
	dg = df + 1
	if eS^dg != 3 {
		de = de + 4
		df = dg
		goto bI
	}
	dh = l2 + dg
bH:
	if uint32(l2) < 3 {
		goto h
	}
	aU = b + 80 + dh<<2
	aV = dh
bJ:
	mr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if mr == 0 {
		b0 = aV
		goto c
	}
	ms = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	if ms != 0 {
		goto bK
	}
	b0 = aV + 1
	goto c
bz:
	dd = 0
	mo = m.G1
	mp = Fn1956(m, l3, eK, b+96, dd, b+80, l2, b2, mo+55740, dd)
	a = m.M
	if mp < dd {
		goto e
	}
	goto av
as:
	if l2 != 3 {
		goto bB
	}
	da = *(*int32)(unsafe.Add(a, uint32(l1)))
	eO = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < eO {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = eO + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < eP {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = eP + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < eQ {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = eQ + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	goto h
at:
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	eN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < eN {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = eN + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c8
	c9 = 0
	mj = m.G1
	mk = Fn1956(m, l3, eK, b+96, c9, b+80, l2, b2, mj+55740, c9)
	a = m.M
	if mk < c9 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto av
au:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < eM {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = eM + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c7
	goto at
bA:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < eL {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = eL + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c6
	goto au
bK:
	mt = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	if mt == 0 {
		goto bC
	}
	mu = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	if mu == 0 {
		goto bD
	}
	eT = aV + 4
	if eT != 3 {
		aU = aU + 16
		aV = eT
		goto bJ
	}
	goto h
bF:
	bh = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bi
	dj = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mC
	eV = bi
	aC = bi
	aD = bi
	aE = bi
bR:
	mD = *(*int32)(unsafe.Add(a, uint32(b+96+eV<<2)))
	Z = Fn1806(m, aX, mD)
	a = m.M
	if Z == 0 {
		goto bS
	}
	bj = *(*int32)(unsafe.Add(a, uint32(Z)))
	mE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	switch mE {
	case 0:
		goto bT
	case 1:
		goto bU
	case 2:
		goto bV
	default:
		dn = bj
		eX = aC
		eY = aD
		eZ = aE
	}
bW:
	if 1073741823 < dn {
		goto aw
	}
	e0 = dn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = e0
	if e0 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	mF = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b6 = mF
	b7 = eX
	b8 = eY
	b9 = eZ
ax:
	e1 = b6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = e1
	if b6 < 2 {
		eV = e1
		aC = b7
		aD = b8
		aE = b9
		goto bR
	}
	f = b7
	e = b8
	c = b9
bX:
	e2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < e2 {
		goto ay
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = e3
	if e3 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ay:
	e4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = e4
	e5 = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mG
	e6 = 244
	mH = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[31])))
	aY = Fn1805(m, mH, b+96, 1)
	a = m.M
	if aY != 0 {
		goto bY
	}
	e7 = e4
	e8 = f
	e9 = e
	fa = e6
	fb = c
bZ:
	la = e7
	lb = e8
	lc = e9
	ld = fa
	le = 0
	lf = fb
b0:
	L = 0
	u = L
	k = L
	l = L
	n = la
	v = lb
	w = lc
	x = ld
	o = le
	p = L
	q = L
	y = L
	z = L
	A = L
	B = L
	C = L
	D = L
	E = L
	F = L
	G = L
	H = L
	I = L
	J = lf
	goto a
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fc
	mI = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[30])))
	aF = Fn1806(m, aY, mJ)
	a = m.M
	if aF != 0 {
		goto b1
	}
	la = 0
	lb = f
	lc = e
	ld = e6
	le = fc
	lf = c
	goto b0
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 3
	f = Z
	e = aD
	c = aE
	goto bX
bS:
	e7 = 0
	e8 = aC
	e9 = aD
	fa = eU
	fb = aE
	goto bZ
Q:
	eW = bj + 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = eW
	dn = eW
	eX = dk
	eY = dl
	eZ = dm
	goto bW
bV:
	if 1073741824 <= bj {
		goto b2
	}
	dk = Z
	dl = aD
	dm = aE
	goto Q
bU:
	if 1073741824 <= bj {
		goto b3
	}
	dk = aC
	dl = Z
	dm = aE
	goto Q
bT:
	if !(1073741824 <= bj) {
		dk = aC
		dl = aD
		dm = Z
		goto Q
	}
	b6 = 0
	b7 = aC
	b8 = aD
	b9 = Z
	goto ax
b3:
	b6 = 1
	b7 = aC
	b8 = Z
	b9 = aE
	goto ax
b1:
	do = *(*int32)(unsafe.Add(a, uint32(aF)))
	mK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mK != 0 {
		dp = do
		ca = 0
		goto az
	}
	if do <= 1073741823 {
		goto b4
	}
	h = aF
R:
	ff = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ff {
		goto aA
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fg
	if fg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aA:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fi {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = fi + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f
	mL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	mM = m.G21
	if mL != mM {
		au = fh
		cb = -2147483647
		cc = bh
		goto S
	}
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < fj {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = fj + 1
b6:
	fk = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < fk {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = fk + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = 2
	ds = b + 96
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fl {
		au = bk
		cb = dr
		cc = ds
		goto S
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fm
	if fm != 0 {
		au = bk
		cb = dr
		cc = ds
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	au = bk
	cb = dr
	cc = ds
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mv
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fn = 0
	av = Fn1810(m, cd, cc, cb, fn)
	a = m.M
	if au == fn {
		goto T
	}
	fo = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fo {
		goto T
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fp
	if fp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
T:
	fq = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fq {
		goto aB
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = fr
	if fr != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aB:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ce
	if av == ce {
		k4 = ce
		goto aC
	}
	mN = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[32])))
	mO = *(*int32)(unsafe.Add(a, uint32(av)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if ft == 0 {
		goto b8
	}
	mP = m.T0[ft].(func(*base.Module, int32, int32) int32)(m, av, fs)
	a = m.M
	P = mP
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = P
	if P != 0 {
		goto ca
	}
	dt = 0
	k5 = dt
	k6 = ce
	k7 = dt
	k8 = dt
	k9 = av
cb:
	Y = 0
	u = Y
	k = k5
	l = Y
	n = k6
	v = f
	w = e
	x = 246
	o = k7
	p = k8
	q = k9
	y = Y
	z = Y
	A = Y
	B = Y
	C = Y
	D = Y
	E = Y
	F = Y
	G = Y
	H = Y
	I = h
	J = c
	goto a
az:
	if 1073741823 < dp {
		h = ca
		goto R
	}
	fe = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fe
	if fe != 0 {
		h = ca
		goto R
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	h = ca
	goto R
b4:
	fd = do + 1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fd
	dp = fd
	ca = aF
	goto az
aC:
	cW = 0
	k5 = cW
	k6 = k4
	k7 = cW
	k8 = cW
	k9 = cW
	goto cb
b8:
	mQ = m.Env.PyObject_GetAttr(m, av, fs)
	a = m.M
	P = mQ
	goto b9
ca:
	fu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fu {
		goto aD
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fv
	if fv != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	fw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fw {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = fw + 1
cc:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cf
	mR = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	g = m.Env.PyObject_VectorcallMethod(m, mS, b+96, int32(-2147483647), cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	fx = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fx {
		goto U
	}
	du = fx + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = du
	if du != 0 {
		fz = du
		goto cd
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fy {
		goto U
	}
	fz = fy
cd:
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fA
	if fA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
U:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fB
	if g == fB {
		k4 = cf
		goto aC
	}
	i = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i
	if i == 0 {
		N = 0
		u = N
		k = N
		l = N
		n = cf
		v = f
		w = e
		x = 247
		o = N
		p = N
		q = N
		y = N
		z = N
		A = N
		B = N
		C = N
		D = N
		E = N
		F = N
		G = N
		H = g
		I = h
		J = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	mT = m.G5
	fC = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < fC {
		goto ce
	}
	mU = m.G5
	*(*int32)(unsafe.Add(a, uint32(mU))) = fC + 1
ce:
	fD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fD
	fE = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[34])))
	dv = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[35])))
	mW = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, mV, dv, mW)
	a = m.M
	if bl == fD {
		goto cf
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < fF {
		ap = bl
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = fF + 1
	ap = bl
aE:
	m2 = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	m3 = m.G21
	if m2 == m3 {
		goto cg
	}
	cg = 0
	aG = ap
	ch = -2147483645
	ci = b + 96 | 4
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	m4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = m4
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = m6
	fM = 0
	m7 = Fn1810(m, aG, ci, ch, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = m7
	cj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cj == fM {
		goto W
	}
	fN = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fN {
		goto W
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fO
	if fO != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
W:
	ck = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ck
	fP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fP {
		goto aF
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = fQ
	if fQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aF:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	m8 = m.G5
	cl = 251
	if aq == 0 {
		eF = ck
		eG = cl
		eH = m8
		goto X
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m9 = m.G32
	if fR == m9 {
		goto ch
	}
	na = m.G31
	if fR != na {
		goto ci
	}
ch:
	fS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = fS + 1
cj:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fT
	aa = aq
	dy = fT
ck:
	fV = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < fV {
		goto aG
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = fW
	if fW != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
aG:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fX
	ne = m.G5
	d = ne
	co = fX
Y:
	t = co
cl:
	if dy != 0 {
		goto cm
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ng = m.G32
	fY = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if nf != ng {
		goto cn
	}
	if fY <= a0 {
		goto i
	}
	nh = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(nh+a0<<2)))
	fZ = *(*int32)(unsafe.Add(a, uint32(dz)))
	if fZ < 1073741824 {
		dB = dz
		f1 = fZ
		goto aH
	}
	cp = dz
	dC = a0
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dC + 1
	j = cp
co:
	if t == 0 {
		goto Z
	}
	kz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < kz {
		goto Z
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = kA
	if kA != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Z:
	kB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = kB
	pN = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[37])))
	pO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(pO)+72))
	if kD == kB {
		goto cp
	}
	pP = m.T0[kD].(func(*base.Module, int32, int32) int32)(m, j, kC)
	a = m.M
	aR = pP
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aR
	eE = 0
	if aR == eE {
		goto aJ
	}
	pR = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[38])))
	pS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kF = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if kF == 0 {
		goto cr
	}
	pT = m.T0[kF].(func(*base.Module, int32, int32) int32)(m, j, kE)
	a = m.M
	aS = pT
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aS
	if aS == 0 {
		goto aJ
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kG {
		goto aK
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = kH
	if kH != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	kI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < kI {
		goto aL
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = kJ
	if kJ != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	if aR != aS {
		goto ct
	}
	kK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kK {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = kK + 1
cu:
	kL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < kL {
		d = j
		co = j
		goto Y
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kM
	if kM != 0 {
		d = j
		co = j
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	d = j
	co = j
	goto Y
aM:
	aB = 0
	u = aB
	k = kW
	l = kX
	n = kY
	v = f
	w = e
	x = kZ
	o = k0
	p = k1
	q = k2
	y = aB
	z = aB
	A = aB
	B = aB
	C = aB
	D = aB
	E = aB
	F = k3
	G = i
	H = g
	I = h
	J = c
	goto a
X:
	bJ = 0
	kW = bJ
	kX = bJ
	kY = eF
	kZ = eG
	k0 = bJ
	k1 = bJ
	k2 = bJ
	k3 = eH
	goto aM
aN:
	eF = 0
	eG = 251
	eH = kV
	goto X
cf:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto cv
	}
	mX = m.G16
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	mZ = m.G5
	m0 = m.Env.PyErr_GivenExceptionMatches(m, fG, mY)
	a = m.M
	if m0 == 0 {
		kV = mZ
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	m1 = m.G5
	fH = Fn1820(m, dv)
	a = m.M
	if fH == 0 {
		kV = m1
		goto aN
	}
	ap = fH
	goto aE
cg:
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	bm = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fI {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fI + 1
cw:
	fJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fJ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fJ + 1
cx:
	dw = 4
	dx = b + 96
	fK = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fK {
		cg = aZ
		aG = bm
		ch = dw
		ci = dx
		goto V
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fL
	if fL != 0 {
		cg = aZ
		aG = bm
		ch = dw
		ci = dx
		goto V
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	cg = aZ
	aG = bm
	ch = dw
	ci = dx
	goto V
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = -1
	nb = m.G5
	cm = m.Env.PyObject_GetIter(m, aq)
	a = m.M
	if cm == 0 {
		eF = ck
		eG = cl
		eH = nb
		goto X
	}
	nc = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(nc)+112))
	nd = m.G5
	if fU != 0 {
		aa = cm
		dy = fU
		goto ck
	}
	cn = 0
	kW = cn
	kX = cm
	kY = ck
	kZ = cl
	k0 = cn
	k1 = cn
	k2 = cn
	k3 = nd
	goto aM
aO:
	ah = 0
	u = j
	k = ah
	l = aa
	n = kT
	v = f
	w = e
	x = kU
	o = ah
	p = ah
	q = ah
	y = ah
	z = ah
	A = ah
	B = ah
	C = ah
	D = ah
	E = ah
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
aJ:
	kT = eE
	kU = 252
	goto aO
cy:
	kT = kS
	kU = 255
	goto aO
aP:
	aQ = 0
	u = t
	k = ks
	l = kt
	n = ku
	v = f
	w = e
	x = kv
	o = kw
	p = kx
	q = ky
	y = aQ
	z = aQ
	A = aQ
	B = aQ
	C = aQ
	D = aQ
	E = aQ
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
i:
	f3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < f3 {
		goto aQ
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = f4
	if f4 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aQ:
	nm = m.G5
	nn = m.G10
	no = m.G9
	f5 = base.B2i32(d == no) | (base.B2i32(d == nn) | base.B2i32(d == nm))
	if f5 != 1 {
		goto cz
	}
	np = m.G9
	f8 = base.B2i32(d == np)
cA:
	if f8 != 0 {
		goto cB
	}
	a1 = 0
	S = a1
	T = a1
	U = a1
	V = a1
	W = a1
	cz = a1
aa:
	oN = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[39])))
	oO = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(oO)+72))
	if h9 == 0 {
		goto cC
	}
	oP = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, aW, h8)
	a = m.M
	aK = oP
cD:
	ia = 276
	dW = 0
	if aK == dW {
		cP = dW
		cQ = ia
		goto j
	}
	oR = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[40])))
	oS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(oS)+72))
	if ic == 0 {
		goto cE
	}
	oT = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, h, ib)
	a = m.M
	aL = oT
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aL
	if aL == 0 {
		eh = aK
		ei = dW
		ej = ia
		goto ab
	}
	id = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < id {
		goto aR
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ie
	if ie != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aR:
	ig = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ig {
		goto aS
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ih
	if ih != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aS:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dX
	if f5 == dX {
		goto cG
	}
	oV = m.G9
	ij = base.B2i32(d == oV)
cH:
	ik = 0
	if ij != 0 {
		goto cI
	}
	bA = ik
	bB = 0
aT:
	js = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < js {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = js + 1
cJ:
	jt = 298
	a9 = Fn1994(m, i)
	a = m.M
	if a9 != 0 {
		goto cK
	}
	ju = 0
	jv = ju
	jw = ju
cL:
	jx = 0
	u = t
	k = jx
	l = jx
	n = 0
	v = f
	w = e
	x = jt
	o = jv
	p = jw
	q = e
	y = bA
	z = bB
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cm:
	dD = m.T0[dy].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dD
	if dD != 0 {
		j = dD
		goto co
	}
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 == 0 {
		goto i
	}
	nj = m.G23
	nk = *(*int32)(unsafe.Add(a, uint32(nj)))
	nl = Fn1842(m, f2, nk)
	a = m.M
	if nl != 0 {
		goto cM
	}
	bn = 0
	ks = bn
	kt = aa
	ku = bn
	kv = cl
	kw = bn
	kx = bn
	ky = bn
	goto aP
aH:
	*(*int32)(unsafe.Add(a, uint32(dB))) = f1 + 1
	ni = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cp = dB
	dC = ni
	goto aI
cn:
	if fY <= a0 {
		goto i
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aa+16+a0<<2)))
	f0 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < f0 {
		cp = dA
		dC = a0
		goto aI
	}
	dB = dA
	f1 = f0
	goto aH
cM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aU:
	bI = 0
	ks = bI
	kt = bI
	ku = kq
	kv = kr
	kw = bI
	kx = bI
	ky = bI
	goto aP
cz:
	f6 = 0
	f7 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if f6 <= f7 {
		f8 = f7
		goto cA
	}
	kq = f6
	kr = 257
	goto aU
aV:
	u = t
	k = kg
	l = aw
	n = kh
	v = f
	w = e
	x = ki
	o = kj
	p = kk
	q = kl
	y = km
	z = kn
	A = ko
	B = kp
	C = K
	D = O
	E = Q
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
aW:
	kg = j7
	kh = j8
	ki = j9
	kj = ka
	kk = kb
	kl = kc
	km = kd
	kn = ke
	ko = kf
	kp = j6
	goto aV
ac:
	j5 = 0
	j6 = ew
	j7 = ex
	j8 = ey
	j9 = ez
	ka = eA
	kb = eB
	kc = eC
	kd = j5
	ke = j5
	kf = eD
	goto aW
aX:
	j4 = 0
	ew = jZ
	ex = j4
	ey = j0
	ez = j1
	eA = j2
	eB = j3
	eC = j4
	eD = R
	goto ac
d:
	jY = 0
	jZ = bF
	j0 = bG
	j1 = bH
	j2 = jY
	j3 = jY
	goto aX
ad:
	bF = s
	bG = ev
	bH = 263
	goto d
ae:
	bF = s
	bG = eu
	bH = 264
	goto d
af:
	jZ = er
	j0 = es
	j1 = et
	j2 = 0
	j3 = ct
	goto aX
k:
	er = ad
	es = 0
	et = 271
	goto af
aY:
	jX = 0
	j6 = ad
	j7 = jR
	j8 = jS
	j9 = jT
	ka = jU
	kb = jV
	kc = jW
	kd = jX
	ke = jX
	kf = af
	goto aW
l:
	jR = cR
	jS = cS
	jT = cT
	jU = cU
	jV = cV
	jW = c
	goto aY
cB:
	nq = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[41])))
	nr = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if ga == 0 {
		goto cN
	}
	ns = m.T0[ga].(func(*base.Module, int32, int32) int32)(m, aW, f9)
	a = m.M
	Q = ns
cO:
	if Q != 0 {
		goto cP
	}
	kq = 0
	kr = 258
	goto aU
cN:
	nt = m.Env.PyObject_GetAttr(m, aW, f9)
	a = m.M
	Q = nt
	goto cO
cP:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gb
	nu = m.G5
	if b4 != nu {
		goto cQ
	}
	gc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = gc + 16426
	nv = m.G4
	nw = *(*int32)(unsafe.Add(a, uint32(nv)))
	nx = m.Env.PyErr_Format(m, nw, gc+104538, b)
	a = m.M
	ge = 259
cR:
	ab = 0
	u = t
	k = ab
	l = ab
	n = gb
	v = f
	w = e
	x = ge
	o = ab
	p = ab
	q = ab
	y = ab
	z = ab
	A = ab
	B = ab
	C = ab
	D = ab
	E = Q
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cS:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a2
	nA = m.G5
	nB = m.G10
	nC = m.G9
	gf = base.B2i32(Q == nC)
	gg = a2
	R = a2
	gh = a2
	gi = a2
	gj = a2
cT:
	dE = gg
	a3 = gh
	dF = gi
	dG = gj
aZ:
	ac = dE
	ai = dF
	aj = dG
a0:
	ax = 0
	nD = *(*int32)(unsafe.Add(a, uint32(b)+128))
	nE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	nF = Fn1981(m, aw, nD, b+136, b+132, b+140, nE)
	a = m.M
	switch nF + 1 {
	case 0:
		u = t
		k = ax
		l = aw
		n = ax
		v = f
		w = e
		x = gd
		o = ax
		p = ax
		q = ax
		y = ax
		z = ax
		A = R
		B = ac
		C = ai
		D = aj
		E = Q
		F = d
		G = i
		H = g
		I = h
		J = c
		goto a
	case 1:
		goto cU
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aj == 0 {
		goto ag
	}
	gk = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < gk {
		goto ag
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = gl
	if gl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ag:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gm
	K = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ai == gm {
		goto ah
	}
	gn = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < gn {
		goto ah
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = gp
	if gp != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ah:
	nG = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[42])))
	nH = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(nH)+72))
	if gr == 0 {
		goto cV
	}
	nI = m.T0[gr].(func(*base.Module, int32, int32) int32)(m, K, gq)
	a = m.M
	s = nI
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = s
	if s != 0 {
		goto cX
	}
	a4 = 0
	kg = a4
	kh = ax
	ki = 260
	kj = a4
	kk = a4
	kl = a4
	km = a4
	kn = a4
	ko = R
	kp = ac
	goto aV
cQ:
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[43])))
	aw = Fn1982(m, b4, 0, nz, b+128, b+124)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aw
	gd = 259
	if aw != 0 {
		goto cS
	}
	ge = gd
	goto cR
m:
	n7 = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[44])))
	n8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ho = *(*int32)(unsafe.Add(a, uint32(n8)+72))
	if ho == 0 {
		goto cY
	}
	n9 = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, K, hn)
	a = m.M
	ae = n9
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ae
	if ae == 0 {
		goto k
	}
	ob = m.G9
	if ae == ob {
		goto a1
	}
	oc = m.G10
	if ae == oc {
		goto a1
	}
	od = m.G5
	if ae != od {
		goto c0
	}
a1:
	oe = m.G9
	hr = base.B2i32(ae == oe)
c1:
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < hs {
		goto a2
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ht
	if ht != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
a2:
	af = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = af
	if hr != 0 {
		goto c2
	}
	if af == 0 {
		goto k
	}
	of = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[45])))
	og = *(*int32)(unsafe.Add(a, uint32(a6)))
	hv = *(*int32)(unsafe.Add(a, uint32(og)+72))
	if hv == 0 {
		goto c3
	}
	oh = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, K, hu)
	a = m.M
	aH = oh
c4:
	if aH == 0 {
		goto k
	}
	hw = 0
	oj = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[45])))
	ol = m.Env.PyDict_SetItem(m, af, ok, aH)
	a = m.M
	if hw <= ol {
		goto c5
	}
	dP = 0
	ew = ad
	ex = dP
	ey = hw
	ez = 271
	eA = dP
	eB = dP
	eC = aH
	eD = R
	goto ac
c6:
	hk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hk {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = hk + 1
c7:
	dO = K + 4
	hl = *(*int32)(unsafe.Add(a, uint32(s)))
	if hl <= 1073741823 {
		goto c8
	}
	ad = O
	a6 = dO
	goto m
a3:
	n1 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	n2 = m.G21
	if n1 == n2 {
		goto c9
	}
	br = ay
	g7 = bh
	a5 = 0
	g8 = -2147483647
da:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	g9 = 0
	ak = Fn1810(m, br, g7, g8, g9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	if a5 == g9 {
		goto ai
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ha {
		goto ai
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = hb
	if hb != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ai:
	hc = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hc {
		goto a4
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hd
	if hd != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a4:
	dN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dN
	if ak == dN {
		eu = dN
		goto ae
	}
	n3 = m.G9
	if ak == n3 {
		goto a5
	}
	n4 = m.G10
	if ak == n4 {
		goto a5
	}
	n5 = m.G5
	if ak != n5 {
		goto db
	}
a5:
	n6 = m.G9
	hg = base.B2i32(ak == n6)
dc:
	hh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hh {
		goto a6
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hi
	if hi != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a6:
	hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hj
	if hg == hj {
		dE = s
		a3 = gW
		dF = K
		dG = O
		goto aZ
	}
	goto c6
cU:
	g1 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < g1 {
		S = R
		T = ac
		U = ai
		V = aj
		W = Q
		cz = a3
		goto aa
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = g2
	if g2 != 0 {
		S = R
		T = ac
		U = ai
		V = aj
		W = Q
		cz = a3
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	S = R
	T = ac
	U = ai
	V = aj
	W = Q
	cz = a3
	goto aa
dd:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gx
	gy = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[34])))
	dI = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[46])))
	nL = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	bo = m.Env.X_PyDict_GetItem_KnownHash(m, nK, dI, nL)
	a = m.M
	if bo == gx {
		goto de
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < gz {
		ar = bo
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = gz + 1
	ar = bo
a7:
	nP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	nQ = m.G21
	if nP == nQ {
		goto df
	}
	bp = ar
	gG = 0
	gH = bh
	gI = -2147483647
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gG
	gJ = 0
	nR = Fn1810(m, bp, gH, gI, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = nR
	cs = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cs == gJ {
		goto aj
	}
	gK = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < gK {
		goto aj
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = gL
	if gL != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	gM = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gM {
		goto a8
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gN
	if gN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
a8:
	ct = 0
	as = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if as != 0 {
		goto dh
	}
	er = s
	es = 0
	et = 263
	goto af
cV:
	nJ = m.Env.PyObject_GetAttr(m, K, gq)
	a = m.M
	s = nJ
	goto cW
cX:
	if ac == 0 {
		goto ak
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < gs {
		goto ak
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = gt
	if gt != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	dH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dH
	gu = m.Env.PyDict_Contains(m, i, O)
	a = m.M
	if gu < dH {
		gw = dH
		goto di
	}
	if gu == 1 {
		ac = s
		ai = K
		aj = O
		goto a0
	}
	cq = 0
	gv = m.Env.PyDict_Contains(m, i, s)
	a = m.M
	if cq <= gv {
		goto dj
	}
	gw = cq
di:
	bF = s
	bG = gw
	bH = 261
	goto d
dj:
	if gv == 1 {
		ac = s
		ai = K
		aj = O
		goto a0
	}
	goto dd
de:
	gA = m.Env.PyErr_Occurred(m)
	a = m.M
	if gA == 0 {
		goto dk
	}
	nM = m.G16
	nN = *(*int32)(unsafe.Add(a, uint32(nM)))
	nO = m.Env.PyErr_GivenExceptionMatches(m, gA, nN)
	a = m.M
	if nO == 0 {
		ev = cq
		goto ad
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dk:
	gB = Fn1820(m, dI)
	a = m.M
	if gB == 0 {
		ev = cq
		goto ad
	}
	ar = gB
	goto a7
df:
	cr = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	dJ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gC {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gC + 1
dl:
	gD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < gD {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = gD + 1
dm:
	gE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gE {
		goto a9
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gF
	if gF != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a9:
	bp = dJ
	gG = cr
	gH = b + 96
	gI = 2
	goto dg
dh:
	nS = m.G9
	if as == nS {
		goto ba
	}
	nT = m.G10
	if as == nT {
		goto ba
	}
	nU = m.G5
	if as != nU {
		goto dn
	}
ba:
	nV = m.G9
	gQ = base.B2i32(as == nV)
do:
	gR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < gR {
		goto bb
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = gS
	if gS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	if gQ != 0 {
		goto dp
	}
	if gf|(base.B2i32(Q == nB)|base.B2i32(Q == nA)) != 0 {
		gV = gf
		goto dq
	}
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if gU < gT {
		eu = gT
		goto ae
	}
	gV = gU
dq:
	gW = 1
	if gV == 0 {
		dE = s
		a3 = gW
		dF = K
		dG = O
		goto aZ
	}
	gX = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[34])))
	dK = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[46])))
	nX = *(*int32)(unsafe.Add(a, uint32(dK)+12))
	bq = m.Env.X_PyDict_GetItem_KnownHash(m, nW, dK, nX)
	a = m.M
	if bq == 0 {
		goto dr
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < gY {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = gY + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bq
	ay = bq
	goto a3
dn:
	gO = 0
	gP = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if gP < gO {
		ev = gO
		goto ad
	}
	gQ = gP
	goto do
dp:
	ad = s
	a6 = K + 4
	goto m
dr:
	gZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gZ == 0 {
		goto bc
	}
	nY = m.G16
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)))
	n0 = m.Env.PyErr_GivenExceptionMatches(m, gZ, nZ)
	a = m.M
	if n0 != 0 {
		goto dt
	}
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g0
	bF = s
	bG = g0
	bH = 264
	goto d
bc:
	dL = Fn1820(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dL
	if dL != 0 {
		ay = dL
		goto a3
	}
	er = s
	es = 0
	et = 264
	goto af
dt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bc
c9:
	cu = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < g3 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = g3 + 1
du:
	g4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < g4 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = g4 + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	g5 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < g5 {
		goto bd
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = g6
	if g6 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bd:
	br = cu
	g7 = b + 96
	a5 = dM
	g8 = 2
	goto da
db:
	he = 0
	hf = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	if hf < he {
		eu = he
		goto ae
	}
	hg = hf
	goto dc
c8:
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hm
	if hm != 0 {
		ad = O
		a6 = dO
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	ad = O
	a6 = dO
	goto m
cY:
	oa = m.Env.PyObject_GetAttr(m, K, hn)
	a = m.M
	ae = oa
	goto cZ
c0:
	hp = 0
	hq = m.Env.PyObject_IsTrue(m, ae)
	a = m.M
	if hp <= hq {
		hr = hq
		goto c1
	}
	bF = ad
	bG = hp
	bH = 271
	goto d
n:
	hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hz
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = af
	if R == hz {
		goto al
	}
	hA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hA {
		goto al
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = hB
	if hB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
al:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hC
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hD {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hD + 1
dw:
	om = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[47])))
	on = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hF = *(*int32)(unsafe.Add(a, uint32(on)+72))
	if hF == 0 {
		goto dx
	}
	oo = m.T0[hF].(func(*base.Module, int32, int32) int32)(m, c, hE)
	a = m.M
	al = oo
dy:
	if al != 0 {
		goto dz
	}
	dQ = 0
	cR = dQ
	cS = dQ
	cT = 273
	cU = dQ
	cV = ct
	goto l
c2:
	if af == 0 {
		goto k
	}
	goto n
c3:
	oi = m.Env.PyObject_GetAttr(m, K, hu)
	a = m.M
	aH = oi
	goto c4
c5:
	hx = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hx {
		goto n
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hy
	if hy != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto n
dx:
	op = m.Env.PyObject_GetAttr(m, c, hE)
	a = m.M
	al = op
	goto dy
dz:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		hG = 0
		cR = al
		cS = hG
		cT = 273
		cU = hG
		cV = ct
		goto l
	}
	oq = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[48])))
	or = *(*int32)(unsafe.Add(a, uint32(a6)))
	hI = *(*int32)(unsafe.Add(a, uint32(or)+72))
	if hI == 0 {
		goto dA
	}
	os = m.T0[hI].(func(*base.Module, int32, int32) int32)(m, K, hH)
	a = m.M
	aI = os
dB:
	if aI != 0 {
		goto dC
	}
	hK = 0
	hL = ct
dD:
	cR = al
	cS = hK
	cT = 273
	cU = ag
	cV = hL
	goto l
dA:
	ot = m.Env.PyObject_GetAttr(m, K, hH)
	a = m.M
	aI = ot
	goto dB
dE:
	hM = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hM {
		goto be
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hN
	if hN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
be:
	ox = m.G5
	if af != ox {
		goto dF
	}
	oy = m.G1
	oz = m.G12
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	m.Env.PyErr_SetString(m, oA, oy+56954)
	a = m.M
	oB = m.G5
	hO = 0
	ew = ad
	ex = al
	ey = hO
	ez = 273
	eA = hO
	eB = ag
	eC = c
	eD = oB
	goto ac
dC:
	hJ = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[48])))
	ow = m.Env.PyDict_SetItem(m, ag, ov, aI)
	a = m.M
	if hJ <= ow {
		goto dE
	}
	hK = aI
	hL = hJ
	goto dD
dF:
	dR = *(*int32)(unsafe.Add(a, uint32(af)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(dR)+84))
	oD = m.G33
	if dR == oD {
		goto bf
	}
	if oC&536870912 != 0 {
		goto bf
	}
	oE = m.G33
	oF = m.Env.PyType_IsSubtype(m, dR, oE)
	a = m.M
	if oF == 0 {
		goto dG
	}
bf:
	oG = Fn1992(m, ag, af)
	a = m.M
	hP = oG
dH:
	hQ = 0
	if hQ <= hP {
		goto dI
	}
	cR = al
	cS = hQ
	cT = 273
	cU = 0
	cV = ag
	goto l
dG:
	oH = Fn1993(m, ag, af)
	a = m.M
	hP = oH
	goto dH
dI:
	oI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	oJ = m.G21
	if oI != oJ {
		aJ = c
		cv = -2147483646
		cw = bh
		goto am
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dS
	bs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < hR {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = hR + 1
dJ:
	hS = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hS {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hS + 1
dK:
	dT = 3
	dU = b + 96
	hT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hT {
		aJ = bs
		cv = dT
		cw = dU
		goto am
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hU
	if hU != 0 {
		aJ = bs
		cv = dT
		cw = dU
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aJ = bs
	cv = dT
	cw = dU
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	oK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = oK
	oL = m.Env.PyObject_VectorcallDict(m, aJ, cw, cv, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = oL
	cx = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cx == 0 {
		goto an
	}
	hV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < hV {
		goto an
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = hW
	if hW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	hX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < hX {
		goto bg
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hY
	if hY != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bg:
	hZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hZ {
		goto bh
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = h0
	if h0 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bh:
	h1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < h1 {
		goto bi
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h2
	if h2 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bi:
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if h3 != 0 {
		goto dL
	}
	h5 = 0
dM:
	cy = 0
	jR = cy
	jS = h5
	jT = 272
	jU = cy
	jV = cy
	jW = cy
	goto aY
dN:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+140))
	h6 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < h6 {
		goto bj
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = h7
	if h7 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gg = ad
	R = af
	gh = a3
	gi = K
	gj = O
	goto cT
dL:
	h4 = 0
	oM = m.Env.PyDict_SetItem(m, i, ad, h3)
	a = m.M
	if h4 <= oM {
		goto dN
	}
	h5 = h4
	goto dM
cC:
	oQ = m.Env.PyObject_GetAttr(m, aW, h8)
	a = m.M
	aK = oQ
	goto cD
ao:
	jQ = 0
	u = t
	k = ek
	l = el
	n = em
	v = f
	w = e
	x = en
	o = eo
	p = ep
	q = eq
	y = jQ
	z = jQ
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
j:
	bE = 0
	ek = bE
	el = bE
	em = cP
	en = cQ
	eo = bE
	ep = bE
	eq = bE
	goto ao
cE:
	oU = m.Env.PyObject_GetAttr(m, h, ib)
	a = m.M
	aL = oU
	goto cF
ab:
	cO = 0
	ek = cO
	el = eh
	em = ei
	en = ej
	eo = cO
	ep = cO
	eq = cO
	goto ao
cG:
	ii = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ii {
		ij = ii
		goto cH
	}
	cP = dX
	cQ = 279
	goto j
b:
	Fn1787(m, bg)
	a = m.M
	jP = 0
	u = t
	k = bc
	l = bd
	n = az
	v = f
	w = e
	x = 286
	o = jP
	p = be
	q = bf
	y = jP
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cI:
	il = 0
	if base.B2i32(aK != aL)&base.B2i32(cz == il) != 0 {
		bA = ik
		bB = il
		goto aT
	}
	oW = m.G1
	im = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[49])))
	oX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	in = *(*int32)(unsafe.Add(a, uint32(oX)+72))
	if in == 0 {
		goto dO
	}
	oY = m.T0[in].(func(*base.Module, int32, int32) int32)(m, c, im)
	a = m.M
	cA = oY
dP:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cA
	io = 283
	dY = 0
	if cA == dY {
		cP = dY
		cQ = io
		goto j
	}
	aM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if aM == 0 {
		cP = dY
		cQ = io
		goto j
	}
	o0 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[50])))
	ip = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ip {
		iq = dZ
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ip + 1
	o1 = m.G1
	o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[50])))
	iq = o2
dQ:
	*(*int32)(unsafe.Add(a, uint32(aM)+20)) = cA
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = iq
	ir = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ir
	o3 = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[38])))
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	it = *(*int32)(unsafe.Add(a, uint32(o4)+72))
	if it == ir {
		goto dR
	}
	o5 = m.T0[it].(func(*base.Module, int32, int32) int32)(m, c, is)
	a = m.M
	cB = o5
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	iu = 284
	cC = 0
	if cB == cC {
		eh = aM
		ei = cC
		ej = iu
		goto ab
	}
	bt = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if bt == 0 {
		eh = aM
		ei = cC
		ej = iu
		goto ab
	}
	o7 = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[51])))
	iv = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < iv {
		iw = d0
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = iv + 1
	o8 = m.G1
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[51])))
	iw = o9
dT:
	*(*int32)(unsafe.Add(a, uint32(bt)+20)) = cB
	*(*int32)(unsafe.Add(a, uint32(bt)+16)) = iw
	am = m.Env.PyList_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	if am != 0 {
		goto dU
	}
	d1 = 0
	ek = d1
	el = aM
	em = cC
	en = 282
	eo = d1
	ep = d1
	eq = bt
	goto ao
dO:
	oZ = m.Env.PyObject_GetAttr(m, c, im)
	a = m.M
	cA = oZ
	goto dP
dR:
	o6 = m.Env.PyObject_GetAttr(m, c, is)
	a = m.M
	cB = o6
	goto dS
dU:
	ix = *(*int32)(unsafe.Add(a, uint32(am)+12))
	*(*int32)(unsafe.Add(a, uint32(ix)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(ix))) = aM
	az = 0
	iy = m.Env.PyList_New(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iy
	if iy == az {
		bc = az
		bd = az
		be = az
		bf = az
		bg = az
		goto b
	}
	iz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	pa = m.G32
	if iz == pa {
		goto dV
	}
	pb = m.G31
	if iz != pb {
		goto dW
	}
dV:
	iA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iA {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iA + 1
dX:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = iB
	d2 = iB
	X = g
dY:
	aN = 0
dZ:
	if d2 != 0 {
		goto d0
	}
	pd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	pe = m.G32
	iD = *(*int32)(unsafe.Add(a, uint32(X)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if pd != pe {
		goto d1
	}
	if iD <= bv {
		goto o
	}
	pf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(pf+bv<<2)))
	iE = *(*int32)(unsafe.Add(a, uint32(d3)))
	if iE < 1073741824 {
		d5 = d3
		iG = iE
		goto bk
	}
	d6 = d3
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bv + 1
	ao = d6
d2:
	if aN == 0 {
		goto ap
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < jg {
		goto ap
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = jh
	if jh != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ap:
	py = m.G1
	ji = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[52])))
	pz = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(pz)+72))
	if jj == 0 {
		goto d3
	}
	pA = m.T0[jj].(func(*base.Module, int32, int32) int32)(m, ao, ji)
	a = m.M
	cJ = pA
d4:
	if cJ != 0 {
		goto d5
	}
	jk = 0
	jq = jk
	jr = jk
d6:
	bc = jq
	bd = 0
	be = jr
	bf = X
	bg = ao
	goto b
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = -1
	a7 = 0
	cD = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if cD == a7 {
		bc = a7
		bd = a7
		be = a7
		bf = a7
		bg = a7
		goto b
	}
	bu = 0
	pc = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(pc)+112))
	if iC == bu {
		bc = bu
		bd = bu
		be = bu
		bf = cD
		bg = bu
		goto b
	}
	d2 = iC
	X = cD
	goto dY
d7:
	jq = at
	jr = 0
	goto d6
o:
	iJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iJ {
		goto bm
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iK
	if iK != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bm:
	Fn1787(m, aN)
	a = m.M
	iL = 0
	cE = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pj = m.Env.PyObject_RichCompare(m, cE, am, int32(2))
	a = m.M
	iM = Fn1973(m, pj)
	a = m.M
	if iL <= iM {
		goto d8
	}
	je = iL
	jf = 286
d9:
	a8 = 0
	u = t
	k = a8
	l = a8
	n = je
	v = f
	w = e
	x = jf
	o = a8
	p = a8
	q = a8
	y = a8
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
d0:
	iH = m.T0[d2].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if iH != 0 {
		ao = iH
		goto d2
	}
	iI = m.Env.PyErr_Occurred(m)
	a = m.M
	if iI == 0 {
		goto o
	}
	pg = m.G23
	ph = *(*int32)(unsafe.Add(a, uint32(pg)))
	pi = Fn1842(m, iI, ph)
	a = m.M
	if pi != 0 {
		goto ea
	}
	d7 = 0
	bc = d7
	bd = d7
	be = d7
	bf = X
	bg = aN
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(d5))) = iG + 1
	d6 = d5
	goto bl
d1:
	if iD <= bv {
		goto o
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(X+16+bv<<2)))
	iF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < iF {
		d6 = d4
		goto bl
	}
	d5 = d4
	iG = iF
	goto bk
ea:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
d8:
	iN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < iN {
		goto bn
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = iO
	if iO != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bn:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = iP
	if iM == iP {
		goto eb
	}
	pk = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[53])))
	iQ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < iQ {
		bw = d8
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = iQ + 1
	pl = m.G1
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[53])))
	bw = pm
bo:
	cG = 0
	iT = m.Env.PySequence_Contains(m, b4, bw)
	a = m.M
	if cG <= iT {
		goto ec
	}
	jb = bw
	jc = cG
	jd = 0
ed:
	cI = 0
	u = t
	k = cI
	l = cI
	n = jc
	v = f
	w = e
	x = 294
	o = jd
	p = cI
	q = cI
	y = jb
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
eb:
	pn = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[52])))
	po = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iS = *(*int32)(unsafe.Add(a, uint32(po)+72))
	if iS == 0 {
		goto ee
	}
	pp = m.T0[iS].(func(*base.Module, int32, int32) int32)(m, d, iR)
	a = m.M
	cF = pp
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cF
	if cF != 0 {
		goto eg
	}
	je = 0
	jf = 291
	goto d9
ee:
	pq = m.Env.PyObject_GetAttr(m, d, iR)
	a = m.M
	cF = pq
	goto ef
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bw = cF
	goto bo
ec:
	an = bw
	iU = iT
eh:
	if iU != 1 {
		goto ei
	}
	pr = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(pr)+uint32(_consts[54])))
	bx = m.Env.PyNumber_InPlaceAdd(m, an, ps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bx
	if bx != 0 {
		goto ej
	}
	i9 = cG
	ja = 295
ek:
	by = 0
	u = t
	k = by
	l = by
	n = i9
	v = f
	w = e
	x = ja
	o = by
	p = by
	q = by
	y = an
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
ei:
	iY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iY {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iY + 1
el:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	pt = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[55])))
	if aO == 0 {
		i5 = d
		goto em
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < iZ {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = iZ + 1
en:
	pu = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[56])))
	pw = m.Env.PyObject_VectorcallMethod(m, pv, b+96, int32(-2147483647), aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pw
	i0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i0 {
		goto bp
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i1
	if i1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bp:
	i2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < i2 {
		goto bq
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = i3
	if i3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bq:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if i4 != 0 {
		goto eo
	}
	i5 = 0
em:
	cH = 0
	u = t
	k = cH
	l = cH
	n = cG
	v = f
	w = e
	x = 296
	o = cH
	p = cH
	q = i5
	y = an
	z = am
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
ep:
	jb = bx
	jc = 0
	jd = d9
	goto ed
ej:
	iV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iV {
		goto br
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iW
	if iW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
br:
	d9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d9
	iX = m.Env.PySequence_Contains(m, b4, bx)
	a = m.M
	if d9 <= iX {
		an = bx
		iU = iX
		goto eh
	}
	goto ep
eo:
	i6 = 0
	px = m.Env.PyDict_SetItem(m, i, an, i4)
	a = m.M
	if !(i6 <= px) {
		i9 = i6
		ja = 296
		goto ek
	}
	ea = *(*int32)(unsafe.Add(a, uint32(b)+140))
	i7 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < i7 {
		goto bs
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = i8
	if i8 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bA = an
	bB = am
	goto aT
d3:
	pB = m.Env.PyObject_GetAttr(m, ao, ji)
	a = m.M
	cJ = pB
	goto d4
d5:
	pC = m.G1
	jl = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[37])))
	pD = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	jm = *(*int32)(unsafe.Add(a, uint32(pD)+72))
	if jm == 0 {
		goto eq
	}
	pE = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, ao, jl)
	a = m.M
	cK = pE
er:
	if cK != 0 {
		goto es
	}
	jn = 0
et:
	bc = 0
	bd = cJ
	be = jn
	bf = X
	bg = ao
	goto b
eq:
	pF = m.Env.PyObject_GetAttr(m, ao, jl)
	a = m.M
	cK = pF
	goto er
eu:
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = cK
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = cJ
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	pG = *(*int32)(unsafe.Add(a, uint32(bz)+16))
	eb = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if pG <= eb {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = eb + 1
	pH = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(pH+eb<<2))) = at
	cL = 0
aq:
	if cL == 0 {
		aN = ao
		goto dZ
	}
	goto d7
es:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at != 0 {
		goto eu
	}
	jn = cK
	goto et
ev:
	ec = m.Env.PyList_Append(m, bz, at)
	a = m.M
	jo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jo {
		cL = ec
		goto aq
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jp
	if jp != 0 {
		cL = ec
		goto aq
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	cL = ec
	goto aq
ew:
	jy = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < jy {
		goto bt
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = jz
	if jz != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bt:
	pI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	pJ = m.G21
	if pI == pJ {
		goto ex
	}
	bb = 0
	cM = -2147483648
	aA = e
	cN = bh
ar:
	pK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = pK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	pL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[57])))
	if aP == 0 {
		jM = bb
		jN = ba
		jO = aA
		goto ey
	}
	jE = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jE {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = jE + 1
ez:
	pM = m.Env.PyObject_Vectorcall(m, aA, cN, cM, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = pM
	Fn1787(m, bb)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jF {
		goto bu
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jG
	if jG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bu:
	jH = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < jH {
		goto bv
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = jI
	if jI != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bv:
	jJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < jJ {
		goto bw
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = jK
	if jK != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bw:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if jL != 0 {
		goto eA
	}
	ef = 0
	jM = ef
	jN = ef
	jO = ef
ey:
	eg = 0
	u = t
	k = jM
	l = jN
	n = eg
	v = f
	w = e
	x = jt
	o = eg
	p = eg
	q = jO
	y = bA
	z = bB
	A = S
	B = T
	C = U
	D = V
	E = W
	F = d
	G = i
	H = g
	I = h
	J = c
	goto a
cK:
	ba = m.Env.PySequence_List(m, a9)
	a = m.M
	if ba != 0 {
		goto ew
	}
	jv = 0
	jw = a9
	goto cL
ex:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < jA {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = jA + 1
eB:
	jB = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jB {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = jB + 1
eC:
	ed = 1
	ee = b + 96
	jC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < jC {
		bb = bD
		cM = ed
		aA = bC
		cN = ee
		goto ar
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = jD
	if jD != 0 {
		bb = bD
		cM = ed
		aA = bC
		cN = ee
		goto ar
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bb = bD
	cM = ed
	aA = bC
	cN = ee
	goto ar
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	bK = jL
	bL = t
	bM = f
	bN = e
	bO = bA
	bP = bB
	bQ = S
	bR = T
	bS = U
	bT = V
	bU = W
	bV = d
	bW = i
	bX = g
	bY = h
	bZ = c
	goto bG
cp:
	pQ = m.Env.PyObject_GetAttr(m, j, kC)
	a = m.M
	aR = pQ
	goto cq
cr:
	pU = m.Env.PyObject_GetAttr(m, j, kE)
	a = m.M
	aS = pU
	goto cs
ct:
	pV = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[52])))
	pW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kO = *(*int32)(unsafe.Add(a, uint32(pW)+72))
	if kO == 0 {
		goto eD
	}
	pX = m.T0[kO].(func(*base.Module, int32, int32) int32)(m, j, kN)
	a = m.M
	aT = pX
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aT
	if aT == 0 {
		kS = eE
		goto bx
	}
	kP = 0
	pZ = m.Env.PyDict_SetItem(m, i, aT, j)
	a = m.M
	if pZ < kP {
		kS = kP
		goto bx
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kQ {
		goto by
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kR
	if kR != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	t = j
	goto cl
eD:
	pY = m.Env.PyObject_GetAttr(m, j, kN)
	a = m.M
	aT = pY
	goto eE
bx:
	goto cy
}
func Fn4587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dI, ke, b, au, co, cp, dJ, cq, dK, cr, dL, cs, dM, ct, dN, cu int32
	var dO, cv, dP, cw, dQ, cx, dR, kf, dS, kg, kh, ki, cy, dT, kj, kk int32
	var cz, dU, dV, kl, bu, dW, bv, dX, km, dY, kn, dZ, bw, d0, ko, d1 int32
	var kp, d2, bx, d3, kq, d4, kr, d5, by, d6, ks, d7, kt, d8, bz, ku int32
	var cA, kv, cB, d9, cC, ea, cD, eb, cE, ec, cF, ed, cG, ee, cH, ef int32
	var cI, eg, cJ, eh, kw, kx, cK, ei, ky, kz, cL, ej, ek, kA, bA, el int32
	var cM, em, kB, en, kC, eo, cN, ep, kD, eq, kE, er, cO, es, kF, et int32
	var kG, eu, cP, ev, kH, ew, kI, ex, av, kJ, ey, ez, kK, kL, kM, aa int32
	var ab, B, x, ac, i, d, kN, aj, eA, bB, eB, kO, eC, eD, ak, kP int32
	var kQ, eE, eF, eG, eH, eI, eJ, c, eK, eL, eM, kR, eN, cQ, eO, eP int32
	var kS, cR, kT, aw, eQ, eR, kU, kV, kW, eS, D, kX, kY, kZ, k0, eT int32
	var eU, eV, eW, eX, k1, ax, k2, cS, k3, k4, k5, k6, eY, O, k7, k8 int32
	var k9, la, lb, cT, eZ, e0, e1, e2, e3, cU, e4, e5, lc, cV, ld, ay int32
	var e6, e7, le, lf, lg, e8, E, lh, li, lj, lk, e9, fa, fb, fc, fd int32
	var ll, az, lm, cW, ln, lo, lp, lq, fe, P, lr, ls, lt, lu, lv, cX int32
	var ff, fg, fh, fi, fj, cY, fk, fl, lw, cZ, lx, aA, fm, fn, ly, lz int32
	var lA, fo, F, lB, lC, lD, lE, fp, fq, fr, fs, ft, lF, ad, lG, c0 int32
	var lH, lI, lJ, lK, fu, Q, lL, lM, lN, lO, lP, c1, fv, fw, fx, fy int32
	var lQ, lR, aB, lS, fz, fA, lT, c2, lU, aC, fB, fC, lV, lW, lX, fD int32
	var G, lY, lZ, l4, l5, fE, fF, fG, fH, fI, l6, ae, l7, c3, l8, l9 int32
	var ma, mb, fJ, R, mc, md, me, mf, mg, c4, fK, fL, fM, fN, mh, mi int32
	var aD, mj, fO, mk, al, fP, ml, mm, fQ, Y, fR, fS, fT, mn, mo, fU int32
	var mp, mq, mr, ms, aE, c5, mt, mu, aF, fV, fW, bC, am, fX, fY, bD int32
	var bE, bF, fZ, bG, y, z, A, af, aG, aH, aI, mv, f, aJ, mw, mx int32
	var e, an, my, mz, mA, mB, f0, f1, f2, mC, mD, f3, f4, f5, f6, bH int32
	var mE, c6, f7, mF, mG, j, mH, mI, ao, bI, h, f8, f9, ga, gb, gc int32
	var gd, ge, gf, gg, mJ, c7, mK, aK, gh, gi, mL, mM, mN, gj, L, mO int32
	var gk, mP, gl, mQ, mR, H, bJ, gm, gn, mS, mT, aL, g, gp, c8, gq int32
	var gr, gs, mU, mV, mW, mX, gt, gu, c9, da, gv, gw, gx, mY, db, mZ int32
	var aM, gy, gz, m0, m1, m2, gA, S, m3, gB, m4, gC, m5, m6, I, gD int32
	var gE, gF, gG, gH, gI, gJ, dc, gK, gL, gM, m7, m8, dd, N, gN, de int32
	var gO, gP, gQ, m9, na, nb, nc, gR, gS, gT, gU, nd, gV, gW, ne, nf int32
	var gX, bK, gY, gZ, g0, g1, ng, nh, ni, nj, g2, g3, g4, g5, nk, df int32
	var nl, aN, g6, g7, nm, nn, no, g8, T, np, g9, nq, ha, nr, ns, U int32
	var dg, hb, hc, nt, nu, dh, di, hd, he, hf, hg, aO, ap, hh, hi, hj int32
	var bL, hk, hl, hm, hn, dj, ho, hp, nv, hq, hr, nw, nx, hs, bM, ht int32
	var hu, hv, hw, hx, ny, dk, nz, aP, hy, hz, nA, nB, nC, hA, V, nD int32
	var nE, dl, dm, hB, hC, hD, hE, aQ, aq, hF, hG, nF, hH, hI, hJ, hK int32
	var hL, hM, bN, hN, nG, dn, nH, aR, hO, hP, nI, nJ, nK, hQ, W, nL int32
	var nM, do, dp, hR, hS, hT, hU, aS, ar, hV, hW, nN, hX, hY, hZ, h0 int32
	var h1, h2, dq, aT, nO, nP, nQ, nR, C, h3, nS, nT, nU, nV, h4, h5 int32
	var h6, h7, h8, nW, nX, aU, h9, nY, nZ, k, ia, ib, ic, id, ie, n0 int32
	var n1, n2, Z, n3, ig, n4, ih, n5, n6, J, ii, ij, ik, n7, n8, bO int32
	var il, dr, im, in, io, ip, iq, ag, ir, n9, ah, is, oa, ob, bP, it int32
	var iu, iv, iw, ix, aV, iy, iz, oc, od, bQ, iA, iB, iC, iD, oe, of int32
	var og, oh, oi, oj, as, iE, iF, iG, iH, ok, ol, bR, iI, iJ, iK, iL int32
	var bS, bT, bU, om, iM, on, ds, oo, aW, iN, iO, op, oq, or, iP, os int32
	var ot, ou, ov, at, ow, ox, X, oy, iQ, oz, iR, oA, oB, K, iS, iT int32
	var iU, oC, oD, bV, iV, dt, iW, iX, iY, iZ, i0, ai, i1, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, i2, i3, du, i4, dv, i5, bW, bX, bY int32
	var bZ, b0, b1, i6, i7, a7, a8, a9, ba, bb, bc, bd, be, bf, bg, dw int32
	var dx, i8, i9, ja, dy, dz, jb, bh, bi, dA, b2, dB, dC, dD, dE, dF int32
	var dG, jc, jd, je, jf, jg, l, n, o, p, q, r, s, t, u, v int32
	var w, jh, bj, bk, bl, b3, bm, bn, bo, bp, bq, br, bs, ji, jj, jk int32
	var jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA int32
	var jB, b4, jC, jD, b5, jE, jF, b6, jG, jH, b7, jI, jJ, b8, jK, jL int32
	var b9, jM, jN, ca, jO, jP, cb, jQ, jR, cc, jS, jT, jU, cd, oE, oF int32
	var oG, ce, jV, jW, cf, jX, jY, cg, jZ, j0, ch, j1, j2, ci, j3, j4 int32
	var cj, j5, j6, ck, j7, j8, cl, j9, ka, cm, kb, kc, kd, bt int32
	var cn, oH, oI, oJ, oK, oL, dH int64
	_, _, _, _, _ = kJ, kM, kP, ms, oG
	dI = 0
	ke = m.G0
	b = ke - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dI
	cn = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cn
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cn
	au = m.G1
	oH = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = oJ
	oK = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = oL
	if l3 == dI {
		goto aj
	}
	co = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if co < 0 {
		goto t
	}
	if co == 0 {
		goto aj
	}
	switch l2 {
	case 0:
		goto ak
	case 1:
		goto al
	case 2:
		goto am
	case 3:
		goto an
	case 4:
		goto ao
	case 5:
		goto ap
	case 6:
		goto aq
	case 7:
		goto ar
	case 8:
		goto as
	case 9:
		goto bZ
	default:
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = av + 43584
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = av + 21920
	kJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto b1
	}
	ey = av + 5130
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ey
	if l2 < 2 {
		goto b3
	}
	ez = 9
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ez
	kK = m.G12
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = m.Env.PyErr_Format(m, kL, av+104287, b)
	a = m.M
h:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cf == 0 {
		goto u
	}
	jX = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jX {
		goto u
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jY
	if jY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
u:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cg == 0 {
		goto v
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jZ {
		goto v
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = j0
	if j0 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
v:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ch == 0 {
		goto w
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j1 {
		goto w
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j2
	if j2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
w:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ci == 0 {
		goto x
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < j3 {
		goto x
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = j4
	if j4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
x:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cj == 0 {
		goto y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < j5 {
		goto y
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = j6
	if j6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
y:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ck == 0 {
		goto z
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < j7 {
		goto z
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = j8
	if j8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
z:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cl == 0 {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < j9 {
		goto A
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ka
	if ka != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
A:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cm == 0 {
		goto B
	}
	kb = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kb {
		goto B
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kc
	if kc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
B:
	kd = m.G1
	Fn4346(m, kd+43577, 1003, kd+2225)
	a = m.M
	bt = 0
i:
	m.G0 = b + 192
	return bt
t:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ce == 0 {
		goto h
	}
	jV = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jV {
		goto h
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jW
	if jW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	goto h
at:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = jU
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd + 43584
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd + 21920
	oE = m.G12
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.Env.PyErr_Format(m, oF, cd+104287, b+48)
	a = m.M
	goto t
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aj
	eA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[65])))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[66])))
	if eB < 1 {
		goto au
	}
	kO = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if kO != 24 {
		goto au
	}
	eC = m.G1
	eD = eB + -1
	*(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[66]))) = eD
	ak = *(*int32)(unsafe.Add(a, uint32(eC+912836+eD<<2)+3180))
	dH = 0
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = dH
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = dH
	*(*int64)(unsafe.Add(a, uint32(ak))) = dH
	kP = m.Env.PyObject_Init(m, ak, bB)
	a = m.M
	m.Env.PyObject_GC_Track(m, ak)
	a = m.M
	c = ak
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aa
	eK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < eK {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = eK + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	eL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eL {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eL + 1
b7:
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eM + 1
b8:
	kR = m.G5
	if i != kR {
		goto b9
	}
	eN = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[70])))
	eO = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741824 <= eO {
		f = cQ
		goto e
	}
	aG = eO
	aH = cQ
	aI = eN + 913424
j:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	mv = *(*int32)(unsafe.Add(a, uint32(aI)))
	f = mv
e:
	aJ = 0
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[71])))
	e = Fn4343(m, mx, aJ, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = e
	if e != 0 {
		goto ca
	}
	an = 0
	l = d
	n = an
	o = f
	p = c
	q = aJ
	r = an
	s = an
	t = 1033
	u = an
	v = an
	w = an
a:
	jh = m.G1
	Fn4346(m, jh+43577, t, jh+2225)
	a = m.M
	bj = l
	bk = n
	bl = o
	b3 = p
	bm = q
	bn = r
	bo = 0
	bp = s
	bq = u
	br = v
	bs = w
cb:
	if bl == 0 {
		goto C
	}
	ji = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ji {
		goto C
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = jj
	if jj != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
C:
	if br == 0 {
		goto D
	}
	jk = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jk {
		goto D
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = jl
	if jl != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
D:
	if bq == 0 {
		goto E
	}
	jm = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < jm {
		goto E
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = jn
	if jn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
E:
	if bp == 0 {
		goto F
	}
	jo = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jo {
		goto F
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jp
	if jp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
F:
	if bk == 0 {
		goto G
	}
	jq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < jq {
		goto G
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = jr
	if jr != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
G:
	if bs == 0 {
		goto H
	}
	js = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < js {
		goto H
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jt
	if jt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	if bn == 0 {
		goto I
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ju {
		goto I
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jv
	if jv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
I:
	if bm == 0 {
		goto J
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jw {
		goto J
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jx
	if jx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
J:
	if bj == 0 {
		goto K
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < jy {
		goto K
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = jz
	if jz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
K:
	jA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jA {
		goto av
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jB
	if jB != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
av:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b4 == 0 {
		goto L
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jC {
		goto L
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = jD
	if jD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if b5 == 0 {
		goto M
	}
	jE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jE {
		goto M
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jF
	if jF != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
M:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if b6 == 0 {
		goto N
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jG {
		goto N
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jH
	if jH != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
N:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if b7 == 0 {
		goto O
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jI {
		goto O
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jJ
	if jJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b8 == 0 {
		goto P
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jK {
		goto P
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jL
	if jL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
P:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b9 == 0 {
		goto Q
	}
	jM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jM {
		goto Q
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jN
	if jN != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
Q:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ca == 0 {
		goto R
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jO {
		goto R
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jP
	if jP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
R:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cb == 0 {
		goto S
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jQ {
		goto S
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jR
	if jR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cc == 0 {
		bt = bo
		goto i
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jS {
		bt = bo
		goto i
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jT
	if jT != 0 {
		bt = bo
		goto i
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	bt = bo
	goto i
aj:
	switch l2 + -2 {
	case 0:
		goto aw
	case 1:
		goto ax
	case 2:
		goto ay
	case 3:
		goto az
	case 4:
		goto aA
	case 5:
		goto aB
	case 6:
		goto aC
	case 7:
		goto cc
	default:
		goto b0
	}
ak:
	kf = m.G1
	dS = 0
	kg = Fn4490(m, l3, l1+l2<<2, b+80, b+128, l2, co, kf+43584, dS)
	a = m.M
	if kg < dS {
		goto t
	}
	kh = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if kh != 0 {
		goto cd
	}
	ki = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[63])))
	dT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < dT {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = dT + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cy
cd:
	kj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if kj != 0 {
		goto cf
	}
	kk = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[64])))
	dU = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dU {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dU + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cz
cf:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if dV != 0 {
		bv = dV
		goto ch
	}
	kl = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[64])))
	dW = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < dW {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = dW + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bu
	bv = bu
ch:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if dX != 0 {
		bw = dX
		goto cj
	}
	km = m.G5
	dY = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < dY {
		goto ck
	}
	kn = m.G5
	*(*int32)(unsafe.Add(a, uint32(kn))) = dY + 1
ck:
	dZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dZ
	bw = dZ
cj:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if d0 != 0 {
		bx = d0
		goto cl
	}
	ko = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < d1 {
		goto cm
	}
	kp = m.G5
	*(*int32)(unsafe.Add(a, uint32(kp))) = d1 + 1
cm:
	d2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d2
	bx = d2
cl:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d3 != 0 {
		by = d3
		goto cn
	}
	kq = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < d4 {
		goto co
	}
	kr = m.G5
	*(*int32)(unsafe.Add(a, uint32(kr))) = d4 + 1
co:
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d5
	by = d5
cn:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if d6 != 0 {
		bz = d6
		goto cp
	}
	ks = m.G5
	d7 = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < d7 {
		goto cq
	}
	kt = m.G5
	*(*int32)(unsafe.Add(a, uint32(kt))) = d7 + 1
cq:
	d8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d8
	bz = d8
cp:
	if 1 < uint32(l2) {
		aa = bw
		ab = bx
		B = bv
		x = by
		ac = bz
		goto d
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ku == 0 {
		jU = l2
		goto at
	}
	cA = l2 + 1
	if cA == 2 {
		aa = bw
		ab = bx
		B = bv
		x = by
		ac = bz
		goto d
	}
	kv = *(*int32)(unsafe.Add(a, uint32(b+128+cA<<2)))
	if kv == 0 {
		jU = cA
		goto at
	}
	aa = bw
	ab = bx
	B = bv
	x = by
	ac = bz
	goto d
al:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dR = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < dR {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = dR + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cx
	goto ak
am:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dQ {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dQ + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cw
	goto al
an:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dP {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dP + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cv
	goto am
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dO {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dO + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cu
	goto an
ap:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dN = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dN {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dN + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ct
	goto ao
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dM = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < dM {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = dM + 1
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cs
	goto ap
ar:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dL {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dL + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cr
	goto aq
as:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < dK {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = dK + 1
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cq
	goto ar
bZ:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dJ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < dJ {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = dJ + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cp
	goto as
aw:
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < eg {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = eg + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	eh = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < eh {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = eh + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cJ
	kw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if kw != 0 {
		goto cC
	}
	kx = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[63])))
	ei = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ei {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = ei + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cK
cC:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ky != 0 {
		goto cE
	}
	kz = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[64])))
	ej = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ej {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = ej + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cL
cE:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ek != 0 {
		cM = ek
		goto cG
	}
	kA = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[64])))
	el = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < el {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = el + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bA
	cM = bA
cG:
	em = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if em != 0 {
		cN = em
		goto cI
	}
	kB = m.G5
	en = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < en {
		goto cJ
	}
	kC = m.G5
	*(*int32)(unsafe.Add(a, uint32(kC))) = en + 1
cJ:
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eo
	cN = eo
cI:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ep != 0 {
		cO = ep
		goto cK
	}
	kD = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < eq {
		goto cL
	}
	kE = m.G5
	*(*int32)(unsafe.Add(a, uint32(kE))) = eq + 1
cL:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = er
	cO = er
cK:
	es = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if es != 0 {
		cP = es
		goto cM
	}
	kF = m.G5
	et = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < et {
		goto cN
	}
	kG = m.G5
	*(*int32)(unsafe.Add(a, uint32(kG))) = et + 1
cN:
	eu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eu
	cP = eu
cM:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ev != 0 {
		aa = cN
		ab = cO
		B = cM
		x = cP
		ac = ev
		goto d
	}
	kH = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < ew {
		goto cO
	}
	kI = m.G5
	*(*int32)(unsafe.Add(a, uint32(kI))) = ew + 1
cO:
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ex
	aa = cN
	ab = cO
	B = cM
	x = cP
	ac = ex
	goto d
ax:
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ef {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ef + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cH
	goto aw
ay:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ee {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ee + 1
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cG
	goto ax
az:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ed {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = ed + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cF
	goto ay
aA:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ec = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < ec {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = ec + 1
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cE
	goto az
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < eb {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = eb + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cD
	goto aA
aC:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ea {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = ea + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cC
	goto aB
cc:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < d9 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = d9 + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cB
	goto aC
b1:
	ey = av + 5883
	goto b2
b3:
	ez = 2
	goto b4
aD:
	jc = 0
	jd = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jd {
		goto aE
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = je
	if je != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	jf = 0
	l = d
	n = dB
	o = dC
	p = c
	q = jc
	r = jf
	s = dD
	t = dE
	u = dF
	v = dG
	w = jf
	goto a
f:
	dA = 0
	l = d
	n = dA
	o = f
	p = c
	q = bh
	r = dA
	s = h
	t = bi
	u = j
	v = e
	w = dA
	goto a
aF:
	bh = 0
	bi = 1037
	goto f
T:
	jb = 0
	l = d
	n = g
	o = f
	p = c
	q = jb
	r = dy
	s = h
	t = dz
	u = j
	v = e
	w = jb
	goto a
aG:
	dy = ja
	dz = 1039
	goto T
aH:
	i9 = 0
	l = d
	n = g
	o = f
	p = c
	q = aL
	r = i9
	s = h
	t = 1039
	u = j
	v = e
	w = i9
	goto a
U:
	i8 = 0
	l = d
	n = g
	o = f
	p = c
	q = i8
	r = i8
	s = h
	t = dw
	u = j
	v = e
	w = dx
	goto a
aI:
	dy = dd
	dz = 1043
	goto T
g:
	l = bb
	n = a7
	o = a8
	p = c
	q = a9
	r = ba
	s = bc
	t = bd
	u = be
	v = bf
	w = bg
	goto a
aJ:
	i6 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i6 {
		a7 = g
		a8 = f
		a9 = bW
		ba = bX
		bb = bY
		bc = h
		bd = bZ
		be = j
		bf = e
		bg = b0
		goto g
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i7
	if i7 != 0 {
		a7 = g
		a8 = f
		a9 = bW
		ba = bX
		bb = bY
		bc = h
		bd = bZ
		be = j
		bf = e
		bg = b0
		goto g
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	a7 = g
	a8 = f
	a9 = bW
	ba = bX
	bb = bY
	bc = h
	bd = bZ
	be = j
	bf = e
	bg = b0
	goto g
V:
	i5 = 0
	l = d
	n = g
	o = f
	p = c
	q = dv
	r = i5
	s = h
	t = 1049
	u = j
	v = e
	w = i5
	goto a
W:
	i4 = 0
	l = d
	n = g
	o = f
	p = c
	q = du
	r = i4
	s = h
	t = 1050
	u = j
	v = e
	w = i4
	goto a
X:
	i2 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i2 {
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		bb = d
		bc = a2
		bd = a3
		be = a4
		bf = a5
		bg = a6
		goto g
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i3
	if i3 != 0 {
		a7 = aY
		a8 = aZ
		a9 = a0
		ba = a1
		bb = d
		bc = a2
		bd = a3
		be = a4
		bf = a5
		bg = a6
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	l = d
	n = aY
	o = aZ
	p = c
	q = a0
	r = a1
	s = a2
	t = a3
	u = a4
	v = a5
	w = a6
	goto a
c:
	nv = m.G5
	if x == nv {
		goto k
	}
	hq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hq {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hq + 1
cW:
	hr = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	hs = 0
	bM = m.Env.PyObject_VectorcallMethod(m, nx, b+80, int32(-2147483646), hs)
	a = m.M
	ht = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ht {
		goto aK
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hu
	if hu != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aK:
	if bM != 0 {
		goto cX
	}
	dy = hs
	dz = 1047
	goto T
cY:
	gK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gK {
		goto aL
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gL
	if gL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aL:
	gM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gM {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = gM + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	dd = 0
	N = m.Env.PyObject_VectorcallMethod(m, m8, b+80, int32(-2147483646), dd)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gN {
		goto Y
	}
	de = gN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = de
	if de != 0 {
		gP = de
		goto c0
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	gO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gO {
		goto Y
	}
	gP = gO
c0:
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gQ
	if gQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Y:
	if N == 0 {
		ja = dd
		goto aG
	}
	m9 = m.G9
	if N == m9 {
		goto aM
	}
	na = m.G10
	if N == na {
		goto aM
	}
	nb = m.G5
	if N != nb {
		goto c1
	}
aM:
	nc = m.G9
	gS = base.B2i32(N == nc)
c2:
	gT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gT {
		goto aN
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gU
	if gU != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aN:
	if gS != 0 {
		goto c
	}
	nd = m.G5
	if x == nd {
		goto l
	}
	gV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gV {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = gV + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	gW = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	gX = 0
	bK = m.Env.PyObject_VectorcallMethod(m, nf, b+80, int32(-2147483645), gX)
	a = m.M
	gY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gY {
		goto aO
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gZ
	if gZ != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aO:
	if bK != 0 {
		goto c4
	}
	dw = 1041
	dx = gX
	goto U
aP:
	dc = 0
	aX = gD
	aY = gE
	aZ = gF
	a0 = dc
	a1 = dc
	a2 = gG
	a3 = gH
	a4 = gI
	a5 = gJ
	a6 = dc
	goto X
c5:
	ge = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ge {
		goto aQ
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gf
	if gf != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aQ:
	gg = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[67])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[76])))
	mK = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, mJ, c7, mK)
	a = m.M
	if aK == 0 {
		goto c6
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gh {
		L = aK
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = gh + 1
	L = aK
aR:
	mO = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[77])))
	mP = *(*int32)(unsafe.Add(a, uint32(L)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(mP)+72))
	if gl == 0 {
		goto c7
	}
	mQ = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, L, gk)
	a = m.M
	H = mQ
c8:
	bJ = *(*int32)(unsafe.Add(a, uint32(L)))
	if H == 0 {
		goto c9
	}
	if 1073741823 < bJ {
		goto aS
	}
	gm = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gm
	if gm != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aS:
	gn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gn {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = gn + 1
da:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	mS = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aL = 0
	g = m.Env.PyObject_VectorcallMethod(m, mT, b+80, int32(-2147483646), aL)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gp {
		goto Z
	}
	c8 = gp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c8
	if c8 != 0 {
		gr = c8
		goto db
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	gq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gq {
		goto Z
	}
	gr = gq
db:
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gs
	if gs != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Z:
	if g != 0 {
		goto dc
	}
	bh = aL
	bi = 1037
	goto f
aT:
	gd = 0
	gD = f8
	gE = gd
	gF = f9
	gG = gd
	gH = ga
	gI = gb
	gJ = gc
	goto aP
b:
	af = 0
	l = d
	n = af
	o = af
	p = y
	q = z
	r = af
	s = af
	t = A
	u = af
	v = af
	w = af
	goto a
au:
	kQ = *(*int32)(unsafe.Add(a, uint32(bB)+152))
	eE = m.T0[kQ].(func(*base.Module, int32, int32) int32)(m, bB, 0)
	a = m.M
	if eE != 0 {
		c = eE
		goto b5
	}
	eF = 1003
	eG = 0
	eH = m.G5
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < eI {
		y = eH
		z = eG
		A = eF
		goto b
	}
	eJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eI + 1
	y = eJ
	z = eG
	A = eF
	goto b
b9:
	eP = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[67])))
	cR = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[68])))
	kT = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, kS, cR, kT)
	a = m.M
	if aw == 0 {
		goto dd
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eQ {
		D = aw
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eQ + 1
	D = aw
aU:
	kX = m.G9
	if D == kX {
		goto aV
	}
	kY = m.G10
	if D == kY {
		goto aV
	}
	kZ = m.G5
	if D != kZ {
		goto de
	}
aV:
	k0 = m.G9
	eV = base.B2i32(D == k0)
df:
	eW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eW {
		goto aW
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eX
	if eX != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aW:
	if eV == 0 {
		goto aX
	}
	k1 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[63])))
	k2 = m.G5
	if ax == k2 {
		goto m
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	k3 = m.G29
	if cS == k3 {
		goto m
	}
	k4 = m.G28
	if cS != k4 {
		goto dg
	}
	if i != ax {
		goto m
	}
aY:
	e3 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[79])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741824 <= e4 {
		f = cU
		goto e
	}
	aG = e4
	aH = cU
	aI = e3 + 914804
	goto j
aZ:
	y = c
	z = 0
	A = 1021
	goto b
dd:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto dh
	}
	kU = m.G16
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = m.Env.PyErr_GivenExceptionMatches(m, eR, kV)
	a = m.M
	if kW == 0 {
		goto aZ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dh:
	eS = Fn4370(m, cR)
	a = m.M
	if eS == 0 {
		goto aZ
	}
	D = eS
	goto aU
n:
	y = c
	z = 0
	A = bG
	goto b
o:
	fZ = 0
	f8 = bD
	f9 = bE
	ga = bF
	gb = fZ
	gc = fZ
	goto aT
de:
	eT = 0
	eU = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eT <= eU {
		eV = eU
		goto df
	}
	bD = D
	bE = eT
	bF = 1021
	goto o
aX:
	e5 = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[67])))
	cV = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[69])))
	ld = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	ay = m.Env.X_PyDict_GetItem_KnownHash(m, lc, cV, ld)
	a = m.M
	if ay == 0 {
		goto di
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < e6 {
		E = ay
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = e6 + 1
	E = ay
a0:
	lh = m.G9
	if E == lh {
		goto a1
	}
	li = m.G10
	if E == li {
		goto a1
	}
	lj = m.G5
	if E != lj {
		goto dj
	}
a1:
	lk = m.G9
	fb = base.B2i32(E == lk)
dk:
	fc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fc {
		goto a2
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fd
	if fd != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a2:
	if fb == 0 {
		goto a3
	}
	ll = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[80])))
	lm = m.G5
	if az == lm {
		goto p
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ln = m.G29
	if cW == ln {
		goto p
	}
	lo = m.G28
	if cW != lo {
		goto dl
	}
	if i != az {
		goto p
	}
a4:
	fj = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[81])))
	fk = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741824 <= fk {
		f = cY
		goto e
	}
	aG = fk
	aH = cY
	aI = fj + 914332
	goto j
a5:
	if e2 == 0 {
		goto aX
	}
	goto aY
m:
	eY = 1021
	O = m.Env.PyObject_RichCompare(m, i, ax, int32(2))
	a = m.M
	if O == 0 {
		bG = eY
		goto n
	}
	k7 = m.G9
	if O == k7 {
		goto a6
	}
	k8 = m.G10
	if O == k8 {
		goto a6
	}
	k9 = m.G5
	if O != k9 {
		goto dm
	}
a6:
	la = m.G9
	cT = base.B2i32(O == la)
dn:
	eZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < eZ {
		goto a7
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e0
	if e0 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a7:
	e1 = 0
	if cT < e1 {
		y = c
		z = e1
		A = eY
		goto b
	}
	e2 = cT
	goto a5
dg:
	k5 = m.G27
	if cS != k5 {
		goto m
	}
	if i == ax {
		goto aY
	}
	k6 = m.Env.PyUnicode_Equal(m, i, ax)
	a = m.M
	e2 = base.B2i32(k6 != 0)
	goto a5
dm:
	lb = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	cT = lb
	goto dn
a8:
	y = c
	z = 0
	A = 1023
	goto b
di:
	e7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if e7 == 0 {
		goto do
	}
	le = m.G16
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = m.Env.PyErr_GivenExceptionMatches(m, e7, lf)
	a = m.M
	if lg == 0 {
		goto a8
	}
	m.Env.PyErr_Clear(m)
	a = m.M
do:
	e8 = Fn4370(m, cV)
	a = m.M
	if e8 == 0 {
		goto a8
	}
	E = e8
	goto a0
dj:
	e9 = 0
	fa = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if e9 <= fa {
		fb = fa
		goto dk
	}
	bD = E
	bE = e9
	bF = 1023
	goto o
a3:
	fl = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[67])))
	cZ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[82])))
	lx = *(*int32)(unsafe.Add(a, uint32(cZ)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, lw, cZ, lx)
	a = m.M
	if aA == 0 {
		goto dp
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fm {
		F = aA
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = fm + 1
	F = aA
a9:
	lB = m.G9
	if F == lB {
		goto ba
	}
	lC = m.G10
	if F == lC {
		goto ba
	}
	lD = m.G5
	if F != lD {
		goto dq
	}
ba:
	lE = m.G9
	fr = base.B2i32(F == lE)
dr:
	fs = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fs {
		goto bb
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ft
	if ft != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bb:
	if fr == 0 {
		goto bc
	}
	lF = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[83])))
	lG = m.G5
	if ad == lG {
		goto q
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lH = m.G29
	if c0 == lH {
		goto q
	}
	lI = m.G28
	if c0 != lI {
		goto ds
	}
	if i != ad {
		goto q
	}
	aB = ad
bd:
	lS = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741824 <= fz {
		f = aB
		goto e
	}
	aG = fz
	aH = aB
	aI = lS + 915516
	goto j
be:
	if fi == 0 {
		goto a3
	}
	goto a4
p:
	fe = 1023
	P = m.Env.PyObject_RichCompare(m, i, az, int32(2))
	a = m.M
	if P == 0 {
		bG = fe
		goto n
	}
	lr = m.G9
	if P == lr {
		goto bf
	}
	ls = m.G10
	if P == ls {
		goto bf
	}
	lt = m.G5
	if P != lt {
		goto dt
	}
bf:
	lu = m.G9
	cX = base.B2i32(P == lu)
du:
	ff = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ff {
		goto bg
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fg
	if fg != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bg:
	fh = 0
	if cX < fh {
		y = c
		z = fh
		A = fe
		goto b
	}
	fi = cX
	goto be
dl:
	lp = m.G27
	if cW != lp {
		goto p
	}
	if i == az {
		goto a4
	}
	lq = m.Env.PyUnicode_Equal(m, i, az)
	a = m.M
	fi = base.B2i32(lq != 0)
	goto be
dt:
	lv = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	cX = lv
	goto du
bh:
	y = c
	z = 0
	A = 1025
	goto b
dp:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto dv
	}
	ly = m.G16
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_GivenExceptionMatches(m, fn, lz)
	a = m.M
	if lA == 0 {
		goto bh
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dv:
	fo = Fn4370(m, cZ)
	a = m.M
	if fo == 0 {
		goto bh
	}
	F = fo
	goto a9
dq:
	fp = 0
	fq = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if fp <= fq {
		fr = fq
		goto dr
	}
	bD = F
	bE = fp
	bF = 1025
	goto o
bc:
	fA = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[67])))
	c2 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[84])))
	lU = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, lT, c2, lU)
	a = m.M
	if aC == 0 {
		goto dw
	}
	fB = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fB {
		G = aC
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = fB + 1
	G = aC
bi:
	lY = m.G9
	if G == lY {
		goto bj
	}
	lZ = m.G10
	if G == lZ {
		goto bj
	}
	l4 = m.G5
	if G != l4 {
		goto dx
	}
bj:
	l5 = m.G9
	fG = base.B2i32(G == l5)
dy:
	fH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fH {
		goto bk
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fI
	if fI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bk:
	if fG == 0 {
		goto bl
	}
	l6 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[85])))
	l7 = m.G5
	if ae == l7 {
		goto r
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	l8 = m.G29
	if c3 == l8 {
		goto r
	}
	l9 = m.G28
	if c3 != l9 {
		goto dz
	}
	if i != ae {
		goto r
	}
	aD = ae
bm:
	mj = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741824 <= fO {
		f = aD
		goto e
	}
	aG = fO
	aH = aD
	aI = mj + 915544
	goto j
bn:
	if fy == 0 {
		goto bc
	}
	lQ = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[83])))
	aB = lR
	goto bd
q:
	fu = 1025
	Q = m.Env.PyObject_RichCompare(m, i, ad, int32(2))
	a = m.M
	if Q == 0 {
		bG = fu
		goto n
	}
	lL = m.G9
	if Q == lL {
		goto bo
	}
	lM = m.G10
	if Q == lM {
		goto bo
	}
	lN = m.G5
	if Q != lN {
		goto dA
	}
bo:
	lO = m.G9
	c1 = base.B2i32(Q == lO)
dB:
	fv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fv {
		goto bp
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fw
	if fw != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bp:
	fx = 0
	if c1 < fx {
		y = c
		z = fx
		A = fu
		goto b
	}
	fy = c1
	goto bn
ds:
	lJ = m.G27
	if c0 != lJ {
		goto q
	}
	if i == ad {
		aB = ad
		goto bd
	}
	lK = m.Env.PyUnicode_Equal(m, i, ad)
	a = m.M
	fy = base.B2i32(lK != 0)
	goto bn
dA:
	lP = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	c1 = lP
	goto dB
bq:
	y = c
	z = 0
	A = 1027
	goto b
dw:
	fC = m.Env.PyErr_Occurred(m)
	a = m.M
	if fC == 0 {
		goto dC
	}
	lV = m.G16
	lW = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = m.Env.PyErr_GivenExceptionMatches(m, fC, lW)
	a = m.M
	if lX == 0 {
		goto bq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dC:
	fD = Fn4370(m, c2)
	a = m.M
	if fD == 0 {
		goto bq
	}
	G = fD
	goto bi
dx:
	fE = 0
	fF = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if fE <= fF {
		fG = fF
		goto dy
	}
	bD = G
	bE = fE
	bF = 1027
	goto o
bl:
	mk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[86])))
	fP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fP {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fP + 1
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	ml = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	fQ = 0
	Y = m.Env.PyObject_VectorcallMethod(m, mm, b+80, int32(-2147483646), fQ)
	a = m.M
	fR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fR {
		goto br
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fS
	if fS != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
br:
	if Y != 0 {
		goto dE
	}
	y = c
	z = fQ
	A = 1031
	goto b
bs:
	if fN == 0 {
		goto bl
	}
	mh = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[85])))
	aD = mi
	goto bm
r:
	fJ = 1027
	R = m.Env.PyObject_RichCompare(m, i, ae, int32(2))
	a = m.M
	if R == 0 {
		bG = fJ
		goto n
	}
	mc = m.G9
	if R == mc {
		goto bt
	}
	md = m.G10
	if R == md {
		goto bt
	}
	me = m.G5
	if R != me {
		goto dF
	}
bt:
	mf = m.G9
	c4 = base.B2i32(R == mf)
dG:
	fK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fK {
		goto bu
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fL
	if fL != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bu:
	fM = 0
	if c4 < fM {
		y = c
		z = fM
		A = fJ
		goto b
	}
	fN = c4
	goto bs
dz:
	ma = m.G27
	if c3 != ma {
		goto r
	}
	if i == ae {
		aD = ae
		goto bm
	}
	mb = m.Env.PyUnicode_Equal(m, i, ae)
	a = m.M
	fN = base.B2i32(mb != 0)
	goto bs
dF:
	mg = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	c4 = mg
	goto dG
dE:
	fT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mn = m.G27
	if fT == mn {
		goto dH
	}
	mo = m.G5
	if Y != mo {
		fU = m.G1
		mp = *(*int32)(unsafe.Add(a, uint32(fT)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = fU + 22063
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = mp
		mq = m.G12
		mr = *(*int32)(unsafe.Add(a, uint32(mq)))
		ms = m.Env.PyErr_Format(m, mr, fU+21685, b+32)
		a = m.M
		aE = 0
		b2 = Y
		dB = aE
		dC = aE
		dD = aE
		dE = 1031
		dF = aE
		dG = aE
		goto aD
	}
dH:
	c5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	mt = m.G22
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	aF = Fn4371(m, mu, b+84, -2147483647, c5)
	a = m.M
	fV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fV {
		goto bv
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fW
	if fW != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bv:
	bC = 1030
	if aF == 0 {
		y = c
		z = c5
		A = bC
		goto b
	}
	am = 0
	Fn4400(m, aF, am, am, am)
	a = m.M
	fX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fX {
		y = c
		z = am
		A = bC
		goto b
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fY
	if fY != 0 {
		y = c
		z = am
		A = bC
		goto b
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	y = c
	z = am
	A = bC
	goto b
ca:
	my = m.G9
	if i == my {
		goto bw
	}
	mz = m.G5
	if i == mz {
		goto bw
	}
	mA = m.G10
	if i != mA {
		goto dI
	}
bw:
	mB = m.G9
	f2 = base.B2i32(i == mB)
dJ:
	if f2 == 0 {
		goto dK
	}
	mC = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[88])))
	f3 = m.Env.PyUnicode_Concat(m, mD, f)
	a = m.M
	if f3 != 0 {
		j = f3
		goto aa
	}
	f4 = aJ
	f5 = 0
	f6 = 1035
dL:
	bH = 0
	l = d
	n = bH
	o = f
	p = c
	q = f4
	r = f5
	s = bH
	t = f6
	u = bH
	v = e
	w = bH
	goto a
aa:
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[89])))
	ao = m.Env.PyNumber_Add(m, kN, mI)
	a = m.M
	if ao != 0 {
		goto dM
	}
	bI = 0
	l = d
	n = bI
	o = f
	p = c
	q = aJ
	r = bI
	s = bI
	t = 1036
	u = j
	v = e
	w = bI
	goto a
dK:
	mE = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[70])))
	f7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < f7 {
		j = c6
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = f7 + 1
	mF = m.G1
	mG = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[70])))
	j = mG
	goto aa
dI:
	f0 = 0
	f1 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if f0 <= f1 {
		f2 = f1
		goto dJ
	}
	f4 = 0
	f5 = f0
	f6 = 1035
	goto dL
dM:
	h = m.Env.PyNumber_Add(m, ao, j)
	a = m.M
	if h != 0 {
		goto c5
	}
	f8 = ao
	f9 = f
	ga = 1036
	gb = j
	gc = e
	goto aT
c6:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto dN
	}
	mL = m.G16
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	mN = m.Env.PyErr_GivenExceptionMatches(m, gi, mM)
	a = m.M
	if mN == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	gj = Fn4370(m, c7)
	a = m.M
	if gj == 0 {
		goto aF
	}
	L = gj
	goto aR
c7:
	mR = m.Env.PyObject_GetAttr(m, L, gk)
	a = m.M
	H = mR
	goto c8
bx:
	if gw == 0 {
		goto c
	}
	gx = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[67])))
	db = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[76])))
	mZ = *(*int32)(unsafe.Add(a, uint32(db)+12))
	aM = m.Env.X_PyDict_GetItem_KnownHash(m, mY, db, mZ)
	a = m.M
	if aM == 0 {
		goto dO
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gy {
		S = aM
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = gy + 1
	S = aM
by:
	m3 = m.G1
	gB = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[77])))
	m4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	gC = *(*int32)(unsafe.Add(a, uint32(m4)+72))
	if gC == 0 {
		goto dP
	}
	m5 = m.T0[gC].(func(*base.Module, int32, int32) int32)(m, S, gB)
	a = m.M
	I = m5
dQ:
	if I != 0 {
		goto cY
	}
	gD = S
	gE = g
	gF = f
	gG = h
	gH = 1039
	gI = j
	gJ = e
	goto aP
c9:
	c9 = 1037
	da = 0
	if 1073741823 < bJ {
		bh = da
		bi = c9
		goto f
	}
	gv = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gv
	if gv != 0 {
		bh = da
		bi = c9
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	bh = da
	bi = c9
	goto f
dc:
	mU = m.G9
	if g == mU {
		goto bz
	}
	mV = m.G10
	if g == mV {
		goto bz
	}
	mW = m.G5
	if g != mW {
		goto dR
	}
bz:
	mX = m.G9
	gw = base.B2i32(g == mX)
	goto bx
dR:
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if gt <= gu {
		gw = gu
		goto bx
	}
	ja = gt
	goto aG
dO:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto dS
	}
	m0 = m.G16
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)))
	m2 = m.Env.PyErr_GivenExceptionMatches(m, gz, m1)
	a = m.M
	if m2 == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	gA = Fn4370(m, db)
	a = m.M
	if gA == 0 {
		goto aH
	}
	S = gA
	goto by
dP:
	m6 = m.Env.PyObject_GetAttr(m, S, gB)
	a = m.M
	I = m6
	goto dQ
c1:
	gR = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if 0 <= gR {
		gS = gR
		goto c2
	}
	b2 = N
	dB = g
	dC = f
	dD = h
	dE = 1039
	dF = j
	dG = e
	goto aD
l:
	ng = m.G9
	if B == ng {
		goto bA
	}
	nh = m.G10
	if B == nh {
		goto bA
	}
	ni = m.G5
	if B != ni {
		goto dT
	}
bA:
	nj = m.G9
	g4 = base.B2i32(B == nj)
dU:
	if g4 != 0 {
		goto c
	}
	g5 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[67])))
	df = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[76])))
	nl = *(*int32)(unsafe.Add(a, uint32(df)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, nk, df, nl)
	a = m.M
	if aN == 0 {
		goto dV
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < g6 {
		T = aN
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = g6 + 1
	T = aN
bB:
	np = m.G1
	g9 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[90])))
	nq = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(nq)+72))
	if ha == 0 {
		goto dW
	}
	nr = m.T0[ha].(func(*base.Module, int32, int32) int32)(m, T, g9)
	a = m.M
	U = nr
dX:
	if U != 0 {
		goto dY
	}
	dg = 0
	bW = dg
	bX = dg
	bY = d
	bZ = 1043
	b0 = dg
	b1 = T
	goto aJ
c4:
	g0 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g0 {
		goto l
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g1
	if g1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto l
dT:
	g2 = 0
	g3 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if g2 <= g3 {
		g4 = g3
		goto dU
	}
	dw = 1042
	dx = g2
	goto U
dV:
	g7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if g7 == 0 {
		goto dZ
	}
	nm = m.G16
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	no = m.Env.PyErr_GivenExceptionMatches(m, g7, nn)
	a = m.M
	if no == 0 {
		goto aI
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	g8 = Fn4370(m, df)
	a = m.M
	if g8 == 0 {
		goto aI
	}
	T = g8
	goto bB
dW:
	ns = m.Env.PyObject_GetAttr(m, T, g9)
	a = m.M
	U = ns
	goto dX
dY:
	hb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hb {
		goto bC
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = hc
	if hc != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bC:
	nt = *(*int32)(unsafe.Add(a, uint32(U)+4))
	nu = m.G21
	if nt == nu {
		goto d0
	}
	aO = U
	ap = 0
	hh = -2147483647
	hi = b + 84
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	hj = 0
	bL = Fn4371(m, aO, hi, hh, hj)
	a = m.M
	if ap == hj {
		goto ab
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hk {
		goto ab
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hl
	if hl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	hm = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hm {
		goto bD
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hn
	if hn != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bD:
	if bL != 0 {
		goto d2
	}
	dj = 0
	l = d
	n = g
	o = f
	p = c
	q = dj
	r = dj
	s = h
	t = 1043
	u = j
	v = e
	w = dj
	goto a
d0:
	dh = *(*int32)(unsafe.Add(a, uint32(U)+8))
	di = *(*int32)(unsafe.Add(a, uint32(U)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hd {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = hd + 1
d3:
	he = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < he {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = he + 1
d4:
	hf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hf {
		goto bE
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hg
	if hg != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bE:
	aO = dh
	ap = di
	hh = 2
	hi = b + 80
	goto d1
d2:
	ho = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ho {
		goto c
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hp
	if hp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto c
k:
	hx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[67])))
	dk = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[91])))
	nz = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, ny, dk, nz)
	a = m.M
	if aP == 0 {
		goto d5
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hy {
		V = aP
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = hy + 1
	V = aP
bF:
	nD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nE = m.G21
	if nD == nE {
		goto d6
	}
	aQ = V
	aq = 0
	hF = b + 84
	hG = -2147483647
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	nF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nF
	hH = 0
	hI = Fn4371(m, aQ, hF, hG, hH)
	a = m.M
	if aq == hH {
		goto ac
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hJ {
		goto ac
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hK
	if hK != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ac:
	hL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < hL {
		goto bG
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hM
	if hM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bG:
	bN = 0
	if hI == bN {
		dv = bN
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hI
	hN = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[67])))
	dn = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[92])))
	nH = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	aR = m.Env.X_PyDict_GetItem_KnownHash(m, nG, dn, nH)
	a = m.M
	if aR == 0 {
		goto d8
	}
	hO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hO {
		W = aR
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hO + 1
	W = aR
bH:
	nL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	nM = m.G21
	if nL == nM {
		goto d9
	}
	aS = W
	ar = 0
	hV = b + 84
	hW = -2147483647
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	nN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = nN
	hX = 0
	hY = Fn4371(m, aS, hV, hW, hX)
	a = m.M
	if ar == hX {
		goto ad
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hZ {
		goto ad
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h0
	if h0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ad:
	h1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < h1 {
		goto bI
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = h2
	if h2 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bI:
	dq = 0
	if hY == dq {
		du = dq
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hY
	aT = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[93])))
	nP = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[94])))
	nQ = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[67])))
	nR = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[95])))
	C = Fn4358(m, aT+743704, nO, c, nP, nQ, nR)
	a = m.M
	if C != 0 {
		goto eb
	}
	h3 = 0
	l = d
	n = g
	o = f
	p = c
	q = dq
	r = h3
	s = h
	t = 1052
	u = j
	v = e
	w = h3
	goto a
cX:
	hv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hv {
		goto k
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hw
	if hw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	goto k
d5:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto ec
	}
	nA = m.G16
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_GivenExceptionMatches(m, hz, nB)
	a = m.M
	if nC == 0 {
		dv = aL
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	hA = Fn4370(m, dk)
	a = m.M
	if hA == 0 {
		dv = aL
		goto V
	}
	V = hA
	goto bF
d6:
	dl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < hB {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = hB + 1
ed:
	hC = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hC {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hC + 1
ee:
	hD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hD {
		goto bJ
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hE
	if hE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bJ:
	aQ = dl
	aq = dm
	hF = b + 80
	hG = 2
	goto d7
d8:
	hP = m.Env.PyErr_Occurred(m)
	a = m.M
	if hP == 0 {
		goto ef
	}
	nI = m.G16
	nJ = *(*int32)(unsafe.Add(a, uint32(nI)))
	nK = m.Env.PyErr_GivenExceptionMatches(m, hP, nJ)
	a = m.M
	if nK == 0 {
		du = bN
		goto W
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ef:
	hQ = Fn4370(m, dn)
	a = m.M
	if hQ == 0 {
		du = bN
		goto W
	}
	W = hQ
	goto bH
d9:
	do = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(W)+12))
	hR = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hR {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = hR + 1
eg:
	hS = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < hS {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = hS + 1
eh:
	hT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hT {
		goto bK
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hU
	if hU != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bK:
	aS = do
	ar = dp
	hV = b + 80
	hW = 2
	goto ea
eb:
	nS = m.G9
	if B == nS {
		goto bL
	}
	nT = m.G10
	if B == nT {
		goto bL
	}
	nU = m.G5
	if B != nU {
		goto ei
	}
bL:
	nV = m.G9
	h6 = base.B2i32(B == nV)
ej:
	h7 = 0
	if h6 == h7 {
		goto ek
	}
	bS = d
	bT = h7
	bU = 0
el:
	om = m.G5
	if ac != om {
		goto em
	}
	ai = h
ae:
	i1 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < i1 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = i1 + 1
en:
	bj = bS
	bk = g
	bl = f
	b3 = c
	bm = bT
	bn = bU
	bo = ai
	bp = ai
	bq = j
	br = e
	bs = C
	goto cb
ei:
	h4 = 0
	h5 = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if h4 <= h5 {
		h6 = h5
		goto ej
	}
	l = d
	n = g
	o = f
	p = c
	q = h4
	r = 0
	s = h
	t = 1061
	u = j
	v = e
	w = C
	goto a
bM:
	l = d
	n = g
	o = f
	p = c
	q = d
	r = k
	s = h
	t = 1065
	u = j
	v = e
	w = C
	goto a
bN:
	l = ag
	n = g
	o = f
	p = c
	q = d
	r = k
	s = h
	t = 1069
	u = j
	v = e
	w = C
	goto a
af:
	l = bS
	n = g
	o = f
	p = c
	q = bT
	r = bU
	s = h
	t = 1072
	u = j
	v = e
	w = C
	goto a
ag:
	oy = m.G1
	iQ = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[77])))
	oz = *(*int32)(unsafe.Add(a, uint32(X)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(oz)+72))
	if iR == 0 {
		goto eo
	}
	oA = m.T0[iR].(func(*base.Module, int32, int32) int32)(m, X, iQ)
	a = m.M
	K = oA
ep:
	if K != 0 {
		goto eq
	}
	bW = bT
	bX = bU
	bY = bS
	bZ = 1072
	b0 = C
	b1 = X
	goto aJ
er:
	os = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ou = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn4348(m, aV, os, ot, ou)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn4328(m, ov)
	a = m.M
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = at
	ow = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn4328(m, ow)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = at
	ox = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn4328(m, ox)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	goto bN
ek:
	h8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h8 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h8 + 1
es:
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[96])))
	aU = m.Env.PyUnicode_Format(m, nX, f)
	a = m.M
	if aU == 0 {
		h9 = 0
		aX = e
		aY = g
		aZ = f
		a0 = h9
		a1 = h9
		a2 = h
		a3 = 1062
		a4 = j
		a5 = e
		a6 = C
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	nY = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	k = m.Env.PyObject_VectorcallMethod(m, nZ, b+80, int32(-2147483645), int32(0))
	a = m.M
	ia = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ia {
		goto bO
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ib
	if ib != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bO:
	ic = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ic {
		goto bP
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = id
	if id != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bP:
	if k == 0 {
		dw = 1062
		dx = C
		goto U
	}
	ie = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ie {
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ie + 1
et:
	n0 = m.G5
	if ac == n0 {
		ag = d
		goto s
	}
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[76])))
	Z = Fn4350(m, n2)
	a = m.M
	if Z == 0 {
		goto bM
	}
	n3 = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[77])))
	n4 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(n4)+72))
	if ih == 0 {
		goto eu
	}
	n5 = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, Z, ig)
	a = m.M
	J = n5
ev:
	if J != 0 {
		goto ew
	}
	aX = Z
	aY = g
	aZ = f
	a0 = d
	a1 = k
	a2 = h
	a3 = 1065
	a4 = j
	a5 = e
	a6 = C
	goto X
s:
	ir = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ir {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ir + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	n9 = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[98])))
	if ah == 0 {
		ix = k
		goto ey
	}
	is = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < is {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = is + 1
ez:
	oa = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[99])))
	bP = m.Env.PyObject_VectorcallMethod(m, ob, b+80, int32(-2147483645), ah)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < it {
		goto bQ
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iu
	if iu != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bQ:
	iv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iv {
		goto bR
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iw
	if iw != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bR:
	if bP != 0 {
		goto eA
	}
	ix = 0
ey:
	aV = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Fn4328(m, ix)
	a = m.M
	Fn4496(m, aV, b+176, b+172, b+168)
	a = m.M
	Fn4347(m, aV, b+188, b+184, b+180)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iy {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iy + 1
eB:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iz
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bQ = m.Env.PyObject_VectorcallMethod(m, od, b+80, int32(-2147483647), iz)
	a = m.M
	iA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iA {
		goto bS
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iB
	if iB != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bS:
	if bQ == 0 {
		goto er
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < iC {
		goto bT
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = iD
	if iD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bT:
	oe = *(*int32)(unsafe.Add(a, uint32(b)+176))
	of = *(*int32)(unsafe.Add(a, uint32(b)+172))
	og = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn4348(m, aV, oe, of, og)
	a = m.M
	oh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oi = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn4391(m, aV, oh, oi, oj)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = as
	l = ag
	n = g
	o = f
	p = c
	q = d
	r = k
	s = h
	t = 1067
	u = j
	v = e
	w = C
	goto a
eu:
	n6 = m.Env.PyObject_GetAttr(m, Z, ig)
	a = m.M
	J = n6
	goto ev
ew:
	ii = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ii {
		goto bU
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ij
	if ij != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bU:
	ik = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ik {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ik + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	n7 = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	bO = m.Env.PyObject_VectorcallMethod(m, n8, b+80, int32(-2147483645), int32(0))
	a = m.M
	il = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < il {
		goto ah
	}
	dr = il + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dr
	if dr != 0 {
		in = dr
		goto eD
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < im {
		goto ah
	}
	in = im
eD:
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = io
	if io != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ah:
	if bO == 0 {
		goto bM
	}
	ip = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ip {
		ag = bO
		goto s
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iq
	if iq != 0 {
		ag = bO
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ag = bO
	goto s
eA:
	iE = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < iE {
		goto bV
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iF
	if iF != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bV:
	iG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iG {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = iG + 1
eE:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iH
	ok = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	bR = m.Env.PyObject_VectorcallMethod(m, ol, b+80, int32(-2147483647), iH)
	a = m.M
	iI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iI {
		goto bW
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = iJ
	if iJ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bW:
	if bR == 0 {
		goto bN
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iK {
		goto bX
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iL
	if iL != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bX:
	bS = ag
	bT = d
	bU = k
	goto el
em:
	iM = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[67])))
	ds = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[76])))
	oo = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	aW = m.Env.X_PyDict_GetItem_KnownHash(m, on, ds, oo)
	a = m.M
	if aW == 0 {
		goto eF
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iN {
		X = aW
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = iN + 1
	X = aW
	goto ag
eF:
	iO = m.Env.PyErr_Occurred(m)
	a = m.M
	if iO == 0 {
		goto eG
	}
	op = m.G16
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_GivenExceptionMatches(m, iO, oq)
	a = m.M
	if or == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eG:
	iP = Fn4370(m, ds)
	a = m.M
	if iP != 0 {
		X = iP
		goto ag
	}
	goto af
eo:
	oB = m.Env.PyObject_GetAttr(m, X, iQ)
	a = m.M
	K = oB
	goto ep
eq:
	iS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iS {
		goto bY
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iT
	if iT != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bY:
	iU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iU {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = iU + 1
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	oC = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	bV = m.Env.PyObject_VectorcallMethod(m, oD, b+80, int32(-2147483646), int32(0))
	a = m.M
	iV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iV {
		goto ai
	}
	dt = iV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = dt
	if dt != 0 {
		iX = dt
		goto eI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iW {
		goto ai
	}
	iX = iW
eI:
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iY
	if iY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ai:
	if bV == 0 {
		goto af
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iZ {
		ai = bV
		goto ae
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = i0
	if i0 != 0 {
		ai = bV
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ai = bV
	goto ae
aE:
	jg = 0
	l = d
	n = dB
	o = dC
	p = c
	q = jc
	r = jg
	s = dD
	t = dE
	u = dF
	v = dG
	w = jg
	goto a
}
func Fn9302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ay, h9, b, c, ia, ib, cY, bG, ic, id, ie, ig, cZ, bH, ih, c0 int32
	var ii, ij, O, c1, ik, bI, il, az, c2, c3, im, in, io, c4, bJ, c5 int32
	var c6, c7, P, ip, c8, iq, c9, ir, is, Q, da, db, dc, bK, dd, de int32
	var df, dg, dh, bL, di, it, iu, dj, iv, iw, ix, ag, dk, iy, f, iz int32
	var aA, iA, iB, bM, iC, iD, iE, iF, iG, dl, bN, iH, dm, iI, iJ, R int32
	var bO, bl, dn, iK, bP, iL, aB, do, dp, iM, iN, iO, bQ, dq, p, iP int32
	var dr, iQ, ds, iR, iS, S, dt, du, dv, dw, dx, dy, dz, dA, dB, bR int32
	var dC, iT, iU, dD, iV, iW, iX, T, dE, dF, iY, k, iZ, aC, i0, i1 int32
	var bS, i2, i3, i4, i5, i6, dG, bT, i7, dH, i8, i9, U, dI, bU, dJ int32
	var ja, bV, jb, aD, dK, dL, jc, jd, je, dM, bW, V, jf, dN, jg, dO int32
	var jh, ji, W, bX, dP, dQ, bY, dR, dS, dT, dU, dV, dW, dX, bZ, dY int32
	var jj, jk, dZ, jl, jm, jn, n, jo, aE, jp, jq, b0, jr, js, jt, ju int32
	var jv, jw, q, aF, jx, jy, bm, b1, d0, d1, d2, d3, b2, aG, d4, d5 int32
	var jz, jA, ah, d6, d7, b3, aH, d8, d9, ea, r, jB, jC, jD, jE, jF int32
	var b4, eb, ec, bn, ed, ee, jG, jH, aI, ef, jI, jJ, jK, b5, aJ, aK int32
	var jL, jM, aL, eg, eh, aM, jN, jO, ai, ei, ej, aN, ek, el, aO, aj int32
	var jP, em, b6, jQ, en, jR, jS, s, ak, b7, jT, eo, jU, ep, jV, jW int32
	var b8, eq, jX, jY, jZ, j0, b9, er, o, es, et, j1, j2, j3, j4, eu int32
	var ev, ew, ex, ey, ca, ez, j5, j6, C, eA, j7, eB, j8, eC, j9, ka int32
	var D, eD, eE, kb, eF, cb, kc, eG, kd, ke, eH, bo, eI, eJ, al, eK int32
	var kf, kg, kh, eL, am, eM, eN, eO, eP, eQ, eR, eS, eT, cc, eU, eV int32
	var eW, t, ki, kj, kk, kl, km, cd, eX, eY, bp, eZ, kn, aP, ko, kp int32
	var ce, kq, kr, ks, kt, e0, u, ku, kv, kw, kx, ky, cf, e1, e2, bq int32
	var aQ, e3, e4, aR, e5, e6, kz, cg, br, kA, kB, kC, e7, an, kD, kE int32
	var ao, e8, e9, bs, kF, kG, ap, fa, fb, ch, fc, fd, fe, ff, fg, kH int32
	var X, kI, aS, kJ, kK, ci, kL, kM, kN, kO, fh, v, kP, kQ, kR, kS int32
	var kT, cj, fi, fj, bt, fk, fl, kU, ck, kV, aT, fm, fn, kW, kX, kY int32
	var fo, cl, fp, Y, kZ, fq, k0, fr, k1, k2, E, fs, ft, fu, fv, k3 int32
	var fw, cm, k4, fx, k5, k6, fy, bu, fz, fA, k7, cn, Z, k8, fB, co int32
	var fC, cp, fD, k9, aU, aV, aW, aa, fE, la, lb, lc, aX, fF, fG, fH int32
	var fI, fJ, fK, cq, fL, fM, aY, aZ, a0, fN, fO, fP, fQ, fR, fS, bv int32
	var fT, fU, cr, cs, ct, F, ld, le, lf, lg, cu, cv, lh, G, li, fV int32
	var lj, fW, lk, ll, H, fX, fY, lm, fZ, cw, ln, f0, lo, lp, f1, f2 int32
	var f3, f4, a1, lq, lr, I, ls, lt, cx, cy, f5, f6, f7, f8, f9, bw int32
	var ga, aq, gb, lu, ab, gc, a2, gd, ge, gf, gg, gh, gi, gj, a3, gk int32
	var gl, ar, as, gm, gn, gp, cz, cA, cB, cC, gq, w, lv, lw, lx, ly int32
	var lz, cD, gr, gs, gt, gu, lA, a4, lB, lC, cE, lD, lE, lF, lG, gv int32
	var x, lH, lI, lJ, lK, lL, cF, gw, gx, gy, gz, lM, a5, lN, lO, cG int32
	var lP, lQ, lR, gA, y, lS, lT, lU, lV, lW, cH, gB, gC, gD, lX, a6 int32
	var gE, gF, gG, lY, lZ, a7, l3, l4, l5, cI, a8, l6, l7, at, gH, gI int32
	var a9, l8, l9, ba, gJ, gK, gL, bx, bb, gM, gN, gO, gP, ma, bc, mb int32
	var au, mc, cJ, md, me, mf, mg, gQ, z, mh, mi, mj, mk, ml, cK, gR int32
	var gS, by, gT, gU, mm, cL, mn, bd, gV, gW, mo, mp, mq, gX, A, mr int32
	var gY, ms, gZ, mt, mu, J, g0, g1, g2, mv, g3, cM, mw, g4, mx, my int32
	var g5, bz, g6, g7, mz, be, mA, av, mB, cN, mC, mD, mE, mF, g8, B int32
	var mG, mH, mI, mJ, mK, cO, g9, ha, bA, hb, hc, mL, cP, mM, bf, hd int32
	var he, mN, mO, mP, hf, cQ, cR, mQ, mR, K, mS, hg, mT, hh, mU, mV int32
	var L, hi, hj, mW, hk, cS, mX, hl, mY, mZ, hm, bB, hn, ho, ac, m0 int32
	var hp, m1, hq, m2, m3, N, hr, hs, ht, hu, m4, hv, cT, m5, hw, m6 int32
	var m7, hx, hy, hz, hA, cU, aw, hB, m8, m9, na, hC, ax, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, cV, hL, hM, cW, bC, hN, hO, hP, hQ, nb, bg int32
	var bh, hR, l, cX, hS, ad, ae, af, d, e, hT, g, h, i, j, bD int32
	var hU, hV, bi, hW, bj, bk, bE, hX, hY, hZ, h0, bF, h1, h2, h3, h4 int32
	var h5, h6, nc, h7, nd, h8 int32
	ay = 0
	h9 = m.G0
	b = h9 - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ia {
	case 0:
		goto bk
	case 1:
		goto bl
	case 2:
		goto bm
	case 3:
		goto bn
	default:
		h8 = ay
	}
bo:
	m.G0 = b + 32
	return h8
k:
	nd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	h8 = nd
	goto bo
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9099(m, l0)
	a = m.M
	goto k
S:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if bE == 0 {
		goto A
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < hX {
		goto A
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = hY
	if hY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
A:
	if bi == 0 {
		goto B
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hZ {
		goto B
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = h0
	if h0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
B:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if bF == 0 {
		goto C
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < h1 {
		goto C
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = h2
	if h2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
C:
	if bj == 0 {
		goto D
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < h3 {
		goto D
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = h4
	if h4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
D:
	if bk == 0 {
		goto E
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < h5 {
		goto E
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = h6
	if h6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
E:
	nc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if nc == 0 {
		goto l
	}
	Fn9294(m, 0)
	a = m.M
	h7 = m.G1
	Fn9085(m, h7+65224, hW, h7+1075)
	a = m.M
	goto l
b:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bD == 0 {
		goto F
	}
	hU = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < hU {
		goto F
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = hV
	if hV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
F:
	bi = g
	hW = h
	bj = i
	bk = j
	goto S
a:
	hT = 0
	g = hT
	h = d
	i = e
	j = hT
	goto b
f:
	bi = ad
	hW = ae
	bj = 0
	bk = af
	goto S
G:
	hS = 0
	ad = hS
	ae = cX
	af = hS
	goto f
c:
	d = l
	e = 0
	goto a
h:
	hR = 0
	g = bg
	h = bh
	i = hR
	j = hR
	goto b
T:
	d = 77
	e = 0
	goto a
d:
	hP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hP
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < hQ {
		goto l
	}
	nb = m.G5
	*(*int32)(unsafe.Add(a, uint32(nb))) = hQ + 1
	goto l
bp:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bC == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hN = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < hN {
		goto H
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = hO
	if hO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto k
I:
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
	goto d
m:
	ma = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[103])))
	mb = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bc != mb {
		goto bq
	}
	mc = m.G5
	if au != mc {
		goto n
	}
J:
	gU = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[104])))
	cL = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[105])))
	mn = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	bd = m.Env.X_PyDict_GetItem_KnownHash(m, mm, cL, mn)
	a = m.M
	if bd == 0 {
		goto br
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < gV {
		A = bd
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = gV + 1
	A = bd
U:
	mr = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[106])))
	ms = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(ms)+72))
	if gZ == 0 {
		goto bs
	}
	mt = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, A, gY)
	a = m.M
	J = mt
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	g0 = 77
	if J == 0 {
		bg = A
		bh = g0
		goto h
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g1 {
		goto V
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g2
	if g2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
V:
	mv = m.G1
	g3 = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[107])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mw = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(mw)+76))
	if g4 == 0 {
		goto bu
	}
	mx = m.T0[g4].(func(*base.Module, int32, int32, int32) int32)(m, cM, g3, J)
	a = m.M
	g5 = mx
bv:
	bz = 0
	if g5 < bz {
		g = bz
		h = g0
		i = bz
		j = bz
		goto b
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g6 {
		goto g
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g7
	if g7 == 0 {
		cU = J
		goto K
	}
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hB {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = hB + 1
bw:
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = m8
	m9 = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aw
	hC = 0
	ax = m.Env.PyObject_VectorcallMethod(m, na, b+8, int32(-2147483646), hC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ax
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hD {
		goto W
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hE
	if hE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
W:
	hF = 82
	if ax == 0 {
		d = hF
		e = hC
		goto a
	}
	hG = Fn9292(m, l0, ax, b+28)
	a = m.M
	hH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hH {
		goto X
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hI
	if hI != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
X:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hJ
	if hG == 1 {
		goto bp
	}
	hK = 0
	if hG != 0 {
		g = hK
		h = hF
		i = hJ
		j = hK
		goto b
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hL = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hL {
		goto d
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = hM
	if hM != 0 {
		goto d
	}
	cW = cV
	goto I
e:
	gO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gO {
		goto m
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gP
	if gP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto m
Y:
	if gu == 0 {
		goto e
	}
	lA = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[103])))
	lB = m.G5
	if a4 != lB {
		goto bx
	}
	lC = m.G5
	if f == lC {
		goto e
	}
L:
	gv = 71
	x = m.Env.PyObject_RichCompare(m, f, a4, int32(3))
	a = m.M
	if x == 0 {
		bg = f
		bh = gv
		goto h
	}
	lH = m.G9
	if x == lH {
		goto Z
	}
	lI = m.G10
	if x == lI {
		goto Z
	}
	lJ = m.G5
	if x != lJ {
		goto by
	}
Z:
	lK = m.G9
	cF = base.B2i32(x == lK)
bz:
	gw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < gw {
		goto aa
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = gx
	if gx != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aa:
	gy = 0
	if gy <= cF {
		gz = cF
		goto ab
	}
	g = f
	h = gv
	i = gy
	j = 0
	goto b
o:
	gq = 71
	w = m.Env.PyObject_RichCompare(m, f, aA, int32(3))
	a = m.M
	if w == 0 {
		bg = f
		bh = gq
		goto h
	}
	lv = m.G9
	if w == lv {
		goto ac
	}
	lw = m.G10
	if w == lw {
		goto ac
	}
	lx = m.G5
	if w != lx {
		goto bA
	}
ac:
	ly = m.G9
	cD = base.B2i32(w == ly)
bB:
	gr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < gr {
		goto ad
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = gs
	if gs != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ad:
	gt = 0
	if gt <= cD {
		gu = cD
		goto Y
	}
	g = f
	h = gq
	i = gt
	j = 0
	goto b
M:
	F = 0
	Fn9053(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	Fn9053(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	ld = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn9053(m, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F
	le = m.G55
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = Fn9303(m, l1, lf)
	a = m.M
	if lg != 0 {
		goto bC
	}
	ar = 92
	as = F
i:
	gm = ar
	gn = as
	gp = 0
bD:
	cz = 0
	cA = gm
	cB = gn
	cC = gp
ae:
	Fn9304(m, l1, cs, cr, ct)
	a = m.M
	g = cz
	h = cA
	i = cB
	j = cC
	goto b
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aV
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if bv == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fT {
		goto N
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = fU
	if fU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto k
af:
	if aZ == 0 {
		goto O
	}
	fN = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fN {
		goto O
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fO
	if fO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
O:
	if aY == 0 {
		goto P
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fP {
		goto P
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fQ
	if fQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
P:
	if a0 == 0 {
		goto d
	}
	fR = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fR {
		goto d
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fS
	if fS == 0 {
		cW = a0
		goto I
	}
	goto d
ag:
	ip = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[109])))
	iq = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(iq)+72))
	if c9 == 0 {
		goto bF
	}
	ir = m.T0[c9].(func(*base.Module, int32, int32) int32)(m, P, c8)
	a = m.M
	Q = ir
bG:
	da = 69
	if Q == 0 {
		l = da
		goto c
	}
	db = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < db {
		goto ah
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dc
	if dc != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ah:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bK
	dd = Fn9291(m, O, Q)
	a = m.M
	if bK <= dd {
		goto bH
	}
	g = Q
	h = da
	i = bK
	j = 0
	goto b
bn:
	if l2 != 0 {
		goto d
	}
	d = 102
	e = 0
	goto a
bm:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	if l2 != 0 {
		aY = c5
		aZ = c6
		a0 = c7
		goto af
	}
	cr = c5
	cs = c6
	ct = c7
	goto M
bl:
	if l2 != 0 {
		goto d
	}
	d = 82
	e = 0
	goto a
bk:
	ib = m.G5
	if l2 == ib {
		goto bI
	}
	cY = 65
	bG = 0
	if l2 == bG {
		d = cY
		e = bG
		goto a
	}
	ic = m.G1
	id = m.G12
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	m.Env.PyErr_SetString(m, ie, ic+57674)
	a = m.M
	d = cY
	e = bG
	goto a
bI:
	ig = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(ig)+uint32(_consts[107])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ih = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ih)+72))
	if c0 == 0 {
		goto bJ
	}
	ii = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, bH, cZ)
	a = m.M
	O = ii
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	if O != 0 {
		goto bL
	}
	cX = 69
	goto G
bJ:
	ij = m.Env.PyObject_GetAttr(m, bH, cZ)
	a = m.M
	O = ij
	goto bK
bL:
	c1 = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[104])))
	bI = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[105])))
	il = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, ik, bI, il)
	a = m.M
	if az == 0 {
		goto bM
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c2 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = c2 + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = az
	P = az
	goto ag
bM:
	c3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c3 == 0 {
		goto ai
	}
	im = m.G16
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = m.Env.PyErr_GivenExceptionMatches(m, c3, in)
	a = m.M
	if io != 0 {
		goto bO
	}
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c4
	d = 69
	e = c4
	goto a
ai:
	bJ = Fn9088(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bJ
	if bJ != 0 {
		P = bJ
		goto ag
	}
	d = 69
	e = 0
	goto a
bO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ai
bF:
	is = m.Env.PyObject_GetAttr(m, P, c8)
	a = m.M
	Q = is
	goto bG
bH:
	de = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < de {
		goto aj
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = df
	if df != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dg {
		goto ak
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dh
	if dh != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ak:
	if dd == 0 {
		goto bP
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	di = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	it = m.G11
	iu = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[110])))
	if di == it {
		goto bQ
	}
	iv = m.G33
	if di != iv {
		goto bR
	}
bQ:
	iw = Fn9286(m, bL, dj)
	a = m.M
	ag = iw
bS:
	if ag != 0 {
		goto bT
	}
	d = 70
	e = 0
	goto a
bP:
	iG = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[107])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iH = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(iH)+72))
	if dm == 0 {
		goto bU
	}
	iI = m.T0[dm].(func(*base.Module, int32, int32) int32)(m, bN, dl)
	a = m.M
	R = iI
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	bO = 83
	bl = 0
	if R == bl {
		d = bO
		e = bl
		goto a
	}
	dn = m.G1
	iK = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[104])))
	bP = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[105])))
	iL = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, iK, bP, iL)
	a = m.M
	if aB == 0 {
		goto bW
	}
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < do {
		p = aB
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = do + 1
	p = aB
al:
	iP = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[111])))
	iQ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(iQ)+72))
	if ds == 0 {
		goto bX
	}
	iR = m.T0[ds].(func(*base.Module, int32, int32) int32)(m, p, dr)
	a = m.M
	S = iR
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	if S != 0 {
		goto bZ
	}
	ad = p
	ae = 83
	af = 0
	goto f
bR:
	ix = m.Env.PyObject_GetItem(m, bL, dj)
	a = m.M
	ag = ix
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	dk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < dk {
		f = ag
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = dk + 1
	iy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = iy
b0:
	iz = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[112])))
	iA = m.G5
	if aA != iA {
		goto b1
	}
	iB = m.G5
	if f != iB {
		goto o
	}
	goto e
b1:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iC = m.G29
	if bM == iC {
		goto o
	}
	iD = m.G28
	if bM != iD {
		goto b2
	}
	if f == aA {
		goto e
	}
	goto o
b2:
	iE = m.G27
	if bM != iE {
		goto o
	}
	if f == aA {
		goto e
	}
	iF = m.Env.PyUnicode_Equal(m, f, aA)
	a = m.M
	gu = base.B2i32(iF == 0)
	goto Y
bU:
	iJ = m.Env.PyObject_GetAttr(m, bN, dl)
	a = m.M
	R = iJ
	goto bV
bW:
	dp = m.Env.PyErr_Occurred(m)
	a = m.M
	if dp == 0 {
		goto b3
	}
	iM = m.G16
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = m.Env.PyErr_GivenExceptionMatches(m, dp, iN)
	a = m.M
	if iO == 0 {
		d = bO
		e = bl
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b3:
	bQ = 0
	dq = Fn9088(m, bP)
	a = m.M
	if dq == bQ {
		g = bQ
		h = bO
		i = bl
		j = bQ
		goto b
	}
	p = dq
	goto al
bX:
	iS = m.Env.PyObject_GetAttr(m, p, dr)
	a = m.M
	S = iS
	goto bY
bZ:
	dt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dt {
		goto am
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = du
	if du != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	dv = 0
	dw = Fn9291(m, R, S)
	a = m.M
	if !(dv <= dw) {
		d = 83
		e = dv
		goto a
	}
	dx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dx {
		goto an
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = dy
	if dy != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dz {
		goto ao
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dA
	if dA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dB
	if dw == dB {
		goto b4
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	iT = m.G11
	iU = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[110])))
	if dC == iT {
		goto b5
	}
	iV = m.G33
	if dC != iV {
		goto b6
	}
b5:
	iW = Fn9286(m, bR, dD)
	a = m.M
	T = iW
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = T
	dE = 0
	if T != 0 {
		goto b8
	}
	ad = dE
	ae = 84
	af = 0
	goto f
ap:
	kI = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[103])))
	kJ = m.G5
	if aS != kJ {
		goto b9
	}
	kK = m.G5
	if X != kK {
		goto p
	}
Q:
	fl = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[104])))
	ck = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[105])))
	kV = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	aT = m.Env.X_PyDict_GetItem_KnownHash(m, kU, ck, kV)
	a = m.M
	if aT == 0 {
		goto ca
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fm {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fm + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aT
	Y = aT
cc:
	kZ = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[106])))
	k0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(k0)+72))
	if fr == 0 {
		goto cd
	}
	k1 = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, Y, fq)
	a = m.M
	E = k1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	fs = 90
	if E == 0 {
		l = fs
		goto c
	}
	ft = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ft {
		goto aq
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fu
	if fu != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fv
	k3 = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[107])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	k4 = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(k4)+76))
	if fx == fv {
		goto cf
	}
	k5 = m.T0[fx].(func(*base.Module, int32, int32, int32) int32)(m, cm, fw, E)
	a = m.M
	fy = k5
cg:
	bu = 0
	if fy < bu {
		g = bu
		h = fs
		i = bu
		j = bu
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fz {
		goto ar
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fA
	if fA != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
ch:
	k7 = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	cn = k7
ci:
	Z = *(*int32)(unsafe.Add(a, uint32(cn)))
	if Z == 0 {
		goto cj
	}
	k8 = m.G5
	if Z != k8 {
		goto ck
	}
cj:
	fB = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if fB != 0 {
		cn = fB
		goto ci
	}
	co = 0
	aU = co
	aV = co
	aW = co
cl:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	fE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fE {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = fE + 1
cm:
	la = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = la
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa
	aX = m.Env.PyObject_VectorcallMethod(m, lc, b+8, int32(-2147483646), int32(0))
	a = m.M
	fF = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < fF {
		goto as
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = fG
	if fG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	fH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fH
	if aX == fH {
		cr = aU
		cs = aV
		ct = aW
		goto M
	}
	fI = Fn9292(m, l0, aX, b+28)
	a = m.M
	fJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fJ {
		goto at
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fK
	if fK != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if fI == 1 {
		goto bE
	}
	if fI != 0 {
		cr = aU
		cs = aV
		ct = aW
		goto M
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	fL = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < fL {
		goto au
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = fM
	if fM != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	aY = aU
	aZ = aV
	a0 = aW
	goto af
q:
	ff = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ff {
		goto av
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fg
	if fg != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = kH
	goto ap
aw:
	if eZ == 0 {
		goto q
	}
	kn = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[103])))
	ko = m.G5
	if aP != ko {
		goto cn
	}
	kp = m.G5
	if k != kp {
		goto r
	}
	aQ = 0
s:
	e3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e3 {
		goto ax
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e4
	if e4 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ax:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aR
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aQ == aR {
		X = e5
		goto ap
	}
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e6
	kz = m.G1
	cg = 87
	br = m.Env.PyObject_Repr(m, e5)
	a = m.M
	if br == e6 {
		d = cg
		e = aR
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[113])))
	kB = *(*int32)(unsafe.Add(a, uint32(br)+4))
	kC = m.G27
	if kB == kC {
		an = br
		goto co
	}
	e7 = Fn9293(m, br, kA)
	a = m.M
	if e7 == 0 {
		d = cg
		e = aR
		goto a
	}
	an = e7
co:
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[114])))
	ao = m.Env.PyUnicode_Concat(m, kE, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ao
	if ao != 0 {
		goto cp
	}
	g = an
	h = cg
	i = aR
	j = 0
	goto b
t:
	eW = 85
	t = m.Env.PyObject_RichCompare(m, k, aC, int32(3))
	a = m.M
	if t == 0 {
		l = eW
		goto c
	}
	ki = m.G9
	if t == ki {
		goto ay
	}
	kj = m.G10
	if t == kj {
		goto ay
	}
	kk = m.G5
	if t != kk {
		goto cq
	}
ay:
	kl = m.G9
	cd = base.B2i32(t == kl)
cr:
	eX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eX {
		goto az
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eY
	if eY != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
az:
	bp = 0
	if cd < bp {
		g = bp
		h = eW
		i = bp
		j = bp
		goto b
	}
	eZ = cd
	goto aw
b4:
	i6 = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[107])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i7 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(i7)+72))
	if dH == 0 {
		goto cs
	}
	i8 = m.T0[dH].(func(*base.Module, int32, int32) int32)(m, bT, dG)
	a = m.M
	U = i8
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	dI = 96
	bU = 0
	if U == bU {
		d = dI
		e = bU
		goto a
	}
	dJ = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[104])))
	bV = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[105])))
	jb = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, ja, bV, jb)
	a = m.M
	if aD == 0 {
		goto cu
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dK {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = dK + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aD
	V = aD
cw:
	jf = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[115])))
	jg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(jg)+72))
	if dO == 0 {
		goto cx
	}
	jh = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, V, dN)
	a = m.M
	W = jh
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	bX = 0
	if W == bX {
		g = bX
		h = dI
		i = bU
		j = bX
		goto b
	}
	dP = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dP {
		goto aA
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = dQ
	if dQ != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aA:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bY
	dR = Fn9291(m, U, W)
	a = m.M
	if bY <= dR {
		goto cz
	}
	dS = bY
cA:
	ad = dS
	ae = 96
	af = 0
	goto f
b6:
	iX = m.Env.PyObject_GetItem(m, bR, dD)
	a = m.M
	T = iX
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	dF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < dF {
		k = T
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = dF + 1
	iY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = iY
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	iZ = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[116])))
	i0 = m.G5
	if aC != i0 {
		goto cC
	}
	i1 = m.G5
	if k != i1 {
		goto t
	}
	goto q
cC:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	i2 = m.G29
	if bS == i2 {
		goto t
	}
	i3 = m.G28
	if bS != i3 {
		goto cD
	}
	if k == aC {
		goto q
	}
	goto t
cD:
	i4 = m.G27
	if bS != i4 {
		goto t
	}
	if k == aC {
		goto q
	}
	i5 = m.Env.PyUnicode_Equal(m, k, aC)
	a = m.M
	eZ = base.B2i32(i5 == 0)
	goto aw
cs:
	i9 = m.Env.PyObject_GetAttr(m, bT, dG)
	a = m.M
	U = i9
	goto ct
cz:
	dT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < dT {
		goto aB
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = dU
	if dU != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	dV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < dV {
		goto aC
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = dW
	if dW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
aC:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dX
	if dR == dX {
		goto cE
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	jj = m.G11
	jk = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[110])))
	if dY == jj {
		goto cF
	}
	jl = m.G33
	if dY != jl {
		goto cG
	}
cF:
	jm = Fn9286(m, bZ, dZ)
	a = m.M
	n = jm
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	if n != 0 {
		goto cI
	}
	d = 97
	e = 0
	goto a
cu:
	dL = m.Env.PyErr_Occurred(m)
	a = m.M
	if dL == 0 {
		goto aD
	}
	jc = m.G16
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	je = m.Env.PyErr_GivenExceptionMatches(m, dL, jd)
	a = m.M
	if je != 0 {
		goto cJ
	}
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dM
	dS = dM
	goto cA
aD:
	bW = Fn9088(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bW
	if bW != 0 {
		V = bW
		goto cw
	}
	cX = 96
	goto G
cJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aD
cx:
	ji = m.Env.PyObject_GetAttr(m, V, dN)
	a = m.M
	W = ji
	goto cy
u:
	jP = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[117])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	en = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if en == 0 {
		goto cK
	}
	jR = m.T0[en].(func(*base.Module, int32, int32) int32)(m, b6, em)
	a = m.M
	s = jR
cL:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	ak = 100
	b7 = 0
	if s == b7 {
		d = ak
		e = b7
		goto a
	}
	jT = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[118])))
	jU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(jU)+64))
	if ep == 0 {
		goto cM
	}
	jV = m.G1
	jW = m.Env.Py_EnterRecursiveCall(m, jV+11065)
	a = m.M
	if jW != 0 {
		d = ak
		e = b7
		goto a
	}
	b8 = 0
	eq = m.T0[ep].(func(*base.Module, int32, int32, int32) int32)(m, s, eo, b8)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if eq != 0 {
		o = eq
		goto aE
	}
	jX = m.Env.PyErr_Occurred(m)
	a = m.M
	if jX != 0 {
		d = ak
		e = b8
		goto a
	}
	jY = m.G1
	jZ = m.G19
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	m.Env.PyErr_SetString(m, j0, jY+43629)
	a = m.M
	d = ak
	e = b8
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj
	d = aO
	e = aj
	goto a
aF:
	if ed == 0 {
		goto u
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ee
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = m.Env.PyObject_Repr(m, jH)
	a = m.M
	if aI != 0 {
		goto cN
	}
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ef
	ad = ee
	ae = 99
	af = ef
	goto f
v:
	ea = 98
	r = m.Env.PyObject_RichCompare(m, n, aE, int32(3))
	a = m.M
	if r == 0 {
		l = ea
		goto c
	}
	jB = m.G9
	if r == jB {
		goto aG
	}
	jC = m.G10
	if r == jC {
		goto aG
	}
	jD = m.G5
	if r != jD {
		goto cO
	}
aG:
	jE = m.G9
	b4 = base.B2i32(r == jE)
cP:
	eb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eb {
		goto aH
	}
	ec = eb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ec
	if ec != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aH:
	bn = 0
	if b4 < bn {
		g = bn
		h = ea
		i = bn
		j = bn
		goto b
	}
	ed = b4
	goto aF
cE:
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[119])))
	q = Fn9077(m, jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aF = 104
	if q == 0 {
		l = aF
		goto c
	}
	jx = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jy = m.G21
	if jx == jy {
		goto cQ
	}
	b2 = 0
	aG = q
	d4 = b + 12
	d5 = -2147483647
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	jz = m.G1
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = jA
	ah = Fn9089(m, aG, d4, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah
	Fn9053(m, b2)
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < d6 {
		goto aI
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = d7
	if d7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aI:
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b3
	if ah == b3 {
		d = aF
		e = b3
		goto a
	}
	aH = 0
	Fn9122(m, ah, aH, aH)
	a = m.M
	d8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d8 {
		aO = aF
		aj = aH
		goto j
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = d9
	if d9 != 0 {
		aO = aF
		aj = aH
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = aF
	e = aH
	goto a
cG:
	jn = m.Env.PyObject_GetItem(m, bZ, dZ)
	a = m.M
	n = jn
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	jo = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[121])))
	jp = m.G5
	if aE != jp {
		goto cS
	}
	jq = m.G5
	if n != jq {
		goto v
	}
	goto u
cS:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	jr = m.G29
	if b0 == jr {
		goto v
	}
	js = m.G28
	if b0 != js {
		goto cT
	}
	if n == aE {
		goto u
	}
	goto v
cT:
	jt = m.G27
	if b0 != jt {
		goto v
	}
	if n == aE {
		goto u
	}
	ju = m.Env.PyUnicode_Equal(m, n, aE)
	a = m.M
	ed = base.B2i32(ju == 0)
	goto aF
cQ:
	bm = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < d0 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = d0 + 1
cU:
	d1 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < d1 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = d1 + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bm
	d2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d2 {
		goto aJ
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d3
	if d3 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aJ:
	b2 = b1
	aG = bm
	d4 = b + 8
	d5 = 2
	goto cR
cO:
	jF = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	b4 = jF
	goto cP
cN:
	jI = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[113])))
	jJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jK = m.G27
	if jJ != jK {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aI
	aJ = aI
cX:
	aK = 99
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[122])))
	aL = m.Env.PyUnicode_Concat(m, jM, aJ)
	a = m.M
	if aL == 0 {
		l = aK
		goto c
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eg {
		goto aK
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eh
	if eh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aK:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	jN = m.G6
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	ai = Fn9089(m, jO, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai
	Fn9053(m, aM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aM
	ei = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ei {
		goto aL
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ej
	if ej != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aL:
	if ai == 0 {
		d = aK
		e = aM
		goto a
	}
	aN = 0
	Fn9122(m, ai, aN, aN)
	a = m.M
	ek = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ek {
		aO = aK
		aj = aN
		goto j
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = el
	if el != 0 {
		aO = aK
		aj = aN
		goto j
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	aO = aK
	aj = aN
	goto j
cW:
	b5 = Fn9293(m, aI, jI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	if b5 != 0 {
		aJ = b5
		goto cX
	}
	cX = 99
	goto G
cK:
	jS = m.Env.PyObject_GetAttr(m, b6, em)
	a = m.M
	s = jS
	goto cL
aE:
	es = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < es {
		goto aM
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = et
	if et != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	j1 = m.G9
	if o == j1 {
		goto aN
	}
	j2 = m.G10
	if o == j2 {
		goto aN
	}
	j3 = m.G5
	if o != j3 {
		goto cY
	}
aN:
	j4 = m.G9
	ew = base.B2i32(o == j4)
cZ:
	ex = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ex {
		goto aO
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ey
	if ey != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aO:
	if ew != 0 {
		goto w
	}
	ca = 101
	ez = 0
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[105])))
	C = Fn9077(m, j6)
	a = m.M
	if C != 0 {
		goto c0
	}
	eA = 0
	g = eA
	h = ca
	i = eA
	j = ez
	goto b
cM:
	b9 = 0
	er = m.Env.PyObject_Call(m, s, eo, b9)
	a = m.M
	if er == b9 {
		d = ak
		e = b9
		goto a
	}
	o = er
	goto aE
cY:
	eu = 0
	ev = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if eu <= ev {
		ew = ev
		goto cZ
	}
	g = 0
	h = ak
	i = o
	j = eu
	goto b
w:
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eK {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eK + 1
c1:
	kf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = kf
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = al
	eL = 0
	am = m.Env.PyObject_VectorcallMethod(m, kh, b+8, int32(-2147483646), eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = am
	eM = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eM {
		goto aP
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eN
	if eN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aP:
	eO = 102
	if am == 0 {
		d = eO
		e = eL
		goto a
	}
	eP = Fn9292(m, l0, am, b+28)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eQ {
		goto aQ
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eR
	if eR != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aQ:
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eS
	if eP == 1 {
		goto c2
	}
	eT = 0
	if eP != 0 {
		g = eT
		h = eO
		i = eS
		j = eT
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+28))
	eU = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < eU {
		goto d
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = eV
	if eV == 0 {
		cW = cc
		goto I
	}
	goto d
c0:
	j7 = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[106])))
	j8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if eC == 0 {
		goto c3
	}
	j9 = m.T0[eC].(func(*base.Module, int32, int32) int32)(m, C, eB)
	a = m.M
	D = j9
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if D != 0 {
		goto c5
	}
	g = 0
	h = ca
	i = C
	j = ez
	goto b
c3:
	ka = m.Env.PyObject_GetAttr(m, C, eB)
	a = m.M
	D = ka
	goto c4
c5:
	eD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eD {
		goto aR
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eE
	if eE != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
aR:
	kb = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[107])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kc = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(kc)+76))
	if eG == 0 {
		goto c6
	}
	kd = m.T0[eG].(func(*base.Module, int32, int32, int32) int32)(m, cb, eF, D)
	a = m.M
	eH = kd
c7:
	bo = 0
	if eH < bo {
		g = bo
		h = ca
		i = bo
		j = bo
		goto b
	}
	eI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eI {
		goto w
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eJ
	if eJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto w
c6:
	ke = m.Env.PyObject_SetAttr(m, cb, eF, D)
	a = m.M
	eH = ke
	goto c7
c2:
	Fn9110(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto k
cq:
	km = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	cd = km
	goto cr
r:
	e0 = 85
	u = m.Env.PyObject_RichCompare(m, k, aP, int32(3))
	a = m.M
	if u == 0 {
		l = e0
		goto c
	}
	ku = m.G9
	if u == ku {
		goto aS
	}
	kv = m.G10
	if u == kv {
		goto aS
	}
	kw = m.G5
	if u != kw {
		goto c8
	}
aS:
	kx = m.G9
	cf = base.B2i32(u == kx)
c9:
	e1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < e1 {
		goto aT
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = e2
	if e2 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aT:
	bq = 0
	if cf < bq {
		g = bq
		h = e0
		i = bq
		j = bq
		goto b
	}
	aQ = cf
	goto s
cn:
	ce = *(*int32)(unsafe.Add(a, uint32(k)+4))
	kq = m.G29
	if ce == kq {
		goto r
	}
	kr = m.G28
	if ce != kr {
		goto da
	}
	if k != aP {
		goto r
	}
	aQ = 0
	goto s
da:
	ks = m.G27
	if ce != ks {
		goto r
	}
	if k == aP {
		aQ = 0
		goto s
	}
	kt = m.Env.PyUnicode_Equal(m, k, aP)
	a = m.M
	aQ = base.B2i32(kt == 0)
	goto s
c8:
	ky = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	cf = ky
	goto c9
cp:
	e8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < e8 {
		goto aU
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = e9
	if e9 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aU:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	kF = m.G6
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	ap = Fn9089(m, kG, b+12, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	Fn9053(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bs
	fa = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fa {
		goto aV
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fb
	if fb != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	if ap == 0 {
		d = 86
		e = bs
		goto a
	}
	ch = 0
	Fn9122(m, ap, ch, ch)
	a = m.M
	fc = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fc {
		goto aW
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fd
	if fd != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aW:
	fe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fe
	ad = ch
	ae = 86
	af = fe
	goto f
aX:
	if fk == 0 {
		goto ch
	}
	goto Q
p:
	fh = 89
	v = m.Env.PyObject_RichCompare(m, X, aS, int32(2))
	a = m.M
	if v == 0 {
		l = fh
		goto c
	}
	kP = m.G9
	if v == kP {
		goto aY
	}
	kQ = m.G10
	if v == kQ {
		goto aY
	}
	kR = m.G5
	if v != kR {
		goto db
	}
aY:
	kS = m.G9
	cj = base.B2i32(v == kS)
dc:
	fi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < fi {
		goto aZ
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = fj
	if fj != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aZ:
	bt = 0
	if cj < bt {
		g = bt
		h = fh
		i = bt
		j = bt
		goto b
	}
	fk = cj
	goto aX
b9:
	ci = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kL = m.G29
	if ci == kL {
		goto p
	}
	kM = m.G28
	if ci != kM {
		goto dd
	}
	if X == aS {
		goto Q
	}
	goto p
dd:
	kN = m.G27
	if ci != kN {
		goto p
	}
	if X == aS {
		goto Q
	}
	kO = m.Env.PyUnicode_Equal(m, X, aS)
	a = m.M
	fk = base.B2i32(kO != 0)
	goto aX
db:
	kT = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	cj = kT
	goto dc
ca:
	fn = m.Env.PyErr_Occurred(m)
	a = m.M
	if fn == 0 {
		goto a0
	}
	kW = m.G16
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	kY = m.Env.PyErr_GivenExceptionMatches(m, fn, kX)
	a = m.M
	if kY != 0 {
		goto de
	}
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = fo
	fp = fo
df:
	ad = fp
	ae = 90
	af = 0
	goto f
a0:
	cl = Fn9088(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cl
	if cl != 0 {
		Y = cl
		goto cc
	}
	fp = dE
	goto df
de:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
cd:
	k2 = m.Env.PyObject_GetAttr(m, Y, fq)
	a = m.M
	E = k2
	goto ce
cf:
	k6 = m.Env.PyObject_SetAttr(m, cm, fw, E)
	a = m.M
	fy = k6
	goto cg
ck:
	fC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fC {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = fC + 1
dg:
	cp = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < fD {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = fD + 1
dh:
	k9 = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	aU = Z
	aV = cp
	aW = k9
	goto cl
bC:
	cu = m.G1
	Fn9085(m, cu+65050, 92, cu+1075)
	a = m.M
	Fn9300(m, l1, b+20, b+24, b+16)
	a = m.M
	cv = 94
	lh = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[105])))
	G = Fn9077(m, lh)
	a = m.M
	if G == 0 {
		ar = cv
		as = F
		goto i
	}
	li = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[106])))
	lj = *(*int32)(unsafe.Add(a, uint32(G)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(lj)+72))
	if fW == 0 {
		goto di
	}
	lk = m.T0[fW].(func(*base.Module, int32, int32) int32)(m, G, fV)
	a = m.M
	H = lk
dj:
	if H != 0 {
		goto dk
	}
	cz = G
	cA = cv
	cB = F
	cC = 0
	goto ae
di:
	ll = m.Env.PyObject_GetAttr(m, G, fV)
	a = m.M
	H = ll
	goto dj
dk:
	fX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fX {
		goto a1
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fY
	if fY != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a1:
	lm = m.G1
	fZ = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[107])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ln = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ln)+76))
	if f0 == 0 {
		goto dl
	}
	lo = m.T0[f0].(func(*base.Module, int32, int32, int32) int32)(m, cw, fZ, H)
	a = m.M
	f1 = lo
dm:
	f2 = 0
	if f2 <= f1 {
		goto dn
	}
	gm = cv
	gn = H
	gp = f2
	goto bD
dl:
	lp = m.Env.PyObject_SetAttr(m, cw, fZ, H)
	a = m.M
	f1 = lp
	goto dm
dn:
	f3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < f3 {
		goto a2
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = f4
	if f4 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a2:
	a1 = 95
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[123])))
	I = Fn9077(m, lr)
	a = m.M
	if I == 0 {
		ar = a1
		as = 0
		goto i
	}
	ls = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lt = m.G21
	if ls == lt {
		goto do
	}
	f9 = b + 12
	bw = 0
	ga = -2147483648
	aq = I
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	gb = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = lu
	ab = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[125])))
	if ab == 0 {
		gi = bw
		gj = aq
		goto dq
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gc {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = gc + 1
dr:
	a2 = m.Env.PyObject_Vectorcall(m, aq, f9, ga, ab)
	a = m.M
	Fn9053(m, bw)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < gd {
		goto a3
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ge
	if ge != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a3:
	gf = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gf {
		goto a4
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gg
	if gg != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a4:
	if a2 != 0 {
		goto ds
	}
	gh = 0
	gi = gh
	gj = gh
dq:
	cz = gi
	cA = a1
	cB = 0
	cC = gj
	goto ae
do:
	cx = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(I)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < f5 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = f5 + 1
dt:
	f6 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < f6 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = f6 + 1
du:
	f7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < f7 {
		goto a5
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = f8
	if f8 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a5:
	f9 = b + 8
	bw = cy
	ga = 1
	aq = cx
	goto dp
ds:
	a3 = 0
	Fn9122(m, a2, a3, a3)
	a = m.M
	gk = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gk {
		ar = a1
		as = a3
		goto i
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gl
	if gl != 0 {
		ar = a1
		as = a3
		goto i
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	ar = a1
	as = a3
	goto i
bA:
	lz = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	cD = lz
	goto bB
ab:
	if gz == 0 {
		goto e
	}
	lM = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[126])))
	lN = m.G5
	if a5 != lN {
		goto dv
	}
	lO = m.G5
	if f != lO {
		goto x
	}
	a6 = 0
y:
	gE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gE {
		goto a6
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gF
	if gF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a6:
	if a6 == 0 {
		goto m
	}
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gG
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a7 = m.Env.PyObject_Repr(m, lZ)
	a = m.M
	if a7 != 0 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	d = 74
	e = gG
	goto a
bx:
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lD = m.G29
	if cE == lD {
		goto L
	}
	lE = m.G28
	if cE != lE {
		goto dx
	}
	if f == a4 {
		goto e
	}
	goto L
dx:
	lF = m.G27
	if cE != lF {
		goto L
	}
	if f == a4 {
		goto e
	}
	lG = m.Env.PyUnicode_Equal(m, f, a4)
	a = m.M
	gz = base.B2i32(lG == 0)
	goto ab
by:
	lL = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	cF = lL
	goto bz
dy:
	lX = m.Env.PyUnicode_Equal(m, f, a5)
	a = m.M
	a6 = base.B2i32(lX == 0)
	goto y
x:
	gA = 71
	y = m.Env.PyObject_RichCompare(m, f, a5, int32(3))
	a = m.M
	if y == 0 {
		bg = f
		bh = gA
		goto h
	}
	lS = m.G9
	if y == lS {
		goto a7
	}
	lT = m.G10
	if y == lT {
		goto a7
	}
	lU = m.G5
	if y != lU {
		goto dz
	}
a7:
	lV = m.G9
	cH = base.B2i32(y == lV)
dA:
	gB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gB {
		goto a8
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gC
	if gC != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	gD = 0
	if gD <= cH {
		a6 = cH
		goto y
	}
	g = f
	h = gA
	i = gD
	j = 0
	goto b
dv:
	cG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	lP = m.G29
	if cG == lP {
		goto x
	}
	lQ = m.G28
	if cG != lQ {
		goto dB
	}
	if f != a5 {
		goto x
	}
	a6 = 0
	goto y
dB:
	lR = m.G27
	if cG != lR {
		goto x
	}
	if f != a5 {
		goto dy
	}
	a6 = 0
	goto y
dz:
	lW = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	cH = lW
	goto dA
dw:
	l3 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[113])))
	l4 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	l5 = m.G27
	if l4 != l5 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	a8 = a7
dD:
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[127])))
	at = m.Env.PyUnicode_Concat(m, l7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at
	if at != 0 {
		goto dE
	}
	d = 73
	e = 0
	goto a
dC:
	cI = Fn9293(m, a7, l3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cI
	if cI != 0 {
		a8 = cI
		goto dD
	}
	d = 74
	e = 0
	goto a
dE:
	gH = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gH {
		goto a9
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = gI
	if gI != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a9:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = at
	l8 = m.G6
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)))
	ba = Fn9089(m, l9, b+12, -2147483647)
	a = m.M
	Fn9053(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a9
	gJ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < gJ {
		goto ba
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = gK
	if gK != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ba:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gL
	bx = 72
	if ba == gL {
		d = bx
		e = a9
		goto a
	}
	bb = 0
	Fn9122(m, ba, bb, bb)
	a = m.M
	gM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < gM {
		d = bx
		e = bb
		goto a
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = gN
	if gN != 0 {
		d = bx
		e = bb
		goto a
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	d = bx
	e = bb
	goto a
K:
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	goto g
dF:
	mz = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[126])))
	mA = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if be != mA {
		goto dG
	}
	mB = m.G5
	if av != mB {
		goto z
	}
R:
	hc = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[104])))
	cP = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[105])))
	mM = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	bf = m.Env.X_PyDict_GetItem_KnownHash(m, mL, cP, mM)
	a = m.M
	if bf == 0 {
		goto dH
	}
	hd = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hd {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hd + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bf
	ac = bf
dJ:
	m0 = m.G1
	hp = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[115])))
	m1 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hq = *(*int32)(unsafe.Add(a, uint32(m1)+72))
	if hq == 0 {
		goto dK
	}
	m2 = m.T0[hq].(func(*base.Module, int32, int32) int32)(m, ac, hp)
	a = m.M
	N = m2
dL:
	hr = 79
	if N == 0 {
		l = hr
		goto c
	}
	hs = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hs {
		goto bb
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ht
	if ht != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bb:
	hu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hu
	m4 = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[107])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m5 = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(m5)+76))
	if hw == hu {
		goto dM
	}
	m6 = m.T0[hw].(func(*base.Module, int32, int32, int32) int32)(m, cT, hv, N)
	a = m.M
	hx = m6
dN:
	hy = 0
	if hy <= hx {
		goto dO
	}
	g = N
	h = hr
	i = hy
	j = 0
	goto b
bc:
	if gT == 0 {
		goto dF
	}
	goto J
n:
	gQ = 76
	z = m.Env.PyObject_RichCompare(m, au, bc, int32(2))
	a = m.M
	if z == 0 {
		l = gQ
		goto c
	}
	mh = m.G9
	if z == mh {
		goto bd
	}
	mi = m.G10
	if z == mi {
		goto bd
	}
	mj = m.G5
	if z != mj {
		goto dP
	}
bd:
	mk = m.G9
	cK = base.B2i32(z == mk)
dQ:
	gR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < gR {
		goto be
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = gS
	if gS != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
be:
	by = 0
	if cK < by {
		g = by
		h = gQ
		i = by
		j = by
		goto b
	}
	gT = cK
	goto bc
bq:
	cJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	md = m.G29
	if cJ == md {
		goto n
	}
	me = m.G28
	if cJ != me {
		goto dR
	}
	if au == bc {
		goto J
	}
	goto n
dR:
	mf = m.G27
	if cJ != mf {
		goto n
	}
	if au == bc {
		goto J
	}
	mg = m.Env.PyUnicode_Equal(m, au, bc)
	a = m.M
	gT = base.B2i32(mg != 0)
	goto bc
dP:
	ml = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	cK = ml
	goto dQ
br:
	gW = m.Env.PyErr_Occurred(m)
	a = m.M
	if gW == 0 {
		goto dS
	}
	mo = m.G16
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	mq = m.Env.PyErr_GivenExceptionMatches(m, gW, mp)
	a = m.M
	if mq == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	gX = Fn9088(m, cL)
	a = m.M
	if gX == 0 {
		goto T
	}
	A = gX
	goto U
bs:
	mu = m.Env.PyObject_GetAttr(m, A, gY)
	a = m.M
	J = mu
	goto bt
bu:
	my = m.Env.PyObject_SetAttr(m, cM, g3, J)
	a = m.M
	g5 = my
	goto bv
dT:
	cR = 81
	mQ = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[105])))
	K = Fn9077(m, mR)
	a = m.M
	if K == 0 {
		l = cR
		goto c
	}
	mS = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[111])))
	mT = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(mT)+72))
	if hh == 0 {
		goto dU
	}
	mU = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, K, hg)
	a = m.M
	L = mU
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	if L == 0 {
		bg = K
		bh = cR
		goto h
	}
	hi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hi {
		goto bf
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hj
	if hj != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bf:
	mW = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[107])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mX = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mX)+76))
	if hl == 0 {
		goto dW
	}
	mY = m.T0[hl].(func(*base.Module, int32, int32, int32) int32)(m, cS, hk, L)
	a = m.M
	hm = mY
dX:
	bB = 0
	if hm < bB {
		g = bB
		h = cR
		i = bB
		j = bB
		goto b
	}
	hn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hn {
		goto g
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ho
	if ho != 0 {
		goto g
	}
	cU = L
	goto K
bg:
	if hb == 0 {
		goto dT
	}
	goto R
z:
	g8 = 78
	B = m.Env.PyObject_RichCompare(m, av, be, int32(2))
	a = m.M
	if B == 0 {
		l = g8
		goto c
	}
	mG = m.G9
	if B == mG {
		goto bh
	}
	mH = m.G10
	if B == mH {
		goto bh
	}
	mI = m.G5
	if B != mI {
		goto dY
	}
bh:
	mJ = m.G9
	cO = base.B2i32(B == mJ)
dZ:
	g9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < g9 {
		goto bi
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ha
	if ha != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bi:
	bA = 0
	if cO < bA {
		g = bA
		h = g8
		i = bA
		j = bA
		goto b
	}
	hb = cO
	goto bg
dG:
	cN = *(*int32)(unsafe.Add(a, uint32(av)+4))
	mC = m.G29
	if cN == mC {
		goto z
	}
	mD = m.G28
	if cN != mD {
		goto d0
	}
	if av == be {
		goto R
	}
	goto z
d0:
	mE = m.G27
	if cN != mE {
		goto z
	}
	if av == be {
		goto R
	}
	mF = m.Env.PyUnicode_Equal(m, av, be)
	a = m.M
	hb = base.B2i32(mF != 0)
	goto bg
dY:
	mK = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	cO = mK
	goto dZ
dH:
	he = m.Env.PyErr_Occurred(m)
	a = m.M
	if he == 0 {
		goto bj
	}
	mN = m.G16
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	mP = m.Env.PyErr_GivenExceptionMatches(m, he, mO)
	a = m.M
	if mP != 0 {
		goto d1
	}
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hf
	d = 79
	e = hf
	goto a
bj:
	cQ = Fn9088(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cQ
	if cQ != 0 {
		ac = cQ
		goto dJ
	}
	d = 79
	e = 0
	goto a
d1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
dU:
	mV = m.Env.PyObject_GetAttr(m, K, hg)
	a = m.M
	L = mV
	goto dV
dW:
	mZ = m.Env.PyObject_SetAttr(m, cS, hk, L)
	a = m.M
	hm = mZ
	goto dX
dK:
	m3 = m.Env.PyObject_GetAttr(m, ac, hp)
	a = m.M
	N = m3
	goto dL
dM:
	m7 = m.Env.PyObject_SetAttr(m, cT, hv, N)
	a = m.M
	hx = m7
	goto dN
dO:
	hz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hz {
		goto g
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hA
	if hA != 0 {
		goto g
	}
	cU = N
	goto K
}
func Fn10965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var E, ks, b, eg, bm, kt, ku, kv, eh, cH, kw, kx, cI, ei, ej, ek int32
	var el, bQ, ky, cJ, aq, kz, em, cK, en, cL, eo, kA, aH, aI, aJ, ep int32
	var kB, cM, bn, kC, kD, eq, er, kE, kF, cN, bR, aK, kG, kH, kI, es int32
	var aL, et, cO, kJ, kK, kL, kM, bo, eu, ev, ew, bS, bp, ex, ey, kN int32
	var kO, kP, kQ, kR, kS, aM, ez, eA, eB, eC, eD, eE, eF, F, eG, c int32
	var bq, kT, kU, kV, kW, eH, eI, eJ, bT, kX, kY, eK, eL, eM, cP, cQ int32
	var eN, kZ, eO, bU, cR, eP, eQ, eR, q, r, ar, ab, k0, k1, eS, k2 int32
	var cS, eT, cT, eU, eV, cU, bV, cV, eW, k3, k4, k5, eX, eY, cW, s int32
	var eZ, e0, k6, k7, e1, e2, cX, e3, k8, e4, cY, e5, e6, br, k9, la int32
	var lb, lc, cZ, e7, e8, e9, ld, le, lf, c0, fa, c1, fb, fc, fd, lg int32
	var G, bW, fe, ff, c2, lh, c3, bX, fg, fh, fi, fj, bY, li, fk, lj int32
	var lk, fl, fm, t, fn, fo, fp, u, fq, fr, fs, ll, ft, lm, ln, aN int32
	var aO, fu, fv, c4, c5, fw, fx, bZ, ac, as, b0, bs, fy, fz, fA, fB int32
	var fC, fD, fE, fF, lo, fG, lp, fH, c6, fI, fJ, lq, lr, ls, bt, lt int32
	var lu, aP, aQ, fK, fL, c7, c8, fM, fN, b1, ad, b2, b3, bu, fO, fP int32
	var fQ, fR, c9, fS, fT, fU, fV, fW, fX, I, fY, fZ, lv, f0, lw, lx int32
	var aR, aS, f1, f2, da, db, f3, f4, at, b4, b5, ae, bv, f5, f6, f7 int32
	var f8, f9, ga, gb, gc, ly, gd, lz, ge, dc, bw, lA, lB, aT, aU, gf int32
	var gg, dd, de, gh, gi, au, b6, b7, af, bx, gj, gk, gl, gm, gn, gp int32
	var gq, gr, gs, gt, R, lC, lD, aV, b8, df, S, gu, gv, gw, b9, gx int32
	var lE, lF, gy, gz, lG, lH, gA, gB, gC, dg, dh, gD, lI, gE, di, ca int32
	var dj, cb, dk, g, f, h, y, ag, lJ, lK, gF, lL, dl, gG, dm, gH int32
	var gI, dn, cc, do, gJ, lM, lN, lO, gK, gL, v, ah, gM, lP, lQ, gN int32
	var gO, dp, gP, lR, gQ, dq, gR, gS, by, lS, lT, lU, lV, dr, gT, gU int32
	var gV, lW, lX, lY, ds, gW, dt, gX, gY, gZ, lZ, H, cd, g0, g1, g2 int32
	var du, l6, dv, ce, g3, g4, g5, g6, cf, l7, g7, l8, l9, g8, g9, w int32
	var ha, hb, hc, d, hd, he, hf, ma, hg, mb, mc, aW, aX, hh, hi, dw int32
	var dx, hj, hk, av, cg, ai, ch, bz, hl, hm, hn, ho, hp, hq, hr, hs int32
	var md, ht, me, hu, dy, hv, hw, mf, mg, mh, bA, mi, mj, aY, aZ, hx int32
	var hy, dz, dA, hz, hA, aw, aj, ci, cj, bB, hB, hC, hD, hE, hF, hG int32
	var hH, hI, hJ, hK, e, hL, mk, hM, hN, ml, mm, a0, a1, hO, hP, dB int32
	var dC, hQ, hR, ak, ax, ck, cl, ay, hS, hT, hU, hV, bC, hW, hX, mn int32
	var mo, a2, dD, T, hY, hZ, h0, cm, h1, mp, mq, h2, h3, h4, mr, ms int32
	var a3, a4, h5, h6, dE, dF, h7, h8, al, az, cn, co, aA, h9, ia, ib int32
	var ic, bD, id, ie, mt, mu, a5, dG, U, ig, ih, ii, cp, ij, mv, mw int32
	var ik, il, bE, mx, dH, aB, my, im, dI, in, dJ, io, mz, aC, J, K int32
	var mA, am, mB, mC, mD, mE, mF, ip, mG, mH, iq, ir, is, dK, it, iu int32
	var mI, iv, iw, ix, mJ, mK, iy, iz, a6, mL, mM, a7, bF, iA, iB, dL int32
	var dM, iC, iD, aD, bG, cq, cr, a8, iE, iF, iG, iH, dN, iI, iJ, dO int32
	var mN, mO, a9, ba, iK, iL, mP, iM, iN, mQ, dP, mR, mS, dQ, cs, aE int32
	var L, an, mT, mU, iO, mV, dR, iP, dS, iQ, iR, dT, ct, dU, iS, mW int32
	var mX, mY, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3, x, i4, i5 int32
	var i6, i7, mZ, i8, m0, m1, bb, bc, i9, ja, dV, dW, jb, jc, ao, aF int32
	var cu, cv, bH, jd, je, jf, jg, jh, ji, jj, jk, m2, jl, m3, jm, jn int32
	var bd, m4, m5, m6, m7, be, bf, jo, jp, dX, dY, jq, jr, ap, aG, cw int32
	var cx, bI, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, V, m8, m9, bg int32
	var dZ, d0, W, jC, jD, jE, cy, jF, na, nb, jG, jH, jI, jJ, jK, jL int32
	var bh, bi, bj, nc, nd, d1, jM, d2, d3, jN, jO, z, A, B, C, D int32
	var jP, cz, jQ, jR, jS, jT, jU, jV, d4, d5, X, Y, Z, aa, jW, bJ int32
	var bK, cA, d6, d7, jX, d8, d9, jY, N, O, P, Q, jZ, i, j, k int32
	var l, n, o, p, j0, j1, bL, ea, bk, eb, ec, bl, ed, ee, ef, cB int32
	var j2, j3, cC, j4, j5, cD, j6, j7, cE, j8, j9, cF, ka, kb, kc, kd int32
	var ke, kf, kg, cG, kh, bM, bN, bO, bP, ki, kj, kk, kl, km, kn, ko int32
	var kp, kq, kr int32
	_, _, _, _, _, _ = lc, lf, ls, lV, lY, mh
	E = 0
	ks = m.G0
	b = ks - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = E
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eg {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eg + 1
bB:
	bm = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[128])))
	kv = m.Env.PyObject_HasAttrWithError(m, l0, ku)
	a = m.M
	switch kv + 1 {
	case 0:
		ea = l0
		bk = E
		eb = bm
		ec = 1140
		bl = bm
		ed = bm
		ee = bm
		ef = bm
		goto am
	case 1:
		goto bC
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l0
	eh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < eh {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = eh + 1
bD:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cH
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	cI = m.Env.PyObject_VectorcallMethod(m, kx, b+96, int32(-2147483647), cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cI
	ei = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ei {
		goto an
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ej
	if ej != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if cI != 0 {
		goto bE
	}
	j0 = cH
	j1 = 1141
bF:
	bL = 0
	ea = l0
	bk = j0
	eb = bL
	ec = j1
	bl = bL
	ed = bL
	ee = bL
	ef = bL
am:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cB == 0 {
		goto o
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < j2 {
		goto o
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = j3
	if j3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
o:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cC == 0 {
		goto p
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < j4 {
		goto p
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = j5
	if j5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
p:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cD == 0 {
		goto q
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < j6 {
		goto q
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = j7
	if j7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
q:
	cE = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cE == 0 {
		goto r
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < j8 {
		goto r
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = j9
	if j9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
r:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cF == 0 {
		goto s
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ka {
		goto s
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = kb
	if kb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
s:
	if bl == 0 {
		goto t
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < kc {
		goto t
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = kd
	if kd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
t:
	if bk == 0 {
		goto u
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ke {
		goto u
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kf
	if kf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
u:
	kg = m.G1
	Fn10711(m, kg+62982, ec, kg+2414)
	a = m.M
	cG = ea
	kh = 0
	bM = eb
	bN = ed
	bO = ee
	bP = ef
bG:
	if bP == 0 {
		goto v
	}
	ki = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ki {
		goto v
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = kj
	if kj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
v:
	if bO == 0 {
		goto w
	}
	kk = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kk {
		goto w
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = kl
	if kl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
w:
	if bM == 0 {
		goto x
	}
	km = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < km {
		goto x
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = kn
	if kn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
x:
	if bN == 0 {
		goto y
	}
	ko = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ko {
		goto y
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = kp
	if kp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
y:
	kq = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kq {
		goto ao
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kr
	if kr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
ao:
	m.G0 = b + 160
	return kh
ap:
	eG = 0
	c = m.Env.PyList_New(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	if c != 0 {
		goto bH
	}
	bq = 0
	i = eG
	j = bq
	k = 1158
	l = bq
	n = bq
	o = bq
	p = bq
a:
	ea = F
	bk = i
	eb = j
	ec = k
	bl = l
	ed = n
	ee = o
	ef = p
	goto am
bC:
	bQ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(bQ)+92))
	cJ = ky
bI:
	aq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if aq == 0 {
		goto bJ
	}
	kz = m.G5
	if aq != kz {
		goto bK
	}
bJ:
	em = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	if em != 0 {
		cJ = em
		goto bI
	}
	cK = 0
	aH = cK
	aI = cK
	aJ = cK
bL:
	ep = 1148
	kB = m.Env.PyObject_Size(m, l0)
	a = m.M
	switch kB + 1 {
	case 0:
		bR = ep
		goto aq
	case 1:
		goto ar
	default:
	}
	cM = 0
	bn = Fn10866(m, l0, cM, cM)
	a = m.M
	if bn == cM {
		bR = ep
		goto aq
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+84))
	eq = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eq {
		goto as
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = er
	if er != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if kD&67108864 != 0 {
		goto ar
	}
	kE = m.G12
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	cN = 0
	Fn10744(m, kF, cN, cN, cN)
	a = m.M
	bR = 1149
aq:
	aK = 0
	Fn10673(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aK
	Fn10673(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aK
	kG = m.G12
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = Fn10861(m, bQ, kH)
	a = m.M
	if kI == aK {
		ez = bR
		goto bM
	}
	es = m.G1
	Fn10711(m, es+62982, bR, es+2414)
	a = m.M
	Fn10853(m, bQ, b+156, b+152, b+148)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	et = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < et {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = et + 1
bN:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cO
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kK
	kL = m.G12
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	bo = Fn10701(m, kM, b+100, -2147483647)
	a = m.M
	Fn10673(m, cO)
	a = m.M
	if bo == cO {
		goto z
	}
	eu = 0
	Fn10744(m, bo, eu, eu, aL)
	a = m.M
	ev = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ev {
		goto z
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ew
	if ew != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
z:
	bS = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bp
	Fn10673(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bp
	Fn10673(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bp
	Fn10966(m, bS, b+124, b+120, b+116)
	a = m.M
	Fn10853(m, bS, b+136, b+132, b+128)
	a = m.M
	ex = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ex {
		goto at
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ey
	if ey != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
at:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+120))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn10862(m, bS, kN, kO, kP)
	a = m.M
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+132))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Fn10734(m, bS, kQ, kR, kS)
	a = m.M
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aM
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aM
	ez = 1155
bM:
	Fn10862(m, bQ, aH, aJ, aI)
	a = m.M
	j0 = aK
	j1 = ez
	goto bF
bE:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ek {
		goto au
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = el
	if el != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	F = cI
	goto ap
bK:
	en = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < en {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = en + 1
bO:
	cL = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < eo {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = eo + 1
bP:
	kA = m.Env.PyException_GetTraceback(m, aq)
	a = m.M
	aH = cL
	aI = kA
	aJ = aq
	goto bL
ar:
	if aH == 0 {
		goto A
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eA {
		goto A
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = eB
	if eB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
A:
	if aJ == 0 {
		goto B
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		goto B
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
B:
	if aI == 0 {
		goto C
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < eE {
		goto C
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = eF
	if eF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
C:
	F = l0
	goto ap
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kT = m.G9
	if l1 == kT {
		goto av
	}
	kU = m.G10
	if l1 == kU {
		goto av
	}
	kV = m.G5
	if l1 != kV {
		goto bQ
	}
av:
	kW = m.G9
	eJ = base.B2i32(l1 == kW)
bR:
	bT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if eJ != 0 {
		goto bS
	}
	kX = m.G32
	if bT == kX {
		goto bT
	}
	kY = m.G31
	if bT != kY {
		goto bU
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	eK = 0
	eL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eL {
		bU = eK
		cR = eK
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eL + 1
	eM = 0
	bU = eM
	cR = eM
aw:
	eP = b + 100
	eQ = b + 96 | 4
	eR = 0
	q = eR
	r = eR
	ar = cR
bV:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bU != 0 {
		goto bW
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	k1 = m.G32
	eS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if k0 != k1 {
		goto bX
	}
	if eS <= ar {
		goto l
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(k2+ar<<2)))
	eT = *(*int32)(unsafe.Add(a, uint32(cS)))
	if eT < 1073741824 {
		eV = eT
		cU = cS
		goto ax
	}
	bV = cS
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bV
	s = bV
	eZ = ar + 1
bY:
	e0 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	k6 = m.G31
	if e0 == k6 {
		goto bZ
	}
	k7 = m.G32
	if e0 != k7 {
		goto b0
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e1 != 2 {
		br = e1
		goto az
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < e3 {
		e4 = e2
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = e3 + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	e4 = k8
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(e4)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < e5 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = e5 + 1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cY
aA:
	fc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fc {
		goto aB
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fd
	if fd != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	lg = *(*int32)(unsafe.Add(a, uint32(b)+156))
	t = lg
b3:
	if r == 0 {
		goto D
	}
	fn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fn {
		goto D
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fo
	if fo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fp
	u = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if q == fp {
		goto E
	}
	fq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fq {
		goto E
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fr
	if fr != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	fs = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(fs)+87)))
	if ll&8 == 0 {
		goto b4
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ft {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ft + 1
b5:
	lm = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ln = m.G21
	if lm == ln {
		goto b6
	}
	bZ = eP
	ac = 0
	as = l5
	b0 = -2147483646
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	bs = Fn10701(m, as, bZ, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bs
	if ac == 0 {
		goto G
	}
	fy = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < fy {
		goto G
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = fz
	if fz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	fA = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fA {
		goto aC
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fB
	if fB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
aC:
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fC
	if bs != 0 {
		goto b7
	}
	d8 = fC
	d9 = 1162
aD:
	jY = 0
	i = d8
	j = u
	k = d9
	l = jY
	n = jY
	o = t
	p = c
	goto a
c:
	jZ = 0
	i = N
	j = O
	k = P
	l = jZ
	n = jZ
	o = Q
	p = c
	goto a
aE:
	N = 0
	O = q
	P = 1160
	Q = r
	goto c
H:
	jX = 0
	i = d6
	j = u
	k = d7
	l = jX
	n = jX
	o = I
	p = c
	goto a
f:
	cA = 0
	i = bJ
	j = cA
	k = bK
	l = cA
	n = cA
	o = cA
	p = c
	goto a
bQ:
	eH = 0
	eI = m.Env.PyObject_IsTrue(m, l1)
	a = m.M
	if eH <= eI {
		eJ = eI
		goto bR
	}
	bJ = eH
	bK = 1159
	goto f
aF:
	jW = 0
	i = jW
	j = g
	k = 1172
	l = jW
	n = f
	o = h
	p = c
	goto a
d:
	i = X
	j = Y
	k = Z
	l = 0
	n = f
	o = aa
	p = c
	goto a
I:
	i = d4
	j = d
	k = d5
	l = 0
	n = f
	o = w
	p = c
	goto a
b:
	jP = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	cz = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = aC
	if cz == 0 {
		goto J
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < jQ {
		goto J
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = jR
	if jR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
J:
	if J == 0 {
		goto K
	}
	jS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < jS {
		goto K
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jT
	if jT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if K == 0 {
		goto L
	}
	jU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < jU {
		goto L
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = jV
	if jV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	i = z
	j = D
	k = A
	l = B
	n = C
	o = e
	p = c
	goto a
aG:
	z = 0
	A = jN
	B = jO
	C = f
	D = d
	goto b
M:
	z = d2
	A = d3
	B = 0
	C = x
	D = d
	goto b
g:
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[130])))
	d1 = m.Env.PyUnicode_Join(m, nd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	if d1 != 0 {
		goto b8
	}
	jM = 0
	i = jM
	j = bh
	k = 1200
	l = jM
	n = bi
	o = bj
	p = c
	goto a
aH:
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
	bh = jJ
	bi = jK
	bj = jL
	goto g
bS:
	lG = m.G32
	if bT == lG {
		goto b9
	}
	lH = m.G31
	if bT != lH {
		goto ca
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = F
	gA = 0
	gB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gB {
		di = gA
		ca = gA
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = gB + 1
	gC = 0
	di = gC
	ca = gC
aI:
	dj = b + 100
	cb = b + 96 | 4
	dk = 0
	g = dk
	f = dk
	h = dk
	y = di
e:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ca != 0 {
		goto cb
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	lK = m.G32
	gF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if lJ != lK {
		goto cc
	}
	if gF <= y {
		goto m
	}
	lL = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(lL+y<<2)))
	gG = *(*int32)(unsafe.Add(a, uint32(dl)))
	if gG < 1073741824 {
		gI = gG
		dn = dl
		goto aJ
	}
	cc = dl
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cc
	v = cc
	ah = y + 1
cd:
	gM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	lP = m.G31
	if gM == lP {
		goto ce
	}
	lQ = m.G32
	if gM != lQ {
		goto cf
	}
	gN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gN != 2 {
		by = gN
		goto aL
	}
	gO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < gP {
		gQ = gO
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = gP + 1
	lR = *(*int32)(unsafe.Add(a, uint32(v)+12))
	gQ = lR
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	gR = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < gR {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = gR + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dq
aM:
	gY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < gY {
		goto aN
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = gZ
	if gZ != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	w = lZ
ci:
	if h == 0 {
		goto N
	}
	ha = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ha {
		goto N
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hb
	if hb != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hc
	d = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if g == hc {
		goto O
	}
	hd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hd {
		goto O
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = he
	if he != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	hf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(hf)+87)))
	if ma&8 == 0 {
		goto cj
	}
	hg = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hg {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hg + 1
ck:
	mb = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mc = m.G21
	if mb == mc {
		goto cl
	}
	av = l5
	cg = dj
	ai = 0
	ch = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ai
	bz = Fn10701(m, av, cg, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	if ai == 0 {
		goto Q
	}
	hl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hl {
		goto Q
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hm
	if hm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hn {
		goto aO
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ho
	if ho != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aO:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hp
	if bz != 0 {
		goto cm
	}
	d4 = hp
	d5 = 1174
	goto I
bU:
	cP = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cP
	cQ = 0
	eN = 1160
	if cP == cQ {
		bJ = cQ
		bK = eN
		goto f
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(kZ)+112))
	if eO == 0 {
		bJ = cQ
		bK = eN
		goto f
	}
	bU = eO
	cR = -1
	goto aw
l:
	eX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eX {
		bh = q
		bi = 0
		bj = r
		goto g
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = eY
	cW = 0
	if eY == cW {
		jI = ab
		jJ = q
		jK = cW
		jL = r
		goto aH
	}
	bh = q
	bi = cW
	bj = r
	goto g
bW:
	cV = m.T0[bU].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cV
	if cV != 0 {
		s = cV
		eZ = ar
		goto bY
	}
	eW = m.Env.PyErr_Occurred(m)
	a = m.M
	if eW == 0 {
		goto l
	}
	k3 = m.G23
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = Fn10733(m, eW, k4)
	a = m.M
	if k5 == 0 {
		goto aE
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
ax:
	*(*int32)(unsafe.Add(a, uint32(cU))) = eV + 1
	bV = cU
	goto ay
bX:
	if eS <= ar {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ab+ar<<2+16)))
	eU = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eU {
		bV = cT
		goto ay
	}
	eV = eU
	cU = cT
	goto ax
h:
	fY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(fZ)+87)))
	if lv&8 == fY {
		goto cn
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < f0 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = f0 + 1
co:
	lw = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	lx = m.G21
	if lw == lx {
		goto cp
	}
	at = l5
	b4 = eP
	b5 = -2147483646
	ae = 0
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	bv = Fn10701(m, at, b4, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bv
	if ae == 0 {
		goto S
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < f5 {
		goto S
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = f6
	if f6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < f7 {
		goto aP
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = f8
	if f8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
aP:
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = f9
	if bv != 0 {
		goto cq
	}
	d6 = f9
	d7 = 1167
	goto H
aQ:
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	I = fX
	goto h
aR:
	lt = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	lu = m.G21
	if lt == lu {
		goto cr
	}
	b1 = -2147483644
	ad = 0
	b2 = eQ
	b3 = l5
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	bu = Fn10701(m, b3, b2, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	if ad == 0 {
		goto U
	}
	fO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < fO {
		goto U
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = fP
	if fP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fQ {
		goto aS
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fR
	if fR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	fS = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < fS {
		goto aT
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = fT
	if fT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
aT:
	fU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fU
	if bu != 0 {
		goto cs
	}
	d8 = fU
	d9 = 1164
	goto aD
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = fh
	fI = m.G1
	if bX != 0 {
		goto cu
	}
	fJ = 21920
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = fI + fJ
	lq = m.G22
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, fI+45284, b+32)
	a = m.M
	N = bY
	O = q
	P = bW
	Q = r
	goto c
b0:
	G = m.Env.PyObject_GetIter(m, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	bW = 1160
	if G != 0 {
		goto cw
	}
	N = 0
	O = q
	P = bW
	Q = r
	goto c
cx:
	c0 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c0
	fa = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < fa {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = fa + 1
cy:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c1
	fb = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fb + 1
	goto aA
az:
	if br < 3 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	k9 = m.G1
	la = m.G22
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, k9+104371, b)
	a = m.M
	goto aE
bZ:
	e6 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if e6 == 2 {
		goto cx
	}
	br = e6
	goto az
cz:
	cZ = 0
	e7 = 1160
	if br < cZ {
		N = cZ
		O = q
		P = e7
		Q = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = br
	e8 = m.G1
	if br == 1 {
		goto cA
	}
	e9 = 21920
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e8 + e9
	ld = m.G22
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, e8+45284, b+16)
	a = m.M
	N = cZ
	O = q
	P = e7
	Q = r
	goto c
cA:
	e9 = 104833
	goto cB
cw:
	fe = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fe {
		goto aU
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ff
	if ff != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aU:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c2
	lh = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(lh)+112))
	bX = m.T0[c3].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	if bX == c2 {
		fh = c2
		goto cC
	}
	fg = m.T0[c3].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fg
	if fg != 0 {
		goto cD
	}
	fh = 1
cC:
	fi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fi {
		goto aV
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fj
	if fj != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aV:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bY
	li = Fn10874(m)
	a = m.M
	if li == bY {
		goto ct
	}
	N = bY
	O = q
	P = bW
	Q = r
	goto c
cD:
	fk = 0
	lj = m.T0[c3].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	lk = Fn10872(m, lj, 2)
	a = m.M
	if lk < fk {
		N = fk
		O = q
		P = bW
		Q = r
		goto c
	}
	fl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fl {
		goto aW
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fm
	if fm != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	t = bX
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fF = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fF {
		fG = fs
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = fF + 1
	lo = *(*int32)(unsafe.Add(a, uint32(t)+4))
	fG = lo
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	lp = m.G27
	if fG != lp {
		goto cF
	}
	fH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fH {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = fH + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	bt = t
	goto aR
b6:
	aN = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fu {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = fu + 1
cH:
	fv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fv {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fv + 1
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aO
	c4 = 3
	c5 = b + 96
	fw = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fw {
		bZ = c5
		ac = aN
		as = aO
		b0 = c4
		goto F
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fx
	if fx != 0 {
		bZ = c5
		ac = aN
		as = aO
		b0 = c4
		goto F
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	bZ = c5
	ac = aN
	as = aO
	b0 = c4
	goto F
b7:
	fD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fD {
		I = bs
		goto h
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fE
	if fE == 0 {
		fX = bs
		goto aQ
	}
	I = bs
	goto h
cF:
	c6 = m.Env.PyObject_Str(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c6
	if c6 != 0 {
		bt = c6
		goto aR
	}
	d8 = 0
	d9 = 1164
	goto aD
cu:
	fJ = 104833
	goto cv
cr:
	aP = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = fK + 1
cJ:
	fL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < fL {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = fL + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aQ
	c7 = 5
	c8 = b + 96
	fM = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < fM {
		b1 = c7
		ad = aP
		b2 = c8
		b3 = aQ
		goto T
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = fN
	if fN != 0 {
		b1 = c7
		ad = aP
		b2 = c8
		b3 = aQ
		goto T
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	b1 = c7
	ad = aP
	b2 = c8
	b3 = aQ
	goto T
cs:
	fV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fV {
		I = bu
		goto h
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fW
	if fW != 0 {
		I = bu
		goto h
	}
	fX = bu
	goto aQ
i:
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[131])))
	aV = m.Env.PyNumber_Add(m, I, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aV
	b8 = 0
	df = 1170
	if aV == b8 {
		N = b8
		O = R
		P = df
		Q = I
		goto c
	}
	S = Fn10873(m, aV, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	if S == 0 {
		N = b8
		O = R
		P = df
		Q = I
		goto c
	}
	gu = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < gu {
		goto aX
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = gv
	if gv != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if gw <= b9 {
		goto aY
	}
	if b9 <= gw>>1 {
		goto aY
	}
	gx = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gx {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = gx + 1
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b9 + 1
	lE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(lE+b9<<2))) = S
cM:
	gy = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gy {
		goto aZ
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gz
	if gz != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	q = R
	r = I
	ar = eZ
	goto bV
a0:
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	R = gt
	goto i
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gc {
		gd = fZ
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = gc + 1
	ly = *(*int32)(unsafe.Add(a, uint32(u)+4))
	gd = ly
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	lz = m.G27
	if gd != lz {
		goto cO
	}
	ge = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ge {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ge + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = u
	bw = u
cQ:
	lA = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	lB = m.G21
	if lA == lB {
		goto cR
	}
	au = l5
	b6 = -2147483644
	b7 = eQ
	af = 0
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	bx = Fn10701(m, au, b7, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	if af == 0 {
		goto W
	}
	gj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gj {
		goto W
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gk
	if gk != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	gl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < gl {
		goto a1
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = gm
	if gm != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	gn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < gn {
		goto a2
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = gp
	if gp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
a2:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = gq
	if bx != 0 {
		goto cS
	}
	d6 = gq
	d7 = 1169
	goto H
cp:
	aR = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < f1 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = f1 + 1
cT:
	f2 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < f2 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = f2 + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aS
	da = 3
	db = b + 96
	f3 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < f3 {
		at = aS
		b4 = db
		b5 = da
		ae = aR
		goto R
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = f4
	if f4 != 0 {
		at = aS
		b4 = db
		b5 = da
		ae = aR
		goto R
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	at = aS
	b4 = db
	b5 = da
	ae = aR
	goto R
cq:
	ga = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ga {
		R = bv
		goto i
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gb
	if gb == 0 {
		gt = bv
		goto a0
	}
	R = bv
	goto i
cO:
	dc = m.Env.PyObject_Str(m, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dc
	if dc != 0 {
		bw = dc
		goto cQ
	}
	d6 = 0
	d7 = 1169
	goto H
cR:
	aT = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	gf = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < gf {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = gf + 1
cV:
	gg = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < gg {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = gg + 1
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	dd = 5
	de = b + 96
	gh = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gh {
		au = aU
		b6 = dd
		b7 = de
		af = aT
		goto V
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = gi
	if gi != 0 {
		au = aU
		b6 = dd
		b7 = de
		af = aT
		goto V
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	au = aU
	b6 = dd
	b7 = de
	af = aT
	goto V
cS:
	gr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gr {
		R = bx
		goto i
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gs
	if gs != 0 {
		R = bx
		goto i
	}
	gt = bx
	goto a0
aY:
	lF = m.Env.PyList_Append(m, c, S)
	a = m.M
	if lF == -1 {
		N = b8
		O = R
		P = df
		Q = I
		goto c
	}
	goto cM
ca:
	dg = m.Env.PyObject_GetIter(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dg
	dh = 0
	gD = 1172
	if dg == dh {
		bJ = dh
		bK = gD
		goto f
	}
	lI = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	gE = *(*int32)(unsafe.Add(a, uint32(lI)+112))
	if gE == 0 {
		bJ = dh
		bK = gD
		goto f
	}
	di = -1
	ca = gE
	goto aI
m:
	gK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gK {
		bh = g
		bi = f
		bj = h
		goto g
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gL
	if gL != 0 {
		bh = g
		bi = f
		bj = h
		goto g
	}
	jI = ag
	jJ = g
	jK = f
	jL = h
	goto aH
cb:
	do = m.T0[ca].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = do
	if do != 0 {
		v = do
		ah = y
		goto cd
	}
	gJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if gJ == 0 {
		goto m
	}
	lM = m.G23
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = Fn10733(m, gJ, lN)
	a = m.M
	if lO == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
aJ:
	*(*int32)(unsafe.Add(a, uint32(dn))) = gI + 1
	cc = dn
	goto aK
cc:
	if gF <= y {
		goto m
	}
	dm = *(*int32)(unsafe.Add(a, uint32(ag+y<<2+16)))
	gH = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < gH {
		cc = dm
		goto aK
	}
	gI = gH
	dn = dm
	goto aJ
j:
	hL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hL
	mk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(mk)+84))
	if hM&134217728 == hL {
		goto cX
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hN {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hN + 1
cY:
	ml = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mm = m.G21
	if ml == mm {
		goto cZ
	}
	ak = 0
	ax = l5
	ck = dj
	cl = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ak
	ay = Fn10701(m, ax, ck, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	if ak == 0 {
		goto Y
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hS {
		goto Y
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hT
	if hT != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hU {
		goto a3
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hV
	if hV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a3:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bC
	if ay != 0 {
		goto c0
	}
	i = bC
	j = d
	k = 1179
	l = 0
	n = f
	o = e
	p = c
	goto a
a4:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	e = hK
	goto j
a5:
	mi = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mj = m.G21
	if mi == mj {
		goto c1
	}
	aw = l5
	aj = 0
	ci = cb
	cj = -2147483644
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	bB = Fn10701(m, aw, ci, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bB
	if aj == 0 {
		goto aa
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hB {
		goto aa
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hC
	if hC != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hD {
		goto a6
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hE
	if hE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hF {
		goto a7
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hG
	if hG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a7:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = hH
	if bB != 0 {
		goto c2
	}
	d4 = hH
	d5 = 1176
	goto I
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g4
	hv = m.G1
	if ce != 0 {
		goto c4
	}
	hw = 21920
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = hv + hw
	mf = m.G22
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	mh = m.Env.PyErr_Format(m, mg, hv+45284, b+80)
	a = m.M
	i = cf
	j = g
	k = cd
	l = 0
	n = f
	o = h
	p = c
	goto a
cf:
	H = m.Env.PyObject_GetIter(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = H
	cd = 1172
	if H != 0 {
		goto c6
	}
	g0 = 0
	i = g0
	j = g
	k = cd
	l = g0
	n = f
	o = h
	p = c
	goto a
c7:
	ds = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ds
	gW = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gW {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gW + 1
c8:
	dt = *(*int32)(unsafe.Add(a, uint32(v)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dt
	gX = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gX {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gX + 1
	goto aM
aL:
	if by < 3 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	lS = m.G1
	lT = m.G22
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, lS+104371, b+48)
	a = m.M
	goto aF
ce:
	gS = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if gS == 2 {
		goto c7
	}
	by = gS
	goto aL
c9:
	dr = 0
	gT = 1172
	if by < dr {
		X = dr
		Y = g
		Z = gT
		aa = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	gU = m.G1
	if by == 1 {
		goto da
	}
	gV = 21920
db:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gU + gV
	lW = m.G22
	lX = *(*int32)(unsafe.Add(a, uint32(lW)))
	lY = m.Env.PyErr_Format(m, lX, gU+45284, b+64)
	a = m.M
	i = dr
	j = g
	k = gT
	l = 0
	n = f
	o = h
	p = c
	goto a
da:
	gV = 104833
	goto db
c6:
	g1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < g1 {
		goto a8
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = g2
	if g2 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a8:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = du
	l6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(l6)+112))
	ce = m.T0[dv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ce
	if ce == du {
		g4 = du
		goto dc
	}
	g3 = m.T0[dv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = g3
	if g3 != 0 {
		goto dd
	}
	g4 = 1
dc:
	g5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g5 {
		goto a9
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g6
	if g6 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
a9:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cf
	l7 = Fn10874(m)
	a = m.M
	if l7 == cf {
		goto c3
	}
	X = cf
	Y = g
	Z = cd
	aa = h
	goto d
dd:
	g7 = 0
	l8 = m.T0[dv].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	l9 = Fn10872(m, l8, 2)
	a = m.M
	if l9 < g7 {
		X = g7
		Y = g
		Z = cd
		aa = h
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < g8 {
		goto ba
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = g9
	if g9 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	w = ce
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hs = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hs {
		ht = hf
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = hs + 1
	md = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ht = md
de:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = l5
	me = m.G27
	if ht != me {
		goto df
	}
	hu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hu {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = hu + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
	bA = w
	goto a5
cl:
	aW = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < hh {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = hh + 1
dh:
	hi = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < hi {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = hi + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aX
	dw = 3
	dx = b + 96
	hj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hj {
		av = aX
		cg = dx
		ai = aW
		ch = dw
		goto P
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hk
	if hk != 0 {
		av = aX
		cg = dx
		ai = aW
		ch = dw
		goto P
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	av = aX
	cg = dx
	ai = aW
	ch = dw
	goto P
cm:
	hq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hq {
		e = bz
		goto j
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hr
	if hr == 0 {
		hK = bz
		goto a4
	}
	e = bz
	goto j
df:
	dy = m.Env.PyObject_Str(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dy
	if dy != 0 {
		bA = dy
		goto a5
	}
	d4 = 0
	d5 = 1176
	goto I
c4:
	hw = 104833
	goto c5
c1:
	aY = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hx {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = hx + 1
dj:
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hy {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hy + 1
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ
	dz = 5
	dA = b + 96
	hz = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hz {
		aw = aZ
		aj = aY
		ci = dA
		cj = dz
		goto Z
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hA
	if hA != 0 {
		aw = aZ
		aj = aY
		ci = dA
		cj = dz
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	aw = aZ
	aj = aY
	ci = dA
	cj = dz
	goto Z
c2:
	hI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < hI {
		e = bB
		goto j
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = hJ
	if hJ != 0 {
		e = bB
		goto j
	}
	hK = bB
	goto a4
cX:
	if hM&268435456 == 0 {
		goto dl
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < h4 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = h4 + 1
dm:
	mr = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ms = m.G21
	if mr == ms {
		goto dn
	}
	al = 0
	az = l5
	cn = cb
	co = -2147483644
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = al
	aA = Fn10701(m, az, cn, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	if al == 0 {
		goto ac
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < h9 {
		goto ac
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = ia
	if ia != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ib {
		goto bb
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ic
	if ic != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
bb:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bD
	if aA != 0 {
		goto do
	}
	i = bD
	j = d
	k = 1182
	l = 0
	n = f
	o = e
	p = c
	goto a
cZ:
	a0 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < hO {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = hO + 1
dp:
	hP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < hP {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = hP + 1
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a1
	dB = 3
	dC = b + 96
	hQ = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < hQ {
		ak = a0
		ax = a1
		ck = dC
		cl = dB
		goto X
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = hR
	if hR != 0 {
		ak = a0
		ax = a1
		ck = dC
		cl = dB
		goto X
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ak = a0
	ax = a1
	ck = dC
	cl = dB
	goto X
c0:
	hW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hW {
		goto bc
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hX
	if hX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bc:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[131])))
	a2 = m.Env.PyNumber_Add(m, e, mo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	dD = 1180
	if a2 == 0 {
		X = bC
		Y = ay
		Z = dD
		aa = e
		goto d
	}
	T = Fn10873(m, a2, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	if T == 0 {
		X = bC
		Y = ay
		Z = dD
		aa = e
		goto d
	}
	hY = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < hY {
		goto bd
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = hZ
	if hZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h0 <= cm {
		goto be
	}
	if cm <= h0>>1 {
		goto be
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h1 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = h1 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cm + 1
	mp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(mp+cm<<2))) = T
ds:
	h2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < h2 {
		goto bf
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h3
	if h3 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	g = ay
	h = e
	y = ah
	goto e
be:
	mq = m.Env.PyList_Append(m, c, T)
	a = m.M
	if mq == -1 {
		X = bC
		Y = ay
		Z = dD
		aa = e
		goto d
	}
	goto ds
dl:
	bE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(bE)+92))
	dH = mx
dt:
	aB = *(*int32)(unsafe.Add(a, uint32(dH)))
	if aB == 0 {
		goto du
	}
	my = m.G5
	if aB != my {
		goto dv
	}
du:
	im = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	if im != 0 {
		dH = im
		goto dt
	}
	dI = 0
	aC = dI
	J = dI
	K = dI
dw:
	mA = m.Env.PyObject_Size(m, d)
	a = m.M
	if mA != -1 {
		goto dx
	}
	am = 0
	Fn10673(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = am
	mB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn10673(m, mB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	Fn10673(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = am
	mC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	Fn10673(m, mC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = am
	mD = m.G12
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = Fn10861(m, bE, mE)
	a = m.M
	if mF != 0 {
		goto dy
	}
	jN = 1187
	jO = am
	goto aG
dn:
	a3 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < h5 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = h5 + 1
dz:
	h6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h6 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = h6 + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a4
	dE = 5
	dF = b + 96
	h7 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < h7 {
		al = a3
		az = a4
		cn = dF
		co = dE
		goto ab
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = h8
	if h8 != 0 {
		al = a3
		az = a4
		cn = dF
		co = dE
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	al = a3
	az = a4
	cn = dF
	co = dE
	goto ab
do:
	id = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < id {
		goto bg
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ie
	if ie != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bg:
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[131])))
	a5 = m.Env.PyNumber_Add(m, e, mu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	dG = 1183
	if a5 == 0 {
		X = bD
		Y = aA
		Z = dG
		aa = e
		goto d
	}
	U = Fn10873(m, a5, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = U
	if U == 0 {
		X = bD
		Y = aA
		Z = dG
		aa = e
		goto d
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ig {
		goto bh
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = ih
	if ih != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ii <= cp {
		goto bi
	}
	if cp <= ii>>1 {
		goto bi
	}
	ij = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ij {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ij + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cp + 1
	mv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(mv+cp<<2))) = U
dC:
	ik = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ik {
		goto bj
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = il
	if il != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	g = aA
	h = e
	y = ah
	goto e
bi:
	mw = m.Env.PyList_Append(m, c, U)
	a = m.M
	if mw == -1 {
		X = bD
		Y = aA
		Z = dG
		aa = e
		goto d
	}
	goto dC
dv:
	in = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < in {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = in + 1
dD:
	dJ = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	io = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < io {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = io + 1
dE:
	mz = m.Env.PyException_GetTraceback(m, aB)
	a = m.M
	aC = aB
	J = dJ
	K = mz
	goto dw
ad:
	aE = dQ
	L = f
dF:
	an = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cs != 0 {
		goto dG
	}
	mT = *(*int32)(unsafe.Add(a, uint32(an)+4))
	mU = m.G32
	iO = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if mT != mU {
		goto dH
	}
	if iO <= aE {
		goto n
	}
	mV = *(*int32)(unsafe.Add(a, uint32(an)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(mV+aE<<2)))
	iP = *(*int32)(unsafe.Add(a, uint32(dR)))
	if iP < 1073741824 {
		iR = iP
		dT = dR
		goto bk
	}
	ct = dR
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	i3 = aE + 1
	x = ct
dI:
	if L == 0 {
		goto ae
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < i4 {
		goto ae
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = i5
	if i5 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ae:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+87)))
	if mZ&8 == i6 {
		goto dJ
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < i8 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = i8 + 1
dK:
	m0 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m1 = m.G21
	if m0 == m1 {
		goto dL
	}
	ao = 0
	aF = l5
	cu = dj
	cv = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ao
	bH = Fn10701(m, aF, cu, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bH
	if ao == 0 {
		goto ag
	}
	jd = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jd {
		goto ag
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = je
	if je != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	jf = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < jf {
		goto bm
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = jg
	if jg != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bm:
	jh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = jh
	if bH != 0 {
		goto dM
	}
	d2 = jh
	d3 = 1196
	goto M
dy:
	iw = m.G1
	Fn10711(m, iw+62982, 1187, iw+2414)
	a = m.M
	Fn10853(m, bE, b+156, b+144, b+140)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < ix {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = ix + 1
dN:
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mK = m.G27
	if mJ != mK {
		goto dO
	}
	iy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iy {
		a6 = d
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iy + 1
	a6 = d
bn:
	mL = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	mM = m.G21
	if mL == mM {
		goto dP
	}
	aD = l5
	bG = 0
	cq = -2147483644
	cr = cb
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a8 = Fn10701(m, aD, cr, cq)
	a = m.M
	Fn10673(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	iE = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iE {
		goto bo
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = iF
	if iF != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bo:
	iG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < iG {
		goto bp
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iH
	if iH != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bp:
	dN = 0
	if a8 != 0 {
		goto dQ
	}
	jN = 1190
	jO = dN
	goto aG
dx:
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mG = m.G32
	if ip == mG {
		goto dR
	}
	mH = m.G31
	if ip != mH {
		goto dS
	}
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	iq = 0
	ir = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ir {
		dQ = iq
		cs = iq
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ir + 1
	is = 0
	dQ = is
	cs = is
	goto ad
dS:
	dK = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dK
	it = 0
	iu = 1194
	if dK == 0 {
		z = it
		A = iu
		B = 0
		C = f
		D = d
		goto b
	}
	mI = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(mI)+112))
	if iv != 0 {
		dQ = -1
		cs = iv
		goto ad
	}
	z = it
	A = iu
	B = 0
	C = f
	D = d
	goto b
dO:
	iz = m.Env.PyObject_Str(m, d)
	a = m.M
	if iz != 0 {
		a6 = iz
		goto bn
	}
	z = l5
	A = 1190
	B = am
	C = f
	D = d
	goto b
dP:
	a7 = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a7
	bF = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	iA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iA {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = iA + 1
dT:
	iB = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < iB {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = iB + 1
dU:
	dL = 5
	dM = b + 96
	iC = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < iC {
		aD = bF
		bG = a7
		cq = dL
		cr = dM
		goto ah
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = iD
	if iD != 0 {
		aD = bF
		bG = a7
		cq = dL
		cr = dM
		goto ah
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	aD = bF
	bG = a7
	cq = dL
	cr = dM
	goto ah
dQ:
	iI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iI {
		goto bq
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iJ
	if iJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bq:
	dO = 1191
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[131])))
	a9 = m.Env.PyNumber_Add(m, e, mO)
	a = m.M
	if a9 == 0 {
		z = 0
		A = dO
		B = dN
		C = f
		D = a8
		goto b
	}
	ba = Fn10873(m, a9, a8)
	a = m.M
	if ba == 0 {
		z = 0
		A = dO
		B = a9
		C = f
		D = a8
		goto b
	}
	iK = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < iK {
		goto br
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = iL
	if iL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
br:
	mP = Fn10927(m, c, ba)
	a = m.M
	if mP == -1 {
		z = ba
		A = dO
		B = dN
		C = f
		D = a8
		goto b
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iM {
		goto bs
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iN
	if iN != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bs:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	Fn10673(m, mQ)
	a = m.M
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dP
	mR = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn10673(m, mR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dP
	mS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn10673(m, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dP
	Fn10862(m, bE, J, aC, K)
	a = m.M
	g = a8
	h = e
	y = ah
	goto e
n:
	iU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iU {
		goto bt
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iV
	if iV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bt:
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iW
	if J == iW {
		goto ai
	}
	iX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < iX {
		goto ai
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = iY
	if iY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ai:
	if aC == 0 {
		goto aj
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iZ {
		goto aj
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = i0
	if i0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aj:
	if K == 0 {
		g = d
		f = L
		h = e
		y = ah
		goto e
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < i1 {
		g = d
		f = L
		h = e
		y = ah
		goto e
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = i2
	if i2 != 0 {
		g = d
		f = L
		h = e
		y = ah
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	g = d
	f = L
	h = e
	y = ah
	goto e
dG:
	dU = m.T0[cs].(func(*base.Module, int32) int32)(m, an)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dU
	if dU != 0 {
		i3 = aE
		x = dU
		goto dI
	}
	iS = m.Env.PyErr_Occurred(m)
	a = m.M
	if iS == 0 {
		goto n
	}
	mW = m.G23
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = Fn10733(m, iS, mX)
	a = m.M
	if mY != 0 {
		goto dV
	}
	iT = 0
	z = iT
	A = 1194
	B = iT
	C = L
	D = d
	goto b
bk:
	*(*int32)(unsafe.Add(a, uint32(dT))) = iR + 1
	ct = dT
	goto bl
dH:
	if iO <= aE {
		goto n
	}
	dS = *(*int32)(unsafe.Add(a, uint32(an+aE<<2+16)))
	iQ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < iQ {
		ct = dS
		goto bl
	}
	iR = iQ
	dT = dS
	goto bk
dV:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
k:
	m8 = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[131])))
	bg = m.Env.PyNumber_Add(m, e, m9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bg
	dZ = 0
	d0 = 1199
	if bg != 0 {
		goto dW
	}
	z = dZ
	A = d0
	B = 0
	C = V
	D = d
	goto b
bu:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	V = jB
	goto k
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	jk = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jk {
		jl = i7
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = jk + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	jl = m2
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l5
	m3 = m.G27
	if jl != m3 {
		goto dY
	}
	jm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jm {
		bd = x
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = jm + 1
	bd = x
bv:
	m4 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	m5 = m.G21
	if m4 == m5 {
		goto dZ
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ap = m7
	aG = m6
	cw = cb
	cx = -2147483644
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	bI = Fn10701(m, aG, cw, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bI
	if ap == 0 {
		goto al
	}
	js = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < js {
		goto al
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = jt
	if jt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ju = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ju {
		goto bw
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jv
	if jv != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bw:
	jw = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jw {
		goto bx
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = jx
	if jx != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bx:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jy
	if bI != 0 {
		goto d0
	}
	d2 = jy
	d3 = 1198
	goto M
dL:
	bb = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	i9 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < i9 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = i9 + 1
d1:
	ja = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ja {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ja + 1
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bc
	dV = 3
	dW = b + 96
	jb = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jb {
		ao = bb
		aF = bc
		cu = dW
		cv = dV
		goto af
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = jc
	if jc != 0 {
		ao = bb
		aF = bc
		cu = dW
		cv = dV
		goto af
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ao = bb
	aF = bc
	cu = dW
	cv = dV
	goto af
dM:
	ji = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ji {
		V = bH
		goto k
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jj
	if jj == 0 {
		jB = bH
		goto bu
	}
	V = bH
	goto k
dY:
	jn = m.Env.PyObject_Str(m, x)
	a = m.M
	if jn != 0 {
		bd = jn
		goto bv
	}
	d2 = 0
	d3 = 1198
	goto M
dZ:
	be = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < jo {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = jo + 1
d3:
	jp = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < jp {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = jp + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bf
	dX = 5
	dY = b + 96
	jq = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < jq {
		ap = be
		aG = bf
		cw = dY
		cx = dX
		goto ak
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(l5))) = jr
	if jr != 0 {
		ap = be
		aG = bf
		cw = dY
		cx = dX
		goto ak
	}
	m.Env.X_Py_Dealloc(m, l5)
	a = m.M
	ap = be
	aG = bf
	cw = dY
	cx = dX
	goto ak
d0:
	jz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < jz {
		V = bI
		goto k
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = jA
	if jA != 0 {
		V = bI
		goto k
	}
	jB = bI
	goto bu
dW:
	W = Fn10873(m, bg, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = W
	if W == 0 {
		z = dZ
		A = d0
		B = 0
		C = V
		D = d
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < jC {
		goto by
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = jD
	if jD != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if jE <= cy {
		goto bz
	}
	if cy <= jE>>1 {
		goto bz
	}
	jF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jF {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = jF + 1
d5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cy + 1
	na = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(na+cy<<2))) = W
d6:
	jG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jG {
		goto bA
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jH
	if jH != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 0
	aE = i3
	L = V
	goto dF
bz:
	nb = m.Env.PyList_Append(m, c, W)
	a = m.M
	if nb != -1 {
		goto d6
	}
	z = dZ
	A = d0
	B = 0
	C = V
	D = d
	goto b
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cG = F
	kh = d1
	bM = bh
	bN = bi
	bO = bj
	bP = c
	goto bG
L:
	i = z
	j = D
	k = A
	l = B
	n = C
	o = e
	p = c
	goto a
}
