//go:build !arm64 && !amd64

package p36

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p35"
	"unsafe"
)

func Fn9708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jO, b, dA, jP, bh, dB, cd, dC, ce, dD, cf, jQ, jR, cg, dE, ch int32
	var dF, bi, jS, jT, jU, ci, jV, jW, dG, cj, ck, dH, jX, dI, dJ, cl int32
	var aw, ax, jY, jZ, j0, j1, dK, d, c, z, j2, dL, j3, dM, j4, j5 int32
	var Y, j6, cm, dN, dO, j7, j, dP, cn, Z, j8, dQ, co, cp, aa, j9 int32
	var dR, cq, dS, cr, dT, ka, ab, A, B, dU, kb, kc, ay, dV, dW, dX int32
	var kd, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, bj, d8, ke, g, kf int32
	var ac, kg, q, kh, ki, kj, aU, cs, ct, d9, ea, cu, cv, eb, cw, kk int32
	var cx, ec, kl, ed, cy, ee, cz, cA, ef, eg, cB, eh, km, l, bk, kn int32
	var ko, ei, ej, ek, az, bl, bm, kp, kq, bn, el, em, en, eo, ep, eq int32
	var bo, kr, ks, er, kt, aA, es, bp, bq, ad, L, ku, et, kv, kw, kx int32
	var ky, kz, cC, kA, eu, ev, cD, kB, ew, cE, ex, kC, kD, cF, ey, cG int32
	var ez, kE, ae, n, k, kF, eA, kG, eB, eC, kH, kI, cH, eD, eE, kJ int32
	var kK, eF, eG, kL, kM, br, eH, eI, eJ, kN, eK, kO, eL, kP, kQ, eM int32
	var eN, kR, kS, bs, eO, eP, eQ, kT, eR, kU, eS, kV, cI, e, kW, kX int32
	var kY, eT, eU, eV, kZ, k0, f, eW, eX, k1, k2, eY, k3, eZ, k4, e0 int32
	var k5, k6, k7, e1, k8, e2, k9, e3, la, lb, aB, lc, ld, aV, e4, e5 int32
	var e6, e7, e8, e9, bt, cJ, fa, fb, af, ag, fc, le, lf, bu, fd, fe int32
	var ff, fg, fh, fi, fj, N, O, fk, fl, fm, fn, fo, fp, fq, P, Q int32
	var R, bv, r, s, F, bw, fr, lg, h, lh, ah, li, t, lj, lk, ll int32
	var aW, cK, cL, fs, ft, cM, cN, fu, cO, lm, cP, fv, ln, fw, cQ, fx int32
	var cR, cS, fy, fz, cT, fA, lo, o, bx, lp, lq, fB, fC, fD, aC, by int32
	var bz, lr, ls, bA, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, lt, ai, S, lu, fT, lv, lw, lx, ly, lz, cU, fU, cV int32
	var fV, lA, fW, cW, fX, lB, lC, cX, fY, G, fZ, aj, lD, cY, T, lE int32
	var f0, aX, f1, bB, f2, lF, aY, aD, aZ, f3, u, f4, lG, lH, lI, lJ int32
	var lK, lL, lM, lN, lO, lP, lQ, bC, f5, f6, f7, f8, f9, ga, gb, bD int32
	var gc, gd, cZ, ge, gf, H, c0, gg, lR, i, lS, ak, lT, v, lU, lV int32
	var lW, a0, c1, c2, gh, gi, c3, c4, gj, c5, lX, c6, gk, lY, gl, c7 int32
	var gm, c8, c9, gn, gp, da, gq, lZ, p, bE, l4, l5, gr, gs, gt, aE int32
	var bF, bG, l6, l7, bH, gu, gv, gw, gx, gy, gz, bI, gA, l8, al, am int32
	var U, l9, gB, ma, mb, mc, md, me, db, gC, gD, dc, mf, gE, dd, gF int32
	var mg, mh, de, bJ, mi, df, mj, a1, gG, gH, mk, ml, mm, gI, I, mn int32
	var gJ, mo, gK, mp, mq, J, gL, gM, gN, mr, ms, dg, dh, gO, gP, gQ int32
	var gR, aF, gS, an, gT, mt, gU, mu, ao, gV, bK, gW, gX, gY, gZ, g0 int32
	var g1, g2, mv, mw, mx, g3, g4, g5, g6, g7, g8, g9, my, di, mz, mA int32
	var mB, mC, mD, ha, hb, bL, hc, hd, he, bM, hf, hg, hh, bN, hi, hj int32
	var hk, bO, hl, hm, hn, ho, hp, hq, hr, aG, aH, hs, aI, aJ, dj, aK int32
	var aL, aM, aN, ht, bP, hu, hv, hw, hx, hy, hz, a2, bQ, bR, hA, hB int32
	var hC, bS, hD, hE, hF, bT, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var K, dk, mE, hQ, hR, dl, hS, a3, hT, dm, hU, hV, a4, a5, hW, hX int32
	var hY, bU, hZ, h0, h1, h2, h3, h4, aO, bV, bW, mF, mG, bX, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, ap int32
	var aq, ar, as, dn, V, in, bY, io, ip, iq, ir, mH, is, mI, it, iu int32
	var mJ, iv, do, iw, ix, dp, mK, dq, mL, a6, iy, iz, mM, mN, mO, iA int32
	var mP, dr, mQ, iB, iC, at, mR, iD, mS, iE, mT, mU, C, mV, iF, iG int32
	var iH, mW, mX, bZ, ds, iI, iJ, iK, iL, a7, au, iM, iN, mY, iO, mZ int32
	var W, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, m0, dt, iZ, i0, aP int32
	var m1, m2, m3, D, E, i1, i2, i3, w, x, y, i4, b0, i5, i6, i7 int32
	var i8, i9, ja, jb, b1, jc, jd, je, jf, jg, jh, ji, du, dv, dw, dx int32
	var dy, dz, a8, a9, aQ, ba, bb, bc, b2, jj, jk, jl, av, bd, jm, jn int32
	var jo, b3, jp, jq, b4, jr, js, b5, jt, ju, jv, jw, b6, jx, jy, b7 int32
	var jz, jA, m4, aR, aS, X, aT, jB, jC, jD, jE, b8, jF, jG, b9, jH int32
	var jI, be, ca, m5, m6, m7, cb, jJ, jK, cc, jL, jM, jN, bf, bg int32
	var m8 int64
	_, _, _, _, _, _ = jU, kq, ls, l7, mG, m7
	jO = m.G0
	b = jO - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	dA = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jP
	m8 = *(*int64)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = m8
	if l3 == 0 {
		goto aG
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bh < 0 {
		goto k
	}
	if bh == 0 {
		goto aG
	}
	dB = l1 + l2<<2
	switch l2 {
	case 0:
		goto bx
	case 1:
		goto aH
	case 2:
		goto by
	default:
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	bi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bi + 40307
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi + 30796
	jS = m.G10
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = m.Env.PyErr_Format(m, jT, bi+124823, b)
	a = m.M
l:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cc == 0 {
		goto w
	}
	jL = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jL {
		goto w
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = jM
	if jM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
w:
	jN = m.G1
	Fn9193(m, jN+40273, 1901, jN+967)
	a = m.M
	bf = 0
	bg = b
m:
	m.G0 = bg + 128
	return bf
k:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cb == 0 {
		goto l
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < jJ {
		goto l
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = jK
	if jK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = be
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ca + 40307
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ca + 30796
	m5 = m.G10
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)))
	m7 = m.Env.PyErr_Format(m, m6, ca+124823, b+32)
	a = m.M
	goto k
bA:
	be = aw + 2
	goto h
bB:
	be = aw + 3
	goto h
n:
	d = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	j2 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[2])))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if dM == z {
		goto bC
	}
	j4 = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, c, dL)
	a = m.M
	Y = j4
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	j6 = m.G1
	if Y != 0 {
		goto bE
	}
	cm = 0
	jl = cm
	av = b
	bd = cm
	jm = cm
	jn = j6 + 967
	jo = 1925
