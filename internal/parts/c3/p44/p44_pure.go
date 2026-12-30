//go:build !arm64 && !amd64

package p44

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p43"
	"unsafe"
)

func Fn4674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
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
	j5 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[0])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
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
	en = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[2])))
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
	kf = m.G28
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
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh
	ey = 0
	bv = Fn4448(m, bu, ew, ex, ey)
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
	kl = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[0])))
	c2 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[4])))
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
	Fn4405(m, eb)
	a = m.M
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cW
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4405(m, n7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cW
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4405(m, n8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cW
	n9 = m.G31
	oa = *(*int32)(unsafe.Add(a, uint32(n9)))
	ob = Fn4422(m, cb, oa)
	a = m.M
	if ob != 0 {
		goto bF
	}
	bh = 1215
e:
	ok = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ol = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4425(m, cb, ok, ol, az)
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
	Fn4423(m, jF+47791, t, jF+2220)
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
	j7 = m.G17
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	j9 = m.Env.PyErr_GivenExceptionMatches(m, el, j8)
	a = m.M
	if j9 == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bI:
	em = Fn4447(m, c0)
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
	kn = m.G17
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
	c3 = Fn4447(m, c2)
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
		ks = Fn4675(m, T, l1)
		a = m.M
		e = ks
		goto ae
	}
bO:
	kt = Fn4676(m, T, l1)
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
	kv = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[5])))
	kw = m.Env.PyDict_SetItem(m, d, kv, l4)
	a = m.M
	if kw < e3 {
		b4 = e3
		goto f
	}
	e4 = 0
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[6])))
	kz = m.Env.PyDict_SetItem(m, d, ky, l7)
	a = m.M
	if kz < e4 {
		b4 = e4
		goto f
	}
	e5 = 0
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[7])))
	kC = m.Env.PyDict_SetItem(m, d, kB, l5)
	a = m.M
	if kC < e5 {
		b4 = e5
		goto f
	}
	e6 = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[8])))
	kF = m.Env.PyDict_SetItem(m, d, kE, l6)
	a = m.M
	if kF < e6 {
		b4 = e6
		goto f
	}
	c6 = 0
	c = Fn4626(m, e, c6, c6)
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
	H = Fn4626(m, e, 1, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	af = 1223
	if H == c7 {
		goto E
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	kG = m.G12
	if e7 == kG {
		goto bQ
	}
	kH = m.G29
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
	kL = m.G12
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
	nO = m.G29
	if iH == nO {
		goto bX
	}
	nP = m.G12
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
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[9])))
	ah = Fn4427(m, kR)
	a = m.M
	if ah == bB {
		cU = de
		cV = bB
		goto i
	}
	kS = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[10])))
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
	kX = m.G28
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
	A = Fn4448(m, aB, ci, ch, fu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	Fn4405(m, bC)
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
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[9])))
	ai = Fn4427(m, k0)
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
	kN = m.G30
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	kP = Fn4467(m, fj, kO)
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
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[11])))
	lk = m.G24
	j = Fn4617(m, c, lj, lk)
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
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[9])))
	aj = Fn4427(m, k9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	fH = 1231
	if aj == dh {
		goto ay
	}
	la = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[10])))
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
	lf = m.G28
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
	lg = Fn4448(m, aC, cl, cj, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn4405(m, lh)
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
	fA = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[12])))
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
	Fn4405(m, ic)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	Fn4405(m, at)
	a = m.M
	Fn4405(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	Fn4405(m, ib)
	a = m.M
	Fn4405(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	Fn4572(m, bX, b+84, b+80, b+76)
	a = m.M
	Fn4424(m, bX, b+88, b+92, b+96)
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
	ns = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ns
	dJ = 0
	nt = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[14])))
	bY = m.Env.PyObject_VectorcallMethod(m, nt, b+48, int32(-2147483645), dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bY
	Fn4405(m, l7)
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
	Fn4425(m, bX, nI, nJ, nK)
	a = m.M
	nL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn4405(m, nL)
	a = m.M
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aO
	nM = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn4405(m, nM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aO
	nN = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn4405(m, nN)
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
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[9])))
	ak = Fn4427(m, lo)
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
	f0 = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[10])))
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
	lw = m.G28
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
	D = Fn4448(m, aD, cn, co, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	Fn4405(m, bG)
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
	lz = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[9])))
	lA = m.G5
	al = Fn4427(m, lz)
	a = m.M
	if al == bH {
		dP = lA
		dQ = bH
		goto P
	}
	lB = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[15])))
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
	lH = m.G28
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
	am = Fn4448(m, aE, cq, cp, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	Fn4405(m, bI)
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
	gn = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[16])))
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
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[15])))
	an = Fn4427(m, lP)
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
	gs = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[17])))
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
	lX = m.G28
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
	lY = Fn4448(m, aF, cu, cv, gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = lY
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Fn4405(m, lZ)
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
	l9 = m.G23
	if X == l9 {
		goto aR
	}
	ma = m.G24
	if X == ma {
		goto aR
	}
	mb = m.G5
	if X != mb {
		goto cA
	}
aR:
	mc = m.G23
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
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[18])))
	ao = Fn4427(m, mf)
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
	gI = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[19])))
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
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	mo = m.G68
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	a2 = Fn4448(m, mp, b+48|4, -2147483645, cx)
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
	Fn4477(m, a2, cy, cy, cy)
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
	ms = m.G23
	if j == ms {
		goto aW
	}
	mt = m.G24
	if j == mt {
		goto aW
	}
	mu = m.G5
	if j != mu {
		goto cL
	}
aW:
	mv = m.G23
	gU = base.B2i32(j == mv)
cM:
	if gU == 0 {
		goto cN
	}
	gV = 0
	mx = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[21])))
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
	mB = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[9])))
	mC = m.G5
	du = 1244
	ap = Fn4427(m, mB)
	a = m.M
	if ap == cz {
		aP = du
		aQ = mC
		aR = cz
		goto c
	}
	mD = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[22])))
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
	mJ = m.G28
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
	aI = Fn4448(m, aH, cB, cA, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	Fn4405(m, bL)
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
	mP = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mP
	dy = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[14])))
	bM = m.Env.PyObject_VectorcallMethod(m, mQ, b+48, int32(-2147483645), dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	Fn4405(m, l7)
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
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[9])))
	aq = Fn4427(m, mS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aq
	hg = 1247
	if aq == 0 {
		goto aI
	}
	mT = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[24])))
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
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[25])))
	hm = 0
	cC = m.Env.PyObject_VectorcallMethod(m, mY, b+48, int32(-2147483646), hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cC
	Fn4405(m, Y)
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
	mZ = m.G23
	if l4 == mZ {
		goto a4
	}
	m0 = m.G24
	if l4 == m0 {
		goto a4
	}
	m1 = m.G5
	if l4 != m1 {
		goto c0
	}
a4:
	m2 = m.G23
	ht = base.B2i32(l4 == m2)
c1:
	if ht != 0 {
		goto c2
	}
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[9])))
	ar = Fn4427(m, m4)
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
	hu = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[26])))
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
	na = m.G28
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
	bP = Fn4448(m, aJ, cE, cD, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bP
	Fn4405(m, bO)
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
	nd = m.G28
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
	E = Fn4448(m, aK, cF, cG, bQ)
	a = m.M
	Fn4405(m, bS)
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
	ng = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ng
	hT = 0
	nh = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[14])))
	bT = m.Env.PyObject_VectorcallMethod(m, nh, b+48, int32(-2147483645), hT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	Fn4405(m, l7)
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
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[9])))
	as = Fn4427(m, nj)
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
	hX = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[26])))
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
	np = m.G28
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
	bW = Fn4448(m, aL, cH, cI, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bW
	Fn4405(m, bV)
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
	Fn4425(m, bX, nC, nD, nE)
	a = m.M
	nF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	nG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	nH = *(*int32)(unsafe.Add(a, uint32(b)+96))
	Fn4468(m, bX, nF, nG, nH)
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
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[9])))
	au = Fn4427(m, nv)
	a = m.M
	if au == dK {
		cL = dK
		cM = dL
		goto M
	}
	nw = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[26])))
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
	nB = m.G28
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
	b0 = Fn4448(m, aM, cJ, cK, iq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b0
	Fn4405(m, bZ)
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
	n0 = Fn4637(m)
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
	i3 = 21592
du:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i2 + i3
	n1 = m.G35
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, i2+44210, b+32)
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
	nS = m.G35
	nT = *(*int32)(unsafe.Add(a, uint32(nS)))
	nU = m.Env.PyErr_Format(m, nT, nR+102482, b)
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
	iQ = 21592
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iP + iQ
	nV = m.G35
	nW = *(*int32)(unsafe.Add(a, uint32(nV)))
	nX = m.Env.PyErr_Format(m, nW, iP+44210, b+16)
	a = m.M
	bd = 0
	be = af
	bf = d2
	goto d
dy:
	iQ = 102944
	goto dz
ds:
	i4 = 0
	n4 = m.T0[d9].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	n5 = Fn4636(m, n4, 2)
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
	i3 = 102944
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
	Fn4423(m, ec+47791, 1215, ec+2220)
	a = m.M
	Fn4424(m, cb, b+100, b+108, b+104)
	a = m.M
	ed = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[27])))
	oc = m.G5
	if ed == oc {
		goto dB
	}
	ji = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	od = *(*int32)(unsafe.Add(a, uint32(ji)+84))
	oe = m.G11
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
	oh = m.G35
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	b6 = Fn4448(m, oi, b+52, -2147483647, jj)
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
	Fn4477(m, b6, jm, jm, oj)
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
func Fn5992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, at, b, G, l, H, t, I, u, J, v, K, w, au, av, x int32
	var L, y, N, z, O, n, aw, ax, ay, A, az, aA, P, Q, B, C int32
	var aB, D, E, e, f, aC, aD, aE, aF, R, c, S, d, i, g, T int32
	var aG, aH, aI, o, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int32
	var h, ag, ah, ai, aj, ak, al, j, p, aJ, aK, aL, q, am, an, r int32
	var ao, ap, s, aq, ar, as, k int32
	var aM, aN int64
	_, _ = ay, aL
	F = 0
	at = m.G0
	b = at - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	G = m.G1
	aM = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	if l3 == F {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto b
	}
	if l == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto s
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto t
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 89091
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	aw = m.G15
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, n+102398, b)
	a = m.M
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if s == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto h
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	as = m.G1
	Fn5790(m, as+88961, 347, as+1713)
	a = m.M
	k = 0
d:
	m.G0 = b + 96
	return k
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if q == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto c
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 89091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 21592
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, p+102398, b+32)
	a = m.M
	goto b
v:
	j = f + 2
	goto a
w:
	j = f + 3
	goto a
x:
	j = l2 + C
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = S + 1
y:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = m.Env.PyList_New(m, int32(1))
	a = m.M
	if g == 0 {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 1
A:
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(aG))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	aH = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	o = m.Env.PyObject_VectorcallMethod(m, aI, b+64, int32(-2147483645), int32(0))
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if o == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Y {
		goto o
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Z
	if Z != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	aa = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ab {
		h = aa
		goto p
	}
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab + 1
	h = ac
p:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i == 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ai {
		goto i
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aj
	if aj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	if d == 0 {
		k = h
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		k = h
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		k = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = h
	goto d
r:
	P = 3
	Q = l2 & P
	if Q == P {
		E = l2
		goto B
	}
	B = b + 80 + l2<<2
	C = 0
C:
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	if aB == 0 {
		goto x
	}
	D = C + 1
	if Q^D != 3 {
		B = B + 4
		C = D
		goto C
	}
	E = l2 + D
B:
	if uint32(l2) < 3 {
		goto e
	}
	e = b + 80 + E<<2
	f = E
D:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if aC == 0 {
		j = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aD != 0 {
		goto E
	}
	j = f + 1
	goto a
s:
	A = 0
	az = m.G1
	aA = Fn5908(m, l3, H, b+64, A, b+80, l2, l, az+89091, A)
	a = m.M
	if aA < A {
		goto b
	}
	goto r
j:
	if l2 != 3 {
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < L {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = L + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < N {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < O {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = O + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	goto e
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < K {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = K + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	w = 0
	au = m.G1
	av = Fn5908(m, l3, H, b+64, w, b+80, l2, l, au+89091, w)
	a = m.M
	if av < w {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto r
l:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	goto k
t:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	goto l
E:
	aE = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if aF == 0 {
		goto w
	}
	R = f + 4
	if R != 3 {
		e = e + 16
		f = R
		goto D
	}
	goto e
f:
	af = m.G1
	Fn5790(m, af+88961, 348, af+1713)
	a = m.M
	h = 0
	goto p
z:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
}
func Fn8043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d0, kt, b, c, bQ, ku, kv, d1, kw, kx, ky, d2, kz, cx, kA, a3 int32
	var d3, d4, kB, kC, kD, d5, d6, cy, kE, kF, d7, d8, d9, ea, kG, kH int32
	var eb, ec, ed, ee, cz, kI, kJ, ef, kK, kL, Q, kM, kN, cA, cB, eg int32
	var eh, ei, ej, a4, aS, ek, el, kO, kP, em, en, eo, ep, eq, R, er int32
	var kQ, bR, kR, es, kS, et, kT, kU, S, eu, kV, kW, ev, kX, kY, kZ int32
	var aT, cC, ew, ex, k0, k1, k2, k3, k4, n, ey, ez, eA, eB, eC, k5 int32
	var k6, eD, eE, bS, eF, k7, eG, cD, eH, eI, a5, k8, k9, la, lb, cE int32
	var eJ, eK, eL, lc, ld, le, bT, eM, cF, eN, eO, cG, eP, a6, a7, eQ int32
	var eR, z, eS, eT, lf, cH, W, a8, eU, lg, lh, eV, eW, eX, eY, eZ int32
	var a9, ba, li, lj, I, lk, e0, cI, ll, e1, lm, ln, x, e2, lo, lp int32
	var lq, e3, e4, e5, cJ, lr, bU, cK, e6, X, ls, lt, cL, cM, e7, e8 int32
	var e9, fa, bV, aU, fb, fc, lu, ak, fd, fe, ff, fg, fh, fi, fj, fk int32
	var cN, fl, fm, fn, al, cO, lv, fo, lw, lx, ly, lz, lA, lB, lC, lD int32
	var lE, lF, lG, lH, bb, aV, lI, lJ, aW, fp, fq, lK, fr, lL, lM, lN int32
	var fs, ft, aX, lO, lP, fu, fv, am, lQ, fw, lR, lS, lT, fx, fy, cP int32
	var fz, lU, T, J, cQ, fA, fB, lV, lW, lX, cR, fC, lY, lZ, l3, l4 int32
	var fD, cS, l5, fE, l6, l7, an, fF, l8, l9, ma, fG, fH, mb, mc, cT int32
	var cU, fI, fJ, fK, fL, fM, cV, bc, fN, bd, fO, fP, fQ, fR, fS, fT int32
	var fU, fV, cW, fW, fX, md, me, cX, fY, mf, K, U, fZ, f0, mg, mh int32
	var mi, f1, f2, mj, mk, ml, f3, mm, mn, mo, mp, mq, mr, cY, cZ, f4 int32
	var f5, f6, f7, f8, c0, f9, be, bf, ga, gb, gc, gd, ge, gf, gg, gh int32
	var c1, gi, gj, bg, gk, ms, mt, gl, gm, bW, mu, gn, gp, c2, c3, c4 int32
	var bX, d, L, bY, gq, bh, E, mv, mw, gr, mx, c5, gs, c6, gt, c7 int32
	var gu, c8, gv, o, c9, gw, my, mz, gx, gy, bZ, gz, mA, gA, da, gB int32
	var gC, mB, mC, mD, gD, bi, mE, mF, mG, mH, db, gE, gF, gG, mI, mJ int32
	var mK, b0, gH, dc, gI, gJ, dd, gK, bj, bk, gL, gM, A, gN, gO, mL int32
	var de, ao, bl, gP, mM, mN, gQ, gR, gS, gT, gU, bm, bn, b1, gV, gW int32
	var b2, gX, gY, df, gZ, mO, y, bo, B, g0, g1, g2, mP, mQ, mR, dg int32
	var g3, mS, Y, mT, mU, bp, bq, g4, g5, dh, di, g6, g7, Z, ap, b3 int32
	var b4, mV, mW, aY, g8, g9, ha, hb, mX, mY, mZ, hc, hd, he, m0, m1 int32
	var m2, m3, m4, m5, br, bs, hf, hg, dj, dk, hh, hi, aa, aq, b5, b6 int32
	var bt, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, b7, hu, hv, dl int32
	var hw, hx, aZ, hy, m6, m7, m8, dm, bu, hz, hA, hB, hC, hD, hE, b8 int32
	var hF, hG, dn, hH, hI, hJ, m9, na, hK, V, hL, do, hM, nb, nc, N int32
	var nd, hN, dp, ne, hO, nf, ng, F, hP, hQ, hR, nh, hS, hT, b9, dq int32
	var hU, ar, hV, hW, ni, nj, bv, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var ca, h6, h7, nk, nl, bw, nm, nn, no, np, h8, h9, ia, nq, ib, dr int32
	var nr, ic, ns, nt, v, ds, nu, id, ie, nv, nw, nx, ny, nz, nA, nB int32
	var nC, nD, nE, nF, cb, ig, nG, dt, cc, ih, O, ii, nH, nI, nJ, ij int32
	var bx, ik, il, im, nK, nL, by, in, io, cd, bz, ip, iq, du, dv, nM int32
	var ir, a0, nN, is, it, iu, dw, iv, iw, dx, ix, nO, C, G, iy, dy int32
	var iz, nP, nQ, nR, iA, nS, nT, nU, nV, iB, nW, nX, nY, nZ, n0, n1 int32
	var bA, bB, iC, iD, dz, dA, iE, iF, ab, ce, as, cf, bC, iG, iH, iI int32
	var iJ, iK, iL, iM, iN, iO, iP, iQ, cg, iR, iS, dB, iT, iU, iV, dC int32
	var iW, n2, D, ch, H, iX, iY, iZ, n3, n4, n5, i0, i1, n6, n7, n8 int32
	var i2, n9, oa, ob, oc, od, oe, bD, bE, i3, i4, dD, dE, i5, i6, ci int32
	var ac, at, cj, bF, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ck int32
	var ji, jj, dF, jk, jl, jm, jn, dG, jo, of, u, cl, w, dH, cm, jp int32
	var og, oh, oi, au, dI, oj, jq, ok, ol, om, on, oo, op, oq, or, os int32
	var ot, ou, ov, bG, ad, ow, jr, ox, js, a1, jt, ju, a2, jv, jw, jx int32
	var jy, oy, oz, oA, jz, jA, jB, oB, oC, oD, oE, oF, oG, dJ, dK, jC int32
	var jD, jE, jF, jG, jH, bH, dL, bI, jI, jJ, jK, jL, jM, jN, jO, jP int32
	var dM, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, oH, j0, j1, oI, oJ int32
	var oK, av, aw, ax, ay, cn, j2, j3, j4, j5, oL, dN, dO, dP, dQ, dR int32
	var dS, j6, j7, j8, j9, dT, oM, ka, kb, oN, oO, oP, co, cp, cq, kc int32
	var cr, cs, ct, cu, cv, kd, bJ, bK, bL, bM, bN, az, bO, ke, kf, dU int32
	var dV, dW, dX, dY, dZ, aA, aB, aC, aD, aE, aF, kg, kh, p, q, r int32
	var s, t, aG, aH, aI, aJ, aK, ki, kj, e, f, g, h, aL, aM, aN int32
	var aO, aP, aQ, aR, kk, kl, ae, af, ag, ah, ai, aj, km, kn, ko, kp int32
	var i, k, j, l, oQ, kq, bP, cw, P, oR, kr, ks int32
	_, _, _, _, _, _ = lb, le, mH, mK, oK, oP
	d0 = 0
	kt = m.G0
	b = kt - 128
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d0
	bQ = b + 100
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ku {
	case 0:
		goto bw
	case 1:
		goto bx
	case 2:
		goto by
	case 3:
		goto bz
	case 4:
		goto bA
	case 5:
		goto bB
	case 6:
		goto bC
	case 7:
		goto bD
	case 8:
		goto bE
	default:
		kr = b
		ks = d0
	}
bF:
	m.G0 = kr + 128
	return ks
d:
	oR = *(*int32)(unsafe.Add(a, uint32(P)+124))
	kr = P
	ks = oR
	goto bF
m:
	*(*int32)(unsafe.Add(a, uint32(bP)+56)) = -1
	Fn7754(m, bP)
	a = m.M
	P = cw
	goto d
b:
	oQ = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if oQ == 0 {
		bP = i
		cw = j
		goto m
	}
	Fn7981(m, 0)
	a = m.M
	kq = m.G1
	Fn7741(m, kq+20434, l, kq+1683)
	a = m.M
	bP = i
	cw = j
	goto m
g:
	if ah == 0 {
		goto u
	}
	km = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < km {
		goto u
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kn
	if kn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
u:
	if aj == 0 {
		i = ae
		k = af
		j = ag
		l = ai
		goto b
	}
	ko = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ko {
		i = ae
		k = af
		j = ag
		l = ai
		goto b
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kp
	if kp != 0 {
		i = ae
		k = af
		j = ag
		l = ai
		goto b
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	i = ae
	k = af
	j = ag
	l = ai
	goto b
h:
	kk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < kk {
		ae = aL
		af = aM
		ag = aN
		ah = aO
		ai = aP
		aj = aR
		goto g
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kl
	if kl != 0 {
		ae = aL
		af = aM
		ag = aN
		ah = aO
		ai = aP
		aj = aR
		goto g
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ae = aL
	af = aM
	ag = aN
	ah = aO
	ai = aP
	aj = aR
	goto g
a:
	if g == 0 {
		ae = l0
		af = l1
		ag = b
		ah = e
		ai = f
		aj = h
		goto g
	}
	aL = l0
	aM = l1
	aN = b
	aO = e
	aP = f
	aQ = g
	aR = h
	goto h
i:
	ki = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ki {
		e = aG
		f = aH
		g = aJ
		h = aK
		goto a
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kj
	if kj != 0 {
		e = aG
		f = aH
		g = aJ
		h = aK
		goto a
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	e = aG
	f = aH
	g = aJ
	h = aK
	goto a
c:
	if r == 0 {
		e = p
		f = q
		g = s
		h = t
		goto a
	}
	aG = p
	aH = q
	aI = r
	aJ = s
	aK = t
	goto i
j:
	kg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < kg {
		p = aA
		q = aB
		r = aC
		s = aD
		t = aF
		goto c
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = kh
	if kh != 0 {
		p = aA
		q = aB
		r = aC
		s = aD
		t = aF
		goto c
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	p = aA
	q = aB
	r = aC
	s = aD
	t = aF
	goto c
V:
	if dY == 0 {
		p = dU
		q = dV
		r = dW
		s = dX
		t = dZ
		goto c
	}
	aA = dU
	aB = dV
	aC = dW
	aD = dX
	aE = dY
	aF = dZ
	goto j
k:
	ke = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ke {
		goto W
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = kf
	if kf != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
W:
	dU = bO
	dV = bK
	dW = bL
	dX = bM
	dY = bJ
	dZ = bN
	goto V
n:
	kd = 0
	bJ = cr
	bK = cs
	bL = ct
	bM = cu
	bN = kd
	az = cv
	bO = kd
	goto k
o:
	kc = 0
	cr = co
	cs = cp
	ct = kc
	cu = kc
	cv = cq
	goto n
X:
	j7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < j7 {
		goto Y
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j8
	if j8 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	j9 = 508
	dT = 0
	oM = Fn7958(m)
	a = m.M
	if oM == dT {
		goto bG
	}
	e = dT
	f = j9
	g = W
	h = 0
	goto a
v:
	dU = dQ
	dV = 514
	dW = dR
	dX = dS
	dY = T
	dZ = 0
	goto V
w:
	dQ = J
	dR = dP
	dS = 0
	goto v
x:
	dO = 0
	bJ = dN
	bK = 516
	bL = dO
	bM = dO
	bN = dO
	az = U
	bO = K
	goto k
e:
	j4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < j5 {
		bP = l0
		cw = b
		goto m
	}
	oL = m.G5
	*(*int32)(unsafe.Add(a, uint32(oL))) = j5 + 1
	bP = l0
	cw = b
	goto m
Z:
	j3 = 0
	e = j3
	f = j2
	g = d
	h = j3
	goto a
f:
	cn = 0
	if ay == cn {
		p = cn
		q = av
		r = aw
		s = d
		t = ax
		goto c
	}
	bJ = cn
	bK = av
	bL = aw
	bM = d
	bN = ax
	az = ay
	bO = cn
	goto k
aa:
	jY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jY {
		goto ab
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jZ
	if jZ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ab:
	oH = Fn7958(m)
	a = m.M
	if oH != 0 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jX
	j0 = m.G1
	if ao != 0 {
		goto bI
	}
	j1 = 21592
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j0 + j1
	oI = m.G35
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_Format(m, oJ, j0+44210, b+32)
	a = m.M
bH:
	av = 518
	aw = 0
	ax = 0
	ay = ao
	goto f
ac:
	jW = 0
	aG = jW
	aH = jT
	aI = jU
	aJ = jV
	aK = jW
	goto i
ad:
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
	goto e
p:
	gq = l2
	bh = bX
	E = bY
q:
	switch bh {
	case 0:
		goto bK
	case 1:
		goto bL
	case 2:
		goto bM
	default:
	}
	nl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gq
	Fn7703(m, nl)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nm = m.G23
	if bw == nm {
		goto ae
	}
	nn = m.G24
	if bw == nn {
		goto ae
	}
	no = m.G5
	if bw != no {
		goto bN
	}
ae:
	np = m.G23
	ia = base.B2i32(bw == np)
bO:
	if ia != 0 {
		goto bP
	}
	nq = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[31])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+44))
	nr = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(nr)+72))
	if ic == 0 {
		goto bQ
	}
	ns = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, dr, ib)
	a = m.M
	v = ns
bR:
	if v != 0 {
		goto bS
	}
	j2 = 524
	goto Z
y:
	bX = 0
	d = c2
	L = c3
	bY = c4
	goto p
bT:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gk = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ms = m.G12
	if gk == ms {
		goto bU
	}
	mt = m.G29
	if gk != mt {
		goto bV
	}
bU:
	gl = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gl {
		gm = 0
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gl + 1
	gm = 0
bW:
	c2 = bg
	c3 = gm
	c4 = 0
	goto y
bX:
	fZ = 0
	f0 = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[32])))
	mh = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[33])))
	mi = m.Env.PyDict_SetItem(m, U, mg, mh)
	a = m.M
	if mi < fZ {
		dN = fZ
		goto x
	}
	f1 = 0
	f2 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[34])))
	mk = *(*int32)(unsafe.Add(a, uint32(f2)+uint32(_consts[35])))
	ml = m.Env.PyDict_SetItem(m, U, mj, mk)
	a = m.M
	if ml < f1 {
		dN = f1
		goto x
	}
	f3 = 0
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[36])))
	mo = m.G24
	mp = m.Env.PyDict_SetItem(m, U, mn, mo)
	a = m.M
	if mp < f3 {
		dN = f3
		goto x
	}
	mq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	mr = m.G28
	if mq == mr {
		goto bY
	}
	f8 = b + 100
	c0 = 0
	f9 = -2147483647
	be = K
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	bf = Fn7732(m, be, f8, f9)
	a = m.M
	Fn7703(m, c0)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ga {
		goto af
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gb
	if gb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
af:
	gc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gc {
		goto ag
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gd
	if gd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ag:
	ge = 516
	if bf == 0 {
		i = l0
		k = l1
		j = b
		l = ge
		goto b
	}
	gf = Fn7980(m, l0, bf, b+124)
	a = m.M
	gg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gg {
		goto ah
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gh
	if gh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ah:
	if gf == 1 {
		goto b0
	}
	if gf != 0 {
		i = l0
		k = l1
		j = b
		l = ge
		goto b
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gi = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < gi {
		goto e
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = gj
	if gj == 0 {
		jS = c1
		goto ad
	}
	goto e
b1:
	Fn7765(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = b
	goto d
ai:
	md = *(*int32)(unsafe.Add(a, uint32(c)+24))
	me = m.G5
	if md != me {
		goto bT
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fY {
		K = cX
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fY + 1
	mf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	K = mf
b2:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U != 0 {
		goto bX
	}
	ae = l0
	af = l1
	ag = b
	ah = K
	ai = 516
	aj = 0
	goto g
z:
	kM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	kN = m.G28
	if kM == kN {
		goto b3
	}
	a4 = Q
	aS = 0
	ek = b + 100
	el = -2147483647
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aS
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kP
	em = Fn7732(m, a4, ek, el)
	a = m.M
	if aS == 0 {
		goto A
	}
	en = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < en {
		goto A
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eo
	if eo != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
A:
	ep = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ep {
		goto aj
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eq
	if eq != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aj:
	if em != 0 {
		goto b5
	}
	i = l0
	k = l1
	j = b
	l = 507
	goto b
ak:
	kK = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kL = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bX = 2
	d = ef
	L = kK
	bY = kL
	goto p
al:
	bX = 3
	d = d9
	L = kH
	bY = kG
	goto p
b6:
	bX = 1
	d = d6
	L = kE
	bY = kF
	goto p
bE:
	if l2 != 0 {
		goto e
	}
	i = l0
	k = l1
	j = b
	l = 528
	goto b
bD:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cz
	if l2 == cz {
		goto b7
	}
	kI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	c2 = ee
	c3 = kI
	c4 = kJ
	goto y
bC:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ed
	if l2 != 0 {
		ef = ec
		goto ak
	}
	e = ed
	f = 526
	g = ec
	h = 0
	goto a
bB:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ea
	if l2 != 0 {
		goto b8
	}
	e = ea
	f = 522
	g = d9
	h = 0
	goto a
bA:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d8
	if l2 != 0 {
		ef = d7
		goto ak
	}
	e = d8
	f = 520
	g = d7
	h = 0
	goto a
bz:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cy
	if l2 == cy {
		goto b9
	}
	kE = *(*int32)(unsafe.Add(a, uint32(c)+64))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	goto b6
by:
	if l2 != 0 {
		goto e
	}
	i = l0
	k = l1
	j = b
	l = 516
	goto b
bx:
	if l2 != 0 {
		goto ai
	}
	i = l0
	k = l1
	j = b
	l = 514
	goto b
bw:
	kv = m.G5
	if l2 == kv {
		goto ca
	}
	d1 = 499
	if l2 == 0 {
		i = l0
		k = l1
		j = b
		l = d1
		goto b
	}
	kw = m.G1
	kx = m.G15
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	m.Env.PyErr_SetString(m, ky, kw+56199)
	a = m.M
	i = l0
	k = l1
	j = b
	l = d1
	goto b
ca:
	d2 = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[38])))
	cx = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[39])))
	kA = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, kz, cx, kA)
	a = m.M
	if a3 == 0 {
		goto cb
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < d3 {
		Q = a3
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = d3 + 1
	Q = a3
	goto z
cb:
	d4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d4 == 0 {
		goto am
	}
	kB = m.G17
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	kD = m.Env.PyErr_GivenExceptionMatches(m, d4, kC)
	a = m.M
	if kD != 0 {
		goto cc
	}
	i = l0
	k = l1
	j = b
	l = 507
	goto b
am:
	d5 = Fn7748(m, cx)
	a = m.M
	if d5 != 0 {
		Q = d5
		goto z
	}
	i = l0
	k = l1
	j = b
	l = 507
	goto b
cc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto am
b9:
	e = cy
	f = 519
	g = d6
	h = 0
	goto a
b8:
	kG = *(*int32)(unsafe.Add(a, uint32(c)+60))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < eb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = eb + 1
	goto al
b7:
	e = cz
	f = 527
	g = ee
	h = 0
	goto a
b3:
	cA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eg {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eg + 1
cd:
	eh = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eh {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eh + 1
ce:
	ei = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ei {
		goto an
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ej
	if ej != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
an:
	a4 = cA
	aS = cB
	ek = b + 96
	el = 2
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = em
	R = *(*int32)(unsafe.Add(a, uint32(c)+44))
	er = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < er {
		bR = R
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = er + 1
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bR = kQ
cf:
	kR = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[40])))
	kS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	et = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if et == 0 {
		goto cg
	}
	kT = m.T0[et].(func(*base.Module, int32, int32) int32)(m, bR, es)
	a = m.M
	S = kT
ch:
	if S != 0 {
		goto ci
	}
	jT = 509
	jU = R
	jV = 0
	goto ac
cg:
	kU = m.Env.PyObject_GetAttr(m, bR, es)
	a = m.M
	S = kU
	goto ch
ci:
	eu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	kV = m.G9
	kW = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[41])))
	if eu == kV {
		goto cj
	}
	kX = m.G33
	if eu != kX {
		goto ck
	}
cj:
	kY = Fn7979(m, S, ev)
	a = m.M
	aT = kY
cl:
	if aT != 0 {
		goto cm
	}
	cC = 0
	aA = cC
	aB = 509
	aC = R
	aD = cC
	aE = S
	aF = cC
	goto j
ck:
	kZ = m.Env.PyObject_GetItem(m, S, ev)
	a = m.M
	aT = kZ
	goto cl
cm:
	ew = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ew {
		goto ao
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ex
	if ex != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ao:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	k3 = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	n = m.Env.PyObject_VectorcallMethod(m, k4, b+96, int32(-2147483643), int32(0))
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ey {
		goto ap
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ez
	if ez != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ap:
	eA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eA {
		goto aq
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = eB
	if eB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aq:
	if n == 0 {
		i = l0
		k = l1
		j = b
		l = 508
		goto b
	}
	eC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k5 = m.G29
	if eC == k5 {
		goto cn
	}
	k6 = m.G12
	if eC != k6 {
		goto co
	}
	eD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eD != 2 {
		a5 = eD
		goto ar
	}
	eE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < eF {
		eG = eE
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = eF + 1
	k7 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eG = k7
cp:
	cD = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eH = *(*int32)(unsafe.Add(a, uint32(cD)))
	if eH <= 1073741823 {
		eO = eH
		cG = cD
		eP = bS
		goto as
	}
	a6 = cD
	a7 = bS
at:
	eQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eQ {
		a9 = a6
		ba = a7
		goto r
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eR
	if eR == 0 {
		eX = a6
		eY = a7
		eZ = n
		goto au
	}
	a9 = a6
	ba = a7
r:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[43])))
	I = Fn7734(m, lj)
	a = m.M
	if I != 0 {
		goto cq
	}
	i = l0
	k = l1
	j = b
	l = 511
	goto b
au:
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
	a9 = eX
	ba = eY
	goto r
cr:
	eS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eS {
		goto av
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eT
	if eT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
av:
	lf = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(lf)+112))
	W = m.T0[cH].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if W != 0 {
		goto cs
	}
	j6 = 0
	goto X
aw:
	co = 0
	cp = 508
	cq = n
	goto o
co:
	z = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if z != 0 {
		goto cr
	}
	goto aw
as:
	*(*int32)(unsafe.Add(a, uint32(cG))) = eO + 1
	a6 = cG
	a7 = eP
	goto at
ct:
	bT = *(*int32)(unsafe.Add(a, uint32(n)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < eM {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = eM + 1
cu:
	cF = *(*int32)(unsafe.Add(a, uint32(n)+20))
	eN = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741824 <= eN {
		a6 = cF
		a7 = bT
		goto at
	}
	eO = eN
	cG = cF
	eP = bT
	goto as
ar:
	if a5 < 3 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	k8 = m.G1
	k9 = m.G35
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	lb = m.Env.PyErr_Format(m, la, k8+102482, b+48)
	a = m.M
	goto aw
cn:
	eI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if eI == 2 {
		goto ct
	}
	a5 = eI
	goto ar
cv:
	cE = 0
	eJ = 508
	if a5 < cE {
		co = cE
		cp = eJ
		cq = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	eK = m.G1
	if a5 == 1 {
		goto cw
	}
	eL = 21592
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eK + eL
	lc = m.G35
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_Format(m, ld, eK+44210, b+64)
	a = m.M
	co = cE
	cp = eJ
	cq = n
	goto o
cw:
	eL = 102944
	goto cx
cs:
	a8 = m.T0[cH].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if a8 == 0 {
		j6 = 1
		goto X
	}
	eU = 0
	lg = m.T0[cH].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	lh = Fn7969(m, lg)
	a = m.M
	if !(eU <= lh) {
		aA = 0
		aB = 508
		aC = a8
		aD = W
		aE = z
		aF = eU
		goto j
	}
	eV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < eV {
		a9 = a8
		ba = W
		goto r
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = eW
	if eW != 0 {
		a9 = a8
		ba = W
		goto r
	}
	eX = a8
	eY = W
	eZ = z
	goto au
cq:
	lk = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[44])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ll = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(ll)+72))
	if e1 == 0 {
		goto cy
	}
	lm = m.T0[e1].(func(*base.Module, int32, int32) int32)(m, cI, e0)
	a = m.M
	x = lm
cz:
	if x != 0 {
		goto cA
	}
	e2 = 0
	aL = l0
	aM = l1
	aN = b
	aO = e2
	aP = 511
	aQ = I
	aR = e2
	goto h
cy:
	ln = m.Env.PyObject_GetAttr(m, cI, e0)
	a = m.M
	x = ln
	goto cz
cA:
	lo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	lp = m.G12
	if lo != lp {
		goto ax
	}
	lq = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, x)
	a = m.M
	if lq == 0 {
		goto ax
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if e3 <= 1073741823 {
		goto cB
	}
	X = x
B:
	ls = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lt = m.G28
	if ls == lt {
		goto cC
	}
	bV = 0
	aU = I
	fb = -2147483648
	fc = b + 100
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	lu = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[45])))
	if ak == 0 {
		fl = X
		fm = bV
		fn = aU
		goto cE
	}
	fd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fd {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = fd + 1
cF:
	fe = m.Env.PyObject_Vectorcall(m, aU, fc, fb, ak)
	a = m.M
	Fn7703(m, bV)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ff {
		goto ay
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fg
	if fg != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ay:
	fh = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fh {
		goto az
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fi
	if fi != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
az:
	fj = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fj {
		goto aA
	}
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fk
	if fk != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aA:
	if fe != 0 {
		goto cG
	}
	cN = 0
	fl = cN
	fm = cN
	fn = cN
cE:
	p = fl
	q = 511
	r = fm
	s = fn
	t = 0
	goto c
aB:
	if 1073741823 < cK {
		X = bU
		goto B
	}
	e6 = cK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = e6
	if e6 != 0 {
		X = bU
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	X = bU
	goto B
ax:
	e5 = m.Env.PySequence_List(m, x)
	a = m.M
	if e5 != 0 {
		goto cH
	}
	cJ = 0
	aA = cJ
	aB = 511
	aC = cJ
	aD = I
	aE = x
	aF = cJ
	goto j
cB:
	e4 = e3 + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = e4
	bU = x
	cK = e4
	goto aB
cH:
	lr = *(*int32)(unsafe.Add(a, uint32(x)))
	bU = e5
	cK = lr
	goto aB
cC:
	cL = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < e7 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = e7 + 1
cI:
	e8 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < e8 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = e8 + 1
cJ:
	e9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e9 {
		goto aC
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = fa
	if fa != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aC:
	bV = cM
	aU = cL
	fb = 1
	fc = b + 96
	goto cD
cG:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fe
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(al)+4))
	lv = m.G11
	if cO != lv {
		goto cK
	}
	fo = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fo {
		aV = al
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fo + 1
	lw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = lw
C:
	if bb != 0 {
		aV = bb
		goto aD
	}
	i = l0
	k = l1
	j = b
	l = 512
	goto b
aD:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[46])))
	aW = m.Env.PyUnicode_Concat(m, lJ, aV)
	a = m.M
	if aW != 0 {
		goto cL
	}
	co = 0
	cp = 512
	cq = aV
	goto o
cK:
	lx = m.G25
	if cO == lx {
		ly = m.G25
		lz = *(*int32)(unsafe.Add(a, uint32(ly)+44))
		lA = m.T0[lz].(func(*base.Module, int32) int32)(m, al)
		a = m.M
		bb = lA
		goto C
	}
	lB = m.G22
	if cO == lB {
		lC = m.G22
		lD = *(*int32)(unsafe.Add(a, uint32(lC)+44))
		lE = m.T0[lD].(func(*base.Module, int32) int32)(m, al)
		a = m.M
		bb = lE
		goto C
	}
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[47])))
	lH = m.Env.PyObject_Format(m, al, lG)
	a = m.M
	bb = lH
	goto C
cL:
	fp = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fp {
		goto aE
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fq
	if fq != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aE:
	lK = m.G1
	fr = 0
	lL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lM = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[41])))
	lN = m.Env.PyObject_SetItem(m, lL, lM, aW)
	a = m.M
	if !(fr <= lN) {
		aL = l0
		aM = l1
		aN = b
		aO = 0
		aP = 512
		aQ = aW
		aR = fr
		goto h
	}
	fs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fs {
		goto aF
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ft
	if ft != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aF:
	aX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	lO = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	lP = m.G11
	if lO != lP {
		goto cM
	}
	fu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fu {
		am = aX
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fu + 1
	am = aX
aG:
	lQ = m.G1
	fw = 0
	lR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lS = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[48])))
	lT = m.Env.PyObject_SetItem(m, lR, lS, am)
	a = m.M
	if fw <= lT {
		goto cN
	}
	aL = l0
	aM = l1
	aN = b
	aO = 0
	aP = 513
	aQ = am
	aR = fw
	goto h
cM:
	fv = m.Env.PyObject_Str(m, aX)
	a = m.M
	if fv != 0 {
		am = fv
		goto aG
	}
	i = l0
	k = l1
	j = b
	l = 513
	goto b
cN:
	fx = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fx {
		goto aH
	}
	fy = fx + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = fy
	if fy != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+48))
	fz = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fz {
		T = cP
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fz + 1
	lU = *(*int32)(unsafe.Add(a, uint32(c)+48))
	T = lU
cO:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		cQ = 0
		dQ = cQ
		dR = cQ
		dS = cQ
		goto v
	}
	fA = 0
	fB = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[32])))
	lW = *(*int32)(unsafe.Add(a, uint32(fB)+uint32(_consts[49])))
	lX = m.Env.PyDict_SetItem(m, J, lV, lW)
	a = m.M
	if lX < fA {
		dP = fA
		goto w
	}
	cR = 0
	fC = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[50])))
	lZ = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[51])))
	l3 = m.Env.PyDict_SetItem(m, J, lY, lZ)
	a = m.M
	if l3 < cR {
		dP = cR
		goto w
	}
	l4 = m.G1
	fD = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[52])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	l5 = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	fE = *(*int32)(unsafe.Add(a, uint32(l5)+72))
	if fE == 0 {
		goto cP
	}
	l6 = m.T0[fE].(func(*base.Module, int32, int32) int32)(m, cS, fD)
	a = m.M
	an = l6