bF:
	b3 = *(*int32)(unsafe.Add(a, uint32(av)+120))
	if b3 == 0 {
		goto x
	}
	jp = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jp {
		goto x
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = jq
	if jq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
x:
	b4 = *(*int32)(unsafe.Add(a, uint32(av)+116))
	if b4 == 0 {
		goto y
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jr {
		goto y
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = js
	if js != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
y:
	b5 = *(*int32)(unsafe.Add(a, uint32(av)+112))
	if b5 == 0 {
		goto z
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jt {
		goto z
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = ju
	if ju != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
z:
	if bd == 0 {
		goto A
	}
	jv = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < jv {
		goto A
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = jw
	if jw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(av)+108))
	if b6 == 0 {
		goto B
	}
	jx = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jx {
		goto B
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jy
	if jy != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
B:
	b7 = *(*int32)(unsafe.Add(a, uint32(av)+104))
	if b7 == 0 {
		goto C
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jz {
		goto C
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jA
	if jA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
C:
	m4 = m.G1
	Fn9193(m, m4+40273, jo, jn)
	a = m.M
	aR = 0
	aS = jl
	X = av
	aT = jm
aI:
	if aT == 0 {
		goto D
	}
	jB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jB {
		goto D
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jC
	if jC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
D:
	if aS == 0 {
		goto E
	}
	jD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jD {
		goto E
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jE
	if jE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(X)+56))
	if b8 == 0 {
		goto F
	}
	jF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jF {
		goto F
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jG
	if jG != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
F:
	b9 = *(*int32)(unsafe.Add(a, uint32(X)+60))
	if b9 == 0 {
		bf = aR
		bg = X
		goto m
	}
	jH = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jH {
		bf = aR
		bg = X
		goto m
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jI
	if jI != 0 {
		bf = aR
		bg = X
		goto m
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	bf = aR
	bg = X
	goto m
aJ:
	dG = (2 - l2) & 3
	if dG == 0 {
		cl = l2
		goto bG
	}
	cj = l2
	ck = b + 56 + l2<<2
	dH = dG
bH:
	jX = *(*int32)(unsafe.Add(a, uint32(ck)))
	if jX == 0 {
		be = cj
		goto h
	}
	dI = cj + 1
	dJ = dH + -1
	if dJ != 0 {
		cj = dI
		ck = ck + 4
		dH = dJ
		goto bH
	}
	cl = dI
bG:
	if uint32(l2+1) < 3 {
		goto n
	}
	aw = cl
	ax = b + 56 + cl<<2
bI:
	jY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if jY == 0 {
		be = aw
		goto h
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if jZ != 0 {
		goto bJ
	}
	be = aw + 1
	goto h
bx:
	ci = 0
	jV = m.G1
	jW = Fn9492(m, l3, dB, b+64, ci, b+56, l2, bh, jV+40307, ci)
	a = m.M
	if jW < ci {
		goto k
	}
	goto aJ
aG:
	if l2 != 2 {
		goto bz
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1)))
	dE = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < dE {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = dE + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dF = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < dF {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = dF + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ch
	goto n
aH:
	ce = *(*int32)(unsafe.Add(a, uint32(l1)))
	dD = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < dD {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = dD + 1
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ce
	cf = 0
	jQ = m.G1
	jR = Fn9492(m, l3, dB, b+64, cf, b+56, l2, bh, jQ+40307, cf)
	a = m.M
	if jR < cf {
		goto k
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto aJ
by:
	cd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < dC {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = dC + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd
	goto aH
bJ:
	j0 = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if j0 == 0 {
		goto bA
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if j1 == 0 {
		goto bB
	}
	dK = aw + 4
	if dK != 2 {
		aw = dK
		ax = ax + 16
		goto bI
	}
	goto n
bC:
	j5 = m.Env.PyObject_GetAttr(m, c, dL)
	a = m.M
	Y = j5
	goto bD
bE:
	dN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dN {
		goto aK
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = dO
	if dO != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	j7 = m.G5
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dP = *(*int32)(unsafe.Add(a, uint32(j)+92))
	if Y == j7 {
		goto bO
	}
	cn = dP
bP:
	Z = *(*int32)(unsafe.Add(a, uint32(cn)))
	if Z == 0 {
		goto bQ
	}
	j8 = m.G5
	if Z != j8 {
		goto bR
	}
bQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	if dQ != 0 {
		cn = dQ
		goto bP
	}
	co = 0
	ae = co
	n = co
	k = co
bS:
	kF = m.G5
	eA = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < eA {
		goto bT
	}
	kG = m.G5
	*(*int32)(unsafe.Add(a, uint32(kG))) = eA + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eB {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eB + 1
bU:
	eC = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	cH = m.Env.PyObject_VectorcallMethod(m, kI, b+64, int32(-2147483646), int32(0))
	a = m.M
	eD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eD {
		goto aL
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eE
	if eE != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kJ = m.G5
	if cH != 0 {
		goto bV
	}
	P = 0
	Q = kJ
	R = 1939
f:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bv
	r = P
	s = Q
	F = R
G:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bw
	fr = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if fr == bw {
		h = bw
		goto bW
	}
	lg = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	h = lg
bW:
	lh = m.G75
	ah = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = m.G76
	if h == ah {
		goto H
	}
	t = *(*int32)(unsafe.Add(a, uint32(li)))
	if h == t {
		goto H
	}
	lj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+84))
	if -1 < lk {
		goto aM
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if ll&64 == 0 {
		goto aM
	}
	if ah == 0 {
		goto bX
	}
	aW = 1
	if h == ah {
		o = aW
		goto a
	}
	if h == t {
		o = aW
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if cK != 0 {
		goto bY
	}
	cL = h
bZ:
	if cL == 0 {
		goto b0
	}
	fs = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if fs != ah {
		cL = fs
		goto bZ
	}
	o = aW
a:
	bx = o
I:
	fB = bx
b1:
	if fB == 0 {
		goto b2
	}
H:
	fC = m.G1
	Fn9193(m, fC+40273, F, fC+967)
	a = m.M
	Fn9194(m, j, b+124, b+116, b+120)
	a = m.M
	fD = m.Env.PyThreadState_Get(m)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(b)+120))
	by = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bz == 0 {
		goto aN
	}
	lr = *(*int32)(unsafe.Add(a, uint32(bz)+20))
	if lr == aC {
		goto aN
	}
	ls = m.Env.PyException_SetTraceback(m, bz, aC)
	a = m.M
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(fD)+88))
	*(*int32)(unsafe.Add(a, uint32(fD)+88)) = bz
	if bA == 0 {
		goto J
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fE {
		goto J
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fF
	if fF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
J:
	if by == 0 {
		goto K
	}
	fG = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fG {
		goto K
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fH
	if fH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
K:
	fI = 1955
	fJ = b + 120
	fK = b + 116
	fL = b + 124
	if aC == 0 {
		ap = fJ
		aq = fI
		ar = fK
		as = fL
		goto g
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fM {
		ap = fJ
		aq = fI
		ar = fK
		as = fL
		goto g
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fN
	fO = b + 120
	fP = b + 116
	fQ = b + 124
	fR = 1955
	if fN == 0 {
		ii = fO
		ij = aC
		ik = fR
		il = fP
		im = fQ
		goto aO
	}
	ap = fO
	aq = fR
	ar = fP
	as = fQ
g:
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = dn
	*(*int32)(unsafe.Add(a, uint32(as))) = dn
	*(*int32)(unsafe.Add(a, uint32(ap))) = dn
	V = aq
o:
	in = *(*int32)(unsafe.Add(a, uint32(j)+92))
	bY = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ae
	if bY == 0 {
		goto L
	}
	io = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < io {
		goto L
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ip
	if ip != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
L:
	if k == 0 {
		goto M
	}
	iq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < iq {
		goto M
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ir
	if ir != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	mH = m.G1
	is = 0
	if n != 0 {
		goto b3
	}
	du = r
	dv = b
	dw = is
	dx = s
	dy = mH + 967
	dz = V
aP:
	a8 = dx
	a9 = du
	aQ = dv
	ba = dw
	bb = dy
	bc = dz
p:
	b2 = *(*int32)(unsafe.Add(a, uint32(aQ)+124))
	if b2 == 0 {
		goto N
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < jj {
		goto N
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = jk
	if jk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
N:
	jl = a9
	av = aQ
	bd = ba
	jm = a8
	jn = bb
	jo = bc
	goto bF
aQ:
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
	du = jc
	dv = jd
	dw = je
	dx = jf
	dy = jh
	dz = ji
	goto aP
e:
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	b0 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = ab
	if b0 == 0 {
		goto O
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < i5 {
		goto O
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = i6
	if i6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
O:
	if A == 0 {
		goto P
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < i7 {
		goto P
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = i8
	if i8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	i9 = 0
	if B != 0 {
		goto b4
	}
	a8 = 0
	a9 = i9
	aQ = b
	ba = w
	bb = x
	bc = y
	goto p
d:
	i1 = m.G5
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < i2 {
		aR = i1
		aS = D
		X = b
		aT = E
		goto aI
	}
	i3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(i3))) = i2 + 1
	aR = i3
	aS = D
	X = b
	aT = E
	goto aI
q:
	dp = m.G1
	Fn9193(m, dp+40273, bp, bq)
	a = m.M
	Fn9194(m, j, b+116, b+120, b+124)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[5])))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[6])))
	mL = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, mK, dq, mL)
	a = m.M
	if a6 == 0 {
		goto b5
	}
	iy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < iy {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = iy + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	at = a6
b7:
	mR = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[7])))
	mS = *(*int32)(unsafe.Add(a, uint32(at)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if iE == 0 {
		goto b8
	}
	mT = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, at, iD)
	a = m.M
	C = mT
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	mV = m.G1
	iF = 1934
	if C != 0 {
		goto ca
	}
	w = aA
	x = mV + 967
	y = iF
	goto e
bR:
	ey = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ey {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ey + 1
cb:
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ez {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = ez + 1
cc:
	kE = m.Env.PyException_GetTraceback(m, Z)
	a = m.M
	ae = Z
	n = kE
	k = cG
	goto bS
bO:
	cp = dP
cd:
	aa = *(*int32)(unsafe.Add(a, uint32(cp)))
	if aa == 0 {
		goto ce
	}
	j9 = m.G5
	if aa != j9 {
		goto cf
	}
ce:
	dR = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	if dR != 0 {
		cp = dR
		goto cd
	}
	cq = 0
	ab = cq
	A = cq
	B = cq
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	dU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dU {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dU + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ay = m.Env.PyObject_VectorcallMethod(m, kc, b+64, int32(-2147483646), int32(0))
	a = m.M
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		goto aR
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aR:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dX
	kd = m.G1
	if ay == dX {
		goto ci
	}
	dY = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dY {
		goto aS
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dZ
	if dZ != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aS:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d0
	if A == d0 {
		goto Q
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < d1 {
		goto Q
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = d2
	if d2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if ab == 0 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < d3 {
		goto R
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = d4
	if d4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	d5 = 0
	if B == d5 {
		goto S
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < d6 {
		goto S
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = d7
	if d7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
S:
	D = d5
	E = 0
	goto d
cf:
	dS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dS {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = dS + 1
cj:
	cr = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dT = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < dT {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = dT + 1
ck:
	ka = m.Env.PyException_GetTraceback(m, aa)
	a = m.M
	ab = aa
	A = cr
	B = ka
	goto cg
ci:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bj
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if d8 == bj {
		g = bj
		goto cl
	}
	ke = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	g = ke
cl:
	kf = m.G75
	ac = *(*int32)(unsafe.Add(a, uint32(kf)))
	kg = m.G76
	if g == ac {
		goto T
	}
	q = *(*int32)(unsafe.Add(a, uint32(kg)))
	if g == q {
		goto T
	}
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+84))
	if -1 < ki {
		goto aT
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if kj&64 == 0 {
		goto aT
	}
	if ac == 0 {
		goto cm
	}
	aU = 1
	if g == ac {
		l = aU
		goto b
	}
	if g == q {
		l = aU
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cs != 0 {
		goto cn
	}
	ct = g
co:
	if ct == 0 {
		goto cp
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(ct)+128))
	if d9 != ac {
		ct = d9
		goto co
	}
	l = aU
b:
	bk = l
U:
	ei = bk
cq:
	if ei == 0 {
		goto cr
	}
T:
	ej = m.G1
	Fn9193(m, ej+40273, 1927, ej+967)
	a = m.M
	Fn9194(m, j, b+124, b+120, b+116)
	a = m.M
	ek = m.Env.PyThreadState_Get(m)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bm == 0 {
		goto aU
	}
	kp = *(*int32)(unsafe.Add(a, uint32(bm)+20))
	if kp == az {
		goto aU
	}
	kq = m.Env.PyException_SetTraceback(m, bm, az)
	a = m.M
aU:
	bn = *(*int32)(unsafe.Add(a, uint32(ek)+88))
	*(*int32)(unsafe.Add(a, uint32(ek)+88)) = bm
	if bn == 0 {
		goto V
	}
	el = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < el {
		goto V
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = em
	if em != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
V:
	if bl == 0 {
		goto W
	}
	en = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < en {
		goto W
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = eo
	if eo != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
W:
	if az == 0 {
		goto X
	}
	ep = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ep {
		goto X
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = eq
	if eq != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
X:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	kr = m.G1
	w = bo
	x = kr + 967
	y = 1929
	goto e
cr:
	ks = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(j)+88))
	kt = m.G70
	aA = 0
	es = 1927
	if er != 0 {
		goto cs
	}
	w = aA
	x = ks + 967
	y = es
	goto e
aT:
	kn = m.Env.PyErr_GivenExceptionMatches(m, g, ac)
	a = m.M
	if kn != 0 {
		goto T
	}
	ko = m.Env.PyErr_GivenExceptionMatches(m, g, q)
	a = m.M
	ei = ko
	goto cq
cm:
	ed = 1
	if g == q {
		l = ed
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if cy == 0 {
		goto ct
	}
	ee = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if 1 <= ee {
		goto cu
	}
	bk = 0
	goto U
cp:
	kk = m.G14
	if ac == kk {
		l = aU
		goto b
	}
	cx = g
cv:
	if cx == 0 {
		goto cw
	}
	ec = *(*int32)(unsafe.Add(a, uint32(cx)+128))
	if ec != q {
		cx = ec
		goto cv
	}
	l = aU
	goto b
cn:
	ea = *(*int32)(unsafe.Add(a, uint32(cs)+8))
	if !(1 <= ea) {
		bk = 0
		goto U
	}
	cu = cs + 16
	cv = ea + -1
cx:
	eb = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = base.B2i32(eb == ac) | base.B2i32(eb == q)
	if cw != 0 {
		l = cw
		goto b
	}
	if cv != 0 {
		cu = cu + 4
		cv = cv + -1
		goto cx
	}
	l = cw
	goto b
cw:
	kl = m.G14
	bk = base.B2i32(q == kl)
	goto U
ct:
	cB = g
cy:
	if cB == 0 {
		goto cz
	}
	eh = *(*int32)(unsafe.Add(a, uint32(cB)+128))
	if eh != q {
		cB = eh
		goto cy
	}
	l = ed
	goto b
cu:
	cz = cy + 16
	cA = ee + -1
cA:
	ef = *(*int32)(unsafe.Add(a, uint32(cz)))
	eg = base.B2i32(ef == q)
	if ef == q {
		l = eg
		goto b
	}
	if cA != 0 {
		cz = cz + 4
		cA = cA + -1
		goto cA
	}
	l = eg
	goto b
cz:
	km = m.G14
	l = base.B2i32(q == km)
	goto b
cs:
	if ay != 0 {
		goto cB
	}
	bp = 1927
cC:
	if ay != 0 {
		goto cD
	}
	bq = kd + 967
cE:
	ad = *(*int32)(unsafe.Add(a, uint32(er)+4))
	L = *(*int32)(unsafe.Add(a, uint32(kt)))
	if ad == L {
		goto q
	}
	ku = *(*int32)(unsafe.Add(a, uint32(L)+4))
	et = *(*int32)(unsafe.Add(a, uint32(ku)+84))
	if et&67108864 == 0 {
		goto cF
	}
	kv = Fn9211(m, ad, L)
	a = m.M
	cF = kv
aV:
	if cF != 0 {
		goto q
	}
	w = aA
	x = bq
	y = bp
	goto e
cB:
	bp = 0
	goto cC
cD:
	bq = 0
	goto cE
cF:
	kw = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+84))
	if -1 < kx {
		goto r
	}
	if -1 < et {
		goto r
	}
	ky = *(*int32)(unsafe.Add(a, uint32(ad)+84))
	if ky&1073741824 == 0 {
		goto r
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+87)))
	if kz&64 == 0 {
		goto r
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ad)+172))
	if cC == 0 {
		goto cG
	}
	kA = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	if 1 <= eu {
		goto cH
	}
	w = aA
	x = kA + 967
	y = es
	goto e
r:
	kD = m.Env.PyErr_GivenExceptionMatches(m, ad, L)
	a = m.M
	cF = kD
	goto aV
cG:
	cE = ad
cI:
	if cE == 0 {
		goto cJ
	}
	ex = *(*int32)(unsafe.Add(a, uint32(cE)+128))
	if ex == L {
		goto q
	}
	cE = ex
	goto cI
cH:
	ev = eu
	cD = cC + 16
cK:
	kB = *(*int32)(unsafe.Add(a, uint32(cD)))
	if kB == L {
		goto q
	}
	ew = ev + -1
	if ew != 0 {
		ev = ew
		cD = cD + 4
		goto cK
	}
	w = aA
	x = bq
	y = bp
	goto e
cJ:
	kC = m.G14
	cF = base.B2i32(L == kC)
	goto aV
aW:
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	D = iw
	E = ix
	goto d
bV:
	kK = m.G5
	if cH != kK {
		e = cH
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	eF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eF {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eF + 1
cL:
	eG = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kL
	kM = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	br = m.Env.PyObject_VectorcallMethod(m, kM, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = br
	eH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eH {
		goto aX
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eI
	if eI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eJ = m.G5
	if br != 0 {
		goto cM
	}
	P = eJ
	Q = eJ
	R = 1944
	goto f
i:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fk
	if k == fk {
		goto Z
	}
	fl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fl {
		goto Z
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fm
	if fm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Z:
	if ae == 0 {
		goto aa
	}
	fn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fn {
		goto aa
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fo
	if fo != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aa:
	if n == 0 {
		D = N
		E = O
		goto d
	}
	fp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fp {
		D = N
		E = O
		goto d
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fq
	if fq != 0 {
		D = N
		E = O
		goto d
	}
	iw = N
	ix = O
	goto aW
aY:
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
	N = fh
	O = fi
	goto i
s:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	fc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fc {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fc + 1
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[2])))
	bu = m.Env.PyObject_VectorcallMethod(m, lf, b+64, int32(-2147483645), int32(0))
	a = m.M
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fd {
		goto aZ
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fe
	if fe != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if bu != 0 {
		goto cO
	}
	P = ag
	Q = af
	R = 1953
	goto f
Y:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[10])))
	kY = m.Env.PyObject_HasAttrWithError(m, e, kX)
	a = m.M
	eT = m.G5
	switch kY + 1 {
	case 0:
		P = e
		Q = eT
		R = 1948
		goto f
	case 1:
		af = eT
		ag = e
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	eU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eU {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = eU + 1
cP:
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eV
	kZ = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	f = m.Env.PyObject_VectorcallMethod(m, k0, b+64, int32(-2147483647), eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	eW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eW {
		goto a0
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eX
	if eX != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k1 = m.G5
	if f != 0 {
		goto cQ
	}
	P = e
	Q = k1
	R = 1949
	goto f
cM:
	kN = m.G5
	eK = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < eK {
		goto a1
	}
	kO = m.G5
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = eL
	if eL != 0 {
		goto a1
	}
	kP = m.G5
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
a1:
	kQ = m.G5
	if br != kQ {
		e = br
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	eM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eM {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eM + 1
cR:
	eN = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kR
	kS = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bs = m.Env.PyObject_VectorcallMethod(m, kS, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bs
	eO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eO {
		goto a2
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eP
	if eP != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eQ = m.G5
	if bs == 0 {
		P = eQ
		Q = eQ
		R = 1947
		goto f
	}
	kT = m.G5
	eR = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < eR {
		goto a3
	}
	kU = m.G5
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = eS
	if eS != 0 {
		goto a3
	}
	kV = m.G5
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
a3:
	cI = m.G5
	if bs == cI {
		af = cI
		ag = cI
		goto s
	}
	e = bs
	goto Y
cQ:
	k2 = m.G5
	eY = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < eY {
		goto a4
	}
	k3 = m.G5
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = eZ
	if eZ != 0 {
		goto a4
	}
	k4 = m.G5
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
a4:
	e0 = m.G5
	if f == e0 {
		af = e0
		ag = e
		goto s
	}
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[12])))
	k7 = m.Env.PyObject_HasAttrWithError(m, f, k6)
	a = m.M
	switch k7 + 1 {
	case 0:
		P = e
		Q = f
		R = 1950
		goto f
	case 1:
		af = f
		ag = e
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	e1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e1 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e1 + 1
cS:
	k8 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[2])))
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(k9)+72))
	if e3 == 0 {
		goto cT
	}
	la = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	aB = la
cU:
	if aB == 0 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	lc = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aV = m.Env.PyObject_VectorcallMethod(m, ld, b+64, int32(-2147483644), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	e4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e4 {
		goto a5
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e5
	if e5 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	e6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < e6 {
		goto a6
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = e7
	if e7 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	if aV != 0 {
		goto cW
	}
	P = e
	Q = f
	R = 1951
	goto f
cT:
	lb = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	aB = lb
	goto cU
cV:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	cJ = 1951
	fa = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fa {
		r = e
		s = f
		F = cJ
		goto G
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fb
	if fb != 0 {
		r = e
		s = f
		F = cJ
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = e
	s = f
	F = cJ
	goto G
cW:
	e8 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < e8 {
		N = e
		O = f
		goto i
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = e9
	if e9 == 0 {
		fh = e
		fi = f
		fj = aV
		goto aY
	}
	N = e
	O = f
	goto i
cO:
	ff = *(*int32)(unsafe.Add(a, uint32(bu)))
	if !(ff <= 1073741823) {
		N = ag
		O = af
		goto i
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = fg
	if fg != 0 {
		N = ag
		O = af
		goto i
	}
	fh = ag
	fi = af
	fj = bu
	goto aY
aO:
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
	ap = ii
	aq = ik
	ar = il
	as = im
	goto g
b2:
	fS = *(*int32)(unsafe.Add(a, uint32(j)+88))
	lt = m.G70
	if fS == 0 {
		V = F
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	S = *(*int32)(unsafe.Add(a, uint32(lt)))
	if ai == S {
		goto ab
	}
	lu = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(lu)+84))
	if fT&67108864 == 0 {
		goto cX
	}
	lv = Fn9211(m, ai, S)
	a = m.M
	cX = lv
a7:
	if cX == 0 {
		V = F
		goto o
	}
ab:
	fY = m.G1
	Fn9193(m, fY+40273, F, fY+967)
	a = m.M
	Fn9194(m, j, b+120, b+116, b+124)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fZ {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = fZ + 1
cY:
	aj = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	cY = lD
cZ:
	T = *(*int32)(unsafe.Add(a, uint32(cY)))
	if T == 0 {
		goto c0
	}
	lE = m.G5
	if T != lE {
		goto c1
	}
c0:
	f0 = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	if f0 != 0 {
		cY = f0
		goto cZ
	}
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aX
	aY = aX
	aD = aX
	aZ = aX
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	f3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f3 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f3 + 1
c3:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u == 0 {
		goto c4
	}
	f4 = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[13])))
	lH = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[14])))
	lI = m.Env.PyDict_SetItem(m, u, lG, lH)
	a = m.M
	if lI < 0 {
		goto ac
	}
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[15])))
	lL = m.Env.PyDict_SetItem(m, u, lK, G)
	a = m.M
	if lL < 0 {
		goto ac
	}
	lM = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[16])))
	lO = m.Env.PyDict_SetItem(m, u, lN, d)
	a = m.M
	if lO < 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bC = m.Env.PyObject_VectorcallMethod(m, lQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	f5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f5 {
		goto a8
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f6
	if f6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	f7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < f7 {
		goto a9
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = f8
	if f8 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	if bC != 0 {
		goto c5
	}
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f9
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f9
	H = 1960
ad:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	gg = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if gg == c0 {
		i = c0
		goto c6
	}
	lR = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	i = lR
c6:
	lS = m.G75
	ak = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = m.G76
	if i == ak {
		goto ae
	}
	v = *(*int32)(unsafe.Add(a, uint32(lT)))
	if i == v {
		goto ae
	}
	lU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+84))
	if -1 < lV {
		goto ba
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if lW&64 == 0 {
		goto ba
	}
	if ak == 0 {
		goto c7
	}
	a0 = 1
	if i == ak {
		p = a0
		goto c
	}
	if i == v {
		p = a0
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if c1 != 0 {
		goto c8
	}
	c2 = i
c9:
	if c2 == 0 {
		goto da
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c2)+128))
	if gh != ak {
		c2 = gh
		goto c9
	}
	p = a0
c:
	bE = p
af:
	gr = bE
db:
	if gr == 0 {
		goto dc
	}
ae:
	gs = m.G1
	Fn9193(m, gs+40273, H, gs+967)
	a = m.M
	Fn9194(m, aj, b+112, b+108, b+104)
	a = m.M
	gt = m.Env.PyThreadState_Get(m)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bG == 0 {
		goto bb
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	if l6 == aE {
		goto bb
	}
	l7 = m.Env.PyException_SetTraceback(m, bG, aE)
	a = m.M
bb:
	bH = *(*int32)(unsafe.Add(a, uint32(gt)+88))
	*(*int32)(unsafe.Add(a, uint32(gt)+88)) = bG
	if bH == 0 {
		goto ag
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gu {
		goto ag
	}
	gv = gu + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gv
	if gv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ag:
	if bF == 0 {
		goto ah
	}
	gw = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < gw {
		goto ah
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = gx
	if gx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ah:
	if aE == 0 {
		goto ai
	}
	gy = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gy {
		goto ai
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gz
	if gz != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ai:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	aG = 1966
	aH = bI
j:
	hs = 0
	aI = hs
	aJ = aG
	dj = aY
	aK = aD
	aL = aZ
	aM = hs
	aN = aH
bc:
	ht = *(*int32)(unsafe.Add(a, uint32(aj)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = dj
	if bP == 0 {
		goto aj
	}
	hu = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hu {
		goto aj
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hv
	if hv != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
aj:
	if aL == 0 {
		goto ak
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hw {
		goto ak
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hx
	if hx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ak:
	if aK == 0 {
		goto al
	}
	hy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hy {
		goto al
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hz
	if hz != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
al:
	a2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bR == bQ {
		goto am
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < hA {
		goto am
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = hB
	if hB != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
am:
	hC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hC
	bS = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bS == hC {
		goto an
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < hD {
		goto an
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = hE
	if hE != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
an:
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = hF
	bT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bT == hF {
		goto ao
	}
	hG = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < hG {
		goto ao
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = hH
	if hH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
ao:
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hI
	if aM == hI {
		goto ap
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < hJ {
		goto ap
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = hK
	if hK != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ap:
	if aI == 0 {
		goto aq
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hL {
		goto aq
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hM
	if hM != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	if aN == 0 {
		goto ar
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hN {
		goto ar
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hO
	if hO != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ar:
	hP = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	K = *(*int32)(unsafe.Add(a, uint32(hP)))
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(hP))) = dk
	if K == dk {
		goto dd
	}
	mE = m.G5
	if K != mE {
		goto de
	}
dd:
	if K == 0 {
		goto as
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < hQ {
		goto as
	}
	hR = hQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = hR
	if hR != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
as:
	hU = 0
	hV = dk
	a4 = hU
	a5 = hU
df:
	Fn9194(m, a2, b+92, b+96, b+100)
	a = m.M
	hW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hW {
		goto bd
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hX
	if hX != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bd:
	hY = *(*int32)(unsafe.Add(a, uint32(a2)+92))
	bU = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = hV
	if bU == 0 {
		goto at
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < hZ {
		goto at
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = h0
	if h0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
at:
	if a5 == 0 {
		goto au
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < h1 {
		goto au
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = h2
	if h2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
au:
	if a4 == 0 {
		goto av
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < h3 {
		goto av
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = h4
	if h4 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
av:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bW == 0 {
		goto be
	}
	mF = *(*int32)(unsafe.Add(a, uint32(bW)+20))
	if mF == aO {
		goto be
	}
	mG = m.Env.PyException_SetTraceback(m, bW, aO)
	a = m.M
be:
	bX = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	*(*int32)(unsafe.Add(a, uint32(a2)+88)) = bW
	if bX == 0 {
		goto aw
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < h5 {
		goto aw
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = h6
	if h6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
aw:
	if bV == 0 {
		goto ax
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < h7 {
		goto ax
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = h8
	if h8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ax:
	h9 = b + 100
	ia = b + 96
	ib = b + 92
	if aO == 0 {
		ap = h9
		aq = aJ
		ar = ia
		as = ib
		goto g
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ic {
		ap = h9
		aq = aJ
		ar = ia
		as = ib
		goto g
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = id
	ie = b + 100
	ig = b + 96
	ih = b + 92
	if id != 0 {
		ap = ie
		aq = aJ
		ar = ig
		as = ih
		goto g
	}
	ii = ie
	ij = aO
	ik = aJ
	il = ig
	im = ih
	goto aO
aM:
	lp = m.Env.PyErr_GivenExceptionMatches(m, h, ah)
	a = m.M
	if lp != 0 {
		goto H
	}
	lq = m.Env.PyErr_GivenExceptionMatches(m, h, t)
	a = m.M
	fB = lq
	goto b1
bX:
	fw = 1
	if h == t {
		o = fw
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+172))
	if cQ == 0 {
		goto dg
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	if 1 <= fx {
		goto dh
	}
	bx = 0
	goto I
b0:
	lm = m.G14
	if ah == lm {
		o = aW
		goto a
	}
	cP = h
di:
	if cP == 0 {
		goto dj
	}
	fv = *(*int32)(unsafe.Add(a, uint32(cP)+128))
	if fv != t {
		cP = fv
		goto di
	}
	o = aW
	goto a
bY:
	ft = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	if !(1 <= ft) {
		bx = 0
		goto I
	}
	cM = cK + 16
	cN = ft + -1
dk:
	fu = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = base.B2i32(fu == ah) | base.B2i32(fu == t)
	if cO != 0 {
		o = cO
		goto a
	}
	if cN != 0 {
		cM = cM + 4
		cN = cN + -1
		goto dk
	}
	o = cO
	goto a
dj:
	ln = m.G14
	bx = base.B2i32(t == ln)
	goto I
dg:
	cT = h
dl:
	if cT == 0 {
		goto dm
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cT)+128))
	if fA != t {
		cT = fA
		goto dl
	}
	o = fw
	goto a
dh:
	cR = cQ + 16
	cS = fx + -1
dn:
	fy = *(*int32)(unsafe.Add(a, uint32(cR)))
	fz = base.B2i32(fy == t)
	if fy == t {
		o = fz
		goto a
	}
	if cS != 0 {
		cR = cR + 4
		cS = cS + -1
		goto dn
	}
	o = fz
	goto a
dm:
	lo = m.G14
	o = base.B2i32(t == lo)
	goto a
cX:
	lw = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+84))
	if -1 < lx {
		goto t
	}
	if -1 < fT {
		goto t
	}
	ly = *(*int32)(unsafe.Add(a, uint32(ai)+84))
	if ly&1073741824 == 0 {
		goto t
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+87)))
	if lz&64 == 0 {
		goto t
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ai)+172))
	if cU == 0 {
		goto do
	}
	fU = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if fU < 1 {
		V = F
		goto o
	}
	cV = cU + 16
	fV = fU
dp:
	lA = *(*int32)(unsafe.Add(a, uint32(cV)))
	if lA == S {
		goto ab
	}
	fW = fV + -1
	if fW == 0 {
		V = F
		goto o
	}
	cV = cV + 4
	fV = fW
	goto dp
t:
	lC = m.Env.PyErr_GivenExceptionMatches(m, ai, S)
	a = m.M
	cX = lC
	goto a7
do:
	cW = ai
dq:
	if cW == 0 {
		goto dr
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cW)+128))
	if fX != S {
		cW = fX
		goto dq
	}
	goto ab
dr:
	lB = m.G14
	cX = base.B2i32(S == lB)
	goto a7
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	f1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < f1 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = f1 + 1
ds:
	bB = *(*int32)(unsafe.Add(a, uint32(T)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bB
	f2 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < f2 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = f2 + 1
dt:
	lF = m.Env.PyException_GetTraceback(m, T)
	a = m.M
	aY = T
	aD = lF
	aZ = bB
	goto c2
bf:
	aG = 1970
	aH = al
	goto j
bg:
	ha = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ha {
		goto bh
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hb
	if hb != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bh:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bL == 0 {
		goto ay
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hc {
		goto ay
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hd
	if hd != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
ay:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = he
	bM = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bM == he {
		goto az
	}
	hf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < hf {
		goto az
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = hg
	if hg != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
az:
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hh
	bN = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bN == hh {
		goto aA
	}
	hi = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hi {
		goto aA
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = hj
	if hj != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
aA:
	hk = *(*int32)(unsafe.Add(a, uint32(j)+92))
	bO = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = ae
	hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = hl
	if bO == hl {
		goto aB
	}
	hm = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hm {
		goto aB
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = hn
	if hn != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
aB:
	if k == 0 {
		goto aC
	}
	ho = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ho {
		goto aC
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hp
	if hp != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	if n == 0 {
		D = r
		E = s
		goto d
	}
	hq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hq {
		D = r
		E = s
		goto d
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hr
	if hr == 0 {
		iw = r
		ix = s
		goto aW
	}
	D = r
	E = s
	goto d
u:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	cZ = 1961
	ge = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ge {
		H = cZ
		goto ad
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gf
	if gf != 0 {
		H = cZ
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = cZ
	goto ad
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	goto u
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	gc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < gc {
		goto u
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = gd
	if gd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto u
c5:
	ga = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ga {
		goto bi
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gb
	if gb != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
bi:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	Fn9145(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bD
	Fn9145(m, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	Fn9145(m, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	goto bg
dc:
	gA = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	l8 = m.G70
	al = 0
	if gA == al {
		aG = H
		aH = al
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(gA)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l8)))
	if am == U {
		goto aD
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	gB = *(*int32)(unsafe.Add(a, uint32(l9)+84))
	if gB&67108864 == 0 {
		goto du
	}
	ma = Fn9211(m, am, U)
	a = m.M
	de = ma
bj:
	if de == 0 {
		aG = H
		aH = al
		goto j
	}
aD:
	bJ = m.G1
	Fn9193(m, bJ+40273, H, bJ+967)
	a = m.M
	Fn9194(m, aj, b+104, b+108, b+112)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[5])))
	df = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[6])))
	mj = *(*int32)(unsafe.Add(a, uint32(df)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, mi, df, mj)
	a = m.M
	if a1 == 0 {
		goto dv
	}
	gG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gG {
		I = a1
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gG + 1
	I = a1
bk:
	mn = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[7])))
	mo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(mo)+72))
	if gK == 0 {
		goto dw
	}
	mp = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, I, gJ)
	a = m.M
	J = mp
dx:
	gL = 1970
	if J != 0 {
		goto dy
	}
	aI = I
	aJ = gL
	dj = aY
	aK = aD
	aL = aZ
	aM = 0
	aN = al
	goto bc
ba:
	l4 = m.Env.PyErr_GivenExceptionMatches(m, i, ak)
	a = m.M
	if l4 != 0 {
		goto ae
	}
	l5 = m.Env.PyErr_GivenExceptionMatches(m, i, v)
	a = m.M
	gr = l5
	goto db
c7:
	gl = 1
	if i == v {
		p = gl
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if c7 == 0 {
		goto dz
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if 1 <= gm {
		goto dA
	}
	bE = 0
	goto af
da:
	lX = m.G14
	if ak == lX {
		p = a0
		goto c
	}
	c6 = i
dB:
	if c6 == 0 {
		goto dC
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c6)+128))
	if gk != v {
		c6 = gk
		goto dB
	}
	p = a0
	goto c
c8:
	gi = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	if !(1 <= gi) {
		bE = 0
		goto af
	}
	c3 = c1 + 16
	c4 = gi + -1
dD:
	gj = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = base.B2i32(gj == ak) | base.B2i32(gj == v)
	if c5 != 0 {
		p = c5
		goto c
	}
	if c4 != 0 {
		c3 = c3 + 4
		c4 = c4 + -1
		goto dD
	}
	p = c5
	goto c
dC:
	lY = m.G14
	bE = base.B2i32(v == lY)
	goto af
dz:
	da = i
dE:
	if da == 0 {
		goto dF
	}
	gq = *(*int32)(unsafe.Add(a, uint32(da)+128))
	if gq != v {
		da = gq
		goto dE
	}
	p = gl
	goto c
dA:
	c8 = c7 + 16
	c9 = gm + -1
dG:
	gn = *(*int32)(unsafe.Add(a, uint32(c8)))
	gp = base.B2i32(gn == v)
	if gn == v {
		p = gp
		goto c
	}
	if c9 != 0 {
		c8 = c8 + 4
		c9 = c9 + -1
		goto dG
	}
	p = gp
	goto c
dF:
	lZ = m.G14
	p = base.B2i32(v == lZ)
	goto c
du:
	mb = *(*int32)(unsafe.Add(a, uint32(am)+4))
	mc = *(*int32)(unsafe.Add(a, uint32(mb)+84))
	if -1 < mc {
		goto v
	}
	if -1 < gB {
		goto v
	}
	md = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if md&1073741824 == 0 {
		goto v
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(U)+87)))
	if me&64 == 0 {
		goto v
	}
	db = *(*int32)(unsafe.Add(a, uint32(am)+172))
	if db == 0 {
		goto dH
	}
	gC = *(*int32)(unsafe.Add(a, uint32(db)+8))
	if gC < 1 {
		aG = H
		aH = al
		goto j
	}
	gD = gC
	dc = db + 16
dI:
	mf = *(*int32)(unsafe.Add(a, uint32(dc)))
	if mf == U {
		goto aD
	}
	gE = gD + -1
	if gE == 0 {
		aG = H
		aH = al
		goto j
	}
	gD = gE
	dc = dc + 4
	goto dI
v:
	mh = m.Env.PyErr_GivenExceptionMatches(m, am, U)
	a = m.M
	de = mh
	goto bj
dH:
	dd = am
dJ:
	if dd == 0 {
		goto dK
	}
	gF = *(*int32)(unsafe.Add(a, uint32(dd)+128))
	if gF != U {
		dd = gF
		goto dJ
	}
	goto aD
dK:
	mg = m.G14
	de = base.B2i32(U == mg)
	goto bj
dv:
	gH = m.Env.PyErr_Occurred(m)
	a = m.M
	if gH == 0 {
		goto dL
	}
	mk = m.G11
	ml = *(*int32)(unsafe.Add(a, uint32(mk)))
	mm = m.Env.PyErr_GivenExceptionMatches(m, gH, ml)
	a = m.M
	if mm == 0 {
		goto bf
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dL:
	gI = Fn9213(m, df)
	a = m.M
	if gI == 0 {
		goto bf
	}
	I = gI
	goto bk
dw:
	mq = m.Env.PyObject_GetAttr(m, I, gJ)
	a = m.M
	J = mq
	goto dx
dy:
	gM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gM {
		goto bl
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gN
	if gN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bl:
	mr = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ms = m.G43
	if mr == ms {
		goto dM
	}
	aF = J
	gS = b + 68
	an = 0
	gT = -2147483647
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = an
	mt = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mt
	gU = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mu
	ao = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[18])))
	if ao != 0 {
		goto dO
	}
	g3 = aY
	g4 = aD
	g5 = aZ
	g6 = an
	g7 = aF
dP:
	aI = 0
	aJ = gL
	dj = g3
	aK = g4
	aL = g5
	aM = g6
	aN = g7
	goto bc
dM:
	dg = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gO {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gO + 1
dQ:
	gP = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < gP {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = gP + 1
dR:
	gQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gQ {
		goto bm
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gR
	if gR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bm:
	aF = dg
	gS = b + 64
	an = dh
	gT = 2
	goto dN
dS:
	g8 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < g8 {
		goto bn
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = g9
	if g9 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bn:
	my = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9145(m, my)
	a = m.M
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = di
	mz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9145(m, mz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	mA = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn9145(m, mA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = di
	mB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn9195(m, aj, mB, mC, mD)
	a = m.M
	goto bg
dO:
	gV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gV {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gV + 1
dT:
	bK = m.Env.PyObject_Vectorcall(m, aF, gS, gT, ao)
	a = m.M
	if an == 0 {
		goto aE
	}
	gW = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < gW {
		goto aE
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = gX
	if gX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aE:
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto bo
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bo:
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g0 {
		goto bp
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g1
	if g1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bp:
	if bK != 0 {
		goto dS
	}
	g2 = 0
	mv = *(*int32)(unsafe.Add(a, uint32(b)+92))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	mx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g3 = mw
	g4 = mv
	g5 = mx
	g6 = g2
	g7 = g2
	goto dP
de:
	dl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hS {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hS + 1
dU:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if a3 != 0 {
		goto dV
	}
	dm = 0
bq:
	hV = K
	a4 = dm
	a5 = dl
	goto df
dV:
	hT = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hT {
		dm = a3
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = hT + 1
	dm = a3
	goto bq
b3:
	mI = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(n)))
	if !(it <= 1073741823) {
		du = r
		dv = b
		dw = is
		dx = s
		dy = mI + 967
		dz = V
		goto aP
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = iu
	mJ = m.G1
	iv = mJ + 967
	do = 0
	if iu == do {
		jc = r
		jd = b
		je = do
		jf = s
		jg = n
		jh = iv
		ji = V
		goto aQ
	}
	a8 = s
	a9 = r
	aQ = b
	ba = do
	bb = iv
	bc = V
	goto p
b5:
	iz = m.Env.PyErr_Occurred(m)
	a = m.M
	if iz == 0 {
		goto br
	}
	mM = m.G11
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_GivenExceptionMatches(m, iz, mN)
	a = m.M
	if mO != 0 {
		goto dW
	}
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iA
	mP = m.G1
	iB = iA
	iC = mP + 967
dX:
	w = iB
	x = iC
	y = 1934
	goto e
br:
	dr = Fn9213(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dr
	mQ = m.G1
	if dr != 0 {
		at = dr
		goto b7
	}
	iB = aA
	iC = mQ + 967
	goto dX
dW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto br
b8:
	mU = m.Env.PyObject_GetAttr(m, at, iD)
	a = m.M
	C = mU
	goto b9
ca:
	iG = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < iG {
		goto bs
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = iH
	if iH != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bs:
	mW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mX = m.G43
	if mW == mX {
		goto dY
	}
	a7 = C
	au = 0
	iM = -2147483647
	iN = b + 68
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	mY = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mY
	iO = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mZ
	W = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	if W == 0 {
		iY = au
		goto d0
	}
	iP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iP {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = iP + 1
d1:
	iQ = m.Env.PyObject_Vectorcall(m, a7, iN, iM, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = iQ
	if au == 0 {
		goto aF
	}
	iR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < iR {
		goto aF
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = iS
	if iS != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
aF:
	iT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < iT {
		goto bt
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iU
	if iU != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bt:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iW {
		goto bu
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iX
	if iX != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if iQ != 0 {
		goto d2
	}
	iY = iV
d0:
	m0 = m.G1
	w = iY
	x = m0 + 967
	y = iF
	goto e
dY:
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(C)+12))
	iI = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < iI {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = iI + 1
d3:
	iJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iJ {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iJ + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bZ
	iK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < iK {
		goto bv
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = iL
	if iL != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bv:
	a7 = bZ
	au = ds
	iM = 2
	iN = b + 64
	goto dZ
d2:
	dt = *(*int32)(unsafe.Add(a, uint32(b)+112))
	iZ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < iZ {
		goto bw
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = i0
	if i0 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bw:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9145(m, m1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9145(m, m2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aP
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9145(m, m3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aP
	Fn9195(m, j, A, ab, B)
	a = m.M
	D = aP
	E = aP
	goto d
b4:
	ja = *(*int32)(unsafe.Add(a, uint32(B)))
	if !(ja <= 1073741823) {
		a8 = 0
		a9 = i9
		aQ = b
		ba = w
		bb = x
		bc = y
		goto p
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jb
	b1 = 0
	if jb != 0 {
		a8 = b1
		a9 = b1
		aQ = b
		ba = w
		bb = x
		bc = y
		goto p
	}
	jc = b1
	jd = b
	je = w
	jf = b1
	jg = B
	jh = x
	ji = y
	goto aQ
}
func Fn10984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bt, fg, b, fh, aV, aW, bu, fi, fj, y, aq, fk, fl, fm, ar, bv int32
	var d, as, fn, bw, fo, bx, fp, at, fq, fr, fs, by, bz, ft, t, bA int32
	var bB, fu, aX, fv, R, bC, bD, fw, fx, fy, bE, h, fz, bF, fA, bG int32
	var fB, fC, E, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, fD, bR, fE int32
	var bS, fF, fG, c, bT, fH, aY, fI, S, bU, bV, fJ, fK, fL, bW, i int32
	var fM, fN, aZ, a0, bX, bY, bZ, b0, F, T, b1, b2, au, b3, b4, b5 int32
	var b6, b7, b8, av, a1, fO, fP, U, b9, ca, cb, cc, fQ, fR, aw, cd int32
	var ce, cf, cg, a2, a3, ch, ci, ax, cj, fS, a4, fT, V, ck, cl, fU int32
	var fV, fW, cm, j, fX, cn, fY, co, fZ, f0, G, cp, cq, cr, f1, f2 int32
	var W, cs, ct, cu, cv, a5, f3, f4, ay, cw, cx, cy, cz, cA, cB, f5 int32
	var cC, f6, cD, f7, f8, e, f9, ga, gb, gc, cE, cF, cG, cH, cI, gd int32
	var a6, ge, X, cJ, cK, gf, gg, gh, cL, k, gi, cM, gj, cN, gk, gl int32
	var l, cO, cP, gm, gn, a7, a8, cQ, cR, cS, cT, H, Y, cU, cV, gp int32
	var az, cW, cX, cY, cZ, c0, c1, c2, c3, gq, gr, aA, c4, c5, c6, c7 int32
	var gs, c8, gt, c9, gu, gv, gw, gx, da, gy, gz, u, gA, db, gB, dc int32
	var gC, gD, v, dd, de, gE, df, gF, dg, gG, gH, dh, di, dj, dk, dl int32
	var dm, dn, aB, do, dp, dq, a9, ba, bb, bc, bd, aC, z, A, B, aD int32
	var C, I, aE, dr, ds, dt, du, dv, dw, dx, dy, dz, n, be, gI, dA int32
	var dB, bf, dC, Z, dD, bg, dE, o, p, bh, gJ, dF, gK, dG, gL, gM int32
	var f, dH, aa, gN, gO, gP, gQ, dI, dJ, dK, dL, dM, dN, gR, bi, gS int32
	var ab, dO, dP, gT, gU, gV, dQ, q, gW, dR, gX, dS, gY, gZ, r, dT int32
	var dU, dV, g0, g1, bj, bk, dW, dX, dY, dZ, ac, J, d0, d1, g2, aF int32
	var d2, d3, d4, d5, d6, d7, d8, g3, g4, g5, d9, bl, g6, g7, aG, ea int32
	var eb, ec, ed, g8, ee, g9, ef, ha, hb, hc, hd, eg, aH, eh, he, bm int32
	var hf, ad, ei, ej, hg, hh, hi, ek, s, hj, el, hk, em, hl, hm, w int32
	var en, eo, ep, hn, eq, ho, er, hp, hq, es, et, eu, ev, ew, aI, ex int32
	var ey, ez, eA, eB, eC, K, aJ, aK, hr, hs, aL, eD, eE, eF, eG, eH int32
	var eI, bn, x, eJ, ae, af, L, N, O, bo, bp, bq, br, eK, aM, eL int32
	var eM, eN, eO, eP, eQ, aN, eR, eS, eT, aO, eU, eV, eW, aP, eX, eY int32
	var eZ, e0, e1, e2, e3, ag, ah, ai, aj, ak, e4, e5, D, al, am, an int32
	var e6, e7, aQ, aR, aS, e8, e9, ao, aT, fa, bs, P, Q, fb, fc, g int32
	var aU, fd, fe, ff, ap int32
	var ht int64
	_, _, _, _ = fm, fs, g5, hs
	bt = 0
	fg = m.G0
	b = fg - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	fh = m.G1
	ht = *(*int64)(unsafe.Add(a, uint32(fh)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ht
	if l3 == bt {
		goto J
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto b
	}
	if aV == 0 {
		goto J
	}
	switch l2 {
	case 0:
		goto K
	case 1:
		goto aQ
	default:
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = at + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = at + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = at + 125401
	fq = m.G10
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = m.Env.PyErr_Format(m, fr, at+124823, b+16)
	a = m.M
b:
	ff = m.G1
	Fn10888(m, ff+74625, 66, ff+1175)
	a = m.M
	ap = 0
e:
	m.G0 = b + 96
	return ap
L:
	if t != 0 {
		goto aS
	}
	bA = m.G1
	Fn10888(m, bA+74625, 68, bA+1175)
	a = m.M
	g = 0
c:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aU == 0 {
		ap = g
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fd {
		ap = g
		goto e
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fe
	if fe != 0 {
		ap = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	ap = g
	goto e
aT:
	ft = m.Env.PyObject_GetAttr(m, d, bw)
	a = m.M
	t = ft
	goto L
aU:
	if y == 0 {
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
i:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	fn = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[21])))
	fo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(fo)+72))
	if bx == as {
		goto aT
	}
	fp = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, d, bw)
	a = m.M
	t = fp
	goto L
J:
	if l2 != 1 {
		goto aR
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bv {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bv + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	d = ar
	goto i
K:
	fi = m.G1
	fj = Fn10977(m, l3, l1+l2<<2, b+72, b+68, l2, aV, fi+74971)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if fj < 0 {
		goto aU
	}
	if l2 != 0 {
		d = y
		goto i
	}
	if y != 0 {
		d = y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq + 74971
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aq + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq + 125401
	fk = m.G10
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = m.Env.PyErr_Format(m, fl, aq+124823, b+48)
	a = m.M
	goto b
aQ:
	aW = *(*int32)(unsafe.Add(a, uint32(l1)))
	bu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bu {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bu + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	goto K
aS:
	bB = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[22])))
	aX = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[23])))
	fv = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, fu, aX, fv)
	a = m.M
	if R == 0 {
		goto aX
	}
	bC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bC {
		h = R
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bC + 1
	h = R
M:
	fz = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[24])))
	fA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(fA)+72))
	if bG == 0 {
		goto aY
	}
	fB = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, h, bF)
	a = m.M
	E = fB
aZ:
	if E != 0 {
		goto a0
	}
	bH = 0
	ag = t
	ah = h
	ai = bH
	aj = bH
	ak = 68
N:
	e4 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < e4 {
		D = ah
		al = ai
		am = aj
		an = ak
		goto j
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = e5
	if e5 != 0 {
		D = ah
		al = ai
		am = aj
		an = ak
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	D = ah
	al = ai
	am = aj
	an = ak
j:
	if D == 0 {
		goto k
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e6 {
		goto k
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e7
	if e7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if am == 0 {
		ao = al
		aT = an
		goto l
	}
	aQ = al
	aR = am
	aS = an
a1:
	e8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < e8 {
		ao = aQ
		aT = aS
		goto l
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = e9
	if e9 != 0 {
		ao = aQ
		aT = aS
		goto l
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	ao = aQ
	aT = aS
l:
	fa = m.G1
	Fn10888(m, fa+74625, aT, fa+1175)
	a = m.M
	bs = 0
	if ao == bs {
		g = bs
		goto c
	}
	P = bs
	Q = ao
m:
	fb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fb {
		g = P
		goto c
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fc
	if fc != 0 {
		g = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	g = P
	goto c
O:
	e3 = 0
	ag = e0
	ah = e3
	ai = e1
	aj = e3
	ak = e2
	goto N
P:
	e0 = t
	e1 = 0
	e2 = 68
	goto O
aX:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto a2
	}
	fw = m.G11
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = m.Env.PyErr_GivenExceptionMatches(m, bD, fx)
	a = m.M
	if fy == 0 {
		goto P
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	bE = Fn10890(m, aX)
	a = m.M
	if bE == 0 {
		goto P
	}
	h = bE
	goto M
aY:
	fC = m.Env.PyObject_GetAttr(m, h, bF)
	a = m.M
	E = fC
	goto aZ
a0:
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bI {
		goto Q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if t == E {
		goto a3
	}
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < bP {
		g = bO
		goto c
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bP + 1
	g = bQ
	goto c
a3:
	fD = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[25])))
	fE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(fE)+72))
	if bS == 0 {
		goto a4
	}
	fF = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, d, bR)
	a = m.M
	c = fF
a5:
	if c != 0 {
		goto a6
	}
	bd = 71
T:
	aC = 0
	z = aC
	A = aC
	B = aC
	aD = bd
	C = aC
n:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	if C == aE {
		goto o
	}
	dr = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dr {
		goto o
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ds
	if ds != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	if B == 0 {
		goto p
	}
	dt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dt {
		goto p
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = du
	if du != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	if z == 0 {
		goto q
	}
	dv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dv {
		goto q
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dw
	if dw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	if A == 0 {
		goto r
	}
	dx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dx {
		goto r
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dy
	if dy != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	dz = *(*int32)(unsafe.Add(a, uint32(I)+92))
	n = *(*int32)(unsafe.Add(a, uint32(dz)))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(dz))) = be
	if n == be {
		goto a7
	}
	gI = m.G5
	if n != gI {
		goto a8
	}
a7:
	if n == 0 {
		goto s
	}
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dA {
		goto s
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dB
	if dB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	dE = 0
	o = dE
	p = dE
	bh = be
a9:
	Fn10985(m, I, b+92, b+88, b+84)
	a = m.M
	gJ = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(gJ)+uint32(_consts[27])))
	gK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dG = *(*int32)(unsafe.Add(a, uint32(gK)+72))
	if dG == 0 {
		goto ba
	}
	gL = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, d, dF)
	a = m.M
	f = gL
bb:
	dH = 77
	aa = 0
	if f == aa {
		ae = aa
		af = dH
		goto f
	}
	gN = m.G31
	if f == gN {
		goto U
	}
	gO = m.G30
	if f == gO {
		goto U
	}
	gP = m.G5
	if f != gP {
		goto bc
	}
U:
	gQ = m.G31
	dK = base.B2i32(f == gQ)
bd:
	dL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < dL {
		goto V
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = dM
	if dM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	if dK == 0 {
		goto g
	}
	dN = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[22])))
	bi = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[28])))
	gS = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bi, gS)
	a = m.M
	if ab == 0 {
		goto be
	}
	dO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dO {
		q = ab
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dO + 1
	q = ab
W:
	gW = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[29])))
	gX = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(gX)+72))
	if dS == 0 {
		goto bf
	}
	gY = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, q, dR)
	a = m.M
	r = gY
bg:
	dT = 78
	if r == 0 {
		L = q
		N = aa
		O = dT
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dU {
		goto X
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dV
	if dV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g1 = m.G43
	if g0 == g1 {
		goto bh
	}
	ac = r
	J = 0
	d0 = b + 76
	d1 = -2147483647
bi:
	g2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	aF = Fn10891(m, ac, d0, d1)
	a = m.M
	if J == 0 {
		goto t
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < d2 {
		goto t
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = d3
	if d3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	d4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d4 {
		goto Y
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d5
	if d5 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
Y:
	if aF != 0 {
		goto bj
	}
	ae = 0
	af = dT
f:
	L = 0
	N = ae
	O = af
d:
	bo = 0
	bp = L
	bq = N
	br = O
bk:
	eK = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aM = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bh
	if aM == 0 {
		goto u
	}
	eL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eL {
		goto u
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = eM
	if eM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if p == 0 {
		goto v
	}
	eN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < eN {
		goto v
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eO
	if eO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if o == 0 {
		goto w
	}
	eP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eP {
		goto w
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eQ
	if eQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if aN == 0 {
		goto x
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eR {
		goto x
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = eS
	if eS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
x:
	eT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eT
	aO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aO == eT {
		goto y
	}
	eU = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eU {
		goto y
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = eV
	if eV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
y:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = eW
	aP = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aP == eW {
		goto z
	}
	eX = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eX {
		goto z
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY
	if eY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
z:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eZ
	if bo == eZ {
		D = bp
		al = c
		am = bq
		an = br
		goto j
	}
	ag = bo
	ah = bp
	ai = c
	aj = bq
	ak = br
	goto N
a4:
	fG = m.Env.PyObject_GetAttr(m, d, bR)
	a = m.M
	c = fG
	goto a5
Z:
	ae = aa
	af = 78
	goto f
aa:
	L = aH
	N = 0
	O = 81
	goto d
ab:
	P = 0
	Q = c
	goto m
a:
	eJ = m.G1
	Fn10888(m, eJ+74625, x, eJ+1175)
	a = m.M
	goto ab
a6:
	bT = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[22])))
	aY = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[26])))
	fI = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, fH, aY, fI)
	a = m.M
	if S == 0 {
		goto bl
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bU {
		i = S
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bU + 1
	i = S
ac:
	fM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fN = m.G43
	if fM == fN {
		goto bm
	}
	F = 0
	T = i
	b1 = b + 76
	b2 = -2147483647
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	au = Fn10891(m, T, b1, b2)
	a = m.M
	if F == 0 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		goto A
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		goto ad
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b6
	if b6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ad:
	if au == 0 {
		goto B
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < b7 {
		goto ae
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = b8
	if b8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ae:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
	if av == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 2
af:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a1
	fO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	U = m.Env.PyObject_VectorcallMethod(m, fP, b+72, int32(-2147483647), a1)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto ag
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ca
	if ca != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	cb = 73
	if U != 0 {
		goto bo
	}
	cc = 0
	z = a1
	A = cc
	B = c
	aD = cb
	C = cc
	goto n
B:
	bd = 72
	goto T
bl:
	bV = m.Env.PyErr_Occurred(m)
	a = m.M
	if bV == 0 {
		goto bp
	}
	fJ = m.G11
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fL = m.Env.PyErr_GivenExceptionMatches(m, bV, fK)
	a = m.M
	if fL == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bp:
	bW = Fn10890(m, aY)
	a = m.M
	if bW == 0 {
		goto B
	}
	i = bW
	goto ac
bm:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < bX {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = bX + 1
bq:
	bY = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < bY {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bY + 1
br:
	bZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bZ {
		goto ah
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ah:
	F = a0
	T = aZ
	b1 = b + 72
	b2 = 2
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	fQ = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, fR, b+72, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		goto ai
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ai:
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cf {
		goto aj
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cg
	if cg != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	a2 = 0
	if aw == 0 {
		a3 = 0
		z = a3
		A = a3
		B = a2
		aD = cb
		C = a3
		goto n
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ch {
		goto ak
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ci
	if ci != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
	if ax == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 2
al:
	cj = m.G1
	fS = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[22])))
	a4 = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[32])))
	fT = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, fS, a4, fT)
	a = m.M
	if V == 0 {
		goto bs
	}
	ck = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ck {
		j = V
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ck + 1
	j = V
am:
	fX = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(fX)+uint32(_consts[33])))
	fY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = *(*int32)(unsafe.Add(a, uint32(fY)+72))
	if co == 0 {
		goto bt
	}
	fZ = m.T0[co].(func(*base.Module, int32, int32) int32)(m, j, cn)
	a = m.M
	G = fZ
bu:
	cp = 75
	if G != 0 {
		goto bv
	}
	a9 = c
	ba = j
	bb = a2
	bc = cp
an:
	z = a9
	A = ba
	B = bb
	aD = bc
	C = c
	goto n
ao:
	a9 = c
	ba = 0
	bb = a2
	bc = 75
	goto an
bs:
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto bw
	}
	fU = m.G11
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = m.Env.PyErr_GivenExceptionMatches(m, cl, fV)
	a = m.M
	if fW == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bw:
	cm = Fn10890(m, a4)
	a = m.M
	if cm == 0 {
		goto ao
	}
	j = cm
	goto am
bt:
	f0 = m.Env.PyObject_GetAttr(m, j, cn)
	a = m.M
	G = f0
	goto bu
bv:
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cq {
		goto ap
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cr
	if cr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	f1 = m.G1
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	W = m.Env.PyObject_VectorcallMethod(m, f2, b+72, int32(-2147483646), int32(0))
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto aq
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cu {
		goto ar
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cv
	if cv != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ar:
	if W == 0 {
		a5 = 0
		a9 = a5
		ba = a5
		bb = a5
		bc = cp
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	f3 = m.G1
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	ay = m.Env.PyObject_VectorcallMethod(m, f4, b+72, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto as
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
as:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto at
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
at:
	if ay == 0 {
		bd = 74
		goto T
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cA {
		goto au
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cB
	if cB != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
au:
	f5 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[27])))
	f6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(f6)+72))
	if cD == 0 {
		goto bx
	}
	f7 = m.T0[cD].(func(*base.Module, int32, int32) int32)(m, d, cC)
	a = m.M
	e = f7
by:
	if e != 0 {
		goto bz
	}
	x = 77
	goto a
bx:
	f8 = m.Env.PyObject_GetAttr(m, d, cC)
	a = m.M
	e = f8
	goto by
bz:
	f9 = m.G31
	if e == f9 {
		goto av
	}
	ga = m.G30
	if e == ga {
		goto av
	}
	gb = m.G5
	if e != gb {
		goto bA
	}
av:
	gc = m.G31
	cF = base.B2i32(e == gc)
bB:
	cG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cG {
		goto aw
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cH
	if cH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aw:
	if cF == 0 {
		goto h
	}
	cI = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[22])))
	a6 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[28])))
	ge = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, gd, a6, ge)
	a = m.M
	if X == 0 {
		goto bC
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cJ {
		k = X
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = cJ + 1
	k = X
ax:
	gi = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[29])))
	gj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(gj)+72))
	if cN == 0 {
		goto bD
	}
	gk = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, k, cM)
	a = m.M
	l = gk
bE:
	if l != 0 {
		goto bF
	}
	e0 = k
	e1 = c
	e2 = 78
	goto O
ay:
	do = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < do {
		goto az
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dp
	if dp != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
az:
	dq = m.G1
	Fn10888(m, dq+74625, dn, dq+1175)
	a = m.M
	goto ab
bA:
	cE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= cE {
		cF = cE
		goto bB
	}
	dn = 77
	aB = e
	goto ay
h:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c2 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = c2 + 1
bG:
	c3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c3
	gq = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aA = m.Env.PyObject_VectorcallMethod(m, gr, b+72, int32(-2147483647), c3)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < c4 {
		goto aA
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = c5
	if c5 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aA:
	if aA != 0 {
		goto bH
	}
	x = 79
	goto a
bC:
	cK = m.Env.PyErr_Occurred(m)
	a = m.M
	if cK == 0 {
		goto aB
	}
	gf = m.G11
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	gh = m.Env.PyErr_GivenExceptionMatches(m, cK, gg)
	a = m.M
	if gh != 0 {
		goto bI
	}
	x = 78
	goto a
aB:
	cL = Fn10890(m, a6)
	a = m.M
	if cL != 0 {
		k = cL
		goto ax
	}
	x = 78
	goto a
bI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aB
bD:
	gl = m.Env.PyObject_GetAttr(m, k, cM)
	a = m.M
	l = gl
	goto bE
bF:
	cO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cO {
		goto aC
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cP
	if cP != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aC:
	gm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	gn = m.G43
	if gm == gn {
		goto bJ
	}
	H = 0
	Y = l
	cU = b + 76
	cV = -2147483647
bK:
	gp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	az = Fn10891(m, Y, cU, cV)
	a = m.M
	if H == 0 {
		goto C
	}
	cW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cW {
		goto C
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cX
	if cX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
C:
	cY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cY {
		goto aD
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cZ
	if cZ != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aD:
	if az != 0 {
		goto bL
	}
	x = 78
	goto a
bJ:
	a7 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cQ {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cQ + 1
bM:
	cR = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cR {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = cR + 1
bN:
	cS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cS {
		goto aE
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cT
	if cT != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aE:
	H = a8
	Y = a7
	cU = b + 72
	cV = 2
	goto bK
bL:
	c0 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c0 {
		goto h
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c1
	if c1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	goto h
bH:
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < c6 {
		goto aF
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = c7
	if c7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aF:
	gs = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(gs)+uint32(_consts[25])))
	gt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(gt)+76))
	if c9 == 0 {
		goto bO
	}
	gu = m.G5
	gv = m.T0[c9].(func(*base.Module, int32, int32, int32) int32)(m, d, c8, gu)
	a = m.M
	da = gv
bP:
	if 0 <= da {
		goto bQ
	}
	x = 80
	goto a
bO:
	gw = m.G5
	gx = m.Env.PyObject_SetAttr(m, d, c8, gw)
	a = m.M
	da = gx
	goto bP
bQ:
	gy = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[23])))
	u = Fn10882(m, gz)
	a = m.M
	if u == 0 {
		x = 81
		goto a
	}
	gA = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[36])))
	gB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(gB)+72))
	if dc == 0 {
		goto bR
	}
	gC = m.T0[dc].(func(*base.Module, int32, int32) int32)(m, u, db)
	a = m.M
	v = gC
bS:
	if v != 0 {
		goto bT
	}
	dn = 81
	aB = u
	goto ay
bR:
	gD = m.Env.PyObject_GetAttr(m, u, db)
	a = m.M
	v = gD
	goto bS
bT:
	dd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dd {
		goto aG
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = de
	if de != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aG:
	gE = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[21])))
	gF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(gF)+76))
	if dg == 0 {
		goto bU
	}
	gG = m.T0[dg].(func(*base.Module, int32, int32, int32) int32)(m, d, df, v)
	a = m.M
	dh = gG
bV:
	if 0 <= dh {
		goto bW
	}
	aQ = c
	aR = v
	aS = 81
	goto a1
bU:
	gH = m.Env.PyObject_SetAttr(m, d, df, v)
	a = m.M
	dh = gH
	goto bV
bW:
	di = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < di {
		goto aH
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = dj
	if dj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aH:
	dk = m.G5
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < dl {
		P = dk
		Q = c
		goto m
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl + 1
	P = dm
	Q = c
	goto m
a8:
	bf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < dC {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dC + 1
bX:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if Z != 0 {
		goto bY
	}
	bg = 0
aI:
	o = bg
	p = bf
	bh = n
	goto a9
bY:
	dD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < dD {
		bg = Z
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = dD + 1
	bg = Z
	goto aI
ba:
	gM = m.Env.PyObject_GetAttr(m, d, dF)
	a = m.M
	f = gM
	goto bb
bc:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if dI <= dJ {
		dK = dJ
		goto bd
	}
	L = dI
	N = f
	O = dH
	goto d
g:
	if c != 0 {
		goto bZ
	}
	d8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d8 + 43780
	g3 = m.G27
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	g5 = m.Env.PyErr_Format(m, g4, d8+11197, b)
	a = m.M
	ae = aa
	af = 79
	goto f
be:
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto b0
	}
	gT = m.G11
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dP, gU)
	a = m.M
	if gV == 0 {
		goto Z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b0:
	dQ = Fn10890(m, bi)
	a = m.M
	if dQ == 0 {
		goto Z
	}
	q = dQ
	goto W
bf:
	gZ = m.Env.PyObject_GetAttr(m, q, dR)
	a = m.M
	r = gZ
	goto bg
bh:
	bj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dW {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dW + 1
b1:
	dX = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dX {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dX + 1
b2:
	dY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dY {
		goto aJ
	}
	dZ = dY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dZ
	if dZ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aJ:
	ac = bj
	J = bk
	d0 = b + 72
	d1 = 2
	goto bi
bj:
	d6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d6 {
		goto g
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = d7
	if d7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	goto g
bZ:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d9 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d9 + 1
b3:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, g7, b+72, int32(-2147483647), bl)
	a = m.M
	ea = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ea {
		goto aK
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eb
	if eb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	if aG == 0 {
		ae = bl
		af = 79
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < ec {
		goto aL
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = ed
	if ed != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aL:
	g8 = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[25])))
	g9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(g9)+76))
	if ef == 0 {
		goto b4
	}
	ha = m.G5
	hb = m.T0[ef].(func(*base.Module, int32, int32, int32) int32)(m, d, ee, ha)
	a = m.M
	eg = hb
b5:
	aH = 0
	if aH <= eg {
		goto b6
	}
	L = aH
	N = 0
	O = 80
	goto d
b4:
	hc = m.G5
	hd = m.Env.PyObject_SetAttr(m, d, ee, hc)
	a = m.M
	eg = hd
	goto b5
b6:
	eh = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[22])))
	bm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[23])))
	hf = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	ad = m.Env.X_PyDict_GetItem_KnownHash(m, he, bm, hf)
	a = m.M
	if ad == 0 {
		goto b7
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ei {
		s = ad
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ei + 1
	s = ad
aM:
	hj = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[36])))
	hk = *(*int32)(unsafe.Add(a, uint32(s)+4))
	em = *(*int32)(unsafe.Add(a, uint32(hk)+72))
	if em == 0 {
		goto b8
	}
	hl = m.T0[em].(func(*base.Module, int32, int32) int32)(m, s, el)
	a = m.M
	w = hl
b9:
	en = 81
	if w == 0 {
		L = aH
		N = s
		O = en
		goto d
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eo {
		goto aN
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ep
	if ep != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aN:
	hn = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[21])))
	ho = *(*int32)(unsafe.Add(a, uint32(d)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ho)+76))
	if er == 0 {
		goto ca
	}
	hp = m.T0[er].(func(*base.Module, int32, int32, int32) int32)(m, d, eq, w)
	a = m.M
	es = hp
cb:
	et = 0
	if et <= es {
		goto cc
	}
	bo = w
	bp = 0
	bq = et
	br = en
	goto bk
b7:
	ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if ej == 0 {
		goto cd
	}
	hg = m.G11
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	hi = m.Env.PyErr_GivenExceptionMatches(m, ej, hh)
	a = m.M
	if hi == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cd:
	ek = Fn10890(m, bm)
	a = m.M
	if ek == 0 {
		goto aa
	}
	s = ek
	goto aM
b8:
	hm = m.Env.PyObject_GetAttr(m, s, el)
	a = m.M
	w = hm
	goto b9
ca:
	hq = m.Env.PyObject_SetAttr(m, d, eq, w)
	a = m.M
	es = hq
	goto cb
cc:
	eu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eu {
		goto aO
	}
	ev = eu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ev
	if ev != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aO:
	ew = *(*int32)(unsafe.Add(a, uint32(I)+92))
	aI = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = bh
	if aI == 0 {
		goto D
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		goto D
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey
	if ey != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	ez = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ez {
		goto E
	}
	eA = ez + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = eA
	if eA != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	eB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < eB {
		goto F
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = eC
	if eC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aK == 0 {
		goto aP
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aK)+20))
	if hr == K {
		goto aP
	}
	hs = m.Env.PyException_SetTraceback(m, aK, K)
	a = m.M
aP:
	aL = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = aK
	if aL == 0 {
		goto G
	}
	eD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eD {
		goto G
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = eE
	if eE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	if aJ == 0 {
		goto H
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eF {
		goto H
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eG
	if eG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
H:
	if K == 0 {
		goto I
	}
	eH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eH {
		goto I
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eI
	if eI != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
I:
	bn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bn
	x = aD
	goto a
}
func Fn11323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c2, jb, b, jc, b2, b3, c3, jd, je, aw, bl, jf, jg, jh, bm, c4 int32
	var c, ax, ji, jj, jk, c5, jl, c6, jm, bn, jn, jo, jp, c7, c8, jq int32
	var G, c9, jr, js, jt, ju, da, db, dc, dd, de, jv, jw, b4, jx, jy int32
	var jz, df, jA, dg, jB, jC, H, jD, jE, jF, jG, dh, di, dj, dk, dl int32
	var dm, dn, do, S, jH, b5, ay, jI, dp, b6, dq, b7, dr, jJ, ah, q int32
	var r, jK, ds, jL, dt, jM, jN, I, du, b8, dv, dw, jO, jP, e, dx int32
	var b9, dy, dz, dA, dB, dC, jQ, dD, jR, dE, jS, jT, A, dF, dG, jU int32
	var jV, W, d, dH, ca, dI, dJ, dK, dL, dM, B, jW, jX, dN, jY, jZ int32
	var j0, bo, cb, dO, dP, dQ, dR, dS, a4, dT, dU, cc, cd, ce, j1, j2 int32
	var cf, dV, j3, j4, cg, j5, j6, ch, az, dW, dX, j7, dY, j8, dZ, j9 int32
	var ka, i, d0, d1, ci, kb, d2, d3, a5, kc, a6, d4, d5, kd, ke, bp int32
	var d6, d7, d8, d9, ea, eb, ec, ed, kf, ee, kg, ef, kh, ki, aA, aB int32
	var eg, eh, kj, ei, kk, ej, kl, km, ek, el, em, en, aR, kn, ko, bq int32
	var eo, ep, eq, er, kp, es, kq, et, kr, ks, J, eu, kt, ku, kv, kw int32
	var ev, ew, kx, ky, kz, kA, kB, ex, ey, ez, kC, eA, kD, eB, kE, kF int32
	var t, cj, eC, kG, eD, kH, eE, kI, kJ, aC, kK, kL, br, eF, eG, eH int32
	var eI, X, eJ, eK, eL, eM, eN, kM, eO, kN, eP, kO, kP, aS, eQ, eR int32
	var kQ, kR, eS, kS, eT, kT, kU, C, eU, eV, kV, kW, kX, bs, eW, ck int32
	var eX, eY, eZ, cl, e0, e1, kY, e2, kZ, e3, k0, k1, K, bt, k2, k3 int32
	var k4, k5, e4, e5, e6, e7, e8, k6, e9, k7, fa, k8, k9, L, la, lb int32
	var lc, ld, fb, fc, fd, fe, ff, le, fg, lf, fh, lg, lh, aD, cm, li int32
	var lj, aE, fi, fj, lk, fk, ll, fl, lm, ln, fm, fn, fo, fp, fq, lo int32
	var lp, lq, fr, a7, fs, ft, fu, fv, lr, fw, ls, fx, lt, lu, N, fy int32
	var lv, lw, lx, ly, fz, fA, fB, fC, fD, fE, lz, fF, lA, fG, lB, lC int32
	var s, bu, bv, fH, lD, lE, ai, lF, fI, lG, fJ, lH, lI, aF, fK, fL int32
	var lJ, lK, a8, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, f2, aj, ak, bw, bx, f3, f4, u, v, w, x, by, f5 int32
	var f6, aG, f, g, T, f7, bz, f8, f9, ga, gb, gc, gd, lL, j, lM int32
	var aH, lN, O, lO, lP, lQ, a9, cn, co, ge, gf, cp, cq, gg, cr, lR int32
	var cs, gh, lS, gi, ct, gj, cu, cv, gk, gl, cw, gm, lT, D, bA, lU int32
	var lV, gn, cx, gp, lW, gq, lX, lY, y, cy, gr, gs, lZ, l4, l5, gt int32
	var l6, l7, gu, bB, gv, cz, gw, gx, gy, gz, gA, l8, gB, l9, cA, gC int32
	var gD, cB, gE, gF, cC, gG, gH, gI, bC, gJ, gK, gL, gM, gN, ma, gO int32
	var mb, gP, mc, md, gQ, me, k, mf, aI, mg, P, mh, mi, mj, ba, cD int32
	var cE, gR, gS, cF, cG, gT, cH, mk, cI, gU, ml, gV, cJ, gW, cK, cL int32
	var gX, gY, cM, gZ, mm, E, bD, mn, mo, g0, g1, g2, aT, bE, bF, mp int32
	var mq, bG, g3, g4, g5, g6, g7, g8, bH, g9, mr, bb, aJ, al, ms, ha int32
	var mt, mu, mv, mw, mx, cN, hb, cO, hc, my, hd, cP, he, mz, mA, cQ int32
	var hf, z, hg, mB, hh, mC, hi, mD, mE, F, cR, hj, mF, hk, mG, hl int32
	var mH, mI, aU, mJ, mK, bI, hm, hn, ho, hp, hq, hr, cS, hs, ht, mL int32
	var hu, mM, hv, mN, mO, Q, hw, hx, cT, mP, mQ, bJ, hy, cU, hz, hA int32
	var hB, hC, hD, hE, hF, hG, mR, hH, mS, mT, hI, hJ, hK, hL, mU, mV int32
	var bK, bL, hM, hN, hO, hP, mW, hQ, mX, hR, mY, mZ, aV, hS, hT, m0 int32
	var m1, hU, m2, hV, m3, m4, R, hW, hX, m5, m6, hY, bM, hZ, cV, h0 int32
	var h1, h2, h3, h4, h5, h6, m7, h7, h8, h9, m8, h, U, bc, bN, ia int32
	var cW, ib, ic, id, ie, Y, cX, m9, ig, ih, cY, ii, bd, ij, cZ, ik int32
	var be, bf, il, im, in, io, bO, ip, iq, ir, is, it, iu, aW, bP, bQ int32
	var na, nb, bR, iv, iw, ix, iy, iz, iA, bS, l, n, o, p, aX, aY int32
	var aZ, a0, a1, Z, aa, ab, ac, ad, ae, af, iB, bT, iC, iD, iE, iF int32
	var iG, iH, a2, a3, iI, iJ, iK, iL, iM, iN, c0, am, an, ao, ap, aq int32
	var ar, as, iO, iP, iQ, iR, iS, c1, at, bg, au, bh, bi, av, bU, iT int32
	var iU, iV, iW, bV, iX, iY, bW, iZ, i0, i1, i2, i3, bX, bY, bZ, b0 int32
	var aK, aL, aM, aN, i4, i5, aO, aP, aQ, i6, i7, ag, V, b1, i8, i9 int32
	var ja, bj, bk int32
	var nc int64
	_, _, _, _, _, _ = jh, jp, kB, l5, mq, nb
	c2 = 0
	jb = m.G0
	b = jb - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c2
	jc = m.G1
	nc = *(*int64)(unsafe.Add(a, uint32(jc)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = nc
	if l3 == c2 {
		goto al
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if b2 < 0 {
		goto g
	}
	if b2 == 0 {
		goto al
	}
	switch l2 {
	case 0:
		goto am
	case 1:
		goto br
	default:
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn + 86498
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bn + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bn + 125401
	jn = m.G10
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	jp = m.Env.PyErr_Format(m, jo, bn+124823, b+32)
	a = m.M
g:
	ja = m.G1
	Fn11032(m, ja+86449, 1146, ja+933)
	a = m.M
	bj = 0
	bk = b
q:
	m.G0 = bk + 128
	return bj
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if b1 == 0 {
		bj = ag
		bk = V
		goto q
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i8 {
		bj = ag
		bk = V
		goto q
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = i9
	if i9 != 0 {
		bj = ag
		bk = V
		goto q
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	bj = ag
	bk = V
	goto q
r:
	if aQ == 0 {
		ag = aO
		V = aP
		goto h
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < i6 {
		ag = aO
		V = aP
		goto h
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = i7
	if i7 != 0 {
		ag = aO
		V = aP
		goto h
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	ag = aO
	V = aP
	goto h
j:
	i4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < i4 {
		aO = aK
		aP = aL
		aQ = aN
		goto r
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = i5
	if i5 != 0 {
		aO = aK
		aP = aL
		aQ = aN
		goto r
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	aO = aK
	aP = aL
	aQ = aN
	goto r
v:
	if bZ == 0 {
		aO = bX
		aP = bY
		aQ = b0
		goto r
	}
	aK = bX
	aL = bY
	aM = bZ
	aN = b0
	goto j
k:
	bU = *(*int32)(unsafe.Add(a, uint32(at)+124))
	if bU == 0 {
		goto w
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < iT {
		goto w
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = iU
	if iU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
w:
	if av == 0 {
		goto x
	}
	iV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < iV {
		goto x
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = iW
	if iW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
x:
	bV = *(*int32)(unsafe.Add(a, uint32(at)+120))
	if bV == 0 {
		goto y
	}
	iX = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iX {
		goto y
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iY
	if iY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
y:
	bW = *(*int32)(unsafe.Add(a, uint32(at)+116))
	if bW == 0 {
		goto z
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iZ {
		goto z
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = i0
	if i0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
z:
	if au == 0 {
		goto A
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < i1 {
		goto A
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = i2
	if i2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
A:
	i3 = m.G1
	Fn11032(m, i3+86449, bi, i3+933)
	a = m.M
	bX = 0
	bY = at
	bZ = bg
	b0 = bh
	goto v
an:
	c1 = 0
	at = b
	bg = iR
	au = c1
	bh = c1
	bi = iS
	av = c1
	goto k
ao:
	iR = 0
	iS = iQ
	goto an
l:
	if am == 0 {
		at = an
		bg = ao
		au = ap
		bh = aq
		bi = ar
		av = as
		goto k
	}
	iO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iO {
		at = an
		bg = ao
		au = ap
		bh = aq
		bi = ar
		av = as
		goto k
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iP
	if iP != 0 {
		at = an
		bg = ao
		au = ap
		bh = aq
		bi = ar
		av = as
		goto k
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	at = an
	bg = ao
	au = ap
	bh = aq
	bi = ar
	av = as
	goto k
ap:
	c0 = 0
	am = iL
	an = b
	ao = c0
	ap = c0
	aq = iM
	ar = iN
	as = c0
	goto l
aq:
	jz = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[38])))
	jA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(jA)+72))
	if dg == 0 {
		goto bt
	}
	jB = m.T0[dg].(func(*base.Module, int32, int32) int32)(m, c, df)
	a = m.M
	H = jB
bu:
	if H != 0 {
		goto bv
	}
	iQ = 1148
	goto ao
ar:
	c9 = 1147
	if G == 0 {
		iQ = c9
		goto ao
	}
	jr = m.G31
	if G == jr {
		goto as
	}
	js = m.G30
	if G == js {
		goto as
	}
	jt = m.G5
	if G != jt {
		goto bw
	}
as:
	ju = m.G31
	dc = base.B2i32(G == ju)
bx:
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		goto at
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
at:
	if dc != 0 {
		goto aq
	}
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[39])))
	b4 = 0
	jx = m.G23
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	Fn11082(m, jy, jw, b4, b4)
	a = m.M
	iR = b4
	iS = c9
	goto an
by:
	jq = m.Env.PyObject_GetAttr(m, c, c5)
	a = m.M
	G = jq
	goto ar
bz:
	if aw == 0 {
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c7 {
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c8
	if c8 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto g
B:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	ji = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[40])))
	if jj == ax {
		goto aq
	}
	jk = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(jk)+uint32(_consts[41])))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(jl)+72))
	if c6 == 0 {
		goto by
	}
	jm = m.T0[c6].(func(*base.Module, int32, int32) int32)(m, c, c5)
	a = m.M
	G = jm
	goto ar
al:
	if l2 != 1 {
		goto bs
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l1)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < c4 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = c4 + 1
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	c = bm
	goto B
am:
	jd = m.G1
	je = Fn11199(m, l3, l1+l2<<2, b+88, b+84, l2, b2, jd+86498)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if je < 0 {
		goto bz
	}
	if l2 != 0 {
		c = aw
		goto B
	}
	if aw != 0 {
		c = aw
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	bl = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bl + 86498
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bl + 125401
	jf = m.G10
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	jh = m.Env.PyErr_Format(m, jg, bl+124823, b+64)
	a = m.M
	goto g
br:
	b3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < c3 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = c3 + 1
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	goto am
bw:
	da = 0
	db = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if da <= db {
		dc = db
		goto bx
	}
	iL = G
	iM = da
	iN = 1147
	goto ap
bt:
	jC = m.Env.PyObject_GetAttr(m, c, df)
	a = m.M
	H = jC
	goto bu
bv:
	jD = m.G31
	if H == jD {
		goto au
	}
	jE = m.G30
	if H == jE {
		goto au
	}
	jF = m.G5
	if H != jF {
		goto bC
	}
au:
	jG = m.G31
	dj = base.B2i32(H == jG)
bD:
	dk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dk {
		goto av
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dl
	if dl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
av:
	if dj == 0 {
		goto bE
	}
	dm = m.G5
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < dn {
		ag = dm
		V = b
		goto h
	}
	do = m.G5
	*(*int32)(unsafe.Add(a, uint32(do))) = dn + 1
	ag = do
	V = b
	goto h
bC:
	dh = 0
	di = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if dh <= di {
		dj = di
		goto bD
	}
	iL = H
	iM = dh
	iN = 1148
	goto ap
bE:
	S = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jH = *(*int32)(unsafe.Add(a, uint32(S)+92))
	b5 = jH
bF:
	ay = *(*int32)(unsafe.Add(a, uint32(b5)))
	if ay == 0 {
		goto bG
	}
	jI = m.G5
	if ay != jI {
		goto bH
	}
bG:
	dp = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if dp != 0 {
		b5 = dp
		goto bF
	}
	b6 = 0
	ah = b6
	q = b6
	r = b6
bI:
	jK = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[41])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if dt == 0 {
		goto bJ
	}
	jM = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	I = jM
bK:
	du = 1151
	if I != 0 {
		goto bL
	}
	b8 = 0
	u = b8
	v = b8
	w = du
	x = b8
b:
	by = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if by == 0 {
		goto C
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < f5 {
		goto C
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = f6
	if f6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
C:
	aG = x
	f = u
	g = v
	T = w
D:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f7
	bz = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if bz == f7 {
		goto E
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < f8 {
		goto E
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = f9
	if f9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
E:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ga
	if aG == ga {
		goto F
	}
	gb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gb {
		goto F
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gc
	if gc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
F:
	gd = *(*int32)(unsafe.Add(a, uint32(S)+88))
	if gd != 0 {
		goto bM
	}
	j = 0
bN:
	lM = m.G80
	aH = *(*int32)(unsafe.Add(a, uint32(lM)))
	lN = m.G79
	if j == aH {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(lN)))
	if j == O {
		goto G
	}
	lO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)+84))
	if -1 < lP {
		goto aw
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if lQ&64 == 0 {
		goto aw
	}
	if aH == 0 {
		goto bO
	}
	a9 = 1
	if j == aH {
		D = a9
		goto c
	}
	if j == O {
		D = a9
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if cn != 0 {
		goto bP
	}
	co = j
bQ:
	if co == 0 {
		goto bR
	}
	ge = *(*int32)(unsafe.Add(a, uint32(co)+128))
	if ge != aH {
		co = ge
		goto bQ
	}
	D = a9
c:
	bA = D
H:
	gn = bA
bS:
	if gn == 0 {
		goto bT
	}
G:
	cx = m.G1
	Fn11032(m, cx+86449, T, cx+933)
	a = m.M
	Fn11033(m, S, b+124, b+120, b+116)
	a = m.M
	gp = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[41])))
	lW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gq = *(*int32)(unsafe.Add(a, uint32(lW)+72))
	if gq == 0 {
		goto bU
	}
	lX = m.T0[gq].(func(*base.Module, int32, int32) int32)(m, c, gp)
	a = m.M
	y = lX
bV:
	cy = 1158
	if y != 0 {
		goto bW
	}
	l = f
	n = g
	o = cy
	p = 0
a:
	aX = l
	aY = 0
	aZ = n
	a0 = o
	a1 = p
m:
	Z = 0
	aa = b
	ab = aX
	ac = aY
	ad = aZ
	ae = a0
	af = a1
n:
	iB = *(*int32)(unsafe.Add(a, uint32(S)+92))
	bT = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = ah
	if bT == 0 {
		goto I
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < iC {
		goto I
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = iD
	if iD != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
I:
	if q == 0 {
		goto J
	}
	iE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < iE {
		goto J
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = iF
	if iF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if r == 0 {
		am = Z
		an = aa
		ao = ab
		ap = ac
		aq = ad
		ar = ae
		as = af
		goto l
	}
	iG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iG {
		am = Z
		an = aa
		ao = ab
		ap = ac
		aq = ad
		ar = ae
		as = af
		goto l
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = iH
	if iH != 0 {
		am = Z
		an = aa
		ao = ab
		ap = ac
		aq = ad
		ar = ae
		as = af
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	am = Z
	an = aa
	ao = ab
	ap = ac
	aq = ad
	ar = ae
	as = af
	goto l
bH:
	dq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dq {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = dq + 1
bX:
	b7 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < dr {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = dr + 1
bY:
	jJ = m.Env.PyException_GetTraceback(m, ay)
	a = m.M
	ah = ay
	q = b7
	r = jJ
	goto bI
bJ:
	jN = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	I = jN
	goto bK
o:
	iI = m.G5
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < iJ {
		bX = iI
		bY = b
		bZ = a2
		b0 = a3
		goto v
	}
	iK = m.G5
	*(*int32)(unsafe.Add(a, uint32(iK))) = iJ + 1
	bX = iK
	bY = b
	bZ = a2
	b0 = a3
	goto v
bL:
	dv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dv {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = dv + 1
bZ:
	dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = dw
	jO = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	e = m.Env.PyObject_VectorcallMethod(m, jP, b+88, int32(-2147483647), dw)
	a = m.M
	dx = *(*int32)(unsafe.Add(a, uint32(I)))
	if dx < 1073741824 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
K:
	dB = 0
	if e != 0 {
		goto b1
	}
	dC = 0
	u = dC
	v = dC
	w = du
	x = dB
	goto b
b0:
	b9 = dx + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b9
	if b9 == 0 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dz = b9
b3:
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dA
	if dA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto K
b2:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dy {
		goto K
	}
	dz = dy
	goto b3
b1:
	jQ = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[43])))
	jR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(jR)+72))
	if dE == 0 {
		goto b4
	}
	jS = m.T0[dE].(func(*base.Module, int32, int32) int32)(m, c, dD)
	a = m.M
	A = jS
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A
	dF = 1152
	if A != 0 {
		goto b6
	}
	u = e
	v = 0
	w = dF
	x = dB
	goto b
b4:
	jT = m.Env.PyObject_GetAttr(m, c, dD)
	a = m.M
	A = jT
	goto b5
b6:
	dG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dG {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = dG + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = e
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	W = 0
	d = m.Env.PyObject_VectorcallMethod(m, jV, b+88, int32(-2147483646), W)
	a = m.M
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dH {
		goto L
	}
	ca = dH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ca
	if ca != 0 {
		dJ = ca
		goto b8
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	dI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dI {
		goto L
	}
	dJ = dI
b8:
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dK
	if dK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	if d == 0 {
		u = e
		v = 0
		w = dF
		x = W
		goto b
	}
	dL = 1153
	dM = m.Env.PyObject_Size(m, e)
	a = m.M
	if dM == -1 {
		u = e
		v = d
		w = dL
		x = W
		goto b
	}
	B = m.Env.PyLong_FromSsize_t(m, dM)
	a = m.M
	if B == 0 {
		u = e
		v = d
		w = dL
		x = W
		goto b
	}
	jW = m.G5
	if B != jW {
		goto b9
	}
	jX = m.G5
	if d != jX {
		goto ax
	}
	az = 0
i:
	dW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dW {
		goto ay
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dX
	if dX != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ay:
	if az == 0 {
		goto s
	}
	j7 = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[41])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if dZ == 0 {
		goto ca
	}
	j9 = m.T0[dZ].(func(*base.Module, int32, int32) int32)(m, c, dY)
	a = m.M
	i = j9
cb:
	if i != 0 {
		goto cc
	}
	u = e
	v = d
	w = 1155
	x = W
	goto b
az:
	f3 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < f3 {
		u = e
		v = d
		w = bx
		x = W
		goto b
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = f4
	if f4 != 0 {
		u = e
		v = d
		w = bx
		x = W
		goto b
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	u = e
	v = d
	w = bx
	x = W
	goto b
M:
	az = base.B2i32(ch != 0)
	goto i
cd:
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ch = j5 - j6
	goto M
aA:
	if 0 <= cg {
		az = cg
		goto i
	}
	bw = B
	bx = 1153
	goto az
ax:
	j3 = m.Env.PyObject_RichCompare(m, d, B, int32(3))
	a = m.M
	j4 = Fn11229(m, j3)
	a = m.M
	cg = j4
	goto aA
b9:
	if d == B {
		az = 0
		goto i
	}
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jY = m.G35
	if dN == jY {
		jZ = Fn11324(m, d, B)
		a = m.M
		cg = jZ
		goto aA
	}
	j0 = m.G36
	if dN != j0 {
		goto ax
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if bo != cb {
		goto ce
	}
	a4 = int32(uint32(bo) >> 3)
cf:
	dT = 0
	if a4 == dT {
		az = dT
		goto i
	}
	if a4 == 1 {
		goto cd
	}
	dU = a4<<2 + 8
	cc = a4
	cd = d + dU
	ce = B + dU
cg:
	j1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	j2 = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = j1 - j2
	if uint32(cc) < 2 {
		ch = cf
		goto M
	}
	dV = -4
	if cf == 0 {
		cc = cc + -1
		cd = cd + dV
		ce = ce + dV
		goto cg
	}
	ch = cf
	goto M
ce:
	dO = 3
	dP = bo & dO
	if dP != cb&dO {
		az = 1
		goto i
	}
	dQ = 1
	dR = 3
	dS = int32(uint32(bo) >> (uint(dR) % 32))
	if base.B2i32(dS-int32(uint32(cb)>>(uint(dR)%32)) != 0)&base.B2i32(dP != dQ) != 0 {
		az = dQ
		goto i
	}
	a4 = dS
	goto cf
aB:
	ey = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ey {
		goto aC
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ez
	if ez != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aC:
	if ex != 0 {
		goto N
	}
	kC = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[45])))
	kD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eB = *(*int32)(unsafe.Add(a, uint32(kD)+72))
	if eB == 0 {
		goto ch
	}
	kE = m.T0[eB].(func(*base.Module, int32, int32) int32)(m, c, eA)
	a = m.M
	t = kE
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = t
	cj = 1172
	if t == 0 {
		l = e
		n = d
		o = cj
		p = aR
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eC {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eC + 1
cj:
	kG = m.G1
	eD = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[46])))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if eE == 0 {
		goto ck
	}
	kI = m.T0[eE].(func(*base.Module, int32, int32) int32)(m, c, eD)
	a = m.M
	aC = kI
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aC
	if aC != 0 {
		goto cm
	}
	Z = t
	aa = b
	ab = e
	ac = 0
	ad = d
	ae = cj
	af = aR
	goto n
aD:
	kx = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = kx
	ky = m.G1
	kz = m.G10
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = m.Env.PyErr_Format(m, kA, ky+82676, b+16)
	a = m.M
	aG = i
	f = e
	g = d
	T = 1155
	goto D
s:
	kf = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[47])))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if ef == 0 {
		goto cn
	}
	kh = m.T0[ef].(func(*base.Module, int32, int32) int32)(m, c, ee)
	a = m.M
	aA = kh
co:
	if aA != 0 {
		goto cp
	}
	u = e
	v = d
	w = 1156
	x = W
	goto b
ca:
	ka = m.Env.PyObject_GetAttr(m, c, dY)
	a = m.M
	i = ka
	goto cb
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d0 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = d0 + 1
cq:
	d1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(d1)+56))
	if ci == 0 {
		goto aD
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if kb == 0 {
		goto aD
	}
	d2 = 1155
	d3 = m.G5
	a5 = m.Env.PySlice_New(m, d, d3, d3)
	a = m.M
	if a5 == 0 {
		aG = i
		f = e
		g = d
		T = d2
		goto D
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	a6 = m.T0[kc].(func(*base.Module, int32, int32) int32)(m, e, a5)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < d4 {
		goto aE
	}
	d5 = d4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = d5
	if d5 != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aE:
	if a6 == 0 {
		aG = i
		f = e
		g = d
		T = d2
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a6
	kd = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	bp = m.Env.PyObject_VectorcallMethod(m, ke, b+88, int32(-2147483646), int32(0))
	a = m.M
	d6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < d6 {
		goto aF
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = d7
	if d7 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < d8 {
		goto aG
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = d9
	if d9 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ea = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ea {
		goto aH
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eb
	if eb != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aH:
	if bp == 0 {
		u = e
		v = d
		w = 1155
		x = 0
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ec {
		goto s
	}
	ed = ec + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ed
	if ed != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
	goto s
cn:
	ki = m.Env.PyObject_GetAttr(m, c, ee)
	a = m.M
	aA = ki
	goto co
cp:
	aB = Fn11320(m, aA, d)
	a = m.M
	if aB == 0 {
		bw = aA
		bx = 1156
		goto az
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eg {
		goto aI
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = eh
	if eh != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aI:
	kj = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[47])))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(kk)+76))
	if ej == 0 {
		goto cr
	}
	kl = m.T0[ej].(func(*base.Module, int32, int32, int32) int32)(m, c, ei, aB)
	a = m.M
	ek = kl
cs:
	if 0 <= ek {
		goto ct
	}
	u = e
	v = d
	w = 1156
	x = aB
	goto b
cr:
	km = m.Env.PyObject_SetAttr(m, c, ei, aB)
	a = m.M
	ek = km
	goto cs
ct:
	el = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < el {
		goto aJ
	}
	em = el + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = em
	if em != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aJ:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < en {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = en + 1
cu:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aR
	kn = m.G1
	ko = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bq = m.Env.PyObject_VectorcallMethod(m, ko, b+88, int32(-2147483647), aR)
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eo {
		goto aK
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ep
	if ep != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	if bq == 0 {
		l = e
		n = d
		o = 1170
		p = aR
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < eq {
		goto aL
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = er
	if er != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aL:
	kp = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[41])))
	kq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	et = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if et == 0 {
		goto cv
	}
	kr = m.T0[et].(func(*base.Module, int32, int32) int32)(m, c, es)
	a = m.M
	J = kr
cw:
	eu = 1171
	if J == 0 {
		l = e
		n = d
		o = eu
		p = aR
		goto a
	}
	kt = m.G31
	if J == kt {
		goto aM
	}
	ku = m.G30
	if J == ku {
		goto aM
	}
	kv = m.G5
	if J != kv {
		goto cx
	}
aM:
	kw = m.G31
	ex = base.B2i32(J == kw)
	goto aB
cv:
	ks = m.Env.PyObject_GetAttr(m, c, es)
	a = m.M
	J = ks
	goto cw
cx:
	ev = 0
	ew = m.Env.PyObject_IsTrue(m, J)
	a = m.M
	if ev <= ew {
		ex = ew
		goto aB
	}
	aX = e
	aY = ev
	aZ = d
	a0 = eu
	a1 = J
	goto m
f:
	aX = e
	aY = aj
	aZ = d
	a0 = ak
	a1 = 0
	goto m
N:
	if q == 0 {
		goto O
	}
	fX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < fX {
		goto O
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fY
	if fY != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
O:
	if ah == 0 {
		goto P
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fZ {
		goto P
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = f0
	if f0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
P:
	if r == 0 {
		a2 = e
		a3 = d
		goto o
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < f1 {
		a2 = e
		a3 = d
		goto o
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = f2
	if f2 != 0 {
		a2 = e
		a3 = d
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	a2 = e
	a3 = d
	goto o
ch:
	kF = m.Env.PyObject_GetAttr(m, c, eA)
	a = m.M
	t = kF
	goto ci
ck:
	kJ = m.Env.PyObject_GetAttr(m, c, eD)
	a = m.M
	aC = kJ
	goto cl
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aC
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	br = m.Env.PyObject_VectorcallMethod(m, kL, b+88, int32(-2147483646), int32(0))
	a = m.M
	eF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eF {
		goto aN
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eG
	if eG != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aN:
	eH = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < eH {
		goto aO
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = eI
	if eI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aO:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	eJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eJ {
		goto aP
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eK
	if eK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aP:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = eL
	if br == eL {
		aj = X
		ak = cj
		goto f
	}
	eM = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < eM {
		goto aQ
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = eN
	if eN != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aQ:
	kM = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[51])))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if eP == 0 {
		goto cy
	}
	kO = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, c, eO)
	a = m.M
	aS = kO
cz:
	if aS != 0 {
		goto cA
	}
	aX = e
	aY = X
	aZ = d
	a0 = 1173
	a1 = 0
	goto m
cy:
	kP = m.Env.PyObject_GetAttr(m, c, eO)
	a = m.M
	aS = kP
	goto cz
cA:
	eQ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eQ {
		goto aR
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = eR
	if eR != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aR:
	kQ = m.G5
	if aS == kQ {
		goto Q
	}
	kR = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[51])))
	kS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(kS)+72))
	if eT == 0 {
		goto cB
	}
	kT = m.T0[eT].(func(*base.Module, int32, int32) int32)(m, c, eS)
	a = m.M
	C = kT
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	eU = 1174
	if C == 0 {
		aj = X
		ak = eU
		goto f
	}
	eV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eV {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = eV + 1
cD:
	kV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kV
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	bs = m.Env.PyObject_VectorcallMethod(m, kX, b+88, int32(-2147483646), int32(0))
	a = m.M
	eW = *(*int32)(unsafe.Add(a, uint32(C)))
	if eW < 1073741824 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
R:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cl
	if bs == cl {
		l = e
		n = d
		o = eU
		p = cl
		goto a
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e0 {
		goto Q
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = e1
	if e1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
Q:
	kY = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[53])))
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(kZ)+72))
	if e3 == 0 {
		goto cF
	}
	k0 = m.T0[e3].(func(*base.Module, int32, int32) int32)(m, c, e2)
	a = m.M
	K = k0
cG:
	bt = 1176
	if K == 0 {
		aj = X
		ak = bt
		goto f
	}
	k2 = m.G31
	if K == k2 {
		goto aS
	}
	k3 = m.G30
	if K == k3 {
		goto aS
	}
	k4 = m.G5
	if K != k4 {
		goto cH
	}
aS:
	k5 = m.G31
	e6 = base.B2i32(K == k5)
cI:
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e7 {
		goto aT
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e8
	if e8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aT:
	if e6 == 0 {
		goto aU
	}
	k6 = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[38])))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fa = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if fa == 0 {
		goto cJ
	}
	k8 = m.T0[fa].(func(*base.Module, int32, int32) int32)(m, c, e9)
	a = m.M
	L = k8
cK:
	if L == 0 {
		aj = X
		ak = bt
		goto f
	}
	la = m.G31
	if L == la {
		goto aV
	}
	lb = m.G30
	if L == lb {
		goto aV
	}
	lc = m.G5
	if L != lc {
		goto cL
	}
aV:
	ld = m.G31
	fd = base.B2i32(L == ld)
cM:
	fe = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fe {
		goto aW
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ff
	if ff != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aW:
	if fd != 0 {
		goto aU
	}
	le = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[38])))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if fh == 0 {
		goto cN
	}
	lg = m.T0[fh].(func(*base.Module, int32, int32) int32)(m, c, fg)
	a = m.M
	aD = lg
cO:
	cm = 1177
	if aD == 0 {
		aj = X
		ak = cm
		goto f
	}
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[54])))
	aE = Fn11215(m, aD, lj, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aE
	if aE == 0 {
		aX = e
		aY = X
		aZ = d
		a0 = cm
		a1 = aD
		goto m
	}
	fi = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fi {
		goto aX
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = fj
	if fj != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aX:
	lk = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[38])))
	ll = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(ll)+76))
	if fl == 0 {
		goto cP
	}
	lm = m.T0[fl].(func(*base.Module, int32, int32, int32) int32)(m, c, fk, aE)
	a = m.M
	fm = lm
cQ:
	fn = 0
	if fm < fn {
		l = e
		n = d
		o = cm
		p = fn
		goto a
	}
	fo = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fo {
		goto aY
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = fp
	if fp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aY:
	fq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fq {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fq + 1
cR:
	lo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lo
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	fr = 0
	a7 = m.Env.PyObject_VectorcallMethod(m, lq, b+88, int32(-2147483646), fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a7
	fs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fs {
		goto aZ
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ft
	if ft != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	if a7 != 0 {
		goto cS
	}
	l = e
	n = d
	o = 1178
	p = fr
	goto a
cB:
	kU = m.Env.PyObject_GetAttr(m, c, eS)
	a = m.M
	C = kU
	goto cC
cE:
	ck = eW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ck
	if ck == 0 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eY = ck
cU:
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = eZ
	if eZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto R
cT:
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	eX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < eX {
		goto R
	}
	eY = eX
	goto cU
cF:
	k1 = m.Env.PyObject_GetAttr(m, c, e2)
	a = m.M
	K = k1
	goto cG
cH:
	e4 = 0
	e5 = m.Env.PyObject_IsTrue(m, K)
	a = m.M
	if e4 <= e5 {
		e6 = e5
		goto cI
	}
	Z = e4
	aa = b
	ab = e
	ac = 0
	ad = d
	ae = bt
	af = K
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	goto N
a0:
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	goto p
aU:
	lr = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[56])))
	ls = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(ls)+72))
	if fx == 0 {
		goto cV
	}
	lt = m.T0[fx].(func(*base.Module, int32, int32) int32)(m, c, fw)
	a = m.M
	N = lt
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	fy = 1179
	if N == 0 {
		aj = X
		ak = fy
		goto f
	}
	lv = m.G31
	if N == lv {
		goto a1
	}
	lw = m.G30
	if N == lw {
		goto a1
	}
	lx = m.G5
	if N != lx {
		goto cX
	}
a1:
	ly = m.G31
	fB = base.B2i32(N == ly)
cY:
	fC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fC {
		goto a2
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fD
	if fD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a2:
	fE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fE
	if fB == fE {
		goto N
	}
	lz = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[43])))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(lA)+72))
	if fG == 0 {
		goto cZ
	}
	lB = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, c, fF)
	a = m.M
	s = lB
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	bu = 1180
	bv = 0
	if s == bv {
		aj = bv
		ak = bu
		goto f
	}
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fH + 1
c1:
	lD = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[57])))
	ai = Fn11036(m, lE)
	a = m.M
	if ai == 0 {
		aX = e
		aY = bv
		aZ = d
		a0 = bu
		a1 = s
		goto m
	}
	lF = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[58])))
	lG = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fJ = *(*int32)(unsafe.Add(a, uint32(lG)+72))
	if fJ == 0 {
		goto c2
	}
	lH = m.T0[fJ].(func(*base.Module, int32, int32) int32)(m, ai, fI)
	a = m.M
	aF = lH
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	if aF == 0 {
		Z = ai
		aa = b
		ab = e
		ac = bv
		ad = d
		ae = bu
		af = s
		goto n
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fK {
		goto a3
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fL
	if fL != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aF
	lJ = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	a8 = m.Env.PyObject_VectorcallMethod(m, lK, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a8
	fM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fM {
		goto a4
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fN
	if fN != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a4:
	fO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < fO {
		goto a5
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = fP
	if fP != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a5:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fR {
		goto a6
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fS
	if fS != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a6:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fT
	if a8 == fT {
		aj = fQ
		ak = bu
		goto f
	}
	fU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fU {
		goto p
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = fV
	if fV != 0 {
		goto p
	}
	fW = a8
	goto a0
cJ:
	k9 = m.Env.PyObject_GetAttr(m, c, e9)
	a = m.M
	L = k9
	goto cK
cL:
	fb = 0
	fc = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if fb <= fc {
		fd = fc
		goto cM
	}
	Z = fb
	aa = b
	ab = e
	ac = 0
	ad = d
	ae = bt
	af = L
	goto n
cN:
	lh = m.Env.PyObject_GetAttr(m, c, fg)
	a = m.M
	aD = lh
	goto cO
cP:
	ln = m.Env.PyObject_SetAttr(m, c, fk, aE)
	a = m.M
	fm = ln
	goto cQ
cS:
	fu = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < fu {
		goto p
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fv
	if fv == 0 {
		fW = a7
		goto a0
	}
	goto p
cV:
	lu = m.Env.PyObject_GetAttr(m, c, fw)
	a = m.M
	N = lu
	goto cW
cX:
	fz = 0
	fA = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if fA < fz {
		l = e
		n = d
		o = fy
		p = fz
		goto a
	}
	fB = fA
	goto cY
cZ:
	lC = m.Env.PyObject_GetAttr(m, c, fF)
	a = m.M
	s = lC
	goto c0
c2:
	lI = m.Env.PyObject_GetAttr(m, ai, fI)
	a = m.M
	aF = lI
	goto c3
bM:
	lL = *(*int32)(unsafe.Add(a, uint32(gd)+4))
	j = lL
	goto bN
bT:
	gQ = *(*int32)(unsafe.Add(a, uint32(S)+88))
	if gQ != 0 {
		goto c4
	}
	k = 0
c5:
	mf = m.G75
	aI = *(*int32)(unsafe.Add(a, uint32(mf)))
	mg = m.G76
	if k == aI {
		goto S
	}
	P = *(*int32)(unsafe.Add(a, uint32(mg)))
	if k == P {
		goto S
	}
	mh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+84))
	if -1 < mi {
		goto a7
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if mj&64 == 0 {
		goto a7
	}
	if aI == 0 {
		goto c6
	}
	ba = 1
	if k == aI {
		E = ba
		goto d
	}
	if k == P {
		E = ba
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cD != 0 {
		goto c7
	}
	cE = k
c8:
	if cE == 0 {
		goto c9
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cE)+128))
	if gR != aI {
		cE = gR
		goto c8
	}
	E = ba
d:
	bD = E
T:
	g0 = bD
da:
	if g0 == 0 {
		goto db
	}
S:
	g1 = m.G1
	Fn11032(m, g1+86449, T, g1+933)
	a = m.M
	Fn11033(m, S, b+116, b+120, b+124)
	a = m.M
	g2 = m.Env.PyThreadState_Get(m)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bF == 0 {
		goto a8
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	if mp == aT {
		goto a8
	}
	mq = m.Env.PyException_SetTraceback(m, bF, aT)
	a = m.M
a8:
	bG = *(*int32)(unsafe.Add(a, uint32(g2)+88))
	*(*int32)(unsafe.Add(a, uint32(g2)+88)) = bF
	if bG == 0 {
		goto U
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < g3 {
		goto U
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = g4
	if g4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
U:
	if bE == 0 {
		goto V
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < g5 {
		goto V
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = g6
	if g6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
V:
	if aT == 0 {
		goto W
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < g7 {
		goto W
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = g8
	if g8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
W:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bH
	l = f
	n = g
	o = 1161
	p = bH
	goto a
aw:
	lU = m.Env.PyErr_GivenExceptionMatches(m, j, aH)
	a = m.M
	if lU != 0 {
		goto G
	}
	lV = m.Env.PyErr_GivenExceptionMatches(m, j, O)
	a = m.M
	gn = lV
	goto bS
bO:
	gi = 1
	if j == O {
		D = gi
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if ct == 0 {
		goto dc
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if 1 <= gj {
		goto dd
	}
	bA = 0
	goto H
bR:
	lR = m.G14
	if aH == lR {
		D = a9
		goto c
	}
	cs = j
de:
	if cs == 0 {
		goto df
	}
	gh = *(*int32)(unsafe.Add(a, uint32(cs)+128))
	if gh != O {
		cs = gh
		goto de
	}
	D = a9
	goto c
bP:
	gf = *(*int32)(unsafe.Add(a, uint32(cn)+8))
	if !(1 <= gf) {
		bA = 0
		goto H
	}
	cp = cn + 16
	cq = gf + -1
dg:
	gg = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = base.B2i32(gg == aH) | base.B2i32(gg == O)
	if cr != 0 {
		D = cr
		goto c
	}
	if cq != 0 {
		cp = cp + 4
		cq = cq + -1
		goto dg
	}
	D = cr
	goto c
df:
	lS = m.G14
	bA = base.B2i32(O == lS)
	goto H
dc:
	cw = j
dh:
	if cw == 0 {
		goto di
	}
	gm = *(*int32)(unsafe.Add(a, uint32(cw)+128))
	if gm != O {
		cw = gm
		goto dh
	}
	D = gi
	goto c
dd:
	cu = ct + 16
	cv = gj + -1
dj:
	gk = *(*int32)(unsafe.Add(a, uint32(cu)))
	gl = base.B2i32(gk == O)
	if gk == O {
		D = gl
		goto c
	}
	if cv != 0 {
		cu = cu + 4
		cv = cv + -1
		goto dj
	}
	D = gl
	goto c
di:
	lT = m.G14
	D = base.B2i32(O == lT)
	goto c
bU:
	lY = m.Env.PyObject_GetAttr(m, c, gp)
	a = m.M
	y = lY
	goto bV
bW:
	gr = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gr {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = gr + 1
dk:
	if f == 0 {
		gs = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = gs + 41827
		lZ = m.G27
		l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
		l5 = m.Env.PyErr_Format(m, l4, gs+11197, b)
		a = m.M
		gt = 0
		Z = y
		aa = b
		ab = gt
		ac = y
		ad = g
		ae = cy
		af = gt
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	l6 = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	gu = 0
	bB = m.Env.PyObject_VectorcallMethod(m, l7, b+88, int32(-2147483646), gu)
	a = m.M
	gv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gv {
		goto X
	}
	cz = gv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cz
	if cz != 0 {
		gx = cz
		goto dl
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	gw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gw {
		goto X
	}
	gx = gw
dl:
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gy
	if gy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
X:
	if bB == 0 {
		l = f
		n = g
		o = cy
		p = gu
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < gz {
		goto a9
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = gA
	if gA != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a9:
	l8 = m.G5
	gB = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < gB {
		goto dm
	}
	l9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(l9))) = gB + 1
dm:
	cA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	gC = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < gC {
		goto ba
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = gD
	if gD != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cB = *(*int32)(unsafe.Add(a, uint32(b)+120))
	gE = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < gE {
		goto bb
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = gF
	if gF != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	gG = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < gG {
		goto bc
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = gH
	if gH != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
bc:
	gI = *(*int32)(unsafe.Add(a, uint32(S)+92))
	bC = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = ah
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gJ
	if bC == gJ {
		goto Y
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gK {
		goto Y
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = gL
	if gL != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
Y:
	if q == 0 {
		goto Z
	}
	gM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gM {
		goto Z
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gN
	if gN != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	ma = m.G5
	if r == 0 {
		aK = ma
		aL = b
		aM = f
		aN = g
		goto j
	}
	gO = *(*int32)(unsafe.Add(a, uint32(r)))
	mb = m.G5
	if 1073741823 < gO {
		aK = mb
		aL = b
		aM = f
		aN = g
		goto j
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gP
	mc = m.G5
	if gP != 0 {
		aK = mc
		aL = b
		aM = f
		aN = g
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	md = m.G5
	aK = md
	aL = b
	aM = f
	aN = g
	goto j
c4:
	me = *(*int32)(unsafe.Add(a, uint32(gQ)+4))
	k = me
	goto c5
db:
	g9 = *(*int32)(unsafe.Add(a, uint32(S)+88))
	mr = m.G70
	bb = 0
	if g9 == bb {
		l = f
		n = g
		o = T
		p = bb
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	al = *(*int32)(unsafe.Add(a, uint32(mr)))
	if aJ == al {
		goto aa
	}
	ms = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ha = *(*int32)(unsafe.Add(a, uint32(ms)+84))
	if ha&67108864 == 0 {
		goto dn
	}
	mt = Fn11051(m, aJ, al)
	a = m.M
	cQ = mt
bd:
	if cQ == 0 {
		l = f
		n = g
		o = T
		p = bb
		goto a
	}
aa:
	hf = m.G1
	Fn11032(m, hf+86449, T, hf+933)
	a = m.M
	Fn11033(m, S, b+124, b+120, b+116)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	hg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hg {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hg + 1
do:
	mB = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[45])))
	mC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(mC)+72))
	if hi == 0 {
		goto dp
	}
	mD = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, c, hh)
	a = m.M
	F = mD
dq:
	cR = 1163
	if F != 0 {
		goto dr
	}
	h = 0
	U = cR
e:
	bc = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	if h == bN {
		goto t
	}
	ia = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ia {
		goto t
	}
	cW = ia + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		ic = cW
		goto ds
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ib = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ib {
		goto t
	}
	ic = ib
ds:
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = id
	if id != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ie = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(ie)))
	cX = 0
	*(*int32)(unsafe.Add(a, uint32(ie))) = cX
	if Y == cX {
		goto dt
	}
	m9 = m.G5
	if Y != m9 {
		goto du
	}
dt:
	if Y == 0 {
		goto ab
	}
	ig = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ig {
		goto ab
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ih
	if ih != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ab:
	ik = 0
	be = ik
	bf = ik
	il = cX
dv:
	Fn11033(m, bc, b+112, b+108, b+104)
	a = m.M
	im = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < im {
		goto be
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = in
	if in != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
be:
	io = *(*int32)(unsafe.Add(a, uint32(bc)+92))
	bO = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(io))) = il
	if bO == 0 {
		goto ac
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ip {
		goto ac
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = iq
	if iq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ac:
	if bf == 0 {
		goto ad
	}
	ir = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < ir {
		goto ad
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = is
	if is != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
ad:
	if be == 0 {
		goto ae
	}
	it = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < it {
		goto ae
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = iu
	if iu != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bQ == 0 {
		goto bf
	}
	na = *(*int32)(unsafe.Add(a, uint32(bQ)+20))
	if na == aW {
		goto bf
	}
	nb = m.Env.PyException_SetTraceback(m, bQ, aW)
	a = m.M
bf:
	bR = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	*(*int32)(unsafe.Add(a, uint32(bc)+88)) = bQ
	if bR == 0 {
		goto af
	}
	iv = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < iv {
		goto af
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = iw
	if iw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
af:
	if bP == 0 {
		goto ag
	}
	ix = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ix {
		goto ag
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = iy
	if iy != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ag:
	if aW == 0 {
		goto ah
	}
	iz = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iz {
		goto ah
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iA
	if iA != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ah:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	l = f
	n = g
	o = U
	p = bS
	goto a
a7:
	mn = m.Env.PyErr_GivenExceptionMatches(m, k, aI)
	a = m.M
	if mn != 0 {
		goto S
	}
	mo = m.Env.PyErr_GivenExceptionMatches(m, k, P)
	a = m.M
	g0 = mo
	goto da
c6:
	gV = 1
	if k == P {
		E = gV
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if cJ == 0 {
		goto dw
	}
	gW = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if 1 <= gW {
		goto dx
	}
	bD = 0
	goto T
c9:
	mk = m.G14
	if aI == mk {
		E = ba
		goto d
	}
	cI = k
dy:
	if cI == 0 {
		goto dz
	}
	gU = *(*int32)(unsafe.Add(a, uint32(cI)+128))
	if gU != P {
		cI = gU
		goto dy
	}
	E = ba
	goto d
c7:
	gS = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if !(1 <= gS) {
		bD = 0
		goto T
	}
	cF = cD + 16
	cG = gS + -1
dA:
	gT = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = base.B2i32(gT == aI) | base.B2i32(gT == P)
	if cH != 0 {
		E = cH
		goto d
	}
	if cG != 0 {
		cF = cF + 4
		cG = cG + -1
		goto dA
	}
	E = cH
	goto d
dz:
	ml = m.G14
	bD = base.B2i32(P == ml)
	goto T
dw:
	cM = k
dB:
	if cM == 0 {
		goto dC
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cM)+128))
	if gZ != P {
		cM = gZ
		goto dB
	}
	E = gV
	goto d
dx:
	cK = cJ + 16
	cL = gW + -1
dD:
	gX = *(*int32)(unsafe.Add(a, uint32(cK)))
	gY = base.B2i32(gX == P)
	if gX == P {
		E = gY
		goto d
	}
	if cL != 0 {
		cK = cK + 4
		cL = cL + -1
		goto dD
	}
	E = gY
	goto d
dC:
	mm = m.G14
	E = base.B2i32(P == mm)
	goto d
dn:
	mu = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+84))
	if -1 < mv {
		goto u
	}
	if -1 < ha {
		goto u
	}
	mw = *(*int32)(unsafe.Add(a, uint32(aJ)+84))
	if mw&1073741824 == 0 {
		goto u
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(al)+87)))
	if mx&64 == 0 {
		goto u
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aJ)+172))
	if cN == 0 {
		goto dE
	}
	hb = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	if hb < 1 {
		l = f
		n = g
		o = T
		p = bb
		goto a
	}
	cO = cN + 16
	hc = hb
dF:
	my = *(*int32)(unsafe.Add(a, uint32(cO)))
	if my == al {
		goto aa
	}
	hd = hc + -1
	if hd == 0 {
		l = f
		n = g
		o = T
		p = bb
		goto a
	}
	cO = cO + 4
	hc = hd
	goto dF
u:
	mA = m.Env.PyErr_GivenExceptionMatches(m, aJ, al)
	a = m.M
	cQ = mA
	goto bd
dE:
	cP = aJ
dG:
	if cP == 0 {
		goto dH
	}
	he = *(*int32)(unsafe.Add(a, uint32(cP)+128))
	if he != al {
		cP = he
		goto dG
	}
	goto aa
dH:
	mz = m.G14
	cQ = base.B2i32(al == mz)
	goto bd
dp:
	mE = m.Env.PyObject_GetAttr(m, c, hh)
	a = m.M
	F = mE
	goto dq
dr:
	hj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hj {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = hj + 1
dI:
	mF = m.G1
	hk = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[46])))
	mG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(mG)+72))
	if hl == 0 {
		goto dJ
	}
	mH = m.T0[hl].(func(*base.Module, int32, int32) int32)(m, c, hk)
	a = m.M
	aU = mH
dK:
	if aU == 0 {
		h = F
		U = cR
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	mJ = m.G1
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	bI = m.Env.PyObject_VectorcallMethod(m, mK, b+88, int32(-2147483646), int32(0))
	a = m.M
	hm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hm {
		goto bg
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hn
	if hn != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bg:
	ho = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ho {
		goto bh
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hp
	if hp != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
bh:
	hq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hq {
		goto bi
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hr
	if hr != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bi:
	cS = 0
	if bI == cS {
		h = cS
		U = cR
		goto e
	}
	hs = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < hs {
		goto bj
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ht
	if ht != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bj:
	mL = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[41])))
	mM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(mM)+72))
	if hv == 0 {
		goto dL
	}
	mN = m.T0[hv].(func(*base.Module, int32, int32) int32)(m, c, hu)
	a = m.M
	Q = mN
dM:
	hw = 1164
	if Q == 0 {
		h = cS
		U = hw
		goto e
	}
	hx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hx {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = hx + 1
dN:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	mP = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	bJ = m.Env.PyObject_VectorcallMethod(m, mQ, b+88, int32(-2147483647), cT)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hy {
		goto ai
	}
	cU = hy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cU
	if cU != 0 {
		hA = cU
		goto dO
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	hz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hz {
		goto ai
	}
	hA = hz
dO:
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hB
	if hB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	if bJ == 0 {
		h = cT
		U = hw
		goto e
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hC {
		goto bk
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hD
	if hD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bk:
	hE = m.G1
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[61])))
	hG = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[47])))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(mR)+76))
	if hH == 0 {
		goto dP
	}
	mS = m.T0[hH].(func(*base.Module, int32, int32, int32) int32)(m, c, hG, hF)
	a = m.M
	hI = mS
dQ:
	hJ = 0
	if hJ <= hI {
		goto dR
	}
	h = hJ
	U = 1165
	goto e
dJ:
	mI = m.Env.PyObject_GetAttr(m, c, hk)
	a = m.M
	aU = mI
	goto dK
dL:
	mO = m.Env.PyObject_GetAttr(m, c, hu)
	a = m.M
	Q = mO
	goto dM
dP:
	mT = m.Env.PyObject_SetAttr(m, c, hG, hF)
	a = m.M
	hI = mT
	goto dQ
dR:
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hK {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hK + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	hL = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	bK = 0
	bL = m.Env.PyObject_VectorcallMethod(m, mV, b+88, int32(-2147483645), bK)
	a = m.M
	hM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hM {
		goto bl
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hN
	if hN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bl:
	if bL == 0 {
		h = bK
		U = 1166
		goto e
	}
	hO = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < hO {
		goto bm
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = hP
	if hP != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bm:
	mW = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[51])))
	mX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hR = *(*int32)(unsafe.Add(a, uint32(mX)+72))
	if hR == 0 {
		goto dT
	}
	mY = m.T0[hR].(func(*base.Module, int32, int32) int32)(m, c, hQ)
	a = m.M
	aV = mY
dU:
	if aV != 0 {
		goto dV
	}
	h = bK
	U = 1167
	goto e
dT:
	mZ = m.Env.PyObject_GetAttr(m, c, hQ)
	a = m.M
	aV = mZ
	goto dU
dV:
	hS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < hS {
		goto bn
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hT
	if hT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bn:
	m0 = m.G5
	if aV == m0 {
		goto aj
	}
	m1 = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[51])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if hV == 0 {
		goto dW
	}
	m3 = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, c, hU)
	a = m.M
	R = m3
dX:
	hW = 1168
	if R == 0 {
		h = bK
		U = hW
		goto e
	}
	hX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hX {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = hX + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	hY = 0
	bM = m.Env.PyObject_VectorcallMethod(m, m6, b+88, int32(-2147483646), hY)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < hZ {
		goto ak
	}
	cV = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cV
	if cV != 0 {
		h1 = cV
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	h0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < h0 {
		goto ak
	}
	h1 = h0
dZ:
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = h2
	if h2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ak:
	if bM == 0 {
		h = hY
		U = hW
		goto e
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < h3 {
		goto aj
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = h4
	if h4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
aj:
	h5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h5 {
		goto bo
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h6
	if h6 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bo:
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn11010(m, m7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < h7 {
		goto bp
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = h8
	if h8 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bp:
	h9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h9
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn11010(m, m8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h9
	Fn11034(m, S, q, ah, r)
	a = m.M
	a2 = f
	a3 = g
	goto o
dW:
	m4 = m.Env.PyObject_GetAttr(m, c, hU)
	a = m.M
	R = m4
	goto dX
du:
	cY = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ii = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ii {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = ii + 1
d0:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	if bd != 0 {
		goto d1
	}
	cZ = 0
bq:
	be = cZ
	bf = cY
	il = Y
	goto dv
d1:
	ij = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ij {
		cZ = bd
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = ij + 1
	cZ = bd
	goto bq
}
func Fn11343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dp, jD, b, jE, cb, cc, dq, jF, jG, ah, bw, jH, jI, jJ, bx, dr int32
	var c, C, D, E, jK, ds, jL, dt, jM, jN, F, du, cd, jO, jP, jQ int32
	var jR, dv, dw, dx, dy, dz, jS, dA, jT, dB, jU, jV, u, R, dC, dD int32
	var jW, jX, h, dE, ce, dF, dG, dH, P, dI, jY, jZ, dJ, dK, a4, dL int32
	var j0, dM, cf, dN, dO, a5, j1, j2, j3, j4, cg, dP, dQ, j5, j6, j7 int32
	var a6, dR, ch, dS, dT, dU, ci, a7, a8, dV, v, dW, dX, cj, j8, ck int32
	var au, a9, dY, dZ, d0, cl, j9, d1, d2, ka, kb, kc, d3, kd, ke, d4 int32
	var d5, d6, d7, d8, d9, ea, eb, ec, ed, ba, d, e, ee, ef, eg, eh int32
	var ei, ej, kf, ek, kg, el, kh, ki, ai, av, em, aw, kj, en, kk, eo int32
	var kl, km, aj, ax, ep, eq, er, es, ak, et, eu, ev, ew, ex, kn, ey int32
	var ko, ez, kp, kq, eA, eB, eC, eD, w, kr, cm, al, ks, eE, cn, eF int32
	var co, eG, kt, W, f, g, ku, eH, kv, eI, kw, kx, G, eJ, ky, kz int32
	var eK, kA, kB, kC, n, eL, eM, kD, kE, kF, kG, eN, eO, eP, eQ, kH int32
	var by, kI, bz, kJ, kK, H, eR, eS, kL, kM, bb, eT, cp, eU, eV, eW int32
	var eX, eY, eZ, kN, kO, I, e0, e1, kP, kQ, bc, e2, cq, e3, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi, fj, cr, fk int32
	var fl, bd, fm, x, cs, fn, kR, j, kS, am, kT, J, kU, kV, kW, be int32
	var ct, cu, fo, fp, cv, cw, fq, cx, kX, cy, fr, kY, fs, cz, ft, cA int32
	var cB, fu, fv, cC, fw, kZ, y, bA, k0, k1, fx, cD, fy, k2, fz, k3 int32
	var k4, s, cE, cF, fA, an, fB, fC, k5, k6, bB, fD, fE, fF, fG, fH int32
	var fI, ay, fJ, fK, k7, fL, k8, fM, k9, la, Q, az, fN, ao, lb, fO int32
	var lc, fP, ld, le, ap, aA, fQ, fR, fS, fT, aq, fU, fV, fW, fX, lf int32
	var fY, lg, fZ, lh, li, f0, f1, f2, f3, cG, f4, f5, cH, f6, f7, f8 int32
	var bC, f9, ga, gb, bD, gc, gd, ge, gf, gg, gh, gi, k, l, gj, bE int32
	var lj, lk, bf, gk, gl, bF, ll, cI, ar, X, lm, gm, ln, lo, lp, lq int32
	var lr, cJ, gn, cK, gp, ls, gq, cL, gr, lt, lu, cM, lv, cN, gs, lw int32
	var i, lx, as, ly, K, lz, lA, lB, bg, cO, cP, gt, gu, cQ, cR, gv int32
	var cS, lC, cT, gw, lD, gx, cU, gy, cV, cW, gz, gA, cX, gB, lE, z int32
	var bG, lF, lG, gC, gD, gE, aB, bH, bI, lH, lI, bJ, gF, gG, gH, gI int32
	var bK, bL, bM, bN, gJ, gK, gL, lJ, bh, at, Y, lK, gM, lL, lM, lN int32
	var lO, lP, cY, gN, cZ, gO, lQ, gP, c0, gQ, lR, lS, c1, gR, A, gS int32
	var gT, gU, lT, lU, bO, gV, gW, gX, gY, lV, gZ, lW, c2, g0, g1, g2 int32
	var g3, c3, g4, g5, g6, g7, g8, bi, g9, S, c4, lX, ha, hb, c5, hc int32
	var bj, hd, c6, he, hf, lY, hg, lZ, hh, l4, l5, L, hi, l6, l7, l8 int32
	var l9, hj, hk, hl, hm, hn, ma, ho, mb, hp, mc, md, t, c7, c8, hq int32
	var me, hr, mf, hs, mg, mh, aC, mi, mj, bk, ht, hu, hv, hw, hx, hy int32
	var bP, hz, hA, mk, hB, ml, hC, mm, mn, N, hD, mo, mp, mq, mr, hE int32
	var hF, hG, hH, hI, hJ, hK, ms, mt, mu, hL, bl, hM, hN, hO, hP, hQ int32
	var hR, hS, hT, aD, c9, aE, hU, hV, hW, bQ, hX, hY, hZ, h0, h1, h2 int32
	var aF, bR, bS, mv, mw, bT, h3, h4, h5, h6, h7, h8, da, h9, B, ia int32
	var mx, ib, my, ic, mz, mA, O, id, mB, mC, bU, ie, db, ig, ih, ii int32
	var ij, ik, mD, il, mE, dc, im, in, io, ip, dd, iq, ir, is, bm, it int32
	var T, de, mF, iu, iv, df, iw, bn, ix, dg, iy, iz, iA, iB, bo, iC int32
	var iD, bV, iE, iF, iG, iH, mG, iI, mH, iJ, mI, mJ, aG, aH, aI, iK int32
	var aJ, dh, aK, iL, iM, iN, bW, iO, iP, iQ, iR, iS, iT, aL, bX, bY int32
	var mK, mL, bZ, iU, iV, iW, iX, iY, iZ, di, aM, aN, aO, aP, b0, bp int32
	var bq, i0, i1, dj, dk, i2, b1, b2, b3, b4, Z, aa, ab, ac, ad, ae int32
	var af, ag, i3, b5, i4, i5, i6, i7, i8, i9, ja, o, p, q, r, dl int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, U, V, jb, jc, jd, je, aY, aZ int32
	var dm, dn, do, a0, a1, a2, b6, jf, jg, jh, ji, b7, jj, jk, b8, jl int32
	var jm, jn, jo, jp, jq, jr, js, jt, br, a3, bs, bt, ju, jv, jw, jx int32
	var b9, jy, jz, jA, jB, ca, mM, mN, mO, jC, bu, bv int32
	var mP int64
	_, _, _, _, _, _, _, _ = jJ, j4, j7, kc, lI, mw, mL, mO
	dp = 0
	jD = m.G0
	b = jD - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dp
	jE = m.G1
	mP = *(*int64)(unsafe.Add(a, uint32(jE)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mP
	if l3 == dp {
		goto as
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cb < 0 {
		goto e
	}
	if cb == 0 {
		goto as
	}
	switch l2 {
	case 0:
		goto at
	case 1:
		goto bC
	default:
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ca = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ca + 3754
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ca + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ca + 125401
	mM = m.G10
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = m.Env.PyErr_Format(m, mN, ca+124823, b+48)
	a = m.M
e:
	jC = m.G1
	Fn11032(m, jC+3703, 1324, jC+933)
	a = m.M
	bu = 0
	bv = b
n:
	m.G0 = bv + 160
	return bu
bE:
	if ah == 0 {
		goto e
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < jA {
		goto e
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = jB
	if jB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto e
y:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = C
	D = C
	E = C
o:
	jK = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[41])))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(jL)+72))
	if dt == 0 {
		goto bF
	}
	jM = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, c, ds)
	a = m.M
	F = jM
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = F
	du = 1325
	cd = 0
	if F == cd {
		U = du
		V = cd
		goto d
	}
	jO = m.G31
	if F == jO {
		goto au
	}
	jP = m.G30
	if F == jP {
		goto au
	}
	jQ = m.G5
	if F != jQ {
		goto bH
	}
au:
	jR = m.G31
	dx = base.B2i32(F == jR)
bI:
	dy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dy {
		goto av
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dz
	if dz != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
av:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if dx != 0 {
		goto bJ
	}
	k = E
	l = D
p:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	gj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gj {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gj + 1
bK:
	bE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bE
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bf = m.Env.PyObject_VectorcallMethod(m, lk, b+112, int32(-2147483647), bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bf
	gk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gk {
		goto aw
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gl
	if gl != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	if bf != 0 {
		goto bL
	}
	o = k
	p = 1347
	q = bE
	r = l
a:
	dl = 0
	aQ = dl
	aR = b
	aS = o
	aT = p
	aU = q
	aV = dl
	aW = r
	aX = dl
h:
	aY = aQ
	aZ = aR
	dm = aW
	dn = aS
	do = aT
	a0 = aU
	a1 = aV
	a2 = aX
ax:
	b6 = *(*int32)(unsafe.Add(a, uint32(aZ)+156))
	if b6 == 0 {
		goto z
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jf {
		goto z
	}
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = jg
	if jg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
z:
	if a2 == 0 {
		goto A
	}
	jh = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < jh {
		goto A
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ji
	if ji != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
A:
	b7 = *(*int32)(unsafe.Add(a, uint32(aZ)+152))
	if b7 == 0 {
		goto B
	}
	jj = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jj {
		goto B
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = jk
	if jk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(aZ)+148))
	if b8 == 0 {
		goto C
	}
	jl = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jl {
		goto C
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = jm
	if jm != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
C:
	if a0 == 0 {
		goto D
	}
	jn = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jn {
		goto D
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = jo
	if jo != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
D:
	if a1 == 0 {
		goto E
	}
	jp = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jp {
		goto E
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jq
	if jq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
E:
	if aY == 0 {
		goto F
	}
	jr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < jr {
		goto F
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = js
	if js != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	jt = m.G1
	Fn11032(m, jt+3703, do, jt+933)
	a = m.M
	br = 0
	a3 = aZ
	bs = dm
	bt = dn
bM:
	if bt == 0 {
		goto G
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ju {
		goto G
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jv
	if jv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
G:
	if bs == 0 {
		goto H
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jw {
		goto H
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jx
	if jx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
H:
	b9 = *(*int32)(unsafe.Add(a, uint32(a3)+108))
	if b9 == 0 {
		bu = br
		bv = a3
		goto n
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jy {
		bu = br
		bv = a3
		goto n
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = jz
	if jz != 0 {
		bu = br
		bv = a3
		goto n
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	bu = br
	bv = a3
	goto n
as:
	if l2 != 1 {
		goto bD
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l1)))
	dr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dr {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dr + 1
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bx
	c = bx
	goto y
at:
	jF = m.G1
	jG = Fn11199(m, l3, l1+l2<<2, b+112, b+108, l2, cb, jF+3754)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if jG < 0 {
		goto bE
	}
	if l2 != 0 {
		c = ah
		goto y
	}
	if ah != 0 {
		c = ah
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	bw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bw + 3754
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bw + 125401
	jH = m.G10
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	jJ = m.Env.PyErr_Format(m, jI, bw+124823, b+80)
	a = m.M
	goto e
bC:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	dq = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < dq {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = dq + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cc
	goto at
ay:
	je = 0
	aY = je
	aZ = b
	dm = D
	dn = E
	do = jb
	a0 = jc
	a1 = jd
	a2 = je
	goto ax
d:
	jb = U
	jc = V
	jd = 0
	goto ay
az:
	ja = 0
	aQ = ja
	aR = b
	aS = d
	aT = av
	aU = P
	aV = ja
	aW = e
	aX = aw
	goto h
i:
	i3 = *(*int32)(unsafe.Add(a, uint32(w)+92))
	b5 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = W
	if b5 == 0 {
		goto I
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < i4 {
		goto I
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = i5
	if i5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
I:
	if f == 0 {
		goto J
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i6 {
		goto J
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i7
	if i7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if g == 0 {
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = ae
		aW = af
		aX = ag
		goto h
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < i8 {
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = ae
		aW = af
		aX = ag
		goto h
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = i9
	if i9 != 0 {
		aQ = Z
		aR = aa
		aS = ab
		aT = ac
		aU = ad
		aV = ae
		aW = af
		aX = ag
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aQ = Z
	aR = aa
	aS = ab
	aT = ac
	aU = ad
	aV = ae
	aW = af
	aX = ag
	goto h
q:
	Z = b1
	aa = b
	ab = d
	ac = b2
	ad = b3
	ae = b4
	af = e
	ag = 0
	goto i
K:
	i2 = 0
	b1 = dj
	b2 = dk
	b3 = i2
	b4 = i2
	goto q
aA:
	i1 = 0
	Z = ay
	aa = b
	ab = d
	ac = az
	ad = i1
	ae = i1
	af = e
	ag = Q
	goto i
j:
	i0 = 0
	b1 = i0
	b2 = bp
	b3 = bq
	b4 = i0
	goto q
f:
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = b0
	*(*int32)(unsafe.Add(a, uint32(aP))) = b0
	*(*int32)(unsafe.Add(a, uint32(aM))) = b0
	bp = aO
	bq = b0
	goto j
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dh
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aJ
	Fn11033(m, bm, b+144, b+140, b+136)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iL {
		goto aC
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iM
	if iM != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aC:
	iN = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	bW = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = dh
	if bW == 0 {
		goto L
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < iO {
		goto L
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = iP
	if iP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
L:
	if aK == 0 {
		goto M
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < iQ {
		goto M
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = iR
	if iR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
M:
	if aJ == 0 {
		goto N
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < iS {
		goto N
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iT
	if iT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
N:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bY == 0 {
		goto aD
	}
	mK = *(*int32)(unsafe.Add(a, uint32(bY)+20))
	if mK == aL {
		goto aD
	}
	mL = m.Env.PyException_SetTraceback(m, bY, aL)
	a = m.M
aD:
	bZ = *(*int32)(unsafe.Add(a, uint32(bm)+88))
	*(*int32)(unsafe.Add(a, uint32(bm)+88)) = bY
	if bZ == 0 {
		goto O
	}
	iU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iU {
		goto O
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iV
	if iV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
O:
	if bX == 0 {
		goto P
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < iW {
		goto P
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = iX
	if iX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
P:
	if aL == 0 {
		goto Q
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < iY {
		goto Q
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = iZ
	if iZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
Q:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = di
	aM = b + 124
	aN = b + 128
	aO = 1338
	aP = b + 132
	goto f
r:
	iK = 0
	aJ = iK
	dh = de
	aK = iK
	goto aB
g:
	br = aG
	a3 = b
	bs = aI
	bt = aH
	goto bM
k:
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(bo))) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bV = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = W
	if bV == iC {
		goto R
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iE {
		goto R
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = iF
	if iF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
R:
	if f == 0 {
		goto S
	}
	iG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iG {
		goto S
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iH
	if iH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
S:
	mG = m.G5
	if g == 0 {
		aG = mG
		aH = d
		aI = e
		goto g
	}
	iI = *(*int32)(unsafe.Add(a, uint32(g)))
	mH = m.G5
	if 1073741823 < iI {
		aG = mH
		aH = d
		aI = e
		goto g
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iJ
	mI = m.G5
	if iJ != 0 {
		aG = mI
		aH = d
		aI = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	mJ = m.G5
	aG = mJ
	aH = d
	aI = e
	goto g
aE:
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
	bo = iA
	goto k
s:
	h9 = m.G1
	Fn11032(m, h9+3703, x, h9+933)
	a = m.M
	Fn11033(m, w, b+156, b+152, b+148)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ia = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ia {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ia + 1
bP:
	mx = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[65])))
	my = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(my)+72))
	if ic == 0 {
		goto bQ
	}
	mz = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, c, ib)
	a = m.M
	O = mz
bR:
	if O == 0 {
		goto aF
	}
	id = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < id {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = id + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	bU = m.Env.PyObject_VectorcallMethod(m, mC, b+112, int32(-2147483646), int32(0))
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ie {
		goto T
	}
	db = ie + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = db
	if db != 0 {
		ih = db
		goto bT
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ig {
		goto T
	}
	ih = ig
bT:
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ii
	if ii != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
T:
	if bU == 0 {
		goto aF
	}
	ij = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ij {
		goto aG
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = ik
	if ik != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
aG:
	mD = m.G5
	il = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < il {
		goto bU
	}
	mE = m.G5
	*(*int32)(unsafe.Add(a, uint32(mE))) = il + 1
bU:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	im = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < im {
		goto aH
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = in
	if in != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	io = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < io {
		goto aI
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ip
	if ip != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	iq = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iq {
		goto aJ
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = ir
	if ir != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(B)))
	if is <= 1073741823 {
		goto bV
	}
	bo = b + 124
	goto k
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aD
	Fn11033(m, bi, b+124, b+128, b+132)
	a = m.M
	hU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hU {
		goto aL
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hV
	if hV != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aL:
	hW = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = c9
	if bQ == 0 {
		goto U
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hX {
		goto U
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hY
	if hY != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
U:
	if aE == 0 {
		goto V
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hZ {
		goto V
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = h0
	if h0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
V:
	if aD == 0 {
		goto W
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < h1 {
		goto W
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = h2
	if h2 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
W:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bS == 0 {
		goto aM
	}
	mv = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if mv == aF {
		goto aM
	}
	mw = m.Env.PyException_SetTraceback(m, bS, aF)
	a = m.M
aM:
	bT = *(*int32)(unsafe.Add(a, uint32(bi)+88))
	*(*int32)(unsafe.Add(a, uint32(bi)+88)) = bS
	if bT == 0 {
		goto X
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < h3 {
		goto X
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = h4
	if h4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
X:
	if bR == 0 {
		goto Y
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < h5 {
		goto Y
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = h6
	if h6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
Y:
	if aF == 0 {
		goto Z
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < h7 {
		goto Z
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = h8
	if h8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
Z:
	da = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = da
	aM = b + 144
	aN = b + 140
	aO = 1343
	aP = b + 136
	goto f
t:
	hT = 0
	aD = hT
	c9 = c4
	aE = hT
	goto aK
bL:
	he = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < he {
		goto aN
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hf
	if hf != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aN:
	lY = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[41])))
	lZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(lZ)+72))
	if hh == 0 {
		goto bW
	}
	l4 = m.T0[hh].(func(*base.Module, int32, int32) int32)(m, c, hg)
	a = m.M
	L = l4
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
	hi = 1348
	if L == 0 {
		o = k
		p = hi
		q = bE
		r = l
		goto a
	}
	l6 = m.G31
	if L == l6 {
		goto aO
	}
	l7 = m.G30
	if L == l7 {
		goto aO
	}
	l8 = m.G5
	if L != l8 {
		goto bY
	}
aO:
	l9 = m.G31
	hl = base.B2i32(L == l9)
bZ:
	hm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hm {
		goto aP
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hn
	if hn != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if hl != 0 {
		goto aa
	}
	ma = m.G1
	ho = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[45])))
	mb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hp = *(*int32)(unsafe.Add(a, uint32(mb)+72))
	if hp == 0 {
		goto b0
	}
	mc = m.T0[hp].(func(*base.Module, int32, int32) int32)(m, c, ho)
	a = m.M
	t = mc
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	c7 = 1349
	c8 = 0
	if t == c8 {
		o = k
		p = c7
		q = c8
		r = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	hq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hq {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = hq + 1
b2:
	me = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[46])))
	mf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(mf)+72))
	if hs == 0 {
		goto b3
	}
	mg = m.T0[hs].(func(*base.Module, int32, int32) int32)(m, c, hr)
	a = m.M
	aC = mg
b4:
	if aC == 0 {
		o = k
		p = c7
		q = c8
		r = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	bk = m.Env.PyObject_VectorcallMethod(m, mj, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	ht = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ht {
		goto aQ
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hu
	if hu != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < hv {
		goto aR
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = hw
	if hw != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
aR:
	hx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hx {
		goto aS
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hy
	if hy != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aS:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bP
	if bk == bP {
		o = k
		p = c7
		q = bP
		r = l
		goto a
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hz {
		goto aT
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = hA
	if hA != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aT:
	mk = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[53])))
	ml = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(ml)+72))
	if hC == 0 {
		goto b5
	}
	mm = m.T0[hC].(func(*base.Module, int32, int32) int32)(m, c, hB)
	a = m.M
	N = mm
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = N
	hD = 1350
	if N == 0 {
		o = k
		p = hD
		q = bP
		r = l
		goto a
	}
	mo = m.G31
	if N == mo {
		goto aU
	}
	mp = m.G30
	if N == mp {
		goto aU
	}
	mq = m.G5
	if N != mq {
		goto b7
	}
aU:
	mr = m.G31
	hG = base.B2i32(N == mr)
b8:
	hH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hH {
		goto aV
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hI
	if hI != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aV:
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = hJ
	if hG == hJ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c
	hK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hK {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hK + 1
b9:
	ms = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ms
	mt = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	hL = 0
	bl = m.Env.PyObject_VectorcallMethod(m, mu, b+112, int32(-2147483646), hL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bl
	hM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hM {
		goto aW
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hN
	if hN != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if bl != 0 {
		goto ca
	}
	o = k
	p = 1351
	q = hL
	r = l
	goto a
cb:
	bF = *(*int32)(unsafe.Add(a, uint32(w)+88))
	ll = m.G67
	cI = 0
	if bF == cI {
		i = cI
		goto aX
	}
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	X = *(*int32)(unsafe.Add(a, uint32(ll)))
	if ar == X {
		goto s
	}
	lm = *(*int32)(unsafe.Add(a, uint32(X)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(lm)+84))
	if gm&67108864 == 0 {
		goto cc
	}
	ln = Fn11051(m, ar, X)
	a = m.M
	cM = ln
aY:
	if cM != 0 {
		goto s
	}
	lv = *(*int32)(unsafe.Add(a, uint32(w)+88))
	cN = lv
cd:
	if cN == 0 {
		i = cI
		goto aX
	}
	gs = cN
ce:
	lw = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	i = lw
aX:
	lx = m.G75
	as = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = m.G76
	if i == as {
		goto ab
	}
	K = *(*int32)(unsafe.Add(a, uint32(ly)))
	if i == K {
		goto ab
	}
	lz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+84))
	if -1 < lA {
		goto aZ
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if lB&64 == 0 {
		goto aZ
	}
	if as == 0 {
		goto cf
	}
	bg = 1
	if i == as {
		z = bg
		goto b
	}
	if i == K {
		z = bg
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cO != 0 {
		goto cg
	}
	cP = i
ch:
	if cP == 0 {
		goto ci
	}
	gt = *(*int32)(unsafe.Add(a, uint32(cP)+128))
	if gt != as {
		cP = gt
		goto ch
	}
	z = bg
b:
	bG = z
ac:
	gC = bG
cj:
	if gC == 0 {
		goto ck
	}
ab:
	gD = m.G1
	Fn11032(m, gD+3703, x, gD+933)
	a = m.M
	Fn11033(m, w, b+148, b+152, b+156)
	a = m.M
	gE = m.Env.PyThreadState_Get(m)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bI == 0 {
		goto a0
	}
	lH = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if lH == aB {
		goto a0
	}
	lI = m.Env.PyException_SetTraceback(m, bI, aB)
	a = m.M
a0:
	bJ = *(*int32)(unsafe.Add(a, uint32(gE)+88))
	*(*int32)(unsafe.Add(a, uint32(gE)+88)) = bI
	if bJ == 0 {
		goto ad
	}
	gF = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < gF {
		goto ad
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = gG
	if gG != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ad:
	if bH == 0 {
		goto ae
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gH {
		goto ae
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gI
	if gI != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ae:
	bK = 1341
	bL = b + 156
	bM = b + 152
	bN = b + 148
	if aB == 0 {
		aM = bL
		aN = bM
		aO = bK
		aP = bN
		goto f
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < gJ {
		aM = bL
		aN = bM
		aO = bK
		aP = bN
		goto f
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = gK
	if gK != 0 {
		aM = bL
		aN = bM
		aO = bK
		aP = bN
		goto f
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	aM = bL
	aN = bM
	aO = bK
	aP = bN
	goto f
l:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cs
	fn = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if fn == cs {
		j = cs
		goto cl
	}
	kR = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	j = kR
cl:
	kS = m.G80
	am = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = m.G79
	if j == am {
		goto af
	}
	J = *(*int32)(unsafe.Add(a, uint32(kT)))
	if j == J {
		goto af
	}
	kU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+84))
	if -1 < kV {
		goto a1
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if kW&64 == 0 {
		goto a1
	}
	if am == 0 {
		goto cm
	}
	be = 1
	if j == am {
		y = be
		goto c
	}
	if j == J {
		y = be
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if ct != 0 {
		goto cn
	}
	cu = j
co:
	if cu == 0 {
		goto cp
	}
	fo = *(*int32)(unsafe.Add(a, uint32(cu)+128))
	if fo != am {
		cu = fo
		goto co
	}
	y = be
c:
	bA = y
ag:
	fx = bA
cq:
	if fx == 0 {
		goto cb
	}
af:
	cD = m.G1
	Fn11032(m, cD+3703, x, cD+933)
	a = m.M
	Fn11033(m, w, b+148, b+152, b+156)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[41])))
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(k2)+72))
	if fz == 0 {
		goto cr
	}
	k3 = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, c, fy)
	a = m.M
	s = k3
cs:
	cE = 1334
	cF = 0
	if s == cF {
		dj = cF
		dk = cE
		goto K
	}
	fA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fA {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fA + 1
ct:
	an = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if an != 0 {
		goto cu
	}
	b1 = cF
	b2 = cE
	b3 = s
	b4 = s
	goto q
m:
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fm
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fm
	x = bd
	goto l
cv:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fj
	cr = 1329
	fk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fk {
		x = cr
		goto l
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fl
	if fl != 0 {
		x = cr
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	x = cr
	goto l
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	fh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < fh {
		goto a2
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = fi
	if fi != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	x = 1329
	goto l
bF:
	jN = m.Env.PyObject_GetAttr(m, c, ds)
	a = m.M
	F = jN
	goto bG
bH:
	dv = 0
	dw = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if dv <= dw {
		dx = dw
		goto bI
	}
	jb = du
	jc = 0
	jd = dv
	goto ay
bJ:
	jS = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[41])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if dB == 0 {
		goto cx
	}
	jU = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, c, dA)
	a = m.M
	u = jU
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	R = 1326
	if u == 0 {
		U = R
		V = cd
		goto d
	}
	dC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dC {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = dC + 1
cz:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dD
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	h = m.Env.PyObject_VectorcallMethod(m, jX, b+112, int32(-2147483647), dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = h
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dE {
		goto ah
	}
	ce = dE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		dG = ce
		goto cA
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < dF {
		goto ah
	}
	dG = dF
cA:
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dH
	if dH != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ah:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = P
	if h == P {
		U = R
		V = P
		goto d
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	jY = m.G21
	if dI == jY {
		goto cB
	}
	jZ = m.G20
	if dI != jZ {
		goto cC
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dJ != 2 {
		a5 = dJ
		goto a3
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dL {
		dM = dK
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dL + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dM = j0
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a4
	cf = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if dN <= 1073741823 {
		dT = dN
		dU = a4
		ci = cf
		goto a4
	}
	a7 = a4
	a8 = cf
a5:
	dV = *(*int32)(unsafe.Add(a, uint32(h)))
	if dV <= 1073741823 {
		goto cE
	}
	ba = b + 156
	d = a7
	e = a8
u:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(ba))) = ee
	if E == ee {
		goto ai
	}
	ef = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ef {
		goto ai
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eg
	if eg != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ai:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = eh
	if D == eh {
		goto aj
	}
	ei = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ei {
		goto aj
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ej
	if ej != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	kf = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[47])))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	if el == 0 {
		goto cF
	}
	kh = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	ai = kh
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ai
	av = 1327
	if ai == 0 {
		o = d
		p = av
		q = P
		r = e
		goto a
	}
	em = m.Env.PyObject_Size(m, d)
	a = m.M
	if em == -1 {
		o = d
		p = av
		q = P
		r = e
		goto a
	}
	aw = m.Env.PyLong_FromSsize_t(m, em)
	a = m.M
	if aw == 0 {
		o = d
		p = av
		q = P
		r = e
		goto a
	}
	kj = m.G1
	en = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[67])))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(kk)+72))
	if eo == 0 {
		goto cH
	}
	kl = m.T0[eo].(func(*base.Module, int32, int32) int32)(m, c, en)
	a = m.M
	aj = kl
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aj
	if aj == 0 {
		goto az
	}
	ax = Fn11338(m, aw, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ax
	if ax == 0 {
		goto az
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ep {
		goto a6
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = eq
	if eq != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
a6:
	er = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < er {
		goto a7
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = es
	if es != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a7:
	ak = Fn11320(m, ai, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ak
	if ak == 0 {
		o = d
		p = av
		q = P
		r = e
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < et {
		goto a8
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eu
	if eu != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ev = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ev {
		goto a9
	}
	ew = ev + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ew
	if ew != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
a9:
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ex
	kn = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[47])))
	ko = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(ko)+76))
	if ez == ex {
		goto cJ
	}
	kp = m.T0[ez].(func(*base.Module, int32, int32, int32) int32)(m, c, ey, ak)
	a = m.M
	eA = kp
cK:
	eB = 0
	if eA < eB {
		o = d
		p = av
		q = eB
		r = e
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < eC {
		goto ba
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = eD
	if eD != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(w)+92))
	cm = kr
cL:
	al = *(*int32)(unsafe.Add(a, uint32(cm)))
	if al == 0 {
		goto cM
	}
	ks = m.G5
	if al != ks {
		goto cN
	}
cM:
	eE = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	if eE != 0 {
		cm = eE
		goto cL
	}
	cn = 0
	W = cn
	f = cn
	g = cn
cO:
	ku = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[68])))
	kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(kv)+72))
	if eI == 0 {
		goto cP
	}
	kw = m.T0[eI].(func(*base.Module, int32, int32) int32)(m, c, eH)
	a = m.M
	G = kw
cQ:
	if G != 0 {
		goto cR
	}
	bd = 1329
	goto m
cx:
	jV = m.Env.PyObject_GetAttr(m, c, dA)
	a = m.M
	u = jV
	goto cy
bb:
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
	ba = eb
	d = ec
	e = ed
	goto u
cE:
	d8 = dV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = d8
	d9 = b + 156
	if d8 != 0 {
		ba = d9
		d = a7
		e = a8
		goto u
	}
	ea = h
	eb = d9
	ec = a7
	ed = a8
	goto bb
cC:
	v = m.Env.PyObject_GetIter(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v
	if v == 0 {
		U = R
		V = P
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dW {
		goto bc
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dX
	if dX != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
bc:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cj
	j8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(j8)+112))
	au = m.T0[ck].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = au
	if au == cj {
		dY = cj
		goto cS
	}
	a9 = m.T0[ck].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	if a9 != 0 {
		goto cT
	}
	dY = 1
cS:
	dZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < dZ {
		goto bd
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d0
	if d0 != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bd:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cl
	j9 = Fn11214(m)
	a = m.M
	if j9 != 0 {
		U = R
		V = cl
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dY
	d1 = m.G1
	if au != 0 {
		goto cU
	}
	d2 = 30796
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = d1 + d2
	ka = m.G25
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = m.Env.PyErr_Format(m, kb, d1+60307, b+32)
	a = m.M
	U = R
	V = cl
	goto d
a4:
	*(*int32)(unsafe.Add(a, uint32(ci))) = dT + 1
	a7 = dU
	a8 = ci
	goto a5
cW:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a6
	dR = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < dR {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = dR + 1
cX:
	ch = *(*int32)(unsafe.Add(a, uint32(h)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741824 <= dS {
		a7 = a6
		a8 = ch
		goto a5
	}
	dT = dS
	dU = a6
	ci = ch
	goto a4
a3:
	if a5 < 3 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	j1 = m.G1
	j2 = m.G25
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	j4 = m.Env.PyErr_Format(m, j3, j1+124907, b)
	a = m.M
	U = R
	V = P
	goto d
cB:
	dO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if dO == 2 {
		goto cW
	}
	a5 = dO
	goto a3
cY:
	cg = 0
	if a5 < cg {
		U = R
		V = cg
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a5
	dP = m.G1
	if a5 == 1 {
		goto cZ
	}
	dQ = 30796
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dP + dQ
	j5 = m.G25
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = m.Env.PyErr_Format(m, j6, dP+60307, b+16)
	a = m.M
	U = R
	V = cg
	goto d
cZ:
	dQ = 125401
	goto c0
cT:
	d3 = 0
	kd = m.T0[ck].(func(*base.Module, int32) int32)(m, v)
	a = m.M
	ke = Fn11213(m, kd, 2)
	a = m.M
	if d3 <= ke {
		goto c1
	}
	d4 = 0
	aY = d4
	aZ = b
	dm = D
	dn = E
	do = R
	a0 = d4
	a1 = d3
	a2 = a9
	goto ax
cU:
	d2 = 125401
	goto cV
c1:
	d5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if !(d5 <= 1073741823) {
		ba = b + 148
		d = au
		e = a9
		goto u
	}
	d6 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = d6
	d7 = b + 148
	if d6 == 0 {
		ea = v
		eb = d7
		ec = au
		ed = a9
		goto bb
	}
	ba = d7
	d = au
	e = a9
	goto u
cF:
	ki = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	ai = ki
	goto cG
cH:
	km = m.Env.PyObject_GetAttr(m, c, en)
	a = m.M
	aj = km
	goto cI
cJ:
	kq = m.Env.PyObject_SetAttr(m, c, ey, ak)
	a = m.M
	eA = kq
	goto cK
cN:
	eF = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eF {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = eF + 1
c2:
	co = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < eG {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = eG + 1
c3:
	kt = m.Env.PyException_GetTraceback(m, al)
	a = m.M
	W = al
	f = co
	g = kt
	goto cO
cP:
	kx = m.Env.PyObject_GetAttr(m, c, eH)
	a = m.M
	G = kx
	goto cQ
cR:
	eJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ky = m.G9
	kz = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[69])))
	if eJ == ky {
		goto c4
	}
	kA = m.G28
	if eJ != kA {
		goto c5
	}
c4:
	kB = Fn11337(m, G, eK)
	a = m.M
	n = kB
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	if n == 0 {
		goto cw
	}
	eL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eL {
		goto be
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eM
	if eM != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
be:
	kD = m.G31
	if n == kD {
		goto bf
	}
	kE = m.G30
	if n == kE {
		goto bf
	}
	kF = m.G5
	if n != kF {
		goto c7
	}
bf:
	kG = m.G31
	eO = base.B2i32(n == kG)
c8:
	eP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < eP {
		goto bg
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = eQ
	if eQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
bg:
	kH = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[43])))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(kI)+72))
	if eO == 0 {
		goto c9
	}
	if bz == 0 {
		goto da
	}
	kJ = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	H = kJ
db:
	eR = 1330
	if H == 0 {
		bd = eR
		goto m
	}
	eS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eS {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = eS + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	bb = m.Env.PyObject_VectorcallMethod(m, kM, b+112, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	eT = *(*int32)(unsafe.Add(a, uint32(H)))
	if eT < 1073741824 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
ak:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eX
	if bb == eX {
		bd = eR
		goto m
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < eY {
		goto v
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = eZ
	if eZ == 0 {
		e9 = bb
		goto bh
	}
v:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = fa
	if f == fa {
		goto al
	}
	fb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < fb {
		goto al
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = fc
	if fc != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
al:
	if W == 0 {
		goto am
	}
	fd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < fd {
		goto am
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = fe
	if fe != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
am:
	if g == 0 {
		D = e
		E = d
		goto o
	}
	ff = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ff {
		D = e
		E = d
		goto o
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fg
	if fg != 0 {
		D = e
		E = d
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	D = e
	E = d
	goto o
c5:
	kC = m.Env.PyObject_GetItem(m, G, eK)
	a = m.M
	n = kC
	goto c6
c7:
	eN = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if eN < 0 {
		goto cv
	}
	eO = eN
	goto c8
bh:
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	goto v
c9:
	if bz == 0 {
		goto de
	}
	kN = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, c, by)
	a = m.M
	I = kN
df:
	e0 = 1332
	if I == 0 {
		bd = e0
		goto m
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e1 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = e1 + 1
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	kP = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	bc = m.Env.PyObject_VectorcallMethod(m, kQ, b+112, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bc
	e2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if e2 < 1073741824 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
an:
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e6
	if bc == e6 {
		bd = e0
		goto m
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < e7 {
		goto v
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = e8
	if e8 != 0 {
		goto v
	}
	e9 = bc
	goto bh
da:
	kK = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	H = kK
	goto db
dd:
	cp = eT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	if cp == 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eV = cp
dj:
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eW
	if eW != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto ak
di:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	eU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eU {
		goto ak
	}
	eV = eU
	goto dj
de:
	kO = m.Env.PyObject_GetAttr(m, c, by)
	a = m.M
	I = kO
	goto df
dh:
	cq = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cq
	if cq == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e4 = cq
dl:
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e5
	if e5 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto an
dk:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e3 {
		goto an
	}
	e4 = e3
	goto dl
a1:
	k0 = m.Env.PyErr_GivenExceptionMatches(m, j, am)
	a = m.M
	if k0 != 0 {
		goto af
	}
	k1 = m.Env.PyErr_GivenExceptionMatches(m, j, J)
	a = m.M
	fx = k1
	goto cq
cm:
	fs = 1
	if j == J {
		y = fs
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if cz == 0 {
		goto dm
	}
	ft = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if 1 <= ft {
		goto dn
	}
	bA = 0
	goto ag
cp:
	kX = m.G14
	if am == kX {
		y = be
		goto c
	}
	cy = j
do:
	if cy == 0 {
		goto dp
	}
	fr = *(*int32)(unsafe.Add(a, uint32(cy)+128))
	if fr != J {
		cy = fr
		goto do
	}
	y = be
	goto c
cn:
	fp = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if !(1 <= fp) {
		bA = 0
		goto ag
	}
	cv = ct + 16
	cw = fp + -1
dq:
	fq = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = base.B2i32(fq == am) | base.B2i32(fq == J)
	if cx != 0 {
		y = cx
		goto c
	}
	if cw != 0 {
		cv = cv + 4
		cw = cw + -1
		goto dq
	}
	y = cx
	goto c
dp:
	kY = m.G14
	bA = base.B2i32(J == kY)
	goto ag
dm:
	cC = j
dr:
	if cC == 0 {
		goto ds
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cC)+128))
	if fw != J {
		cC = fw
		goto dr
	}
	y = fs
	goto c
dn:
	cA = cz + 16
	cB = ft + -1
dt:
	fu = *(*int32)(unsafe.Add(a, uint32(cA)))
	fv = base.B2i32(fu == J)
	if fu == J {
		y = fv
		goto c
	}
	if cB != 0 {
		cA = cA + 4
		cB = cB + -1
		goto dt
	}
	y = fv
	goto c
ds:
	kZ = m.G14
	y = base.B2i32(J == kZ)
	goto c
cr:
	k4 = m.Env.PyObject_GetAttr(m, c, fy)
	a = m.M
	s = k4
	goto cs
cu:
	fB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fB {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fB + 1
du:
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = d
	fC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fC {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = fC + 1
dv:
	*(*int32)(unsafe.Add(a, uint32(an)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	bB = m.Env.PyObject_VectorcallMethod(m, k6, b+112, int32(-2147483646), int32(0))
	a = m.M
	fD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fD {
		goto bi
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fE
	if fE != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bi:
	fF = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fF {
		goto bj
	}
	fG = fF + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fG
	if fG != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bj:
	fH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fH {
		goto bk
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fI
	if fI != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bk:
	ay = 0
	if bB == ay {
		dj = ay
		dk = cE
		goto K
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fJ {
		goto bl
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fK
	if fK != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
bl:
	k7 = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[47])))
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(k8)+72))
	if fM == 0 {
		goto dw
	}
	k9 = m.T0[fM].(func(*base.Module, int32, int32) int32)(m, c, fL)
	a = m.M
	Q = k9
dx:
	az = 1335
	if Q == 0 {
		dj = ay
		dk = az
		goto K
	}
	fN = m.Env.PyObject_Size(m, d)
	a = m.M
	if fN == -1 {
		goto aA
	}
	ao = m.Env.PyLong_FromSsize_t(m, fN)
	a = m.M
	if ao == 0 {
		goto aA
	}
	lb = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[67])))
	lc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(lc)+72))
	if fP == 0 {
		goto dy
	}
	ld = m.T0[fP].(func(*base.Module, int32, int32) int32)(m, c, fO)
	a = m.M
	ap = ld
dz:
	if ap != 0 {
		goto dA
	}
	Z = ay
	aa = b
	ab = d
	ac = az
	ad = 0
	ae = ao
	af = e
	ag = Q
	goto i
dw:
	la = m.Env.PyObject_GetAttr(m, c, fL)
	a = m.M
	Q = la
	goto dx
dy:
	le = m.Env.PyObject_GetAttr(m, c, fO)
	a = m.M
	ap = le
	goto dz
dA:
	aA = Fn11338(m, ao, ap)
	a = m.M
	if aA == 0 {
		Z = ap
		aa = b
		ab = d
		ac = az
		ad = 0
		ae = ao
		af = e
		ag = Q
		goto i
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fQ {
		goto bm
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fR
	if fR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bm:
	fS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < fS {
		goto bn
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = fT
	if fT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bn:
	aq = Fn11265(m, Q, aA)
	a = m.M
	if aq == 0 {
		Z = ay
		aa = b
		ab = d
		ac = az
		ad = aA
		ae = 0
		af = e
		ag = Q
		goto i
	}
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fU {
		goto bo
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fV
	if fV != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bo:
	fW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < fW {
		goto bp
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = fX
	if fX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bp:
	lf = m.G1
	fY = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[47])))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(lg)+76))
	if fZ == 0 {
		goto dB
	}
	lh = m.T0[fZ].(func(*base.Module, int32, int32, int32) int32)(m, c, fY, aq)
	a = m.M
	f0 = lh
dC:
	f1 = 0
	if f1 <= f0 {
		goto dD
	}
	b1 = aq
	b2 = az
	b3 = f1
	b4 = 0
	goto q
dB:
	li = m.Env.PyObject_SetAttr(m, c, fY, aq)
	a = m.M
	f0 = li
	goto dC
dD:
	f2 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < f2 {
		goto bq
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = f3
	if f3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bq:
	cG = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f4 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < f4 {
		goto br
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = f5
	if f5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
br:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(b)+152))
	f6 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < f6 {
		goto bs
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = f7
	if f7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
bs:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = f8
	bC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bC == f8 {
		goto ao
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < f9 {
		goto ao
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ga
	if ga != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ao:
	gb = *(*int32)(unsafe.Add(a, uint32(w)+92))
	bD = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = W
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gc
	if bD == gc {
		goto ap
	}
	gd = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gd {
		goto ap
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ge
	if ge != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ap:
	if f == 0 {
		goto aq
	}
	gf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gf {
		goto aq
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gg
	if gg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aq:
	if g == 0 {
		k = d
		l = e
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < gh {
		k = d
		l = e
		goto p
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = gi
	if gi != 0 {
		k = d
		l = e
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = d
	l = e
	goto p
cc:
	lo = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+84))
	if -1 < lp {
		goto w
	}
	if -1 < gm {
		goto w
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ar)+84))
	if lq&1073741824 == 0 {
		goto w
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(X)+87)))
	if lr&64 == 0 {
		goto w
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ar)+172))
	if cJ == 0 {
		goto dE
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if gn < 1 {
		gs = bF
		goto ce
	}
	cK = cJ + 16
	gp = gn
dF:
	ls = *(*int32)(unsafe.Add(a, uint32(cK)))
	if ls == X {
		goto s
	}
	gq = gp + -1
	if gq == 0 {
		cN = bF
		goto cd
	}
	cK = cK + 4
	gp = gq
	goto dF
w:
	lu = m.Env.PyErr_GivenExceptionMatches(m, ar, X)
	a = m.M
	cM = lu
	goto aY
dE:
	cL = ar
dG:
	if cL == 0 {
		goto dH
	}
	gr = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if gr == X {
		goto s
	}
	cL = gr
	goto dG
dH:
	lt = m.G14
	cM = base.B2i32(X == lt)
	goto aY
ck:
	gL = *(*int32)(unsafe.Add(a, uint32(w)+88))
	lJ = m.G70
	bh = 0
	if gL == bh {
		bp = x
		bq = bh
		goto j
	}
	at = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if at == Y {
		goto ar
	}
	lK = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(lK)+84))
	if gM&67108864 == 0 {
		goto dI
	}
	lL = Fn11051(m, at, Y)
	a = m.M
	c1 = lL
bt:
	if c1 == 0 {
		bp = x
		bq = bh
		goto j
	}
ar:
	gR = m.G1
	Fn11032(m, gR+3703, x, gR+933)
	a = m.M
	Fn11033(m, w, b+156, b+152, b+148)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gS {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gS + 1
dJ:
	gT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gT {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gT + 1
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	gU = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bO = m.Env.PyObject_VectorcallMethod(m, lU, b+112, int32(-2147483645), int32(0))
	a = m.M
	gV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gV {
		goto bu
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gW
	if gW != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bu:
	if bO == 0 {
		goto dL
	}
	gX = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < gX {
		goto bv
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = gY
	if gY != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bv:
	lV = m.G5
	gZ = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < gZ {
		goto dM
	}
	lW = m.G5
	*(*int32)(unsafe.Add(a, uint32(lW))) = gZ + 1
dM:
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	g0 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < g0 {
		goto bw
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = g1
	if g1 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g2 {
		goto bx
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g3
	if g3 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	g4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < g4 {
		goto by
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = g5
	if g5 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	g6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if g6 <= 1073741823 {
		goto dN
	}
	bo = b + 144
	goto k
aZ:
	lF = m.Env.PyErr_GivenExceptionMatches(m, i, as)
	a = m.M
	if lF != 0 {
		goto ab
	}
	lG = m.Env.PyErr_GivenExceptionMatches(m, i, K)
	a = m.M
	gC = lG
	goto cj
cf:
	gx = 1
	if i == K {
		z = gx
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i)+172))
	if cU == 0 {
		goto dO
	}
	gy = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	if 1 <= gy {
		goto dP
	}
	bG = 0
	goto ac
ci:
	lC = m.G14
	if as == lC {
		z = bg
		goto b
	}
	cT = i
dQ:
	if cT == 0 {
		goto dR
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cT)+128))
	if gw != K {
		cT = gw
		goto dQ
	}
	z = bg
	goto b
cg:
	gu = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if !(1 <= gu) {
		bG = 0
		goto ac
	}
	cQ = cO + 16
	cR = gu + -1
dS:
	gv = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = base.B2i32(gv == as) | base.B2i32(gv == K)
	if cS != 0 {
		z = cS
		goto b
	}
	if cR != 0 {
		cQ = cQ + 4
		cR = cR + -1
		goto dS
	}
	z = cS
	goto b
dR:
	lD = m.G14
	bG = base.B2i32(K == lD)
	goto ac
dO:
	cX = i
dT:
	if cX == 0 {
		goto dU
	}
	gB = *(*int32)(unsafe.Add(a, uint32(cX)+128))
	if gB != K {
		cX = gB
		goto dT
	}
	z = gx
	goto b
dP:
	cV = cU + 16
	cW = gy + -1
dV:
	gz = *(*int32)(unsafe.Add(a, uint32(cV)))
	gA = base.B2i32(gz == K)
	if gz == K {
		z = gA
		goto b
	}
	if cW != 0 {
		cV = cV + 4
		cW = cW + -1
		goto dV
	}
	z = gA
	goto b
dU:
	lE = m.G14
	z = base.B2i32(K == lE)
	goto b
dI:
	lM = *(*int32)(unsafe.Add(a, uint32(at)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+84))
	if -1 < lN {
		goto x
	}
	if -1 < gM {
		goto x
	}
	lO = *(*int32)(unsafe.Add(a, uint32(at)+84))
	if lO&1073741824 == 0 {
		goto x
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+87)))
	if lP&64 == 0 {
		goto x
	}
	cY = *(*int32)(unsafe.Add(a, uint32(at)+172))
	if cY == 0 {
		goto dW
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if gN < 1 {
		bp = x
		bq = bh
		goto j
	}
	cZ = cY + 16
	gO = gN
dX:
	lQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if lQ == Y {
		goto ar
	}
	gP = gO + -1
	if gP == 0 {
		bp = x
		bq = bh
		goto j
	}
	cZ = cZ + 4
	gO = gP
	goto dX
x:
	lS = m.Env.PyErr_GivenExceptionMatches(m, at, Y)
	a = m.M
	c1 = lS
	goto bt
dW:
	c0 = at
dY:
	if c0 == 0 {
		goto dZ
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(c0)+128))
	if gQ != Y {
		c0 = gQ
		goto dY
	}
	goto ar
dZ:
	lR = m.G14
	c1 = base.B2i32(Y == lR)
	goto bt
dL:
	bi = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g9 = *(*int32)(unsafe.Add(a, uint32(bi)+92))
	S = *(*int32)(unsafe.Add(a, uint32(g9)))
	c4 = 0
	*(*int32)(unsafe.Add(a, uint32(g9))) = c4
	if S == c4 {
		goto d0
	}
	lX = m.G5
	if S != lX {
		goto d1
	}
d0:
	if S == 0 {
		goto t
	}
	ha = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ha {
		goto t
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = hb
	if hb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto t
dN:
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g7
	g8 = b + 144
	if g7 == 0 {
		iA = g8
		iB = A
		goto aE
	}
	bo = g8
	goto k
d1:
	c5 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	hc = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < hc {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = hc + 1
d2:
	bj = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if bj != 0 {
		goto d3
	}
	c6 = 0
bz:
	aD = c6
	c9 = S
	aE = c5
	goto aK
d3:
	hd = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < hd {
		c6 = bj
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = hd + 1
	c6 = bj
	goto bz
bW:
	l5 = m.Env.PyObject_GetAttr(m, c, hg)
	a = m.M
	L = l5
	goto bX
bY:
	hj = 0
	hk = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if hk < hj {
		o = k
		p = hi
		q = hj
		r = l
		goto a
	}
	hl = hk
	goto bZ
aa:
	hQ = m.G5
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < hR {
		aG = hQ
		aH = k
		aI = l
		goto g
	}
	hS = m.G5
	*(*int32)(unsafe.Add(a, uint32(hS))) = hR + 1
	aG = hS
	aH = k
	aI = l
	goto g
b0:
	md = m.Env.PyObject_GetAttr(m, c, ho)
	a = m.M
	t = md
	goto b1
b3:
	mh = m.Env.PyObject_GetAttr(m, c, hr)
	a = m.M
	aC = mh
	goto b4
b5:
	mn = m.Env.PyObject_GetAttr(m, c, hB)
	a = m.M
	N = mn
	goto b6
b7:
	hE = 0
	hF = m.Env.PyObject_IsTrue(m, N)
	a = m.M
	if hF < hE {
		o = k
		p = hD
		q = hE
		r = l
		goto a
	}
	hG = hF
	goto b8
ca:
	hO = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < hO {
		goto bA
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = hP
	if hP != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto aa
bQ:
	mA = m.Env.PyObject_GetAttr(m, c, ib)
	a = m.M
	O = mA
	goto bR
bV:
	iy = is + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = iy
	iz = b + 124
	if iy != 0 {
		bo = iz
		goto k
	}
	iA = iz
	iB = B
	goto aE
aF:
	bm = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(bm)+92))
	T = *(*int32)(unsafe.Add(a, uint32(it)))
	de = 0
	*(*int32)(unsafe.Add(a, uint32(it))) = de
	if T == de {
		goto d4
	}
	mF = m.G5
	if T != mF {
		goto d5
	}
d4:
	if T == 0 {
		goto r
	}
	iu = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < iu {
		goto r
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = iv
	if iv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto r
d5:
	df = *(*int32)(unsafe.Add(a, uint32(T)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < iw {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = iw + 1
d6:
	bn = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if bn != 0 {
		goto d7
	}
	dg = 0
bB:
	aJ = dg
	dh = T
	aK = df
	goto aB
d7:
	ix = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ix {
		dg = bn
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ix + 1
	dg = bn
	goto bB
}
func Fn11512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var iH, b, cR, iI, a1, cS, bL, cT, bM, cU, iJ, iK, bN, cV, bO, cW int32
	var a2, iL, iM, iN, iO, iP, cX, bP, bQ, cY, iQ, cZ, c0, bR, ad, ae int32
	var iR, iS, iT, iU, c1, c, l, at, c2, iV, c3, iW, c4, iX, iY, L int32
	var c5, c6, iZ, i0, c7, i1, c8, i2, i3, n, c9, da, bS, i4, i5, au int32
	var db, bT, dc, dd, de, df, dg, dh, di, i6, dj, i7, dk, i8, i9, ja int32
	var jb, dl, dm, jc, dn, jd, do, je, jf, d, av, jg, bU, N, jh, dp int32
	var bV, dq, bW, dr, ji, O, h, i, jj, ds, dt, jk, bX, jl, aw, du int32
	var dv, jm, jn, jo, dw, q, jp, dx, jq, dy, jr, js, P, dz, dA, jt int32
	var ju, ax, dB, dC, dD, dE, dF, dG, dH, dI, jv, jw, ay, dJ, dK, dL int32
	var dM, dN, dO, dP, dQ, jx, dR, jy, dS, jz, dT, dU, bY, bZ, dV, dW int32
	var C, af, a3, dX, dY, dZ, d0, jA, Q, D, jB, d1, jC, jD, jE, jF int32
	var jG, b0, d2, b1, d3, jH, d4, b2, d5, jI, jJ, b3, d6, g, d7, jK int32
	var d8, jL, d9, ea, eb, ec, jM, b4, jN, az, ed, ee, jO, jP, jQ, ef int32
	var z, jR, eg, jS, eh, jT, jU, ag, ei, ej, ek, el, jV, jW, a4, em int32
	var en, eo, ep, eq, er, es, et, jX, b5, jY, aA, eu, ev, jZ, j0, j1 int32
	var ew, A, j2, ex, j3, ey, j4, j5, R, ez, eA, eB, eC, eD, eE, eF int32
	var eG, b6, eH, eI, b7, eJ, eK, eL, eM, j6, ah, eN, j7, j8, eO, a5 int32
	var eP, eQ, eR, eS, eT, j9, ka, eU, a6, eV, eW, eX, eY, kb, eZ, kc int32
	var b8, e0, e1, b9, e2, e3, e4, ca, e5, e6, e7, e8, a7, e9, fa, fb int32
	var fc, cb, kd, fd, ke, fe, kf, kg, kh, o, ki, cc, ff, fg, kj, kk int32
	var x, fh, cd, fi, fj, fk, ce, kl, km, kn, ko, kp, fl, fm, kq, fn int32
	var fo, fp, cf, kr, fq, ks, fr, kt, ku, p, kv, a8, fs, ft, kw, kx int32
	var ai, fu, cg, fv, fw, fx, a9, ky, kz, fy, kA, fz, kB, kC, S, kD int32
	var ch, j, kE, fA, fB, fC, fD, ci, fE, kF, cj, kG, aB, fF, fG, kH int32
	var kI, kJ, ba, kK, ck, kL, T, kM, fH, kN, fI, kO, kP, y, kQ, cl int32
	var cm, fJ, fK, fL, kR, kS, bb, kT, kU, kV, kW, kX, kY, aj, kZ, k0 int32
	var k1, bc, cn, fM, fN, fO, fP, aC, fQ, fR, fS, k2, k3, k4, bd, fT int32
	var fU, co, fV, fW, fX, fY, be, k5, fZ, f0, e, k6, f1, k7, f2, k8 int32
	var k9, f, la, f3, f4, f5, cp, lb, lc, ak, f6, f7, ld, f8, bf, le int32
	var lf, al, f9, ga, lg, lh, U, gb, li, lj, aD, gc, gd, ge, gf, gg int32
	var gh, gi, gj, gk, gl, cq, gm, gn, lk, gp, gq, ll, gr, lm, gs, ln int32
	var lo, V, lp, bg, bh, lq, lr, E, ls, lt, gt, lu, gu, lv, lw, W int32
	var lx, gv, gw, cr, gx, ly, gy, gz, gA, gB, lz, lA, lB, cs, ct, F int32
	var lC, gC, lD, gD, lE, lF, G, lG, gE, gF, lH, gG, lI, gH, lJ, lK int32
	var gI, gJ, lL, gK, gL, gM, lM, gN, lN, gO, lO, lP, k, lQ, cu, gP int32
	var gQ, cv, lR, lS, aE, gR, gS, gT, lT, lU, lV, aF, gU, gV, gW, gX int32
	var gY, gZ, cw, lW, g0, g1, g2, cx, lX, lY, aG, g3, g4, lZ, g5, g6 int32
	var g7, g8, cy, l4, l5, aH, g9, ha, l6, hb, hc, hd, he, hf, hg, hh int32
	var cz, cA, cB, cC, cD, bi, bj, bk, cE, X, Y, Z, aa, hi, hj, hk int32
	var am, an, ao, cF, r, s, t, u, v, w, ab, hl, hm, hn, cG, cH int32
	var cI, ho, cJ, bl, bm, bn, bo, bp, aI, aJ, aK, aL, hp, hq, aM, bq int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, B, cK, l7, hA, hB, cL, hC int32
	var aN, hD, cM, hE, aO, aP, hF, hG, hH, hI, br, hJ, hK, hL, hM, hN int32
	var hO, ap, bs, bt, l8, l9, bu, hP, hQ, hR, hS, hT, hU, cN, ma, aQ int32
	var aR, aS, hV, bv, hW, hX, hY, hZ, h0, h1, h2, bw, cO, h3, h4, h5 int32
	var h6, h7, h8, h9, bx, aq, by, ar, bz, bA, bB, cP, as, bC, bD, ia int32
	var ib, ic, id, bE, ie, ig, bF, ih, ii, ij, ik, il, im, in, cQ, aT int32
	var aU, aV, aW, aX, aY, io, ip, ac, H, I, J, K, iq, ir, is, it int32
	var iu, iv, iw, ix, bG, iy, iz, bH, iA, iB, aZ, bI, mb, mc, md, bJ int32
	var iC, iD, bK, iE, iF, iG, a0 int32
	var me int64
	var mf, mg float64
	_, _, _ = iN, l9, md
	iH = m.G0
	b = iH - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	cR = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iI
	me = *(*int64)(unsafe.Add(a, uint32(cR)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = me
	if l3 == 0 {
		goto af
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if a1 < 0 {
		goto e
	}
	if a1 == 0 {
		goto af
	}
	cS = l1 + l2<<2
	switch l2 {
	case 0:
		goto bs
	case 1:
		goto ag
	case 2:
		goto bt
	default:
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	a2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2 + 71708
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2 + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a2 + 30796
	iL = m.G10
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	iN = m.Env.PyErr_Format(m, iM, a2+124823, b)
	a = m.M
f:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bK == 0 {
		goto o
	}
	iE = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iE {
		goto o
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iF
	if iF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
o:
	iG = m.G1
	Fn11358(m, iG+71679, 571, iG+2301)
	a = m.M
	a0 = 0
g:
	m.G0 = b + 112
	return a0
e:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bJ == 0 {
		goto f
	}
	iC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < iC {
		goto f
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = iD
	if iD != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	bI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bI + 71708
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bI + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI + 30796
	mb = m.G10
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyErr_Format(m, mc, bI+124823, b+32)
	a = m.M
	goto e
bv:
	aZ = ad + 2
	goto d
bw:
	aZ = ad + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	c2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c2 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = c2 + 1
bx:
	iV = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[74])))
	iW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(iW)+72))
	if c4 == 0 {
		goto by
	}
	iX = m.T0[c4].(func(*base.Module, int32, int32) int32)(m, c, c3)
	a = m.M
	L = iX
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	if L != 0 {
		goto bA
	}
	cO = 572
ah:
	h3 = 0
	h4 = cO
bB:
	h5 = 0
	h6 = h5
	h7 = h3
	h8 = h4
	h9 = h5
bC:
	bx = 0
	aq = h6
	by = l
	ar = h7
	bz = bx
	bA = bx
	bB = bx
	cP = h8
	as = h9
	bC = bx
ai:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bD == 0 {
		goto p
	}
	ia = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ia {
		goto p
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = ib
	if ib != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
p:
	if ar == 0 {
		goto q
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ic {
		goto q
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = id
	if id != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
q:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bE == 0 {
		goto r
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ie {
		goto r
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ig
	if ig != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
r:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bF == 0 {
		goto s
	}
	ih = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < ih {
		goto s
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ii
	if ii != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
s:
	if as == 0 {
		goto t
	}
	ij = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ij {
		goto t
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ik
	if ik != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
t:
	if aq == 0 {
		goto u
	}
	il = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < il {
		goto u
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = im
	if im != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
u:
	in = m.G1
	Fn11358(m, in+71679, cP, in+2301)
	a = m.M
	cQ = 0
	if bz == cQ {
		ac = by
		H = cQ
		I = bA
		J = bB
		K = bC
		goto i
	}
	aT = by
	aU = cQ
	aV = bz
	aW = bA
	aX = bB
	aY = bC
aj:
	io = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < io {
		ac = aT
		H = aU
		I = aW
		J = aX
		K = aY
		goto i
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ip
	if ip != 0 {
		ac = aT
		H = aU
		I = aW
		J = aX
		K = aY
		goto i
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	ac = aT
	H = aU
	I = aW
	J = aX
	K = aY
i:
	if I == 0 {
		goto v
	}
	iq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < iq {
		goto v
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ir
	if ir != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
v:
	if J == 0 {
		goto w
	}
	is = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < is {
		goto w
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = it
	if it != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
w:
	if K == 0 {
		goto x
	}
	iu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < iu {
		goto x
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = iv
	if iv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
x:
	iw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iw {
		goto ak
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ix
	if ix != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ak:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bG == 0 {
		goto y
	}
	iy = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < iy {
		goto y
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = iz
	if iz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
y:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH == 0 {
		a0 = H
		goto g
	}
	iA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < iA {
		a0 = H
		goto g
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = iB
	if iB != 0 {
		a0 = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	a0 = H
	goto g
al:
	cX = (2 - l2) & 3
	if cX == 0 {
		bR = l2
		goto bD
	}
	bP = l2
	bQ = b + 56 + l2<<2
	cY = cX
bE:
	iQ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if iQ == 0 {
		aZ = bP
		goto d
	}
	cZ = bP + 1
	c0 = cY + -1
	if c0 != 0 {
		bP = cZ
		bQ = bQ + 4
		cY = c0
		goto bE
	}
	bR = cZ
bD:
	if uint32(l2+1) < 3 {
		goto h
	}
	ad = bR
	ae = b + 56 + bR<<2
bF:
	iR = *(*int32)(unsafe.Add(a, uint32(ae)))
	if iR == 0 {
		aZ = ad
		goto d
	}
	iS = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if iS != 0 {
		goto bG
	}
	aZ = ad + 1
	goto d
bs:
	iO = m.G1
	iP = Fn11429(m, l3, cS, b+64, b+56, l2, a1, iO+71708)
	a = m.M
	if iP < 0 {
		goto e
	}
	goto al
af:
	if l2 != 2 {
		goto bu
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l1)))
	cV = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < cV {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = cV + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cW {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cW + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bO
	goto h
ag:
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	cU = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < cU {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = cU + 1
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	iJ = m.G1
	iK = Fn11429(m, l3, cS, b+64, b+56, l2, a1, iJ+71708)
	a = m.M
	if iK < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto al
bt:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cT {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cT + 1
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	goto ag
bG:
	iT = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	if iT == 0 {
		goto bv
	}
	iU = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if iU == 0 {
		goto bw
	}
	c1 = ad + 4
	if c1 != 2 {
		ad = c1
		ae = ae + 16
		goto bF
	}
	goto h
by:
	iY = m.Env.PyObject_GetAttr(m, c, c3)
	a = m.M
	L = iY
	goto bz
bA:
	c5 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < c5 {
		goto am
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = c6
	if c6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	iZ = m.G5
	if L == iZ {
		goto an
	}
	i0 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[74])))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(i1)+72))
	if c8 == 0 {
		goto bL
	}
	i2 = m.T0[c8].(func(*base.Module, int32, int32) int32)(m, c, c7)
	a = m.M
	n = i2
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	c9 = 573
	if n == 0 {
		cO = c9
		goto ah
	}
	da = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < da {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = da + 1
bN:
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	au = m.Env.PyObject_VectorcallMethod(m, i5, b+64, int32(-2147483647), bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = au
	db = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < db {
		goto z
	}
	bT = db + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		dd = bT
		goto bO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	dc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dc {
		goto z
	}
	dd = dc
bO:
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = de
	if de != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if au != 0 {
		goto bP
	}
	df = 0
	h6 = bS
	h7 = df
	h8 = c9
	h9 = df
	goto bC
an:
	jc = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[76])))
	jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	do = *(*int32)(unsafe.Add(a, uint32(jd)+72))
	if do == 0 {
		goto bQ
	}
	je = m.T0[do].(func(*base.Module, int32, int32) int32)(m, c, dn)
	a = m.M
	d = je
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = d
	if d != 0 {
		goto bS
	}
	cO = 576
	goto ah
bL:
	i3 = m.Env.PyObject_GetAttr(m, c, c7)
	a = m.M
	n = i3
	goto bM
bP:
	dg = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dg {
		goto ao
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dh
	if dh != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	di = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = di
	i6 = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[74])))
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(i7)+76))
	if dk == di {
		goto bT
	}
	i8 = m.G5
	i9 = m.T0[dk].(func(*base.Module, int32, int32, int32) int32)(m, c, dj, i8)
	a = m.M
	dl = i9
bU:
	dm = 0
	if dm <= dl {
		goto an
	}
	h3 = dm
	h4 = 574
	goto bB
bT:
	ja = m.G5
	jb = m.Env.PyObject_SetAttr(m, c, dj, ja)
	a = m.M
	dl = jb
	goto bU
bQ:
	jf = m.Env.PyObject_GetAttr(m, c, dn)
	a = m.M
	d = jf
	goto bR
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	av = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jg = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bU = jg
bV:
	N = *(*int32)(unsafe.Add(a, uint32(bU)))
	if N == 0 {
		goto bW
	}
	jh = m.G5
	if N != jh {
		goto bX
	}
bW:
	dp = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if dp != 0 {
		bU = dp
		goto bV
	}
	bV = 0
	O = bV
	h = bV
	i = bV
bY:
	jj = m.G5
	if l != jj {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ds = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ds {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ds + 1
b0:
	dt = m.G1
	jk = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[77])))
	bX = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[78])))
	jl = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	aw = m.Env.X_PyDict_GetItem_KnownHash(m, jk, bX, jl)
	a = m.M
	if aw == 0 {
		goto b1
	}
	du = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < du {
		q = aw
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = du + 1
	q = aw
ap:
	jp = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[79])))
	jq = *(*int32)(unsafe.Add(a, uint32(q)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(jq)+72))
	if dy == 0 {
		goto b2
	}
	jr = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, q, dx)
	a = m.M
	P = jr
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	if P == 0 {
		goto b4
	}
	dz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dz {
		goto aq
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dA
	if dA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ax = m.Env.PyObject_VectorcallMethod(m, ju, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ax
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dB {
		goto ar
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dC
	if dC != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	dD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dD {
		goto as
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dE
	if dE != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ax != 0 {
		goto b5
	}
	bY = 579
at:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	C = bY
A:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if a3 == af {
		goto B
	}
	dX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < dX {
		goto B
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = dY
	if dY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
B:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(av)+88))
	jA = m.G11
	if d0 == dZ {
		aQ = l
		aR = af
		aS = C
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(jA)))
	if Q == D {
		goto C
	}
	jB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(jB)+84))
	if d1&67108864 == 0 {
		goto b6
	}
	jC = Fn11372(m, Q, D)
	a = m.M
	b3 = jC
au:
	if b3 == 0 {
		aQ = l
		aR = af
		aS = C
		goto j
	}
C:
	d6 = m.G1
	Fn11358(m, d6+71679, C, d6+2301)
	a = m.M
	Fn11359(m, av, b+108, b+100, b+104)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+100))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < d7 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d7 + 1
b7:
	jK = m.G5
	d8 = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < d8 {
		goto b8
	}
	jL = m.G5
	*(*int32)(unsafe.Add(a, uint32(jL))) = d8 + 1
b8:
	d9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < d9 {
		goto av
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ea
	if ea != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
av:
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eb {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eb + 1
b9:
	ec = m.G1
	jM = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[77])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[78])))
	jN = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	az = m.Env.X_PyDict_GetItem_KnownHash(m, jM, b4, jN)
	a = m.M
	if az == 0 {
		goto ca
	}
	ed = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ed {
		z = az
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ed + 1
	z = az
aw:
	jR = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[81])))
	jS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(jS)+72))
	if eh == 0 {
		goto cb
	}
	jT = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, z, eg)
	a = m.M
	ag = jT
cc:
	ei = 586
	if ag != 0 {
		goto cd
	}
	ej = 0
	bl = ej
	bm = z
	bn = c
	bo = ej
	bp = ei
D:
	aI = bl
	aJ = bm
	aK = bn
	aL = bo
	hp = 0
	hq = bp
ce:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	if aK == bq {
		goto E
	}
	hr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < hr {
		goto E
	}
	hs = hr + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = hs
	if hs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
E:
	if aJ == 0 {
		goto F
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < ht {
		goto F
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = hu
	if hu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
F:
	if aL == 0 {
		goto G
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < hv {
		goto G
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = hw
	if hw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
G:
	if aI == 0 {
		goto H
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < hx {
		goto H
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = hy
	if hy != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	hz = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	B = *(*int32)(unsafe.Add(a, uint32(hz)))
	cK = 0
	*(*int32)(unsafe.Add(a, uint32(hz))) = cK
	if B == cK {
		goto cf
	}
	l7 = m.G5
	if B != l7 {
		goto cg
	}
cf:
	if B == 0 {
		goto I
	}
	hA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hA {
		goto I
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hB
	if hB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
I:
	hE = 0
	aO = hE
	aP = hE
	hF = cK
ch:
	Fn11359(m, aM, b+96, b+92, b+88)
	a = m.M
	hG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hG {
		goto ax
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hH
	if hH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ax:
	hI = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	br = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hF
	if br == 0 {
		goto J
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hJ {
		goto J
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hK
	if hK != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
J:
	if aO == 0 {
		goto K
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hL {
		goto K
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hM
	if hM != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
K:
	if aP == 0 {
		goto L
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hN {
		goto L
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hO
	if hO != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
L:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bs = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bt == 0 {
		goto ay
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bt)+20))
	if l8 == ap {
		goto ay
	}
	l9 = m.Env.PyException_SetTraceback(m, bt, ap)
	a = m.M
ay:
	bu = *(*int32)(unsafe.Add(a, uint32(aM)+88))
	*(*int32)(unsafe.Add(a, uint32(aM)+88)) = bt
	if bu == 0 {
		goto M
	}
	hP = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < hP {
		goto M
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = hQ
	if hQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
M:
	if bs == 0 {
		goto N
	}
	hR = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hR {
		goto N
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hS
	if hS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
N:
	if ap == 0 {
		goto O
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < hT {
		goto O
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = hU
	if hU != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
O:
	cN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cN
	ma = m.G5
	aQ = ma
	aR = hp
	aS = hq
j:
	hV = *(*int32)(unsafe.Add(a, uint32(av)+92))
	bv = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = O
	if bv == 0 {
		goto P
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < hW {
		goto P
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = hX
	if hX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
P:
	if h == 0 {
		goto Q
	}
	hY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hY {
		goto Q
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hZ
	if hZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	h0 = 0
	if i == h0 {
		goto R
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < h1 {
		goto R
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = h2
	if h2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	bw = 0
	aq = bw
	by = aQ
	ar = h0
	bz = d
	bA = bw
	bB = aR
	cP = aS
	as = bw
	bC = bw
	goto ai
bX:
	dq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dq {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = dq + 1
ci:
	bW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < dr {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = dr + 1
cj:
	ji = m.Env.PyException_GetTraceback(m, N)
	a = m.M
	O = N
	h = bW
	i = ji
	goto bY
az:
	cJ = 0
	bl = cJ
	bm = cJ
	bn = c
	bo = cJ
	bp = 586
	goto D
S:
	ho = 0
	bl = cH
	bm = eq
	bn = ho
	bo = ho
	bp = cI
	goto D
aA:
	cH = 0
	cI = 587
	goto S
aB:
	cG = 0
	aI = hm
	aJ = cG
	aK = cG
	aL = cG
	hp = ah
	hq = hn
	goto ce
k:
	hl = 0
	if d != 0 {
		aT = ab
		aU = ab
		aV = d
		aW = hl
		aX = ah
		aY = cb
		goto aj
	}
	ac = ab
	H = ab
	I = hl
	J = ah
	K = cb
	goto i
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	ki = m.G5
	cc = 595
	if o == 0 {
		hj = ki
		hk = cc
		goto aD
	}
	ff = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ff {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ff + 1
ck:
	fg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fg
	kj = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	x = m.Env.PyObject_VectorcallMethod(m, kk, b+64, int32(-2147483647), fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	fh = *(*int32)(unsafe.Add(a, uint32(o)))
	if fh < 1073741824 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
T:
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ce
	kl = m.G5
	if x == ce {
		am = kl
		an = ce
		ao = cc
		goto c
	}
	km = m.G31
	if x == km {
		goto aE
	}
	kn = m.G30
	if x == kn {
		goto aE
	}
	ko = m.G5
	if x != ko {
		goto cm
	}
aE:
	kp = m.G31
	fn = base.B2i32(x == kp)
cn:
	fo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fo {
		goto aF
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fp
	if fp != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
aF:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cf
	if fn == cf {
		e = cf
		goto aG
	}
	kr = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[83])))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(ks)+72))
	if fr == 0 {
		goto co
	}
	kt = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, c, fq)
	a = m.M
	p = kt
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = p
	kv = m.G5
	a8 = 596
	if p == 0 {
		hj = kv
		hk = a8
		goto aD
	}
	fs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fs {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = fs + 1
cq:
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ft
	kw = m.G1
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	ai = m.Env.PyObject_VectorcallMethod(m, kx, b+64, int32(-2147483647), ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	fu = *(*int32)(unsafe.Add(a, uint32(p)))
	if fu < 1073741824 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
U:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a9
	ky = m.G5
	if ai == a9 {
		am = ky
		an = a9
		ao = a8
		goto c
	}
	kz = m.G1
	fy = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[85])))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(kA)+72))
	if fz == 0 {
		goto cs
	}
	kB = m.T0[fz].(func(*base.Module, int32, int32) int32)(m, c, fy)
	a = m.M
	S = kB
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	kD = m.G5
	if S == 0 {
		am = kD
		an = a9
		ao = a8
		goto c
	}
	ch = 0
	j = Fn11513(m, ai, S, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	kE = m.G5
	if j == ch {
		am = kE
		an = ch
		ao = a8
		goto c
	}
	fA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fA {
		goto aH
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fB
	if fB != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aH:
	fC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fC {
		goto aI
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fD
	if fD != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aI:
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ci
	fE = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[77])))
	cj = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[86])))
	kG = *(*int32)(unsafe.Add(a, uint32(cj)+12))
	aB = m.Env.X_PyDict_GetItem_KnownHash(m, kF, cj, kG)
	a = m.M
	if aB == ci {
		goto cu
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < fF {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = fF + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	T = aB
cw:
	kM = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[87])))
	kN = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(kN)+72))
	if fI == 0 {
		goto cx
	}
	kO = m.T0[fI].(func(*base.Module, int32, int32) int32)(m, T, fH)
	a = m.M
	y = kO
cy:
	kQ = m.G5
	cl = 597
	cm = 0
	if y == cm {
		X = kQ
		Y = cm
		Z = cl
		aa = j
		goto b
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fJ {
		goto aJ
	}
	fK = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fK
	if fK != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	fL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kR = m.G35
	kS = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[88])))
	if fL != kR {
		goto cz
	}
	kT = m.G5
	if bb == kT {
		goto cA
	}
	mf = *(*float64)(unsafe.Add(a, uint32(bb)+8))
	mg = *(*float64)(unsafe.Add(a, uint32(j)+8))
	kU = m.Env.PyFloat_FromDouble(m, base.F64_mul(mf, mg))
	a = m.M
	aj = kU
V:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	kZ = m.G5
	if aj != 0 {
		goto cB
	}
	r = y
	s = kZ
	t = cm
	u = cl
	v = 0
	w = j
a:
	aq = r
	by = s
	ar = t
	bz = d
	bA = ay
	bB = 0
	cP = u
	as = v
	bC = w
	goto ai
cC:
	kh = m.Env.PyObject_GetAttr(m, c, dR)
	a = m.M
	o = kh
	goto aC
l:
	bZ = 579
	dV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dV {
		C = bZ
		goto A
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dW
	if dW != 0 {
		C = bZ
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	C = bZ
	goto A
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	goto l
bZ:
	Fn11430(m, l)
	a = m.M
	bY = 581
	goto at
b1:
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv == 0 {
		goto cD
	}
	jm = m.G11
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = m.Env.PyErr_GivenExceptionMatches(m, dv, jn)
	a = m.M
	if jo == 0 {
		goto aK
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	dw = Fn11374(m, bX)
	a = m.M
	if dw == 0 {
		goto aK
	}
	q = dw
	goto ap
b2:
	js = m.Env.PyObject_GetAttr(m, q, dx)
	a = m.M
	P = js
	goto b3
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	dT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < dT {
		goto l
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = dU
	if dU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto l
b5:
	dF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dF {
		goto aL
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = dG
	if dG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dH {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = dH + 1
cE:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	jv = m.G1
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ay = m.Env.PyObject_VectorcallMethod(m, jw, b+64, int32(-2147483647), dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	dJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dJ {
		goto aM
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = dK
	if dK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	if ay == 0 {
		bY = 583
		goto at
	}
	if h == 0 {
		goto W
	}
	dL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
W:
	if O == 0 {
		goto X
	}
	dN = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dN {
		goto X
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = dO
	if dO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
X:
	if i == 0 {
		goto Y
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < dP {
		goto Y
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dQ
	if dQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	jx = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[83])))
	jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(jy)+72))
	if dS == 0 {
		goto cC
	}
	jz = m.T0[dS].(func(*base.Module, int32, int32) int32)(m, c, dR)
	a = m.M
	o = jz
	goto aC
b6:
	jD = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+84))
	if -1 < jE {
		goto m
	}
	if -1 < d1 {
		goto m
	}
	jF = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	if jF&1073741824 == 0 {
		goto m
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(D)+87)))
	if jG&64 == 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+172))
	if b0 == 0 {
		goto cF
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if d2 < 1 {
		aQ = l
		aR = af
		aS = C
		goto j
	}
	b1 = b0 + 16
	d3 = d2
cG:
	jH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if jH == D {
		goto C
	}
	d4 = d3 + -1
	if d4 == 0 {
		aQ = l
		aR = af
		aS = C
		goto j
	}
	b1 = b1 + 4
	d3 = d4
	goto cG
m:
	jJ = m.Env.PyErr_GivenExceptionMatches(m, Q, D)
	a = m.M
	b3 = jJ
	goto au
cF:
	b2 = Q
cH:
	if b2 == 0 {
		goto cI
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(b2)+128))
	if d5 != D {
		b2 = d5
		goto cH
	}
	goto C
cI:
	jI = m.G14
	b3 = base.B2i32(D == jI)
	goto au
ca:
	ee = m.Env.PyErr_Occurred(m)
	a = m.M
	if ee == 0 {
		goto cJ
	}
	jO = m.G11
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	jQ = m.Env.PyErr_GivenExceptionMatches(m, ee, jP)
	a = m.M
	if jQ == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	ef = Fn11374(m, b4)
	a = m.M
	if ef == 0 {
		goto az
	}
	z = ef
	goto aw
cb:
	jU = m.Env.PyObject_GetAttr(m, z, eg)
	a = m.M
	ag = jU
	goto cc
cd:
	ek = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ek {
		goto aN
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = el
	if el != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a4 = m.Env.PyObject_VectorcallMethod(m, jW, b+64, int32(-2147483646), int32(0))
	a = m.M
	em = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < em {
		goto aO
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = en
	if en != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aO:
	eo = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < eo {
		goto aP
	}
	ep = eo + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ep
	if ep != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aP:
	eq = 0
	if a4 == 0 {
		cH = 0
		cI = ei
		goto S
	}
	er = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < er {
		goto aQ
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = es
	if es != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
aQ:
	et = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[77])))
	b5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[90])))
	jY = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	aA = m.Env.X_PyDict_GetItem_KnownHash(m, jX, b5, jY)
	a = m.M
	if aA == 0 {
		goto cK
	}
	eu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < eu {
		A = aA
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = eu + 1
	A = aA
aR:
	j2 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[91])))
	j3 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(j3)+72))
	if ey == 0 {
		goto cL
	}
	j4 = m.T0[ey].(func(*base.Module, int32, int32) int32)(m, A, ex)
	a = m.M
	R = j4
cM:
	ez = 587
	if R == 0 {
		cH = A
		cI = ez
		goto S
	}
	eA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < eA {
		goto aS
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eB
	if eB != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aS:
	eC = m.Env.PyObject_IsInstance(m, g, R)
	a = m.M
	if eC != -1 {
		goto cN
	}
	eD = 0
	bl = eD
	bm = eq
	bn = eD
	bo = R
	bp = ez
	goto D
cK:
	ev = m.Env.PyErr_Occurred(m)
	a = m.M
	if ev == 0 {
		goto cO
	}
	jZ = m.G11
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_GivenExceptionMatches(m, ev, j0)
	a = m.M
	if j1 == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	ew = Fn11374(m, b5)
	a = m.M
	if ew == 0 {
		goto aA
	}
	A = ew
	goto aR
cL:
	j5 = m.Env.PyObject_GetAttr(m, A, ex)
	a = m.M
	R = j5
	goto cM
cN:
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eE {
		goto aT
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = eF
	if eF != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aT:
	if eC == 0 {
		goto cP
	}
	eG = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[92])))
	eH = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741824 <= eH {
		ah = b6
		goto aU
	}
	eK = eG + 999548
	eL = eH
	eM = b6
cQ:
	*(*int32)(unsafe.Add(a, uint32(eM))) = eL + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(eK)))
	ah = j6
aU:
	eN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eN {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eN + 1
cR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	j7 = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eO = 0
	a5 = m.Env.PyObject_VectorcallMethod(m, j8, b+64, int32(-2147483645), eO)
	a = m.M
	eP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eP {
		goto aV
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ
	if eQ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aV:
	if a5 != 0 {
		goto cS
	}
	hm = eO
	hn = 591
	goto aB
cP:
	eI = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[94])))
	eJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < eJ {
		ah = b7
		goto aU
	}
	eK = eI + 999544
	eL = eJ
	eM = b7
	goto cQ
cS:
	eR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eR {
		goto aW
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = eS
	if eS != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aW:
	eT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eT {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eT + 1
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	j9 = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	eU = 0
	a6 = m.Env.PyObject_VectorcallMethod(m, ka, b+64, int32(-2147483646), eU)
	a = m.M
	eV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eV {
		goto aX
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	if eW != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aX:
	if a6 == 0 {
		hm = eU
		hn = 592
		goto aB
	}
	eX = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eX {
		goto aY
	}
	eY = eX + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = eY
	if eY != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
aY:
	kb = m.G5
	eZ = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < eZ {
		goto cU
	}
	kc = m.G5
	*(*int32)(unsafe.Add(a, uint32(kc))) = eZ + 1
cU:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	e0 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < e0 {
		goto aZ
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = e1
	if e1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	e2 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < e2 {
		goto a0
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = e3
	if e3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	e4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if e4 < 1073741824 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
Z:
	e8 = *(*int32)(unsafe.Add(a, uint32(av)+92))
	a7 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = O
	if a7 == 0 {
		goto aa
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e9 {
		goto aa
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = fa
	if fa != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aa:
	if h == 0 {
		goto ab
	}
	fb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fb {
		goto ab
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	if fc != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cb = 0
	kd = m.G5
	if i == cb {
		ab = kd
		goto k
	}
	fd = *(*int32)(unsafe.Add(a, uint32(i)))
	ke = m.G5
	if 1073741823 < fd {
		ab = ke
		goto k
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fe
	kf = m.G5
	if fe != 0 {
		ab = kf
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	kg = m.G5
	ab = kg
	goto k
cV:
	ca = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca == 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e6 = ca
cX:
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = e7
	if e7 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto Z
cW:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e5 {
		goto Z
	}
	e6 = e5
	goto cX
c:
	cF = 0
	r = cF
	s = am
	t = an
	u = ao
	v = cF
	w = cF
	goto a
aD:
	am = hj
	an = 0
	ao = hk
	goto c
cl:
	cd = fh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cd
	if cd == 0 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fj = cd
cZ:
	fk = fj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = fk
	if fk != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto T
cY:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	fi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < fi {
		goto T
	}
	fj = fi
	goto cZ
cm:
	fl = 0
	fm = m.Env.PyObject_IsTrue(m, x)
	a = m.M
	kq = m.G5
	if fm < fl {
		am = kq
		an = fl
		ao = cc
		goto c
	}
	fn = fm
	goto cn
b:
	hi = 0
	r = hi
	s = X
	t = Y
	u = Z
	v = hi
	w = aa
	goto a
n:
	cE = 0
	r = cE
	s = bi
	t = cE
	u = bj
	v = cE
	w = bk
	goto a
aG:
	k6 = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[96])))
	k7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(k7)+72))
	if f2 == 0 {
		goto c0
	}
	k8 = m.T0[f2].(func(*base.Module, int32, int32) int32)(m, c, f1)
	a = m.M
	f = k8
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	la = m.G5
	f3 = 600
	if f == 0 {
		bi = la
		bj = f3
		bk = e
		goto n
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f4 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = f4 + 1
c2:
	f5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f5 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f5 + 1
c3:
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cp
	lb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, lc, b+64, int32(-2147483647), cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ak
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
	ld = m.G5
	if ak != 0 {
		goto c4
	}
	r = f
	s = ld
	t = cp
	u = 601
	v = 0
	w = e
	goto a
co:
	ku = m.Env.PyObject_GetAttr(m, c, fq)
	a = m.M
	p = ku
	goto cp
cr:
	cg = fu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg == 0 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fw = cg
c6:
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fx
	if fx != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto U
c5:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fv {
		goto U
	}
	fw = fv
	goto c6
cs:
	kC = m.Env.PyObject_GetAttr(m, c, fy)
	a = m.M
	S = kC
	goto ct
cu:
	fG = m.Env.PyErr_Occurred(m)
	a = m.M
	if fG == 0 {
		goto a2
	}
	kH = m.G11
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	kJ = m.Env.PyErr_GivenExceptionMatches(m, fG, kI)
	a = m.M
	if kJ != 0 {
		goto c7
	}
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	kK = m.G5
	r = ba
	s = kK
	t = ba
	u = 597
	v = ba
	w = j
	goto a
a2:
	ck = Fn11374(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ck
	kL = m.G5
	if ck != 0 {
		T = ck
		goto cw
	}
	bi = kL
	bj = 597
	bk = j
	goto n
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a2
cx:
	kP = m.Env.PyObject_GetAttr(m, T, fH)
	a = m.M
	y = kP
	goto cy
cz:
	kW = m.G36
	if fL != kW {
		goto c8
	}
	kX = Fn11515(m, j, bb)
	a = m.M
	aj = kX
	goto V
cA:
	kV = Fn11514(m, j)
	a = m.M
	aj = kV
	goto V
c8:
	kY = m.Env.PyNumber_Multiply(m, j, bb)
	a = m.M
	aj = kY
	goto V
cB:
	k0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	k1 = m.G43
	if k0 == k1 {
		goto c9
	}
	aC = y
	fQ = -2147483645
	fR = 0
	fS = b + 64 | 4
da:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fR
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	k2 = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k3
	k4 = Fn11369(m, aC, fS, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k4
	bd = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bd == 0 {
		goto ac
	}
	fT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < fT {
		goto ac
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = fU
	if fU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	co = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fV = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < fV {
		goto a3
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = fW
	if fW != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	fX = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < fX {
		goto a4
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = fY
	if fY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
a4:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	k5 = m.G5
	if be == 0 {
		bi = k5
		bj = cl
		bk = j
		goto n
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < fZ {
		goto a5
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = f0
	if f0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	e = j
	goto aG
c9:
	bc = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bc
	cn = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < fM {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = fM + 1
db:
	fN = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < fN {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = fN + 1
dc:
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fO {
		goto a6
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fP
	if fP != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a6:
	aC = cn
	fQ = 4
	fR = bc
	fS = b + 64
	goto da
c0:
	k9 = m.Env.PyObject_GetAttr(m, c, f1)
	a = m.M
	f = k9
	goto c1
c4:
	f8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f8 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f8 + 1
dd:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bf
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	al = m.Env.PyObject_VectorcallMethod(m, lf, b+64, int32(-2147483647), bf)
	a = m.M
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f9 {
		goto a7
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ga
	if ga != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a7:
	lg = m.G5
	if al == 0 {
		r = f
		s = lg
		t = 0
		u = 602
		v = bf
		w = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	lh = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[100])))
	if U == 0 {
		gm = f
		gn = al
		goto de
	}
	gb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gb {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = gb + 1
df:
	li = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[101])))
	aD = m.Env.PyObject_VectorcallMethod(m, lj, b+64, int32(-2147483647), U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	gc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gc {
		goto a8
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gd
	if gd != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a8:
	ge = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ge {
		goto a9
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = gf
	if gf != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < gg {
		goto ba
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = gh
	if gh != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ba:
	gi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gi {
		goto bb
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gj
	if gj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
bb:
	gk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < gk {
		goto bc
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = gl
	if gl != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bc:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
	if aD != 0 {
		goto dg
	}
	gm = cq
	gn = cq
de:
	lk = m.G5
	r = gm
	s = lk
	t = gn
	u = f3
	v = bf
	w = e
	goto a
dg:
	gp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gp {
		goto bd
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gq
	if gq != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
bd:
	ll = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[102])))
	lm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(lm)+72))
	if gs == 0 {
		goto dh
	}
	ln = m.T0[gs].(func(*base.Module, int32, int32) int32)(m, c, gr)
	a = m.M
	V = ln
di:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	lp = m.G5
	bg = 604
	bh = 0
	if V == bh {
		X = lp
		Y = bh
		Z = bg
		aa = e
		goto b
	}
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[103])))
	E = Fn11362(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	ls = m.G5
	if E == 0 {
		X = ls
		Y = bh
		Z = bg
		aa = e
		goto b
	}
	lt = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[104])))
	lu = *(*int32)(unsafe.Add(a, uint32(E)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(lu)+72))
	if gu == 0 {
		goto dj
	}
	lv = m.T0[gu].(func(*base.Module, int32, int32) int32)(m, E, gt)
	a = m.M
	W = lv
dk:
	lx = m.G5
	if W == 0 {
		X = lx
		Y = bh
		Z = bg
		aa = e
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gv {
		goto be
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gw
	if gw != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
be:
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	gx = Fn11481(m, V, W)
	a = m.M
	ly = m.G5
	if gx < cr {
		cA = ly
		cB = cr
		cC = bg
		cD = W
		goto ad
	}
	gy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gy {
		goto bf
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gz
	if gz != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gA {
		goto bg
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gB
	if gB != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	if gx == 0 {
		goto ae
	}
	lz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[103])))
	lB = m.G5
	cs = 605
	ct = 0
	F = Fn11362(m, lA)
	a = m.M
	if F == ct {
		X = lB
		Y = ct
		Z = cs
		aa = e
		goto b
	}
	lC = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[105])))
	lD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	gD = *(*int32)(unsafe.Add(a, uint32(lD)+72))
	if gD == 0 {
		goto dl
	}
	lE = m.T0[gD].(func(*base.Module, int32, int32) int32)(m, F, gC)
	a = m.M
	G = lE
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	lG = m.G5
	if G == 0 {
		cA = lG
		cB = ct
		cC = cs
		cD = F
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gE {
		goto bh
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gF
	if gF != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bh:
	lH = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[102])))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(lI)+76))
	if gH == 0 {
		goto dn
	}
	lJ = m.T0[gH].(func(*base.Module, int32, int32, int32) int32)(m, c, gG, G)
	a = m.M
	gI = lJ
do:
	gJ = 0
	lL = m.G5
	if gI < gJ {
		X = lL
		Y = gJ
		Z = cs
		aa = e
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gK {
		goto bi
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gL
	if gL != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bi:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = gM
	lM = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[106])))
	lN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(lN)+72))
	if gO == gM {
		goto dp
	}
	lO = m.T0[gO].(func(*base.Module, int32, int32) int32)(m, c, gN)
	a = m.M
	k = lO
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = k
	lQ = m.G5
	cu = 606
	if k == 0 {
		bi = lQ
		bj = cu
		bk = e
		goto n
	}
	gP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gP {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = gP + 1
dr:
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gQ {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gQ + 1
ds:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aE = m.Env.PyObject_VectorcallMethod(m, lS, b+64, int32(-2147483647), cv)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gR {
		goto bj
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gS
	if gS != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bj:
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gT
	lT = m.G5
	if aE == gT {
		cA = lT
		cB = cv
		cC = cu
		cD = k
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE
	lU = m.G1
	lV = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aF = m.Env.PyObject_VectorcallMethod(m, lV, b+64, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	gU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gU {
		goto bk
	}
	gV = gU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gV
	if gV != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bk:
	gW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gW {
		goto bl
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gX
	if gX != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
bl:
	gY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gY {
		goto bm
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gZ
	if gZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bm:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cw
	lW = m.G5
	if aF == cw {
		X = lW
		Y = cw
		Z = cu
		aa = e
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < g0 {
		goto ae
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = g1
	if g1 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
ae:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g2 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g2 + 1
dt:
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cx
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aG = m.Env.PyObject_VectorcallMethod(m, lY, b+64, int32(-2147483647), cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	g3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g3 {
		goto bn
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g4
	if g4 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	lZ = m.G5
	if aG != 0 {
		goto du
	}
	g5 = 0
	r = g5
	s = lZ
	t = cx
	u = 607
	v = g5
	w = e
	goto a
dh:
	lo = m.Env.PyObject_GetAttr(m, c, gr)
	a = m.M
	V = lo
	goto di
dj:
	lw = m.Env.PyObject_GetAttr(m, E, gt)
	a = m.M
	W = lw
	goto dk
ad:
	r = 0
	s = cA
	t = cB
	u = cC
	v = cD
	w = e
	goto a
dl:
	lF = m.Env.PyObject_GetAttr(m, F, gC)
	a = m.M
	G = lF
	goto dm
dn:
	lK = m.Env.PyObject_SetAttr(m, c, gG, G)
	a = m.M
	gI = lK
	goto do
dp:
	lP = m.Env.PyObject_GetAttr(m, c, gN)
	a = m.M
	k = lP
	goto dq
du:
	g6 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < g6 {
		goto bo
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = g7
	if g7 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bo:
	g8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g8 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g8 + 1
dv:
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.Env.PyObject_VectorcallMethod(m, l5, b+64, int32(-2147483647), cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aH
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g9 {
		goto bp
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ha
	if ha != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l6 = m.G5
	if aH == 0 {
		hb = 0
		r = hb
		s = l6
		t = cy
		u = 608
		v = hb
		w = e
		goto a
	}
	hc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < hc {
		goto bq
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hd
	if hd != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bq:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = he
	hf = m.G5
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < hg {
		cz = hf
		goto dw
	}
	hh = m.G5
	*(*int32)(unsafe.Add(a, uint32(hh))) = hg + 1
	cz = hh
dw:
	aT = cz
	aU = cz
	aV = d
	aW = ay
	aX = he
	aY = e
	goto aj
cg:
	cL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < hC {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = hC + 1
dx:
	aN = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if aN != 0 {
		goto dy
	}
	cM = 0
br:
	aO = cL
	aP = cM
	hF = B
	goto ch
dy:
	hD = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hD {
		cM = aN
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hD + 1
	cM = aN
	goto br
}
func Fn11559(m *base.Module, l0 int32) int32 {
	a := m.M
	var hS, f, hT, cA, hU, hV, hW, cB, cC, bh, bB, cD, cE, cF, cG, cH int32
	var cI, bC, hX, hY, hZ, h0, bD, cJ, bE, cK, h1, cL, bF, h2, cM, h3 int32
	var cN, cO, cP, cQ, cR, cS, cT, bG, y, aI, cU, cV, bH, h4, h5, ay int32
	var bi, ad, h6, h7, cW, cX, h8, cY, cZ, bI, aJ, h9, ia, bJ, bj, bK int32
	var bL, bk, bl, bM, bN, bm, bO, ib, ic, c0, c1, bn, id, bo, c2, c3 int32
	var ie, c4, c5, bP, bp, c6, c7, c8, bQ, bR, c9, da, db, dc, dd, bS int32
	var de, ig, ih, ii, df, aK, ij, dg, bT, ik, dh, il, di, im, dj, aL int32
	var dk, dl, dm, dn, in, io, bU, ip, iq, ir, do, dp, dq, dr, ds, dt int32
	var du, is, it, dv, iu, aM, aN, dw, dx, dy, dz, dA, iv, dB, iw, ix int32
	var iy, iz, iA, iB, bV, iC, iD, iE, iF, bW, iG, iH, dC, iI, iJ, iK int32
	var iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, bX, iW, iX, iY, iZ int32
	var aO, i0, i1, bq, az, bY, dD, i2, i3, i4, dE, dF, bZ, i5, i6, dG int32
	var i7, ae, dH, i8, dI, aA, dJ, i9, ja, jb, dK, dL, dM, dN, b0, jc int32
	var jd, dO, je, af, dP, jf, dQ, aB, dR, jg, jh, ji, dS, dT, dU, dV int32
	var b1, jj, jk, dW, jl, ag, dX, jm, dY, aC, dZ, jn, jo, jp, d0, d1 int32
	var d2, d3, b2, jq, jr, d4, js, ah, d5, jt, d6, aD, d7, ju, jv, jw int32
	var d8, d9, ea, eb, b3, jx, jy, ec, jz, ai, ed, jA, ee, aE, ef, jB int32
	var jC, jD, eg, eh, ei, ej, jE, jF, E, jG, ek, jH, el, jI, jJ, aj int32
	var em, en, b4, eo, jK, jL, jM, ep, eq, jN, jO, F, jP, er, jQ, es int32
	var jR, jS, ak, et, eu, b5, ev, jT, jU, jV, ew, ex, jW, jX, G, jY int32
	var ey, jZ, ez, j0, j1, al, eA, eB, b6, eC, j2, j3, j4, eD, eE, j5 int32
	var j6, H, j7, eF, j8, eG, j9, ka, B, eH, eI, eJ, b7, kb, kc, I int32
	var eK, kd, eL, ke, eM, kf, kg, am, eN, eO, t, eP, eQ, eR, eS, eT int32
	var g, eU, eV, eW, aF, eX, h, eY, b8, eZ, kh, ki, c, e0, kj, kk int32
	var e1, e2, e3, p, b9, aP, kl, km, kn, ko, C, kp, kq, kr, ks, kt int32
	var e4, ku, kv, e5, e6, e7, ca, aQ, kw, kx, ky, kz, J, kA, kB, kC int32
	var kD, e8, kE, kF, e9, fa, fb, cb, aR, kG, kH, kI, kJ, K, kK, kL int32
	var kM, kN, fc, kO, kP, fd, fe, ff, cc, aS, kQ, kR, kS, kT, L, kU int32
	var kV, kW, kX, fg, kY, kZ, fh, fi, fj, cd, aT, k0, k1, k2, k3, N int32
	var k4, k5, k6, k7, fk, k8, k9, fl, fm, fn, ce, aU, la, lb, lc, ld int32
	var O, le, lf, lg, lh, fo, li, lj, fp, fq, fr, cf, aV, lk, ll, lm int32
	var ln, P, lo, lp, lq, lr, fs, ls, lt, ft, fu, fv, cg, aW, lu, lv int32
	var lw, lx, Q, ly, lz, lA, lB, fw, lC, lD, fx, fy, fz, lE, lF, R int32
	var lG, fA, fB, fC, fD, lH, lI, lJ, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var ch, ci, lK, fM, lL, b, fN, aX, cj, lM, lN, lO, lP, S, lQ, lR int32
	var lS, lT, fO, lU, lV, fP, fQ, fR, fS, fT, br, aY, lW, lX, lY, lZ int32
	var T, l1, l2, l3, l4, fU, l5, l6, fV, fW, fX, fY, ck, bs, aZ, l7 int32
	var l8, l9, ma, aG, mb, cl, mc, md, an, fZ, f0, me, mf, mg, f1, mh int32
	var mi, f2, f3, f4, f5, f6, cm, a0, mj, mk, ml, mm, U, mn, mo, mp int32
	var mq, f7, mr, ms, f8, f9, ga, gb, gc, bt, a1, mt, mu, mv, mw, V int32
	var mx, my, mz, mA, gd, mB, mC, ge, gf, gg, gh, gi, bu, a2, mD, mE int32
	var mF, mG, W, mH, mI, mJ, mK, gj, mL, mM, gk, gl, gm, gn, gp, bv int32
	var a3, mN, mO, mP, mQ, X, mR, mS, mT, mU, gq, mV, mW, gr, gs, gt int32
	var gu, gv, cn, a4, mX, mY, mZ, m0, Y, m1, m2, m3, m4, gw, m5, m6 int32
	var gx, gy, gz, gA, gB, co, a5, m7, m8, m9, na, Z, nb, nc, nd, ne int32
	var gC, nf, ng, gD, gE, gF, gG, gH, cp, a6, nh, ni, nj, nk, aa, nl int32
	var nm, nn, no, gI, np, nq, gJ, gK, gL, gM, gN, cq, a7, nr, ns, nt int32
	var nu, D, nv, nw, cr, gO, nx, ny, nz, gP, nA, nB, gQ, gR, gS, gT int32
	var gU, nC, nD, gV, nE, ao, nF, gW, gX, nG, nH, nI, gY, gZ, g0, g1 int32
	var cs, a8, nJ, nK, nL, nM, A, nN, nO, nP, g2, g3, g4, nQ, nR, ab int32
	var nS, g5, nT, g6, nU, nV, ct, g7, g8, g9, ha, nW, nX, hb, hc, nY int32
	var nZ, n0, hd, he, bw, a9, n1, n2, n3, n4, z, n5, n6, n7, hf, hg int32
	var hh, n8, n9, ac, cu, oa, hi, ob, hj, oc, od, cv, hk, hl, hm, oe int32
	var of, hn, ho, og, oh, oi, hp, hq, aH, hr, hs, oj, ok, ol, ht, hu int32
	var bx, by, bz, hv, u, v, w, x, ba, bb, q, r, s, hw, ap, aq int32
	var ar, as, at, j, i, k, l, n, o, hx, hy, bc, bd, be, bf, bg int32
	var hz, hA, au, av, aw, ax, hB, hC, hD, hE, hF, hG, hH, om, on, oo int32
	var cw, cx, hI, hJ, hK, hL, hM, d, e, op, hN, oq, or, cy, hO, bA int32
	var os, hP, hQ, ot, ou, ov, ow, ox, oy, hR, cz int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h1, kp, kq, kA, kK, kU, k4, le, lo, ly, lG, lQ, l1, mb, mn, mx
	_, _, _, _, _, _, _, _, _ = mH, mR, m1, nb, nl, nv, nF, nN, n5
	hS = m.G0
	f = hS - 256
	m.G0 = f
	hT = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[110])))
	if cA == 0 {
		goto aA
	}
	if cA != l0 {
		goto aB
	}
	cz = 0
n:
	m.G0 = f + 256
	return cz
aA:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cB {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cB + 1
aC:
	cC = m.G1
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[110]))) = l0
	bh = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[111]))) = bh
	bB = 0
	if bh != 0 {
		goto aD
	}
	d = bB
	e = 1
a:
	op = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[110])))
	if hN == 0 {
		goto aE
	}
	oq = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[111])))
	if d^1|base.B2i32(or == 0) != 0 {
		bA = hN
		goto aF
	}
	cy = m.G1
	Fn11585(m, cy+23472, e, cy+1119)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[110])))
	if hO == 0 {
		goto f
	}
	bA = hO
aF:
	os = m.G1
	*(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[110]))) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < hP {
		goto f
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = hQ
	if hQ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
f:
	ox = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[110])))
	if oy != 0 {
		goto aG
	}
	hR = -1
aH:
	cz = hR
	goto n
aB:
	hU = m.G1
	hV = m.G6
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	m.Env.PyErr_SetString(m, hW, hU+119842)
	a = m.M
	cz = -1
	goto n
aD:
	cD = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < cD {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = cD + 1
aI:
	cE = m.G1
	cF = m.Env.PyImport_AddModuleRef(m, cE+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[112]))) = cF
	if cF == 0 {
		d = bB
		e = 1
		goto a
	}
	cG = m.G1
	cH = m.Env.PyImport_AddModuleRef(m, cG+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[113]))) = cH
	if cH == 0 {
		d = bB
		e = 1
		goto a
	}
	cI = 0
	bC = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[110])))
	hY = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[112])))
	hZ = m.Env.PyObject_SetAttrString(m, hX, bC+106005, hY)
	a = m.M
	if !(cI <= hZ) {
		d = cI
		e = 1
		goto a
	}
	h0 = m.G7
	bD = *(*int32)(unsafe.Add(a, uint32(h0)))
	if bD&-65536 == 51314688 {
		goto aJ
	}
	cJ = 16
	*(*int32)(unsafe.Add(a, uint32(f+32))) = int32(uint32(bD) >> 24)
	*(*int32)(unsafe.Add(a, uint32(f+36))) = int32(uint32(bD)>>(uint(cJ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 64424509443
	bE = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bE + 23477
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bE + 61814
	cK = f + 48
	h1 = m.Env.PyOS_snprintf(m, cK, int32(200), bE+92658, f+cJ)
	a = m.M
	cL = 1
	bF = 0
	h2 = m.Env.PyErr_WarnEx(m, bF, cK, cL)
	a = m.M
	if h2 < bF {
		d = bF
		e = cL
		goto a
	}
aJ:
	cM = 0
	h3 = m.G1
	cN = m.Env.PyTuple_New(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[114]))) = cN
	if cN == 0 {
		d = cM
		e = 1
		goto a
	}
	cO = 0
	cP = m.G1
	cQ = m.Env.PyBytes_FromStringAndSize(m, cP+125401, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[115]))) = cQ
	if cQ == 0 {
		d = cO
		e = 1
		goto a
	}
	cR = 0
	cS = m.G1
	cT = m.Env.PyUnicode_FromStringAndSize(m, cS+125401, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[116]))) = cT
	if cT == 0 {
		d = cR
		e = 1
		goto a
	}
	bG = 0
	y = m.Env.PyBytes_FromStringAndSize(m, bG, int32(2939))
	a = m.M
	if y == bG {
		d = bG
		e = 1
		goto a
	}
	aI = y + 16
	cU = 0
	cV = cU
	bH = cU
aK:
	h4 = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4+541216+bH))))
	ay = cV
	bi = h5 | 65280
	ad = bH + 1
aL:
	if bi&1 == 0 {
		goto aM
	}
	h6 = m.G1
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h6+541216+ad))))
	*(*uint8)(unsafe.Add(a, uint32(aI+ay))) = uint8(h7)
	cW = 1
	bk = ay + cW
	bl = ad + cW
aN:
	if 2939 <= uint32(bk) {
		goto aO
	}
	if bi&512 == 0 {
		cV = bk
		bH = bl
		goto aK
	}
	ay = bk
	bi = int32(uint32(bi) >> 1)
	ad = bl
	goto aL
aO:
	if bl != 1767 {
		goto aP
	}
	bM = 0
	bN = bM
	bm = bM
	bO = bM
aQ:
	ib = m.G1
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ib+540448+bm))))
	c0 = ic & 63
	c1 = 0
	bn = m.Env.PyUnicode_DecodeUTF8(m, aI+bN, c0, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = bn
	if bn == c1 {
		bo = bn
		goto o
	}
	if uint32(bO) < 22 {
		bo = bn
		goto o
	}
	m.Env.PyUnicode_InternInPlace(m, f+48)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bo = id
o:
	if bo != 0 {
		goto aR
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c2 {
		goto p
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = c3
	if c3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	hM = 1
aS:
	d = 0
	e = hM
	goto a
aM:
	cX = ad + 2
	h8 = m.G1
	cY = h8 + 541216 + ad
	cZ = int32(*(*int8)(unsafe.Add(a, uint32(cY))))
	bI = cZ & 255
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+1))))
	if cZ <= -1 {
		goto aT
	}
	bJ = cX
	bj = aJ
	bK = bI
q:
	bL = bj + 3
	if bL == 0 {
		goto aU
	}
	base.MemoryCopy(m, aI+ay, aI+(ay-(bK+bj))+-3, bL)
aU:
	bk = bL + ay
	bl = bJ
	goto aN
aT:
	if !(base.I32_extend8_s(aJ) < 0) {
		bJ = cX
		bj = aJ & 31
		bK = aJ<<2&384 + bI
		goto q
	}
	h9 = m.G1
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9+541216+ad+2))))
	bJ = ad + 3
	bj = ia
	bK = aJ<<7&16256 + bI
	goto q
r:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = hK
	e = hL
	goto a
aP:
	om = m.G1
	on = m.G6
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	m.Env.PyErr_SetString(m, oo, om+90949)
	a = m.M
	cw = 1
	cx = 0
	hI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hI {
		d = cx
		e = cw
		goto a
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hJ
	if hJ != 0 {
		d = cx
		e = cw
		goto a
	}
	hK = cx
	hL = cw
	goto r
aV:
	bP = c4
	bp = -76
aW:
	c6 = m.G1
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(c6+541136+bp+76))))
	c8 = m.Env.PyBytes_FromStringAndSize(m, aI+bP, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6+1001300+bp+1016))) = c8
	if c8 != 0 {
		goto aX
	}
	bQ = 1
	bR = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < c9 {
		d = bR
		e = bQ
		goto a
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = da
	if da == 0 {
		hK = bR
		hL = bQ
		goto r
	}
	d = bR
	e = bQ
	goto a
aR:
	ie = m.G1
	*(*int32)(unsafe.Add(a, uint32(ie+1001300+bm+260))) = bo
	c4 = bN + c0
	c5 = bO + 1
	if c5 != 170 {
		bN = c4
		bm = bm + 4
		bO = c5
		goto aQ
	}
	goto aV
aY:
	dc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dc {
		goto s
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dd
	if dd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	bS = 260
aZ:
	de = 1
	ig = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(ig+1001300+bS)))
	ii = m.Env.PyObject_Hash(m, ih)
	a = m.M
	if ii == -1 {
		hM = de
		goto aS
	}
	df = bS + 4
	if df != 1016 {
		bS = df
		goto aZ
	}
	aK = 0
	ij = m.G1
	dg = m.Env.PyLong_FromLong(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[117]))) = dg
	if dg == aK {
		d = aK
		e = de
		goto a
	}
	bT = 1
	ik = m.G1
	dh = m.Env.PyLong_FromLong(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[118]))) = dh
	if dh == 0 {
		d = aK
		e = bT
		goto a
	}
	il = m.G1
	di = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[119]))) = di
	if di == 0 {
		d = aK
		e = bT
		goto a
	}
	im = m.G8
	*(*int32)(unsafe.Add(a, uint32(f))) = im
	dj = 1
	aL = m.Env.PyTuple_Pack(m, dj, f)
	a = m.M
	if aL == 0 {
		goto a0
	}
	dk = m.G1
	dl = Fn11560(m, 0, dk+862960, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[120]))) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < dm {
		bU = dl
		goto a1
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = dn
	if dn != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
a2:
	in = m.G1
	io = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[120])))
	bU = io
a1:
	if bU != 0 {
		do = bU
		goto t
	}
a0:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip == 0 {
		goto a3
	}
	d = dj
	e = 1
	goto a
aX:
	db = bp + 4
	if db != 0 {
		bP = bP + c7
		bp = db
		goto aW
	}
	goto aY
t:
	dp = m.G1
	dq = 0
	dr = Fn11560(m, do, dp+863048, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[121]))) = dr
	if dr == dq {
		goto a4
	}
	ds = m.G1
	dt = 0
	du = Fn11560(m, dt, ds+863068, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[122]))) = du
	if du != 0 {
		goto a5
	}
a4:
	is = m.Env.PyErr_Occurred(m)
	a = m.M
	if is != 0 {
		goto d
	}
a5:
	it = m.Env.PyErr_Occurred(m)
	a = m.M
	if it != 0 {
		goto d
	}
	dv = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if dv == 0 {
		goto i
	}
	iu = m.G1
	aM = m.Env.PyUnicode_FromStringAndSize(m, iu+114226, int32(9))
	a = m.M
	if aM == 0 {
		goto i
	}
	aN = m.Env.PyObject_GetItem(m, dv, aM)
	a = m.M
	dw = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dw {
		goto u
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = dx
	if dx != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
u:
	if aN == 0 {
		goto i
	}
	dy = m.Env.PyObject_IsTrue(m, aN)
	a = m.M
	dz = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < dz {
		goto v
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = dA
	if dA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
v:
	if dy == -1 {
		goto i
	}
	iv = m.G1
	*(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[123]))) = dy
a6:
	iy = m.Env.PyErr_Occurred(m)
	a = m.M
	if iy != 0 {
		goto d
	}
	iz = m.Env.PyErr_Occurred(m)
	a = m.M
	if iz != 0 {
		goto d
	}
	iA = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[124])))
	if iB == 0 {
		goto a7
	}
	bV = m.G1
	iC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[110])))
	iD = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[125])))
	iE = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[126])))
	iF = m.Env.PyObject_SetAttr(m, iC, iD, iE)
	a = m.M
	if iF < 0 {
		goto d
	}
a7:
	bW = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bW == 0 {
		goto d
	}
	iG = m.G1
	iH = m.Env.PyDict_GetItemString(m, bW, iG+23477)
	a = m.M
	if iH != 0 {
		goto a8
	}
	dC = m.G1
	iI = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[110])))
	iJ = m.Env.PyDict_SetItemString(m, bW, dC+23477, iI)
	a = m.M
	if iJ < 0 {
		goto d
	}
a8:
	iK = Fn11561(m)
	a = m.M
	if iK < 0 {
		goto d
	}
	iL = Fn11562(m)
	a = m.M
	if iL < 0 {
		goto d
	}
	iM = Fn11563(m)
	a = m.M
	if iM < 0 {
		goto d
	}
	iN = Fn11564(m)
	a = m.M
	if iN < 0 {
		goto d
	}
	iO = Fn11565(m)
	a = m.M
	if iO < 0 {
		goto d
	}
	iP = Fn11566(m)
	a = m.M
	if iP < 0 {
		goto d
	}
	iQ = Fn11567(m)
	a = m.M
	if iQ < 0 {
		goto d
	}
	iR = Fn11568(m)
	a = m.M
	if iR < 0 {
		goto d
	}
	iS = Fn11569(m)
	a = m.M
	if iS < 0 {
		goto d
	}
	iT = Fn11570(m)
	a = m.M
	if iT < 0 {
		goto d
	}
	iU = Fn11571(m)
	a = m.M
	if iU < 0 {
		goto d
	}
	iV = Fn11572(m)
	a = m.M
	if iV < 0 {
		goto d
	}
	bX = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[111])))
	iX = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[127])))
	iY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[128])))
	iZ = m.Env.PyDict_SetItem(m, iW, iX, iY)
	a = m.M
	if iZ < 0 {
		goto d
	}
	aO = 1
	i0 = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[129])))
	bq = 0
	az = Fn11573(m, i1, bq, bq, bq, bq)
	a = m.M
	if az != 0 {
		goto a9
	}
	d = aO
	e = 3
	goto a
a3:
	iq = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[120])))
	do = ir
	goto t
d:
	hH = 1
	d = hH
	e = hH
	goto a
i:
	dB = 1
	iw = m.G1
	*(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[123]))) = dB
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix == 0 {
		goto a6
	}
	d = dB
	e = 1
	goto a
a9:
	bY = 0
	dD = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[111])))
	i3 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[129])))
	i4 = m.Env.PyDict_SetItem(m, i2, i3, az)
	a = m.M
	if bY <= i4 {
		goto ba
	}
	q = 3
	r = az
	s = bY
c:
	hw = 0
	ap = q
	aq = r
	ar = s
	as = hw
	at = hw
g:
	j = ap
	i = aq
	k = ar
	l = as
	n = at
	o = 0
b:
	hx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < hx {
		goto w
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = hy
	if hy != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if k == 0 {
		au = j
		av = l
		aw = n
		ax = o
		goto j
	}
	bc = j
	bd = k
	be = l
	bf = n
	bg = o
x:
	hz = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hz {
		au = bc
		av = be
		aw = bf
		ax = bg
		goto j
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hA
	if hA != 0 {
		au = bc
		av = be
		aw = bf
		ax = bg
		goto j
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	au = bc
	av = be
	aw = bf
	ax = bg
j:
	if av == 0 {
		goto k
	}
	hB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hB {
		goto k
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hC
	if hC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	if aw == 0 {
		goto l
	}
	hD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < hD {
		goto l
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hE
	if hE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
l:
	if ax == 0 {
		d = aO
		e = au
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < hF {
		d = aO
		e = au
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = hG
	if hG != 0 {
		d = aO
		e = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	d = aO
	e = au
	goto a
ba:
	dE = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dE {
		goto y
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dF
	if dF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
y:
	bZ = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[131])))
	dG = 1
	i7 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[132])))
	ae = Fn11573(m, i6, f+48, dG, i7, dG)
	a = m.M
	if ae == 0 {
		d = 1
		e = 5
		goto a
	}
	dH = 5
	i8 = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[130])))
	aA = Fn11574(m, ae, dI)
	a = m.M
	if aA == 0 {
		q = dH
		r = ae
		s = bY
		goto c
	}
	dJ = 0
	i9 = m.G1
	ja = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[111])))
	jb = m.Env.PyDict_SetItem(m, ja, dI, aA)
	a = m.M
	if !(dJ <= jb) {
		ap = dH
		aq = ae
		ar = aA
		as = dJ
		at = 0
		goto g
	}
	dK = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dK {
		goto z
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dL
	if dL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
z:
	dM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dM {
		goto A
	}
	dN = dM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dN
	if dN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
A:
	b0 = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[131])))
	dO = 1
	je = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[132])))
	af = Fn11573(m, jd, f+48, dO, je, dO)
	a = m.M
	if af == 0 {
		d = 1
		e = 6
		goto a
	}
	dP = 6
	jf = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[133])))
	aB = Fn11574(m, af, dQ)
	a = m.M
	if aB == 0 {
		ba = dP
		bb = af
		goto h
	}
	dR = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[111])))
	ji = m.Env.PyDict_SetItem(m, jh, dQ, aB)
	a = m.M
	if ji < dR {
		u = dP
		v = af
		w = aB
		x = dR
		goto e
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < dS {
		goto B
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = dT
	if dT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
B:
	dU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < dU {
		goto C
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = dV
	if dV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
C:
	b1 = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[131])))
	dW = 1
	jl = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[132])))
	ag = Fn11573(m, jk, f+48, dW, jl, dW)
	a = m.M
	if ag != 0 {
		goto bb
	}
	d = 1
	e = 7
	goto a
h:
	q = ba
	r = bb
	s = 0
	goto c
e:
	ap = u
	aq = v
	ar = w
	as = x
	at = 0
	goto g
bb:
	dX = 7
	jm = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[134])))
	aC = Fn11574(m, ag, dY)
	a = m.M
	if aC == 0 {
		ba = dX
		bb = ag
		goto h
	}
	dZ = 0
	jn = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[111])))
	jp = m.Env.PyDict_SetItem(m, jo, dY, aC)
	a = m.M
	if jp < dZ {
		u = dX
		v = ag
		w = aC
		x = dZ
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < d0 {
		goto D
	}
	d1 = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = d1
	if d1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	d2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d2 {
		goto E
	}
	d3 = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d3
	if d3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
E:
	b2 = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[131])))
	d4 = 1
	js = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[132])))
	ah = Fn11573(m, jr, f+48, d4, js, d4)
	a = m.M
	if ah == 0 {
		d = 1
		e = 8
		goto a
	}
	d5 = 8
	jt = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[135])))
	aD = Fn11574(m, ah, d6)
	a = m.M
	if aD == 0 {
		ba = d5
		bb = ah
		goto h
	}
	d7 = 0
	ju = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[111])))
	jw = m.Env.PyDict_SetItem(m, jv, d6, aD)
	a = m.M
	if jw < d7 {
		u = d5
		v = ah
		w = aD
		x = d7
		goto e
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < d8 {
		goto F
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = d9
	if d9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
F:
	ea = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ea {
		goto G
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eb
	if eb != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
G:
	b3 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[137])))
	ec = 1
	jz = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[138])))
	ai = Fn11573(m, jy, f+48, ec, jz, ec)
	a = m.M
	if ai == 0 {
		d = 1
		e = 9
		goto a
	}
	ed = 9
	jA = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[136])))
	aE = Fn11574(m, ai, ee)
	a = m.M
	if aE == 0 {
		ba = ed
		bb = ai
		goto h
	}
	ef = 0
	jB = m.G1
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[111])))
	jD = m.Env.PyDict_SetItem(m, jC, ee, aE)
	a = m.M
	if jD < ef {
		u = ed
		v = ai
		w = aE
		x = ef
		goto e
	}
	eg = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < eg {
		goto H
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = eh
	if eh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
H:
	ei = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ei {
		goto I
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ej
	if ej != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
I:
	jE = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[129])))
	E = Fn11575(m, jF)
	a = m.M
	if E == 0 {
		d = 1
		e = 12
		goto a
	}
	jG = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[139])))
	jH = *(*int32)(unsafe.Add(a, uint32(E)+4))
	el = *(*int32)(unsafe.Add(a, uint32(jH)+72))
	if el == 0 {
		goto bc
	}
	jI = m.T0[el].(func(*base.Module, int32, int32) int32)(m, E, ek)
	a = m.M
	aj = jI
bd:
	if aj != 0 {
		goto be
	}
	q = 12
	r = E
	s = 0
	goto c
bc:
	jJ = m.Env.PyObject_GetAttr(m, E, ek)
	a = m.M
	aj = jJ
	goto bd
be:
	em = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < em {
		goto J
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = en
	if en != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	b4 = 0
	eo = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[111])))
	jL = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[139])))
	jM = m.Env.PyDict_SetItem(m, jK, jL, aj)
	a = m.M
	if b4 <= jM {
		goto bf
	}
	bx = 12
	by = aj
	bz = b4
m:
	hv = 0
	bc = bx
	bd = by
	be = bz
	bf = hv
	bg = hv
	goto x
bf:
	ep = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ep {
		goto K
	}
	eq = ep + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = eq
	if eq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	jN = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[129])))
	F = Fn11575(m, jO)
	a = m.M
	if F == 0 {
		d = 1
		e = 13
		goto a
	}
	jP = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[140])))
	jQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	es = *(*int32)(unsafe.Add(a, uint32(jQ)+72))
	if es == 0 {
		goto bg
	}
	jR = m.T0[es].(func(*base.Module, int32, int32) int32)(m, F, er)
	a = m.M
	ak = jR
bh:
	if ak != 0 {
		goto bi
	}
	bx = 13
	by = F
	bz = b4
	goto m