cQ:
	if an == 0 {
		dP = cR
		goto w
	}
	fF = 0
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[40])))
	ma = m.Env.PyDict_SetItem(m, J, l9, an)
	a = m.M
	if fF <= ma {
		goto cR
	}
	dQ = J
	dR = an
	dS = fF
	goto v
cP:
	l7 = m.Env.PyObject_GetAttr(m, cS, fD)
	a = m.M
	an = l7
	goto cQ
cR:
	fG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fG {
		goto aI
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fH
	if fH != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aI:
	mb = *(*int32)(unsafe.Add(a, uint32(T)+4))
	mc = m.G28
	if mb == mc {
		goto cS
	}
	fM = b + 100
	cV = 0
	bc = T
	fN = -2147483647
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	bd = Fn7732(m, bc, fM, fN)
	a = m.M
	Fn7703(m, cV)
	a = m.M
	fO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fO {
		goto aJ
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fP
	if fP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aJ:
	fQ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fQ {
		goto aK
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = fR
	if fR != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aK:
	fS = 514
	if bd == 0 {
		i = l0
		k = l1
		j = b
		l = fS
		goto b
	}
	fT = Fn7980(m, l0, bd, b+124)
	a = m.M
	fU = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fU {
		goto aL
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fV
	if fV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aL:
	if fT == 1 {
		goto b1
	}
	if fT != 0 {
		i = l0
		k = l1
		j = b
		l = fS
		goto b
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	fW = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fW {
		goto aM
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = fX
	if fX != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto ai
cS:
	cT = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	fI = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < fI {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = fI + 1
cU:
	fJ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fJ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fJ + 1
cV:
	fK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fK {
		goto aN
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fL
	if fL != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aN:
	fM = b + 96
	cV = cU
	bc = cT
	fN = 2
	goto cT
bY:
	cY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	f4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < f4 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = f4 + 1
cW:
	f5 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < f5 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = f5 + 1
cX:
	f6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < f6 {
		goto aO
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = f7
	if f7 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aO:
	f8 = b + 96
	c0 = cZ
	f9 = 2
	be = cY
	goto bZ
b0:
	Fn7765(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = b
	goto d
bV:
	bW = m.Env.PyObject_GetIter(m, bg)
	a = m.M
	if bW == 0 {
		i = l0
		k = l1
		j = b
		l = 518
		goto b
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	gn = *(*int32)(unsafe.Add(a, uint32(mu)+112))
	if gn != 0 {
		c2 = bW
		c3 = gn
		c4 = -1
		goto y
	}
	gp = 0
	aL = l0
	aM = l1
	aN = b
	aO = gp
	aP = 518
	aQ = bW
	aR = gp
	goto h
cY:
	bh = 0
	goto q
s:
	jm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jm {
		goto aP
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jn
	if jn != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aP:
	dG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	jo = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < jo {
		u = dG
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = jo + 1
	of = *(*int32)(unsafe.Add(a, uint32(c)+48))
	u = of
cZ:
	cl = 530
	w = m.Env.PyDict_New(m)
	a = m.M
	if w != 0 {
		goto c0
	}
	dH = 0
	p = dH
	q = cl
	r = u
	s = dH
	t = dH
	goto c
c1:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
c2:
	dC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	iW = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < iW {
		D = dC
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = iW + 1
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	D = n2
c3:
	ch = 527
	H = m.Env.PyDict_New(m)
	a = m.M
	if H != 0 {
		goto c4
	}
	iX = 0
	p = iX
	q = ch
	r = D
	s = d
	t = iX
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bh = 2
	goto q
aQ:
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
	goto l
bM:
	hJ = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	na = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hK = Fn8031(m, m9, na)
	a = m.M
	if hJ <= hK {
		goto c5
	}
	e = hJ
	f = 521
	g = d
	h = 0
	goto a
bL:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hy = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hy {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hy + 1
c6:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = m6
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	dm = 0
	bu = m.Env.PyObject_VectorcallMethod(m, m8, b+96, int32(-2147483646), dm)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < hz {
		goto aR
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = hA
	if hA != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aR:
	hB = 520
	if bu != 0 {
		goto c7
	}
	e = dm
	f = hB
	g = d
	h = 0
	goto a
bK:
	if L != 0 {
		goto c8
	}
	mv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mw = m.G12
	gr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if mv != mw {
		goto c9
	}
	if gr <= E {
		goto s
	}
	mx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(mx+E<<2)))
	gs = *(*int32)(unsafe.Add(a, uint32(c5)))
	if gs < 1073741824 {
		c7 = c5
		gu = gs
		goto aS
	}
	c8 = c5
aT:
	o = c8
	c9 = E + 1
da:
	gw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	my = m.G29
	if gw == my {
		goto db
	}
	mz = m.G12
	if gw != mz {
		goto dc
	}
	gx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gx != 2 {
		bi = gx
		goto aU
	}
	gy = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gz {
		gA = gy
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gz + 1
	mA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gA = mA
dd:
	da = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(da)))
	if gB <= 1073741823 {
		gJ = gB
		dd = da
		gK = bZ
		goto aV
	}
	bj = da
	bk = bZ
aW:
	gL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gL {
		bm = bj
		bn = bk
		goto t
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gM
	if gM == 0 {
		gS = o
		gT = bj
		gU = bk
		goto aX
	}
	bm = bj
	bn = bk
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bn
	if b1 == 0 {
		goto D
	}
	gV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < gV {
		goto D
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = gW
	if gW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
D:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bm
	if b2 == 0 {
		goto E
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < gX {
		goto E
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = gY
	if gY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
E:
	df = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < gZ {
		y = df
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = gZ + 1
	mO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	y = mO
de:
	bo = 519
	B = m.Env.PyDict_New(m)
	a = m.M
	if B != 0 {
		goto df
	}
	g0 = 0
	av = bo
	aw = g0
	ax = g0
	ay = y
	goto f
aX:
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
	bm = gT
	bn = gU
	goto t
dg:
	gN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gN {
		goto aY
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gO
	if gO != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aY:
	mL = *(*int32)(unsafe.Add(a, uint32(A)+4))
	de = *(*int32)(unsafe.Add(a, uint32(mL)+112))
	ao = m.T0[de].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ao != 0 {
		goto dh
	}
	jX = 0
	goto aa
aZ:
	e = o
	f = 518
	g = d
	h = 0
	goto a
dc:
	A = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if A != 0 {
		goto dg
	}
	goto aZ
aV:
	*(*int32)(unsafe.Add(a, uint32(dd))) = gJ + 1
	bj = dd
	bk = gK
	goto aW
di:
	b0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	gH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gH {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = gH + 1
dj:
	dc = *(*int32)(unsafe.Add(a, uint32(o)+20))
	gI = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741824 <= gI {
		bj = dc
		bk = b0
		goto aW
	}
	gJ = gI
	dd = dc
	gK = b0
	goto aV
aU:
	if bi < 3 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	mE = m.G1
	mF = m.G35
	mG = *(*int32)(unsafe.Add(a, uint32(mF)))
	mH = m.Env.PyErr_Format(m, mG, mE+102482, b)
	a = m.M
	goto aZ
db:
	gD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if gD == 2 {
		goto di
	}
	bi = gD
	goto aU
dl:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto s
	}
	mB = m.G30
	mC = *(*int32)(unsafe.Add(a, uint32(mB)))
	mD = Fn7778(m, gC, mC)
	a = m.M
	if mD != 0 {
		goto c1
	}
	j2 = 518
	goto Z
c8:
	gv = m.T0[L].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if gv == 0 {
		goto dl
	}
	o = gv
	c9 = E
	goto da
aS:
	*(*int32)(unsafe.Add(a, uint32(c7))) = gu + 1
	c8 = c7
	goto aT
c9:
	if gr <= E {
		goto s
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d+E<<2+16)))
	gt = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < gt {
		c8 = c6
		goto aT
	}
	c7 = c6
	gu = gt
	goto aS
dk:
	db = 0
	gE = 518
	if bi < db {
		e = o
		f = gE
		g = d
		h = db
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bi
	gF = m.G1
	if bi == 1 {
		goto dm
	}
	gG = 21592
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = gF + gG
	mI = m.G35
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)))
	mK = m.Env.PyErr_Format(m, mJ, gF+44210, b+16)
	a = m.M
	e = o
	f = gE
	g = d
	h = db
	goto a
dm:
	gG = 102944
	goto dn
dh:
	bl = m.T0[de].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if bl == 0 {
		jX = 1
		goto aa
	}
	gP = 0
	mM = m.T0[de].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	mN = Fn7969(m, mM)
	a = m.M
	if !(gP <= mN) {
		bJ = bl
		bK = 518
		bL = A
		bM = d
		bN = 0
		az = ao
		bO = gP
		goto k
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gQ {
		bm = bl
		bn = ao
		goto t
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gR
	if gR != 0 {
		bm = bl
		bn = ao
		goto t
	}
	gS = A
	gT = bl
	gU = ao
	goto aX
df:
	g1 = 0
	g2 = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[32])))
	mQ = *(*int32)(unsafe.Add(a, uint32(g2)+uint32(_consts[33])))
	mR = m.Env.PyDict_SetItem(m, B, mP, mQ)
	a = m.M
	if mR < g1 {
		av = bo
		aw = B
		ax = g1
		ay = y
		goto f
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < g3 {
		Y = dg
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = g3 + 1
	mS = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Y = mS
do:
	mT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	mU = m.G28
	if mT == mU {
		goto dp
	}
	Z = 0
	ap = Y
	b3 = -2147483646
	b4 = bQ
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	mV = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mW
	aY = Fn7732(m, ap, b4, b3)
	a = m.M
	if Z == 0 {
		goto G
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g8 {
		goto G
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g9
	if g9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
G:
	ha = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ha {
		goto a0
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hb
	if hb != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
a0:
	if aY != 0 {
		goto dq
	}
	av = bo
	aw = B
	ax = 0
	ay = y
	goto f
dp:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < g4 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = g4 + 1
dr:
	g5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < g5 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = g5 + 1
ds:
	dh = 3
	di = b + 96
	g6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g6 {
		Z = bq
		ap = bp
		b3 = dh
		b4 = di
		goto F
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g7
	if g7 != 0 {
		Z = bq
		ap = bp
		b3 = dh
		b4 = di
		goto F
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	Z = bq
	ap = bp
	b3 = dh
	b4 = di
	goto F
dq:
	mX = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[34])))
	mZ = m.Env.PyDict_SetItem(m, B, mY, aY)
	a = m.M
	if mZ < 0 {
		av = bo
		aw = B
		ax = aY
		ay = y
		goto f
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < hc {
		goto a1
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = hd
	if hd != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
a1:
	he = 0
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[36])))
	m2 = m.G23
	m3 = m.Env.PyDict_SetItem(m, B, m1, m2)
	a = m.M
	if m3 < he {
		av = bo
		aw = B
		ax = he
		ay = y
		goto f
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	m5 = m.G28
	if m4 == m5 {
		goto dt
	}
	aa = 0
	aq = y
	b5 = -2147483647
	b6 = bQ
H:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	bt = Fn7732(m, aq, b6, b5)
	a = m.M
	if aa == 0 {
		goto I
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hj {
		goto I
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hk
	if hk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	hl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hl {
		goto a2
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hm
	if hm != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
a2:
	hn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < hn {
		goto a3
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = ho
	if ho != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a3:
	hp = 519
	hq = 0
	if bt != 0 {
		goto du
	}
	e = hq
	f = hp
	g = d
	h = 0
	goto a
dt:
	br = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hf {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = hf + 1
dv:
	hg = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hg {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hg + 1
dw:
	dj = 2
	dk = b + 96
	hh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hh {
		aa = bs
		aq = br
		b5 = dj
		b6 = dk
		goto H
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hi
	if hi != 0 {
		aa = bs
		aq = br
		b5 = dj
		b6 = dk
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	aa = bs
	aq = br
	b5 = dj
	b6 = dk
	goto H
du:
	hr = Fn7980(m, l0, bt, b+124)
	a = m.M
	hs = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hs {
		goto a4
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ht
	if ht != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a4:
	if hr == 1 {
		goto dx
	}
	if hr != 0 {
		e = hq
		f = hp
		g = d
		h = 0
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hw = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hw {
		goto a5
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = hx
	if hx != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bh = 1
	E = c9
	goto q
dx:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c9
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b7 == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < hu {
		goto J
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = hv
	if hv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	P = b
	goto d
c7:
	hC = Fn7980(m, l0, bu, b+124)
	a = m.M
	hD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hD {
		goto a6
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hE
	if hE != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
a6:
	if hC == 1 {
		goto dy
	}
	if hC != 0 {
		e = dm
		f = hB
		g = d
		h = 0
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	hH = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hH {
		goto l
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = hI
	if hI != 0 {
		goto l
	}
	iV = dn
	goto aQ
dy:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if b8 == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hF {
		goto K
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hG
	if hG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	P = b
	goto d
c5:
	if hK == 0 {
		goto c2
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hL {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hL + 1
dz:
	do = 522
	hM = 0
	nb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	N = Fn8030(m, nb, nc)
	a = m.M
	if N == 0 {
		cr = hM
		cs = do
		ct = 0
		cu = d
		cv = V
		goto n
	}
	nd = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[54])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ne = *(*int32)(unsafe.Add(a, uint32(dp)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(ne)+72))
	if hO == 0 {
		goto dA
	}
	nf = m.T0[hO].(func(*base.Module, int32, int32) int32)(m, dp, hN)
	a = m.M
	F = nf
dB:
	if F == 0 {
		cr = hM
		cs = do
		ct = N
		cu = d
		cv = V
		goto n
	}
	hP = 0
	hQ = Fn8031(m, N, F)
	a = m.M
	if hP <= hQ {
		goto dC
	}
	bJ = F
	bK = do
	bL = N
	bM = d
	bN = 0
	az = V
	bO = hP
	goto k
dA:
	ng = m.Env.PyObject_GetAttr(m, dp, hN)
	a = m.M
	F = ng
	goto dB
dC:
	if hQ == 0 {
		goto dD
	}
	hR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hR {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = hR + 1
dE:
	nh = *(*int32)(unsafe.Add(a, uint32(F)))
	b9 = N
	dq = nh
dF:
	if 1073741823 < dq {
		ar = b9
		goto L
	}
	hU = dq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hU
	if hU != 0 {
		ar = b9
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	ar = b9
L:
	hV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hV {
		goto a7
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hW
	if hW != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ar
	ni = m.G1
	nj = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	bv = m.Env.PyObject_VectorcallMethod(m, nj, b+96, int32(-2147483646), int32(0))
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hX {
		goto a8
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hY
	if hY != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a8:
	hZ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hZ {
		goto a9
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = h0
	if h0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a9:
	h1 = 522
	h2 = 0
	if bv != 0 {
		goto dG
	}
	e = h2
	f = h1
	g = d
	h = 0
	goto a
dD:
	hS = *(*int32)(unsafe.Add(a, uint32(F)))
	if !(hS <= 1073741823) {
		ar = F
		goto L
	}
	hT = hS + 1
	*(*int32)(unsafe.Add(a, uint32(F))) = hT
	b9 = F
	dq = hT
	goto dF
dG:
	h3 = Fn7980(m, l0, bv, b+124)
	a = m.M
	h4 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < h4 {
		goto ba
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = h5
	if h5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ba:
	if h3 == 1 {
		goto dH
	}
	if h3 != 0 {
		e = h2
		f = h1
		g = d
		h = 0
		goto a
	}
	nk = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gq = nk
	bh = 3
	goto q
dH:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ca == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < h6 {
		goto M
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = h7
	if h7 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	P = b
	goto d
bP:
	du = 525
	dv = 0
	nM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ir = m.Env.PyObject_Size(m, nM)
	a = m.M
	if ir != -1 {
		goto dI
	}
	e = 0
	f = du
	g = d
	h = dv
	goto a
bQ:
	nt = m.Env.PyObject_GetAttr(m, dr, ib)
	a = m.M
	v = nt
	goto bR
dJ:
	e = h8
	f = 523
	g = d
	h = 0
	goto a
bN:
	h8 = 0
	h9 = m.Env.PyObject_IsTrue(m, bw)
	a = m.M
	if h9 < h8 {
		goto dJ
	}
	ia = h9
	goto bO
bS:
	ds = *(*int32)(unsafe.Add(a, uint32(v)+4))
	nu = m.G11
	if ds != nu {
		goto dK
	}
	id = *(*int32)(unsafe.Add(a, uint32(v)))
	if id <= 1073741823 {
		goto dL
	}
	O = v
N:
	ii = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = nH
	nI = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = nI
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	nJ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(O)+16))
	bx = Fn8008(m, b+96, 3, nJ+39, ij<<25>>31+int32(uint32(ij)>>2)&7)
	a = m.M
	if bx != 0 {
		goto dM
	}
	jT = 524
	jU = O
	jV = d
	goto ac
bb:
	if 1073741823 < dt {
		O = cc
		goto N
	}
	ih = dt + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ih
	if ih != 0 {
		O = cc
		goto N
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	O = cc
	goto N
dK:
	nv = m.G25
	if ds != nv {
		goto dN
	}
	nw = m.G25
	nx = *(*int32)(unsafe.Add(a, uint32(nw)+44))
	ny = m.T0[nx].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	cb = ny
bc:
	if cb != 0 {
		goto dO
	}
	ig = 0
	cr = ig
	cs = 524
	ct = ig
	cu = d
	cv = v
	goto n
dL:
	ie = id + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = ie
	dt = ie
	cc = v
	goto bb
dN:
	nz = m.G22
	if ds == nz {
		nA = m.G22
		nB = *(*int32)(unsafe.Add(a, uint32(nA)+44))
		nC = m.T0[nB].(func(*base.Module, int32) int32)(m, v)
		a = m.M
		cb = nC
		goto bc
	}
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[47])))
	nF = m.Env.PyObject_Format(m, v, nE)
	a = m.M
	cb = nF
	goto bc
dO:
	nG = *(*int32)(unsafe.Add(a, uint32(v)))
	dt = nG
	cc = cb
	goto bb
dM:
	ik = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ik {
		goto bd
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = il
	if il != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bd:
	im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = im
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bx
	nK = m.G6
	nL = *(*int32)(unsafe.Add(a, uint32(nK)))
	by = Fn7732(m, nL, b+92, -2147483647)
	a = m.M
	in = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < in {
		goto be
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = io
	if io != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
be:
	cd = 524
	if by == 0 {
		e = im
		f = cd
		g = d
		h = 0
		goto a
	}
	bz = 0
	Fn7777(m, by, bz, bz)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(by)))
	if !(ip <= 1073741823) {
		e = bz
		f = cd
		g = d
		h = 0
		goto a
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = iq
	if iq != 0 {
		e = bz
		f = cd
		g = d
		h = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	e = bz
	f = cd
	g = d
	h = 0
	goto a
dI:
	a0 = m.Env.PyLong_FromSsize_t(m, ir)
	a = m.M
	if a0 == 0 {
		e = 0
		f = du
		g = d
		h = dv
		goto a
	}
	nN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	is = Fn8032(m, nN, a0, 1)
	a = m.M
	if is == 0 {
		e = a0
		f = du
		g = d
		h = dv
		goto a
	}
	it = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < it {
		goto bf
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = iu
	if iu != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bf:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = is
	iv = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < iv {
		goto bg
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = iw
	if iw != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
bg:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ix = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ix {
		C = dx
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = ix + 1
	nO = *(*int32)(unsafe.Add(a, uint32(c)+48))
	C = nO
dP:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		e = 0
		f = 526
		g = d
		h = C
		goto a
	}
	iy = 0
	dy = 526
	iz = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[32])))
	nQ = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[33])))
	nR = m.Env.PyDict_SetItem(m, G, nP, nQ)
	a = m.M
	if nR < iy {
		aG = iy
		aH = dy
		aI = G
		aJ = d
		aK = C
		goto i
	}
	iA = 0
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[34])))
	nU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	nV = m.Env.PyDict_SetItem(m, G, nT, nU)
	a = m.M
	if nV < iA {
		aG = iA
		aH = dy
		aI = G
		aJ = d
		aK = C
		goto i
	}
	iB = 0
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[36])))
	nY = m.G23
	nZ = m.Env.PyDict_SetItem(m, G, nX, nY)
	a = m.M
	if nZ < iB {
		aG = iB
		aH = dy
		aI = G
		aJ = d
		aK = C
		goto i
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	n1 = m.G28
	if n0 == n1 {
		goto dQ
	}
	ab = 0
	ce = -2147483647
	as = C
	cf = bQ
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	bC = Fn7732(m, as, cf, ce)
	a = m.M
	if ab == 0 {
		goto P
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iG {
		goto P
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iH
	if iH != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	iI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < iI {
		goto bh
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = iJ
	if iJ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bh:
	iK = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < iK {
		goto bi
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = iL
	if iL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bi:
	iM = 526
	iN = 0
	if bC != 0 {
		goto dR
	}
	e = iN
	f = iM
	g = d
	h = 0
	goto a
dQ:
	bA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iC {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iC + 1
dS:
	iD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iD {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iD + 1
dT:
	dz = 2
	dA = b + 96
	iE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iE {
		ab = bB
		ce = dz
		as = bA
		cf = dA
		goto O
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iF
	if iF != 0 {
		ab = bB
		ce = dz
		as = bA
		cf = dA
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	ab = bB
	ce = dz
	as = bA
	cf = dA
	goto O
dR:
	iO = Fn7980(m, l0, bC, b+124)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iP {
		goto bj
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = iQ
	if iQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bj:
	if iO == 1 {
		goto dU
	}
	if iO != 0 {
		e = iN
		f = iM
		g = d
		h = 0
		goto a
	}
	dB = *(*int32)(unsafe.Add(a, uint32(b)+124))
	iT = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < iT {
		goto l
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = iU
	if iU != 0 {
		goto l
	}
	iV = dB
	goto aQ
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cg == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	iR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iR {
		goto Q
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iS
	if iS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	P = b
	goto d
c4:
	iY = 0
	iZ = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[32])))
	n4 = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[33])))
	n5 = m.Env.PyDict_SetItem(m, H, n3, n4)
	a = m.M
	if n5 < iY {
		p = H
		q = ch
		r = D
		s = d
		t = iY
		goto c
	}
	i0 = 0
	i1 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[34])))
	n7 = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[58])))
	n8 = m.Env.PyDict_SetItem(m, H, n6, n7)
	a = m.M
	if n8 < i0 {
		p = H
		q = ch
		r = D
		s = d
		t = i0
		goto c
	}
	i2 = 0
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[36])))
	ob = m.G23
	oc = m.Env.PyDict_SetItem(m, H, oa, ob)
	a = m.M
	if oc < i2 {
		p = H
		q = ch
		r = D
		s = d
		t = i2
		goto c
	}
	od = *(*int32)(unsafe.Add(a, uint32(D)+4))
	oe = m.G28
	if od == oe {
		goto dV
	}
	ci = -2147483647
	ac = 0
	at = D
	cj = bQ
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	bF = Fn7732(m, at, cj, ci)
	a = m.M
	if ac == 0 {
		goto S
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < i7 {
		goto S
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = i8
	if i8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
S:
	i9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < i9 {
		goto bk
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ja
	if ja != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bk:
	jb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < jb {
		goto bl
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jc
	if jc != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bl:
	jd = 527
	je = 0
	if bF != 0 {
		goto dW
	}
	e = je
	f = jd
	g = d
	h = 0
	goto a
dV:
	bD = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(D)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < i3 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = i3 + 1
dX:
	i4 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i4 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = i4 + 1
dY:
	dD = 2
	dE = b + 96
	i5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < i5 {
		ci = dD
		ac = bE
		at = bD
		cj = dE
		goto R
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = i6
	if i6 != 0 {
		ci = dD
		ac = bE
		at = bD
		cj = dE
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	ci = dD
	ac = bE
	at = bD
	cj = dE
	goto R
dW:
	jf = Fn7980(m, l0, bF, b+124)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jg {
		goto bm
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = jh
	if jh != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
bm:
	if jf == 1 {
		goto dZ
	}
	if jf != 0 {
		e = je
		f = jd
		g = d
		h = 0
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jk = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < jk {
		goto bn
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = jl
	if jl != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto cY
dZ:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ck == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ji {
		goto T
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jj
	if jj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	P = b
	goto d
c0:
	cm = 0
	jp = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[32])))
	oh = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[33])))
	oi = m.Env.PyDict_SetItem(m, w, og, oh)
	a = m.M
	if !(cm <= oi) {
		p = w
		q = cl
		r = u
		s = cm
		t = 0
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(au)+4))
	oj = m.G11
	if dI != oj {
		goto d0
	}
	jq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jq {
		ad = au
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = jq + 1
	ok = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bG = ok
U:
	if bG != 0 {
		ad = bG
		goto bo
	}
	p = w
	q = 531
	r = u
	s = cm
	t = 0
	goto c
bo:
	ow = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = jr
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ox = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	js = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	a1 = Fn8008(m, b+96, 3, ox+4, js<<25>>31+int32(uint32(js)>>2)&7)
	a = m.M
	if a1 != 0 {
		goto d1
	}
	p = w
	q = 531
	r = u
	s = cm
	t = ad
	goto c
d0:
	ol = m.G25
	if dI == ol {
		om = m.G25
		on = *(*int32)(unsafe.Add(a, uint32(om)+44))
		oo = m.T0[on].(func(*base.Module, int32) int32)(m, au)
		a = m.M
		bG = oo
		goto U
	}
	op = m.G22
	if dI == op {
		oq = m.G22
		or = *(*int32)(unsafe.Add(a, uint32(oq)+44))
		os = m.T0[or].(func(*base.Module, int32) int32)(m, au)
		a = m.M
		bG = os
		goto U
	}
	ot = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[47])))
	ov = m.Env.PyObject_Format(m, au, ou)
	a = m.M
	bG = ov
	goto U
d1:
	jt = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jt {
		goto bp
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ju
	if ju != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bp:
	a2 = m.Env.PyUnicode_AsLatin1String(m, a1)
	a = m.M
	if a2 == 0 {
		jv = 0
		aA = w
		aB = 531
		aC = u
		aD = jv
		aE = a1
		aF = jv
		goto j
	}
	jw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jw {
		goto bq
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jx
	if jx != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bq:
	jy = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[34])))
	oA = m.Env.PyDict_SetItem(m, w, oz, a2)
	a = m.M
	if oA < jy {
		p = w
		q = cl
		r = u
		s = jy
		t = a2
		goto c
	}
	jz = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jz {
		goto br
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = jA
	if jA != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
br:
	jB = 0
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[36])))
	oD = m.G24
	oE = m.Env.PyDict_SetItem(m, w, oC, oD)
	a = m.M
	if !(jB <= oE) {
		p = w
		q = cl
		r = u
		s = 0
		t = jB
		goto c
	}
	oF = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oG = m.G28
	if oF == oG {
		goto d2
	}
	jG = -2147483647
	jH = b + 92
	bH = u
	dL = 0
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	bI = Fn7732(m, bH, jH, jG)
	a = m.M
	Fn7703(m, dL)
	a = m.M
	jI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jI {
		goto bs
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jJ
	if jJ != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
bs:
	jK = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jK {
		goto bt
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = jL
	if jL != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bt:
	jM = 528
	if bI == 0 {
		i = l0
		k = l1
		j = b
		l = jM
		goto b
	}
	jN = Fn7980(m, l0, bI, b+124)
	a = m.M
	jO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jO {
		goto bu
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jP
	if jP != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bu:
	if jN == 1 {
		goto d4
	}
	if jN != 0 {
		i = l0
		k = l1
		j = b
		l = jM
		goto b
	}
	dM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	jQ = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < jQ {
		goto e
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = jR
	if jR != 0 {
		goto e
	}
	jS = dM
	goto ad
d2:
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	jC = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < jC {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = jC + 1
d5:
	jD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < jD {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = jD + 1
d6:
	jE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jE {
		goto bv
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jF
	if jF != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bv:
	jG = 2
	jH = b + 88
	bH = dJ
	dL = dK
	goto d3
d4:
	Fn7765(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	P = b
	goto d
bI:
	j1 = 102944
	goto bJ
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j6
	ka = m.G1
	if W != 0 {
		goto d7
	}
	kb = 21592
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ka + kb
	oN = m.G35
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_Format(m, oO, ka+44210, b+80)
	a = m.M
	e = dT
	f = j9
	g = W
	h = 0
	goto a
d7:
	kb = 102944
	goto d8
}
func Fn8443(m *base.Module, l0 int32) int32 {
	a := m.M
	var je, e, jf, c8, jg, jh, ji, c9, da, bG, b9, db, dc, dd, de, df int32
	var dg, ca, jj, jk, jl, jm, cb, dh, cc, di, jn, dj, cd, jo, dk, jp int32
	var dl, dm, dn, do, dp, dq, dr, ce, v, bc, ds, dt, cf, jq, jr, aF int32
	var bH, ap, js, jt, du, dv, ju, dw, dx, cg, bd, jv, jw, ch, bI, ci int32
	var cj, bJ, bK, ck, bL, cl, cm, jx, jy, dy, dz, bM, jz, bN, dA, dB int32
	var jA, dC, dD, jB, L, dE, jC, dF, jD, dG, jE, dH, jF, dI, jG, dJ int32
	var jH, dK, jI, dL, jJ, dM, jK, dN, dO, dP, cn, aG, aH, jL, jM, jN int32
	var dQ, jO, dR, jP, dS, jQ, dT, jR, dU, jS, dV, jT, dW, jU, be, bf int32
	var dX, dY, dZ, d0, d1, jV, d2, jW, jX, jY, d3, bg, d4, d5, d6, d7 int32
	var jZ, j0, co, j1, j2, j3, d8, d9, ea, eb, ec, ed, ee, j4, j5, j6 int32
	var j7, j8, cp, j9, ka, kb, kc, cq, kd, ke, ef, kf, kg, kh, ki, kj int32
	var kk, kl, km, T, kn, ko, kp, eg, aI, eh, ei, kq, kr, ks, ej, ek int32
	var cr, kt, ku, aJ, el, kv, kw, kx, em, en, cs, ky, kz, aK, eo, kA int32
	var kB, kC, ep, eq, bO, kD, kE, aL, er, kF, kG, kH, es, et, eu, kI int32
	var kJ, aq, ev, kK, ew, aM, ex, kL, kM, kN, ey, ez, eA, eB, eC, kO int32
	var kP, ar, eD, kQ, eE, aN, eF, kR, kS, kT, eG, eH, eI, eJ, ct, kU int32
	var kV, aO, eK, kW, kX, kY, eL, eM, bP, kZ, k0, aP, eN, k1, k2, k3 int32
	var eO, eP, eQ, k4, k5, as, eR, k6, eS, aQ, eT, k7, k8, k9, eU, eV int32
	var eW, eX, cu, la, lb, lc, N, eY, eZ, bQ, e0, aR, e1, ld, le, lf int32
	var e2, e3, aS, e4, lg, lh, li, e5, e6, e7, e8, e9, lj, lk, at, fa int32
	var ll, fb, aT, fc, lm, ln, lo, fd, fe, ff, fg, cv, lp, lq, w, cw int32
	var fh, fi, aU, fj, aV, fk, lr, ls, lt, fl, fm, aW, fn, lu, lv, lw int32
	var fo, fp, aX, fq, lx, ly, lz, fr, fs, ft, fu, cx, lA, lB, x, cy int32
	var fv, fw, aY, fx, aZ, fy, lC, lD, lE, fz, fA, a0, fB, lF, lG, lH int32
	var fC, fD, a1, fE, lI, lJ, lK, fF, fG, fH, fI, fJ, lL, lM, au, fK int32
	var lN, fL, a2, fM, lO, lP, lQ, fN, fO, fP, fQ, lR, lS, av, lT, lU int32
	var lV, cz, fR, a3, a4, fS, fT, fU, fV, fW, fX, lW, lX, lY, fY, fZ int32
	var lZ, l1, a5, s, f0, f1, f2, u, cA, f3, f4, cB, a6, y, f5, f6 int32
	var l2, r, f7, f8, l3, l4, f9, ga, cC, D, l5, l6, gb, gc, gd, l7 int32
	var l8, ge, cD, U, gf, gg, l9, ma, mb, gh, bh, mc, md, me, mf, O int32
	var mg, mh, bi, mi, mj, mk, gi, ml, mm, gj, gk, gl, gm, mn, mo, ad int32
	var mp, gn, gp, gq, gr, mq, mr, ms, gs, gt, gu, gv, gw, gx, gy, gz int32
	var gA, cE, mt, gB, mu, b, P, j, gC, mv, mw, mx, my, gD, mz, mA int32
	var mB, mC, gE, mD, mE, mF, mG, gF, mH, mI, mJ, mK, cF, mL, mM, mN int32
	var mO, k, gG, gH, mP, mQ, mR, gI, gJ, mS, mT, mU, gK, gL, mV, mW int32
	var mX, gM, gN, mY, mZ, m0, gO, gP, m1, m2, m3, gQ, gR, m4, m5, m6 int32
	var cG, bj, m7, m8, m9, na, Q, nb, gS, gT, gU, gV, gW, gX, nc, nd int32
	var ne, gY, nf, ng, gZ, g0, g1, g2, a7, z, g3, g4, nh, ni, nj, g5 int32
	var g6, nk, nl, nm, g7, g8, nn, no, np, cH, bk, nq, nr, ns, nt, R int32
	var nu, nv, cI, g9, bl, nw, nx, ny, ha, nz, nA, hb, hc, hd, he, bm int32
	var A, hf, hg, nB, nC, nD, hh, hi, nE, nF, nG, hj, hk, nH, nI, nJ int32
	var cJ, hl, nK, nL, nM, bn, nN, nO, nP, nQ, V, nR, bo, nS, nT, nU int32
	var hm, nV, nW, hn, ho, hp, hq, cK, W, hr, hs, nX, nY, nZ, ht, hu int32
	var n0, n1, n2, cL, bp, n3, n4, n5, n6, X, n7, bq, n8, n9, oa, hv int32
	var ob, oc, hw, hx, hy, hz, a8, B, hA, hB, od, oe, of, hC, hD, og int32
	var oh, oi, cM, hE, oj, ok, ol, br, om, on, oo, op, Y, oq, bs, or int32
	var os, ot, hF, ou, ov, hG, hH, hI, hJ, cN, Z, hK, hL, ow, ox, oy int32
	var hM, hN, oz, oA, oB, cO, bt, oC, oD, oE, oF, aa, oG, bu, oH, oI int32
	var oJ, hO, oK, oL, hP, hQ, hR, hS, ae, t, hT, hU, oM, oN, oO, hV int32
	var hW, oP, oQ, oR, hX, hY, oS, oT, oU, hZ, h0, oV, oW, oX, h1, h2 int32
	var oY, oZ, o0, cP, bv, o1, o2, o3, o4, S, o5, o6, cQ, h3, bw, o7 int32
	var o8, o9, h4, pa, pb, h5, h6, h7, h8, cR, af, h9, ia, pc, pd, pe int32
	var bx, pf, pg, ph, pi, ab, pj, by, pk, pl, pm, ib, pn, po, ic, id int32
	var ie, ig, a9, C, ih, ii, pp, pq, pr, ij, ik, ps, pt, pu, il, im int32
	var pv, pw, px, cS, bz, py, pz, pA, pB, ac, pC, bA, pD, pE, pF, in int32
	var pG, pH, io, ip, iq, ir, is, pI, pJ, it, pK, aw, pL, iu, iv, pM int32
	var pN, pO, iw, ix, iy, iz, ba, iA, iB, pP, pQ, pR, iC, iD, cT, cU int32
	var l, n, o, cV, bb, cW, bR, bS, bT, ag, ah, ai, aj, ak, iE, iF int32
	var iG, iH, ax, ay, az, aA, p, q, iI, al, am, an, ao, iJ, iK, iL int32
	var iM, iN, iO, bU, bV, bW, f, g, h, i, cX, cY, cZ, c0, c1, iP int32
	var E, F, G, H, I, J, K, iQ, iR, bX, bY, bZ, b0, b1, b2, iS int32
	var iT, bB, bC, bD, bE, bF, b3, b4, b5, b6, b7, iU, iV, aB, aC, aD int32
	var aE, iW, iX, iY, iZ, i0, i1, i2, c2, c3, i3, i4, pS, pT, pU, c4 int32
	var c5, i5, i6, i7, i8, c, d, pV, i9, pW, pX, c6, ja, b8, pY, jb int32
	var jc, pZ, p0, p1, p2, p3, p4, jd, c7 int32
	var p5, p6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = jn, mg, mh, mp, nb, nu, nR, n7, oq, oG, o5, pj, pC, pL
	je = m.G0
	e = je - 256
	m.G0 = e
	jf = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[60])))
	if c8 == 0 {
		goto aS
	}
	if c8 != l0 {
		goto aT
	}
	c7 = 0
F:
	m.G0 = e + 256
	return c7
aS:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c9 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c9 + 1
aU:
	da = m.G1
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[60]))) = l0
	bG = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[61]))) = bG
	b9 = 0
	if bG != 0 {
		goto aV
	}
	c = b9
	d = 1
a:
	pV = m.G1
	i9 = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[60])))
	if i9 == 0 {
		goto aW
	}
	pW = m.G1
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[61])))
	if c^1|base.B2i32(pX == 0) != 0 {
		b8 = i9
		goto aX
	}
	c6 = m.G1
	Fn8462(m, c6+19903, d, c6+1802)
	a = m.M
	ja = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[60])))
	if ja == 0 {
		goto h
	}
	b8 = ja
aX:
	pY = m.G1
	*(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[60]))) = 0
	jb = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jb {
		goto h
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jc
	if jc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
h:
	p3 = m.G1
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)+uint32(_consts[60])))
	if p4 != 0 {
		goto aY
	}
	jd = -1
aZ:
	c7 = jd
	goto F
aT:
	jg = m.G1
	jh = m.G6
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	m.Env.PyErr_SetString(m, ji, jg+99257)
	a = m.M
	c7 = -1
	goto F
aV:
	db = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < db {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = db + 1
a0:
	dc = m.G1
	dd = m.Env.PyImport_AddModuleRef(m, dc+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[62]))) = dd
	if dd == 0 {
		c = b9
		d = 1
		goto a
	}
	de = m.G1
	df = m.Env.PyImport_AddModuleRef(m, de+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[63]))) = df
	if df == 0 {
		c = b9
		d = 1
		goto a
	}
	dg = 0
	ca = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[60])))
	jk = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[62])))
	jl = m.Env.PyObject_SetAttrString(m, jj, ca+82552, jk)
	a = m.M
	if !(dg <= jl) {
		c = dg
		d = 1
		goto a
	}
	jm = m.G7
	cb = *(*int32)(unsafe.Add(a, uint32(jm)))
	if cb&-65536 == 51314688 {
		goto a1
	}
	dh = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(cb) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(cb)>>(uint(dh)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cc + 19908
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cc + 45249
	di = e + 48
	jn = m.Env.PyOS_snprintf(m, di, int32(200), cc+66868, e+dh)
	a = m.M
	dj = 1
	cd = 0
	jo = m.Env.PyErr_WarnEx(m, cd, di, dj)
	a = m.M
	if jo < cd {
		c = cd
		d = dj
		goto a
	}
a1:
	dk = 0
	jp = m.G1
	dl = m.Env.PyTuple_New(m, dk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[64]))) = dl
	if dl == 0 {
		c = dk
		d = 1
		goto a
	}
	dm = 0
	dn = m.G1
	do = m.Env.PyBytes_FromStringAndSize(m, dn+102944, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[65]))) = do
	if do == 0 {
		c = dm
		d = 1
		goto a
	}
	dp = 0
	dq = m.G1
	dr = m.Env.PyUnicode_FromStringAndSize(m, dq+102944, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[66]))) = dr
	if dr == 0 {
		c = dp
		d = 1
		goto a
	}
	ce = 0
	v = m.Env.PyBytes_FromStringAndSize(m, ce, int32(2859))
	a = m.M
	if v == ce {
		c = ce
		d = 1
		goto a
	}
	bc = v + 16
	ds = 0
	dt = ds
	cf = ds