bg:
	jS = m.Env.PyObject_GetAttr(m, F, er)
	a = m.M
	ak = jS
	goto bh
bi:
	et = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < et {
		goto L
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eu
	if eu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	b5 = 0
	ev = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[111])))
	jU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[140])))
	jV = m.Env.PyDict_SetItem(m, jT, jU, ak)
	a = m.M
	if !(b5 <= jV) {
		q = 13
		r = ak
		s = b5
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ew {
		goto M
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ex
	if ex != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
M:
	jW = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[129])))
	G = Fn11575(m, jX)
	a = m.M
	if G == 0 {
		d = 1
		e = 14
		goto a
	}
	jY = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[141])))
	jZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(jZ)+72))
	if ez == 0 {
		goto bj
	}
	j0 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, G, ey)
	a = m.M
	al = j0
bk:
	if al != 0 {
		goto bl
	}
	q = 14
	r = G
	s = b5
	goto c
bj:
	j1 = m.Env.PyObject_GetAttr(m, G, ey)
	a = m.M
	al = j1
	goto bk
bl:
	eA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eA {
		goto N
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eB
	if eB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	b6 = 0
	eC = m.G1
	j2 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[111])))
	j3 = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[141])))
	j4 = m.Env.PyDict_SetItem(m, j2, j3, al)
	a = m.M
	if !(b6 <= j4) {
		bx = 14
		by = al
		bz = b6
		goto m
	}
	eD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < eD {
		goto O
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eE
	if eE != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
O:
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[134])))
	H = Fn11575(m, j6)
	a = m.M
	if H == 0 {
		d = 1
		e = 17
		goto a
	}
	j7 = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[142])))
	j8 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	eG = *(*int32)(unsafe.Add(a, uint32(j8)+72))
	if eG == 0 {
		goto bm
	}
	j9 = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, H, eF)
	a = m.M
	B = j9
bn:
	if B != 0 {
		goto bo
	}
	bx = 17
	by = H
	bz = b6
	goto m
bm:
	ka = m.Env.PyObject_GetAttr(m, H, eF)
	a = m.M
	B = ka
	goto bn
bo:
	eH = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eH {
		goto P
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eI
	if eI != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
P:
	eJ = 18
	b7 = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[133])))
	I = Fn11575(m, kc)
	a = m.M
	if I == 0 {
		eK = 0
		ap = eJ
		aq = B
		ar = eK
		as = eK
		at = b7
		goto g
	}
	kd = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[143])))
	ke = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if eM == 0 {
		goto bp
	}
	kf = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, I, eL)
	a = m.M
	am = kf
bq:
	if am != 0 {
		goto br
	}
	ap = eJ
	aq = B
	ar = I
	as = 0
	at = b7
	goto g
bp:
	kg = m.Env.PyObject_GetAttr(m, I, eL)
	a = m.M
	am = kg
	goto bq
br:
	eN = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < eN {
		goto Q
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = eO
	if eO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = am
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = B
	t = m.Env.PyTuple_FromArray(m, f+48, int32(2))
	a = m.M
	if t == 0 {
		ap = 17
		aq = B
		ar = 0
		as = am
		at = b7
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < eP {
		goto R
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eQ
	if eQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	eR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < eR {
		goto S
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = eS
	if eS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
S:
	eT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eT {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = eT + 1
bs:
	g = Fn11576(m, t)
	a = m.M
	if g == 0 {
		eU = 0
		bc = 17
		bd = t
		be = t
		bf = eU
		bg = eU
		goto x
	}
	eV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < eV {
		goto T
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = eW
	if eW != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	aF = 17
	eX = 0
	h = Fn11577(m, g)
	a = m.M
	if h == 0 {
		eY = 0
		j = aF
		i = g
		k = t
		l = eY
		n = eY
		o = eX
		goto b
	}
	b8 = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[144])))
	kh = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[145])))
	ki = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[146])))
	c = Fn11578(m, h, g, eZ, eZ, kh, ki)
	a = m.M
	if c == 0 {
		j = aF
		i = g
		k = t
		l = h
		n = 0
		o = eX
		goto b
	}
	if g == t {
		goto bt
	}
	e0 = 0
	kj = m.G1
	kk = m.Env.PyDict_SetItemString(m, c, kj+106098, t)
	a = m.M
	if kk < e0 {
		j = aF
		i = g
		k = t
		l = h
		n = c
		o = e0
		goto b
	}