a2:
	jq = m.G1
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(jq+479808+cf))))
	aF = dt
	bH = jr | 65280
	ap = cf + 1
a3:
	if bH&1 == 0 {
		goto a4
	}
	js = m.G1
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(js+479808+ap))))
	*(*uint8)(unsafe.Add(a, uint32(bc+aF))) = uint8(jt)
	du = 1
	bJ = aF + du
	bK = ap + du
a5:
	if 2859 <= uint32(bJ) {
		goto a6
	}
	if bH&512 == 0 {
		dt = bJ
		cf = bK
		goto a2
	}
	aF = bJ
	bH = int32(uint32(bH) >> 1)
	ap = bK
	goto a3
a6:
	if bK != 2129 {
		goto a7
	}
	ck = 0
	bL = ck
	cl = ck
	cm = ck
a8:
	jx = m.G1
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(jx+479040+bL))))
	dy = jy & 63
	dz = 0
	bM = m.Env.PyUnicode_DecodeUTF8(m, bc+cl, dy, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = bM
	if bM == dz {
		bN = bM
		goto G
	}
	if uint32(cm) < 38 {
		bN = bM
		goto G
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	jz = *(*int32)(unsafe.Add(a, uint32(e)+48))
	bN = jz
G:
	if bN != 0 {
		goto a9
	}
	dA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dA {
		goto H
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dB
	if dB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	c = 0
	d = 1
	goto a
a4:
	dv = ap + 2
	ju = m.G1
	dw = ju + 479808 + ap
	dx = int32(*(*int8)(unsafe.Add(a, uint32(dw))))
	cg = dx & 255
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(dw+1))))
	if dx <= -1 {
		goto ba
	}
	ch = dv
	bI = bd
	ci = cg
I:
	cj = bI + 3
	if cj == 0 {
		goto bb
	}
	base.MemoryCopy(m, bc+aF, bc+(aF-(ci+bI))+-3, cj)
bb:
	bJ = cj + aF
	bK = ch
	goto a5
ba:
	if !(base.I32_extend8_s(bd) < 0) {
		ch = dv
		bI = bd & 31
		ci = bd<<2&384 + cg
		goto I
	}
	jv = m.G1
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(jv+479808+ap+2))))
	ch = ap + 3
	bI = jw
	ci = bd<<7&16256 + cg
	goto I
J:
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = i7
	d = i8
	goto a
a7:
	pS = m.G1
	pT = m.G6
	pU = *(*int32)(unsafe.Add(a, uint32(pT)))
	m.Env.PyErr_SetString(m, pU, pS+66037)
	a = m.M
	c4 = 0
	c5 = 1
	i5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i5 {
		c = c4
		d = c5
		goto a
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i6
	if i6 != 0 {
		c = c4
		d = c5
		goto a
	}
	i7 = c4
	i8 = c5
	goto J
bc:
	jB = m.G1
	L = bc + dC
	dE = m.Env.PyBytes_FromStringAndSize(m, L, int32(186))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[67]))) = dE
	if dE == 0 {
		goto f
	}
	jC = m.G1
	dF = m.Env.PyBytes_FromStringAndSize(m, L+186, int32(81))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[68]))) = dF
	if dF == 0 {
		goto f
	}
	jD = m.G1
	dG = m.Env.PyBytes_FromStringAndSize(m, L+267, int32(126))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[69]))) = dG
	if dG == 0 {
		goto f
	}
	jE = m.G1
	dH = m.Env.PyBytes_FromStringAndSize(m, L+393, int32(45))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[70]))) = dH
	if dH == 0 {
		goto f
	}
	jF = m.G1
	dI = m.Env.PyBytes_FromStringAndSize(m, L+438, int32(51))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[71]))) = dI
	if dI == 0 {
		goto f
	}
	jG = m.G1
	dJ = m.Env.PyBytes_FromStringAndSize(m, L+489, int32(187))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[72]))) = dJ
	if dJ == 0 {
		goto f
	}
	jH = m.G1
	dK = m.Env.PyBytes_FromStringAndSize(m, L+676, int32(166))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[73]))) = dK
	if dK == 0 {
		goto f
	}
	jI = m.G1
	dL = m.Env.PyBytes_FromStringAndSize(m, L+842, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[74]))) = dL
	if dL == 0 {
		goto f
	}
	jJ = m.G1
	dM = m.Env.PyBytes_FromStringAndSize(m, L+847, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[75]))) = dM
	if dM == 0 {
		goto f
	}
	jK = m.G1
	dN = m.Env.PyBytes_FromStringAndSize(m, L+859, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[76]))) = dN
	if dN == 0 {
		goto f
	}
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dO {
		goto K
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dP
	if dP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	cn = 196
bd:
	aG = 0
	aH = 1
	jL = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(jL+934052+cn)))
	jN = m.Env.PyObject_Hash(m, jM)
	a = m.M
	if jN == -1 {
		c = aG
		d = aH
		goto a
	}
	dQ = cn + 4
	if dQ != 1004 {
		cn = dQ
		goto bd
	}
	jO = m.G1
	dR = m.Env.PyLong_FromLong(m, int32(200))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[77]))) = dR
	if dR == 0 {
		c = aG
		d = aH
		goto a
	}
	jP = m.G1
	dS = m.Env.PyLong_FromLong(m, int32(304))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[78]))) = dS
	if dS == 0 {
		c = aG
		d = aH
		goto a
	}
	jQ = m.G1
	dT = m.Env.PyLong_FromLong(m, int32(401))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[79]))) = dT
	if dT == 0 {
		c = aG
		d = aH
		goto a
	}
	jR = m.G1
	dU = m.Env.PyLong_FromLong(m, int32(404))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[80]))) = dU
	if dU == 0 {
		c = aG
		d = aH
		goto a
	}
	jS = m.G1
	dV = m.Env.PyLong_FromLong(m, int32(405))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[81]))) = dV
	if dV == 0 {
		c = aG
		d = aH
		goto a
	}
	jT = m.Env.PyErr_Occurred(m)
	a = m.M
	if jT != 0 {
		goto e
	}
	dW = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dW == 0 {
		goto m
	}
	jU = m.G1
	be = m.Env.PyUnicode_FromStringAndSize(m, jU+92420, int32(9))
	a = m.M
	if be == 0 {
		goto m
	}
	bf = m.Env.PyObject_GetItem(m, dW, be)
	a = m.M
	dX = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < dX {
		goto L
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = dY
	if dY != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
L:
	if bf == 0 {
		goto m
	}
	dZ = m.Env.PyObject_IsTrue(m, bf)
	a = m.M
	d0 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < d0 {
		goto M
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = d1
	if d1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
M:
	if dZ == -1 {
		goto m
	}
	jV = m.G1
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[82]))) = dZ
be:
	jY = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = jY
	d3 = 1
	bg = m.Env.PyTuple_Pack(m, d3, e)
	a = m.M
	if bg == 0 {
		goto bf
	}
	d4 = m.G1
	d5 = Fn8444(m, 0, d4+802512, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[83]))) = d5
	d6 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < d6 {
		co = d5
		goto bg
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = d7
	if d7 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bh:
	jZ = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[83])))
	co = j0
bg:
	if co != 0 {
		d8 = co
		goto N
	}
bf:
	j1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j1 == 0 {
		goto bi
	}
	c = 1
	d = d3
	goto a
a9:
	jA = m.G1
	*(*int32)(unsafe.Add(a, uint32(jA+934052+bL+196))) = bN
	dC = cl + dy
	dD = cm + 1
	if dD != 192 {
		bL = bL + 4
		cl = dC
		cm = dD
		goto a8
	}
	goto bc
f:
	c2 = 0
	c3 = 1
	i3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < i3 {
		c = c2
		d = c3
		goto a
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = i4
	if i4 == 0 {
		i7 = c2
		i8 = c3
		goto J
	}
	c = c2
	d = c3
	goto a
e:
	i2 = 1
	c = i2
	d = i2
	goto a
m:
	d2 = 1
	jW = m.G1
	*(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[82]))) = d2
	jX = m.Env.PyErr_Occurred(m)
	a = m.M
	if jX == 0 {
		goto be
	}
	c = 1
	d = d2
	goto a
N:
	d9 = m.G1
	ea = 0
	eb = Fn8444(m, d8, d9+802600, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[84]))) = eb
	if eb == ea {
		goto bj
	}
	ec = m.G1
	ed = 0
	ee = Fn8444(m, ed, ec+802620, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[85]))) = ee
	if ee != 0 {
		goto bk
	}
bj:
	j4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j4 != 0 {
		goto e
	}
bk:
	j5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j5 != 0 {
		goto e
	}
	j6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j6 != 0 {
		goto e
	}
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[86])))
	if j8 == 0 {
		goto bl
	}
	cp = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[60])))
	ka = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[87])))
	kb = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[88])))
	kc = m.Env.PyObject_SetAttr(m, j9, ka, kb)
	a = m.M
	if kc < 0 {
		goto e
	}
bl:
	cq = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if cq == 0 {
		goto e
	}
	kd = m.G1
	ke = m.Env.PyDict_GetItemString(m, cq, kd+19908)
	a = m.M
	if ke != 0 {
		goto bm
	}
	ef = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[60])))
	kg = m.Env.PyDict_SetItemString(m, cq, ef+19908, kf)
	a = m.M
	if kg < 0 {
		goto e
	}