bt:
	e1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < e1 {
		goto U
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = e2
	if e2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	e3 = 0
	p = m.Env.PyList_New(m, e3)
	a = m.M
	if p == 0 {
		j = aF
		i = g
		k = 0
		l = h
		n = c
		o = e3
		goto b
	}
	b9 = 0
	aP = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[147])))
	km = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[145])))
	kn = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[111])))
	ko = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[148])))
	C = Fn11579(m, aP+862624, b9, kl, b9, km, kn, ko)
	a = m.M
	if C == 0 {
		j = 21
		i = g
		k = p
		l = h
		n = c
		o = b9
		goto b
	}
	kp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, C)
	a = m.M
	kq = m.Env.PyList_Append(m, p, C)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ks = m.G9
	kt = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[149])))
	if kr != ks {
		goto bu
	}
	ku = m.Env.PyDict_SetItem(m, c, e4, C)
	a = m.M
	e5 = ku
bv:
	if 0 <= e5 {
		goto bw
	}
	j = 21
	i = g
	k = p
	l = h
	n = c
	o = C
	goto b
bu:
	kv = m.Env.PyObject_SetItem(m, c, e4, C)
	a = m.M
	e5 = kv
	goto bv
bw:
	e6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < e6 {
		goto V
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = e7
	if e7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	ca = 0
	aQ = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[150])))
	kx = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[145])))
	ky = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[111])))
	kz = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[151])))
	J = Fn11579(m, aQ+862640, ca, kw, ca, kx, ky, kz)
	a = m.M
	if J == 0 {
		j = 30
		i = g
		k = p
		l = h
		n = c
		o = ca
		goto b
	}
	kA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kC = m.G9
	kD = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[152])))
	if kB != kC {
		goto bx
	}
	kE = m.Env.PyDict_SetItem(m, c, e8, J)
	a = m.M
	e9 = kE
by:
	if 0 <= e9 {
		goto bz
	}
	j = 30
	i = g
	k = p
	l = h
	n = c
	o = J
	goto b
bx:
	kF = m.Env.PyObject_SetItem(m, c, e8, J)
	a = m.M
	e9 = kF
	goto by
bz:
	fa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < fa {
		goto W
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = fb
	if fb != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
W:
	cb = 0
	aR = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[153])))
	kH = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[145])))
	kI = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[111])))
	kJ = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[154])))
	K = Fn11579(m, aR+862656, cb, kG, cb, kH, kI, kJ)
	a = m.M
	if K == 0 {
		j = 40
		i = g
		k = p
		l = h
		n = c
		o = cb
		goto b
	}
	kK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	kL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kM = m.G9
	kN = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[155])))
	if kL != kM {
		goto bA
	}
	kO = m.Env.PyDict_SetItem(m, c, fc, K)
	a = m.M
	fd = kO
bB:
	if 0 <= fd {
		goto bC
	}
	j = 40
	i = g
	k = p
	l = h
	n = c
	o = K
	goto b
bA:
	kP = m.Env.PyObject_SetItem(m, c, fc, K)
	a = m.M
	fd = kP
	goto bB
bC:
	fe = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fe {
		goto X
	}
	ff = fe + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ff
	if ff != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