bm:
	kh = Fn8445(m)
	a = m.M
	if kh < 0 {
		goto e
	}
	ki = Fn8446(m)
	a = m.M
	if ki < 0 {
		goto e
	}
	kj = Fn8447(m)
	a = m.M
	if kj < 0 {
		goto e
	}
	kk = Fn8448(m)
	a = m.M
	if kk < 0 {
		goto e
	}
	kl = Fn8449(m)
	a = m.M
	if kl < 0 {
		goto e
	}
	km = Fn8450(m)
	a = m.M
	if km < 0 {
		goto e
	}
	T = 1
	kn = Fn8451(m)
	a = m.M
	if 0 <= kn {
		goto bn
	}
	c = T
	d = 1
	goto a
bi:
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[83])))
	d8 = j3
	goto N
bn:
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[89])))
	eg = 0
	aI = Fn8452(m, kp, eg, eg)
	a = m.M
	if aI == 0 {
		c = T
		d = 3
		goto a
	}
	eh = 0
	ei = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[61])))
	kr = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[89])))
	ks = m.Env.PyDict_SetItem(m, kq, kr, aI)
	a = m.M
	if eh <= ks {
		goto bo
	}
	f = aI
	g = 3
	h = eh
	i = 0
b:
	cX = f
	cY = g
	cZ = 0
	c0 = h
	c1 = i
O:
	iP = 0
	E = cX
	F = cY
	G = iP
	H = cZ
	I = c0
	J = c1
	K = iP
g:
	iQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iQ {
		goto P
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iR
	if iR != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
P:
	if G == 0 {
		bB = F
		bC = H
		bD = I
		bE = J
		bF = K
		goto o
	}
	bX = F
	bY = G
	bZ = H
	b0 = I
	b1 = J
	b2 = K
bp:
	iS = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < iS {
		bB = bX
		bC = bZ
		bD = b0
		bE = b1
		bF = b2
		goto o
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = iT
	if iT != 0 {
		bB = bX
		bC = bZ
		bD = b0
		bE = b1
		bF = b2
		goto o
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	bB = bX
	bC = bZ
	bD = b0
	bE = b1
	bF = b2
o:
	if bF == 0 {
		aB = bB
		aC = bC
		aD = bD
		aE = bE
		goto p
	}
	b3 = bB
	b4 = bC
	b5 = bD
	b6 = bE
	b7 = bF
bq:
	iU = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < iU {
		aB = b3
		aC = b4
		aD = b5
		aE = b6
		goto p
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = iV
	if iV != 0 {
		aB = b3
		aC = b4
		aD = b5
		aE = b6
		goto p
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
	aB = b3
	aC = b4
	aD = b5
	aE = b6
p:
	if aC == 0 {
		goto q
	}
	iW = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < iW {
		goto q
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iX
	if iX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
q:
	if aE == 0 {
		goto r
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iY {
		goto r
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = iZ
	if iZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
r:
	if aD == 0 {
		c = T
		d = aB
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < i0 {
		c = T
		d = aB
		goto a
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = i1
	if i1 != 0 {
		c = T
		d = aB
		goto a
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	c = T
	d = aB
	goto a
bo:
	ej = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ej {
		goto Q
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ek
	if ek != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Q:
	cr = 0
	kt = m.G1
	ku = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[90])))
	aJ = Fn8452(m, ku, cr, cr)
	a = m.M
	if aJ == 0 {
		c = T
		d = 4
		goto a
	}
	el = m.G1
	kv = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[61])))
	kw = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[91])))
	kx = m.Env.PyDict_SetItem(m, kv, kw, aJ)
	a = m.M
	if !(0 <= kx) {
		f = aJ
		g = 4
		h = cr
		i = 0
		goto b
	}
	em = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < em {
		goto R
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = en
	if en != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
R:
	cs = 0
	ky = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[92])))
	aK = Fn8452(m, kz, cs, cs)
	a = m.M
	if aK == 0 {
		c = T
		d = 5
		goto a
	}
	eo = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[61])))
	kB = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[92])))
	kC = m.Env.PyDict_SetItem(m, kA, kB, aK)
	a = m.M
	if !(0 <= kC) {
		f = aK
		g = 5
		h = cs
		i = 0
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ep {
		goto S
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eq
	if eq != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
S:
	bO = 0
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[93])))
	aL = Fn8452(m, kE, bO, bO)
	a = m.M
	if aL == 0 {
		c = T
		d = 6
		goto a
	}
	er = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[61])))
	kG = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[93])))
	kH = m.Env.PyDict_SetItem(m, kF, kG, aL)
	a = m.M
	if !(0 <= kH) {
		f = aL
		g = 6
		h = bO
		i = 0
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < es {
		goto T
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = et
	if et != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
T:
	eu = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[95])))
	aq = Fn8452(m, kJ, e+48, 1)
	a = m.M
	if aq == 0 {
		c = 1
		d = 7
		goto a
	}
	ev = 7
	kK = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[94])))
	aM = Fn8453(m, aq, ew)
	a = m.M
	if aM == 0 {
		bU = aq
		bV = ev
		bW = bO
		goto n
	}
	ex = 0
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[61])))
	kN = m.Env.PyDict_SetItem(m, kM, ew, aM)
	a = m.M
	if kN < ex {
		al = aq
		am = ev
		an = aM
		ao = ex
		goto i
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ey {
		goto U
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ez
	if ez != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
U:
	eA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eA {
		goto V
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = eB
	if eB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
V:
	eC = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[97])))
	ar = Fn8452(m, kP, e+48, 1)
	a = m.M
	if ar != 0 {
		goto br
	}
	c = 1
	d = 8
	goto a
n:
	f = bU
	g = bV
	h = bW
	i = 0
	goto b
W:
	iO = 0
	E = iJ
	F = iK
	G = iL
	H = iO
	I = iM
	J = iN
	K = iO
	goto g
i:
	iJ = al
	iK = am
	iL = an
	iM = 0
	iN = ao
	goto W
br:
	eD = 8
	kQ = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[96])))
	aN = Fn8453(m, ar, eE)
	a = m.M
	if aN == 0 {
		p = ar
		q = eD
		goto c
	}
	eF = 0
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[61])))
	kT = m.Env.PyDict_SetItem(m, kS, eE, aN)
	a = m.M
	if kT < eF {
		al = ar
		am = eD
		an = aN
		ao = eF
		goto i
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eG {
		goto X
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eH
	if eH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
X:
	eI = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
Y:
	ct = 0
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[98])))
	aO = Fn8452(m, kV, ct, ct)
	a = m.M
	if aO != 0 {
		goto bs
	}
	c = 1
	d = 10
	goto a
c:
	iI = 0
	f = p
	g = q
	h = iI
	i = iI
	goto b
bs:
	eK = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[61])))
	kX = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[98])))
	kY = m.Env.PyDict_SetItem(m, kW, kX, aO)
	a = m.M
	if !(0 <= kY) {
		f = aO
		g = 10
		h = ct
		i = 0
		goto b
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eL {
		goto Z
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eM
	if eM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
Z:
	bP = 0
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[99])))
	aP = Fn8452(m, k0, bP, bP)
	a = m.M
	if aP == 0 {
		c = 1
		d = 11
		goto a
	}
	eN = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[61])))
	k2 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[98])))
	k3 = m.Env.PyDict_SetItem(m, k1, k2, aP)
	a = m.M
	if !(0 <= k3) {
		f = aP
		g = 11
		h = bP
		i = 0
		goto b
	}
	eO = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eO {
		goto aa
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eP
	if eP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aa:
	eQ = m.G1
	k4 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = k4
	k5 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[101])))
	as = Fn8452(m, k5, e+48, 1)
	a = m.M
	if as == 0 {
		c = 1
		d = 13
		goto a
	}
	eR = 13
	k6 = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[100])))
	aQ = Fn8453(m, as, eS)
	a = m.M
	if aQ == 0 {
		bU = as
		bV = eR
		bW = bP
		goto n
	}
	eT = 0
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[61])))
	k9 = m.Env.PyDict_SetItem(m, k8, eS, aQ)
	a = m.M
	if k9 < eT {
		al = as
		am = eR
		an = aQ
		ao = eT
		goto i
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < eU {
		goto ab
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = eV
	if eV != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ab:
	eW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eW {
		goto ac
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eX
	if eX != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ac:
	cu = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = la
	lb = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[104])))
	N = Fn8452(m, lc, e+48, 2)
	a = m.M
	if N == 0 {
		c = 1
		d = 14
		goto a
	}
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[103])))
	bQ = 14
	e0 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[102])))
	aR = Fn8453(m, N, e0)
	a = m.M
	if aR == 0 {
		p = N
		q = bQ
		goto c
	}
	e1 = 0
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[61])))
	lf = m.Env.PyDict_SetItem(m, le, e0, aR)
	a = m.M
	if lf < e1 {
		ax = N
		ay = bQ
		az = aR
		aA = e1
		goto k
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e2 {
		goto ad
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e3
	if e3 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ad:
	aS = Fn8453(m, N, eZ)
	a = m.M
	if aS == 0 {
		p = N
		q = bQ
		goto c
	}
	e4 = 0
	lg = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[61])))
	li = m.Env.PyDict_SetItem(m, lh, eZ, aS)
	a = m.M
	if li < e4 {
		al = N
		am = bQ
		an = aS
		ao = e4
		goto i
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e5 {
		goto ae
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = e6
	if e6 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ae:
	e7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < e7 {
		goto af
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = e8
	if e8 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
af:
	e9 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lj
	lk = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[106])))
	at = Fn8452(m, lk, e+48, 1)
	a = m.M
	if at != 0 {
		goto bt
	}
	c = 1
	d = 15
	goto a
k:
	iJ = ax
	iK = ay
	iL = az
	iM = aA
	iN = 0
	goto W
bt:
	fa = 15
	ll = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[105])))
	aT = Fn8453(m, at, fb)
	a = m.M
	if aT == 0 {
		p = at
		q = fa
		goto c
	}
	fc = 0
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[61])))
	lo = m.Env.PyDict_SetItem(m, ln, fb, aT)
	a = m.M
	if lo < fc {
		al = at
		am = fa
		an = aT
		ao = fc
		goto i
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fd {
		goto ag
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = fe
	if fe != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ag:
	ff = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ff {
		goto ah
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fg
	if fg != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ah:
	cv = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lp
	p5 = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = p5
	lq = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[109])))
	w = Fn8452(m, lq, e+48, 3)
	a = m.M
	if w == 0 {
		c = 1
		d = 16
		goto a
	}
	cw = m.G1
	fh = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[110])))
	fi = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[108])))
	aU = 16
	fj = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[107])))
	aV = Fn8453(m, w, fj)
	a = m.M
	if aV == 0 {
		p = w
		q = aU
		goto c
	}
	fk = 0
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[61])))
	lt = m.Env.PyDict_SetItem(m, ls, fj, aV)
	a = m.M
	if lt < fk {
		ax = w
		ay = aU
		az = aV
		aA = fk
		goto k
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fl {
		goto ai
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = fm
	if fm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ai:
	aW = Fn8453(m, w, fi)
	a = m.M
	if aW == 0 {
		p = w
		q = aU
		goto c
	}
	fn = 0
	lu = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[61])))
	lw = m.Env.PyDict_SetItem(m, lv, fi, aW)
	a = m.M
	if lw < fn {
		ax = w
		ay = aU
		az = aW
		aA = fn
		goto k
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fo {
		goto aj
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = fp
	if fp != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aj:
	aX = Fn8453(m, w, fh)
	a = m.M
	if aX == 0 {
		p = w
		q = aU
		goto c
	}
	fq = 0
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[61])))
	lz = m.Env.PyDict_SetItem(m, ly, fh, aX)
	a = m.M
	if lz < fq {
		al = w
		am = aU
		an = aX
		ao = fq
		goto i
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fr {
		goto ak
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fs
	if fs != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ak:
	ft = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ft {
		goto al
	}
	fu = ft + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = fu
	if fu != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
al:
	cx = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lA
	p6 = *(*int64)(unsafe.Add(a, uint32(cx)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(e)+52)) = p6
	lB = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[113])))
	x = Fn8452(m, lB, e+48, 3)
	a = m.M
	if x == 0 {
		c = 1
		d = 17
		goto a
	}
	cy = m.G1
	fv = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[114])))
	fw = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[112])))
	aY = 17
	fx = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[111])))
	aZ = Fn8453(m, x, fx)
	a = m.M
	if aZ == 0 {
		p = x
		q = aY
		goto c
	}
	fy = 0
	lC = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[61])))
	lE = m.Env.PyDict_SetItem(m, lD, fx, aZ)
	a = m.M
	if lE < fy {
		ax = x
		ay = aY
		az = aZ
		aA = fy
		goto k
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fz {
		goto am
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fA
	if fA != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
am:
	a0 = Fn8453(m, x, fw)
	a = m.M
	if a0 == 0 {
		p = x
		q = aY
		goto c
	}
	fB = 0
	lF = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[61])))
	lH = m.Env.PyDict_SetItem(m, lG, fw, a0)
	a = m.M
	if lH < fB {
		ax = x
		ay = aY
		az = a0
		aA = fB
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fC {
		goto an
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fD
	if fD != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
an:
	a1 = Fn8453(m, x, fv)
	a = m.M
	if a1 == 0 {
		p = x
		q = aY
		goto c
	}
	fE = 0
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[61])))
	lK = m.Env.PyDict_SetItem(m, lJ, fv, a1)
	a = m.M
	if lK < fE {
		al = x
		am = aY
		an = a1
		ao = fE
		goto i
	}
	fF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fF {
		goto ao
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fG
	if fG != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
ao:
	fH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fH {
		goto ap
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fI
	if fI != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ap:
	fJ = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lL
	lM = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[116])))
	au = Fn8452(m, lM, e+48, 1)
	a = m.M
	if au == 0 {
		c = 1
		d = 18
		goto a
	}
	fK = 18
	lN = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[115])))
	a2 = Fn8453(m, au, fL)
	a = m.M
	if a2 == 0 {
		p = au
		q = fK
		goto c
	}
	fM = 0
	lO = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[61])))
	lQ = m.Env.PyDict_SetItem(m, lP, fL, a2)
	a = m.M
	if lQ < fM {
		al = au
		am = fK
		an = a2
		ao = fM
		goto i
	}
	fN = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fN {
		goto aq
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fO
	if fO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aq:
	fP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fP {
		goto ar
	}
	fQ = fP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fQ
	if fQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ar:
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[96])))
	av = Fn8454(m, lS)
	a = m.M
	if av == 0 {
		c = 1
		d = 20
		goto a
	}
	lT = m.G11
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = lT
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = lV
	cz = 0
	fR = 20
	a3 = m.Env.PyTuple_FromArray(m, e+48, int32(2))
	a = m.M
	if a3 == cz {
		bU = av
		bV = fR
		bW = cz
		goto n
	}
	a4 = Fn8455(m, av, a3)
	a = m.M
	if a4 == 0 {
		ax = av
		ay = fR
		az = a3
		aA = cz
		goto k
	}
	fS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fS {
		goto as
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fT
	if fT != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
as:
	fU = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < fU {
		goto at
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = fV
	if fV != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
at:
	fW = 0
	fX = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[61])))
	lX = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[118])))
	lY = m.Env.PyDict_SetItem(m, lW, lX, a4)
	a = m.M
	if fW <= lY {
		goto bu
	}
	iF = 20
	iG = a4
bv:
	iH = 0
	b3 = iF
	b4 = iH
	b5 = fW
	b6 = iH
	b7 = iG
	goto bq
bu:
	fY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < fY {
		goto au
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = fZ
	if fZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
au:
	lZ = m.G1
	l1 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[110])))
	a5 = Fn8454(m, l1)
	a = m.M
	if a5 == 0 {
		c = 1
		d = 23
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a5
	s = m.Env.PyTuple_FromArray(m, e+48, int32(1))
	a = m.M
	if s == 0 {
		iF = 23
		iG = a5
		goto bv
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < f0 {
		goto av
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = f1
	if f1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
av:
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f2 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = f2 + 1
bw:
	u = Fn8456(m, s)
	a = m.M
	if u == 0 {
		cA = 0
		bX = 23
		bY = s
		bZ = cA
		b0 = cA
		b1 = cA
		b2 = s
		goto bp
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f3 {
		goto aw
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = f4
	if f4 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aw:
	cB = 0
	a6 = 23
	y = Fn8457(m, u)
	a = m.M
	if y == cB {
		ax = u
		ay = a6
		az = s
		aA = cB
		goto k
	}
	f5 = m.G1
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[119])))
	l2 = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[120])))
	r = Fn8458(m, y, u, f6, f6, l2)
	a = m.M
	if r == 0 {
		f7 = 0
		E = u
		F = a6
		G = s
		H = f7
		I = cB
		J = f7
		K = y
		goto g
	}
	if u == s {
		goto bx
	}
	f8 = 0
	l3 = m.G1
	l4 = m.Env.PyDict_SetItemString(m, r, l3+83084, s)
	a = m.M
	if l4 < f8 {
		bR = a6
		bS = s
		bT = f8
		goto s
	}
bx:
	f9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < f9 {
		goto ax
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ga
	if ga != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ax:
	cC = 0
	D = m.Env.PyList_New(m, cC)
	a = m.M
	if D == cC {
		ag = u
		ah = a6
		ai = r
		aj = cC
		ak = y
		goto j
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	l6 = m.G9
	gb = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[121])))
	gd = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[122])))
	if l5 != l6 {
		goto by
	}
	l7 = m.Env.PyDict_SetItem(m, r, gd, gc)
	a = m.M
	ge = l7
bz:
	cD = 0
	if cD <= ge {
		goto bA
	}
	bR = 24
	bS = D
	bT = cD
s:
	E = u
	F = bR
	G = bS
	H = r
	I = bT
	J = 0
	K = y
	goto g
j:
	iE = 0
	E = ag
	F = ah
	G = iE
	H = ai
	I = aj
	J = iE
	K = ak
	goto g
by:
	l8 = m.Env.PyObject_SetItem(m, r, gd, gc)
	a = m.M
	ge = l8
	goto bz
bA:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		bR = 33
		bS = D
		bT = cD
		goto s
	}
	gf = 0
	gg = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[123])))
	ma = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[103])))
	mb = m.Env.PyDict_SetItem(m, U, l9, ma)
	a = m.M
	if !(gf <= mb) {
		E = u
		F = 33
		G = D
		H = r
		I = gf
		J = U
		K = y
		goto g
	}
	gh = 0
	bh = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[124])))
	md = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[120])))
	me = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[61])))
	mf = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[125])))
	O = Fn8459(m, bh+802352, gh, mc, md, me, mf)
	a = m.M
	if O == 0 {
		E = u
		F = 33
		G = D
		H = r
		I = gh
		J = U
		K = y
		goto g
	}
	mg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	mh = m.Env.PyList_Append(m, D, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = U
	bi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bi {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bi + 1
	if bi == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
t:
	mi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	mj = m.G9
	mk = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[126])))
	if mi != mj {
		goto bB
	}
	ml = m.Env.PyDict_SetItem(m, r, gi, O)
	a = m.M
	gj = ml
bC:
	gk = 0
	if gk <= gj {
		goto bD
	}
	E = u
	F = 33
	G = D
	H = r
	I = O
	J = gk
	K = y
	goto g
bB:
	mm = m.Env.PyObject_SetItem(m, r, gi, O)
	a = m.M
	gj = mm
	goto bC
bD:
	gl = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gl {
		goto ay
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gm
	if gm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ay:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[119])))
	ad = Fn8460(m, y, mo, u, r)
	a = m.M
	if ad == 0 {
		bR = a6
		bS = D
		bT = 0
		goto s
	}
	mp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	Fn8461(m, D, ad)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gn {
		goto az
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gp
	if gp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
az:
	gq = 0
	gr = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[61])))
	mr = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[119])))
	ms = m.Env.PyDict_SetItem(m, mq, mr, ad)
	a = m.M
	if !(gq <= ms) {
		E = u
		F = a6
		G = 0
		H = r
		I = ad
		J = gq
		K = y
		goto g
	}
	gs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < gs {
		goto aA
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = gt
	if gt != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aA:
	gu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gu {
		goto aB
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gv
	if gv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aB:
	gw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gw {
		goto aC
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gx
	if gx != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aC:
	gy = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gy {
		goto aD
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gz
	if gz != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aD:
	gA = 0
	cE = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[64])))
	gB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[127])))
	mu = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[120])))
	b = Fn8458(m, gA, mt, gB, gB, mu)
	a = m.M
	if b == 0 {
		c = 1
		d = 40
		goto a
	}
	P = 41
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		bU = b
		bV = P
		bW = gA
		goto n
	}
	gC = 0
	mv = m.G1
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[128])))
	mx = m.G5
	my = m.Env.PyDict_SetItem(m, j, mw, mx)
	a = m.M
	if my < gC {
		bb = gC
		goto l
	}
	gD = 0
	mz = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[129])))
	mB = m.G5
	mC = m.Env.PyDict_SetItem(m, j, mA, mB)
	a = m.M
	if mC < gD {
		bb = gD
		goto l
	}
	gE = 0
	mD = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[130])))
	mF = m.G24
	mG = m.Env.PyDict_SetItem(m, j, mE, mF)
	a = m.M
	if mG < gE {
		bb = gE
		goto l
	}
	gF = 0
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[131])))
	mJ = m.G23
	mK = m.Env.PyDict_SetItem(m, j, mI, mJ)
	a = m.M
	if mK < gF {
		bb = gF
		goto l
	}
	cF = 0
	mL = m.G1
	mM = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[132])))
	mN = m.G24
	mO = m.Env.PyDict_SetItem(m, j, mM, mN)
	a = m.M
	if mO < cF {
		bb = cF
		goto l
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		bb = cF
		goto l
	}
	gG = 0
	gH = m.G1
	mP = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[128])))
	mQ = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[133])))
	mR = m.Env.PyDict_SetItem(m, k, mP, mQ)
	a = m.M
	if mR < gG {
		ag = b
		ah = P
		ai = k
		aj = gG
		ak = j
		goto j
	}
	gI = 0
	gJ = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[129])))
	mT = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[134])))
	mU = m.Env.PyDict_SetItem(m, k, mS, mT)
	a = m.M
	if mU < gI {
		ag = b
		ah = P
		ai = k
		aj = gI
		ak = j
		goto j
	}
	gK = 0
	gL = m.G1
	mV = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[130])))
	mW = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[135])))
	mX = m.Env.PyDict_SetItem(m, k, mV, mW)
	a = m.M
	if mX < gK {
		ag = b
		ah = P
		ai = k
		aj = gK
		ak = j
		goto j
	}
	gM = 0
	gN = m.G1
	mY = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[131])))
	mZ = *(*int32)(unsafe.Add(a, uint32(gN)+uint32(_consts[135])))
	m0 = m.Env.PyDict_SetItem(m, k, mY, mZ)
	a = m.M
	if m0 < gM {
		ag = b
		ah = P
		ai = k
		aj = gM
		ak = j
		goto j
	}
	gO = 0
	gP = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[132])))
	m2 = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[135])))
	m3 = m.Env.PyDict_SetItem(m, k, m1, m2)
	a = m.M
	if m3 < gO {
		ag = b
		ah = P
		ai = k
		aj = gO
		ak = j
		goto j
	}
	gQ = 0
	gR = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[136])))
	m5 = *(*int32)(unsafe.Add(a, uint32(gR)+uint32(_consts[137])))
	m6 = m.Env.PyDict_SetItem(m, k, m4, m5)
	a = m.M
	if m6 < gQ {
		ag = b
		ah = P
		ai = k
		aj = gQ
		ak = j
		goto j
	}
	cG = 0
	bj = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[138])))
	m8 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[120])))
	m9 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[61])))
	na = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[139])))
	Q = Fn8459(m, bj+802368, cG, m7, m8, m9, na)
	a = m.M
	if Q == cG {
		ag = b
		ah = P
		ai = k
		aj = cG
		ak = j
		goto j
	}
	nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+68)) = j
	gS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gS {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = gS + 1
bE:
	*(*int32)(unsafe.Add(a, uint32(Q)+76)) = k
	gT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gT {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gT + 1
bF:
	gU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < gU {
		goto aE
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = gV
	if gV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aE:
	gW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gW {
		goto aF
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gX
	if gX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aF:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nd = m.G9
	ne = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[126])))
	if nc != nd {
		goto bG
	}
	nf = m.Env.PyDict_SetItem(m, b, gY, Q)
	a = m.M
	gZ = nf
bH:
	g0 = 0
	if g0 <= gZ {
		goto bI
	}
	f = b
	g = P
	h = Q
	i = g0
	goto b
l:
	cW = 0
	E = b
	F = P
	G = cW
	H = cW
	I = bb
	J = cW
	K = j
	goto g
bG:
	ng = m.Env.PyObject_SetItem(m, b, gY, Q)
	a = m.M
	gZ = ng
	goto bH
bI:
	g1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < g1 {
		goto aG
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = g2
	if g2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aG:
	a7 = 59
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		p = b
		q = a7
		goto c
	}
	g3 = 0
	g4 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[128])))
	ni = *(*int32)(unsafe.Add(a, uint32(g4)+uint32(_consts[133])))
	nj = m.Env.PyDict_SetItem(m, z, nh, ni)
	a = m.M
	if nj < g3 {
		f = b
		g = a7
		h = z
		i = g3
		goto b
	}
	g5 = 0
	g6 = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[129])))
	nl = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[134])))
	nm = m.Env.PyDict_SetItem(m, z, nk, nl)
	a = m.M
	if nm < g5 {
		f = b
		g = a7
		h = z
		i = g5
		goto b
	}
	g7 = 0
	g8 = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[136])))
	no = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[140])))
	np = m.Env.PyDict_SetItem(m, z, nn, no)
	a = m.M
	if np < g7 {
		f = b
		g = a7
		h = z
		i = g7
		goto b
	}
	cH = 0
	bk = m.G1
	nq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[141])))
	nr = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[120])))
	ns = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[61])))
	nt = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[142])))
	R = Fn8459(m, bk+802384, cH, nq, nr, ns, nt)
	a = m.M
	if R == cH {
		f = b
		g = a7
		h = z
		i = cH
		goto b
	}
	nu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	nv = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(R)+64)) = cI
	g9 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < g9 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = g9 + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = z
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bl + 1
	if bl == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bl
	if bl != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	nw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nx = m.G9
	ny = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[144])))
	if nw != nx {
		goto bK
	}
	nz = m.Env.PyDict_SetItem(m, b, ha, R)
	a = m.M
	hb = nz
bL:
	hc = 0
	if hb < hc {
		l = a7
		n = R
		o = hc
		goto d
	}
	hd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hd {
		goto aH
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = he
	if he != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aH:
	bm = 88
	A = m.Env.PyDict_New(m)
	a = m.M
	if A == 0 {
		p = b
		q = bm
		goto c
	}
	hf = 0
	hg = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[145])))
	nC = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[112])))
	nD = m.Env.PyDict_SetItem(m, A, nB, nC)
	a = m.M
	if nD < hf {
		cV = hf
		goto v
	}
	hh = 0
	hi = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[146])))
	nF = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[111])))
	nG = m.Env.PyDict_SetItem(m, A, nE, nF)
	a = m.M
	if nG < hh {
		cV = hh
		goto v
	}
	hj = 0
	hk = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[147])))
	nI = *(*int32)(unsafe.Add(a, uint32(hk)+uint32(_consts[114])))
	nJ = m.Env.PyDict_SetItem(m, A, nH, nI)
	a = m.M
	if nJ < hj {
		cV = hj
		goto v
	}
	cJ = 0
	hl = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[136])))
	nL = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[137])))
	nM = m.Env.PyDict_SetItem(m, A, nK, nL)
	a = m.M
	if nM < cJ {
		l = bm
		n = A
		o = cJ
		goto d
	}
	bn = m.G1
	nN = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[148])))
	nO = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[120])))
	nP = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[61])))
	nQ = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[149])))
	V = Fn8459(m, bn+802400, 8, nN, nO, nP, nQ)
	a = m.M
	if V == 0 {
		l = bm
		n = A
		o = cJ
		goto d
	}
	nR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = A
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo + 1
	if bo == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nT = m.G9
	nU = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[150])))
	if nS != nT {
		goto bM
	}
	nV = m.Env.PyDict_SetItem(m, b, hm, V)
	a = m.M
	hn = nV
bN:
	ho = 0
	if ho <= hn {
		goto bO
	}
	f = b
	g = bm
	h = V
	i = ho
	goto b
bK:
	nA = m.Env.PyObject_SetItem(m, b, ha, R)
	a = m.M
	hb = nA
	goto bL
v:
	cX = b
	cY = bm
	cZ = A
	c0 = cV
	c1 = 0
	goto O
d:
	cX = b
	cY = l
	cZ = n
	c0 = 0
	c1 = o
	goto O
bM:
	nW = m.Env.PyObject_SetItem(m, b, hm, V)
	a = m.M
	hn = nW
	goto bN
bO:
	hp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hp {
		goto aI
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = hq
	if hq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aI:
	cK = 107
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		p = b
		q = cK
		goto c
	}
	hr = 0
	hs = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[145])))
	nY = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[112])))
	nZ = m.Env.PyDict_SetItem(m, W, nX, nY)
	a = m.M
	if nZ < hr {
		cU = hr
		goto x
	}
	ht = 0
	hu = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[136])))
	n1 = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[151])))
	n2 = m.Env.PyDict_SetItem(m, W, n0, n1)
	a = m.M
	if n2 < ht {
		cU = ht
		goto x
	}
	cL = 0
	bp = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[152])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[120])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[61])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[153])))
	X = Fn8459(m, bp+802416, cL, n3, n4, n5, n6)
	a = m.M
	if X == cL {
		cU = cL
		goto x
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	bq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bq {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bq + 1
	if bq == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bq
	if bq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n9 = m.G9
	oa = m.G1
	hv = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[154])))
	if n8 != n9 {
		goto bP
	}
	ob = m.Env.PyDict_SetItem(m, b, hv, X)
	a = m.M
	hw = ob
bQ:
	hx = 0
	if hw < hx {
		l = cK
		n = X
		o = hx
		goto d
	}
	hy = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hy {
		goto aJ
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hz
	if hz != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aJ:
	a8 = 115
	B = m.Env.PyDict_New(m)
	a = m.M
	if B == 0 {
		p = b
		q = a8
		goto c
	}
	hA = 0
	hB = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[155])))
	oe = *(*int32)(unsafe.Add(a, uint32(hB)+uint32(_consts[151])))
	of = m.Env.PyDict_SetItem(m, B, od, oe)
	a = m.M
	if of < hA {
		l = a8
		n = B
		o = hA
		goto d
	}
	hC = 0
	hD = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[145])))
	oh = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[112])))
	oi = m.Env.PyDict_SetItem(m, B, og, oh)
	a = m.M
	if oi < hC {
		l = a8
		n = B
		o = hC
		goto d
	}
	cM = 0
	hE = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[136])))
	ok = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[110])))
	ol = m.Env.PyDict_SetItem(m, B, oj, ok)
	a = m.M
	if ol < cM {
		l = a8
		n = B
		o = cM
		goto d
	}
	br = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[156])))
	on = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[120])))
	oo = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[61])))
	op = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[157])))
	Y = Fn8459(m, br+802432, 8, om, on, oo, op)
	a = m.M
	if Y == 0 {
		l = a8
		n = B
		o = cM
		goto d
	}
	oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = B
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs + 1
	if bs == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	or = *(*int32)(unsafe.Add(a, uint32(b)+4))
	os = m.G9
	ot = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[158])))
	if or != os {
		goto bR
	}
	ou = m.Env.PyDict_SetItem(m, b, hF, Y)
	a = m.M
	hG = ou