X:
	cc = 0
	aS = m.G1
	kQ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[156])))
	kR = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[145])))
	kS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[111])))
	kT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[157])))
	L = Fn11579(m, aS+862672, cc, kQ, cc, kR, kS, kT)
	a = m.M
	if L == 0 {
		j = 64
		i = g
		k = p
		l = h
		n = c
		o = cc
		goto b
	}
	kU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, L)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kW = m.G9
	kX = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[158])))
	if kV != kW {
		goto bD
	}
	kY = m.Env.PyDict_SetItem(m, c, fg, L)
	a = m.M
	fh = kY
bE:
	if 0 <= fh {
		goto bF
	}
	j = 64
	i = g
	k = p
	l = h
	n = c
	o = L
	goto b
bD:
	kZ = m.Env.PyObject_SetItem(m, c, fg, L)
	a = m.M
	fh = kZ
	goto bE
bF:
	fi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fi {
		goto Y
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fj
	if fj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Y:
	cd = 0
	aT = m.G1
	k0 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[159])))
	k1 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[145])))
	k2 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[111])))
	k3 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[160])))
	N = Fn11579(m, aT+862688, cd, k0, cd, k1, k2, k3)
	a = m.M
	if N == 0 {
		j = 74
		i = g
		k = p
		l = h
		n = c
		o = cd
		goto b
	}
	k4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, N)
	a = m.M
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k6 = m.G9
	k7 = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[161])))
	if k5 != k6 {
		goto bG
	}
	k8 = m.Env.PyDict_SetItem(m, c, fk, N)
	a = m.M
	fl = k8
bH:
	if 0 <= fl {
		goto bI
	}
	j = 74
	i = g
	k = p
	l = h
	n = c
	o = N
	goto b
bG:
	k9 = m.Env.PyObject_SetItem(m, c, fk, N)
	a = m.M
	fl = k9
	goto bH
bI:
	fm = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fm {
		goto Z
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fn
	if fn != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
Z:
	ce = 0
	aU = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[162])))
	lb = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[145])))
	lc = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[111])))
	ld = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[163])))
	O = Fn11579(m, aU+862704, ce, la, ce, lb, lc, ld)
	a = m.M
	if O == 0 {
		j = 104
		i = g
		k = p
		l = h
		n = c
		o = ce
		goto b
	}
	le = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lg = m.G9
	lh = m.G1
	fo = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[164])))
	if lf != lg {
		goto bJ
	}
	li = m.Env.PyDict_SetItem(m, c, fo, O)
	a = m.M
	fp = li
bK:
	if 0 <= fp {
		goto bL
	}
	j = 104
	i = g
	k = p
	l = h
	n = c
	o = O
	goto b
bJ:
	lj = m.Env.PyObject_SetItem(m, c, fo, O)
	a = m.M
	fp = lj
	goto bK
bL:
	fq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fq {
		goto aa
	}
	fr = fq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fr
	if fr != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aa:
	cf = 0
	aV = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[165])))
	ll = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[145])))
	lm = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[111])))
	ln = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[166])))
	P = Fn11579(m, aV+862720, cf, lk, cf, ll, lm, ln)
	a = m.M
	if P == 0 {
		j = 108
		i = g
		k = p
		l = h
		n = c
		o = cf
		goto b
	}
	lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	lp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lq = m.G9
	lr = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[167])))
	if lp != lq {
		goto bM
	}
	ls = m.Env.PyDict_SetItem(m, c, fs, P)
	a = m.M
	ft = ls
bN:
	if 0 <= ft {
		goto bO
	}
	j = 108
	i = g
	k = p
	l = h
	n = c
	o = P
	goto b
bM:
	lt = m.Env.PyObject_SetItem(m, c, fs, P)
	a = m.M
	ft = lt
	goto bN
bO:
	fu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fu {
		goto ab
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fv
	if fv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ab:
	cg = 0
	aW = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[168])))
	lv = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[145])))
	lw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	lx = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[169])))
	Q = Fn11579(m, aW+862736, cg, lu, cg, lv, lw, lx)
	a = m.M
	if Q == 0 {
		j = 113
		i = g
		k = p
		l = h
		n = c
		o = cg
		goto b
	}
	ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	lA = m.G9
	lB = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[170])))
	if lz != lA {
		goto bP
	}
	lC = m.Env.PyDict_SetItem(m, c, fw, Q)
	a = m.M
	fx = lC
bQ:
	if 0 <= fx {
		goto bR
	}
	j = 113
	i = g
	k = p
	l = h
	n = c
	o = Q
	goto b
bP:
	lD = m.Env.PyObject_SetItem(m, c, fw, Q)
	a = m.M
	fx = lD
	goto bQ
bR:
	fy = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fy {
		goto ac
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fz
	if fz != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ac:
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[144])))
	R = Fn11580(m, h, lF, g, c)
	a = m.M
	if R == 0 {
		ap = aF
		aq = g
		ar = p
		as = h
		at = c
		goto g
	}
	lG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	Fn11581(m, p, R)
	a = m.M
	fA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < fA {
		goto ad
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fB
	if fB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ad:
	fC = 0
	fD = m.G1
	lH = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[111])))
	lI = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[144])))
	lJ = m.Env.PyDict_SetItem(m, lH, lI, R)
	a = m.M
	if lJ < fC {
		j = aF
		i = g
		k = fC
		l = h
		n = c
		o = R
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fE {
		goto ae
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fF
	if fF != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ae:
	fG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fG {
		goto af
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fH
	if fH != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	fI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fI {
		goto ag
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fJ
	if fJ != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ag:
	fK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fK {
		goto ah
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fL
	if fL != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	ch = 0
	ci = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[114])))
	fM = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[171])))
	lL = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[145])))
	b = Fn11578(m, ch, lK, fM, fM, lL, ch)
	a = m.M
	if b == 0 {
		d = 1
		e = 118
		goto a
	}
	fN = 119
	aX = m.G1
	cj = 0
	lM = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[172])))
	lN = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[145])))
	lO = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[111])))
	lP = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[173])))
	S = Fn11579(m, aX+862752, cj, lM, cj, lN, lO, lP)
	a = m.M
	if S == cj {
		q = fN
		r = b
		s = ch
		goto c
	}
	lQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lS = m.G9
	lT = m.G1
	fO = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[149])))
	if lR != lS {
		goto bS
	}
	lU = m.Env.PyDict_SetItem(m, b, fO, S)
	a = m.M
	fP = lU
bT:
	fQ = 0
	if fP < fQ {
		u = fN
		v = b
		w = fQ
		x = S
		goto e
	}
	fR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fR {
		goto ai
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fS
	if fS != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ai:
	fT = 128
	br = 0
	aY = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[174])))
	lX = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[145])))
	lY = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[111])))
	lZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[175])))
	T = Fn11579(m, aY+862768, br, lW, br, lX, lY, lZ)
	a = m.M
	if T == br {
		q = fT
		r = b
		s = br
		goto c
	}
	l1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l3 = m.G9
	l4 = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[152])))
	if l2 != l3 {
		goto bU
	}
	l5 = m.Env.PyDict_SetItem(m, b, fU, T)
	a = m.M
	fV = l5
bV:
	fW = 0
	if fV < fW {
		u = fT
		v = b
		w = fW
		x = T
		goto e
	}
	fX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fX {
		goto aj
	}
	fY = fX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fY
	if fY != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aj:
	ck = 131
	bs = 0
	aZ = m.G1
	l7 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[176])))
	l8 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[145])))
	l9 = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[111])))
	ma = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[177])))
	aG = Fn11579(m, aZ+862784, bs, l7, bs, l8, l9, ma)
	a = m.M
	if aG == bs {
		q = ck
		r = b
		s = bs
		goto c
	}
	mb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = aG
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = cl
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[178])))
	an = Fn11582(m, md, f+52, -2147483647, cl)
	a = m.M
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < fZ {
		goto ak
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = f0
	if f0 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ak:
	if an == 0 {
		q = ck
		r = b
		s = cl
		goto c
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mf = m.G9
	mg = m.G1
	f1 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[179])))
	if me != mf {
		goto bW
	}
	mh = m.Env.PyDict_SetItem(m, b, f1, an)
	a = m.M
	f2 = mh
bX:
	f3 = 0
	if f2 < f3 {
		u = ck
		v = b
		w = f3
		x = an
		goto e
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f4 {
		goto al
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = f5
	if f5 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
al:
	f6 = 135
	cm = 0
	a0 = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[180])))
	mk = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[145])))
	ml = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[111])))
	mm = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[181])))
	U = Fn11579(m, a0+862800, 8, mj, cm, mk, ml, mm)
	a = m.M
	if U == cm {
		q = f6
		r = b
		s = cm
		goto c
	}
	mn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mp = m.G9
	mq = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[182])))
	if mo != mp {
		goto bY
	}
	mr = m.Env.PyDict_SetItem(m, b, f7, U)
	a = m.M
	f8 = mr
bZ:
	f9 = 0
	if f8 < f9 {
		u = f6
		v = b
		w = f9
		x = U
		goto e
	}
	ga = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ga {
		goto am
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gb
	if gb != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
am:
	gc = 139
	bt = 0
	a1 = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[183])))
	mu = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[145])))
	mv = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[111])))
	mw = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[184])))
	V = Fn11579(m, a1+862816, bt, mt, bt, mu, mv, mw)
	a = m.M
	if V == bt {
		q = gc
		r = b
		s = bt
		goto c
	}
	mx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mz = m.G9
	mA = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[185])))
	if my != mz {
		goto b0
	}
	mB = m.Env.PyDict_SetItem(m, b, gd, V)
	a = m.M
	ge = mB
b1:
	gf = 0
	if ge < gf {
		u = gc
		v = b
		w = gf
		x = V
		goto e
	}
	gg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gg {
		goto an
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gh
	if gh != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
an:
	gi = 142
	bu = 0
	a2 = m.G1
	mD = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[186])))
	mE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[145])))
	mF = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[111])))
	mG = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[187])))
	W = Fn11579(m, a2+862832, bu, mD, bu, mE, mF, mG)
	a = m.M
	if W == bu {
		q = gi
		r = b
		s = bu
		goto c
	}
	mH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	mI = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mJ = m.G9
	mK = m.G1
	gj = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[188])))
	if mI != mJ {
		goto b2
	}
	mL = m.Env.PyDict_SetItem(m, b, gj, W)
	a = m.M
	gk = mL
b3:
	gl = 0
	if gk < gl {
		u = gi
		v = b
		w = gl
		x = W
		goto e
	}
	gm = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gm {
		goto ao
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gn
	if gn != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ao:
	gp = 145
	bv = 0
	a3 = m.G1
	mN = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[189])))
	mO = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[145])))
	mP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[111])))
	mQ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[190])))
	X = Fn11579(m, a3+862848, bv, mN, bv, mO, mP, mQ)
	a = m.M
	if X == bv {
		q = gp
		r = b
		s = bv
		goto c
	}
	mR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	mS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mT = m.G9
	mU = m.G1
	gq = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[191])))
	if mS != mT {
		goto b4
	}
	mV = m.Env.PyDict_SetItem(m, b, gq, X)
	a = m.M
	gr = mV
b5:
	gs = 0
	if gr < gs {
		u = gp
		v = b
		w = gs
		x = X
		goto e
	}
	gt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gt {
		goto ap
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gu
	if gu != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ap:
	gv = 148
	cn = 0
	a4 = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[192])))
	mY = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[145])))
	mZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[111])))
	m0 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[193])))
	Y = Fn11579(m, a4+862864, 8, mX, cn, mY, mZ, m0)
	a = m.M
	if Y == cn {
		q = gv
		r = b
		s = cn
		goto c
	}
	m1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m3 = m.G9
	m4 = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[194])))
	if m2 != m3 {
		goto b6
	}
	m5 = m.Env.PyDict_SetItem(m, b, gw, Y)
	a = m.M
	gx = m5
b7:
	gy = 0
	if gx < gy {
		u = gv
		v = b
		w = gy
		x = Y
		goto e
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gz {
		goto aq
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gA
	if gA != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aq:
	gB = 168
	co = 0
	a5 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[195])))
	m8 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[145])))
	m9 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[111])))
	na = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[196])))
	Z = Fn11579(m, a5+862880, 8, m7, co, m8, m9, na)
	a = m.M
	if Z == co {
		q = gB
		r = b
		s = co
		goto c
	}
	nb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nd = m.G9
	ne = m.G1
	gC = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[197])))
	if nc != nd {
		goto b8
	}
	nf = m.Env.PyDict_SetItem(m, b, gC, Z)
	a = m.M
	gD = nf
b9:
	gE = 0
	if gD < gE {
		u = gB
		v = b
		w = gE
		x = Z
		goto e
	}
	gF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gF {
		goto ar
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gG
	if gG != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ar:
	gH = 171
	cp = 0
	a6 = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[198])))
	ni = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[145])))
	nj = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[111])))
	nk = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[199])))
	aa = Fn11579(m, a6+862896, 8, nh, cp, ni, nj, nk)
	a = m.M
	if aa == cp {
		q = gH
		r = b
		s = cp
		goto c
	}
	nl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aa)
	a = m.M
	nm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nn = m.G9
	no = m.G1
	gI = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[200])))
	if nm != nn {
		goto ca
	}
	np = m.Env.PyDict_SetItem(m, b, gI, aa)
	a = m.M
	gJ = np
cb:
	gK = 0
	if gJ < gK {
		u = gH
		v = b
		w = gK
		x = aa
		goto e
	}
	gL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < gL {
		goto as
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = gM
	if gM != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
as:
	gN = 188
	cq = 0
	a7 = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[201])))
	ns = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[145])))
	nt = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[111])))
	nu = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[202])))
	D = Fn11579(m, a7+862912, 8, nr, cq, ns, nt, nu)
	a = m.M
	if D == cq {
		q = gN
		r = b
		s = cq
		goto c
	}
	nv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, D)
	a = m.M
	nw = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(D)+64)) = cr
	gO = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < gO {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = gO + 1
cc:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ny = m.G9
	nz = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[204])))
	if nx != ny {
		goto cd
	}
	nA = m.Env.PyDict_SetItem(m, b, gP, D)
	a = m.M
	gQ = nA
ce:
	gR = 0
	if gQ < gR {
		u = gN
		v = b
		w = gR
		x = D
		goto e
	}
	gS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < gS {
		goto at
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = gT
	if gT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
at:
	gU = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[114])))
	nD = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[171])))
	gV = 118
	nE = m.G8
	ao = Fn11580(m, nE, nD, nC, b)
	a = m.M
	if ao == 0 {
		ba = gV
		bb = b
		goto h
	}
	nF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	gW = 0
	gX = m.G1
	nG = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[111])))
	nH = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[171])))
	nI = m.Env.PyDict_SetItem(m, nG, nH, ao)
	a = m.M
	if nI < gW {
		u = gV
		v = b
		w = gW
		x = ao
		goto e
	}
	gY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gY {
		goto au
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gZ
	if gZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
au:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g0 {
		goto av
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g1
	if g1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
av:
	cs = 0
	a8 = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[205])))
	nK = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[145])))
	nL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[111])))
	nM = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[206])))
	A = Fn11579(m, a8+862928, 8, nJ, cs, nK, nL, nM)
	a = m.M
	if A != 0 {
		goto cf
	}
	d = 1
	e = 206
	goto a
bS:
	lV = m.Env.PyObject_SetItem(m, b, fO, S)
	a = m.M
	fP = lV
	goto bT
bU:
	l6 = m.Env.PyObject_SetItem(m, b, fU, T)
	a = m.M
	fV = l6
	goto bV
bW:
	mi = m.Env.PyObject_SetItem(m, b, f1, an)
	a = m.M
	f2 = mi
	goto bX
bY:
	ms = m.Env.PyObject_SetItem(m, b, f7, U)
	a = m.M
	f8 = ms
	goto bZ
b0:
	mC = m.Env.PyObject_SetItem(m, b, gd, V)
	a = m.M
	ge = mC
	goto b1
b2:
	mM = m.Env.PyObject_SetItem(m, b, gj, W)
	a = m.M
	gk = mM
	goto b3
b4:
	mW = m.Env.PyObject_SetItem(m, b, gq, X)
	a = m.M
	gr = mW
	goto b5
b6:
	m6 = m.Env.PyObject_SetItem(m, b, gw, Y)
	a = m.M
	gx = m6
	goto b7
b8:
	ng = m.Env.PyObject_SetItem(m, b, gC, Z)
	a = m.M
	gD = ng
	goto b9
ca:
	nq = m.Env.PyObject_SetItem(m, b, gI, aa)
	a = m.M
	gJ = nq
	goto cb
cd:
	nB = m.Env.PyObject_SetItem(m, b, gP, D)
	a = m.M
	gQ = nB
	goto ce
cf:
	nN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, A)
	a = m.M
	nO = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[207])))
	g2 = 0
	g3 = m.Env.PyObject_CallObject(m, nP, g2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+56)) = g3
	g4 = 206
	if g3 == g2 {
		q = g4
		r = A
		s = cs
		goto c
	}
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[134])))
	ab = Fn11575(m, nR)
	a = m.M
	if ab != 0 {
		goto cg
	}
	g7 = 0
ch:
	g8 = 0
	j = 207
	i = A
	k = cs
	l = g7
	n = g8
	o = g8
	goto b
ci:
	g9 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < g9 {
		goto aw
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ha
	if ha != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aw:
	nW = *(*int32)(unsafe.Add(a, uint32(A)+56))
	*(*int32)(unsafe.Add(a, uint32(nW)+8)) = ct
	nX = m.G2
	*(*int32)(unsafe.Add(a, uint32(A)+72)) = nX + 7158
	hb = 0
	hc = m.G1
	nY = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[111])))
	nZ = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[205])))
	n0 = m.Env.PyDict_SetItem(m, nY, nZ, A)
	a = m.M
	if n0 < hb {
		q = g4
		r = A
		s = hb
		goto c
	}
	hd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hd {
		goto ax
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = he
	if he != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ax:
	bw = 0
	a9 = m.G1
	n1 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[208])))
	n2 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[145])))
	n3 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[111])))
	n4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[209])))
	z = Fn11579(m, a9+862944, 8, n1, bw, n2, n3, n4)
	a = m.M
	if z != 0 {
		goto cj
	}
	d = 1
	e = 218
	goto a
cg:
	nS = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[210])))
	nT = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(nT)+72))
	if g6 == 0 {
		goto ck
	}
	nU = m.T0[g6].(func(*base.Module, int32, int32) int32)(m, ab, g5)
	a = m.M
	ct = nU
cl:
	if ct != 0 {
		goto ci
	}
	g7 = ab
	goto ch
ck:
	nV = m.Env.PyObject_GetAttr(m, ab, g5)
	a = m.M
	ct = nV
	goto cl
cj:
	n5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, z)
	a = m.M
	n6 = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[207])))
	hf = 0
	hg = m.Env.PyObject_CallObject(m, n7, hf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+56)) = hg
	hh = 218
	if hg == hf {
		q = hh
		r = z
		s = bw
		goto c
	}
	n8 = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[134])))
	ac = Fn11575(m, n9)
	a = m.M
	if ac == 0 {
		cu = 0
		j = 219
		i = z
		k = bw
		l = cu
		n = cu
		o = cu
		goto b
	}
	oa = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[210])))
	ob = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(ob)+72))
	if hj == 0 {
		goto cm
	}
	oc = m.T0[hj].(func(*base.Module, int32, int32) int32)(m, ac, hi)
	a = m.M
	cv = oc
cn:
	if cv != 0 {
		goto co
	}
	hk = 0
	j = 219
	i = z
	k = bw
	l = hk
	n = hk
	o = ac
	goto b
cm:
	od = m.Env.PyObject_GetAttr(m, ac, hi)
	a = m.M
	cv = od
	goto cn
co:
	hl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < hl {
		goto ay
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = hm
	if hm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ay:
	oe = *(*int32)(unsafe.Add(a, uint32(z)+56))
	*(*int32)(unsafe.Add(a, uint32(oe)+8)) = cv
	of = m.G2
	*(*int32)(unsafe.Add(a, uint32(z)+72)) = of + 7159
	hn = 0
	ho = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[111])))
	oh = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[208])))
	oi = m.Env.PyDict_SetItem(m, og, oh, z)
	a = m.M
	if oi < hn {
		q = hh
		r = z
		s = hn
		goto c
	}
	hp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hp {
		goto az
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hq
	if hq != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
az:
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		goto d
	}
	hr = 0
	hs = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[111])))
	ok = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[211])))
	ol = m.Env.PyDict_SetItem(m, oj, ok, aH)
	a = m.M
	if !(hr <= ol) {
		q = 1
		r = aH
		s = hr
		goto c
	}
	ht = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ht {
		goto f
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = hu
	if hu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto f
aE:
	ot = m.Env.PyErr_Occurred(m)
	a = m.M
	if ot != 0 {
		goto f
	}
	ou = m.G1
	ov = m.G3
	ow = *(*int32)(unsafe.Add(a, uint32(ov)))
	m.Env.PyErr_SetString(m, ow, ou+23472)
	a = m.M
	goto f
aG:
	hR = 0
	goto aH
}