bS:
	hH = 0
	if hH <= hG {
		goto bT
	}
	f = b
	g = a8
	h = Y
	i = hH
	goto b
x:
	f = b
	g = cK
	h = W
	i = cU
	goto b
bP:
	oc = m.Env.PyObject_SetItem(m, b, hv, X)
	a = m.M
	hw = oc
	goto bQ
bR:
	ov = m.Env.PyObject_SetItem(m, b, hF, Y)
	a = m.M
	hG = ov
	goto bS
bT:
	hI = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < hI {
		goto aK
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = hJ
	if hJ != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	cN = 160
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		p = b
		q = cN
		goto c
	}
	hK = 0
	hL = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[155])))
	ox = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[151])))
	oy = m.Env.PyDict_SetItem(m, Z, ow, ox)
	a = m.M
	if oy < hK {
		cT = hK
		goto A
	}
	hM = 0
	hN = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[136])))
	oA = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[159])))
	oB = m.Env.PyDict_SetItem(m, Z, oz, oA)
	a = m.M
	if oB < hM {
		cT = hM
		goto A
	}
	cO = 0
	bt = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[160])))
	oD = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[120])))
	oE = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[61])))
	oF = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[161])))
	aa = Fn8459(m, bt+802448, cO, oC, oD, oE, oF)
	a = m.M
	if aa == cO {
		cT = cO
		goto A
	}
	oG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = Z
	bu = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bu {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu + 1
	if bu == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	if bu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	oH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oI = m.G9
	oJ = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[162])))
	if oH != oI {
		goto bU
	}
	oK = m.Env.PyDict_SetItem(m, b, hO, aa)
	a = m.M
	hP = oK
bV:
	hQ = 0
	if hP < hQ {
		l = cN
		n = aa
		o = hQ
		goto d
	}
	hR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hR {
		goto aL
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hS
	if hS != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aL:
	ae = 181
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == 0 {
		p = b
		q = ae
		goto c
	}
	hT = 0
	hU = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[163])))
	oN = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[118])))
	oO = m.Env.PyDict_SetItem(m, t, oM, oN)
	a = m.M
	if oO < hT {
		l = ae
		n = t
		o = hT
		goto d
	}
	hV = 0
	hW = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[164])))
	oQ = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[165])))
	oR = m.Env.PyDict_SetItem(m, t, oP, oQ)
	a = m.M
	if oR < hV {
		l = ae
		n = t
		o = hV
		goto d
	}
	hX = 0
	hY = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[145])))
	oT = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[112])))
	oU = m.Env.PyDict_SetItem(m, t, oS, oT)
	a = m.M
	if oU < hX {
		l = ae
		n = t
		o = hX
		goto d
	}
	hZ = 0
	h0 = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[166])))
	oW = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[167])))
	oX = m.Env.PyDict_SetItem(m, t, oV, oW)
	a = m.M
	if oX < hZ {
		l = ae
		n = t
		o = hZ
		goto d
	}
	h1 = 0
	h2 = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[136])))
	oZ = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[110])))
	o0 = m.Env.PyDict_SetItem(m, t, oY, oZ)
	a = m.M
	if o0 < h1 {
		l = ae
		n = t
		o = h1
		goto d
	}
	cP = 0
	bv = m.G1
	o1 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[168])))
	o2 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[120])))
	o3 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[61])))
	o4 = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[169])))
	S = Fn8459(m, bv+802464, cP, o1, o2, o3, o4)
	a = m.M
	if S == cP {
		l = ae
		n = t
		o = cP
		goto d
	}
	o5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	o6 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(S)+64)) = cQ
	h3 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < h3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = h3 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(S)+76)) = t
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bw + 1
	if bw == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o8 = m.G9
	o9 = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[171])))
	if o7 != o8 {
		goto bX
	}
	pa = m.Env.PyDict_SetItem(m, b, h4, S)
	a = m.M
	h5 = pa
bY:
	h6 = 0
	if h6 <= h5 {
		goto bZ
	}
	f = b
	g = ae
	h = S
	i = h6
	goto b
A:
	f = b
	g = cN
	h = Z
	i = cT
	goto b
bU:
	oL = m.Env.PyObject_SetItem(m, b, hO, aa)
	a = m.M
	hP = oL
	goto bV
bX:
	pb = m.Env.PyObject_SetItem(m, b, h4, S)
	a = m.M
	h5 = pb
	goto bY
bZ:
	h7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < h7 {
		goto aM
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = h8
	if h8 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aM:
	cR = 195
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		p = b
		q = cR
		goto c
	}
	h9 = 0
	ia = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[136])))
	pd = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[137])))
	pe = m.Env.PyDict_SetItem(m, af, pc, pd)
	a = m.M
	if pe < h9 {
		goto aN
	}
	bx = m.G1
	pf = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[172])))
	pg = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[120])))
	ph = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[61])))
	pi = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[173])))
	ab = Fn8459(m, bx+802480, 8, pf, pg, ph, pi)
	a = m.M
	if ab == 0 {
		goto aN
	}
	pj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = af
	by = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < by {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = by + 1
	if by == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = by
	if by != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
D:
	pk = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pl = m.G9
	pm = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[174])))
	if pk != pl {
		goto b0
	}
	pn = m.Env.PyDict_SetItem(m, b, ib, ab)
	a = m.M
	ic = pn
b1:
	id = 0
	if ic < id {
		l = cR
		n = ab
		o = id
		goto d
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ie {
		goto aO
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ig
	if ig != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aO:
	a9 = 211
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		p = b
		q = a9
		goto c
	}
	ih = 0
	ii = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[175])))
	pq = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[103])))
	pr = m.Env.PyDict_SetItem(m, C, pp, pq)
	a = m.M
	if pr < ih {
		l = a9
		n = C
		o = ih
		goto d
	}
	ij = 0
	ik = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[176])))
	pt = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[103])))
	pu = m.Env.PyDict_SetItem(m, C, ps, pt)
	a = m.M
	if pu < ij {
		l = a9
		n = C
		o = ij
		goto d
	}
	il = 0
	im = m.G1
	pv = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[136])))
	pw = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[135])))
	px = m.Env.PyDict_SetItem(m, C, pv, pw)
	a = m.M
	if px < il {
		l = a9
		n = C
		o = il
		goto d
	}
	cS = 0
	bz = m.G1
	py = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[177])))
	pz = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[120])))
	pA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[61])))
	pB = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[178])))
	ac = Fn8459(m, bz+802496, cS, py, pz, pA, pB)
	a = m.M
	if ac == cS {
		l = a9
		n = C
		o = cS
		goto d
	}
	pC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = C
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bA + 1
	if bA == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bA
	if bA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	pD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	pE = m.G9
	pF = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[179])))
	if pD != pE {
		goto b2
	}
	pG = m.Env.PyDict_SetItem(m, b, in, ac)
	a = m.M
	io = pG
b3:
	ip = 0
	if ip <= io {
		goto b4
	}
	f = b
	g = a9
	h = ac
	i = ip
	goto b
aN:
	f = b
	g = cR
	h = af
	i = h9
	goto b
b0:
	po = m.Env.PyObject_SetItem(m, b, ib, ab)
	a = m.M
	ic = po
	goto b1
b2:
	pH = m.Env.PyObject_SetItem(m, b, in, ac)
	a = m.M
	io = pH
	goto b3
b4:
	iq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iq {
		goto aP
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ir
	if ir != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aP:
	is = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[64])))
	pJ = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[127])))
	it = 40
	pK = m.G8
	aw = Fn8460(m, pK, pJ, pI, b)
	a = m.M
	if aw == 0 {
		p = b
		q = it
		goto c
	}
	pL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	iu = 0
	iv = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[61])))
	pN = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[127])))
	pO = m.Env.PyDict_SetItem(m, pM, pN, aw)
	a = m.M
	if !(iu <= pO) {
		f = b
		g = it
		h = aw
		i = iu
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iw {
		goto aQ
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ix
	if ix != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aQ:
	iy = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < iy {
		goto aR
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = iz
	if iz != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aR:
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		goto e
	}
	iA = 0
	iB = m.G1
	pP = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[61])))
	pQ = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[180])))
	pR = m.Env.PyDict_SetItem(m, pP, pQ, ba)
	a = m.M
	if !(iA <= pR) {
		f = ba
		g = 1
		h = iA
		i = 0
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < iC {
		goto h
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = iD
	if iD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	goto h
aW:
	pZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if pZ != 0 {
		goto h
	}
	p0 = m.G1
	p1 = m.G3
	p2 = *(*int32)(unsafe.Add(a, uint32(p1)))
	m.Env.PyErr_SetString(m, p2, p0+19903)
	a = m.M
	goto h
aY:
	jd = 0
	goto aZ
}
func Fn9095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cY, lj, b, bV, cZ, c0, eg, c1, eh, c2, ei, c3, ej, c4, ek, c5 int32
	var el, c6, em, c7, lk, ll, en, lm, bW, eo, az, ln, c8, lo, c9, lp int32
	var da, lq, db, lr, dc, ls, bX, ep, dd, de, eq, df, er, dg, es, dh int32
	var et, di, eu, dj, ev, lt, bY, ew, a3, lu, ex, ey, lv, lw, lx, v int32
	var s, aF, ez, eA, ly, e, eB, lz, ac, lA, eC, lB, dk, lC, eD, ad int32
	var lD, lE, lF, lG, lH, bZ, eE, eF, lI, a4, dl, eG, dm, eH, eI, eJ int32
	var eK, a5, eL, dn, do, dp, lJ, lK, dq, eM, lL, lM, a6, lN, lO, a7 int32
	var eN, b0, eO, eP, lP, lQ, b1, lR, lS, a8, eQ, eR, w, aG, eS, eT int32
	var lT, lU, eU, O, eV, eW, aH, eX, lV, lW, eY, eZ, e0, e1, e2, b2 int32
	var aa, lX, e3, ae, lY, b3, dr, b4, b5, e4, b6, f, a9, aA, ab, P int32
	var c, Q, R, S, k, l, T, U, lZ, l4, e5, l5, ds, e6, dt, e7 int32
	var du, e8, dv, e9, fa, l6, l7, l8, fb, fc, l9, ma, dw, b7, fd, fe int32
	var ff, b8, o, ba, fg, mb, mc, fh, fi, b9, fj, md, dx, ca, fk, me int32
	var dy, cb, fl, mf, fm, dz, fn, fo, bb, mg, mh, mi, mj, dA, fp, fq int32
	var fr, mk, ml, mm, cc, fs, cd, ft, ce, fu, dB, fv, fw, fx, dC, fy int32
	var fz, bc, bd, be, bf, fA, fB, y, fC, fD, mn, mo, bg, aO, dD, mp int32
	var fE, aI, mq, aP, mr, bh, ms, mt, fF, fG, fH, fI, fJ, fK, fL, d int32
	var i, h, q, fM, fN, fO, fP, fQ, fR, fS, fT, mu, mv, mw, mx, fU int32
	var fV, fW, fX, cf, fY, my, mz, fZ, f0, mA, dE, mB, bi, f1, f2, mC int32
	var mD, mE, f3, af, mF, f4, mG, f5, mH, mI, ag, f6, f7, f8, f9, mJ int32
	var mK, dF, dG, ga, gb, gc, gd, ge, bj, aQ, gf, t, gg, gh, gi, gj int32
	var gk, gl, mL, mM, gm, gn, cg, gp, mN, gq, dH, gr, gs, bk, mO, mP int32
	var mQ, mR, dI, gt, gu, gv, mS, mT, mU, ch, gw, dJ, gx, gy, gz, dK int32
	var bl, bm, gA, gB, V, gC, gD, mV, dL, aB, bn, gE, mW, mX, gF, gG int32
	var gH, gI, gJ, g, j, gK, gL, gM, gN, mY, bo, mZ, m0, dM, m1, m2 int32
	var m3, m4, gO, ah, m5, m6, m7, m8, m9, dN, gP, gQ, gR, gS, na, nb int32
	var nc, nd, ne, nf, gT, gU, gV, gW, ng, nh, ni, nj, bp, gX, gY, nk int32
	var gZ, nl, g0, nm, g1, g2, g3, nn, dO, no, np, nq, nr, bq, ns, g4 int32
	var nt, g5, nu, nv, nw, nx, g6, ny, aC, br, g7, g8, g9, ha, hb, hc int32
	var nz, nA, aR, dP, hd, he, hf, nB, nC, nD, nE, nF, nG, nH, nI, hg int32
	var hh, nJ, aS, bs, bt, hi, hj, hk, hl, n, p, hm, nK, nL, r, hn int32
	var ho, dQ, ci, hp, hq, nM, nN, hr, hs, cj, ht, nO, hu, dR, hv, hw int32
	var bu, nP, nQ, nR, nS, hx, hy, hz, nT, nU, nV, ck, hA, dS, hB, hC int32
	var hD, dT, bv, bw, hE, hF, W, hG, hH, nW, dU, aJ, bx, nX, nY, hI int32
	var hJ, hK, hL, hM, ai, x, hN, hO, hP, hQ, hR, nZ, n0, cl, hS, hT int32
	var hU, hV, hW, n1, n2, Y, hX, hY, hZ, h0, h1, h2, n3, n4, h3, dV int32
	var n5, h4, h5, n6, n7, n8, n9, oa, ob, oc, od, h6, h7, oe, Z, of int32
	var aK, h8, og, oh, u, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, oi int32
	var oj, ik, il, cm, im, ok, in, dW, io, ip, by, ol, om, on, oo, dX int32
	var iq, ir, is, op, oq, or, cn, it, dY, iu, iv, dZ, iw, bz, bA, ix int32
	var iy, iz, X, iA, iB, os, d0, aL, bB, ot, ou, iC, iD, iE, iF, iG int32
	var aj, aD, iH, iI, iJ, iK, iL, ov, ow, ak, iM, iN, iO, iP, co, iQ int32
	var ox, oy, iR, iS, iT, iU, iV, iW, iX, oz, iY, iZ, oA, oB, oC, cp int32
	var cq, i0, i1, i2, i3, i4, oD, i5, i6, oE, oF, oG, d1, d2, d3, d4 int32
	var d5, cr, i7, cs, ct, cu, d6, cv, cw, i8, i9, ja, jb, d7, oH, jc int32
	var jd, oI, oJ, oK, d8, d9, ea, eb, cx, cy, cz, je, jf, jg, jh, ji int32
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, cA, cB, cC, cD int32
	var jv, jw, oL, oM, oN, oO, oP, jx, jy, jz, jA, jB, jC, jD, jE, jF int32
	var jG, jH, jI, jJ, ec, ed, jK, jL, jM, jN, jO, jP, jQ, jR, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, ee, jS, jT, z int32
	var A, B, C, D, E, F, G, H, I, J, K, L, N, cE, bC, bD int32
	var aM, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, aE, bO, bP, jU, jV int32
	var jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, bQ, bR, bS, bT int32
	var j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk, kl, km, kn int32
	var ko, kp, kq, kr, cF, aT, aU, cG, aV, aW, aX, aY, aZ, a0, ks, kt int32
	var ku, kv, kw, kx, ky, kz, kA, kB, kC, kD, kE, kF, kG, kH, kI, kJ int32
	var cH, cI, kK, kL, aN, cJ, kM, kN, cK, kO, kP, cL, kQ, kR, cM, kS int32
	var kT, cN, kU, kV, cO, kW, kX, cP, kY, kZ, a1, cQ, oQ, oR, oS, cR int32
	var k0, k1, cS, k2, k3, cT, k4, k5, cU, k6, k7, cV, k8, k9, cW, la int32
	var lb, cX, lc, ld, le, bU int32
	var ef, oT, oU, oV, oW, oX, oY, lf, lg, oZ, o0, lh, li int64
	var a2, o1, o2 float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lu, lx, mj, mm, mR, mU, nS, nV, oo, or, oC, oG, oK, oP, oS
	cY = 0
	ef = 0
	lj = m.G0
	b = lj - 320
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = cY
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ef
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ef
	bV = m.G1
	oT = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = oV
	oW = *(*int64)(unsafe.Add(a, uint32(bV)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = oW
	if l3 == cY {
		goto as
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cZ < 0 {
		goto B
	}
	if cZ == 0 {
		goto as
	}
	switch l2 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	case 7:
		goto bS
	default:
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a3 + 11047
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a3 + 21592
	lu = base.B2i32(l2 < 6)
	if l2 < 6 {
		goto bU
	}
	ex = a3 + 4913
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ex
	if l2 < 6 {
		goto bW
	}
	ey = 7
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ey
	lv = m.G15
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	lx = m.Env.PyErr_Format(m, lw, a3+102398, b)
	a = m.M
j:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cS == 0 {
		goto C
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < k2 {
		goto C
	}
	k3 = k2 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = k3
	if k3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
C:
	cT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cT == 0 {
		goto D
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < k4 {
		goto D
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = k5
	if k5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
D:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cU == 0 {
		goto E
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < k6 {
		goto E
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = k7
	if k7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
E:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cV == 0 {
		goto F
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < k8 {
		goto F
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = k9
	if k9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
F:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cW == 0 {
		goto G
	}
	la = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < la {
		goto G
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = lb
	if lb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
G:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cX == 0 {
		goto H
	}
	lc = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lc {
		goto H
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = ld
	if ld != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
H:
	le = m.G1
	Fn8996(m, le+11030, 218, le+2734)
	a = m.M
	bU = 0
k:
	m.G0 = b + 320
	return bU
B:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cR == 0 {
		goto j
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < k0 {
		goto j
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = k1
	if k1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	goto j
e:
	*(*int32)(unsafe.Add(a, uint32(b+240))) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 6
	cQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cQ + 11047
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cQ + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cQ + 21592
	oQ = m.G15
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)))
	oS = m.Env.PyErr_Format(m, oR, cQ+102398, b+224)
	a = m.M
	goto B
b:
	s = *(*int32)(unsafe.Add(a, uint32(b)+308))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+304))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+300))
	eA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+292))
	e = *(*int32)(unsafe.Add(a, uint32(b)+288))
	eB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < eB {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = eB + 1
bY:
	lz = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[185])))
	lA = m.G5
	if ac == lA {
		goto aA
	}
	if s == ac {
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(s)+4))
	lB = m.G22
	if eC != lB {
		goto bZ
	}
	a2 = *(*float64)(unsafe.Add(a, uint32(s)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if 15 < uint32(dk) {
		goto b0
	}
	lC = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	if base.F64_lt(a2, base.F64_convert_i32_s(lC*(1-dk&3))) == 0 {
		goto c
	}
l:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = eP
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = lQ
	b1 = 221
	lR = m.G35
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	a8 = Fn8991(m, lS, b+260, -2147483647)
	a = m.M
	if a8 == eP {
		aG = b1
		goto f
	}
	Fn9071(m, a8)
	a = m.M
	eQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < eQ {
		aG = b1
		goto f
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = eR
	if eR != 0 {
		aG = b1
		goto f
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	aG = b1
f:
	eS = m.G1
	Fn8996(m, eS+11030, aG, eS+2734)
	a = m.M
	cH = 0
	cI = v
b1:
	kK = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kK {
		aN = cH
		goto I
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kL
	if kL != 0 {
		aN = cH
		goto I
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	aN = cH
I:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+288))
	if cJ == 0 {
		goto J
	}
	kM = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kM {
		goto J
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = kN
	if kN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
J:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if cK == 0 {
		goto K
	}
	kO = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kO {
		goto K
	}
	kP = kO + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kP
	if kP != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
K:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cL == 0 {
		goto L
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kQ {
		goto L
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kR
	if kR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
L:
	cM = *(*int32)(unsafe.Add(a, uint32(b)+300))
	if cM == 0 {
		goto M
	}
	kS = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kS {
		goto M
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kT
	if kT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
M:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+304))
	if cN == 0 {
		goto N
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kU {
		goto N
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kV
	if kV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
N:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+308))
	if cO == 0 {
		goto O
	}
	kW = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kW {
		goto O
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kX
	if kX != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
O:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if cP == 0 {
		bU = aN
		goto k
	}
	kY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kY {
		bU = aN
		goto k
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kZ
	if kZ != 0 {
		bU = aN
		goto k
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	bU = aN
	goto k
as:
	switch l2 + -6 {
	case 0:
		dd = cY
		goto aB
	case 1:
		goto b2
	default:
		goto bT
	}
at:
	c7 = 0
	lk = m.G1
	ll = Fn9058(m, l3, l1+l2<<2, b+256, c7, b+288, l2, cZ, lk+11047, c7)
	a = m.M
	if ll < c7 {
		goto B
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if en != 0 {
		az = en
		goto b3
	}
	lm = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[185])))
	eo = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eo {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eo + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bW
	az = bW
b3:
	if 5 < uint32(l2) {
		v = az
		goto b
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b+288+l2<<2)))
	if ln != 0 {
		goto b5
	}
	a1 = l2
	goto e
au:
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	em = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < em {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = em + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = c6
	goto at
av:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	el = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < el {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = el + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = c5
	goto au
aw:
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ek {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = ek + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = c4
	goto av
ax:
	c3 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ej {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ej + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = c3
	goto aw
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ei {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = ei + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = c2
	goto ax
az:
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < eh {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = eh + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c1
	goto ay
bS:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eg = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < eg {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = eg + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = c0
	goto az
b5:
	c8 = l2 + 1
	if c8 == 6 {
		v = az
		goto b
	}
	lo = *(*int32)(unsafe.Add(a, uint32(b+288+c8<<2)))
	if lo == 0 {
		a1 = c8
		goto e
	}
	c9 = l2 + 2
	if c9 == 6 {
		v = az
		goto b
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b+288+c9<<2)))
	if lp == 0 {
		a1 = c9
		goto e
	}
	da = l2 + 3
	if da == 6 {
		v = az
		goto b
	}
	lq = *(*int32)(unsafe.Add(a, uint32(b+288+da<<2)))
	if lq == 0 {
		a1 = da
		goto e
	}
	db = l2 + 4
	if db == 6 {
		v = az
		goto b
	}
	lr = *(*int32)(unsafe.Add(a, uint32(b+288+db<<2)))
	if lr == 0 {
		a1 = db
		goto e
	}
	dc = l2 + 5
	if dc == 6 {
		v = az
		goto b
	}
	ls = *(*int32)(unsafe.Add(a, uint32(b+288+dc<<2)))
	if ls == 0 {
		a1 = dc
		goto e
	}
	v = az
	goto b
aB:
	de = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eq = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < eq {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = eq + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = de
	df = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	er = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < er {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = er + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	es = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < es {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = es + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	et = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < et {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = et + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < eu {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = eu + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < ev {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = ev + 1
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = dj
	if dd != 0 {
		v = dd
		goto b
	}
	lt = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[185])))
	ew = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < ew {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = ew + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bY
	v = bY
	goto b
b2:
	bX = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ep {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ep + 1
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = bX
	dd = bX
	goto aB
bU:
	ex = a3 + 5666
	goto bV
bW:
	ey = 6
	goto bX
cl:
	eT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eT {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eT + 1
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ly
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	eU = 0
	O = m.Env.PyObject_VectorcallMethod(m, lU, b+256, int32(-2147483646), eU)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eV {
		goto aC
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eW
	if eW != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aC:
	if O != 0 {
		goto cn
	}
	aH = 0
	kh = 224
	ki = aH
	kj = eU
	kk = v
	kl = aH
	km = aH
	kn = aH
	ko = aH
	kp = aH
	kq = aH
co:
	kr = m.G1
	Fn8996(m, kr+11030, kh, kr+2734)
	a = m.M
	cF = 0
	aT = ki
	aU = kj
	cG = kk
	aV = kl
	aW = km
	aX = kn
	aY = ko
	aZ = kp
	a0 = kq
aD:
	ks = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ks {
		goto aE
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kt
	if kt != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aE:
	if aU == 0 {
		goto P
	}
	ku = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ku {
		goto P
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = kv
	if kv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
P:
	if aT == 0 {
		goto Q
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < kw {
		goto Q
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = kx
	if kx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
Q:
	if aV == 0 {
		goto R
	}
	ky = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ky {
		goto R
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = kz
	if kz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
R:
	if aW == 0 {
		goto S
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < kA {
		goto S
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = kB
	if kB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
S:
	if aX == 0 {
		goto T
	}
	kC = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kC {
		goto T
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kD
	if kD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
T:
	if aY == 0 {
		goto U
	}
	kE = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kE {
		goto U
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = kF
	if kF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
U:
	if aZ == 0 {
		goto V
	}
	kG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kG {
		goto V
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kH
	if kH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
V:
	if a0 == 0 {
		goto W
	}
	kI = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kI {
		goto W
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = kJ
	if kJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
W:
	if cG == 0 {
		aN = cF
		goto I
	}
	cH = cF
	cI = cG
	goto b1
c:
	w = m.Env.PyList_New(m, int32(0))
	a = m.M
	if w != 0 {
		goto cl
	}
	aG = 222
	goto f
aF:
	if eO == 0 {
		goto c
	}
	goto l
m:
	eO = int32(uint32(b0) >> 31)
	goto aF
X:
	if a7 == 0 {
		goto c
	}
	if a4&2 != 0 {
		goto cp
	}
	eN = a7
cq:
	b0 = eN
	goto m
cr:
	lN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	lO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	a7 = lN - lO
	goto X
n:
	if 0 <= a6 {
		eO = a6
		goto aF
	}
	aG = 220
	goto f
aA:
	lL = m.Env.PyObject_RichCompare(m, s, ac, int32(0))
	a = m.M
	lM = Fn9096(m, lL)
	a = m.M
	a6 = lM
	goto n
bZ:
	lI = m.G25
	if eC != lI {
		goto aA
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if a4 != dl {
		goto cs
	}
	a5 = int32(uint32(a4) >> 3)
ct:
	if a5 == 0 {
		goto c
	}
	if a5 == 1 {
		goto cr
	}
	eL = a5<<2 + 8
	dn = a5
	do = ac + eL
	dp = s + eL
cu:
	lJ = *(*int32)(unsafe.Add(a, uint32(dp)))
	lK = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = lJ - lK
	if uint32(dn) < 2 {
		a7 = dq
		goto X
	}
	eM = -4
	if dq == 0 {
		dn = dn + -1
		do = do + eM
		dp = dp + eM
		goto cu
	}
	a7 = dq
	goto X
b0:
	if uint64(base.I64_reinterpret_f64(a2)<<1) < 18437736874454810624 {
		goto cv
	}
	if base.F64_lt(a2, float64(0)) == 0 {
		goto c
	}
	goto l
cv:
	eD = dk & 3
	if base.F64_ge(a2, float64(0)) == 0 {
		goto cw
	}
	if 1 < uint32(eD) {
		goto c
	}
	if base.F64_lt(a2, float64(1.073741824e+09)) != 0 {
		goto l
	}
cx:
	ad = m.Env.PyObject_RichCompare(m, s, ac, int32(0))
	a = m.M
	if ad != 0 {
		goto cy
	}
	aG = 220
	goto f
cw:
	if eD == 0 {
		goto l
	}
	if base.F64_gt(a2, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto cx
cy:
	lD = m.G23
	if ad == lD {
		goto aG
	}
	lE = m.G24
	if ad == lE {
		goto aG
	}
	lF = m.G5
	if ad != lF {
		goto cz
	}
aG:
	lG = m.G23
	bZ = base.B2i32(ad == lG)
cA:
	eE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eE {
		a6 = bZ
		goto n
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eF
	if eF != 0 {
		a6 = bZ
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	a6 = bZ
	goto n
cz:
	lH = m.Env.PyObject_IsTrue(m, ad)
	a = m.M
	bZ = lH
	goto cA
cs:
	eG = 3
	dm = a4 & eG
	eH = dl & eG
	if !(uint32(dm) <= uint32(eH)) {
		b0 = -1
		goto m
	}
	if !(uint32(eH) <= uint32(dm)) {
		b0 = 1
		goto m
	}
	eI = 3
	eJ = int32(uint32(a4) >> (uint(eI) % 32))
	eK = (eJ - int32(uint32(dl)>>(uint(eI)%32))) * (1 - dm)
	if eK != 0 {
		b0 = eK
		goto m
	}
	a5 = eJ
	goto ct
cp:
	eN = 0 - a7
	goto cq
cn:
	eX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	lV = m.G12
	if eX == lV {
		goto cB
	}
	lW = m.G29
	if eX != lW {
		goto cC
	}
cB:
	eY = *(*int32)(unsafe.Add(a, uint32(O)))
	if eY <= 1073741823 {
		goto cD
	}
	b6 = 0
	f = O
	a9 = 0
Y:
	aA = 0
	ab = b6
	P = aA
	c = v
	Q = aA
	R = aA
	S = aA
	k = aA
	l = aA
	T = aA
	U = aA
o:
	if a9 != 0 {
		goto cE
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l4 = m.G12
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if lZ != l4 {
		goto cF
	}
	if e5 <= ab {
		goto p
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(l5+ab<<2)))
	e6 = *(*int32)(unsafe.Add(a, uint32(ds)))
	if e6 < 1073741824 {
		du = ds
		e8 = e6
		goto aH
	}
	dv = ds
aI:
	o = dv
	ba = ab + 1
cG:
	fg = *(*int32)(unsafe.Add(a, uint32(o)+4))
	mb = m.G29
	if fg == mb {
		goto cH
	}
	mc = m.G12
	if fg != mc {
		goto cI
	}
	fh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fh != 4 {
		bb = fh
		goto aJ
	}
	fi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fj {
		dx = fi
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fj + 1
	md = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dx = md
cJ:
	ca = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fk {
		dy = dx
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fk + 1
	me = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dy = me
cK:
	cb = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < fl {
		fm = dy
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = fl + 1
	mf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	fm = mf
cL:
	dz = *(*int32)(unsafe.Add(a, uint32(fm)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(dz)))
	if fn <= 1073741823 {
		fw = b9
		fx = cb
		dC = dz
		fy = fn
		fz = ca
		goto aK
	}
	bc = b9
	bd = cb
	be = dz
	bf = ca
aL:
	fA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fA {
		d = bc
		i = bd
		h = be
		q = bf
		goto q
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fB
	if fB == 0 {
		fH = o
		fI = bc
		fJ = bd
		fK = be
		fL = bf
		goto aM
	}
	d = bc
	i = bd
	h = be
	q = bf
q:
	if Q == 0 {
		goto Z
	}
	fM = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fM {
		goto Z
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fN
	if fN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
Z:
	if P == 0 {
		goto aa
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fO {
		goto aa
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fP
	if fP != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aa:
	if R == 0 {
		goto ab
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fQ {
		goto ab
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fR
	if fR != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	if S == 0 {
		goto ac
	}
	fS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fS {
		goto ac
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fT
	if fT != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ac:
	mu = m.G23
	if d == mu {
		goto aN
	}
	mv = m.G24
	if d == mv {
		goto aN
	}
	mw = m.G5
	if d != mw {
		goto cM
	}
aN:
	mx = m.G23
	fW = base.B2i32(d == mx)
cN:
	if fW == 0 {
		goto aO
	}
	fX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if fX <= cf {
		goto aP
	}
	if cf <= fX>>1 {
		goto aP
	}
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fY + 1
cO:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cf + 1
	my = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(my+cf<<2))) = d
aO:
	fZ = m.G5
	if q == fZ {
		ab = ba
		P = fZ
		Q = d
		R = i
		S = h
		goto o
	}
	f0 = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[188])))
	dE = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[189])))
	mB = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	bi = m.Env.X_PyDict_GetItem_KnownHash(m, mA, dE, mB)
	a = m.M
	if bi == 0 {
		goto cP
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < f1 {
		af = bi
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = f1 + 1
	af = bi
aQ:
	mF = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[190])))
	mG = *(*int32)(unsafe.Add(a, uint32(af)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if f5 == 0 {
		goto cQ
	}
	mH = m.T0[f5].(func(*base.Module, int32, int32) int32)(m, af, f4)
	a = m.M
	ag = mH
cR:
	f6 = 236
	if ag != 0 {
		goto cS
	}
	f7 = 0
	je = f6
	jf = f7
	jg = af
	jh = f7
cT:
	ji = je
	jj = jf
	jk = jg
	jl = jh
	jm = 0
cU:
	jn = U
	jo = T
	jp = ji
	jq = jj
	jr = jk
	js = jl
	jt = jm
	ju = 0
cV:
	bC = q
	bD = d
	aM = f
	bE = c
	bF = i
	bG = h
	bH = jn
	bI = jo
	bJ = k
	bK = l
	bL = jp
	bM = jq
	bN = jr
	aE = js
	bO = jt
	bP = ju
r:
	jU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < jU {
		goto aR
	}
	jV = jU + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = jV
	if jV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aR:
	if aE == 0 {
		goto ad
	}
	jW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jW {
		goto ad
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = jX
	if jX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ad:
	jY = bC
	jZ = bD
	j0 = bE
	j1 = bF
	j2 = bG
	j3 = bH
	j4 = bI
	j5 = bJ
	j6 = bK
	j7 = bL
	bQ = bM
	bR = bN
	bS = bP
	bT = bO
cW:
	if bQ == 0 {
		goto ae
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < j8 {
		goto ae
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = j9
	if j9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ae:
	if bR == 0 {
		goto af
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ka {
		goto af
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = kb
	if kb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
af:
	if bT == 0 {
		goto ag
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < kc {
		goto ag
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = kd
	if kd != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ag:
	if bS == 0 {
		goto ah
	}
	ke = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ke {
		goto ah
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = kf
	if kf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
ah:
	kg = m.G1
	Fn8996(m, kg+11030, j7, kg+2734)
	a = m.M
	cF = 0
	aT = jY
	aU = jZ
	cG = j0
	aV = j1
	aW = j2
	aX = j3
	aY = j4
	aZ = j5
	a0 = j6
	goto aD
a:
	cE = 0
	if B == cE {
		jY = z
		jZ = A
		j0 = C
		j1 = D
		j2 = E
		j3 = F
		j4 = G
		j5 = H
		j6 = I
		j7 = J
		bQ = K
		bR = L
		bS = cE
		bT = N
		goto cW
	}
	bC = z
	bD = A
	aM = B
	bE = C
	bF = D
	bG = E
	bH = F
	bI = G
	bJ = H
	bK = I
	bL = J
	bM = K
	bN = L
	aE = cE
	bO = N
	bP = cE
	goto r
d:
	ee = 0
	jS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < jS {
		z = am
		A = an
		B = ao
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = au
		I = av
		J = aw
		K = ax
		L = ay
		N = ee
		goto a
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = jT
	if jT != 0 {
		z = am
		A = an
		B = ao
		C = ap
		D = aq
		E = ar
		F = as
		G = at
		H = au
		I = av
		J = aw
		K = ax
		L = ay
		N = ee
		goto a
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	z = am
	A = an
	B = ao
	C = ap
	D = aq
	E = ar
	F = as
	G = at
	H = au
	I = av
	J = aw
	K = ax
	L = ay
	N = ee
	goto a
aS:
	if 1073741823 < dr {
		b6 = b3
		f = b4
		a9 = b5
		goto Y
	}
	e4 = dr + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = e4
	if e4 != 0 {
		b6 = b3
		f = b4
		a9 = b5
		goto Y
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	b6 = b3
	f = b4
	a9 = b5
	goto Y
cC:
	e1 = 224
	e2 = 0
	b2 = m.Env.PyObject_GetIter(m, O)
	a = m.M
	if b2 != 0 {
		goto cX
	}
	aa = 0
	al = O
	am = aa
	an = aa
	ao = aa
	ap = v
	aq = aa
	ar = aa
	as = aa
	at = aa
	au = aa
	av = aa
	aw = e1
	ax = e2
	ay = aa
	goto d
cD:
	eZ = eY + 1
	*(*int32)(unsafe.Add(a, uint32(O))) = eZ
	e0 = 0
	b3 = e0
	dr = eZ
	b4 = O
	b5 = e0
	goto aS
cX:
	lX = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(lX)+112))
	if e3 == 0 {
		ae = 0
		al = O
		am = ae
		an = ae
		ao = b2
		ap = v
		aq = ae
		ar = ae
		as = ae
		at = ae
		au = ae
		av = ae
		aw = e1
		ax = e2
		ay = ae
		goto d
	}
	lY = *(*int32)(unsafe.Add(a, uint32(O)))
	b3 = -1
	dr = lY
	b4 = b2
	b5 = e3
	goto aS
aT:
	al = jK
	am = jL
	an = jM
	ao = f
	ap = c
	aq = jN
	ar = jO
	as = U
	at = T
	au = k
	av = l
	aw = jP
	ax = jQ
	ay = jR
	goto d
ai:
	jK = o
	jL = P
	jM = Q
	jN = R
	jO = S
	jP = ec
	jQ = ed
	jR = 0
	goto aT
aU:
	bC = P
	bD = Q
	aM = jD
	bE = c
	bF = R
	bG = S
	bH = U
	bI = T
	bJ = k
	bK = l
	bL = jE
	bM = jF
	bN = jG
	aE = jH
	bO = jI
	bP = jJ
	goto r
aV:
	jD = jx
	jE = jy
	jF = jz
	jG = jA
	jH = jB
	jI = jC
	jJ = 0
	goto aU
s:
	jv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jv {
		goto aW
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jw
	if jw != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aW:
	oL = Fn9094(m)
	a = m.M
	if oL != 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = cA
	oM = m.G1
	oN = m.G35
	oO = *(*int32)(unsafe.Add(a, uint32(oN)))
	oP = m.Env.PyErr_Format(m, oO, oM+44210, b+208)
	a = m.M
cY:
	jx = f
	jy = 223
	jz = cD
	jA = cC
	jB = aO
	jC = 0
	goto aV
t:
	je = cx
	jf = cy
	jg = 0
	jh = cz
	goto cT
aj:
	cx = ea
	cy = 0
	cz = eb
	goto t
aX:
	ea = 236
	eb = 0
	goto aj
ak:
	jK = t
	jL = q
	jM = d
	jN = i
	jO = h
	jP = d8
	jQ = d9
	jR = 0
	goto aT
aY:
	i9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < i9 {
		goto aZ
	}
	ja = i9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ja
	if ja != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
aZ:
	jb = 236
	d7 = 0
	oH = Fn9094(m)
	a = m.M
	if oH == d7 {
		goto cZ
	}
	cx = jb
	cy = aB
	cz = d7
	goto t
u:
	cw = 0
	bC = q
	bD = d
	aM = f
	bE = cv
	bF = i
	bG = h
	bH = g
	bI = j
	bJ = k
	bK = l
	bL = 239
	bM = cw
	bN = cw
	aE = dO
	bO = cw
	bP = cw
	goto r
v:
	d6 = 0
	jn = g
	jo = j
	jp = cs
	jq = ct
	jr = d6
	js = cu
	jt = d6
	ju = d6
	goto cV
a0:
	cs = i7
	ct = gk
	cu = 0
	goto v
a1:
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = k
	I = l
	J = dQ
	K = hx
	L = 0
	N = r
	goto a
a2:
	cr = 0
	if d1 == cr {
		z = n
		A = d
		B = f
		C = p
		D = i
		E = h
		F = g
		G = j
		H = d2
		I = d3
		J = d4
		K = d5
		L = cr
		N = cr
		goto a
	}
	al = d1
	am = n
	an = d
	ao = f
	ap = p
	aq = i
	ar = h
	as = g
	at = j
	au = d2
	av = d3
	aw = d4
	ax = d5
	ay = cr
	goto d
a3:
	i3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < i3 {
		goto a4
	}
	i4 = i3 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = i4
	if i4 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a4:
	oD = Fn9094(m)
	a = m.M
	if oD != 0 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i2
	i5 = m.G1
	if aJ != 0 {
		goto c1
	}
	i6 = 21592
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = i5 + i6
	oE = m.G35
	oF = *(*int32)(unsafe.Add(a, uint32(oE)))
	oG = m.Env.PyErr_Format(m, oF, i5+44210, b+112)
	a = m.M
c0:
	d1 = aJ
	d2 = k
	d3 = l
	d4 = 255
	d5 = 0
	goto a2
a5:
	i1 = 0
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = ai
	I = x
	J = i0
	K = i1
	L = ci
	N = i1
	goto a
w:
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = Y
	I = x
	J = cp
	K = cq
	L = 0
	N = u
	goto a
c3:
	iW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iW {
		goto a6
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iX
	if iX != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
a6:
	oz = Fn9094(m)
	a = m.M
	if oz != 0 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iV
	iY = m.G1
	if aL != 0 {
		goto c5
	}
	iZ = 21592
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iY + iZ
	oA = m.G35
	oB = *(*int32)(unsafe.Add(a, uint32(oA)))
	oC = m.Env.PyErr_Format(m, oB, iY+44210, b+64)
	a = m.M
c4:
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = Y
	I = x
	J = iz
	K = 0
	L = aL
	N = 0
	goto a
a7:
	b8 = 0
	jx = fe
	jy = ff
	jz = b8
	jA = b8
	jB = b8
	jC = b8
	goto aV
p:
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fb {
		goto a8
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fc
	if fc != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	l9 = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[191])))
	dw = m.Env.PyUnicode_Join(m, ma, w)
	a = m.M
	if dw != 0 {
		goto c7
	}
	kh = 270
	ki = P
	kj = Q
	kk = c
	kl = R
	km = S
	kn = U
	ko = T
	kp = k
	kq = l
	goto co
cE:
	e9 = m.T0[a9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if e9 != 0 {
		o = e9
		ba = ab
		goto cG
	}
	fa = m.Env.PyErr_Occurred(m)
	a = m.M
	if fa == 0 {
		goto p
	}
	l6 = m.G30
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)))
	l8 = Fn9088(m, fa, l7)
	a = m.M
	if l8 != 0 {
		goto c8
	}
	fe = f
	ff = 224
	goto a7
aH:
	*(*int32)(unsafe.Add(a, uint32(du))) = e8 + 1
	dv = du
	goto aI
cF:
	if e5 <= ab {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(f+16+ab<<2)))
	e7 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < e7 {
		dv = dt
		goto aI
	}
	du = dt
	e8 = e7
	goto aH
c8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
c7:
	b7 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b7 == 0 {
		fe = dw
		ff = 270
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(b7)+16)) = dw
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fd + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b7)+20)) = c
	cF = b7
	aT = P
	aU = Q
	cG = c
	aV = R
	aW = S
	aX = U
	aY = T
	aZ = k
	a0 = l
	goto aD
aM:
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
	d = fI
	i = fJ
	h = fK
	q = fL
	goto q
da:
	fC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fC {
		goto a9
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fD
	if fD != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a9:
	mn = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(mo)+112))
	aO = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aO != 0 {
		goto db
	}
	dD = 0
	cA = mn + 21592
	cB = dD
	cC = dD
	cD = dD
	goto s
ba:
	ec = 223
	ed = 0
	goto ai
cI:
	y = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if y != 0 {
		goto da
	}
	goto ba
aK:
	*(*int32)(unsafe.Add(a, uint32(dC))) = fy + 1
	bc = fw
	bd = fx
	be = dC
	bf = fz
	goto aL
dc:
	cc = *(*int32)(unsafe.Add(a, uint32(o)+16))
	fs = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < fs {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = fs + 1
dd:
	cd = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ft = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ft {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = ft + 1
de:
	ce = *(*int32)(unsafe.Add(a, uint32(o)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fu {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = fu + 1
df:
	dB = *(*int32)(unsafe.Add(a, uint32(o)+28))
	fv = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741824 <= fv {
		bc = cc
		bd = ce
		be = dB
		bf = cd
		goto aL
	}
	fw = cc
	fx = ce
	dC = dB
	fy = fv
	fz = cd
	goto aK
aJ:
	if bb < 5 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 4
	mg = m.G1
	mh = m.G35
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	mj = m.Env.PyErr_Format(m, mi, mg+102482, b+176)
	a = m.M
	goto ba
cH:
	fo = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if fo == 4 {
		goto dc
	}
	bb = fo
	goto aJ
dg:
	dA = 0
	fp = 223
	if bb < dA {
		ec = fp
		ed = dA
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bb
	fq = m.G1
	if bb == 1 {
		goto dh
	}
	fr = 21592
di:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fq + fr
	mk = m.G35
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_Format(m, ml, fq+44210, b+192)
	a = m.M
	ec = fp
	ed = dA
	goto ai
dh:
	fr = 102944
	goto di
db:
	mp = m.G1
	fE = 0
	aI = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aI == 0 {
		cA = mp + 102944
		cB = 1
		cC = fE
		cD = 0
		goto s
	}
	mq = m.G1
	aP = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if aP == 0 {
		cA = mq + 21592
		cB = 2
		cC = fE
		cD = aI
		goto s
	}
	mr = m.G1
	bh = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bh == 0 {
		cA = mr + 21592
		cB = 3
		cC = aP
		cD = aI
		goto s
	}
	ms = m.T0[bg].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	mt = Fn9093(m, ms, 4)
	a = m.M
	if !(0 <= mt) {
		jD = f
		jE = 223
		jF = aI
		jG = aP
		jH = aO
		jI = bh
		jJ = y
		goto aU
	}
	fF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fF {
		d = aO
		i = aP
		h = bh
		q = aI
		goto q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fG
	if fG != 0 {
		d = aO
		i = aP
		h = bh
		q = aI
		goto q
	}
	fH = y
	fI = aO
	fJ = aP
	fK = bh
	fL = aI
	goto aM
cM:
	fU = 0
	fV = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if fU <= fV {
		fW = fV
		goto cN
	}
	ea = 227
	eb = fU
	goto aj
aP:
	mz = m.Env.PyList_Append(m, w, d)
	a = m.M
	if mz != -1 {
		goto aO
	}
	ea = 228
	eb = 0
	goto aj
cP:
	f2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f2 == 0 {
		goto dj
	}
	mC = m.G17
	mD = *(*int32)(unsafe.Add(a, uint32(mC)))
	mE = m.Env.PyErr_GivenExceptionMatches(m, f2, mD)
	a = m.M
	if mE == 0 {
		goto aX
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dj:
	f3 = Fn8999(m, dE)
	a = m.M
	if f3 == 0 {
		goto aX
	}
	af = f3
	goto aQ
cQ:
	mI = m.Env.PyObject_GetAttr(m, af, f4)
	a = m.M
	ag = mI
	goto cR
cS:
	f8 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < f8 {
		goto bb
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = f9
	if f9 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bb:
	mJ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	mK = m.G28
	if mJ == mK {
		goto dk
	}
	ge = -2147483647
	bj = ag
	aQ = 0
	gf = b + 260
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aQ
	t = Fn8991(m, bj, gf, ge)
	a = m.M
	if aQ == 0 {
		goto al
	}
	gg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < gg {
		goto al
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = gh
	if gh != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
al:
	gi = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < gi {
		goto bc
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = gj
	if gj != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bc:
	gk = 0
	if t != 0 {
		goto dm
	}
	cx = f6
	cy = gk
	cz = 0
	goto t
dk:
	dF = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	ga = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ga {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = ga + 1
dn:
	gb = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < gb {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = gb + 1
do:
	gc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < gc {
		goto bd
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = gd
	if gd != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bd:
	ge = 2
	bj = dF
	aQ = dG
	gf = b + 256
	goto dl
dm:
	gl = *(*int32)(unsafe.Add(a, uint32(t)+4))
	mL = m.G29
	if gl == mL {
		goto dp
	}
	mM = m.G12
	if gl != mM {
		goto dq
	}
	gm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gm != 2 {
		bk = gm
		goto be
	}
	gn = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gp {
		gq = gn
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gp + 1
	mN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	gq = mN
dr:
	dH = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(dH)))
	if gr <= 1073741823 {
		gy = gr
		gz = cg
		dK = dH
		goto bf
	}
	bl = cg
	bm = dH
bg:
	gA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gA {
		g = bl
		j = bm
		goto x
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gB
	if gB == 0 {
		gH = t
		gI = bl
		gJ = bm
		goto bh
	}
	g = bl
	j = bm
x:
	if U == 0 {
		goto am
	}
	gK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gK {
		goto am
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gL
	if gL != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	if T == 0 {
		goto an
	}
	gM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gM {
		goto an
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gN
	if gN != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
an:
	mY = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[191])))
	mZ = m.G5
	if bo != mZ {
		goto ds
	}
	m0 = m.G5
	if g != m0 {
		goto y
	}
ao:
	nn = m.G24
	if c != nn {
		goto dt
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = dO
	no = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = np
	nq = m.G35
	nr = *(*int32)(unsafe.Add(a, uint32(nq)))
	bq = Fn8991(m, nr, b+260, -2147483647)
	a = m.M
	ns = m.G24
	if bq == dO {
		cv = ns
		goto u
	}
	Fn9071(m, bq)
	a = m.M
	g4 = *(*int32)(unsafe.Add(a, uint32(bq)))
	nt = m.G24
	if 1073741823 < g4 {
		cv = nt
		goto u
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = g5
	nu = m.G24
	if g5 != 0 {
		cv = nu
		goto u
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	nv = m.G24
	cv = nv
	goto u
bh:
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
	g = gI
	j = gJ
	goto x
du:
	gC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gC {
		goto bi
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = gD
	if gD != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
bi:
	mV = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(mV)+112))
	aB = m.T0[dL].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if aB != 0 {
		goto dv
	}
	i8 = 0
	goto aY
bj:
	d8 = 236
	d9 = 0
	goto ak
dq:
	V = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if V != 0 {
		goto du
	}
	goto bj
bf:
	*(*int32)(unsafe.Add(a, uint32(dK))) = gy + 1
	bl = gz
	bm = dK
	goto bg
dw:
	ch = *(*int32)(unsafe.Add(a, uint32(t)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gw {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gw + 1
dx:
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741824 <= gx {
		bl = ch
		bm = dJ
		goto bg
	}
	gy = gx
	gz = ch
	dK = dJ
	goto bf
be:
	if bk < 3 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	mO = m.G1
	mP = m.G35
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	mR = m.Env.PyErr_Format(m, mQ, mO+102482, b+128)
	a = m.M
	goto bj
dp:
	gs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if gs == 2 {
		goto dw
	}
	bk = gs
	goto be
dy:
	dI = 0
	gt = 236
	if bk < dI {
		d8 = gt
		d9 = dI
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	gu = m.G1
	if bk == 1 {
		goto dz
	}
	gv = 21592
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gu + gv
	mS = m.G35
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	mU = m.Env.PyErr_Format(m, mT, gu+44210, b+144)
	a = m.M
	d8 = gt
	d9 = dI
	goto ak
dz:
	gv = 102944
	goto dA
dv:
	bn = m.T0[dL].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	if bn == 0 {
		i8 = 1
		goto aY
	}
	gE = 0
	mW = m.T0[dL].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	mX = Fn9093(m, mW, 2)
	a = m.M
	if !(gE <= mX) {
		ji = 236
		jj = aB
		jk = V
		jl = gE
		jm = bn
		goto cU
	}
	gF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gF {
		g = aB
		j = bn
		goto x
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gG
	if gG != 0 {
		g = aB
		j = bn
		goto x
	}
	gH = V
	gI = aB
	gJ = bn
	goto bh
g:
	hm = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hm {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hm + 1
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = n
	nK = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	r = m.Env.PyObject_VectorcallMethod(m, nL, b+256, int32(-2147483644), int32(0))
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hn {
		goto bk
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ho
	if ho != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bk:
	dQ = 255
	ci = 0
	if r != 0 {
		goto dC
	}
	hp = 0
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = k
	I = l
	J = dQ
	K = hp
	L = ci
	N = hp
	goto a
bl:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = hk
	p = hl
	goto g
bm:
	if gS != 0 {
		goto ao
	}
	na = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(na)+87)))
	if nb&1 != 0 {
		goto dD
	}
	n = q
	p = c
	goto g
y:
	gO = 237
	ah = m.Env.PyObject_RichCompare(m, g, bo, int32(2))
	a = m.M
	if ah == 0 {
		i7 = gO
		goto a0
	}
	m5 = m.G23
	if ah == m5 {
		goto bn
	}
	m6 = m.G24
	if ah == m6 {
		goto bn
	}
	m7 = m.G5
	if ah != m7 {
		goto dE
	}
bn:
	m8 = m.G23
	dN = base.B2i32(ah == m8)
dF:
	gP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < gP {
		goto bo
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = gQ
	if gQ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	gR = 0
	if gR <= dN {
		gS = dN
		goto bm
	}
	cs = gO
	ct = 0
	cu = gR
	goto v
ds:
	dM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	m1 = m.G22
	if dM == m1 {
		goto y
	}
	m2 = m.G25
	if dM != m2 {
		goto dG
	}
	if g == bo {
		goto ao
	}
	goto y
dG:
	m3 = m.G11
	if dM != m3 {
		goto y
	}
	if g == bo {
		goto ao
	}
	m4 = m.Env.PyUnicode_Equal(m, g, bo)
	a = m.M
	gS = base.B2i32(m4 != 0)
	goto bm
dE:
	m9 = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	dN = m9
	goto dF
dD:
	nc = m.G23
	if c == nc {
		goto bp
	}
	nd = m.G24
	if c == nd {
		goto bp
	}
	ne = m.G5
	if c != ne {
		goto dH
	}
bp:
	nf = m.G23
	gV = base.B2i32(c == nf)
dI:
	if gV == 0 {
		goto dJ
	}
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = gW
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = nh
	ni = m.G35
	nj = *(*int32)(unsafe.Add(a, uint32(ni)))
	bp = Fn8991(m, nj, b+260, -2147483647)
	a = m.M
	if bp != 0 {
		goto dK
	}
	cs = 246
	ct = 0
	cu = gW
	goto v
dH:
	gT = 0
	gU = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if gT <= gU {
		gV = gU
		goto dI
	}
	cs = 245
	ct = 0
	cu = gT
	goto v
ap:
	g3 = 0
	z = q
	A = d
	B = f
	C = c
	D = i
	E = h
	F = g
	G = j
	H = k
	I = l
	J = 246
	K = 0
	L = g3
	N = g3
	goto a
dJ:
	nk = m.G24
	gZ = *(*int32)(unsafe.Add(a, uint32(nk)))
	if 1073741823 < gZ {
		goto dL
	}
	nl = m.G24
	*(*int32)(unsafe.Add(a, uint32(nl))) = gZ + 1
dL:
	g0 = *(*int32)(unsafe.Add(a, uint32(c)))
	nm = m.G24
	if g0 <= 1073741823 {
		goto dM
	}
	n = q
	p = nm
	goto g
dK:
	Fn9071(m, bp)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < gX {
		goto ap
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = gY
	if gY != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto ap
dM:
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g1
	g2 = m.G24
	if g1 != 0 {
		n = q
		p = g2
		goto g
	}
	hk = q
	hl = g2
	goto bl
dt:
	nw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nx = m.G11
	if nw != nx {
		goto dN
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g6 {
		aC = c
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g6 + 1
	aC = c
bq:
	if aC != 0 {
		goto dO
	}
	i7 = 242
	goto a0
dN:
	ny = m.Env.PyObject_Str(m, c)
	a = m.M
	aC = ny
	goto bq
dO:
	br = m.Env.PyNumber_Add(m, aC, q)
	a = m.M
	if br == 0 {
		g7 = 0
		al = aC
		am = q
		an = d
		ao = f
		ap = c
		aq = i
		ar = h
		as = g
		at = j
		au = k
		av = l
		aw = 242
		ax = g7
		ay = g7
		goto d
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < g8 {
		goto br
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = g9
	if g9 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
br:
	ha = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ha {
		goto bs
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hb
	if hb != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bs:
	hc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nz = m.G25
	nA = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[195])))
	if hc != nz {
		goto dP
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dP&1 == 0 {
		goto dQ
	}
	hd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hd {
		bt = aR
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = hd + 1
	bt = aR
bt:
	hi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hi {
		n = br
		p = bt
		goto g
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hj
	if hj != 0 {
		n = br
		p = bt
		goto g
	}
	hk = br
	hl = bt
	goto bl
h:
	if aS != 0 {
		bt = aS
		goto bt
	}
	bs = 0
	bC = br
	bD = d
	aM = f
	bE = c
	bF = i
	bG = h
	bH = g
	bI = j
	bJ = k
	bK = l
	bL = 243
	bM = bs
	bN = bs
	aE = bs
	bO = bs
	bP = bs
	goto r
dR:
	hg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if he != 0 {
		goto dS
	}
	hh = hg
dT:
	nJ = m.Env.PyLong_FromLong(m, hh+1)
	a = m.M
	aS = nJ
	goto h
dP:
	nG = m.G22
	if hc != nG {
		goto dU
	}
	o1 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	nH = m.Env.PyFloat_FromDouble(m, base.F64_add(o1, float64(1)))
	a = m.M
	aS = nH
	goto h
dQ:
	he = dP & 2
	hf = int32(uint32(dP) >> 3)
	if hf == 1 {
		goto dR
	}
	if hf != 2 {
		goto dV
	}
	oX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	oY = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	lf = oX<<30 | oY
	if he != 0 {
		goto dW
	}
	lg = lf
dX:
	nB = m.Env.PyLong_FromLongLong(m, lg+1)
	a = m.M
	aS = nB
	goto h
dV:
	nC = m.G25
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+48))
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	nF = m.T0[nE].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	aS = nF
	goto h
dW:
	lg = 0 - lf
	goto dX
dU:
	nI = m.Env.PyNumber_InPlaceAdd(m, c, aR)
	a = m.M
	aS = nI
	goto h
dS:
	hh = 0 - hg
	goto dT
dC:
	hq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	nM = m.G29
	if hq == nM {
		goto dY
	}
	nN = m.G12
	if hq != nN {
		goto dZ
	}
	hr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hr != 2 {
		bu = hr
		goto bu
	}
	hs = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(hs)))
	ht = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ht {
		hu = hs
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = ht + 1
	nO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	hu = nO
d0:
	dR = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(dR)))
	if hv <= 1073741823 {
		hC = cj
		hD = hv
		dT = dR
		goto bv
	}
	bv = cj
	bw = dR
bw:
	hE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hE {
		ai = bv
		x = bw
		goto z
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hF
	if hF == 0 {
		hK = bv
		hL = bw
		hM = r
		goto bx
	}
	ai = bv
	x = bw
z:
	if k == 0 {
		goto aq
	}
	hN = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hN {
		goto aq
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hO
	if hO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aq:
	if l == 0 {
		goto ar
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hP {
		goto ar
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hQ
	if hQ != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ar:
	hR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hR {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = hR + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = x
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = aF
	cl = m.Env.PyObject_VectorcallMethod(m, n0, b+256, int32(-2147483646), int32(0))
	a = m.M
	hS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < hS {
		goto by
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = hT
	if hT != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
by:
	if cl != 0 {
		goto d2
	}
	i0 = 256
	goto a5
bx:
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
	ai = hK
	x = hL
	goto z
d3:
	hG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hG {
		goto bz
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = hH
	if hH != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bz:
	nW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(nW)+112))
	aJ = m.T0[dU].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	if aJ != 0 {
		goto d4
	}
	i2 = 0
	goto a3
bA:
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = k
	I = l
	J = dQ
	K = 0
	L = ci
	N = r
	goto a
dZ:
	W = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if W != 0 {
		goto d3
	}
	goto bA
bv:
	*(*int32)(unsafe.Add(a, uint32(dT))) = hD + 1
	bv = hC
	bw = dT
	goto bw
d5:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hA {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = hA + 1
d6:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	hB = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741824 <= hB {
		bv = ck
		bw = dS
		goto bw
	}
	hC = ck
	hD = hB
	dT = dS
	goto bv
bu:
	if bu < 3 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	nP = m.G1
	nQ = m.G35
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)))
	nS = m.Env.PyErr_Format(m, nR, nP+102482, b+80)
	a = m.M
	goto bA
dY:
	hw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hw == 2 {
		goto d5
	}
	bu = hw
	goto bu
d7:
	hx = 0
	if bu < hx {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bu
	hy = m.G1
	if bu == 1 {
		goto d8
	}
	hz = 21592
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hy + hz
	nT = m.G35
	nU = *(*int32)(unsafe.Add(a, uint32(nT)))
	nV = m.Env.PyErr_Format(m, nU, hy+44210, b+96)
	a = m.M
	goto a1
d8:
	hz = 102944
	goto d9
d4:
	bx = m.T0[dU].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	if bx == 0 {
		i2 = 1
		goto a3
	}
	nX = m.T0[dU].(func(*base.Module, int32) int32)(m, W)
	a = m.M
	nY = Fn9093(m, nX, 2)
	a = m.M
	if !(0 <= nY) {
		al = aJ
		am = n
		an = d
		ao = f
		ap = p
		aq = i
		ar = h
		as = g
		at = j
		au = k
		av = l
		aw = 255
		ax = bx
		ay = W
		goto d
	}
	hI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hI {
		ai = aJ
		x = bx
		goto z
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hJ
	if hJ != 0 {
		ai = aJ
		x = bx
		goto z
	}
	hK = aJ
	hL = bx
	hM = W
	goto bx
d2:
	hU = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < hU {
		goto bB
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = hV
	if hV != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bB:
	hW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hW {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = hW + 1
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ai
	n1 = m.G1
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	Y = m.Env.PyObject_VectorcallMethod(m, n2, b+256, int32(-2147483645), int32(0))
	a = m.M
	hX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < hX {
		goto bC
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = hY
	if hY != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bC:
	if Y == 0 {
		i0 = 259
		goto a5
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hZ {
		goto bD
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = h0
	if h0 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bD:
	h1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h1 {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h1 + 1
eb:
	h2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	n3 = m.G25
	n4 = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[195])))
	if h2 != n3 {
		goto ec
	}
	dV = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if dV&1 == 0 {
		goto ed
	}
	n5 = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	Z = n5
i:
	if Z != 0 {
		goto ee
	}
	z = n
	A = d
	B = f
	C = p
	D = i
	E = h
	F = g
	G = j
	H = Y
	I = x
	J = 264
	K = e
	L = ci
	N = 0
	goto a
ef:
	h6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if h4 != 0 {
		goto eg
	}
	h7 = h6
eh:
	oe = m.Env.PyLong_FromLong(m, h7+-1)
	a = m.M
	Z = oe
	goto i
ec:
	ob = m.G22
	if h2 != ob {
		goto ei
	}
	o2 = *(*float64)(unsafe.Add(a, uint32(s)+8))
	oc = m.Env.PyFloat_FromDouble(m, base.F64_add(o2, float64(-1)))
	a = m.M
	Z = oc
	goto i
ed:
	h4 = dV & 2
	h5 = int32(uint32(dV) >> 3)
	if h5 == 1 {
		goto ef
	}
	if h5 != 2 {
		goto ej
	}
	oZ = int64(*(*uint32)(unsafe.Add(a, uint32(s)+16)))
	o0 = int64(*(*uint32)(unsafe.Add(a, uint32(s)+12)))
	lh = oZ<<30 | o0
	if h4 != 0 {
		goto ek
	}
	li = lh
el:
	n6 = m.Env.PyLong_FromLongLong(m, li+-1)
	a = m.M
	Z = n6
	goto i
ej:
	n7 = m.G25
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+48))
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+4))
	oa = m.T0[n9].(func(*base.Module, int32, int32) int32)(m, s, h3)
	a = m.M
	Z = oa
	goto i
ek:
	li = 0 - lh
	goto el
ei:
	od = m.Env.PyNumber_Subtract(m, s, h3)
	a = m.M
	Z = od
	goto i
eg:
	h7 = 0 - h6
	goto eh
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ez
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = eA
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	of = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[198])))
	if aK != 0 {
		goto em
	}
	ih = Z
	ii = e
en:
	d1 = ih
	d2 = Y
	d3 = x
	d4 = 262
	d5 = ii
	goto a2
eo:
	ij = *(*int32)(unsafe.Add(a, uint32(u)+4))
	oi = m.G29
	if ij == oi {
		goto ep
	}
	oj = m.G12
	if ij != oj {
		goto eq
	}
	ik = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ik != 2 {
		by = ik
		goto bE
	}
	il = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < im {
		in = il
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = im + 1
	ok = *(*int32)(unsafe.Add(a, uint32(u)+12))
	in = ok
er:
	dW = *(*int32)(unsafe.Add(a, uint32(in)+4))
	io = *(*int32)(unsafe.Add(a, uint32(dW)))
	if io <= 1073741823 {
		iv = cm
		dZ = dW
		iw = io
		goto bF
	}
	bz = cm
	bA = dW
bG:
	ix = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ix {
		aj = bz
		aD = bA
		goto A
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iy
	if iy == 0 {
		iE = bz
		iF = bA
		iG = u
		goto bH
	}
	aj = bz
	aD = bA
A:
	iH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < iH {
		goto bI
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = iI
	if iI != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bI:
	iJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < iJ {
		goto bJ
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = iK
	if iK != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bJ:
	iL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iL {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = iL + 1
es:
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = Y
	ov = m.G1
	ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = e
	ak = m.Env.PyObject_VectorcallMethod(m, ow, b+256, int32(-2147483645), int32(0))
	a = m.M
	iM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < iM {
		goto bK
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = iN
	if iN != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bK:
	if ak != 0 {
		goto et
	}
	iO = 0
	iR = iO
	iS = iO
eu:
	z = n
	A = d
	B = f
	C = aD
	D = aj
	E = h
	F = g
	G = j
	H = Y
	I = x
	J = 268
	K = 0
	L = iR
	N = iS
	goto a
em:
	h8 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < h8 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = h8 + 1
ev:
	og = m.G1
	oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[200])))
	u = m.Env.PyObject_VectorcallMethod(m, oh, b+256, int32(-2147483642), aK)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h9 {
		goto bL
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ia
	if ia != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bL:
	ib = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ib {
		goto bM
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ic
	if ic != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bM:
	id = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < id {
		goto bN
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = ie
	if ie != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bN:
	if u != 0 {
		goto eo
	}
	ig = 0
	ih = ig
	ii = ig
	goto en
bO:
	goto c3
bH:
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
	aj = iE
	aD = iF
	goto A
eq:
	iz = 262
	X = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if X != 0 {
		goto ew
	}
	cp = iz
	cq = 0
	goto w
bF:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = iw + 1
	bz = iv
	bA = dZ
	goto bG
ex:
	cn = *(*int32)(unsafe.Add(a, uint32(u)+16))
	it = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < it {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = it + 1
ey:
	dY = *(*int32)(unsafe.Add(a, uint32(u)+20))
	iu = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741824 <= iu {
		bz = cn
		bA = dY
		goto bG
	}
	iv = cn
	dZ = dY
	iw = iu
	goto bF
bE:
	if by < 3 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ol = m.G1
	om = m.G35
	on = *(*int32)(unsafe.Add(a, uint32(om)))
	oo = m.Env.PyErr_Format(m, on, ol+102482, b+32)
	a = m.M
	cp = 262
	cq = 0
	goto w
ep:
	ip = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ip == 2 {
		goto ex
	}
	by = ip
	goto bE
ez:
	dX = 0
	iq = 262
	if by < dX {
		cp = iq
		cq = dX
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = by
	ir = m.G1
	if by == 1 {
		goto eA
	}
	is = 21592
eB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ir + is
	op = m.G35
	oq = *(*int32)(unsafe.Add(a, uint32(op)))
	or = m.Env.PyErr_Format(m, oq, ir+44210, b+48)
	a = m.M
	cp = iq
	cq = dX
	goto w
eA:
	is = 102944
	goto eB
ew:
	iA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < iA {
		goto bP
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = iB
	if iB != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bP:
	os = *(*int32)(unsafe.Add(a, uint32(X)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(os)+112))
	aL = m.T0[d0].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if aL == 0 {
		iV = 0
		goto bO
	}
	bB = m.T0[d0].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	if bB == 0 {
		iV = 1
		goto bO
	}
	ot = m.T0[d0].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	ou = Fn9093(m, ot, 2)
	a = m.M
	if !(0 <= ou) {
		al = bB
		am = n
		an = d
		ao = f
		ap = p
		aq = i
		ar = h
		as = g
		at = j
		au = Y
		av = x
		aw = 262
		ax = X
		ay = aL
		goto d
	}
	iC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iC {
		aj = aL
		aD = bB
		goto A
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iD
	if iD != 0 {
		aj = aL
		aD = bB
		goto A
	}
	iE = aL
	iF = bB
	iG = X
	goto bH
bQ:
	iT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iT {
		ab = ba
		P = n
		c = aD
		Q = d
		R = aj
		S = h
		k = Y
		l = x
		T = j
		U = g
		goto o
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iU
	if iU != 0 {
		ab = ba
		P = n
		c = aD
		Q = d
		R = aj
		S = h
		k = Y
		l = x
		T = j
		U = g
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	ab = ba
	P = n
	c = aD
	Q = d
	R = aj
	S = h
	k = Y
	l = x
	T = j
	U = g
	goto o
et:
	iP = *(*int32)(unsafe.Add(a, uint32(w)+16))
	co = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if iP <= co {
		goto bR
	}
	if co <= iP>>1 {
		goto bR
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iQ {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = iQ + 1
eC:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = co + 1
	ox = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(ox+co<<2))) = ak
	goto bQ
bR:
	oy = m.Env.PyList_Append(m, w, ak)
	a = m.M
	if oy != -1 {
		goto bQ
	}
	iR = 0
	iS = ak
	goto eu
c5:
	iZ = 102944
	goto c6
c1:
	i6 = 102944
	goto c2
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = i8
	jc = m.G1
	if aB != 0 {
		goto eD
	}
	jd = 21592
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jc + jd
	oI = m.G35
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = m.Env.PyErr_Format(m, oJ, jc+44210, b+160)
	a = m.M
	cx = jb
	cy = aB
	cz = d7
	goto t
eD:
	jd = 102944
	goto eE
}
func Fn9470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var kn, b, W, ko, cm, cn, co, d2, cp, d3, cq, d4, cr, d5, cs, d6 int32
	var ct, d7, cu, d8, cv, d9, kp, kq, kr, ks, cw, ea, eb, kt, a6, ec int32
	var a7, ed, ku, ee, kv, ef, a8, eg, kw, eh, kx, ei, a9, ej, ky, ek int32
	var kz, el, ba, em, kA, en, kB, eo, bb, ep, kC, eq, kD, er, bc, es int32
	var kE, et, kF, eu, bd, ev, kG, ew, kH, ex, be, ey, kI, ez, kJ, cx int32
	var eA, cy, eB, cz, eC, cA, eD, cB, eE, cC, eF, cD, eG, cE, eH, kK int32
	var cF, eI, eJ, cG, cH, eK, kL, bf, eL, bg, eM, kM, eN, kN, eO, bh int32
	var eP, kO, eQ, kP, eR, bi, eS, kQ, eT, kR, eU, bj, eV, kS, eW, kT int32
	var eX, bk, eY, kU, eZ, kV, e0, bl, e1, kW, e2, kX, e3, bm, e4, kY int32
	var e5, kZ, e6, bn, e7, k0, e8, k1, aq, bo, k2, e9, fa, k3, k4, k5 int32
	var cI, cJ, bp, fb, fc, fd, fe, bq, br, bs, bt, bu, bv, bw, bx, ff int32
	var o, ar, as, at, cK, cL, j, cM, k, fg, cN, fh, by, fi, k6, fj int32
	var fk, J, k7, k8, fl, fm, fn, fo, fp, fq, c, fr, fs, ft, fu, fv int32
	var k9, cO, la, au, fw, fx, lb, lc, ld, fy, q, le, lf, cP, cQ, fz int32
	var fA, fB, fC, fD, av, X, fE, lg, d, fF, fG, fH, fI, C, bz, fJ int32
	var lh, li, fK, fL, cR, fM, lj, cS, cT, fN, lk, cU, bA, fO, ll, fP int32
	var bB, fQ, fR, aw, lm, ln, lo, lp, cV, fS, fT, lq, lr, ls, bC, fU int32
	var bD, fV, ax, fW, ay, fX, cW, cX, cY, cZ, fY, fZ, i, f0, f1, f2 int32
	var lt, lu, az, K, lv, L, lw, aA, lx, aB, f3, ly, lz, f4, f5, bE int32
	var bF, bG, bH, c0, f6, f7, c1, f8, f9, c2, ga, gb, c3, gc, lA, c4 int32
	var lB, aC, gd, ge, lC, lD, lE, gf, c5, c6, gg, lF, c7, lG, aD, gh int32
	var gi, lH, lI, lJ, gj, c8, N, lK, gk, lL, gl, lM, lN, n, aE, gm int32
	var gn, lO, aF, lP, lQ, c9, lR, lS, lT, r, lU, lV, lW, lX, lY, da int32
	var gp, gq, gr, lZ, aG, gs, gt, db, l4, l5, l6, l7, gu, gv, gw, l8 int32
	var l9, ma, mb, gx, gy, gz, gA, mc, dc, md, aH, gB, gC, me, mf, mg int32
	var gD, dd, O, mh, gE, mi, gF, mj, mk, P, gG, de, gH, gI, ml, df int32
	var gJ, gK, dg, gL, gM, mm, mn, gN, gO, gP, mo, dh, mp, aI, gQ, gR int32
	var mq, mr, ms, gS, di, Q, mt, gT, mu, gU, mv, mw, s, gV, gW, gX int32
	var gY, mx, my, bI, dj, gZ, g0, g1, g2, aJ, Y, g3, g4, mz, g5, g6 int32
	var g7, g8, g9, bJ, dk, ha, hb, R, mA, hc, mB, mC, hd, aK, mD, mE int32
	var mF, mG, aL, aM, he, bK, mH, dl, S, mI, hf, dm, hg, dn, hh, mJ int32
	var do, t, u, hi, mK, dp, mL, aN, hj, hk, mM, mN, mO, dq, T, mP int32
	var hl, mQ, hm, mR, mS, p, hn, ho, mT, mU, bL, dr, hp, hq, hr, hs int32
	var U, ht, hu, hv, mV, mW, D, hw, h, hx, hy, hz, hA, hB, ds, hC int32
	var hD, dt, hE, bM, mX, du, V, mY, hF, dv, hG, dw, hH, mZ, dx, v int32
	var w, m0, m1, m2, hI, dy, x, m3, m4, m5, hJ, dz, Z, hK, hL, hM int32
	var m6, hN, hO, m7, hP, m8, m9, hQ, hR, hS, na, dA, nb, aO, hT, hU int32
	var nc, nd, ne, dB, bN, bO, hV, hW, E, nf, ng, bP, bQ, hX, hY, hZ int32
	var h0, aP, h1, h2, h3, nh, ni, bR, h4, h5, h6, h7, h8, h9, ia, bS int32
	var ib, ic, id, ie, ig, ih, ii, ij, bT, ik, il, im, in, io, ip, aa int32
	var ab, dC, bU, iq, ir, bV, is, it, iu, iv, iw, nj, nk, bW, ix, iy int32
	var iz, iA, iB, ac, bX, bY, nl, nm, bZ, iC, iD, iE, iF, iG, iH, dD int32
	var aQ, iI, b0, iJ, iK, iL, iM, aR, iN, iO, F, G, H, I, b1, iP int32
	var iQ, iR, iS, iT, iU, aS, aT, aU, b2, iV, iW, b3, iX, iY, iZ, nn int32
	var no, i0, np, dE, nq, aV, i1, i2, nr, ns, nt, i3, y, nu, i4, nv int32
	var i5, nw, nx, l, aW, i6, i7, ny, aX, nz, nA, dF, nB, nC, nD, z int32
	var nE, nF, nG, nH, nI, dG, i8, i9, ja, nJ, aY, jb, jc, nK, nL, nM int32
	var nN, jd, je, jf, nO, nP, nQ, nR, b4, jg, jh, ji, nS, dH, nT, aZ int32
	var jj, jk, nU, nV, nW, jl, A, nX, jm, nY, jn, nZ, n0, B, jo, jp int32
	var jq, jr, n1, n2, dI, dJ, js, jt, ju, jv, ad, a0, jw, jx, n3, b5 int32
	var jy, jz, jA, jB, jC, jD, jE, ae, b6, b7, n4, n5, b8, jF, jG, jH int32
	var jI, jJ, jK, b9, af, ag, dK, dL, dM, dN, dO, dP, dQ, jL, ca, jM int32
	var jN, jO, jP, jQ, jR, cb, cc, dR, dS, cd, ce, a1, jS, jT, dT, n6 int32
	var n7, n8, n9, oa, e, f, g, dU, ah, ai, aj, ak, al, am, jU, dV int32
	var dW, an, dX, dY, ao, dZ, d0, ap, cf, jV, jW, jX, jY, jZ, j0, cg int32
	var j1, j2, ch, j3, j4, j5, j6, j7, ci, cj, a2, a3, j8, a4, j9, ka int32
	var kb, kc, kd, ke, kf, kg, kh, ki, d1, ck, kj, kk, kl, km int32
	var a5, ob, oc, od, oe, of, cl, og int64
	_, _, _, _, _, _, _, _ = k2, k5, k7, lp, ls, nm, n5, oa
	kn = m.G0
	b = kn - 192
	m.G0 = b
	a5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a5
	W = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ko
	ob = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[204])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = of
	if l3 == 0 {
		goto ah
	}
	cm = 0
	cn = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cn < cm {
		cI = cm
		goto ai
	}
	if cn == 0 {
		goto ah
	}
	switch l2 {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5:
		goto ao
	case 6:
		goto ap
	case 7:
		goto aq
	case 8:
		goto bB
	default:
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 59061
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq + 21592
	bo = 0
	k2 = base.B2i32(l2 < bo)
	if l2 < bo {
		goto bD
	}
	e9 = aq + 4913
bE:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e9
	if l2 < bo {
		goto bF
	}
	fa = 8
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fa
	k3 = m.G15
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = m.Env.PyErr_Format(m, k4, aq+102398, b)
	a = m.M
	cI = bo
ai:
	cJ = cI
bH:
	bp = *(*int32)(unsafe.Add(a, uint32(b+128+cJ)))
	if bp == 0 {
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < fb {
		goto o
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = fc
	if fc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
o:
	fd = cJ + 4
	if fd != 40 {
		cJ = fd
		goto bH
	}
	fe = m.G1
	Fn9284(m, fe+59052, 612, fe+2460)
	a = m.M
	km = 0
bI:
	m.G0 = b + 192
	return km
p:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cN
	fh = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[207])))
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[208])))
	if fi < 1 {
		goto ar
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(by)+16))
	if k6 != 32 {
		goto ar
	}
	fj = m.G1
	fk = fi + -1
	*(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[208]))) = fk
	J = *(*int32)(unsafe.Add(a, uint32(fj+941972+fk<<2)+2420))
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = cl
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = cl
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(J))) = cl
	k7 = m.Env.PyObject_Init(m, J, by)
	a = m.M
	m.Env.PyObject_GC_Track(m, J)
	a = m.M
	c = J
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	fr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fr {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = fr + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ar
	fs = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < fs {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = fs + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	ft = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ft {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = ft + 1
bM:
	fu = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fu {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fu + 1
bN:
	fv = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[209])))
	cO = *(*int32)(unsafe.Add(a, uint32(fv)+uint32(_consts[210])))
	la = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	au = m.Env.X_PyDict_GetItem_KnownHash(m, k9, cO, la)
	a = m.M
	if au == 0 {
		goto bO
	}
	fw = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fw {
		q = au
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fw + 1
	q = au
as:
	le = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lf = m.G28
	if le == lf {
		goto bP
	}
	fD = b + 80 | 4
	av = q
	X = 0
	fE = -2147483645
bQ:
	og = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = og
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	lg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lg
	d = Fn9278(m, av, fD, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d
	if X == 0 {
		goto q
	}
	fF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fF {
		goto q
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fG
	if fG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
q:
	fH = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fH {
		goto at
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fI
	if fI != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	C = 639
	bz = 0
	if d == bz {
		e = c
		f = bz
		g = C
		goto a
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lh = m.G29
	if fJ == lh {
		goto bR
	}
	li = m.G12
	if fJ != li {
		goto bS
	}
	fK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fK != 4 {
		aw = fK
		goto au
	}
	fL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < fM {
		cS = fL
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = fM + 1
	lj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cS = lj
bT:
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < fN {
		cU = cS
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = fN + 1
	lk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cU = lk
bU:
	bA = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fO {
		fP = cU
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = fO + 1
	ll = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fP = ll
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fQ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = fQ + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bB
	cW = cR
	cX = bA
	cY = cT
	cZ = bB
av:
	fY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fY {
		goto aw
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fZ
	if fZ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	bE = cW
	bF = cX
	bG = cY
	bH = cZ
r:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE
	f6 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < f6 {
		goto ax
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = f7
	if f7 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
ax:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bG
	f8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < f8 {
		goto ay
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = f9
	if f9 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
ay:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bF
	ga = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < ga {
		goto az
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = gb
	if gb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bH
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = c3
	gc = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[209])))
	c4 = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[211])))
	lB = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	aC = m.Env.X_PyDict_GetItem_KnownHash(m, lA, c4, lB)
	a = m.M
	if aC == c3 {
		goto bX
	}
	gd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < gd {
		c6 = aC
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = gd + 1
	c6 = aC
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c6
	gg = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[209])))
	c7 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[212])))
	lG = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	aD = m.Env.X_PyDict_GetItem_KnownHash(m, lF, c7, lG)
	a = m.M
	if aD == 0 {
		goto bY
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gh {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = gh + 1
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aD
	N = aD
b0:
	lK = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[213])))
	lL = *(*int32)(unsafe.Add(a, uint32(N)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(lL)+72))
	if gl == 0 {
		goto b1
	}
	lM = m.T0[gl].(func(*base.Module, int32, int32) int32)(m, N, gk)
	a = m.M
	n = lM
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	aE = 645
	if n == 0 {
		dS = aE
		goto s
	}
	gm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < gm {
		goto aB
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = gn
	if gn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	lO = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[214])))
	lP = m.G5
	if aF != lP {
		goto b3
	}
	lQ = m.G5
	if n != lQ {
		goto f
	}
	aG = 1
g:
	gs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gs {
		goto aC
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gt
	if gt != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aC:
	db = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = db
	if aG == db {
		goto t
	}
	l4 = m.G23
	if j == l4 {
		goto aD
	}
	l5 = m.G24
	if j == l5 {
		goto aD
	}
	l6 = m.G5
	if j != l6 {
		goto b4
	}
aD:
	l7 = m.G23
	gw = base.B2i32(j == l7)
b5:
	if gw == 0 {
		goto t
	}
	l8 = m.G23
	if k == l8 {
		goto aE
	}
	l9 = m.G24
	if k == l9 {
		goto aE
	}
	ma = m.G5
	if k != ma {
		goto b6
	}
aE:
	mb = m.G23
	gz = base.B2i32(k == mb)
b7:
	if gz == 0 {
		goto t
	}
	gA = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[209])))
	dc = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[212])))
	md = *(*int32)(unsafe.Add(a, uint32(dc)+12))
	aH = m.Env.X_PyDict_GetItem_KnownHash(m, mc, dc, md)
	a = m.M
	if aH == 0 {
		goto b8
	}
	gB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gB {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = gB + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aH
	O = aH
ca:
	mh = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[215])))
	mi = *(*int32)(unsafe.Add(a, uint32(O)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(mi)+72))
	if gF == 0 {
		goto cb
	}
	mj = m.T0[gF].(func(*base.Module, int32, int32) int32)(m, O, gE)
	a = m.M
	P = mj
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = P
	gG = 646
	de = 0
	if P == de {
		cb = de
		cc = gG
		goto h
	}
	gH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gH {
		goto aF
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gI
	if gI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aF:
	ml = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = Fn9277(m, ml, P, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = df
	if df == 0 {
		cb = de
		cc = gG
		goto h
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gJ {
		goto aG
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = gK
	if gK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = df
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gL {
		goto aH
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = gM
	if gM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
t:
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[216])))
	gN = m.Env.PySequence_Contains(m, fg, mn)
	a = m.M
	if 0 <= gN {
		goto cd
	}
	e = c
	f = db
	g = 648
a:
	dU = 0
	ah = e
	ai = f
	aj = dU
	ak = dU
	al = g
	am = dU
d:
	jU = 0
	dV = ah
	dW = o
	an = ai
	dX = jU
	dY = aj
	ao = ak
	dZ = al
	d0 = jU
	ap = am
aI:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cf == 0 {
		goto u
	}
	jV = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jV {
		goto u
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jW
	if jW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
u:
	if ao == 0 {
		goto v
	}
	jX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jX {
		goto v
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jY
	if jY != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
v:
	if an == 0 {
		goto w
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jZ {
		goto w
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = j0
	if j0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
w:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cg == 0 {
		goto x
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < j1 {
		goto x
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = j2
	if j2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
x:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ch == 0 {
		goto y
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j3 {
		goto y
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j4
	if j4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
y:
	if ap == 0 {
		goto z
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < j5 {
		goto z
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = j6
	if j6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
z:
	j7 = m.G1
	Fn9284(m, j7+59052, dZ, j7+2460)
	a = m.M
	ci = dV
	cj = dW
	a2 = dX
	a3 = dY
	j8 = 0
	a4 = d0
ce:
	if a4 == 0 {
		goto A
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < j9 {
		goto A
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = ka
	if ka != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
A:
	if a2 == 0 {
		goto B
	}
	kb = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < kb {
		goto B
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = kc
	if kc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
B:
	if a3 == 0 {
		goto C
	}
	kd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kd {
		goto C
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ke
	if ke != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
C:
	kf = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < kf {
		goto aJ
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = kg
	if kg != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aJ:
	kh = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kh {
		goto aK
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ki
	if ki != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aK:
	d1 = 0
cf:
	ck = *(*int32)(unsafe.Add(a, uint32(b+128+d1)))
	if ck == 0 {
		goto D
	}
	kj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kj {
		goto D
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kk
	if kk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
D:
	kl = d1 + 4
	if kl != 40 {
		d1 = kl
		goto cf
	}
	km = j8
	goto bI
i:
	ff = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ff
	o = bq
	ar = br
	as = bs
	at = bt
	cK = bu
	cL = bv
	j = bw
	cM = bx
	k = ff
	goto p
ah:
	switch l2 {
	case 0:
		goto cg
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto ch
	default:
		goto bC
	}
aj:
	kp = m.G1
	kq = Fn9409(m, l3, l1+l2<<2, b+80, b+128, l2, cn, kp+59061)
	a = m.M
	if kq < 0 {
		cI = cm
		goto ai
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if kr != 0 {
		goto ci
	}
	ks = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[217])))
	ea = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ea {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ea + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
ci:
	eb = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eb != 0 {
		a7 = eb
		goto ck
	}
	kt = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[218])))
	ec = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < ec {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = ec + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6
	a7 = a6
ck:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ed != 0 {
		a8 = ed
		goto cm
	}
	ku = m.G5
	ee = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < ee {
		goto cn
	}
	kv = m.G5
	*(*int32)(unsafe.Add(a, uint32(kv))) = ee + 1
cn:
	ef = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ef
	a8 = ef
cm:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eg != 0 {
		a9 = eg
		goto co
	}
	kw = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < eh {
		goto cp
	}
	kx = m.G5
	*(*int32)(unsafe.Add(a, uint32(kx))) = eh + 1
cp:
	ei = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ei
	a9 = ei
co:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ej != 0 {
		ba = ej
		goto cq
	}
	ky = m.G5
	ek = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < ek {
		goto cr
	}
	kz = m.G5
	*(*int32)(unsafe.Add(a, uint32(kz))) = ek + 1
cr:
	el = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = el
	ba = el
cq:
	em = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if em != 0 {
		bb = em
		goto cs
	}
	kA = m.G5
	en = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < en {
		goto ct
	}
	kB = m.G5
	*(*int32)(unsafe.Add(a, uint32(kB))) = en + 1
ct:
	eo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eo
	bb = eo
cs:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ep != 0 {
		bc = ep
		goto cu
	}
	kC = m.G5
	eq = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < eq {
		goto cv
	}
	kD = m.G5
	*(*int32)(unsafe.Add(a, uint32(kD))) = eq + 1
cv:
	er = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = er
	bc = er
cu:
	es = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if es != 0 {
		bd = es
		goto cw
	}
	kE = m.G23
	et = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < et {
		goto cx
	}
	kF = m.G23
	*(*int32)(unsafe.Add(a, uint32(kF))) = et + 1
cx:
	eu = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eu
	bd = eu
cw:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ev != 0 {
		be = ev
		goto cy
	}
	kG = m.G5
	ew = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < ew {
		goto cz
	}
	kH = m.G5
	*(*int32)(unsafe.Add(a, uint32(kH))) = ew + 1
cz:
	ex = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ex
	be = ex
cy:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ey != 0 {
		o = a8
		ar = bb
		as = ba
		at = bc
		cK = a7
		cL = a9
		j = bd
		cM = be
		k = ey
		goto p
	}
	kI = m.G23
	ez = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < ez {
		bq = a8
		br = bb
		bs = ba
		bt = bc
		bu = a7
		bv = a9
		bw = bd
		bx = be
		goto i
	}
	kJ = m.G23
	*(*int32)(unsafe.Add(a, uint32(kJ))) = ez + 1
	bq = a8
	br = bb
	bs = ba
	bt = bc
	bu = a7
	bv = a9
	bw = bd
	bx = be
	goto i
ak:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)))
	d9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < d9 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = d9 + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cv
	goto aj
al:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < d8 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = d8 + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cu
	goto ak
am:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < d7 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = d7 + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ct
	goto al
an:
	cs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < d6 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = d6 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cs
	goto am
ao:
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < d5 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = d5 + 1
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cr
	goto an
ap:
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < d4 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = d4 + 1
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cq
	goto ao
aq:
	cp = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < d3 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = d3 + 1
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cp
	goto ap
bB:
	co = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < d2 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = d2 + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = co
	goto aq
E:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cH
	eK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if eK != 0 {
		bg = eK
		goto cI
	}
	kL = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[218])))
	eL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < eL {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = eL + 1
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bf
	bg = bf
cI:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if eM != 0 {
		bh = eM
		goto cK
	}
	kM = m.G5
	eN = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < eN {
		goto cL
	}
	kN = m.G5
	*(*int32)(unsafe.Add(a, uint32(kN))) = eN + 1
cL:
	eO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eO
	bh = eO
cK:
	eP = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if eP != 0 {
		bi = eP
		goto cM
	}
	kO = m.G5
	eQ = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < eQ {
		goto cN
	}
	kP = m.G5
	*(*int32)(unsafe.Add(a, uint32(kP))) = eQ + 1
cN:
	eR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eR
	bi = eR
cM:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if eS != 0 {
		bj = eS
		goto cO
	}
	kQ = m.G5
	eT = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < eT {
		goto cP
	}
	kR = m.G5
	*(*int32)(unsafe.Add(a, uint32(kR))) = eT + 1
cP:
	eU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eU
	bj = eU
cO:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if eV != 0 {
		bk = eV
		goto cQ
	}
	kS = m.G5
	eW = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < eW {
		goto cR
	}
	kT = m.G5
	*(*int32)(unsafe.Add(a, uint32(kT))) = eW + 1
cR:
	eX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eX
	bk = eX
cQ:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eY != 0 {
		bl = eY
		goto cS
	}
	kU = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < eZ {
		goto cT
	}
	kV = m.G5
	*(*int32)(unsafe.Add(a, uint32(kV))) = eZ + 1
cT:
	e0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e0
	bl = e0
cS:
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if e1 != 0 {
		bm = e1
		goto cU
	}
	kW = m.G23
	e2 = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < e2 {
		goto cV
	}
	kX = m.G23
	*(*int32)(unsafe.Add(a, uint32(kX))) = e2 + 1
cV:
	e3 = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e3
	bm = e3
cU:
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if e4 != 0 {
		bn = e4
		goto cW
	}
	kY = m.G5
	e5 = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < e5 {
		goto cX
	}
	kZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(kZ))) = e5 + 1
cX:
	e6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e6
	bn = e6
cW:
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if e7 != 0 {
		o = bh
		ar = bk
		as = bj
		at = bl
		cK = bg
		cL = bi
		j = bm
		cM = bn
		k = e7
		goto p
	}
	k0 = m.G23
	e8 = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < e8 {
		bq = bh
		br = bk
		bs = bj
		bt = bl
		bu = bg
		bv = bi
		bw = bm
		bx = bn
		goto i
	}
	k1 = m.G23
	*(*int32)(unsafe.Add(a, uint32(k1))) = e8 + 1
	bq = bh
	br = bk
	bs = bj
	bt = bl
	bu = bg
	bv = bi
	bw = bm
	bx = bn
	goto i
aS:
	*(*int32)(unsafe.Add(a, uint32(cG))) = eJ + 1
	cH = cG
	goto E
cg:
	kK = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[217])))
	eI = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < eI {
		cH = cF
		goto E
	}
	eJ = eI
	cG = cF
	goto aS
aL:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)))
	eH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if eH < 1073741824 {
		eJ = eH
		cG = cE
		goto aS
	}
	cH = cE
	goto E
aM:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < eG {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = eG + 1
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	goto aL
aN:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < eF {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = eF + 1
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cC
	goto aM
aO:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < eE {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = eE + 1
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	goto aN
aP:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < eD {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = eD + 1
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cA
	goto aO
aQ:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	eC = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < eC {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = eC + 1
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cz
	goto aP
aR:
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < eB {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = eB + 1
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cy
	goto aQ
ch:
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	eA = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < eA {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = eA + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cx
	goto aR
bD:
	e9 = aq + 5666
	goto bE
bF:
	fa = 0
	goto bG
ar:
	k8 = *(*int32)(unsafe.Add(a, uint32(by)+152))
	fl = m.T0[k8].(func(*base.Module, int32, int32) int32)(m, by, 0)
	a = m.M
	if fl != 0 {
		c = fl
		goto bJ
	}
	fm = 612
	fn = 0
	fo = m.G5
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < fp {
		e = fo
		f = fn
		g = fm
		goto a
	}
	fq = m.G5
	*(*int32)(unsafe.Add(a, uint32(fq))) = fp + 1
	e = fq
	f = fn
	g = fm
	goto a
aT:
	e = c
	f = 0
	g = 639
	goto a
bO:
	fx = m.Env.PyErr_Occurred(m)
	a = m.M
	if fx == 0 {
		goto c5
	}
	lb = m.G17
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_GivenExceptionMatches(m, fx, lc)
	a = m.M
	if ld == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c5:
	fy = Fn9297(m, cO)
	a = m.M
	if fy == 0 {
		goto aT
	}
	q = fy
	goto as
bP:
	cP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fz {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fz + 1
c6:
	fA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fA {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fA + 1
c7:
	fB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fB {
		goto aU
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fC
	if fC != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aU:
	fD = b + 80
	av = cP
	X = cQ
	fE = 4
	goto bQ
j:
	jS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jS {
		goto aV
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jT
	if jT != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aV:
	dT = 0
	n6 = Fn9451(m)
	a = m.M
	if n6 == dT {
		goto c8
	}
	ah = c
	ai = K
	aj = 0
	ak = a1
	al = C
	am = dT
	goto d
bS:
	i = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if i == 0 {
		e = c
		f = bz
		g = C
		goto a
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f0 {
		goto aW
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f1
	if f1 != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aW:
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = f2
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(lu)+112))
	K = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if K != 0 {
		goto c9
	}
	cd = lt + 21592
	ce = 0
	a1 = f2
	goto j
da:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fU = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < fU {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = fU + 1
db:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < fV {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = fV + 1
dc:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ax
	fW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fW {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = fW + 1
dd:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ay
	fX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < fX {
		cW = bC
		cX = ax
		cY = bD
		cZ = ay
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = fX + 1
	cW = bC
	cX = ax
	cY = bD
	cZ = ay
	goto av
au:
	if aw < 5 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 4
	lm = m.G1
	ln = m.G35
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = m.Env.PyErr_Format(m, lo, lm+102482, b+32)
	a = m.M
	e = c
	f = bz
	g = C
	goto a
bR:
	fR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fR == 4 {
		goto da
	}
	aw = fR
	goto au
de:
	cV = 0
	if aw < cV {
		e = c
		f = cV
		g = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw
	fS = m.G1
	if aw == 1 {
		goto df
	}
	fT = 21592
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fS + fT
	lq = m.G35
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = m.Env.PyErr_Format(m, lr, fS+44210, b+48)
	a = m.M
	e = c
	f = cV
	g = C
	goto a
df:
	fT = 102944
	goto dg
c9:
	lv = m.G1
	L = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if L == 0 {
		cd = lv + 102944
		ce = 1
		a1 = 0
		goto j
	}
	lw = m.G1
	aA = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aA == 0 {
		cd = lw + 21592
		ce = 2
		a1 = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aA
	lx = m.G1
	aB = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if aB == 0 {
		cd = lx + 21592
		ce = 3
		a1 = L
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aB
	f3 = 0
	ly = m.T0[az].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	lz = Fn9450(m, ly, 4)
	a = m.M
	if lz < f3 {
		ah = c
		ai = K
		aj = f3
		ak = L
		al = C
		am = i
		goto d
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < f4 {
		bE = K
		bF = aA
		bG = L
		bH = aB
		goto r
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = f5
	if f5 != 0 {
		bE = K
		bF = aA
		bG = L
		bH = aB
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bE = K
	bF = aA
	bG = L
	bH = aB
	goto r
bX:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto aX
	}
	lC = m.G17
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_GivenExceptionMatches(m, ge, lD)
	a = m.M
	if lE != 0 {
		goto dh
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gf
	e = c
	f = gf
	g = 641
	goto a
aX:
	c5 = Fn9297(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c5
	if c5 != 0 {
		c6 = c5
		goto aA
	}
	e = c
	f = 0
	g = 641
	goto a
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aX
bY:
	gi = m.Env.PyErr_Occurred(m)
	a = m.M
	if gi == 0 {
		goto aY
	}
	lH = m.G17
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	lJ = m.Env.PyErr_GivenExceptionMatches(m, gi, lI)
	a = m.M
	if lJ != 0 {
		goto di
	}
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gj
	e = c
	f = gj
	g = 645
	goto a
aY:
	c8 = Fn9297(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = c8
	if c8 != 0 {
		N = c8
		goto b0
	}
	e = c
	f = 0
	g = 645
	goto a
di:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aY
b1:
	lN = m.Env.PyObject_GetAttr(m, N, gk)
	a = m.M
	n = lN
	goto b2
s:
	e = c
	f = 0
	g = dS
	goto a
dj:
	lZ = m.Env.PyUnicode_Equal(m, n, aF)
	a = m.M
	aG = base.B2i32(lZ != 0)
	goto g
f:
	r = m.Env.PyObject_RichCompare(m, n, aF, int32(2))
	a = m.M
	if r == 0 {
		dS = aE
		goto s
	}
	lU = m.G23
	if r == lU {
		goto aZ
	}
	lV = m.G24
	if r == lV {
		goto aZ
	}
	lW = m.G5
	if r != lW {
		goto dk
	}
aZ:
	lX = m.G23
	da = base.B2i32(r == lX)
dl:
	gp = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gp {
		goto a0
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gq
	if gq != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a0:
	gr = 0
	if da < gr {
		e = c
		f = gr
		g = aE
		goto a
	}
	aG = da
	goto g
b3:
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	lR = m.G22
	if c9 == lR {
		goto f
	}
	lS = m.G25
	if c9 != lS {
		goto dm
	}
	if n != aF {
		goto f
	}
	aG = 1
	goto g
dm:
	lT = m.G11
	if c9 != lT {
		goto f
	}
	if n != aF {
		goto dj
	}
	aG = 1
	goto g
dk:
	lY = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	da = lY
	goto dl
h:
	dR = 0
	ah = c
	ai = dR
	aj = dR
	ak = cb
	al = cc
	am = dR
	goto d
b4:
	gu = 0
	gv = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gv < gu {
		cb = gu
		cc = aE
		goto h
	}
	gw = gv
	goto b5
b6:
	gx = 0
	gy = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if gy < gx {
		cb = gx
		cc = aE
		goto h
	}
	gz = gy
	goto b7
b8:
	gC = m.Env.PyErr_Occurred(m)
	a = m.M
	if gC == 0 {
		goto a1
	}
	me = m.G17
	mf = *(*int32)(unsafe.Add(a, uint32(me)))
	mg = m.Env.PyErr_GivenExceptionMatches(m, gC, mf)
	a = m.M
	if mg != 0 {
		goto dn
	}
	gD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gD
	e = c
	f = gD
	g = 646
	goto a
a1:
	dd = Fn9297(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dd
	if dd != 0 {
		O = dd
		goto ca
	}
	e = c
	f = 0
	g = 646
	goto a
dn:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a1
cb:
	mk = m.Env.PyObject_GetAttr(m, O, gE)
	a = m.M
	P = mk
	goto cc
cd:
	if gN == 0 {
		goto do
	}
	R = o
F:
	mA = m.G5
	hc = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < hc {
		goto dp
	}
	mB = m.G5
	*(*int32)(unsafe.Add(a, uint32(mB))) = hc + 1
dp:
	mC = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = mC
	hd = 0
	aK = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[219])))
	mE = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[220])))
	mF = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[209])))
	mG = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[221])))
	aL = Fn9279(m, aK+819420, hd, mD, c, mE, mF, mG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aL
	if aL != 0 {
		goto dq
	}
	aM = 0
	dV = c
	dW = R
	an = hd
	dX = aM
	dY = aM
	ao = aM
	dZ = 652
	d0 = aM
	ap = aM
	goto aI
do:
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gO
	gP = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[209])))
	dh = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[222])))
	mp = *(*int32)(unsafe.Add(a, uint32(dh)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, mo, dh, mp)
	a = m.M
	if aI == gO {
		goto dr
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gQ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = gQ + 1
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aI
	Q = aI
dt:
	mt = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[223])))
	mu = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(mu)+72))
	if gU == 0 {
		goto du
	}
	mv = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, Q, gT)
	a = m.M
	s = mv
dv:
	gV = 649
	if s == 0 {
		dS = gV
		goto s
	}
	gW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gW {
		goto a2
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gX
	if gX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
a2:
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gY
	mx = *(*int32)(unsafe.Add(a, uint32(s)+4))
	my = m.G28
	if mx == my {
		goto dw
	}
	aJ = s
	Y = gY
	g3 = b + 84
	g4 = -2147483647
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	mz = Fn9278(m, aJ, g3, g4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = mz
	if Y == 0 {
		goto G
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < g5 {
		goto G
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = g6
	if g6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
G:
	g7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < g8 {
		goto a3
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = g9
	if g9 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
a3:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bJ != 0 {
		goto dy
	}
	dk = 0
	ah = c
	ai = dk
	aj = g7
	ak = dk
	al = gV
	am = dk
	goto d
dr:
	gR = m.Env.PyErr_Occurred(m)
	a = m.M
	if gR == 0 {
		goto a4
	}
	mq = m.G17
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_GivenExceptionMatches(m, gR, mr)
	a = m.M
	if ms != 0 {
		goto dz
	}
	gS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gS
	e = c
	f = gS
	g = 649
	goto a
a4:
	di = Fn9297(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = di
	if di != 0 {
		Q = di
		goto dt
	}
	e = c
	f = 0
	g = 649
	goto a
dz:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a4
du:
	mw = m.Env.PyObject_GetAttr(m, Q, gT)
	a = m.M
	s = mw
	goto dv
dw:
	bI = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bI
	dj = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < gZ {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = gZ + 1
dA:
	g0 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < g0 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = g0 + 1
dB:
	g1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g1 {
		goto a5
	}
	g2 = g1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g2
	if g2 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a5:
	aJ = dj
	Y = bI
	g3 = b + 80
	g4 = 2
	goto dx
dy:
	ha = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ha {
		R = bJ
		goto F
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = hb
	if hb != 0 {
		R = bJ
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	R = bJ
	goto F
dq:
	he = b + 80 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	bK = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(bK)+92))
	dl = mH
dC:
	S = *(*int32)(unsafe.Add(a, uint32(dl)))
	if S == 0 {
		goto dD
	}
	mI = m.G5
	if S != mI {
		goto dE
	}
dD:
	hf = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if hf != 0 {
		dl = hf
		goto dC
	}
	dm = 0
	do = dm
	t = dm
	u = dm
dF:
	hi = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[209])))
	dp = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[222])))
	mL = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	aN = m.Env.X_PyDict_GetItem_KnownHash(m, mK, dp, mL)
	a = m.M
	if aN == 0 {
		goto dG
	}
	hj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hj {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hj + 1
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aN
	T = aN
dI:
	mP = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[224])))
	mQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	hm = *(*int32)(unsafe.Add(a, uint32(mQ)+72))
	if hm == 0 {
		goto dJ
	}
	mR = m.T0[hm].(func(*base.Module, int32, int32) int32)(m, T, hl)
	a = m.M
	p = mR
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p
	if p != 0 {
		goto dL
	}
	dt = 0
a6:
	hE = 0
	F = dt
	G = hE
	H = hE
	I = 657
k:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b1 == 0 {
		goto H
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < iP {
		goto H
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = iQ
	if iQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
H:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iR
	if F == iR {
		aS = G
		aT = H
		aU = I
		goto l
	}
	iS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < iS {
		aS = G
		aT = H
		aU = I
		goto l
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = iT
	if iT != 0 {
		aS = G
		aT = H
		aU = I
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	aS = G
	aT = H
	aU = I
l:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if b2 == 0 {
		goto I
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < iV {
		goto I
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = iW
	if iW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
I:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if b3 == 0 {
		goto J
	}
	iX = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < iX {
		goto J
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = iY
	if iY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
J:
	iZ = m.G1
	Fn9284(m, iZ+59052, aU, iZ+2460)
	a = m.M
	Fn9285(m, bK, b+184, b+188, b+180)
	a = m.M
	nn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	no = m.G5
	if nn == no {
		goto e
	}
	i0 = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[209])))
	dE = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[212])))
	nq = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	aV = m.Env.X_PyDict_GetItem_KnownHash(m, np, dE, nq)
	a = m.M
	if aV == 0 {
		goto dM
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < i1 {
		y = aV
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = i1 + 1
	y = aV
a7:
	nu = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[213])))
	nv = *(*int32)(unsafe.Add(a, uint32(y)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(nv)+72))
	if i5 == 0 {
		goto dN
	}
	nw = m.T0[i5].(func(*base.Module, int32, int32) int32)(m, y, i4)
	a = m.M
	l = nw
dO:
	aW = 670
	if l != 0 {
		goto dP
	}
	dK = 0
	dL = y
	dM = aW
a8:
	dN = dK
	dO = dL
	dP = dM
	dQ = 0
a9:
	jL = *(*int32)(unsafe.Add(a, uint32(bK)+92))
	ca = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = do
	if ca == 0 {
		goto K
	}
	jM = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < jM {
		goto K
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = jN
	if jN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
K:
	if t == 0 {
		goto L
	}
	jO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jO {
		goto L
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jP
	if jP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	if u == 0 {
		goto M
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jQ {
		goto M
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = jR
	if jR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	dV = c
	dW = R
	an = dN
	dX = aS
	dY = aT
	ao = dO
	dZ = dP
	d0 = aL
	ap = dQ
	goto aI
dE:
	hg = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < hg {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = hg + 1
dQ:
	dn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hh {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = hh + 1
dR:
	mJ = m.Env.PyException_GetTraceback(m, S)
	a = m.M
	do = S
	t = dn
	u = mJ
	goto dF
ba:
	iU = 0
	aS = iU
	aT = iU
	aU = 657
	goto l
dG:
	hk = m.Env.PyErr_Occurred(m)
	a = m.M
	if hk == 0 {
		goto dS
	}
	mM = m.G17
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, hk, mN)
	a = m.M
	if mO == 0 {
		goto ba
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	dq = Fn9297(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dq
	if dq == 0 {
		goto ba
	}
	T = dq
	goto dI
dJ:
	mS = m.Env.PyObject_GetAttr(m, T, hl)
	a = m.M
	p = mS
	goto dK
dT:
	bM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	du = mX
dU:
	V = *(*int32)(unsafe.Add(a, uint32(du)))
	if V == 0 {
		goto dV
	}
	mY = m.G5
	if V != mY {
		goto dW
	}
dV:
	hF = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if hF != 0 {
		du = hF
		goto dU
	}
	dv = 0
	dx = dv
	v = dv
	w = dv
dX:
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[225])))
	m2 = m.Env.PyObject_GetOptionalAttr(m, h, m1, b+80)
	a = m.M
	if m2 != 0 {
		goto dY
	}
	hI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hI {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = hI + 1
dZ:
	x = h
d0:
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[226])))
	m5 = m.Env.PyObject_GetOptionalAttr(m, x, m4, b+80)
	a = m.M
	if m5 != 0 {
		goto d1
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hJ {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hJ + 1
d2:
	Z = x
d3:
	hK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hK {
		goto bb
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hL
	if hL != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bb:
	hM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hM
	m6 = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[213])))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	m7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(m7)+76))
	if hP == hM {
		goto d4
	}
	m8 = m.T0[hP].(func(*base.Module, int32, int32, int32) int32)(m, Z, hN, hO)
	a = m.M
	hQ = m8
d5:
	if hQ < 0 {
		goto d6
	}
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hR
	hS = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[209])))
	dA = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[227])))
	nb = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, na, dA, nb)
	a = m.M
	if aO == hR {
		goto d7
	}
	hT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hT {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = hT + 1
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aO
	E = aO
d9:
	nf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ng = m.G28
	if nf == ng {
		goto ea
	}
	aP = E
	h1 = 0
	h2 = -2147483644
	h3 = he
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	nh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = nh
	ni = Fn9278(m, aP, h3, h2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ni
	bR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bR == 0 {
		goto N
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h4 {
		goto N
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h5
	if h5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < h6 {
		goto bc
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = h7
	if h7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bc:
	h8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if h9 == h8 {
		goto bd
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	bS = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = dx
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ib
	if bS == ib {
		goto O
	}
	ic = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ic {
		goto O
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = id
	if id != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
O:
	if v == 0 {
		goto P
	}
	ie = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ie {
		goto P
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ig
	if ig != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	if w == 0 {
		goto Q
	}
	ih = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ih {
		goto Q
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ii
	if ii != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
Q:
	ij = *(*int32)(unsafe.Add(a, uint32(bK)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = do
	if bT == 0 {
		goto R
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ik {
		goto R
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = il
	if il != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
R:
	if t == 0 {
		goto S
	}
	im = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < im {
		goto S
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = in
	if in != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	if u == 0 {
		goto T
	}
	io = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < io {
		goto T
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ip
	if ip != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	ci = c
	cj = R
	a2 = h
	a3 = Z
	j8 = h9
	a4 = aL
	goto ce
dL:
	hn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < hn {
		goto be
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ho
	if ho != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
be:
	mT = *(*int32)(unsafe.Add(a, uint32(p)+4))
	mU = m.G28
	if mT == mU {
		goto ec
	}
	U = 0
	ht = p
	hu = he
	hv = -2147483646
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	mV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = fg
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = mV
	mW = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = D
	if D == 0 {
		dt = U
		goto a6
	}
	hw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hw {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hw + 1
ee:
	h = m.Env.PyObject_Vectorcall(m, ht, hu, hv, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h
	if U == 0 {
		goto U
	}
	hx = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hx {
		goto U
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hy
	if hy != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
U:
	hz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hz {
		goto bf
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hA
	if hA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bf:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hB
	ds = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hC = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hC {
		goto bg
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = hD
	if hD != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bg:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if h != 0 {
		goto dT
	}
	dt = hB
	goto a6
ec:
	bL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(p)+12))
	hp = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hp {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = hp + 1
ef:
	hq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hq {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = hq + 1
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bL
	hr = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < hr {
		goto bh
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hs
	if hs != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bh:
	U = dr
	ht = bL
	hu = b + 80
	hv = 3
	goto ed
dW:
	hG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < hG {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = hG + 1
eh:
	dw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hH {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hH + 1
ei:
	mZ = m.Env.PyException_GetTraceback(m, V)
	a = m.M
	dx = V
	v = dw
	w = mZ
	goto dX
V:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bU == 0 {
		goto W
	}
	iq = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iq {
		goto W
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ir
	if ir != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
W:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bV == 0 {
		goto X
	}
	is = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < is {
		goto X
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = it
	if it != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
X:
	iu = m.G1
	Fn9284(m, iu+59052, dC, iu+2460)
	a = m.M
	Fn9285(m, bM, b+180, b+188, b+184)
	a = m.M
	iv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < iv {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = iv + 1
ej:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = iw
	nj = m.G1
	nk = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bW = m.Env.PyObject_VectorcallMethod(m, nk, b+80, int32(-2147483647), iw)
	a = m.M
	ix = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ix {
		goto bi
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = iy
	if iy != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bi:
	if bW != 0 {
		goto ek
	}
	aQ = 666
el:
	iI = *(*int32)(unsafe.Add(a, uint32(bM)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = dx
	if b0 == 0 {
		goto Y
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iJ {
		goto Y
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = iK
	if iK != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
Y:
	if v == 0 {
		goto Z
	}
	iL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < iL {
		goto Z
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = iM
	if iM != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	aR = 0
	if w == aR {
		F = aR
		G = h
		H = ab
		I = aQ
		goto k
	}
	iN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iN {
		F = aR
		G = h
		H = ab
		I = aQ
		goto k
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = iO
	if iO != 0 {
		F = aR
		G = h
		H = ab
		I = aQ
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	F = aR
	G = h
	H = ab
	I = aQ
	goto k
dY:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dy
	if dy != 0 {
		x = dy
		goto d0
	}
	ab = 0
	dC = 661
	goto V
d1:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dz
	if dz != 0 {
		Z = dz
		goto d3
	}
	ab = x
	dC = 662
	goto V
d4:
	m9 = m.Env.PyObject_SetAttr(m, Z, hN, hO)
	a = m.M
	hQ = m9
	goto d5
b:
	ab = Z
	dC = aa
	goto V
bd:
	aa = 664
	goto b
d6:
	bN = 663
	bO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bO == 0 {
		aa = bN
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hV {
		aa = bN
		goto b
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hW
	if hW != 0 {
		aa = bN
		goto b
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	aa = bN
	goto b
d7:
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto bj
	}
	nc = m.G17
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	ne = m.Env.PyErr_GivenExceptionMatches(m, hU, nd)
	a = m.M
	if ne != 0 {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	aa = 664
	goto b
bj:
	dB = Fn9297(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dB
	if dB != 0 {
		E = dB
		goto d9
	}
	goto bd
em:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bj
ea:
	bP = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hX {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hX + 1
en:
	hY = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hY {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hY + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bQ
	hZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < hZ {
		goto bk
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h0
	if h0 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bk:
	aP = bQ
	h1 = bP
	h2 = 5
	h3 = b + 80
	goto eb
ek:
	iz = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iz {
		goto bl
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iA
	if iA != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bl:
	iB = m.Env.PyThreadState_Get(m)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+180))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bY == 0 {
		goto bm
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if nl == ac {
		goto bm
	}
	nm = m.Env.PyException_SetTraceback(m, bY, ac)
	a = m.M
bm:
	bZ = *(*int32)(unsafe.Add(a, uint32(iB)+88))
	*(*int32)(unsafe.Add(a, uint32(iB)+88)) = bY
	if bZ == 0 {
		goto aa
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iC {
		goto aa
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iD
	if iD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
aa:
	if bX == 0 {
		goto ab
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iE {
		goto ab
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iF
	if iF != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ab:
	if ac == 0 {
		goto ac
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iG {
		goto ac
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iH
	if iH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dD
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dD
	aQ = 667
	goto el
c:
	dK = af
	dL = 0
	dM = ag
	goto a8
bn:
	af = 0
	ag = 670
	goto c
bo:
	af = 0
	ag = 671
	goto c
e:
	jE = m.Env.PyThreadState_Get(m)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+180))
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if b7 == 0 {
		goto bp
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(b7)+20))
	if n4 == ae {
		goto bp
	}
	n5 = m.Env.PyException_SetTraceback(m, b7, ae)
	a = m.M
bp:
	b8 = *(*int32)(unsafe.Add(a, uint32(jE)+88))
	*(*int32)(unsafe.Add(a, uint32(jE)+88)) = b7
	if b8 == 0 {
		goto ad
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jF {
		goto ad
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jG
	if jG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
ad:
	if b6 == 0 {
		goto ae
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jH {
		goto ae
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jI
	if jI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
ae:
	if ae == 0 {
		goto af
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jJ {
		goto af
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jK
	if jK != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
af:
	b9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = b9
	af = b9
	ag = 672
	goto c
dM:
	i2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i2 == 0 {
		goto ep
	}
	nr = m.G17
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = m.Env.PyErr_GivenExceptionMatches(m, i2, ns)
	a = m.M
	if nt == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ep:
	i3 = Fn9297(m, dE)
	a = m.M
	if i3 == 0 {
		goto bn
	}
	y = i3
	goto a7
dN:
	nx = m.Env.PyObject_GetAttr(m, y, i4)
	a = m.M
	l = nx
	goto dO
dP:
	i6 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i6 {
		goto bq
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = i7
	if i7 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bq:
	ny = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[214])))
	nz = m.G5
	if aX != nz {
		goto eq
	}
	nA = m.G5
	if l != nA {
		goto m
	}
	aY = 1
n:
	jb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < jb {
		goto br
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = jc
	if jc != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
br:
	if aY == 0 {
		goto bs
	}
	nK = m.G23
	if j == nK {
		goto bt
	}
	nL = m.G24
	if j == nL {
		goto bt
	}
	nM = m.G5
	if j != nM {
		goto er
	}
bt:
	nN = m.G23
	jf = base.B2i32(j == nN)
es:
	if jf == 0 {
		goto bs
	}
	nO = m.G23
	if k == nO {
		goto bu
	}
	nP = m.G24
	if k == nP {
		goto bu
	}
	nQ = m.G5
	if k != nQ {
		goto et
	}
bu:
	nR = m.G23
	jh = base.B2i32(k == nR)
eu:
	if jh != 0 {
		goto e
	}
bs:
	ji = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[209])))
	dH = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[212])))
	nT = *(*int32)(unsafe.Add(a, uint32(dH)+12))
	aZ = m.Env.X_PyDict_GetItem_KnownHash(m, nS, dH, nT)
	a = m.M
	if aZ == 0 {
		goto ev
	}
	jj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < jj {
		A = aZ
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = jj + 1
	A = aZ
bv:
	nX = m.G1
	jm = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[230])))
	nY = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(nY)+72))
	if jn == 0 {
		goto ew
	}
	nZ = m.T0[jn].(func(*base.Module, int32, int32) int32)(m, A, jm)
	a = m.M
	B = nZ
ex:
	jo = 671
	if B != 0 {
		goto ey
	}
	jp = 0
	dN = jp
	dO = jp
	dP = jo
	dQ = A
	goto a9
ez:
	nJ = m.Env.PyUnicode_Equal(m, l, aX)
	a = m.M
	aY = base.B2i32(nJ != 0)
	goto n
m:
	z = m.Env.PyObject_RichCompare(m, l, aX, int32(2))
	a = m.M
	if z == 0 {
		af = l
		ag = aW
		goto c
	}
	nE = m.G23
	if z == nE {
		goto bw
	}
	nF = m.G24
	if z == nF {
		goto bw
	}
	nG = m.G5
	if z != nG {
		goto eA
	}
bw:
	nH = m.G23
	dG = base.B2i32(z == nH)
eB:
	i8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < i8 {
		goto bx
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = i9
	if i9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bx:
	ja = 0
	if ja <= dG {
		aY = dG
		goto n
	}
	dK = l
	dL = ja
	dM = aW
	goto a8
eq:
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nB = m.G22
	if dF == nB {
		goto m
	}
	nC = m.G25
	if dF != nC {
		goto eC
	}
	if l != aX {
		goto m
	}
	aY = 1
	goto n
eC:
	nD = m.G11
	if dF != nD {
		goto m
	}
	if l != aX {
		goto ez
	}
	aY = 1
	goto n
eA:
	nI = m.Env.PyObject_IsTrue(m, z)
	a = m.M
	dG = nI
	goto eB
er:
	jd = 0
	je = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if je < jd {
		af = jd
		ag = aW
		goto c
	}
	jf = je
	goto es
et:
	b4 = 0
	jg = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if jg < b4 {
		dN = b4
		dO = b4
		dP = aW
		dQ = b4
		goto a9
	}
	jh = jg
	goto eu
ev:
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk == 0 {
		goto eD
	}
	nU = m.G17
	nV = *(*int32)(unsafe.Add(a, uint32(nU)))
	nW = m.Env.PyErr_GivenExceptionMatches(m, jk, nV)
	a = m.M
	if nW == 0 {
		goto bo
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eD:
	jl = Fn9297(m, dH)
	a = m.M
	if jl == 0 {
		goto bo
	}
	A = jl
	goto bv
ew:
	n0 = m.Env.PyObject_GetAttr(m, A, jm)
	a = m.M
	B = n0
	goto ex
ey:
	jq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jq {
		goto by
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jr
	if jr != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
by:
	n1 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	n2 = m.G28
	if n1 == n2 {
		goto eE
	}
	ad = 0
	a0 = B
	jw = -2147483647
	jx = b + 84
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n3
	b5 = Fn9278(m, a0, jx, jw)
	a = m.M
	if ad == 0 {
		goto ag
	}
	jy = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jy {
		goto ag
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jz
	if jz != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
ag:
	jA = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jA {
		goto bz
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jB
	if jB != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bz:
	if b5 != 0 {
		goto eG
	}
	af = 0
	ag = jo
	goto c
eE:
	dI = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	js = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < js {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = js + 1
eH:
	jt = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < jt {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = jt + 1
eI:
	ju = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ju {
		goto bA
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jv
	if jv != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bA:
	ad = dJ
	a0 = dI
	jw = 2
	jx = b + 80
	goto eF
eG:
	jC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jC {
		goto e
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = jD
	if jD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	goto e
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cd
	n7 = m.G1
	n8 = m.G35
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)))
	oa = m.Env.PyErr_Format(m, n9, n7+44210, b+64)
	a = m.M
	ah = c
	ai = K
	aj = 0
	ak = a1
	al = C
	am = dT
	goto d
}
